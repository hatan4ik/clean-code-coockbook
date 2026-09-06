package core

import (
	"context"

	"clean_go_system/internal/domain"
)

// UserRepository is the application port required by UserService.
// Keeping it beside its consumer prevents infrastructure details leaking into
// the domain and keeps the dependency surface minimal.
type UserRepository interface {
	Save(ctx context.Context, user domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}
