package storage

import (
	"context"
	"database/sql"
	"fmt"
	"landing-backend/internal/models"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func NewDB(dbURI string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbURI)

	if err != nil {
		return nil, fmt.Errorf("Ошибка открытия БД: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Ошибка подключения к БД: %w", err)
	}
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("Ошибка создания таблиц: %w", err)
	}
	log.Println("Подключение к PostgreSQL успешно, таблицы готовы")
	return db, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS leads (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS photos (
			id SERIAL PRIMARY KEY,
			filename TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
		);`,
	}
	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}
	return nil
}

func (s *PostgresStorage) CreateLead(ctx context.Context, lead models.Lead) error {
	query := `INSERT INTO leads (name, phone, description) VALUES ($1, $2, $3)`
	_, err := s.db.ExecContext(ctx, query, lead.Name, lead.Phone, lead.Description)
	if err != nil {
		return fmt.Errorf("не удалось сохранить заявку: %w", err)
	}
	return nil
}

func (s *PostgresStorage) CreatePhoto(ctx context.Context, photo models.Photo) (int64, error) {
	query := `INSERT INTO photos (filename) VALUES ($1) RETURNING id`
	var id int64
	err := s.db.QueryRowContext(ctx, query, photo.Filename).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("Не удалось сохранить фото: %w", err)
	}
	return id, nil
}

func (s *PostgresStorage) ListPhotos(ctx context.Context) ([]models.Photo, error) {
	query := `SELECT id, filename, created_at FROM photos ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Не удалось получить список фото: %w", err)
	}
	defer rows.Close()

	var photos []models.Photo
	for rows.Next() {
		var p models.Photo
		if err := rows.Scan(&p.ID, &p.Filename, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("Ошибка чтения строки: %w", err)
		}
		photos = append(photos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Ошибка при обходе строк: %w", err)
	}
	return photos, nil
}

func (s *PostgresStorage) DeletePhoto(ctx context.Context, id int64) error {
	query := `DELETE FROM photos WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Не удалось удалить фото: %w", err)
	}
	return nil
}

func (s *PostgresStorage) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT id, username, password_hash FROM users WHERE username = $1`
	var u models.User
	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Username, &u.PasswordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("Ошибка поиска пользователя: %w", err)
	}
	return &u, nil
}
func (s *PostgresStorage) CreateUser(ctx context.Context, user models.User) error {
	query := `INSERT INTO users(username, password_hash) VALUES ($1, $2)`
	_, err := s.db.ExecContext(ctx, query, user.Username, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("Не удалось создать пользователя: %w", err)
	}
	return nil
}
