package collector

import (
	"context"
	"log"
	"time"

	"yt-tracker-backend/repository"
	"yt-tracker-backend/youtube"
)

// Collector holds the dependencies for the background worker
type Collector struct {
	repo      *repository.Repository
	ytService *youtube.Service
}

// New creates a new Collector
func New(repo *repository.Repository, ytService *youtube.Service) *Collector {
	return &Collector{
		repo:      repo,
		ytService: ytService,
	}
}

// Start begins the background data collection loop
func (c *Collector) Start(ctx context.Context) {
	// Run the collection logic immediately on start
	log.Println("Running initial data collection...")
	c.collectData(ctx)

	// Then, run it on a schedule (every 15 minutes)
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("Collector ticker: collecting data...")
			c.collectData(ctx)
		case <-ctx.Done():
			// Context was cancelled, stop the loop
			log.Println("Collector: stopping.")
			return
		}
	}
}

// collectData is the core logic that fetches and saves data
func (c *Collector) collectData(ctx context.Context) {
	// 1. Get all channels to track from the DB
	channels, err := c.repo.GetChannelsToTrack(ctx)
	if err != nil {
		log.Printf("Collector error: failed to get channels to track: %v", err)
		return
	}

	if len(channels) == 0 {
		log.Println("Collector: no channels to track. Add channels to the 'channels_to_track' table.")
		return
	}

	// 2. Fetch data for each channel
	for _, channel := range channels {
		log.Printf("Collector: fetching data for %s (%s)", channel.Name, channel.ID)

		stats, err := c.ytService.GetChannelStats(channel.ID)
		if err != nil {
			log.Printf("Collector error: failed to get stats for %s: %v", channel.ID, err)
			continue // Skip this channel and move to the next
		}

		// 3. Save all metrics to the DB
		err = c.repo.InsertMetrics(ctx, channel.ID, stats.SubscriberCount, stats.ViewCount, stats.VideoCount)
		if err != nil {
			log.Printf("Collector error: failed to save metric for %s: %v", channel.ID, err)
		}

		// Per your request, we only log the subscriber count
		log.Printf("Collector: successfully saved metric for %s: %d", channel.Name, stats.SubscriberCount)
	}
}
