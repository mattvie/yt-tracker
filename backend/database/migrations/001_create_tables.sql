-- This migration file creates the initial tables.

-- Table to store the list of channels we want to track
CREATE TABLE IF NOT EXISTS channels_to_track (
    channel_id VARCHAR(255) PRIMARY KEY,
    channel_name VARCHAR(255) NOT NULL,
    added_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Table to store the time-series subscriber data
CREATE TABLE IF NOT EXISTS subscriber_metrics (
    id BIGSERIAL PRIMARY KEY,
    channel_id VARCHAR(255) NOT NULL REFERENCES channels_to_track(channel_id) ON DELETE CASCADE,
    subscriber_count BIGINT NOT NULL,
    recorded_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Create an index for faster querying by channel_id and time
CREATE INDEX IF NOT EXISTS idx_subscriber_metrics_channel_time
ON subscriber_metrics (channel_id, recorded_at DESC);

-- Insert a default channel to track so the app has data to collect
-- Replace 'UC...' with the ID of the channel you want to track
-- INSERT INTO channels_to_track (channel_id, channel_name)
-- VALUES ('UCb...', '...')
-- ON CONFLICT (channel_id) DO NOTHING;
