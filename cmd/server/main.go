package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"terrarobot/internal/robot"
	"terrarobot/internal/web"
)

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

	log.Printf("terrarobot API + status website listening on %s", addr)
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
