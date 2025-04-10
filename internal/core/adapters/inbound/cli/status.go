package cli

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/config"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/logger"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/cobra"
)

// StatusCommand is a named type for the status command
type StatusCommand *cobra.Command

// StatusCheckResult represents the result of a service check
type StatusCheckResult struct {
	Service   string
	Status    string
	Error     error
	Timestamp time.Time
}

// NewStatusCommand creates a new command to check services status
func NewStatusCommand(cfg *config.Config, db *sqlx.DB, redis *redis.Client, logger logger.Logger) StatusCommand {
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check status of internal services",
		Long:  `Check connectivity and status of internal services like database, Redis, logs, etc.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Checking services status...")

			results := []StatusCheckResult{}

			// Check PostgreSQL database
			dbResult := checkDatabase(db)
			results = append(results, dbResult)

			// Check Redis
			redisResult := checkRedis(redis)
			results = append(results, redisResult)

			// Check logs (directory and permissions)
			logsResult := checkLogs(logger)
			results = append(results, logsResult)

			// Show results
			fmt.Println("\nService Status Check Results:")
			fmt.Println("=============================")
			for _, result := range results {
				statusSymbol := "✅"
				if result.Status != "OK" {
					statusSymbol = "❌"
				}

				fmt.Printf("%s %s: %s\n", statusSymbol, result.Service, result.Status)
				if result.Error != nil {
					fmt.Printf("   Error: %v\n", result.Error)
				}
			}
		},
	}

	return statusCmd
}

// checkDatabase checks the database connection
func checkDatabase(db *sqlx.DB) StatusCheckResult {
	result := StatusCheckResult{
		Service:   "PostgreSQL Database",
		Timestamp: time.Now(),
	}

	if db == nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("database connection is nil")
		return result
	}

	err := db.Ping()
	if err != nil {
		result.Status = "ERROR"
		result.Error = err
		return result
	}

	// Check if we can execute a simple query
	var dbVersion string
	err = db.QueryRow("SELECT version()").Scan(&dbVersion)
	if err != nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("cannot execute query: %w", err)
		return result
	}

	result.Status = "OK"
	return result
}

// checkRedis checks the Redis connection
func checkRedis(client *redis.Client) StatusCheckResult {
	result := StatusCheckResult{
		Service:   "Redis Cache",
		Timestamp: time.Now(),
	}

	if client == nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("redis client is nil")
		return result
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Try to PING Redis
	pong, err := client.Ping(ctx).Result()
	if err != nil {
		result.Status = "ERROR"
		result.Error = err
		return result
	}

	if pong != "PONG" {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("unexpected response from Redis: %s", pong)
		return result
	}

	// Check if we can perform basic operations
	testKey := "test:status:check"
	err = client.Set(ctx, testKey, "ok", 5*time.Second).Err()
	if err != nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("cannot set key: %w", err)
		return result
	}

	val, err := client.Get(ctx, testKey).Result()
	if err != nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("cannot get key: %w", err)
		return result
	}

	if val != "ok" {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("unexpected value: %s", val)
		return result
	}

	result.Status = "OK"
	return result
}

// checkLogs checks if we can write to logs
func checkLogs(logger logger.Logger) StatusCheckResult {
	result := StatusCheckResult{
		Service:   "Logging System",
		Timestamp: time.Now(),
	}

	if logger == nil {
		result.Status = "ERROR"
		result.Error = fmt.Errorf("logger is nil")
		return result
	}

	// Try to write a test log
	testMessage := fmt.Sprintf("Status check test log entry at %s", time.Now().Format(time.RFC3339))

	// Catch any panic that might occur while writing logs
	defer func() {
		if r := recover(); r != nil {
			result.Status = "ERROR"
			result.Error = fmt.Errorf("panic while writing to log: %v", r)
		}
	}()

	// Try writing at different levels to ensure they work
	logger.Infof("Info: %s", testMessage)
	logger.Errorf("Error test: %s", testMessage)

	// If we got here without errors, assume everything is OK
	result.Status = "OK"
	return result
}
