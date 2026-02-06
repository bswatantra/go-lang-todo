package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/user/todo-app/internal/handler"
	"github.com/user/todo-app/internal/repository"
	"github.com/user/todo-app/internal/service"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize Database
	db, err := repository.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// Initialize dependencies
	repo := repository.NewGormRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	port = ":" + port

	log.Printf("Server starting on %s", "http://localhost"+port)

	if err := http.ListenAndServe(port, h); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
