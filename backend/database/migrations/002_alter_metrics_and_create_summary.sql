-- This migration adds view/video tracking to Table A
-- and creates the new summary Table B.

-- Add view_count and video_count to our existing metrics table
-- Use "IF NOT EXISTS" to prevent errors on re-run
ALTER TABLE subscriber_metrics
ADD COLUMN IF NOT EXISTS view_count BIGINT,
ADD COLUMN IF NOT EXISTS video_count INT;

-- Create the daily summary table ("Table B")
-- "IF NOT EXISTS" is already part of this command
CREATE TABLE IF NOT EXISTS daily_channel_summary (
    channel_id VARCHAR(255) NOT NULL,
    summary_date DATE NOT NULL,
    min_subscribers BIGINT,
    max_subscribers BIGINT,
    avg_subscribers NUMERIC(10, 2), -- 10 digits total, 2 after the decimal
    last_known_sub_count BIGINT, -- The last sub count recorded for that day
    net_daily_gain INT,

    -- This ensures we can only have one summary per channel per day
    PRIMARY KEY (channel_id, summary_date),
    
    -- Link back to the channels table
    FOREIGN KEY (channel_id) REFERENCES channels_to_track(channel_id) ON DELETE CASCADE
);

-- Add an index for faster querying by date
CREATE INDEX IF NOT EXISTS idx_summary_date
ON daily_channel_summary (summary_date DESC);

