package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

// User is a domain entity. Its constructor enforces the invariants below.
type User struct {
	ID        uuid.UUID
	Email     string
	Username  string
	CreatedAt time.Time
}

// NewUser creates a valid user with normalized stable fields.
func NewUser(email, username string, now time.Time) (User, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	parsedEmail, err := mail.ParseAddress(normalizedEmail)
	if err != nil || parsedEmail.Address != normalizedEmail {
		return User{}, ErrInvalidEmail
	}

	normalizedUsername := strings.ToLower(strings.TrimSpace(username))
	if !validUsername(normalizedUsername) {
		return User{}, fmt.Errorf("%w: must be 3-30 characters, start with a letter, and use only letters, numbers, or underscores", ErrInvalidUsername)
	}

	return User{
		ID:        uuid.New(),
		Email:     normalizedEmail,
		Username:  normalizedUsername,
		CreatedAt: now.UTC(),
	}, nil
}

func validUsername(value string) bool {
	if len(value) < 3 || len(value) > 30 || value[len(value)-1] == '_' {
		return false
	}
	for index, character := range value {
		isLetter := character >= 'a' && character <= 'z'
		isDigit := character >= '0' && character <= '9'
		if (!isLetter && !isDigit && character != '_') || (index == 0 && !isLetter) {
			return false
		}
	}
	return true
}
