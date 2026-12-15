package config

import "os"

type Config struct {
	Port          string
	Env           string
	DB_URI        string
	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	EmailTo       string
	AdminUsername string
	AdminPassword string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
	}

	dbURI := os.Getenv("DATABASE_URL")
	if dbURI == "" {
		dbURI = os.Getenv("DB_URI")
	}
	if dbURI == "" {
		dbURI = "postgres://postgres:postgres@localhost:5432/landing_db?sslmode=disable"
	}

	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.mail.ru"
	}

	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "587"
	}

	smtpUser := os.Getenv("SMTP_USER")
	if smtpUser == "" {
		smtpUser = "klabukov-mikhail@mail.ru"
	}

	smtpPass := os.Getenv("SMTP_PASS")
	if smtpPass == "" {
		smtpPass = ""
	}

	emailTo := os.Getenv("EMAIL_TO")
	if emailTo == "" {
		emailTo = "oooenergomash@mail.ru"
	}

	adminUser := os.Getenv("ADMIN_USER")
	if adminUser == "" {
		adminUser = "admin"
	}

	adminPass := os.Getenv("ADMIN_PASS")
	if adminPass == "" {
		adminPass = ""
	}

	return &Config{
		Port:          port,
		Env:           env,
		DB_URI:        dbURI,
		SMTPHost:      smtpHost,
		SMTPPort:      smtpPort,
		SMTPUser:      smtpUser,
		SMTPPass:      smtpPass,
		EmailTo:       emailTo,
		AdminUsername: adminUser,
		AdminPassword: adminPass,
	}
}
