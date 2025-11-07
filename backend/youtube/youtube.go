package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Service wraps the YouTube API client
type Service struct {
	client *youtube.Service
}

// ChannelStats holds the metrics for the collector
type ChannelStats struct {
	SubscriberCount int64
	ViewCount       int64
	VideoCount      int64
}

// --- THIS IS A NEW STRUCT FOR SEARCH RESULTS ---
type ChannelSearchResult struct {
	ChannelID    string
	ChannelName  string
	ThumbnailURL string
}

// NewService creates a new YouTube service client
func NewService(apiKey string) (*Service, error) {
	ctx := context.Background()
	ytService, err := youtube.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create youtube service: %w", err)
	}
	return &Service{client: ytService}, nil
}

// GetChannelStats fetches the current stats for a given channel ID
func (s *Service) GetChannelStats(channelID string) (*ChannelStats, error) {
	// ... (This function remains unchanged) ...
	call := s.client.Channels.List([]string{"statistics"}).Id(channelID)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("youtube api call failed: %w", err)
	}
	if len(response.Items) == 0 {
		return nil, fmt.Errorf("no channel found with ID: %s", channelID)
	}
	stats := response.Items[0].Statistics
	if stats == nil {
		return nil, fmt.Errorf("no statistics found for channel ID: %s", channelID)
	}
	if stats.HiddenSubscriberCount {
		return nil, fmt.Errorf("subscriber count is hidden for channel ID: %s", channelID)
	}
	subCount := int64(stats.SubscriberCount)
	viewCount := int64(stats.ViewCount)
	videoCount := int64(stats.VideoCount)
	return &ChannelStats{
		SubscriberCount: subCount,
		ViewCount:       viewCount,
		VideoCount:      videoCount,
	}, nil
}

// --- THIS IS A NEW FUNCTION ---
// SearchForChannel finds a channel by name or handle
// This costs 100 quota units!
func (s *Service) SearchForChannel(query string) (*ChannelSearchResult, error) {
	call := s.client.Search.List([]string{"snippet"}).
		Q(query).
		Type("channel").
		MaxResults(1)

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("youtube search api call failed: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("no channel found matching query: %s", query)
	}

	searchResult := response.Items[0]

	return &ChannelSearchResult{
		ChannelID:    searchResult.Snippet.ChannelId,
		ChannelName:  searchResult.Snippet.Title,
		ThumbnailURL: searchResult.Snippet.Thumbnails.Default.Url,
	}, nil
}
