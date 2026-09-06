package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "clean_go_system/internal/adapter/http"
	"clean_go_system/internal/adapter/postgres"
	"clean_go_system/internal/core"
	_ "github.com/lib/pq" // Postgres Driver
)

func main() {
	rootContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL must be set")
	}
	database, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()
	pingContext, cancelPing := context.WithTimeout(rootContext, 5*time.Second)
	defer cancelPing()
	if err := database.PingContext(pingContext); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	repository, err := postgres.NewPostgresRepository(database)
	if err != nil {
		log.Fatalf("create repository: %v", err)
	}
	userService, err := core.NewUserService(repository, time.Now)
	if err != nil {
		log.Fatalf("create user service: %v", err)
	}

	emailPool, err := core.NewWorkerPool(5, 100, core.EmailSenderFunc(logEmail))
	if err != nil {
		log.Fatalf("create email pool: %v", err)
	}
	workerContext, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	if err := emailPool.Start(workerContext); err != nil {
		log.Fatalf("start email pool: %v", err)
	}
	defer emailPool.Stop()

	mux := http.NewServeMux()
	handler := httpadapter.NewHandler(userService, emailPool)
	mux.HandleFunc("POST /register", handler.Register)
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	log.Println("server listening on :8080")

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve HTTP: %v", err)
		}
	case <-rootContext.Done():
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}

func logEmail(ctx context.Context, job core.EmailJob) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	log.Print("would send welcome email")
	return nil
}
