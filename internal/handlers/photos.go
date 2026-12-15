package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"landing-backend/internal/models"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, `{"error": "Файл слишком большой или неверный формат"}`, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, `{"error": "Файл не найден в поле 'photo'}`, http.StatusBadRequest)
		return
	}

	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		http.Error(w, `{"error": "Разрешены только JPG, PNG, и WEBP"}`, http.StatusBadRequest)
		return
	}
	newFilename := generateRandomString(16) + ext
	savePath := filepath.Join("uploads", newFilename)

	dst, err := os.Create(savePath)
	if err != nil {
		http.Error(w, `{"error": "Ошибка сервера при сохранении файла"}`, http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, `{"error": "Ошибка при копировании файла"}`, http.StatusInternalServerError)
		return
	}

	photo := models.Photo{Filename: newFilename}
	_, err = h.store.CreatePhoto(r.Context(), photo)
	if err != nil {
		os.Remove(savePath)
		http.Error(w, `{"error": "Ошибка базы данных"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(`{"status": "ok", "filename": "%s"}`, newFilename)))
}

func generateRandomString(length int) string {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "fallback_name"
	}
	return hex.EncodeToString(b)
}

func (h *Handler) ListPhotos(w http.ResponseWriter, r *http.Request) {
	photos, err := h.store.ListPhotos(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Ошибка при получении фото"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if photos == nil {
		w.Write([]byte(`[]`))
		return
	}
	json.NewEncoder(w).Encode(photos)
}

func (h *Handler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Неверный ID"}`, http.StatusBadRequest)
		return
	}

	photos, err := h.store.ListPhotos(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Ошибка базы данных"}`, http.StatusInternalServerError)
		return
	}

	var filename string
	for _, p := range photos {
		if p.ID == id {
			filename = p.Filename
			break
		}
	}

	if filename == "" {
		http.Error(w, `{"error": "Фото не найдено"}`, http.StatusNotFound)
		return
	}

	err = h.store.DeletePhoto(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"Ошибка при удалении из БД"}`, http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join("uploads", filename)
	err = os.Remove(filePath)
	if err != nil {
		log.Printf("Не удалось удалить файл с диска: %v", err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
