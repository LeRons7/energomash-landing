package storage

import (
	"context"
	"landing-backend/internal/models"
)

type Storage interface {
	CreateLead(ctx context.Context, lead models.Lead) error
	CreatePhoto(ctx context.Context, photo models.Photo) (int64, error)
	ListPhotos(ctx context.Context) ([]models.Photo, error)
	DeletePhoto(ctx context.Context, id int64) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	CreateUser(ctx context.Context, user models.User) error
}
