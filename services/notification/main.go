package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

type Message struct {
	UserID  string `json:"user_id"`
	Email   string `json:"email,omitempty"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

var (
	mu       sync.RWMutex
	messages = []Message{}
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func createMessage(w http.ResponseWriter, r *http.Request) {
	var msg Message
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil || msg.UserID == "" || msg.Subject == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mu.Lock()
	messages = append(messages, msg)
	mu.Unlock()
	w.WriteHeader(http.StatusAccepted)
}

func listMessages(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	mu.RLock()
	defer mu.RUnlock()
	if userID == "" {
		writeJSON(w, http.StatusOK, messages)
		return
	}
	out := []Message{}
	for _, m := range messages {
		if m.UserID == userID {
			out = append(out, m)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/notifications", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createMessage(w, r)
			return
		}
		if r.Method == http.MethodGet {
			listMessages(w, r)
			return
		}
		http.NotFound(w, r)
	})

	log.Println("notification service :8083")
	log.Fatal(http.ListenAndServe(":8083", mux))
}
