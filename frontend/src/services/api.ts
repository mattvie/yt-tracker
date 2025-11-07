import { Channel, SubscriberMetric, DailySummary } from '../types';

const API_BASE_URL = 'http://localhost:8080/api';

// This is the new response from the YouTube Search API
export interface ChannelSearchResult {
  ChannelID: string;
  ChannelName: string;
  ThumbnailURL: string;
}

export interface PaginatedMetricsResponse {
  data: SubscriberMetric[];
  total_rows: number;
}


/**
 * Fetches data from the backend and handles errors
 */
async function fetchApi<T>(endpoint: string, options?: RequestInit): Promise<T> {
  try {
    const response = await fetch(`${API_BASE_URL}${endpoint}`, options);
    if (!response.ok) {
      // Try to parse the error message from the backend
      const errorBody = await response.json();
      throw new Error(errorBody.error || `API call failed: ${response.statusText}`);
    }
    // Handle 204 No Content for DELETE
    if (response.status === 204 || response.headers.get('content-length') === '0') {
      return {} as T;
    }
    return await response.json() as T;
  } catch (error) {
    console.error(`Error fetching ${endpoint}:`, error);
    throw error;
  }
}

/**
 * Fetches the list of all tracked channels
 */
export const getChannels = (): Promise<Channel[]> => {
  return fetchApi<Channel[]>('/channels');
};

/**
 * Fetches the raw subscriber metrics (Table A) for a channel
 */
export const getSubscriberMetrics = (
  channelId: string, 
  page: number, 
  limit: number
): Promise<PaginatedMetricsResponse> => {
  return fetchApi<PaginatedMetricsResponse>(`/stats/${channelId}?page=${page}&limit=${limit}`);
};

/**
 * Fetches the daily summary data (Table B) for a channel
 */
export const getDailySummary = (channelId: string): Promise<DailySummary[]> => {
  return fetchApi<DailySummary[]>(`/summary/${channelId}`);
};

// --- THIS IS A NEW FUNCTION ---
/**
 * Searches for and adds a new channel to the database.
 * @param query The search query (e.g., "@MrBeast" or "Marques Brownlee")
 */
export const addChannel = (query: string): Promise<ChannelSearchResult> => {
  return fetchApi<ChannelSearchResult>('/channels', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ query }),
  });
};

// --- THIS IS A NEW FUNCTION ---
/**
 * Deletes a channel from the tracking list.
 */
export const deleteChannel = (channelId: string): Promise<void> => {
  // We expect a 200 OK with a simple message, which fetchApi can handle
  return fetchApi<void>(`/channels/${channelId}`, {
    method: 'DELETE',
  });
};