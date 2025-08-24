import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: `${API_BASE_URL}/api/v1`,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Add any auth headers here if needed
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response;
  },
  (error) => {
    // Handle common errors
    if (error.response?.status === 401) {
      // Handle unauthorized
      console.error('Unauthorized access');
    } else if (error.response?.status === 500) {
      console.error('Server error:', error.response.data);
    }
    return Promise.reject(error);
  }
);

// Feature Flag API
export const featureFlagAPI = {
  // Get all feature flags
  getFlags: () => api.get('/flags'),
  
  // Get a specific feature flag
  getFlag: (flagKey) => api.get(`/flags/${flagKey}`),
  
  // Create a new feature flag
  createFlag: (data) => api.post('/flags', data),
  
  // Update a feature flag
  updateFlag: (flagKey, data) => api.patch(`/flags/${flagKey}`, data),
  
  // Delete a feature flag
  deleteFlag: (flagKey) => api.delete(`/flags/${flagKey}`),
  
  // Evaluate a feature flag
  evaluateFlag: (flagKey, userId) => api.get(`/flags/${flagKey}?userId=${userId}`),
  
  // Get flag statistics
  getFlagStats: (flagKey) => api.get(`/flags/${flagKey}/stats`),
  
  // Get all flag statistics
  getAllFlagStats: () => api.get('/flags/stats'),
  
  // Get audit log
  getAuditLog: (flagKey, limit = 50) => api.get(`/flags/${flagKey}/audit?limit=${limit}`),
  
  // Refresh cache
  refreshCache: () => api.post('/flags/refresh-cache'),
};

// Health API
export const healthAPI = {
  // Get health status
  getHealth: () => api.get('/health'),
  
  // Get readiness status
  getReady: () => api.get('/ready'),
  
  // Get service stats
  getStats: () => api.get('/stats'),
};

export default api;
