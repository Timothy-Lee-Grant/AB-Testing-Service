import React from 'react';
import { useQuery } from 'react-query';
import { Link } from 'react-router-dom';
import { 
  FlagIcon, 
  CheckCircleIcon, 
  XCircleIcon, 
  ChartBarIcon,
  PlusIcon,
  ArrowRightIcon
} from '@heroicons/react/24/outline';
import { featureFlagAPI } from '../services/api';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

const Dashboard = () => {
  const { data: flags, isLoading: flagsLoading } = useQuery('flags', featureFlagAPI.getFlags);
  const { data: stats, isLoading: statsLoading } = useQuery('stats', featureFlagAPI.getAllFlagStats);

  const isLoading = flagsLoading || statsLoading;

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>
    );
  }

  const enabledFlags = flags?.data?.filter(flag => flag.enabled) || [];
  const disabledFlags = flags?.data?.filter(flag => !flag.enabled) || [];
  const totalEvaluations = stats?.data?.reduce((sum, stat) => sum + stat.total_evaluations, 0) || 0;

  const chartData = stats?.data?.slice(0, 10).map(stat => ({
    name: stat.flag_key,
    evaluations: stat.total_evaluations,
    enabled: stat.enabled_count,
    disabled: stat.disabled_count,
  })) || [];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="sm:flex sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
          <p className="mt-2 text-sm text-gray-700">
            Overview of your feature flags and their usage
          </p>
        </div>
        <div className="mt-4 sm:mt-0">
          <Link
            to="/flags/new"
            className="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            <PlusIcon className="h-4 w-4 mr-2" />
            Create Flag
          </Link>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <FlagIcon className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Total Flags</dt>
                  <dd className="text-lg font-medium text-gray-900">{flags?.data?.length || 0}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <CheckCircleIcon className="h-6 w-6 text-green-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Enabled Flags</dt>
                  <dd className="text-lg font-medium text-gray-900">{enabledFlags.length}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <XCircleIcon className="h-6 w-6 text-red-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Disabled Flags</dt>
                  <dd className="text-lg font-medium text-gray-900">{disabledFlags.length}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <ChartBarIcon className="h-6 w-6 text-blue-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Total Evaluations</dt>
                  <dd className="text-lg font-medium text-gray-900">{totalEvaluations.toLocaleString()}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Flag Usage Chart */}
        <div className="bg-white shadow rounded-lg p-6">
          <h3 className="text-lg font-medium text-gray-900 mb-4">Flag Usage</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="name" />
                <YAxis />
                <Tooltip />
                <Bar dataKey="evaluations" fill="#3b82f6" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Recent Flags */}
        <div className="bg-white shadow rounded-lg p-6">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-lg font-medium text-gray-900">Recent Flags</h3>
            <Link
              to="/flags"
              className="text-sm text-primary-600 hover:text-primary-500 flex items-center"
            >
              View all
              <ArrowRightIcon className="h-4 w-4 ml-1" />
            </Link>
          </div>
          <div className="space-y-3">
            {flags?.data?.slice(0, 5).map((flag) => (
              <div key={flag.flag_key} className="flex items-center justify-between p-3 bg-gray-50 rounded-md">
                <div>
                  <h4 className="text-sm font-medium text-gray-900">{flag.name}</h4>
                  <p className="text-xs text-gray-500">{flag.flag_key}</p>
                </div>
                <div className="flex items-center">
                  <span
                    className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                      flag.enabled
                        ? 'bg-green-100 text-green-800'
                        : 'bg-red-100 text-red-800'
                    }`}
                  >
                    {flag.enabled ? 'Enabled' : 'Disabled'}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="bg-white shadow rounded-lg p-6">
        <h3 className="text-lg font-medium text-gray-900 mb-4">Quick Actions</h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          <Link
            to="/flags/new"
            className="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
          >
            <PlusIcon className="h-8 w-8 text-primary-600 mr-3" />
            <div>
              <h4 className="text-sm font-medium text-gray-900">Create New Flag</h4>
              <p className="text-xs text-gray-500">Add a new feature flag</p>
            </div>
          </Link>
          
          <Link
            to="/flags"
            className="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
          >
            <FlagIcon className="h-8 w-8 text-primary-600 mr-3" />
            <div>
              <h4 className="text-sm font-medium text-gray-900">Manage Flags</h4>
              <p className="text-xs text-gray-500">View and edit all flags</p>
            </div>
          </Link>
          
          <button
            onClick={() => featureFlagAPI.refreshCache()}
            className="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors text-left"
          >
            <ChartBarIcon className="h-8 w-8 text-primary-600 mr-3" />
            <div>
              <h4 className="text-sm font-medium text-gray-900">Refresh Cache</h4>
              <p className="text-xs text-gray-500">Update cached data</p>
            </div>
          </button>
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
