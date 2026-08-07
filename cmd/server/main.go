package main

import (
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

	store := robot.NewStore()
	handlers := robot.NewHandlers(store)
	webHandlers := web.NewHandlers(store)

	mux := handlers.Routes()
	mux.HandleFunc("GET /", webHandlers.Index)
	mux.HandleFunc("POST /ui/robots", webHandlers.CreateRobot)
	mux.HandleFunc("GET /ui/robots/{id}", webHandlers.Show)

	log.Printf("terrarobot API + status website listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
