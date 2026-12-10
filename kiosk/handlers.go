package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

//go:embed web/*
var assets embed.FS

const maxJSONBodyBytes = 4096

type answerRequest struct {
	QuestionID string `json:"questionId"`
	Product    string `json:"product"`
}

type clinicGuessRequest struct {
	PatientID string `json:"patientId"`
	Product   string `json:"product"`
}

type clinicPatientDTO struct {
	ID      string `json:"id"`
	Species string `json:"species"`
	Name    string `json:"name"`
	Sprite  string `json:"sprite"`
	Symptom string `json:"symptom"`
	Hint    string `json:"hint"`
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/pet", handleGetPet)
	mux.HandleFunc("/api/products", handleGetProducts)
	mux.HandleFunc("/api/pet/action", handlePetAction)
	mux.HandleFunc("/api/questions", handleGetQuestions)
	mux.HandleFunc("/api/answer", handleAnswer)
	mux.HandleFunc("/api/clinic", handleGetClinic)
	mux.HandleFunc("/api/clinic/guess", handleClinicGuess)

	// error handling for embedding the web assets
	web, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(web)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/art/") {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func handleGetPet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, newDefaultPetState())
}

func handleGetProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, products)
}

func handlePetAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		State  *petState `json:"state"`
		Action string    `json:"action"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil || request.State == nil || !request.State.valid() {
		http.Error(w, "invalid pet state", http.StatusBadRequest)
		return
	}
	nextState, ok := careForPet(*request.State, request.Action)
	if !ok {
		http.Error(w, "unknown care action", http.StatusBadRequest)
		return
	}
	writeJSON(w, nextState)
}

func handleGetQuestions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, struct {
		Questions []question `json:"questions"`
		Products  []string   `json:"products"`
	}{questions, productNames()})
}

func handleAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request answerRequest
	if err := decodeStrictJSON(w, r, &request); err != nil {
		http.Error(w, "invalid answer request", http.StatusBadRequest)
		return
	}
	if _, ok := findProduct(request.Product); !ok {
		http.Error(w, "unknown product", http.StatusBadRequest)
		return
	}
	for _, q := range questions {
		if q.ID == request.QuestionID {
			writeJSON(w, struct {
				Correct     bool     `json:"correct"`
				Answers     []string `json:"answers"`
				Explanation string   `json:"explanation"`
			}{
				Correct:     matchesAnswer(q.answers, request.Product),
				Answers:     q.answers,
				Explanation: q.explanation,
			})
			return
		}
	}
	http.Error(w, "unknown question", http.StatusBadRequest)
}

func handleGetClinic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	clinicData := make([]clinicPatientDTO, len(clinicPatients))
	for i, p := range clinicPatients {
		clinicData[i] = clinicPatientDTO{
			ID:      p.ID,
			Species: p.Species,
			Name:    p.Name,
			Sprite:  p.Sprite,
			Symptom: p.Symptom,
			Hint:    p.Hint,
		}
	}
	writeJSON(w, struct {
		Patients []clinicPatientDTO `json:"patients"`
		Products []string           `json:"products"`
	}{clinicData, productNames()})
}

func handleClinicGuess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request clinicGuessRequest
	if err := decodeStrictJSON(w, r, &request); err != nil {
		http.Error(w, "invalid clinic guess request", http.StatusBadRequest)
		return
	}
	if _, ok := findProduct(request.Product); !ok {
		http.Error(w, "unknown product", http.StatusBadRequest)
		return
	}
	for _, patient := range clinicPatients {
		if patient.ID == request.PatientID {
			correct := matchesAnswer(patient.answers, request.Product)
			pointsDelta := 0
			var hint, explanation string
			var answers []string
			if correct {
				pointsDelta = 1
				explanation = patient.explanation
				answers = patient.answers
			} else {
				hint = patient.Hint
			}
			writeJSON(w, struct {
				Correct     bool     `json:"correct"`
				PointsDelta int      `json:"pointsDelta"`
				Hint        string   `json:"hint,omitempty"`
				Explanation string   `json:"explanation,omitempty"`
				Answers     []string `json:"answers,omitempty"`
			}{
				Correct:     correct,
				PointsDelta: pointsDelta,
				Hint:        hint,
				Explanation: explanation,
				Answers:     answers,
			})
			return
		}
	}
	http.Error(w, "unknown patient", http.StatusBadRequest)
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("writing response: %v", err)
	}
}
