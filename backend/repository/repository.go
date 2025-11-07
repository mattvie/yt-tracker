package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// --- Models (all unchanged) ---
type Channel struct {
	ID   string    `json:"channel_id"`
	Name string    `json:"channel_name"`
	At   time.Time `json:"added_at"`
}

type SubscriberMetric struct {
	ID         int64     `json:"id"`
	ChannelID  string    `json:"channel_id"`
	Count      int64     `json:"subscriber_count"`
	ViewCount  int64     `json:"view_count"`
	VideoCount int64     `json:"video_count"`
	At         time.Time `json:"recorded_at"`
}

type DailyChannelSummary struct {
	ChannelID         string  `json:"channel_id"`
	SummaryDate       string  `json:"summary_date"`
	MinSubscribers    int64   `json:"min_subscribers"`
	MaxSubscribers    int64   `json:"max_subscribers"`
	AvgSubscribers    float64 `json:"avg_subscribers"`
	LastKnownSubCount int64   `json:"last_known_sub_count"`
	NetDailyGain      int     `json:"net_daily_gain"`
}

type PaginatedMetricsResponse struct {
	Data      []SubscriberMetric `json:"data"`
	TotalRows int64              `json:"total_rows"`
}

// --- Repository (unchanged) ---
type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// --- Existing Functions (all unchanged) ---
func (r *Repository) GetChannelsToTrack(ctx context.Context) ([]Channel, error) {
	// ... (code is unchanged)
	query := "SELECT channel_id, channel_name, added_at FROM channels_to_track"
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []Channel
	for rows.Next() {
		var c Channel
		if err := rows.Scan(&c.ID, &c.Name, &c.At); err != nil {
			return nil, err
		}
		channels = append(channels, c)
	}
	return channels, nil
}

func (r *Repository) InsertMetrics(ctx context.Context, channelID string, subCount int64, viewCount int64, videoCount int64) error {
	// ... (code is unchanged)
	query := `
		INSERT INTO subscriber_metrics (channel_id, subscriber_count, view_count, video_count) 
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Exec(ctx, query, channelID, subCount, viewCount, videoCount)
	return err
}

func (r *Repository) GetStatsForChannel(ctx context.Context, channelID string, page int, limit int) (*PaginatedMetricsResponse, error) {
	// ... (code is unchanged) ...
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var totalRows int64
	countQuery := `SELECT COUNT(*) FROM subscriber_metrics WHERE channel_id = $1`
	err = tx.QueryRow(ctx, countQuery, channelID).Scan(&totalRows)
	if err != nil {
		return nil, fmt.Errorf("failed to count stats: %w", err)
	}

	offset := (page - 1) * limit

	query := `
		SELECT id, channel_id, subscriber_count, view_count, video_count, recorded_at 
		FROM subscriber_metrics 
		WHERE channel_id = $1 
		ORDER BY recorded_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := tx.Query(ctx, query, channelID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve paginated stats: %w", err)
	}
	defer rows.Close()

	var metrics []SubscriberMetric
	for rows.Next() {
		var m SubscriberMetric
		var viewCount, videoCount sql.NullInt64

		if err := rows.Scan(&m.ID, &m.ChannelID, &m.Count, &viewCount, &videoCount, &m.At); err != nil {
			return nil, err
		}
		m.ViewCount = viewCount.Int64
		m.VideoCount = videoCount.Int64
		metrics = append(metrics, m)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &PaginatedMetricsResponse{
		Data:      metrics,
		TotalRows: totalRows,
	}, nil
}

func (r *Repository) GetSummaryForChannel(ctx context.Context, channelID string) ([]DailyChannelSummary, error) {
	// ... (code is unchanged) ...
	query := `
		SELECT 
			channel_id, 
			to_char(summary_date, 'YYYY-MM-DD') as summary_date, 
			COALESCE(min_subscribers, 0) as min_subscribers, 
			COALESCE(max_subscribers, 0) as max_subscribers, 
			COALESCE(avg_subscribers, 0) as avg_subscribers, 
			COALESCE(last_known_sub_count, 0) as last_known_sub_count,
			COALESCE(net_daily_gain, 0) as net_daily_gain
		FROM daily_channel_summary
		WHERE channel_id = $1
		ORDER BY summary_date DESC
	`
	rows, err := r.db.Query(ctx, query, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []DailyChannelSummary
	for rows.Next() {
		var s DailyChannelSummary
		var avg sql.NullFloat64
		var min, max, lastKnown sql.NullInt64
		var gain sql.NullInt32

		if err := rows.Scan(&s.ChannelID, &s.SummaryDate, &min, &max, &avg, &lastKnown, &gain); err != nil {
			return nil, err
		}

		s.MinSubscribers = min.Int64
		s.MaxSubscribers = max.Int64
		s.AvgSubscribers = avg.Float64
		s.LastKnownSubCount = lastKnown.Int64
		s.NetDailyGain = int(gain.Int32)
		summaries = append(summaries, s)
	}
	return summaries, nil
}

func (r *Repository) CalculateAndSaveDailySummary(ctx context.Context, channelID string, date time.Time) error {
	// ... (code is unchanged) ...
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	dateToProcess := date.UTC().Format("2006-01-02")
	var min, max, lastKnown int64
	var avg sql.NullFloat64

	queryStats := `
		SELECT 
			COALESCE(MIN(subscriber_count), 0), 
			COALESCE(MAX(subscriber_count), 0), 
			AVG(subscriber_count),
			COALESCE((array_agg(subscriber_count ORDER BY recorded_at DESC))[1], 0)
		FROM subscriber_metrics
		WHERE channel_id = $1 AND DATE(recorded_at AT TIME ZONE 'UTC') = $2
	`
	err = tx.QueryRow(ctx, queryStats, channelID, dateToProcess).Scan(&min, &max, &avg, &lastKnown)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("No metrics data for %s on %s, skipping summary.", channelID, dateToProcess)
			return tx.Commit(ctx) // Not an error, just no data. Commit to release transaction.
		}
		return fmt.Errorf("failed to calculate daily stats: %w", err)
	}

	if max == 0 {
		log.Printf("No metrics data for %s on %s, skipping summary.", channelID, dateToProcess)
		return nil
	}

	dayBefore := date.UTC().Add(-24 * time.Hour).Format("2006-01-02")
	var lastKnownDayBefore sql.NullInt64

	queryPrevDay := `
		SELECT (array_agg(subscriber_count ORDER BY recorded_at DESC))[1]
		FROM subscriber_metrics
		WHERE channel_id = $1 AND DATE(recorded_at AT TIME ZONE 'UTC') = $2
	`
	err = tx.QueryRow(ctx, queryPrevDay, channelID, dayBefore).Scan(&lastKnownDayBefore)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("failed to get previous day's last known count: %w", err)
	}

	var netGain int
	if lastKnownDayBefore.Valid {
		netGain = int(lastKnown - lastKnownDayBefore.Int64)
	} else {
		netGain = 0
	}

	queryUpsert := `
		INSERT INTO daily_channel_summary 
			(channel_id, summary_date, min_subscribers, max_subscribers, avg_subscribers, last_known_sub_count, net_daily_gain)
		VALUES 
			($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (channel_id, summary_date) 
		DO UPDATE SET
			min_subscribers = EXCLUDED.min_subscribers,
			max_subscribers = EXCLUDED.max_subscribers,
			avg_subscribers = EXCLUDED.avg_subscribers,
			last_known_sub_count = EXCLUDED.last_known_sub_count,
			net_daily_gain = EXCLUDED.net_daily_gain
	`
	_, err = tx.Exec(ctx, queryUpsert, channelID, dateToProcess, min, max, avg.Float64, lastKnown, netGain)
	if err != nil {
		return fmt.Errorf("failed to upsert summary: %w", err)
	}

	return tx.Commit(ctx)
}

// --- THIS IS A NEW FUNCTION ---
// AddChannel inserts a new channel into the tracking list
func (r *Repository) AddChannel(ctx context.Context, channelID string, channelName string) error {
	query := `
		INSERT INTO channels_to_track (channel_id, channel_name)
		VALUES ($1, $2)
		ON CONFLICT (channel_id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query, channelID, channelName)
	return err
}

// --- THIS IS A NEW FUNCTION ---
// DeleteChannel removes a channel from the tracking list.
// All associated data will be deleted automatically due to "ON DELETE CASCADE".
func (r *Repository) DeleteChannel(ctx context.Context, channelID string) error {
	query := `DELETE FROM channels_to_track WHERE channel_id = $1`
	_, err := r.db.Exec(ctx, query, channelID)
	return err
}
