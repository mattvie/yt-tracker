package summarizer

import (
	"context"
	"log"
	"time"
	"yt-tracker-backend/repository"
)

// Summarizer holds the dependencies for the background worker
type Summarizer struct {
	repo *repository.Repository
}

// New creates a new Summarizer
func New(repo *repository.Repository) *Summarizer {
	return &Summarizer{repo: repo}
}

// Start begins the background data collection loop
func (s *Summarizer) Start(ctx context.Context) {
	log.Println("Nightly Summarizer started.")

	// Run the job immediately on start-up for testing/initial population
	// We process "yesterday's" data.
	go s.runSummaryJob(ctx)

	// This logic ensures the job runs at midnight
	for {
		// Calculate the duration until the next midnight (in UTC)
		now := time.Now().UTC()
		nextMidnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(24 * time.Hour)
		durationUntilMidnight := time.Until(nextMidnight)

		log.Printf("Summarizer: Next job scheduled to run in %v (at %v UTC)", durationUntilMidnight, nextMidnight)

		// Create a timer that will fire at the next midnight
		timer := time.NewTimer(durationUntilMidnight)

		select {
		case <-timer.C:
			// Timer fired, run the job
			log.Println("Summarizer: It's midnight! Running nightly summary job...")
			s.runSummaryJob(ctx)

		case <-ctx.Done():
			// Context was cancelled, stop the loop
			log.Println("Summarizer: stopping.")
			timer.Stop()
			return
		}
	}
}

// runSummaryJob calculates and saves the daily summaries.
func (s *Summarizer) runSummaryJob(ctx context.Context) {
	// We process data for "yesterday" (UTC) to ensure all data is collected.
	yesterday := time.Now().UTC().Add(-24 * time.Hour)

	log.Printf("Summarizer: Calculating stats for date: %s", yesterday.Format("2006-01-02"))

	// 1. Get all channels
	channels, err := s.repo.GetChannelsToTrack(ctx)
	if err != nil {
		log.Printf("Summarizer error: failed to get channels to track: %v", err)
		return
	}

	// 2. Process each channel
	for _, channel := range channels {
		err := s.repo.CalculateAndSaveDailySummary(ctx, channel.ID, yesterday)
		if err != nil {
			log.Printf("Summarizer error: failed to process summary for %s: %v", channel.Name, err)
			continue
		}
		log.Printf("Summarizer: Successfully saved daily summary for %s", channel.Name)
	}
	log.Println("Summarizer: Nightly job complete.")
}
