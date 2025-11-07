package api

import (
	"net/http"
	"time"
	"yt-tracker-backend/repository"
	"yt-tracker-backend/youtube" // <-- Import youtube service

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter now needs the youtube service
func NewRouter(repo *repository.Repository, ytService *youtube.Service) *chi.Mux { // <-- UPDATED
	r := chi.NewRouter()

	// Standard middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS Middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
			// --- UPDATED to allow DELETE method ---
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	// Initialize handlers, passing the youtube service
	handlers := NewHandlers(repo, ytService) // <-- UPDATED

	// API Routes
	r.Route("/api", func(r chi.Router) {
		r.Get("/health", handlers.HealthCheck)

		// --- CHANNEL MANAGEMENT ROUTES ---
		r.Get("/channels", handlers.GetTrackedChannels)
		r.Post("/channels", handlers.AddChannel)                  // <-- NEW
		r.Delete("/channels/{channelID}", handlers.DeleteChannel) // <-- NEW

		// --- STATS ROUTES ---
		r.Get("/stats/{channelID}", handlers.GetChannelStats)
		r.Get("/summary/{channelID}", handlers.GetChannelSummary)
	})

	return r
}
