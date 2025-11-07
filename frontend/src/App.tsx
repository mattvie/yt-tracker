import React, { Suspense, lazy } from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { Layout } from './components/layout/Layout';

// Lazy load the pages
const HomePage = lazy(() => import('./pages/HomePage'));
const TableAPage = lazy(() => import('./pages/TableAPage'));
const TableBPage = lazy(() => import('./pages/TableBPage')); // <-- NEW
const ManageChannelsPage = lazy(() => import('./pages/ManageChannelsPage'));

/**
 * Main application routes
 */
const AppRoutes: React.FC = () => {
  return (
    <Layout>
      <Suspense fallback={<div className="p-4">Loading Page...</div>}>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/table-a" element={<TableAPage />} />
          <Route path="/table-b" element={<TableBPage />} /> {/* <-- NEW */}
          <Route path="/manage-channels" element={<ManageChannelsPage />} />
        </Routes>
      </Suspense>
    </Layout>
  );
};

/**
 * Main App component.
 * Sets up the Router.
 */
function App() {
  return (
    <Router>
      <AppRoutes />
    </Router>
  );
}

export default App;