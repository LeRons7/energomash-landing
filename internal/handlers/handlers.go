package handlers

import (
	"context"
	"encoding/json"
	"landing-backend/internal/models"
	"landing-backend/internal/notifier"
	"landing-backend/internal/storage"
	"log"
	"net/http"
)

type Handler struct {
	store    storage.Storage
	notifier notifier.Notifier
}

type CreateLeadRequest struct {
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
}

func New(store storage.Storage, n notifier.Notifier) *Handler {
	return &Handler{
		store:    store,
		notifier: n,
	}
}

func (h *Handler) CreateLead(w http.ResponseWriter, r *http.Request) {
	var req CreateLeadRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, `{"error": "Неверный формат данных"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Phone == "" {
		http.Error(w, `{"error":"Имя и телефон обязательны"}`, http.StatusBadRequest)
		return
	}
	lead := models.Lead{
		Name:        req.Name,
		Phone:       req.Phone,
		Description: req.Description,
	}

	err = h.store.CreateLead(r.Context(), lead)
	if err != nil {
		http.Error(w, `{"error": "Ошибка сервера при сохранении"}`, http.StatusInternalServerError)
		return
	}
	go func() {
		if err := h.notifier.Notify(context.Background(), lead); err != nil {
			log.Printf("Ошибка отправки уведомления: %v", err)
		}
	}()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"Status": "ok"}`))
}
