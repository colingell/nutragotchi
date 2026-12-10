package main

/*
	For testing the kiosk application:
	cd kiosk
	go mod init nutravet-game
	go test -v ./...
*/

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// assertEmbeddedAssetsOK checks that the given paths are served correctly by the handler.
func assertEmbeddedAssetsOK(t *testing.T, handler http.Handler, paths []string) {
	t.Helper()
	for _, path := range paths {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 {
			t.Errorf("%s: status %d, body length %d", path, recorder.Code, recorder.Body.Len())
		}
	}
}

// TestQuestionsAndAnswers tests the /api/questions and /api/answer endpoints.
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

// TestProductsIncludeEmbeddedImages tests that all products have embedded images and that they are served correctly.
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
	for _, prod := range response {
		if prod.Image == "" {
			t.Errorf("%s has no image", prod.Name)
			continue
		}
		assertEmbeddedAssetsOK(t, handler, []string{prod.Image})
	}
}

// TestInvalidRequests tests that invalid requests to the API endpoints return the appropriate status codes.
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
		{http.MethodPost, "/api/answer", `{"questionId":"mobility","product":"nutraquin","extra":1}`, http.StatusBadRequest},
	}
	for _, test := range tests {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, bytes.NewBufferString(test.body)))
		if recorder.Code != test.status {
			t.Errorf("%s %s: got %d, want %d", test.method, test.path, recorder.Code, test.status)
		}
	}
}

// TestOverlappingProducts tests that overlapping products are accepted for the corresponding questions.
func TestOverlappingProducts(t *testing.T) {
	handler := newHandler()
	tests := map[string][]string{
		"mobility": {"nutraquin", "nutraquin advanced"},
		"liver":    {"nutramarin", "nutramarin advanced"},
	}
	for question, options := range tests {
		for _, prod := range options {
			body, err := json.Marshal(answerRequest{QuestionID: question, Product: prod})
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/answer", bytes.NewReader(body)))
			var result struct {
				Correct bool `json:"correct"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusOK || !result.Correct {
				t.Errorf("%s should be accepted for %s, got %d: %s", prod, question, recorder.Code, recorder.Body.String())
			}
		}
	}
}

// TestProductActions tests that each product has the correct associated actions and conditions.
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
			if state[condition] != 60 {
				t.Errorf("%s: input mutated for %s = %d, want 60", test.name, condition, state[condition])
			}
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

// TestPetDecayAndBounds tests that the pet's conditions decay correctly over time and that the values are bounded between 0 and 100.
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

// TestPetEndpoints tests the /api/pet endpoint for retrieving the pet's state and performing actions.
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

// TestConcurrentPetRequests uses goroutines to exercise concurrent handler requests.
func TestConcurrentPetRequests(t *testing.T) {
	handler := newHandler()
	const requestCount = 8
	statuses := make(chan int, requestCount)

	for i := 0; i < requestCount; i++ {
		go func() {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pet", nil))
			statuses <- recorder.Code
		}()
	}

	for i := 0; i < requestCount; i++ {
		if status := <-statuses; status != http.StatusOK {
			t.Errorf("concurrent pet request status = %d, want %d", status, http.StatusOK)
		}
	}
}

// TestClinicEndpointsAndGuesses tests the /api/clinic endpoint for retrieving clinic data and submitting guesses.
func TestClinicEndpointsAndGuesses(t *testing.T) {
	handler := newHandler()

	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/clinic", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("clinic status = %d", getRec.Code)
	}
	if bytes.Contains(getRec.Body.Bytes(), []byte(`"answers"`)) || bytes.Contains(getRec.Body.Bytes(), []byte(`"explanation"`)) {
		t.Fatal("clinic response leaked answers or explanations")
	}

	var clinicResp struct {
		Patients []clinicPatientDTO `json:"patients"`
		Products []string           `json:"products"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &clinicResp); err != nil {
		t.Fatal(err)
	}
	if len(clinicResp.Patients) != len(clinicPatients) || len(clinicResp.Products) != len(products) {
		t.Fatalf("got %d patients and %d products", len(clinicResp.Patients), len(clinicResp.Products))
	}

	okBody, err := json.Marshal(clinicGuessRequest{PatientID: "corgi", Product: "nutraquin"})
	if err != nil {
		t.Fatal(err)
	}
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, httptest.NewRequest(http.MethodPost, "/api/clinic/guess", bytes.NewReader(okBody)))
	if okRec.Code != http.StatusOK {
		t.Fatalf("correct guess status = %d", okRec.Code)
	}
	var okResult struct {
		Correct     bool     `json:"correct"`
		PointsDelta int      `json:"pointsDelta"`
		Explanation string   `json:"explanation"`
		Answers     []string `json:"answers"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &okResult); err != nil {
		t.Fatal(err)
	}
	if !okResult.Correct || okResult.PointsDelta != 1 || okResult.Explanation == "" || len(okResult.Answers) == 0 {
		t.Fatalf("unexpected correct guess response: %+v", okResult)
	}

	badBody, err := json.Marshal(clinicGuessRequest{PatientID: "corgi", Product: "nutraplaque"})
	if err != nil {
		t.Fatal(err)
	}
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, httptest.NewRequest(http.MethodPost, "/api/clinic/guess", bytes.NewReader(badBody)))
	if badRec.Code != http.StatusOK {
		t.Fatalf("incorrect guess status = %d", badRec.Code)
	}
	var badResult struct {
		Correct     bool   `json:"correct"`
		PointsDelta int    `json:"pointsDelta"`
		Hint        string `json:"hint"`
	}
	if err := json.Unmarshal(badRec.Body.Bytes(), &badResult); err != nil {
		t.Fatal(err)
	}
	if badResult.Correct || badResult.PointsDelta != 0 || badResult.Hint == "" {
		t.Fatalf("unexpected incorrect guess response: %+v", badResult)
	}
}

// TestClinicInvalidRequests tests that invalid requests to the /api/clinic/guess endpoint return the appropriate status codes.
func TestClinicInvalidRequests(t *testing.T) {
	handler := newHandler()
	tests := []struct {
		method, path, body string
		status             int
	}{
		{http.MethodPost, "/api/clinic", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/clinic/guess", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/clinic/guess", "not json", http.StatusBadRequest},
		{http.MethodPost, "/api/clinic/guess", `{"patientId":"corgi","product":"nutraquin","extra":1}`, http.StatusBadRequest},
		{http.MethodPost, "/api/clinic/guess", `{"patientId":"missing","product":"nutraquin"}`, http.StatusBadRequest},
		{http.MethodPost, "/api/clinic/guess", `{"patientId":"corgi","product":"missing"}`, http.StatusBadRequest},
	}
	for _, test := range tests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(test.method, test.path, bytes.NewBufferString(test.body)))
		if rec.Code != test.status {
			t.Errorf("%s %s (%s): got %d, want %d", test.method, test.path, test.body, rec.Code, test.status)
		}
	}
}

// TestEmbeddedGame tests that the embedded game assets are served correctly.
func TestEmbeddedGame(t *testing.T) {
	assertEmbeddedAssetsOK(t, newHandler(), []string{
		"/", "/app.js", "/style.css",
		"/art/nutravet-logo.png", "/art/pet_idle_0.png", "/art/pet_walk_1.png",
		"/art/pet_walk_2.png", "/art/vetpractice.jpeg", "/art/clinic/nurse_0.png",
		"/art/clinic/nurse_1.png",
	})
}

// TestSicknessFramesEmbedded tests that the sickness frame assets are served correctly.
func TestSicknessFramesEmbedded(t *testing.T) {
	assertEmbeddedAssetsOK(t, newHandler(), []string{
		"/art/sick1.png", "/art/sick2.png", "/art/sick3.png",
		"/art/sick4.png", "/art/sick5.png", "/art/sick6.png",
	})
}

// TestAnimationAssetsAreCacheable tests that the animation assets have the correct cache control headers.
func TestAnimationAssetsAreCacheable(t *testing.T) {
	handler := newHandler()
	for _, test := range []struct {
		path, cache string
	}{
		{"/art/pet_idle_0.png", "public, max-age=3600"},
		{"/api/pet", "no-store"},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
		if got := recorder.Header().Get("Cache-Control"); got != test.cache {
			t.Errorf("%s cache control = %q, want %q", test.path, got, test.cache)
		}
	}
}
