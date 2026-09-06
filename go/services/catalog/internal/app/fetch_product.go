package app

import (
	"context"
	"errors"
	"fmt"

	"clean-code-cookbook/go/services/catalog/internal/domain"
)

// ProductReader is the use case's narrow read port. Concrete HTTP, gRPC, and
// database adapters can implement it without leaking into the application.
type ProductReader interface {
	FindByID(ctx context.Context, id string) (*domain.Product, error)
}

// FetchProduct is the catalog query use case.
type FetchProduct struct {
	reader ProductReader
}

func NewFetchProduct(reader ProductReader) (*FetchProduct, error) {
	if reader == nil {
		return nil, errors.New("product reader must not be nil")
	}
	return &FetchProduct{reader: reader}, nil
}

// Execute validates its boundary and preserves cancellation from its caller.
func (q *FetchProduct) Execute(ctx context.Context, id string) (*domain.Product, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, domain.ErrInvalidProductID
	}

	product, err := q.reader.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}
	if product == nil {
		return nil, fmt.Errorf("find product: %w", domain.ErrInvalidProductID)
	}
	return product, nil
}
