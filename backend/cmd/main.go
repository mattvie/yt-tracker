package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"yt-tracker-backend/api"
	"yt-tracker-backend/collector"
	"yt-tracker-backend/config"
	"yt-tracker-backend/database"
	"yt-tracker-backend/repository"
	"yt-tracker-backend/summarizer"
	"yt-tracker-backend/youtube"
)

func main() {
	log.Println("Starting YouTube Tracker Backend...")

	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Initialize Database
	dbPool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbPool.Close()
	log.Println("Database connection established.")

	// 3. Run Database Migrations
	if err := database.RunMigrations(dbPool); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations successful.")

	// 4. Initialize Services
	repo := repository.New(dbPool)
	ytService, err := youtube.NewService(cfg.YouTubeAPIKey) // <-- This was already here
	if err != nil {
		log.Fatalf("Failed to create YouTube service: %v", err)
	}

	// 5. Start Background Collector
	dataCollector := collector.New(repo, ytService)
	collectorCtx, cancelCollector := context.WithCancel(context.Background())
	go dataCollector.Start(collectorCtx)
	log.Println("Background data collector started.")

	// 6. Start Nightly Summarizer
	dataSummarizer := summarizer.New(repo)
	go dataSummarizer.Start(collectorCtx)

	// 7. Initialize API Router
	// --- UPDATED: Pass the ytService to the router ---
	router := api.NewRouter(repo, ytService)
	log.Println("API router initialized.")

	// 8. Start Web Server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("Server listening on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on %s: %v\n", cfg.Port, err)
		}
	}()

	// 9. Graceful Shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")
	cancelCollector()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown failed: %v", err)
	}

	log.Println("Server gracefully stopped.")
}
