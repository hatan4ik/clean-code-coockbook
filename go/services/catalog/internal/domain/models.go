package domain

import (
	"errors"
	"strings"
)

var (
	ErrInvalidProductID   = errors.New("invalid product id")
	ErrInvalidProductName = errors.New("invalid product name")
	ErrInvalidMoney       = errors.New("invalid money")
)

// Money stores a currency amount in its smallest unit. Floating point is not
// suitable for prices because it cannot represent most decimal fractions exactly.
type Money struct {
	Cents    int64
	Currency string
}

func NewMoney(cents int64, currency string) (Money, error) {
	normalizedCurrency := strings.ToUpper(strings.TrimSpace(currency))
	if cents < 0 || len(normalizedCurrency) != 3 {
		return Money{}, ErrInvalidMoney
	}
	for _, character := range normalizedCurrency {
		if character < 'A' || character > 'Z' {
			return Money{}, ErrInvalidMoney
		}
	}
	return Money{Cents: cents, Currency: normalizedCurrency}, nil
}

// Product is a framework-free, validated domain model.
type Product struct {
	ID    string
	Name  string
	Price Money
}

func NewProduct(id, name string, price Money) (*Product, error) {
	normalizedID := strings.TrimSpace(id)
	if normalizedID == "" {
		return nil, ErrInvalidProductID
	}
	normalizedName := strings.TrimSpace(name)
	if normalizedName == "" {
		return nil, ErrInvalidProductName
	}
	return &Product{ID: normalizedID, Name: normalizedName, Price: price}, nil
}
