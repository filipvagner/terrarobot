package main

import (
	"context"
	"log"
	"net/http"
	"os"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "terrarobot/docs"
	"terrarobot/internal/robot"
	"terrarobot/internal/web"
)

// @title terrarobot API
// @version 1.0
// @description Build a robot out of hardware parts (head, body, hands, legs) and query its status. Built as a learning project for working with APIs.
// @BasePath /
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	repo, closeRepo := newRepository()
	defer closeRepo()

	handlers := robot.NewHandlers(repo)
	webHandlers := web.NewHandlers(repo)

	mux := handlers.Routes()
	mux.HandleFunc("GET /", webHandlers.Index)
	mux.HandleFunc("POST /ui/robots", webHandlers.CreateRobot)
	mux.HandleFunc("GET /ui/robots/{id}", webHandlers.Show)
	mux.HandleFunc("POST /ui/seed", webHandlers.Seed)
	mux.HandleFunc("POST /ui/clear", webHandlers.Clear)
	mux.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	log.Printf("terrarobot API + status website listening on %s (docs at /swagger/index.html)", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// newRepository picks the data backend: Postgres if DATABASE_URL is set,
// otherwise the in-memory Store (so `go run ./cmd/server` still works with
// zero setup). Returns the repository plus a cleanup func to defer.
func newRepository() (robot.Repository, func()) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Print("DATABASE_URL not set — using in-memory store (data resets on restart)")
		return robot.NewStore(), func() {}
	}

	store, err := robot.NewPostgresStore(context.Background(), dsn)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	log.Print("connected to Postgres")
	return store, store.Close
}
