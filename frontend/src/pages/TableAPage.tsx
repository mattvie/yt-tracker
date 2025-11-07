import React, { useState, useEffect, useMemo } from 'react';
import { Channel, SubscriberMetric } from '../types';
import { getChannels, getSubscriberMetrics, PaginatedMetricsResponse } from '../services/api';
import { GenericTable, ColumnDef } from '../components/ui/GenericTable';
import { Pagination } from '../components/ui/Pagination'; // <-- Import our new component

/**
 * Page to visualize the 'subscriber_metrics' table (Table A)
 */
const TableAPage: React.FC = () => {
  const [allChannels, setAllChannels] = useState<Channel[]>([]);
  const [selectedChannelId, setSelectedChannelId] = useState<string>('');
  const [metrics, setMetrics] = useState<SubscriberMetric[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  
  const [rowLimit, setRowLimit] = useState<number>(30);
  const [currentPage, setCurrentPage] = useState<number>(1);
  const [totalRows, setTotalRows] = useState<number>(0);

  // 1. Fetch the list of channels for the filter dropdown
  useEffect(() => {
    setLoading(true);
    getChannels()
      .then(channels => {
        setAllChannels(channels);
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

  // 2. Fetch metrics when selection, page, or limit changes
  useEffect(() => {
    if (!selectedChannelId) {
      return; 
    }

    setLoading(true);
    setError(null);
    
    getSubscriberMetrics(selectedChannelId, currentPage, rowLimit)
      .then((response: PaginatedMetricsResponse) => {
        setMetrics(response.data);
        setTotalRows(response.total_rows);
      })
      .catch(() => setError('Failed to fetch subscriber metrics.'))
      .finally(() => setLoading(false));

  }, [selectedChannelId, currentPage, rowLimit]);

  // 3. Define the columns for the generic table
  const columns = useMemo((): ColumnDef<SubscriberMetric>[] => [
    { accessorKey: 'id', header: 'ID' },
    { accessorKey: 'channel_id', header: 'Channel ID' },
    { accessorKey: 'subscriber_count', header: 'Subscribers' },
    { accessorKey: 'view_count', header: 'Views' },
    { accessorKey: 'video_count', header: 'Videos' },
    {
      accessorKey: 'recorded_at',
      header: 'Recorded At',
      cell: (value: string) => new Date(value).toLocaleString(),
    },
  ], []);

  // --- Helper Functions for state changes ---
  const totalPages = Math.ceil(totalRows / rowLimit);

  const handleRowLimitChange = (newLimit: number) => {
    setRowLimit(newLimit);
    setCurrentPage(1); // Reset to page 1 when limit changes
  };

  const handleChannelChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    setSelectedChannelId(e.target.value);
    setCurrentPage(1); // Reset to page 1 when channel changes
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-white">Table A: Raw Metrics</h1>
      
      {/* --- FILTERS --- */}
      <div className="flex space-x-4 p-4 bg-gray-800 rounded-lg shadow">
        <div className="flex-1">
          <label htmlFor="channel-select" className="block text-sm font-medium text-gray-300 mb-1">
            Channel
          </label>
          <select
            id="channel-select"
            value={selectedChannelId}
            onChange={handleChannelChange}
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
        <GenericTable columns={columns} data={metrics} />
      )}

      {/* --- NEW PAGINATION CONTROLS --- */}
      {!loading && !error && totalRows > 0 && (
        <Pagination
          currentPage={currentPage}
          totalPages={totalPages}
          totalRows={totalRows}
          rowLimit={rowLimit}
          onPageChange={setCurrentPage} // Pass the state setter function
          onRowLimitChange={handleRowLimitChange}
        />
      )}
    </div>
  );
};

export default TableAPage;