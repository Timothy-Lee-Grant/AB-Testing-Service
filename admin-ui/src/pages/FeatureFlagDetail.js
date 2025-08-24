import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from 'react-query';
import { toast } from 'react-hot-toast';
import { 
  ArrowLeftIcon, 
  PencilIcon, 
  TrashIcon,
  CheckIcon,
  XMarkIcon,
  ChartBarIcon
} from '@heroicons/react/24/outline';
import featureFlagAPI from '../services/api';

const FeatureFlagDetail = () => {
  const { flagKey } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [isEditing, setIsEditing] = useState(false);
  const [formData, setFormData] = useState({});

  // Fetch flag details
  const { data: flag, isLoading, error } = useQuery(
    ['flag', flagKey],
    () => featureFlagAPI.getFlag(flagKey),
    {
      onSuccess: (data) => {
        setFormData({
          flag_key: data.flag_key,
          name: data.name,
          description: data.description,
          enabled: data.enabled,
          rollout_percentage: data.rollout_percentage,
          user_whitelist: data.user_whitelist.join(', '),
          user_blacklist: data.user_blacklist.join(', ')
        });
      }
    }
  );

  // Fetch flag statistics
  const { data: stats } = useQuery(
    ['flagStats', flagKey],
    () => featureFlagAPI.getFlagStats(flagKey)
  );

  // Update mutation
  const updateMutation = useMutation(
    (data) => featureFlagAPI.updateFlag(flagKey, data),
    {
      onSuccess: () => {
        toast.success('Feature flag updated successfully!');
        setIsEditing(false);
        queryClient.invalidateQueries(['flag', flagKey]);
        queryClient.invalidateQueries(['flags']);
      },
      onError: (error) => {
        toast.error(error.response?.data?.message || 'Failed to update feature flag');
      }
    }
  );

  // Delete mutation
  const deleteMutation = useMutation(
    () => featureFlagAPI.deleteFlag(flagKey),
    {
      onSuccess: () => {
        toast.success('Feature flag deleted successfully!');
        navigate('/flags');
      },
      onError: (error) => {
        toast.error(error.response?.data?.message || 'Failed to delete feature flag');
      }
    }
  );

  const handleSubmit = (e) => {
    e.preventDefault();
    const data = {
      ...formData,
      user_whitelist: formData.user_whitelist ? formData.user_whitelist.split(',').map(s => s.trim()).filter(s => s) : [],
      user_blacklist: formData.user_blacklist ? formData.user_blacklist.split(',').map(s => s.trim()).filter(s => s) : []
    };
    updateMutation.mutate(data);
  };

  const handleDelete = () => {
    if (window.confirm('Are you sure you want to delete this feature flag? This action cannot be undone.')) {
      deleteMutation.mutate();
    }
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="text-center py-12">
        <div className="text-red-600 mb-4">Failed to load feature flag</div>
        <button
          onClick={() => navigate('/flags')}
          className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700"
        >
          Back to Flags
        </button>
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto p-6">
      {/* Header */}
      <div className="flex items-center justify-between mb-8">
        <div className="flex items-center space-x-4">
          <button
            onClick={() => navigate('/flags')}
            className="p-2 rounded-lg hover:bg-gray-100"
          >
            <ArrowLeftIcon className="h-6 w-6" />
          </button>
          <div>
            <h1 className="text-3xl font-bold text-gray-900">{flag?.name}</h1>
            <p className="text-gray-600">{flag?.flag_key}</p>
          </div>
        </div>
        <div className="flex space-x-3">
          <button
            onClick={() => setIsEditing(!isEditing)}
            className="flex items-center space-x-2 bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700"
          >
            <PencilIcon className="h-5 w-5" />
            <span>{isEditing ? 'Cancel' : 'Edit'}</span>
          </button>
          <button
            onClick={handleDelete}
            className="flex items-center space-x-2 bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700"
          >
            <TrashIcon className="h-5 w-5" />
            <span>Delete</span>
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Main Content */}
        <div className="lg:col-span-2">
          <div className="bg-white rounded-lg shadow p-6">
            <h2 className="text-xl font-semibold mb-4">Flag Details</h2>
            
            {isEditing ? (
              <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Flag Key
                  </label>
                  <input
                    type="text"
                    value={formData.flag_key || ''}
                    onChange={(e) => setFormData({...formData, flag_key: e.target.value})}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    required
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Name
                  </label>
                  <input
                    type="text"
                    value={formData.name || ''}
                    onChange={(e) => setFormData({...formData, name: e.target.value})}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    required
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Description
                  </label>
                  <textarea
                    value={formData.description || ''}
                    onChange={(e) => setFormData({...formData, description: e.target.value})}
                    rows={3}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  />
                </div>
                
                <div className="flex items-center space-x-4">
                  <label className="flex items-center">
                    <input
                      type="checkbox"
                      checked={formData.enabled || false}
                      onChange={(e) => setFormData({...formData, enabled: e.target.checked})}
                      className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <span className="ml-2 text-sm font-medium text-gray-700">Enabled</span>
                  </label>
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Rollout Percentage
                  </label>
                  <input
                    type="number"
                    min="0"
                    max="100"
                    value={formData.rollout_percentage || 0}
                    onChange={(e) => setFormData({...formData, rollout_percentage: parseInt(e.target.value)})}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    User Whitelist (comma-separated)
                  </label>
                  <input
                    type="text"
                    value={formData.user_whitelist || ''}
                    onChange={(e) => setFormData({...formData, user_whitelist: e.target.value})}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    placeholder="user1, user2, user3"
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    User Blacklist (comma-separated)
                  </label>
                  <input
                    type="text"
                    value={formData.user_blacklist || ''}
                    onChange={(e) => setFormData({...formData, user_blacklist: e.target.value})}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    placeholder="user1, user2, user3"
                  />
                </div>
                
                <div className="flex space-x-3 pt-4">
                  <button
                    type="submit"
                    disabled={updateMutation.isLoading}
                    className="flex items-center space-x-2 bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700 disabled:opacity-50"
                  >
                    <CheckIcon className="h-5 w-5" />
                    <span>{updateMutation.isLoading ? 'Saving...' : 'Save Changes'}</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => setIsEditing(false)}
                    className="flex items-center space-x-2 bg-gray-600 text-white px-4 py-2 rounded-lg hover:bg-gray-700"
                  >
                    <XMarkIcon className="h-5 w-5" />
                    <span>Cancel</span>
                  </button>
                </div>
              </form>
            ) : (
              <div className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-500">Flag Key</label>
                    <p className="text-gray-900">{flag?.flag_key}</p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-500">Status</label>
                    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                      flag?.enabled ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'
                    }`}>
                      {flag?.enabled ? 'Enabled' : 'Disabled'}
                    </span>
                  </div>
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-500">Description</label>
                  <p className="text-gray-900">{flag?.description || 'No description provided'}</p>
                </div>
                
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-500">Rollout Percentage</label>
                    <p className="text-gray-900">{flag?.rollout_percentage}%</p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-500">Created</label>
                    <p className="text-gray-900">{new Date(flag?.created_at).toLocaleDateString()}</p>
                  </div>
                </div>
                
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-500">User Whitelist</label>
                    <p className="text-gray-900">
                      {flag?.user_whitelist?.length > 0 ? flag.user_whitelist.join(', ') : 'None'}
                    </p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-500">User Blacklist</label>
                    <p className="text-gray-900">
                      {flag?.user_blacklist?.length > 0 ? flag.user_blacklist.join(', ') : 'None'}
                    </p>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>

        {/* Sidebar */}
        <div className="space-y-6">
          {/* Statistics */}
          <div className="bg-white rounded-lg shadow p-6">
            <h3 className="text-lg font-semibold mb-4 flex items-center">
              <ChartBarIcon className="h-5 w-5 mr-2" />
              Statistics
            </h3>
            {stats ? (
              <div className="space-y-3">
                <div className="flex justify-between">
                  <span className="text-gray-600">Total Evaluations</span>
                  <span className="font-semibold">{stats.total_evaluations}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Enabled</span>
                  <span className="font-semibold text-green-600">{stats.enabled_count}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Disabled</span>
                  <span className="font-semibold text-red-600">{stats.disabled_count}</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">Actual Rollout</span>
                  <span className="font-semibold">{stats.actual_rollout_percentage}%</span>
                </div>
              </div>
            ) : (
              <p className="text-gray-500">No statistics available</p>
            )}
          </div>

          {/* Quick Actions */}
          <div className="bg-white rounded-lg shadow p-6">
            <h3 className="text-lg font-semibold mb-4">Quick Actions</h3>
            <div className="space-y-3">
              <button
                onClick={() => navigate(`/flags/${flagKey}/test`)}
                className="w-full text-left p-3 rounded-lg border border-gray-200 hover:bg-gray-50"
              >
                <div className="font-medium">Test Flag</div>
                <div className="text-sm text-gray-600">Evaluate with different users</div>
              </button>
              <button
                onClick={() => navigate(`/flags/${flagKey}/audit`)}
                className="w-full text-left p-3 rounded-lg border border-gray-200 hover:bg-gray-50"
              >
                <div className="font-medium">View Audit Log</div>
                <div className="text-sm text-gray-600">See change history</div>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default FeatureFlagDetail;
