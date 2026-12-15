package notifier

import (
	"context"
	"landing-backend/internal/models"
)

type Notifier interface {
	Notify(ctx context.Context, lead models.Lead) error
}
