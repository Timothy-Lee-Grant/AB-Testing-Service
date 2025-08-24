# Distributed Feature Flag & A/B Testing Service

A high-performance, scalable feature flag and A/B testing service built with Go, React, Redis, and PostgreSQL.

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Client SDK    │    │   Admin UI      │    │   API Gateway   │
│   (JavaScript)  │    │   (React)       │    │   (Nginx)       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                └───────────────────────┼───────────────────────┐
                                                        │                       │
                                ┌───────────────────────┼───────────────────────┘
                                │                       │
                        ┌───────▼────────┐    ┌─────────▼─────────┐
                        │   API Service  │    │   Admin Service   │
                        │   (Go)         │    │   (Go)            │
                        └───────┬────────┘    └─────────┬─────────┘
                                │                       │
                                └───────────────────────┼───────────────────────┐
                                                        │                       │
                                ┌───────────────────────┼───────────────────────┘
                                │                       │
                        ┌───────▼────────┐    ┌─────────▼─────────┐
                        │     Redis      │    │    PostgreSQL    │
                        │   (Cache)      │    │   (Persistence)  │
                        └─────────────────┘    └─────────────────┘
```

## Features

- **Feature Flags**: Enable/disable features per user or percentage rollout
- **A/B Testing**: Support for user targeting and cohort-based rollouts
- **High Performance**: Redis caching for sub-millisecond flag evaluation
- **Admin Interface**: Web-based UI for managing flags
- **RESTful API**: Clean API for flag evaluation and management
- **Monitoring**: Built-in metrics and logging
- **Scalable**: Horizontal scaling support

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for admin UI development)

### Running with Docker Compose

1. Clone the repository:
```bash
git clone <repository-url>
cd feature-flag-service
```

2. Start all services:
```bash
docker-compose up -d
```

3. Access the services:
- **API Service**: http://localhost:8080
- **Admin UI**: http://localhost:3000
- **API Documentation**: http://localhost:8080/swagger

### Local Development

1. Start dependencies:
```bash
docker-compose up -d redis postgres
```

2. Run the backend:
```bash
cd backend
go run cmd/server/main.go
```

3. Run the admin UI:
```bash
cd admin-ui
npm install
npm start
```

## API Usage

### Check Feature Flag Status

```bash
curl "http://localhost:8080/api/v1/flags/my-feature?userId=user123"
```

Response:
```json
{
  "enabled": true,
  "flagKey": "my-feature",
  "userId": "user123",
  "reason": "percentage_rollout"
}
```

### Create a Feature Flag

```bash
curl -X POST "http://localhost:8080/api/v1/flags" \
  -H "Content-Type: application/json" \
  -d '{
    "key": "new-feature",
    "name": "New Feature",
    "enabled": true,
    "rolloutPercentage": 50,
    "description": "A new feature for testing"
  }'
```

## Project Structure

```
.
├── backend/                 # Go API service
│   ├── cmd/                # Application entry points
│   ├── internal/           # Private application code
│   ├── pkg/                # Public libraries
│   ├── api/                # API definitions
│   └── Dockerfile
├── admin-ui/               # React admin interface
│   ├── src/
│   ├── public/
│   └── Dockerfile
├── docker-compose.yml      # Local development setup
├── Makefile               # Build and deployment commands
└── README.md
```

## Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd admin-ui
npm test
```

### Integration Tests
```bash
make test-integration
```

## Monitoring

The service includes built-in metrics and logging:

- **Metrics**: Request counts, latencies, cache hit rates
- **Logging**: Structured JSON logs
- **Health Checks**: `/health` endpoint for monitoring

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT License
