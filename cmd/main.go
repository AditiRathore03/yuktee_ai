package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"os"

	"yuktee-lead-engine/handler"
	"yuktee-lead-engine/models"
	"yuktee-lead-engine/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	redisclient "github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Load config
	_ = godotenv.Load() // Ignore error if .env doesn't exist

	// 2. Init DB
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "yuktee"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_SSLMODE", "disable"),
	)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate tables
	err = db.AutoMigrate(&models.Lead{}, &models.Signal{}, &models.StateTransition{})
	if err != nil {
		log.Fatalf("Failed to auto-migrate: %v", err)
	}

	// 3. Init Redis
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisOpts := &redisclient.Options{
		Addr:     redisAddr,
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	}
	
	// Upstash requires TLS
	if redisAddr != "localhost:6379" {
		redisOpts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}
	rdb := redisclient.NewClient(redisOpts)

	// Check Redis connection
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}


	// 4. Init Services
	sim := service.NewSimulator()
	processor := service.NewProcessor(db, rdb, sim)

	// Start processor in background
	go processor.Start(context.Background())

	// 5. Init Handlers
	leadHandler := &handler.LeadHandler{
		DB:  db,
		Sim: sim,
	}

	// 6. Init Router
	r := gin.Default()
	
	r.POST("/leads", leadHandler.CreateLead)
	r.GET("/leads/:id", leadHandler.GetLead)

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
