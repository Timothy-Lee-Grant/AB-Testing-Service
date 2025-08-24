package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/feature-flags/backend/internal/cache"
	"github.com/feature-flags/backend/internal/handlers"
	"github.com/feature-flags/backend/internal/repository"
	"github.com/feature-flags/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	_ "github.com/lib/pq"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Feature Flag Service API
// @version 1.0
// @description A distributed feature flag and A/B testing service
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	// Initialize logger
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetOutput(os.Stdout)
	
	// Set log level from environment
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		if lvl, err := logrus.ParseLevel(level); err == nil {
			log.SetLevel(lvl)
		}
	}

	// Load configuration from environment
	config := loadConfig()

	// Initialize database
	db, err := initDatabase(config)
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize database")
	}
	defer db.Close()

	// Initialize Redis cache
	redisCache, err := initCache(config)
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize cache")
	}
	defer redisCache.Close()

	// Initialize repository
	repo := repository.NewPostgresRepository(db)

	// Initialize service
	featureFlagService := service.NewFeatureFlagService(repo, redisCache, log)

	// Initialize handlers
	featureFlagHandler := handlers.NewFeatureFlagHandler(featureFlagService, log)
	healthHandler := handlers.NewHealthHandler(repo, redisCache, log)

	// Initialize Gin router
	router := gin.New()
	
	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Setup routes
	setupRoutes(router, featureFlagHandler, healthHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", config.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.WithField("port", config.Port).Info("Starting server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.WithError(err).Fatal("Server forced to shutdown")
	}

	log.Info("Server exited")
}

// Config holds application configuration
type Config struct {
	Port           string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	RedisHost      string
	RedisPort      string
	RedisPassword  string
	RedisDB        int
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	return &Config{
		Port:          getEnv("PORT", "8081"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBName:        getEnv("DB_NAME", "feature_flags"),
		DBUser:        getEnv("DB_USER", "feature_user"),
		DBPassword:    getEnv("DB_PASSWORD", "feature_password"),
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       0,
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// initDatabase initializes the database connection
func initDatabase(config *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

// initCache initializes the Redis cache
func initCache(config *Config) (cache.Cache, error) {
	redisAddr := fmt.Sprintf("%s:%s", config.RedisHost, config.RedisPort)
	cache := cache.NewRedisCache(redisAddr, config.RedisPassword, config.RedisDB)
	
	// Test the connection
	if err := cache.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping cache: %w", err)
	}

	return cache, nil
}

// setupRoutes configures the HTTP routes
func setupRoutes(router *gin.Engine, featureFlagHandler *handlers.FeatureFlagHandler, healthHandler *handlers.HealthHandler) {
	// Health check routes
	router.GET("/health", healthHandler.Health)
	router.GET("/ready", healthHandler.Ready)
	router.GET("/stats", healthHandler.Stats)

	// API routes
	api := router.Group("/api/v1")
	{
		// Feature flag routes
		flags := api.Group("/flags")
		{
			flags.GET("", featureFlagHandler.ListFlags)
			flags.POST("", featureFlagHandler.CreateFlag)
			flags.GET("/stats", featureFlagHandler.GetAllFlagStats)
			flags.POST("/refresh-cache", featureFlagHandler.RefreshCache)
			
			flags.GET("/:flagKey", featureFlagHandler.EvaluateFlag)
			flags.PATCH("/:flagKey", featureFlagHandler.UpdateFlag)
			flags.DELETE("/:flagKey", featureFlagHandler.DeleteFlag)
			flags.GET("/:flagKey/stats", featureFlagHandler.GetFlagStats)
			flags.GET("/:flagKey/audit", featureFlagHandler.GetAuditLog)
		}
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Feature Flag Service API",
			"version": "1.0.0",
			"docs":    "/swagger/index.html",
		})
	})
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}
