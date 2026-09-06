package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"clean_go_system/internal/core"
	"clean_go_system/internal/domain"
)

type Handler struct {
	userService UserRegistrar
	emailQueue  WelcomeEmailQueue
}

// UserRegistrar is the HTTP layer's narrow application port.
type UserRegistrar interface {
	Register(ctx context.Context, email, username string) (*domain.User, error)
}

// WelcomeEmailQueue keeps the transport layer independent of a specific pool.
type WelcomeEmailQueue interface {
	Enqueue(ctx context.Context, job core.EmailJob) error
}

func NewHandler(userService UserRegistrar, emailQueue WelcomeEmailQueue) *Handler {
	return &Handler{
		userService: userService,
		emailQueue:  emailQueue,
	}
}

type registerRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type registerResponse struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var payload registerRequest
	if err := decoder.Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	user, err := h.userService.Register(ctx, payload.Email, payload.Username)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, domain.ErrInvalidEmail) || errors.Is(err, domain.ErrInvalidUsername) {
			status = http.StatusBadRequest
		} else if errors.Is(err, domain.ErrUserExists) {
			status = http.StatusConflict
		}
		http.Error(w, err.Error(), status)
		return
	}

	if err := h.emailQueue.Enqueue(ctx, core.EmailJob{Email: user.Email, Body: "welcome aboard"}); err != nil {
		// Registration is already durable. In a production system this handoff is
		// backed by an outbox; do not lie by turning it into a registration error.
		log.Printf("welcome email was not enqueued: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(registerResponse{
		ID:       user.ID.String(),
		Email:    user.Email,
		Username: user.Username,
	}); err != nil {
		log.Printf("write register response: %v", err)
	}
}
