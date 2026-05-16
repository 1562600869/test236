package main

import (
	"database/sql"
	"fmt"
	"github-contribution-tracker/internal/handler"
	"github-contribution-tracker/internal/github"
	"github-contribution-tracker/internal/model"
	"github-contribution-tracker/internal/repository"
	"github-contribution-tracker/internal/service"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	db, err := sql.Open("sqlite3", "./data/contributions.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := model.InitDB(db); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	repo := repository.NewRepository(db)
	githubClient := github.NewClient()
	svc := service.NewService(repo, githubClient)
	h := handler.NewHandler(svc)

	fmt.Println("🚀 GitHub Contribution Tracker starting...")
	fmt.Println("📊 Server running on http://localhost:8080")
	fmt.Println("📁 Database: ./data/contributions.db")
	
	if err := http.ListenAndServe(":8080", h); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
