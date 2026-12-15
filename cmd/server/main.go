package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"landing-backend/internal/config"
	"landing-backend/internal/handlers"
	"landing-backend/internal/middleware"
	"landing-backend/internal/notifier"
	"landing-backend/internal/storage"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	db, err := storage.NewDB(cfg.DB_URI)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	store := storage.NewPostgresStorage(db)
	emailNotifier := notifier.NewEmailNotifier(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPUser,
		cfg.SMTPPass,
		cfg.EmailTo,
	)
	h := handlers.New(store, emailNotifier)

	err = h.SeedAdmin(context.Background(), cfg.AdminUsername, cfg.AdminPassword)
	if err != nil {
		log.Printf("Предупреждение: не удалось создать админа: %v", err)
	}

	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./uploads"))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})
	mux.HandleFunc("POST /api/lead", h.CreateLead)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("GET /api/photos", h.ListPhotos)
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", fs))

	mux.Handle("POST /admin/photos", middleware.RequireAuth(http.HandlerFunc(h.UploadPhoto)))
	mux.Handle("DELETE /admin/photos/{id}", middleware.RequireAuth(http.HandlerFunc(h.DeletePhoto)))

	frontendFS := http.FileServer(http.Dir("./public"))
	mux.Handle("GET /", frontendFS)

	corsHandler := middleware.CORS(mux)

	fmt.Printf("Хост запущен по ссылке http://localhost:%s\n", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, corsHandler); err != nil {
		log.Fatalf("Ошибка здесь %v", err)
	}
}
