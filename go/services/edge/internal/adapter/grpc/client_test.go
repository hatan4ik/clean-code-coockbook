package grpcadapter

import (
	"context"
	"errors"
	"testing"
	"time"

	pb "clean-code-cookbook/go/services/edge/internal/generated/users/v1"
	"google.golang.org/grpc"
)

type stubUserServiceClient struct {
	register func(context.Context, *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error)
}

func (client stubUserServiceClient) RegisterUser(ctx context.Context, request *pb.RegisterUserRequest, _ ...grpc.CallOption) (*pb.RegisterUserResponse, error) {
	return client.register(ctx, request)
}

func (stubUserServiceClient) GetUser(context.Context, *pb.GetUserRequest, ...grpc.CallOption) (*pb.GetUserResponse, error) {
	return nil, errors.New("not implemented")
}

func (stubUserServiceClient) StreamUserEvents(context.Context, *pb.UserEventsRequest, ...grpc.CallOption) (pb.UserService_StreamUserEventsClient, error) {
	return nil, errors.New("not implemented")
}

func TestRegisterUserUsesConfiguredDeadlineAndWrapsFailures(t *testing.T) {
	client, err := NewUserClient(stubUserServiceClient{
		register: func(ctx context.Context, request *pb.RegisterUserRequest) (*pb.RegisterUserResponse, error) {
			if request.Email != "user@example.com" || request.Username != "username" {
				t.Fatalf("unexpected request: %#v", request)
			}
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("request did not receive a deadline")
			}
			return nil, context.DeadlineExceeded
		},
	}, time.Second)
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	_, err = client.RegisterUser(context.Background(), "user@example.com", "username")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want wrapped deadline exceeded", err)
	}
}

func TestNewUserClientRejectsInvalidDependencies(t *testing.T) {
	if _, err := NewUserClient(nil, time.Second); err == nil {
		t.Fatal("expected nil client error")
	}
	if _, err := NewUserClient(stubUserServiceClient{}, 0); err == nil {
		t.Fatal("expected invalid timeout error")
	}
}
