package service

import (
	"testing"
	"time"

	"github.com/feature-flags/backend/internal/models"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of the repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetFeatureFlag(flagKey string) (*models.FeatureFlag, error) {
	args := m.Called(flagKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FeatureFlag), args.Error(1)
}

func (m *MockRepository) ListFeatureFlags() ([]*models.FeatureFlag, error) {
	args := m.Called()
	return args.Get(0).([]*models.FeatureFlag), args.Error(1)
}

func (m *MockRepository) CreateFeatureFlag(flag *models.FeatureFlag) error {
	args := m.Called(flag)
	return args.Error(0)
}

func (m *MockRepository) UpdateFeatureFlag(flagKey string, updates map[string]interface{}) error {
	args := m.Called(flagKey, updates)
	return args.Error(0)
}

func (m *MockRepository) DeleteFeatureFlag(flagKey string) error {
	args := m.Called(flagKey)
	return args.Error(0)
}

func (m *MockRepository) LogEvaluation(evaluation *models.FeatureFlagEvaluation) error {
	args := m.Called(evaluation)
	return args.Error(0)
}

func (m *MockRepository) LogAudit(audit *models.FeatureFlagAudit) error {
	args := m.Called(audit)
	return args.Error(0)
}

func (m *MockRepository) GetFeatureFlagStats(flagKey string) (*models.FeatureFlagStats, error) {
	args := m.Called(flagKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FeatureFlagStats), args.Error(1)
}

func (m *MockRepository) GetAllFeatureFlagStats() ([]*models.FeatureFlagStats, error) {
	args := m.Called()
	return args.Get(0).([]*models.FeatureFlagStats), args.Error(1)
}

func (m *MockRepository) GetAuditLog(flagKey string, limit int) ([]*models.FeatureFlagAudit, error) {
	args := m.Called(flagKey, limit)
	return args.Get(0).([]*models.FeatureFlagAudit), args.Error(1)
}

func (m *MockRepository) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockCache is a mock implementation of the cache interface
type MockCache struct {
	mock.Mock
}

func (m *MockCache) GetFeatureFlag(flagKey string) (*models.FeatureFlag, error) {
	args := m.Called(flagKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FeatureFlag), args.Error(1)
}

func (m *MockCache) SetFeatureFlag(flag *models.FeatureFlag, ttl time.Duration) error {
	args := m.Called(flag, ttl)
	return args.Error(0)
}

func (m *MockCache) DeleteFeatureFlag(flagKey string) error {
	args := m.Called(flagKey)
	return args.Error(0)
}

func (m *MockCache) GetAllFeatureFlags() ([]*models.FeatureFlag, error) {
	args := m.Called()
	return args.Get(0).([]*models.FeatureFlag), args.Error(1)
}

func (m *MockCache) SetAllFeatureFlags(flags []*models.FeatureFlag, ttl time.Duration) error {
	args := m.Called(flags, ttl)
	return args.Error(0)
}

func (m *MockCache) ClearAllFeatureFlags() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockCache) Ping() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockCache) GetStats() (map[string]interface{}, error) {
	args := m.Called()
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockCache) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestFeatureFlagService_EvaluateFlag(t *testing.T) {
	tests := []struct {
		name           string
		flagKey        string
		userID         string
		setupMocks     func(*MockRepository, *MockCache)
		expectedResult *models.FeatureFlagEvaluation
		expectError    bool
	}{
		{
			name:    "Flag not found",
			flagKey: "non-existent",
			userID:  "user123",
			setupMocks: func(repo *MockRepository, cache *MockCache) {
				cache.On("GetFeatureFlag", "non-existent").Return(nil, nil)
				repo.On("GetFeatureFlag", "non-existent").Return(nil, nil)
			},
			expectedResult: &models.FeatureFlagEvaluation{
				FlagKey:   "non-existent",
				UserID:    "user123",
				Enabled:   false,
				Reason:    "flag_not_found",
			},
			expectError: false,
		},
		{
			name:    "Flag disabled",
			flagKey: "disabled-flag",
			userID:  "user123",
			setupMocks: func(repo *MockRepository, cache *MockCache) {
				flag := &models.FeatureFlag{
					FlagKey:          "disabled-flag",
					Name:             "Disabled Flag",
					Enabled:          false,
					RolloutPercentage: 0,
				}
				cache.On("GetFeatureFlag", "disabled-flag").Return(flag, nil)
				repo.On("LogEvaluation", mock.AnythingOfType("*models.FeatureFlagEvaluation")).Return(nil)
			},
			expectedResult: &models.FeatureFlagEvaluation{
				FlagKey: "disabled-flag",
				UserID:  "user123",
				Enabled: false,
				Reason:  models.ReasonDisabled,
			},
			expectError: false,
		},
		{
			name:    "User in whitelist",
			flagKey: "whitelist-flag",
			userID:  "whitelisted-user",
			setupMocks: func(repo *MockRepository, cache *MockCache) {
				flag := &models.FeatureFlag{
					FlagKey:          "whitelist-flag",
					Name:             "Whitelist Flag",
					Enabled:          true,
					RolloutPercentage: 50,
					UserWhitelist:    models.StringArray{"whitelisted-user"},
				}
				cache.On("GetFeatureFlag", "whitelist-flag").Return(flag, nil)
				repo.On("LogEvaluation", mock.AnythingOfType("*models.FeatureFlagEvaluation")).Return(nil)
			},
			expectedResult: &models.FeatureFlagEvaluation{
				FlagKey: "whitelist-flag",
				UserID:  "whitelisted-user",
				Enabled: true,
				Reason:  models.ReasonWhitelist,
			},
			expectError: false,
		},
		{
			name:    "User in blacklist",
			flagKey: "blacklist-flag",
			userID:  "blacklisted-user",
			setupMocks: func(repo *MockRepository, cache *MockCache) {
				flag := &models.FeatureFlag{
					FlagKey:          "blacklist-flag",
					Name:             "Blacklist Flag",
					Enabled:          true,
					RolloutPercentage: 100,
					UserBlacklist:    models.StringArray{"blacklisted-user"},
				}
				cache.On("GetFeatureFlag", "blacklist-flag").Return(flag, nil)
				repo.On("LogEvaluation", mock.AnythingOfType("*models.FeatureFlagEvaluation")).Return(nil)
			},
			expectedResult: &models.FeatureFlagEvaluation{
				FlagKey: "blacklist-flag",
				UserID:  "blacklisted-user",
				Enabled: false,
				Reason:  models.ReasonBlacklist,
			},
			expectError: false,
		},
		{
			name:    "Percentage rollout - user included",
			flagKey: "rollout-flag",
			userID:  "user123",
			setupMocks: func(repo *MockRepository, cache *MockCache) {
				flag := &models.FeatureFlag{
					FlagKey:          "rollout-flag",
					Name:             "Rollout Flag",
					Enabled:          true,
					RolloutPercentage: 100, // 100% rollout
				}
				cache.On("GetFeatureFlag", "rollout-flag").Return(flag, nil)
				repo.On("LogEvaluation", mock.AnythingOfType("*models.FeatureFlagEvaluation")).Return(nil)
			},
			expectedResult: &models.FeatureFlagEvaluation{
				FlagKey: "rollout-flag",
				UserID:  "user123",
				Enabled: true,
				Reason:  models.ReasonPercentageRollout,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockRepo := new(MockRepository)
			mockCache := new(MockCache)
			tt.setupMocks(mockRepo, mockCache)

			// Create service
			log := logrus.New()
			service := NewFeatureFlagService(mockRepo, mockCache, log)

			// Execute test
			result, err := service.EvaluateFlag(tt.flagKey, tt.userID)

			// Assertions
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedResult.FlagKey, result.FlagKey)
				assert.Equal(t, tt.expectedResult.UserID, result.UserID)
				assert.Equal(t, tt.expectedResult.Enabled, result.Enabled)
				assert.Equal(t, tt.expectedResult.Reason, result.Reason)
			}

			// Verify mocks
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestFeatureFlagService_isUserInRollout(t *testing.T) {
	service := &FeatureFlagService{}

	tests := []struct {
		name      string
		userID    string
		flagKey   string
		percentage int
		expected  bool
	}{
		{
			name:      "0% rollout",
			userID:    "user123",
			flagKey:   "test-flag",
			percentage: 0,
			expected:  false,
		},
		{
			name:      "100% rollout",
			userID:    "user123",
			flagKey:   "test-flag",
			percentage: 100,
			expected:  true,
		},
		{
			name:      "50% rollout - deterministic",
			userID:    "user123",
			flagKey:   "test-flag",
			percentage: 50,
			expected:  true, // This will be deterministic based on the hash
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.isUserInRollout(tt.userID, tt.flagKey, tt.percentage)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFeatureFlagService_CreateFlag(t *testing.T) {
	mockRepo := new(MockRepository)
	mockCache := new(MockCache)
	log := logrus.New()
	service := NewFeatureFlagService(mockRepo, mockCache, log)

	req := &models.CreateFeatureFlagRequest{
		FlagKey:          "test-flag",
		Name:             "Test Flag",
		Description:      "A test flag",
		Enabled:          true,
		RolloutPercentage: 50,
		UserWhitelist:    models.StringArray{"user1"},
		UserBlacklist:    models.StringArray{"user2"},
	}

	// Setup mocks
	mockRepo.On("GetFeatureFlag", "test-flag").Return(nil, nil)
	mockRepo.On("CreateFeatureFlag", mock.AnythingOfType("*models.FeatureFlag")).Return(nil)
	mockRepo.On("LogAudit", mock.AnythingOfType("*models.FeatureFlagAudit")).Return(nil)
	mockCache.On("SetFeatureFlag", mock.AnythingOfType("*models.FeatureFlag"), mock.AnythingOfType("time.Duration")).Return(nil)

	// Execute
	result, err := service.CreateFlag(req)

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, req.FlagKey, result.FlagKey)
	assert.Equal(t, req.Name, result.Name)
	assert.Equal(t, req.Enabled, result.Enabled)

	// Verify mocks
	mockRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestFeatureFlagService_DeleteFlag(t *testing.T) {
	mockRepo := new(MockRepository)
	mockCache := new(MockCache)
	log := logrus.New()
	service := NewFeatureFlagService(mockRepo, mockCache, log)

	flagKey := "test-flag"
	flag := &models.FeatureFlag{
		FlagKey: flagKey,
		Name:    "Test Flag",
	}

	// Setup mocks
	mockRepo.On("GetFeatureFlag", flagKey).Return(flag, nil)
	mockRepo.On("DeleteFeatureFlag", flagKey).Return(nil)
	mockRepo.On("LogAudit", mock.AnythingOfType("*models.FeatureFlagAudit")).Return(nil)
	mockCache.On("DeleteFeatureFlag", flagKey).Return(nil)

	// Execute
	err := service.DeleteFlag(flagKey)

	// Assertions
	assert.NoError(t, err)

	// Verify mocks
	mockRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}
