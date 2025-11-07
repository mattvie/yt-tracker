package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"yt-tracker-backend/repository"
	"yt-tracker-backend/youtube" // <-- Import youtube service

	"github.com/go-chi/chi/v5"
)

// Handlers struct now needs the youtube service
type Handlers struct {
	repo      *repository.Repository
	ytService *youtube.Service // <-- ADDED
}

// NewHandlers creates a new Handlers struct
func NewHandlers(repo *repository.Repository, ytService *youtube.Service) *Handlers { // <-- UPDATED
	return &Handlers{repo: repo, ytService: ytService} // <-- UPDATED
}

// HealthCheck is a simple handler to check if the API is running
func (h *Handlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GetTrackedChannels retrieves all channels currently being tracked
func (h *Handlers) GetTrackedChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := h.repo.GetChannelsToTrack(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve channels")
		return
	}
	respondWithJSON(w, http.StatusOK, channels)
}

// GetChannelStats retrieves paginated raw subscriber metrics
func (h *Handlers) GetChannelStats(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	if channelID == "" {
		respondWithError(w, http.StatusBadRequest, "Channel ID is required")
		return
	}

	pageStr := r.URL.Query().Get("page")
	if pageStr == "" {
		pageStr = "1"
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "30" // Default limit
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 30
	}

	stats, err := h.repo.GetStatsForChannel(r.Context(), channelID, page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve stats")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// GetChannelSummary retrieves the daily calculated summaries
func (h *Handlers) GetChannelSummary(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	if channelID == "" {
		respondWithError(w, http.StatusBadRequest, "Channel ID is required")
		return
	}

	summary, err := h.repo.GetSummaryForChannel(r.Context(), channelID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve summary")
		return
	}

	respondWithJSON(w, http.StatusOK, summary)
}

// --- THIS IS A NEW HANDLER ---
// AddChannel searches for and adds a new channel
func (h *Handlers) AddChannel(w http.ResponseWriter, r *http.Request) {
	// 1. Parse the request body
	var requestBody struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if requestBody.Query == "" {
		respondWithError(w, http.StatusBadRequest, "Search query is required")
		return
	}

	// 2. Call YouTube Search API (Cost: 100 quota units)
	searchResult, err := h.ytService.SearchForChannel(requestBody.Query)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Channel not found: "+err.Error())
		return
	}

	// 3. Add the found channel to our database
	err = h.repo.AddChannel(r.Context(), searchResult.ChannelID, searchResult.ChannelName)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to add channel to database: "+err.Error())
		return
	}

	// 4. Return the channel that was added
	respondWithJSON(w, http.StatusCreated, searchResult)
}

// --- THIS IS A NEW HANDLER ---
// DeleteChannel removes a channel
func (h *Handlers) DeleteChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	if channelID == "" {
		respondWithError(w, http.StatusBadRequest, "Channel ID is required")
		return
	}

	err := h.repo.DeleteChannel(r.Context(), channelID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete channel: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Channel deleted successfully"})
}

// --- Helper Functions (unchanged) ---
func respondWithError(w http.ResponseWriter, code int, message string) {
	// ... (code is unchanged)
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	// ... (code is unchanged)
	response, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to marshal JSON response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "Application/JSON")
	w.WriteHeader(code)
	w.Write(response)
}
