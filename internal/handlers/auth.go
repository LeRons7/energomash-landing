package handlers

import (
	"context"
	"landing-backend/internal/models"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) SeedAdmin(ctx context.Context, username, password string) error {
	user, err := h.store.GetUserByUsername(ctx, username)
	if err != nil {
		return err
	}

	if user != nil {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	newUser := models.User{
		Username:     username,
		PasswordHash: string(hash),
	}

	err = h.store.CreateUser(ctx, newUser)
	if err != nil {
		return err
	}

	log.Printf("Администратор '%s' успешно создан", username)
	return nil
}
