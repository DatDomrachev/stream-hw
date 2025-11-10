package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type Order struct {
	ID     string  `json:"order_id"`
	UserID string  `json:"user_id"`
	Price  float64 `json:"price"`
	Status string  `json:"status"` // PAID | REJECTED
}

var (
	mu     sync.RWMutex
	orders = map[string]Order{}
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func notify(userID, subject, body string) {
	msg, _ := json.Marshal(map[string]any{
		"user_id": userID,
		"subject": subject,
		"body":    body,
	})
	resp, err := http.Post("http://notification:8083/notifications", "application/json", bytes.NewReader(msg))
	if err != nil {
		log.Println("notify error:", err)
		return
	}
	_ = resp.Body.Close()
}

func charge(userID string, amount float64) (ok bool) {
	req, _ := json.Marshal(map[string]any{"user_id": userID, "amount": amount})
	resp, err := http.Post("http://billing:8082/billing/charge", "application/json", bytes.NewReader(req))
	if err != nil {
		log.Println("charge err:", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string  `json:"user_id"`
		Price  float64 `json:"price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" || req.Price < 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	o := Order{
		ID:     uuid.NewString(),
		UserID: req.UserID,
		Price:  req.Price,
		Status: "REJECTED",
	}

	if charge(req.UserID, req.Price) {
		o.Status = "PAID"
		notify(req.UserID, "Письмо счастья", "Ваш заказ оплачен. Ура!")
	} else {
		o.Status = "REJECTED"
		notify(req.UserID, "Письмо горя", "Недостаточно средств. Пополните счёт.")
	}

	mu.Lock()
	orders[o.ID] = o
	mu.Unlock()

	writeJSON(w, http.StatusCreated, o)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			createOrder(w, r)
			return
		}
		http.NotFound(w, r)
	})
	log.Println("order service :8084")
	log.Fatal(http.ListenAndServe(":8084", mux))
}
