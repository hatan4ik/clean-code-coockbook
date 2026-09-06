package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"clean_go_system/internal/domain"
)

type stubUserRepository struct {
	user        *domain.User
	lookupErr   error
	saveErr     error
	saveCalls   int
	lookupCalls int
}

func (repository *stubUserRepository) Save(_ context.Context, user domain.User) error {
	repository.saveCalls++
	repository.user = &user
	return repository.saveErr
}

func (repository *stubUserRepository) GetByEmail(_ context.Context, _ string) (*domain.User, error) {
	repository.lookupCalls++
	if repository.lookupErr != nil {
		return nil, repository.lookupErr
	}
	if repository.user == nil {
		return nil, domain.ErrUserNotFound
	}
	return repository.user, nil
}

func TestUserServiceRegisterNormalizesAndPersistsUser(t *testing.T) {
	expectedTime := time.Date(2026, 9, 6, 10, 30, 0, 0, time.FixedZone("IST", 3*60*60))
	repository := &stubUserRepository{}
	service, err := NewUserService(repository, func() time.Time { return expectedTime })
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	user, err := service.Register(context.Background(), " USER@Example.COM ", " User_Name ")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	if user.Email != "user@example.com" || user.Username != "user_name" {
		t.Fatalf("user was not normalized: %#v", user)
	}
	if !user.CreatedAt.Equal(expectedTime.UTC()) {
		t.Fatalf("created at = %s, want %s", user.CreatedAt, expectedTime.UTC())
	}
	if repository.saveCalls != 1 {
		t.Fatalf("save calls = %d, want 1", repository.saveCalls)
	}
}

func TestUserServiceRegisterUsesSentinelForDuplicates(t *testing.T) {
	priceTime := time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	existing, err := domain.NewUser("user@example.com", "user", priceTime)
	if err != nil {
		t.Fatalf("create existing user: %v", err)
	}
	service, err := NewUserService(&stubUserRepository{user: &existing}, time.Now)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	_, err = service.Register(context.Background(), "user@example.com", "another_user")
	if !errors.Is(err, domain.ErrUserExists) {
		t.Fatalf("error = %v, want ErrUserExists", err)
	}
}

func TestUserServiceRegisterPreservesCanceledContext(t *testing.T) {
	repository := &stubUserRepository{}
	service, err := NewUserService(repository, time.Now)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}
	requestContext, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = service.Register(requestContext, "user@example.com", "username")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context canceled", err)
	}
	if repository.lookupCalls != 0 || repository.saveCalls != 0 {
		t.Fatal("repository was called after context cancellation")
	}
}
