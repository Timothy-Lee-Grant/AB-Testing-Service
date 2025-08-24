# Feature Flag Service Deployment Guide

## Overview

This guide covers deploying the Feature Flag Service in various environments, from local development to production.

## Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for admin UI development)
- PostgreSQL 15+
- Redis 7+

## Local Development

### Quick Start with Docker Compose

1. **Clone and setup:**
```bash
git clone <repository-url>
cd feature-flag-service
```

2. **Start all services:**
```bash
docker-compose up -d
```

3. **Access services:**
- API: http://localhost:8080
- Admin UI: http://localhost:3000
- API Docs: http://localhost:8080/swagger

### Local Development Setup

1. **Start dependencies only:**
```bash
docker-compose up -d postgres redis
```

2. **Run backend locally:**
```bash
cd backend
go mod download
go run cmd/server/main.go
```

3. **Run admin UI locally:**
```bash
cd admin-ui
npm install
npm start
```

## Production Deployment

### Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Load Balancer │    │   API Gateway   │    │   Admin UI      │
│   (Nginx/ALB)   │    │   (Nginx)       │    │   (React)       │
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

### Environment Variables

Create a `.env` file for production:

```bash
# Database
DB_HOST=your-postgres-host
DB_PORT=5432
DB_NAME=feature_flags
DB_USER=feature_user
DB_PASSWORD=secure-password

# Redis
REDIS_HOST=your-redis-host
REDIS_PORT=6379
REDIS_PASSWORD=secure-redis-password

# Application
PORT=8080
LOG_LEVEL=info
ENVIRONMENT=production

# Admin UI
REACT_APP_API_URL=https://api.yourdomain.com
```

### Docker Production Deployment

1. **Build production images:**
```bash
# Build backend
cd backend
docker build -t feature-flags-api:latest .

# Build admin UI
cd ../admin-ui
docker build -t feature-flags-admin:latest .
```

2. **Create production docker-compose:**
```yaml
version: '3.8'

services:
  api:
    image: feature-flags-api:latest
    environment:
      - DB_HOST=${DB_HOST}
      - DB_PORT=${DB_PORT}
      - DB_NAME=${DB_NAME}
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - REDIS_HOST=${REDIS_HOST}
      - REDIS_PORT=${REDIS_PORT}
      - REDIS_PASSWORD=${REDIS_PASSWORD}
      - LOG_LEVEL=${LOG_LEVEL}
    ports:
      - "8080:8080"
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  admin-ui:
    image: feature-flags-admin:latest
    environment:
      - REACT_APP_API_URL=${REACT_APP_API_URL}
    ports:
      - "3000:3000"
    restart: unless-stopped
    depends_on:
      - api

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
      - ./ssl:/etc/nginx/ssl
    depends_on:
      - api
      - admin-ui
    restart: unless-stopped
```

### Kubernetes Deployment

1. **Create namespace:**
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: feature-flags
```

2. **Create ConfigMap:**
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: feature-flags-config
  namespace: feature-flags
data:
  DB_HOST: "postgres-service"
  DB_PORT: "5432"
  DB_NAME: "feature_flags"
  REDIS_HOST: "redis-service"
  REDIS_PORT: "6379"
  LOG_LEVEL: "info"
```

3. **Create Secret:**
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: feature-flags-secret
  namespace: feature-flags
type: Opaque
data:
  DB_PASSWORD: <base64-encoded-password>
  REDIS_PASSWORD: <base64-encoded-redis-password>
```

4. **Create API Deployment:**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: feature-flags-api
  namespace: feature-flags
spec:
  replicas: 3
  selector:
    matchLabels:
      app: feature-flags-api
  template:
    metadata:
      labels:
        app: feature-flags-api
    spec:
      containers:
      - name: api
        image: feature-flags-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          valueFrom:
            configMapKeyRef:
              name: feature-flags-config
              key: DB_HOST
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: feature-flags-secret
              key: DB_PASSWORD
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
```

5. **Create Service:**
```yaml
apiVersion: v1
kind: Service
metadata:
  name: feature-flags-api-service
  namespace: feature-flags
spec:
  selector:
    app: feature-flags-api
  ports:
  - port: 80
    targetPort: 8080
  type: ClusterIP
```

6. **Create Ingress:**
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: feature-flags-ingress
  namespace: feature-flags
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
spec:
  rules:
  - host: api.yourdomain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: feature-flags-api-service
            port:
              number: 80
```

### Database Setup

1. **PostgreSQL Setup:**
```sql
-- Create database
CREATE DATABASE feature_flags;

-- Create user
CREATE USER feature_user WITH PASSWORD 'secure-password';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE feature_flags TO feature_user;

-- Connect to database and run initialization script
\c feature_flags
\i backend/scripts/init.sql
```

2. **Redis Setup:**
```bash
# Install Redis
sudo apt-get install redis-server

# Configure Redis
sudo nano /etc/redis/redis.conf

# Set password
requirepass secure-redis-password

# Enable persistence
save 900 1
save 300 10
save 60 10000

# Restart Redis
sudo systemctl restart redis
```

### Monitoring and Logging

1. **Prometheus Metrics:**
```yaml
# Add to API deployment
- name: METRICS_PORT
  value: "9090"
```

2. **Grafana Dashboard:**
```json
{
  "dashboard": {
    "title": "Feature Flags Dashboard",
    "panels": [
      {
        "title": "Request Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(http_requests_total[5m])",
            "legendFormat": "{{method}} {{endpoint}}"
          }
        ]
      },
      {
        "title": "Response Time",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))",
            "legendFormat": "95th percentile"
          }
        ]
      }
    ]
  }
}
```

3. **ELK Stack Setup:**
```yaml
# Logstash configuration
input {
  beats {
    port => 5044
  }
}

filter {
  if [fields][service] == "feature-flags" {
    json {
      source => "message"
    }
  }
}

output {
  elasticsearch {
    hosts => ["elasticsearch:9200"]
    index => "feature-flags-%{+YYYY.MM.dd}"
  }
}
```

### Security Considerations

1. **Network Security:**
```bash
# Firewall rules
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

2. **SSL/TLS Configuration:**
```nginx
# Nginx SSL configuration
server {
    listen 443 ssl http2;
    server_name api.yourdomain.com;
    
    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;
    
    location / {
        proxy_pass http://api:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

3. **Authentication:**
```go
// Add JWT middleware to API
func authMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "No authorization header"})
            c.Abort()
            return
        }
        
        // Validate JWT token
        claims, err := validateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        c.Set("user", claims)
        c.Next()
    }
}
```

### Backup and Recovery

1. **Database Backup:**
```bash
#!/bin/bash
# backup.sh
DATE=$(date +%Y%m%d_%H%M%S)
pg_dump -h $DB_HOST -U $DB_USER -d feature_flags > backup_$DATE.sql
gzip backup_$DATE.sql
aws s3 cp backup_$DATE.sql.gz s3://your-backup-bucket/
```

2. **Redis Backup:**
```bash
# Enable RDB persistence
save 900 1
save 300 10
save 60 10000

# Backup RDB file
cp /var/lib/redis/dump.rdb /backup/redis_$(date +%Y%m%d_%H%M%S).rdb
```

3. **Automated Backup:**
```bash
# Add to crontab
0 2 * * * /path/to/backup.sh
```

### Performance Tuning

1. **Database Optimization:**
```sql
-- Add indexes for better performance
CREATE INDEX CONCURRENTLY idx_feature_flags_enabled_created ON feature_flags(enabled, created_at);
CREATE INDEX CONCURRENTLY idx_evaluations_flag_user ON feature_flag_evaluations(flag_key, user_id);
```

2. **Redis Optimization:**
```bash
# Redis configuration
maxmemory 2gb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

3. **Application Tuning:**
```go
// Connection pooling
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(25)
db.SetConnMaxLifetime(5 * time.Minute)

// Cache TTL optimization
const (
    FlagCacheTTL = 5 * time.Minute
    StatsCacheTTL = 1 * time.Minute
)
```

### Disaster Recovery

1. **Multi-Region Setup:**
```yaml
# Deploy to multiple regions
apiVersion: v1
kind: ConfigMap
metadata:
  name: feature-flags-config
data:
  PRIMARY_REGION: "us-west-2"
  FAILOVER_REGION: "us-east-1"
```

2. **Database Replication:**
```sql
-- Primary database
CREATE PUBLICATION feature_flags_pub FOR TABLE feature_flags, feature_flag_evaluations;

-- Replica database
CREATE SUBSCRIPTION feature_flags_sub CONNECTION 'host=primary-db port=5432 dbname=feature_flags user=replica_user password=password' PUBLICATION feature_flags_pub;
```

3. **Health Check and Failover:**
```bash
#!/bin/bash
# health-check.sh
if ! curl -f http://localhost:8080/health; then
    echo "Service unhealthy, triggering failover"
    # Trigger failover logic
fi
```

## Troubleshooting

### Common Issues

1. **Database Connection Issues:**
```bash
# Check database connectivity
psql -h $DB_HOST -U $DB_USER -d feature_flags -c "SELECT 1;"

# Check connection pool
SELECT * FROM pg_stat_activity WHERE datname = 'feature_flags';
```

2. **Redis Connection Issues:**
```bash
# Test Redis connection
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD ping

# Check Redis memory usage
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD info memory
```

3. **Performance Issues:**
```bash
# Check API response times
curl -w "@curl-format.txt" -o /dev/null -s "http://localhost:8080/api/v1/flags/new-ui?userId=test"

# Monitor system resources
htop
iostat -x 1
```

### Log Analysis

1. **Application Logs:**
```bash
# View application logs
docker logs feature-flags-api

# Search for errors
docker logs feature-flags-api 2>&1 | grep ERROR

# Monitor real-time logs
docker logs -f feature-flags-api
```

2. **Database Logs:**
```bash
# PostgreSQL logs
sudo tail -f /var/log/postgresql/postgresql-15-main.log

# Redis logs
sudo tail -f /var/log/redis/redis-server.log
```

### Performance Monitoring

1. **Key Metrics to Monitor:**
- Request latency (p95, p99)
- Request rate (requests/second)
- Error rate
- Cache hit rate
- Database connection pool usage
- Memory usage
- CPU usage

2. **Alerting Rules:**
```yaml
# Prometheus alerting rules
groups:
- name: feature-flags
  rules:
  - alert: HighLatency
    expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 0.5
    for: 2m
    labels:
      severity: warning
    annotations:
      summary: "High latency detected"
      description: "95th percentile latency is above 500ms"

  - alert: HighErrorRate
    expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.05
    for: 2m
    labels:
      severity: critical
    annotations:
      summary: "High error rate detected"
      description: "Error rate is above 5%"
```

## Maintenance

### Regular Maintenance Tasks

1. **Database Maintenance:**
```sql
-- Weekly maintenance
VACUUM ANALYZE feature_flags;
VACUUM ANALYZE feature_flag_evaluations;
REINDEX DATABASE feature_flags;
```

2. **Log Rotation:**
```bash
# Configure logrotate
/var/log/feature-flags/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 feature-flags feature-flags
    postrotate
        systemctl reload feature-flags-api
    endscript
}
```

3. **Cache Warming:**
```bash
# Warm cache after deployment
curl -X POST http://localhost:8080/api/v1/flags/refresh-cache
```

### Updates and Upgrades

1. **Zero-Downtime Deployment:**
```bash
# Blue-green deployment
# Deploy new version to green environment
docker-compose -f docker-compose.green.yml up -d

# Run health checks
./health-check.sh

# Switch traffic
./switch-traffic.sh

# Decommission old version
docker-compose -f docker-compose.blue.yml down
```

2. **Database Migrations:**
```bash
# Run migrations
go run cmd/migrate/main.go

# Verify migration
psql -h $DB_HOST -U $DB_USER -d feature_flags -c "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1;"
```

This deployment guide provides a comprehensive approach to deploying the Feature Flag Service in various environments. Adjust the configurations based on your specific requirements and infrastructure.
