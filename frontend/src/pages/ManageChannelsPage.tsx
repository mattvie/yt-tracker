import React, { useState, useEffect, useCallback } from 'react';
import { Channel } from '../types';
import { getChannels, addChannel, deleteChannel, ChannelSearchResult } from '../services/api';

// Reusable component for displaying success/error messages
const Alert: React.FC<{ message: string; type: 'success' | 'error' }> = ({ message, type }) => {
  const baseClasses = 'p-4 rounded-md text-sm';
  const typeClasses = type === 'success' 
    ? 'bg-green-900 text-green-200' 
    : 'bg-red-900 text-red-200';
  return (
    <div className={`${baseClasses} ${typeClasses}`} role="alert">
      {message}
    </div>
  );
};

/**
 * Page for adding and removing tracked channels
 */
const ManageChannelsPage: React.FC = () => {
  const [channels, setChannels] = useState<Channel[]>([]);
  const [loadingList, setLoadingList] = useState(true);
  
  const [searchQuery, setSearchQuery] = useState('');
  const [isAdding, setIsAdding] = useState(false);
  
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // --- Data Fetching ---
  const fetchChannels = useCallback(() => {
    setLoadingList(true);
    getChannels()
      .then(setChannels)
      .catch(() => setMessage({ text: 'Failed to fetch channel list.', type: 'error' }))
      .finally(() => setLoadingList(false));
  }, []);

  // Fetch channels on initial load
  useEffect(() => {
    fetchChannels();
  }, [fetchChannels]);

  // --- Event Handlers ---
  const handleAddChannel = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!searchQuery.trim()) return;

    setIsAdding(true);
    setMessage(null);

    try {
      const newChannel = await addChannel(searchQuery);
      setMessage({
        text: `Successfully added channel: ${newChannel.ChannelName}`,
        type: 'success',
      });
      setSearchQuery(''); // Clear search box
      fetchChannels(); // Refresh the list
    } catch (error: any) {
      setMessage({ text: error.message || 'Failed to add channel.', type: 'error' });
    } finally {
      setIsAdding(false);
    }
  };

  const handleDeleteChannel = async (channelId: string, channelName: string) => {
    // A simple confirmation dialog
    if (!window.confirm(`Are you sure you want to delete ${channelName}? This will delete all of its tracked data.`)) {
      return;
    }

    setMessage(null);
    try {
      await deleteChannel(channelId);
      setMessage({ text: `Successfully deleted channel: ${channelName}`, type: 'success' });
      fetchChannels(); // Refresh the list
    } catch (error: any) {
      setMessage({ text: error.message || 'Failed to delete channel.', type: 'error' });
    }
  };

  return (
    <div className="space-y-8">
      {/* --- Section 1: Add New Channel --- */}
      <div>
        <h1 className="text-3xl font-bold text-white mb-4">Manage Channels</h1>
        <form onSubmit={handleAddChannel} className="p-4 bg-gray-800 rounded-lg shadow space-y-4">
          <div>
            <label htmlFor="channel-search" className="block text-sm font-medium text-gray-300 mb-1">
              Add New Channel
            </label>
            <p className="text-xs text-gray-400 mb-2">
              Enter a channel name or handle (e.g., @MrBeast). This costs 100 API quota units.
            </p>
            <div className="flex space-x-2">
              <input
                type="text"
                id="channel-search"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="flex-grow bg-gray-700 border border-gray-600 rounded-md shadow-sm p-2 text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-teal-500"
                placeholder="@MKBHD"
              />
              <button
                type="submit"
                disabled={isAdding}
                className="px-4 py-2 bg-teal-600 text-white rounded-md disabled:opacity-50 disabled:cursor-not-allowed hover:bg-teal-500"
              >
                {isAdding ? 'Adding...' : 'Add'}
              </button>
            </div>
          </div>
          {/* --- Message Area --- */}
          {message && <Alert message={message.text} type={message.type} />}
        </form>
      </div>

      {/* --- Section 2: Current Channels List --- */}
      <div>
        <h2 className="text-2xl font-bold text-white mb-4">Currently Tracking</h2>
        <div className="bg-gray-800 shadow-md rounded-lg overflow-hidden">
          {loadingList ? (
            <p className="text-gray-400 p-4 text-center">Loading channels...</p>
          ) : (
            <ul className="divide-y divide-gray-700">
              {channels.length === 0 ? (
                <p className="text-gray-400 p-4 text-center">No channels are being tracked.</p>
              ) : (
                channels.map((channel) => (
                  <li key={channel.channel_id} className="p-4 flex justify-between items-center hover:bg-gray-700">
                    <div>
                      <p className="text-lg font-medium text-white">{channel.channel_name}</p>
                      <p className="text-sm text-gray-400">{channel.channel_id}</p>
                    </div>
                    <button
                      onClick={() => handleDeleteChannel(channel.channel_id, channel.channel_name)}
                      className="px-3 py-1 bg-red-700 text-white text-sm rounded-md disabled:opacity-50 hover:bg-red-600"
                    >
                      Delete
                    </button>
                  </li>
                ))
              )}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
};

export default ManageChannelsPage;