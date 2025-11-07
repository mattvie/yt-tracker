// --- Type Definitions (matching our Go backend) ---

/**
 * Represents a channel in the 'channels_to_track' table
 */
export interface Channel {
  channel_id: string;
  channel_name: string;
  added_at: string;
}

/**
 * Represents a full row in the 'subscriber_metrics' table (Table A)
 * This now includes view_count and video_count
 */
export interface SubscriberMetric {
  id: number;
  channel_id: string;
  subscriber_count: number;
  view_count: number;
  video_count: number;
  recorded_at: string;
}

/**
 * Represents a row in the 'daily_channel_summary' table (Table B)
 */
export interface DailySummary {
  channel_id: string;
  summary_date: string;
  min_subscribers: number;
  max_subscribers: number;
  avg_subscribers: number;
  last_known_sub_count: number;
  net_daily_gain: number;
}