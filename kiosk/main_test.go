package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestQuestionsAndAnswers(t *testing.T) {
	handler := newHandler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/questions", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("questions status = %d", recorder.Code)
	}
	var response struct {
		Questions []question `json:"questions"`
		Products  []string   `json:"products"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Questions) != 11 || len(response.Products) != 12 {
		t.Fatalf("got %d questions and %d products", len(response.Questions), len(response.Products))
	}
	if bytes.Contains(recorder.Body.Bytes(), []byte(`"answers"`)) {
		t.Fatal("questions expose the answers")
	}
	for _, q := range questions {
		for _, product := range products {
			body, err := json.Marshal(answerRequest{QuestionID: q.ID, Product: product.Name})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/answer", bytes.NewReader(body)))
			var result struct {
				Correct     bool     `json:"correct"`
				Answers     []string `json:"answers"`
				Explanation string   `json:"explanation"`
			}
			if recorder.Code != http.StatusOK {
				t.Fatalf("%s / %s: status = %d", q.ID, product.Name, recorder.Code)
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			expectedCorrect := false
			for _, answer := range q.answers {
				if answer == product.Name {
					expectedCorrect = true
				}
			}
			if result.Correct != expectedCorrect || len(result.Answers) != len(q.answers) || result.Explanation == "" {
				t.Errorf("%s / %s: unexpected result %+v", q.ID, product.Name, result)
			}
		}
	}
}

func TestProductsIncludeEmbeddedImages(t *testing.T) {
	handler := newHandler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/products", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("products status = %d", recorder.Code)
	}
	var response []product
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response) != len(products) {
		t.Fatalf("got %d products, want %d", len(response), len(products))
	}
	for _, product := range response {
		if product.Image == "" {
			t.Errorf("%s has no image", product.Name)
			continue
		}
		imageRecorder := httptest.NewRecorder()
		handler.ServeHTTP(imageRecorder, httptest.NewRequest(http.MethodGet, product.Image, nil))
		if imageRecorder.Code != http.StatusOK || imageRecorder.Body.Len() == 0 {
			t.Errorf("%s image %s: status %d, body length %d", product.Name, product.Image, imageRecorder.Code, imageRecorder.Body.Len())
		}
	}
}

func TestInvalidRequests(t *testing.T) {
	handler := newHandler()
	tests := []struct {
		method, path, body string
		status             int
	}{
		{http.MethodPost, "/api/questions", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/answer", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/answer", "not json", http.StatusBadRequest},
		{http.MethodPost, "/api/answer", `{"questionId":"missing","product":"nutraquin"}`, http.StatusBadRequest},
		{http.MethodPost, "/api/answer", `{"questionId":"mobility","product":"missing"}`, http.StatusBadRequest},
	}
	for _, test := range tests {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, bytes.NewBufferString(test.body)))
		if recorder.Code != test.status {
			t.Errorf("%s %s: got %d, want %d", test.method, test.path, recorder.Code, test.status)
		}
	}
}

func TestOverlappingProducts(t *testing.T) {
	tests := map[string][]string{
		"mobility": {"nutraquin", "nutraquin advanced"},
		"liver":    {"nutramarin", "nutramarin advanced"},
	}
	for question, options := range tests {
		for _, product := range options {
			body, err := json.Marshal(answerRequest{QuestionID: question, Product: product})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/answer", bytes.NewReader(body)))
			var result struct {
				Correct bool `json:"correct"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusOK || !result.Correct {
				t.Errorf("%s should be accepted for %s, got %d: %s", product, question, recorder.Code, recorder.Body.String())
			}
		}
	}
}

func TestProductActions(t *testing.T) {
	tests := []struct {
		name       string
		animation  string
		conditions []string
	}{
		{"nutraquin", "play", []string{"mobility"}},
		{"nutraquin advanced", "play", []string{"mobility", "joint"}},
		{"nutrcys", "play", []string{"urinary"}},
		{"nutramed", "play", []string{"joint", "liver"}},
		{"nutraren", "play", []string{"renal"}},
		{"nutracalm", "rest", []string{"stress"}},
		{"nutraplaque", "wash", []string{"dental"}},
		{"nutramarin", "feed", []string{"liver"}},
		{"nutramarin advanced", "feed", []string{"liver"}},
		{"nutrabio", "play", []string{"digestive"}},
		{"nutracoat", "play", []string{"skin"}},
		{"Nutramind", "play", []string{"cognitive"}},
	}
	for _, test := range tests {
		p, ok := findProduct(test.name)
		if !ok || p.Animation != test.animation || !reflect.DeepEqual(p.Conditions, test.conditions) {
			t.Fatalf("%s: unexpected product %+v", test.name, p)
		}
		state := make(petState)
		for _, condition := range conditions {
			state[condition] = 60
		}
		got, ok := careForPet(state, test.name)
		if !ok {
			t.Fatalf("unknown product %s", test.name)
		}
		for _, condition := range conditions {
			expected := 60
			for _, affected := range test.conditions {
				if condition == affected {
					expected = 80
				}
			}
			if got[condition] != expected {
				t.Errorf("%s: %s = %d, want %d", test.name, condition, got[condition], expected)
			}
		}
	}
}

func TestPetDecayAndBounds(t *testing.T) {
	state := make(petState)
	for _, condition := range conditions {
		state[condition] = 1
	}
	got, ok := careForPet(state, "tick")
	if !ok {
		t.Fatal("tick rejected")
	}
	for condition, value := range got {
		if value != 0 {
			t.Errorf("%s = %d, want 0", condition, value)
		}
	}
	got["mobility"] = 95
	got, ok = careForPet(got, "nutraquin")
	if !ok || got["mobility"] != 100 {
		t.Errorf("mobility = %d, want 100", got["mobility"])
	}
}

func TestPetEndpoints(t *testing.T) {
	handler := newHandler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pet", nil))
	var initial petState
	if err := json.Unmarshal(recorder.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || !initial.valid() || len(initial) != 10 {
		t.Fatalf("unexpected initial pet: %d %+v", recorder.Code, initial)
	}
	for condition, value := range initial {
		if value != 60 {
			t.Errorf("%s starts at %d, want 60", condition, value)
		}
	}
	for _, test := range []struct {
		state  petState
		action string
		status int
	}{
		{initial, "nutraquin", http.StatusOK},
		{initial, "feed", http.StatusBadRequest},
		{petState{"mobility": 60}, "nutraquin", http.StatusBadRequest},
		{nil, "nutraquin", http.StatusBadRequest},
	} {
		body, err := json.Marshal(struct {
			State  petState `json:"state"`
			Action string   `json:"action"`
		}{test.state, test.action})
		if err != nil {
			t.Fatal(err)
		}
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/pet/action", bytes.NewReader(body)))
		if recorder.Code != test.status {
			t.Errorf("action %s: got status %d, want %d", test.action, recorder.Code, test.status)
		}
	}
}

func TestEmbeddedGame(t *testing.T) {
	for _, path := range []string{"/", "/app.js", "/style.css", "/art/nutravet-logo.png", "/art/pet_idle_0.png", "/art/pet_walk_1.png", "/art/pet_walk_2.png", "/art/vetpractice.jpeg", "/art/clinic/nurse_0.png", "/art/clinic/nurse_1.png"} {
		recorder := httptest.NewRecorder()
		newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 {
			t.Errorf("%s: status %d, body length %d", path, recorder.Code, recorder.Body.Len())
		}
	}
}

func TestSicknessFramesEmbedded(t *testing.T) {
	for _, path := range []string{
		"/art/sick1.png",
		"/art/sick2.png",
		"/art/sick3.png",
		"/art/sick4.png",
		"/art/sick5.png",
		"/art/sick6.png",
	} {
		recorder := httptest.NewRecorder()
		newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 {
			t.Errorf("%s: status %d, body length %d", path, recorder.Code, recorder.Body.Len())
		}
	}
}

func TestAnimationAssetsAreCacheable(t *testing.T) {
	for _, test := range []struct {
		path, cache string
	}{
		{"/art/pet_idle_0.png", "public, max-age=3600"},
		{"/api/pet", "no-store"},
	} {
		recorder := httptest.NewRecorder()
		newHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
		if got := recorder.Header().Get("Cache-Control"); got != test.cache {
			t.Errorf("%s cache control = %q, want %q", test.path, got, test.cache)
		}
	}
}
