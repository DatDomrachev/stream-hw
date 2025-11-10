package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type User struct {
	ID    string `json:"user_id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

var (
	mu    sync.RWMutex
	users = map[string]User{}
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	u := User{ID: uuid.NewString(), Email: req.Email, Name: req.Name}

	mu.Lock()
	users[u.ID] = u
	mu.Unlock()

	body, _ := json.Marshal(map[string]string{"user_id": u.ID})
	resp, err := http.Post("http://billing:8082/billing/accounts", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode >= 300 {
		log.Println("billing account create failed:", err)
	}

	writeJSON(w, http.StatusCreated, map[string]string{"user_id": u.ID})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createUser(w, r)
			return
		}
		http.NotFound(w, r)
	})
	log.Println("user service :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
