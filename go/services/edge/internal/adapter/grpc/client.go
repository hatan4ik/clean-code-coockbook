package grpcadapter

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	pb "clean-code-cookbook/go/services/edge/internal/generated/users/v1"
)

const defaultRequestTimeout = 5 * time.Second

type UserClient struct {
	client         pb.UserServiceClient
	requestTimeout time.Duration
}

// NewUserClient accepts the generated client port, so its behaviour can be
// tested without a network connection.
func NewUserClient(client pb.UserServiceClient, requestTimeout time.Duration) (*UserClient, error) {
	if client == nil {
		return nil, errors.New("user service client must not be nil")
	}
	if requestTimeout <= 0 {
		return nil, errors.New("request timeout must be positive")
	}
	return &UserClient{
		client:         client,
		requestTimeout: requestTimeout,
	}, nil
}

func (c *UserClient) RegisterUser(ctx context.Context, email, username string) (*pb.RegisterUserResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	defer cancel()

	req := &pb.RegisterUserRequest{
		Email:    email,
		Username: username,
	}

	response, err := c.client.RegisterUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}
	return response, nil
}

func (c *UserClient) GetUser(ctx context.Context, email string) (*pb.GetUserResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	defer cancel()

	response, err := c.client.GetUser(ctx, &pb.GetUserRequest{Email: email})
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return response, nil
}

// EventHandler separates stream consumption from presentation or persistence.
type EventHandler func(context.Context, *pb.UserEvent) error

// StreamEvents runs until the server closes the stream or the caller cancels
// its context. Long-lived streams deliberately use the caller's deadline.
func (c *UserClient) StreamEvents(ctx context.Context, handle EventHandler) error {
	if handle == nil {
		return errors.New("event handler must not be nil")
	}
	stream, err := c.client.StreamUserEvents(ctx, &pb.UserEventsRequest{})
	if err != nil {
		return fmt.Errorf("failed to start stream: %w", err)
	}

	for {
		event, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("stream error: %w", err)
		}
		if err := handle(ctx, event); err != nil {
			return fmt.Errorf("handle user event: %w", err)
		}
	}
}
