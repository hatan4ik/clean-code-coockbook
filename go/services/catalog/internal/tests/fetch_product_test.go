package tests

import (
	"context"
	"errors"
	"testing"

	"clean-code-cookbook/go/services/catalog/internal/app"
	"clean-code-cookbook/go/services/catalog/internal/domain"
)

type stubProductReader struct {
	mockedProduct *domain.Product
	mockedError   error
}

func (m *stubProductReader) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	if m.mockedError != nil {
		return nil, m.mockedError
	}
	// Simulate finding a product.
	if m.mockedProduct != nil && m.mockedProduct.ID == id {
		return m.mockedProduct, nil
	}
	return nil, domain.ErrInvalidProductID
}

func TestFetchProductQuery_Execute_Success(t *testing.T) {
	// Arrange
	price, err := domain.NewMoney(9_999, "usd")
	if err != nil {
		t.Fatalf("create test price: %v", err)
	}
	product, err := domain.NewProduct("123", "Test Product", price)
	if err != nil {
		t.Fatalf("create test product: %v", err)
	}
	query, err := app.NewFetchProduct(&stubProductReader{mockedProduct: product})
	if err != nil {
		t.Fatalf("create query: %v", err)
	}
	ctx := context.Background()

	product, err = query.Execute(ctx, "123")

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if product == nil {
		t.Fatal("Expected a product, but got nil")
	}
	if product.Name != "Test Product" {
		t.Errorf("Expected product name 'Test Product', but got '%s'", product.Name)
	}
}

func TestFetchProductQuery_Execute_FetcherError(t *testing.T) {
	// Arrange
	expectedError := errors.New("network error")
	mockFetcher := &stubProductReader{
		mockedError: expectedError,
	}
	query, err := app.NewFetchProduct(mockFetcher)
	if err != nil {
		t.Fatalf("create query: %v", err)
	}
	ctx := context.Background()

	// Act
	_, err = query.Execute(ctx, "123")

	// Assert
	if err == nil {
		t.Fatal("Expected an error, but got nil")
	}
	if !errors.Is(err, expectedError) {
		t.Fatalf("Expected error '%v', but got '%v'", expectedError, err)
	}
}
