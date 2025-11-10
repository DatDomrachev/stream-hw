package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Account struct {
	UserID  string  `json:"user_id"`
	Balance float64 `json:"balance"`
}

var (
	mu       sync.RWMutex
	accounts = map[string]*Account{}
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func createAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if _, ok := accounts[req.UserID]; !ok {
		accounts[req.UserID] = &Account{UserID: req.UserID, Balance: 0}
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func deposit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string  `json:"user_id"`
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" || req.Amount < 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	acc, ok := accounts[req.UserID]
	if !ok {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	acc.Balance += req.Amount
	writeJSON(w, http.StatusOK, acc)
}

func charge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string  `json:"user_id"`
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" || req.Amount < 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	acc, ok := accounts[req.UserID]
	if !ok {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	if acc.Balance < req.Amount {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "insufficient_funds"})
		return
	}
	acc.Balance -= req.Amount
	writeJSON(w, http.StatusOK, acc)
}

func getAccount(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		http.NotFound(w, r)
		return
	}
	userID := parts[2]
	mu.RLock()
	defer mu.RUnlock()
	acc, ok := accounts[userID]
	if !ok {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/billing/accounts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createAccount(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/billing/accounts/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getAccount(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/billing/deposit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			deposit(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/billing/charge", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			charge(w, r)
			return
		}
		http.NotFound(w, r)
	})

	log.Println("billing service :8082")
	log.Fatal(http.ListenAndServe(":8082", mux))
}
