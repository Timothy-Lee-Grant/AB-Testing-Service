import React, { useState } from 'react';
import { useMutation, useQueryClient } from 'react-query';
import { useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { ArrowLeftIcon } from '@heroicons/react/24/outline';
import { featureFlagAPI } from '../services/api';
import toast from 'react-hot-toast';

const CreateFeatureFlag = () => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [userWhitelist, setUserWhitelist] = useState('');
  const [userBlacklist, setUserBlacklist] = useState('');

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
    watch,
  } = useForm();



  const createMutation = useMutation(
    (data) => featureFlagAPI.createFlag(data),
    {
      onSuccess: (response) => {
        queryClient.invalidateQueries('flags');
        toast.success('Feature flag created successfully');
        navigate(`/flags/${response.data.flag_key}`);
      },
      onError: (error) => {
        toast.error(error.response?.data?.message || 'Failed to create feature flag');
      },
    }
  );

  const onSubmit = (data) => {
    const flagData = {
      ...data,
      user_whitelist: userWhitelist.split(',').map(s => s.trim()).filter(s => s),
      user_blacklist: userBlacklist.split(',').map(s => s.trim()).filter(s => s),
    };

    createMutation.mutate(flagData);
  };

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      {/* Header */}
      <div className="flex items-center space-x-4">
        <button
          onClick={() => navigate(-1)}
          className="text-gray-600 hover:text-gray-900"
        >
          <ArrowLeftIcon className="h-6 w-6" />
        </button>
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Create Feature Flag</h1>
          <p className="mt-2 text-sm text-gray-700">
            Create a new feature flag to control feature rollouts
          </p>
        </div>
      </div>

      {/* Form */}
      <div className="bg-white shadow rounded-lg p-6">
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
          {/* Flag Key */}
          <div>
            <label htmlFor="flagKey" className="block text-sm font-medium text-gray-700 mb-2">
              Flag Key *
            </label>
            <input
              type="text"
              id="flagKey"
              {...register('flag_key', { 
                required: 'Flag key is required',
                pattern: {
                  value: /^[a-z0-9-]+$/,
                  message: 'Flag key must contain only lowercase letters, numbers, and hyphens'
                }
              })}
              className={`w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 ${
                errors.flag_key ? 'border-red-300' : 'border-gray-300'
              }`}
              placeholder="my-feature-flag"
            />
            {errors.flag_key && (
              <p className="mt-1 text-sm text-red-600">{errors.flag_key.message}</p>
            )}
          </div>

          {/* Name */}
          <div>
            <label htmlFor="name" className="block text-sm font-medium text-gray-700 mb-2">
              Name *
            </label>
            <input
              type="text"
              id="name"
              {...register('name', { required: 'Name is required' })}
              className={`w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 ${
                errors.name ? 'border-red-300' : 'border-gray-300'
              }`}
              placeholder="My Feature Flag"
            />
            {errors.name && (
              <p className="mt-1 text-sm text-red-600">{errors.name.message}</p>
            )}
          </div>

          {/* Description */}
          <div>
            <label htmlFor="description" className="block text-sm font-medium text-gray-700 mb-2">
              Description
            </label>
            <textarea
              id="description"
              {...register('description')}
              rows={3}
              className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
              placeholder="Describe what this feature flag controls..."
            />
          </div>

          {/* Enabled */}
          <div className="flex items-center">
            <input
              type="checkbox"
              id="enabled"
              {...register('enabled')}
              className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
            />
            <label htmlFor="enabled" className="ml-2 block text-sm text-gray-900">
              Enable this feature flag
            </label>
          </div>

          {/* Rollout Percentage */}
          <div>
            <label htmlFor="rolloutPercentage" className="block text-sm font-medium text-gray-700 mb-2">
              Rollout Percentage
            </label>
            <div className="relative">
              <input
                type="number"
                id="rolloutPercentage"
                {...register('rollout_percentage', { 
                  min: { value: 0, message: 'Percentage must be at least 0' },
                  max: { value: 100, message: 'Percentage must be at most 100' }
                })}
                min="0"
                max="100"
                className={`w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 ${
                  errors.rollout_percentage ? 'border-red-300' : 'border-gray-300'
                }`}
                placeholder="50"
              />
              <div className="absolute inset-y-0 right-0 flex items-center pr-3">
                <span className="text-gray-500 text-sm">%</span>
              </div>
            </div>
            {errors.rollout_percentage && (
              <p className="mt-1 text-sm text-red-600">{errors.rollout_percentage.message}</p>
            )}
            <p className="mt-1 text-sm text-gray-500">
              Percentage of users who should see this feature enabled (0-100)
            </p>
          </div>

          {/* User Whitelist */}
          <div>
            <label htmlFor="userWhitelist" className="block text-sm font-medium text-gray-700 mb-2">
              User Whitelist
            </label>
            <textarea
              id="userWhitelist"
              value={userWhitelist}
              onChange={(e) => setUserWhitelist(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
              placeholder="user1, user2, user3"
            />
            <p className="mt-1 text-sm text-gray-500">
              Comma-separated list of user IDs that should always see this feature enabled
            </p>
          </div>

          {/* User Blacklist */}
          <div>
            <label htmlFor="userBlacklist" className="block text-sm font-medium text-gray-700 mb-2">
              User Blacklist
            </label>
            <textarea
              id="userBlacklist"
              value={userBlacklist}
              onChange={(e) => setUserBlacklist(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
              placeholder="user4, user5, user6"
            />
            <p className="mt-1 text-sm text-gray-500">
              Comma-separated list of user IDs that should never see this feature enabled
            </p>
          </div>

          {/* Submit Button */}
          <div className="flex justify-end space-x-3">
            <button
              type="button"
              onClick={() => navigate(-1)}
              className="px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={isSubmitting || createMutation.isLoading}
              className="px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isSubmitting || createMutation.isLoading ? 'Creating...' : 'Create Flag'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default CreateFeatureFlag;
