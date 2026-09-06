package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	adapter "clean-code-cookbook/go/services/edge/internal/adapter/grpc"
	pb "clean-code-cookbook/go/services/edge/internal/generated/users/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	rootContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dialContext, cancelDial := context.WithTimeout(rootContext, 5*time.Second)
	defer cancelDial()
	conn, err := grpc.DialContext(
		dialContext,
		"localhost:50051",
		grpc.WithBlock(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("connect to user service: %v", err)
	}
	defer conn.Close()

	client, err := adapter.NewUserClient(pb.NewUserServiceClient(conn), 5*time.Second)
	if err != nil {
		log.Fatalf("create user client: %v", err)
	}

	regResp, err := client.RegisterUser(rootContext, "alice@example.com", "alice_wonder")
	if err != nil {
		log.Printf("register user: %v", err)
	} else {
		log.Printf("registered user id=%s status=%s", regResp.Id, regResp.Status)
	}

	getResp, err := client.GetUser(rootContext, "alice@example.com")
	if err != nil {
		log.Printf("get user: %v", err)
	} else {
		log.Printf("fetched user username=%s active=%t", getResp.User.Username, getResp.User.IsActive)
	}

	err = client.StreamEvents(rootContext, logEvent)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("stream user events: %v", err)
	}
}

func logEvent(_ context.Context, event *pb.UserEvent) error {
	log.Printf("user event type=%s id=%s occurred_at=%s", event.Type, event.Id, event.OccurredAt)
	return nil
}
