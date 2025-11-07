import React from 'react';

const HomePage: React.FC = () => {
  return (
    <div className="bg-gray-800 p-6 rounded-lg shadow-lg">
      <h1 className="text-3xl font-bold text-white mb-4">Welcome to YT-Tracker</h1>
      <p className="text-gray-300">
        This is your dashboard for tracking YouTube channel statistics.
      </p>
      <p className="text-gray-300 mt-2">
        Use the links in the header to navigate to the different data tables.
      </p>
    </div>
  );
};

export default HomePage;