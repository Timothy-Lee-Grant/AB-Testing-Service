# Feature Flag Service API Documentation

## Overview

The Feature Flag Service provides a RESTful API for managing and evaluating feature flags. The API supports feature flag creation, updates, deletion, evaluation, and analytics.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

Currently, the API does not require authentication. In production, you should implement proper authentication and authorization.

## Response Format

All API responses are in JSON format and follow this structure:

### Success Response
```json
{
  "data": {...},
  "message": "Success message"
}
```

### Error Response
```json
{
  "error": "Error type",
  "message": "Detailed error message"
}
```

## Endpoints

### Feature Flags

#### 1. Evaluate Feature Flag

Evaluates a feature flag for a specific user.

**Endpoint:** `GET /flags/{flagKey}`

**Parameters:**
- `flagKey` (path): The unique identifier of the feature flag
- `userId` (query): The user ID to evaluate the flag for

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/flags/new-ui?userId=user123"
```

**Example Response:**
```json
{
  "flag_key": "new-ui",
  "user_id": "user123",
  "enabled": true,
  "reason": "percentage_rollout",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Response Fields:**
- `flag_key`: The feature flag identifier
- `user_id`: The user ID that was evaluated
- `enabled`: Whether the feature is enabled for this user
- `reason`: The reason for the evaluation (whitelist, blacklist, percentage_rollout, disabled, flag_not_found)
- `timestamp`: When the evaluation was performed

#### 2. List All Feature Flags

Retrieves all feature flags.

**Endpoint:** `GET /flags`

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/flags"
```

**Example Response:**
```json
[
  {
    "id": 1,
    "flag_key": "new-ui",
    "name": "New User Interface",
    "description": "Rollout of the new user interface design",
    "enabled": true,
    "rollout_percentage": 25,
    "user_whitelist": ["admin", "test-user"],
    "user_blacklist": ["legacy-user"],
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
]
```

#### 3. Create Feature Flag

Creates a new feature flag.

**Endpoint:** `POST /flags`

**Request Body:**
```json
{
  "flag_key": "my-feature",
  "name": "My Feature",
  "description": "Description of the feature",
  "enabled": true,
  "rollout_percentage": 50,
  "user_whitelist": ["user1", "user2"],
  "user_blacklist": ["user3"]
}
```

**Required Fields:**
- `flag_key`: Unique identifier (lowercase, hyphens only)
- `name`: Human-readable name

**Optional Fields:**
- `description`: Description of the feature flag
- `enabled`: Whether the flag is enabled (default: false)
- `rollout_percentage`: Percentage of users to enable for (0-100, default: 0)
- `user_whitelist`: Array of user IDs that always get the feature
- `user_blacklist`: Array of user IDs that never get the feature

**Example Request:**
```bash
curl -X POST "http://localhost:8080/api/v1/flags" \
  -H "Content-Type: application/json" \
  -d '{
    "flag_key": "my-feature",
    "name": "My Feature",
    "description": "A new feature for testing",
    "enabled": true,
    "rollout_percentage": 50
  }'
```

#### 4. Update Feature Flag

Updates an existing feature flag.

**Endpoint:** `PATCH /flags/{flagKey}`

**Request Body:**
```json
{
  "name": "Updated Feature Name",
  "enabled": false,
  "rollout_percentage": 75
}
```

All fields are optional. Only the fields you want to update need to be included.

**Example Request:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/flags/my-feature" \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": false,
    "rollout_percentage": 0
  }'
```

#### 5. Delete Feature Flag

Deletes a feature flag.

**Endpoint:** `DELETE /flags/{flagKey}`

**Example Request:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/flags/my-feature"
```

**Response:** 204 No Content

### Analytics

#### 6. Get Flag Statistics

Retrieves statistics for a specific feature flag.

**Endpoint:** `GET /flags/{flagKey}/stats`

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/flags/new-ui/stats"
```

**Example Response:**
```json
{
  "flag_key": "new-ui",
  "name": "New User Interface",
  "enabled": true,
  "rollout_percentage": 25,
  "total_evaluations": 1000,
  "enabled_count": 250,
  "disabled_count": 750,
  "actual_rollout_percentage": 25.0
}
```

#### 7. Get All Flag Statistics

Retrieves statistics for all feature flags.

**Endpoint:** `GET /flags/stats`

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/flags/stats"
```

#### 8. Get Audit Log

Retrieves audit log entries for a feature flag.

**Endpoint:** `GET /flags/{flagKey}/audit`

**Parameters:**
- `limit` (query): Number of entries to return (default: 50, max: 100)

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/flags/new-ui/audit?limit=10"
```

**Example Response:**
```json
[
  {
    "id": 1,
    "flag_key": "new-ui",
    "action": "created",
    "old_values": null,
    "new_values": {...},
    "changed_by": "system",
    "changed_at": "2024-01-15T10:00:00Z"
  }
]
```

### Cache Management

#### 9. Refresh Cache

Refreshes the cache with all feature flags from the database.

**Endpoint:** `POST /flags/refresh-cache`

**Example Request:**
```bash
curl -X POST "http://localhost:8080/api/v1/flags/refresh-cache"
```

**Example Response:**
```json
{
  "message": "Cache refreshed successfully"
}
```

### Health & Monitoring

#### 10. Health Check

Checks if the service is healthy.

**Endpoint:** `GET /health`

**Example Request:**
```bash
curl "http://localhost:8080/health"
```

**Example Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "services": {
    "database": {
      "status": "healthy"
    },
    "cache": {
      "status": "healthy"
    }
  }
}
```

#### 11. Readiness Check

Checks if the service is ready to serve requests.

**Endpoint:** `GET /ready`

#### 12. Service Statistics

Retrieves service statistics and metrics.

**Endpoint:** `GET /stats`

## Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 201 | Created |
| 204 | No Content |
| 400 | Bad Request - Invalid input |
| 404 | Not Found - Resource not found |
| 409 | Conflict - Resource already exists |
| 500 | Internal Server Error |
| 503 | Service Unavailable |

## Feature Flag Evaluation Logic

The feature flag evaluation follows this priority order:

1. **Whitelist Check**: If the user is in the whitelist, the feature is enabled
2. **Blacklist Check**: If the user is in the blacklist, the feature is disabled
3. **Percentage Rollout**: If the flag is enabled and has a rollout percentage > 0, the user is included based on a deterministic hash
4. **Default**: If none of the above apply, the feature is disabled

### Percentage Rollout Algorithm

The percentage rollout uses a deterministic hash based on the user ID and flag key to ensure consistent results:

1. Creates a SHA-256 hash of `{userId}:{flagKey}`
2. Takes the first 8 characters of the hex string
3. Converts to an integer
4. Calculates bucket: `hashInt % 100`
5. If bucket < rollout_percentage, the feature is enabled

## Rate Limiting

The API includes rate limiting:
- API endpoints: 10 requests/second with burst of 20
- Admin endpoints: 5 requests/second with burst of 10

## Caching

Feature flags are cached in Redis for fast evaluation:
- Cache TTL: 5 minutes
- Cache invalidation: Automatic on flag updates
- Manual refresh: Available via `/flags/refresh-cache` endpoint

## SDK Examples

### JavaScript/Node.js

```javascript
class FeatureFlagClient {
  constructor(baseUrl) {
    this.baseUrl = baseUrl;
  }

  async evaluateFlag(flagKey, userId) {
    const response = await fetch(
      `${this.baseUrl}/api/v1/flags/${flagKey}?userId=${userId}`
    );
    return response.json();
  }

  async isEnabled(flagKey, userId) {
    const result = await this.evaluateFlag(flagKey, userId);
    return result.enabled;
  }
}

// Usage
const client = new FeatureFlagClient('http://localhost:8080');
const isNewUIEnabled = await client.isEnabled('new-ui', 'user123');
```

### Python

```python
import requests

class FeatureFlagClient:
    def __init__(self, base_url):
        self.base_url = base_url

    def evaluate_flag(self, flag_key, user_id):
        response = requests.get(
            f"{self.base_url}/api/v1/flags/{flag_key}",
            params={"userId": user_id}
        )
        return response.json()

    def is_enabled(self, flag_key, user_id):
        result = self.evaluate_flag(flag_key, user_id)
        return result["enabled"]

# Usage
client = FeatureFlagClient("http://localhost:8080")
is_new_ui_enabled = client.is_enabled("new-ui", "user123")
```

## Best Practices

1. **Flag Naming**: Use descriptive, lowercase names with hyphens (e.g., `new-user-interface`)
2. **Rollout Strategy**: Start with low percentages and gradually increase
3. **Monitoring**: Monitor flag usage and performance impact
4. **Cleanup**: Remove unused flags to keep the system clean
5. **Documentation**: Document the purpose and expected behavior of each flag
6. **Testing**: Test flag evaluation logic thoroughly before production use

## Troubleshooting

### Common Issues

1. **Flag not found**: Check if the flag key exists and is spelled correctly
2. **Cache issues**: Use the refresh cache endpoint to reload from database
3. **Performance**: Monitor cache hit rates and database connection health
4. **Rate limiting**: Implement exponential backoff for retries

### Debugging

Enable debug logging by setting `LOG_LEVEL=debug` environment variable.

### Monitoring

Use the health check endpoints to monitor service status:
- `/health` - Overall health
- `/ready` - Readiness for traffic
- `/stats` - Service metrics
