package main

import (
	"log"
	"net/http"

	"github.com/user/todo-app/internal/handler"
	"github.com/user/todo-app/internal/repository"
	"github.com/user/todo-app/internal/service"
)

func main() {
	// Initialize dependencies
	repo := repository.NewMemoryRepository()
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	// In a real app, we might use a router like chi or gorilla/mux,
	// but for this example, our handler implements ServeHTTP and handles its own routing.

	port := ":8000"
	log.Printf("Server starting on %s...", port)

	if err := http.ListenAndServe(port, h); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
