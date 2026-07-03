package main

import (
	"fmt"
	"log"
	"net/http"

	"go-article-microservice/internal/config"
	"go-article-microservice/internal/handlers"
	"go-article-microservice/internal/repositories"
	"go-article-microservice/internal/services"
)

func main() {
	cfg := config.Load()

	// Connect to database with retry
	db, err := config.ConnectWithRetry(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := config.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// Setup layers
	repo := repositories.NewArticleRepository(db)
	svc := services.NewArticleService(repo)
	handler := handlers.NewArticleHandler(svc)

	// Setup routes
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Start server
	addr := ":" + cfg.ServerPort
	fmt.Printf("Server starting on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
