import React from 'react';
import { Link } from 'react-router-dom';

/**
 * Reusable Header component
 */
const Header: React.FC = () => {
  return (
    <header className="bg-gray-800 text-white shadow-md">
      <nav className="container mx-auto px-4 py-4 flex justify-between items-center">
        <Link to="/" className="text-xl font-bold text-teal-400 hover:text-teal-300">
          YT-Tracker
        </Link>
        <div className="flex flex-wrap space-x-4">
          <Link to="/" className="hover:text-gray-300">
            Home
          </Link>
          <Link to="/table-a" className="hover:text-gray-300">
            Table A (Metrics)
          </Link>
          <Link to="/table-b" className="hover:text-gray-300">
            Table B (Summary)
          </Link>{' '}
          {/* <-- NEW */}
          <Link to="/manage-channels" className="hover:text-gray-300">
            Manage Channels
          </Link>
        </div>
      </nav>
    </header>
  );
};

/**
 * Reusable Footer component
 */
const Footer: React.FC = () => {
  return (
    <footer className="bg-gray-800 text-gray-400 text-center p-4 mt-8">
      © {new Date().getFullYear()} YouTube Tracker App
    </footer>
  );
};

/**
 * Main Layout for the application
 */
export const Layout: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <div className="min-h-screen flex flex-col">
      <Header />
      <main className="flex-grow container mx-auto px-4 py-8">
        {children}
      </main>
      <Footer />
    </div>
  );
};