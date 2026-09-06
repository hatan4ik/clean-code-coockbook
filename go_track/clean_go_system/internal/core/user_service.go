package core

import (
	"context"
	"errors"
	"fmt"
	"time"

	"clean_go_system/internal/domain"
)

// UserService contains the business logic
type UserService struct {
	repo UserRepository
	now  func() time.Time
}

// NewUserService wires the use case to its port and clock dependency.
func NewUserService(repo UserRepository, now func() time.Time) (*UserService, error) {
	if repo == nil || now == nil {
		return nil, errors.New("user service dependencies must not be nil")
	}
	return &UserService{repo: repo, now: now}, nil
}

// Register handles the user creation flow.
func (s *UserService) Register(ctx context.Context, email, username string) (*domain.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrUserExists
	}

	newUser, err := domain.NewUser(email, username, s.now())
	if err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, newUser); err != nil {
		if errors.Is(err, domain.ErrUserExists) {
			return nil, domain.ErrUserExists
		}
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return &newUser, nil
}
