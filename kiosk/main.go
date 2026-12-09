package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed web/*
var assets embed.FS

type question struct {
	ID          string `json:"id"`
	Pet         string `json:"pet"`
	Scenario    string `json:"scenario"`
	Prompt      string `json:"prompt"`
	answers     []string
	explanation string
}

type product struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Animation   string   `json:"animation"`
	Conditions  []string `json:"conditions"`
	Image       string   `json:"image"`
}

var conditions = []string{
	"skin", "cognitive", "digestive", "liver", "dental",
	"stress", "renal", "joint", "urinary", "mobility",
}

var products = []product{
	{"nutraquin", "Helps with aiding mobility and flexibility.", "play", []string{"mobility"}, "/products/nutraquin.png"},
	{"nutraquin advanced", "Helps with aiding mobility, flexibility and joint structure.", "play", []string{"mobility", "joint"}, "/products/nutraquinadv.png"},
	{"nutrcys", "Provides support for urinary tract function.", "play", []string{"urinary"}, "/products/nutrcys.png"},
	{"nutramed", "Soothes stiff joints, aids liver health and recovery.", "play", []string{"joint", "liver"}, "/products/nutramed.png"},
	{"nutraren", "Helps with supporting healthy renal and kidney function.", "play", []string{"renal"}, "/products/nutraren.png"},
	{"nutracalm", "Reduces stress and anxiety.", "rest", []string{"stress"}, "/products/nutracalm.png"},
	{"nutraplaque", "Reduces plaque, tartar and bad breath.", "wash", []string{"dental"}, "/products/nutraplaque.png"},
	{"nutramarin", "Supports optimum liver health.", "feed", []string{"liver"}, "/products/nutramarin.png"},
	{"nutramarin advanced", "Supports optimum liver health.", "feed", []string{"liver"}, "/products/nutramarin.png"},
	{"nutrabio", "Aids digestive function and improves stool consistency.", "play", []string{"digestive"}, "/products/nutrabio.png"},
	{"nutracoat", "Calms and soothes dry, flaky and sensitive skin.", "play", []string{"skin"}, "/products/nutracoat.png"},
	{"Nutramind", "Aids brain, mental and cognitive function.", "play", []string{"cognitive"}, "/products/nutramind.png"},
}

func findProduct(name string) (product, bool) {
	for _, p := range products {
		if p.Name == name {
			return p, true
		}
	}
	return product{}, false
}

var questions = []question{
	{
		ID: "mobility", Pet: "Milo",
		Scenario:    "Milo's owner wants to learn about mobility and flexibility support.",
		Prompt:      "Which product is described as aiding mobility and flexibility?",
		answers:     []string{"nutraquin", "nutraquin advanced"},
		explanation: "nutraquin is described as helping to aid mobility and flexibility. nutraquin advanced also supports mobility and flexibility, with joint structure included in its description.",
	},
	{
		ID: "joint-structure", Pet: "Poppy",
		Scenario:    "Poppy's owner asks about mobility, flexibility and joint structure.",
		Prompt:      "Which product's description includes all three?",
		answers:     []string{"nutraquin advanced"},
		explanation: "nutraquin advanced is described as aiding mobility, flexibility and joint structure. nutraquin also aids mobility and flexibility.",
	},
	{
		ID: "urinary", Pet: "Alfie",
		Scenario:    "Alfie's owner asks about support for urinary tract function.",
		Prompt:      "Which product matches this description?",
		answers:     []string{"nutrcys"},
		explanation: "nutrcys is described as providing support for urinary tract function.",
	},
	{
		ID: "recovery", Pet: "Daisy",
		Scenario:    "Daisy's owner wants to learn about a product described for stiff joints, liver health and recovery.",
		Prompt:      "Which product brings these benefits together?",
		answers:     []string{"nutramed"},
		explanation: "nutramed is described as soothing stiff joints and aiding liver health and recovery. Other products in the range also mention joint or mobility support.",
	},
	{
		ID: "renal", Pet: "Biscuit",
		Scenario:    "Biscuit's owner asks about support for healthy renal and kidney function.",
		Prompt:      "Which product matches this description?",
		answers:     []string{"nutraren"},
		explanation: "nutraren is described as helping to support healthy renal and kidney function.",
	},
	{
		ID: "calm", Pet: "Luna",
		Scenario:    "Luna's owner asks about a product described for stress and anxiety.",
		Prompt:      "Which product matches this description?",
		answers:     []string{"nutracalm"},
		explanation: "nutracalm is described as reducing stress and anxiety.",
	},
	{
		ID: "dental", Pet: "Charlie",
		Scenario:    "Charlie's owner asks about plaque, tartar and bad breath.",
		Prompt:      "Which product is described as reducing these?",
		answers:     []string{"nutraplaque"},
		explanation: "nutraplaque is described as reducing plaque, tartar and bad breath.",
	},
	{
		ID: "liver", Pet: "Ruby",
		Scenario:    "Ruby's owner asks about support for optimum liver health.",
		Prompt:      "Which product is described in those terms?",
		answers:     []string{"nutramarin", "nutramarin advanced"},
		explanation: "Both nutramarin and nutramarin advanced are described as supporting optimum liver health. nutramed is also described as aiding liver health.",
	},
	{
		ID: "digestive", Pet: "Archie",
		Scenario:    "Archie's owner asks about digestive function and stool consistency.",
		Prompt:      "Which product matches this description?",
		answers:     []string{"nutrabio"},
		explanation: "nutrabio is described as aiding digestive function and improving stool consistency.",
	},
	{
		ID: "skin", Pet: "Bella",
		Scenario:    "Bella's owner asks about dry, flaky and sensitive skin.",
		Prompt:      "Which product is described as calming and soothing it?",
		answers:     []string{"nutracoat"},
		explanation: "nutracoat is described as calming and soothing dry, flaky and sensitive skin.",
	},
	{
		ID: "cognitive", Pet: "Teddy",
		Scenario:    "Teddy's owner asks about brain, mental and cognitive function.",
		Prompt:      "Which product matches this description?",
		answers:     []string{"Nutramind"},
		explanation: "Nutramind is described as aiding brain, mental and cognitive function.",
	},
}

type answerRequest struct {
	QuestionID string `json:"questionId"`
	Product    string `json:"product"`
}

type petState map[string]int

func adjust(value, delta int) int {
	value += delta
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func (p petState) valid() bool {
	if len(p) != len(conditions) {
		return false
	}
	for _, condition := range conditions {
		value, ok := p[condition]
		if !ok || value < 0 || value > 100 {
			return false
		}
	}
	return true
}

func careForPet(p petState, action string) (petState, bool) {
	if action == "tick" {
		for _, condition := range conditions {
			p[condition] = adjust(p[condition], -2)
		}
		return p, true
	}
	product, ok := findProduct(action)
	if !ok {
		return p, false
	}
	for _, condition := range product.Conditions {
		p[condition] = adjust(p[condition], 20)
	}
	return p, true
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/pet", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		state := make(petState, len(conditions))
		for _, condition := range conditions {
			state[condition] = 60
		}
		writeJSON(w, state)
	})
	mux.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, products)
	})
	mux.HandleFunc("/api/pet/action", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var request struct {
			State  *petState `json:"state"`
			Action string    `json:"action"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil || request.State == nil || !request.State.valid() {
			http.Error(w, "invalid pet state", http.StatusBadRequest)
			return
		}
		state, ok := careForPet(*request.State, request.Action)
		if !ok {
			http.Error(w, "unknown care action", http.StatusBadRequest)
			return
		}
		writeJSON(w, state)
	})
	mux.HandleFunc("/api/questions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		names := make([]string, 0, len(products))
		for _, product := range products {
			names = append(names, product.Name)
		}
		writeJSON(w, struct {
			Questions []question `json:"questions"`
			Products  []string   `json:"products"`
		}{questions, names})
	})
	mux.HandleFunc("/api/answer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var request answerRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "invalid answer request", http.StatusBadRequest)
			return
		}
		if _, ok := findProduct(request.Product); !ok {
			http.Error(w, "unknown product", http.StatusBadRequest)
			return
		}
		for _, q := range questions {
			if q.ID == request.QuestionID {
				correct := false
				for _, answer := range q.answers {
					if request.Product == answer {
						correct = true
						break
					}
				}
				writeJSON(w, struct {
					Correct     bool     `json:"correct"`
					Answers     []string `json:"answers"`
					Explanation string   `json:"explanation"`
				}{correct, q.answers, q.explanation})
				return
			}
		}
		http.Error(w, "unknown question", http.StatusBadRequest)
	})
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

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("writing response: %v", err)
	}
}

// for local hosting
/*func main() {
	port := flag.Int("port", 8080, "local kiosk server port")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}
	address := net.JoinHostPort("127.0.0.1", fmt.Sprint(*port))
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Nutragotchi available at http://%s", address)
	log.Fatal(server.ListenAndServe())
}*/

// for web hosting
/*func main() {
	portFlag := flag.Int("port", 8080, "local kiosk server port")
	flag.Parse()

	port := *portFlag
	if envPort := strings.TrimSpace(os.Getenv("PORT")); envPort != "" {
		parsed, err := strconv.Atoi(envPort)
		if err != nil {
			log.Fatalf("invalid PORT environment variable %q: %v", envPort, err)
		}
		port = parsed
	}

	if port < 1 || port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}

	address := net.JoinHostPort("", strconv.Itoa(port))
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Nutragotchi listening on %s (local: http://127.0.0.1:%d)", address, port)
	log.Fatal(server.ListenAndServe())
}*/

// for local and render deployment
func main() {
	portFlag := flag.Int("port", 8080, "local kiosk server port")
	hostFlag := flag.String("host", "", "optional host override (defaults to 127.0.0.1 locally, or all interfaces when PORT is set)")
	flag.Parse()

	host := "127.0.0.1"
	port := *portFlag
	boundToEnvPort := false

	if envPort := strings.TrimSpace(os.Getenv("PORT")); envPort != "" {
		parsed, err := strconv.Atoi(envPort)
		if err != nil {
			log.Fatalf("invalid PORT environment variable %q: %v", envPort, err)
		}
		port = parsed
		host = "" // Listen on all interfaces for Render / cloud reverse proxies
		boundToEnvPort = true
	}

	if *hostFlag != "" {
		host = *hostFlag
	} else if !boundToEnvPort && strings.TrimSpace(os.Getenv("NUTRAGOTCHI_HOST")) != "" {
		host = strings.TrimSpace(os.Getenv("NUTRAGOTCHI_HOST"))
	}

	if port < 1 || port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}

	address := net.JoinHostPort(host, strconv.Itoa(port))
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if host == "" {
		log.Printf("Nutragotchi listening on all interfaces port %d (%s)", port, address)
	} else {
		log.Printf("Nutragotchi available at http://%s", address)
	}
	log.Fatal(server.ListenAndServe())
}