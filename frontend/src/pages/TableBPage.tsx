import React, { useState, useEffect, useMemo } from 'react';
import { Channel, DailySummary } from '../types';
import { getChannels, getDailySummary } from '../services/api';
import { GenericTable, ColumnDef } from '../components/ui/GenericTable';

const ROW_LIMIT_OPTIONS = [10, 20, 30, 40, 50];

/**
 * Page to visualize the 'daily_channel_summary' table (Table B)
 */
const TableBPage: React.FC = () => {
  const [allChannels, setAllChannels] = useState<Channel[]>([]);
  const [selectedChannelId, setSelectedChannelId] = useState<string>('');
  const [summaryData, setSummaryData] = useState<DailySummary[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  const [rowLimit, setRowLimit] = useState<number>(30);

  // 1. Fetch the list of channels for the filter dropdown
  useEffect(() => {
    setLoading(true);
    getChannels()
      .then((channels) => {
        setAllChannels(channels);
        // Default selection to the first channel
        if (channels.length > 0) {
          setSelectedChannelId(channels[0].channel_id);
        } else {
          setLoading(false);
        }
      })
      .catch(() => {
        setError('Failed to fetch channels list.');
        setLoading(false);
      });
  }, []);

  // 2. Fetch summary data when the selected channel changes
  useEffect(() => {
    if (!selectedChannelId) {
      return; // Don't fetch if no channel is selected
    }

    setLoading(true);
    setError(null);

    getDailySummary(selectedChannelId)
      .then(setSummaryData)
      .catch(() => setError('Failed to fetch daily summary.'))
      .finally(() => setLoading(false));
  }, [selectedChannelId]); // Re-run only when channel changes

  // 3. Define the columns for the generic table
  const columns = useMemo((): ColumnDef<DailySummary>[] => [
    { accessorKey: 'summary_date', header: 'Date' },
    {
      accessorKey: 'net_daily_gain',
      header: 'Net Gain',
      // Format the cell to show + or -
      cell: (value: number) => {
        const gain = Number(value);
        if (gain > 0) return <span className="text-green-400">+{gain.toLocaleString()}</span>;
        if (gain < 0) return <span className="text-red-400">{gain.toLocaleString()}</span>;
        return <span className="text-gray-400">{gain}</span>;
      },
    },
    {
      accessorKey: 'last_known_sub_count',
      header: 'Day End Count',
      cell: (value: number) => value.toLocaleString(),
    },
    {
      accessorKey: 'min_subscribers',
      header: 'Min Subs',
      cell: (value: number) => value.toLocaleString(),
    },
    {
      accessorKey: 'max_subscribers',
      header: 'Max Subs',
      cell: (value: number) => value.toLocaleString(),
    },
    {
      accessorKey: 'avg_subscribers',
      header: 'Avg Subs',
      cell: (value: number) => Number(value).toFixed(0).toLocaleString(),
    },
    { accessorKey: 'channel_id', header: 'Channel ID' },
  ], []);

  // 4. Apply row limit (frontend pagination)
  const paginatedData = useMemo(() => {
    // This data is already sorted newest-first by the API
    return summaryData.slice(0, rowLimit);
  }, [summaryData, rowLimit]);

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-white">Table B: Daily Summaries</h1>

      {/* --- FILTERS --- */}
      <div className="flex space-x-4 p-4 bg-gray-800 rounded-lg shadow">
        <div className="flex-1">
          <label htmlFor="channel-select" className="block text-sm font-medium text-gray-300 mb-1">
            Channel
          </label>
          <select
            id="channel-select"
            value={selectedChannelId}
            onChange={(e) => setSelectedChannelId(e.target.value)}
            className="w-full bg-gray-700 border border-gray-600 rounded-md shadow-sm p-2 text-white focus:outline-none focus:ring-2 focus:ring-teal-500"
            disabled={allChannels.length === 0}
          >
            {allChannels.length === 0 ? (
              <option>Loading channels...</option>
            ) : (
              allChannels.map((channel) => (
                <option key={channel.channel_id} value={channel.channel_id}>
                  {channel.channel_name}
                </option>
              ))
            )}
          </select>
        </div>
      </div>

      {/* --- DATA TABLE --- */}
      {loading && <div className="text-center p-4">Loading data...</div>}
      {error && <div className="text-center p-4 text-red-400">{error}</div>}
      {!loading && !error && (
        <GenericTable columns={columns} data={paginatedData} />
      )}

      {/* --- ROW LIMITER --- */}
      <div className="flex justify-end p-4 bg-gray-800 rounded-lg shadow">
        <label htmlFor="row-limit" className="block text-sm font-medium text-gray-300 mr-2 self-center">
          Show Rows:
        </label>
        <select
          id="row-limit"
          value={rowLimit}
          onChange={(e) => setRowLimit(Number(e.target.value))}
          className="bg-gray-700 border border-gray-600 rounded-md shadow-sm p-2 text-white focus:outline-none focus:ring-2 focus:ring-teal-500"
        >
          {ROW_LIMIT_OPTIONS.map((limit) => (
            <option key={limit} value={limit}>
              {limit}
            </option>
          ))}
        </select>
      </div>
    </div>
  );
};

export default TableBPage;