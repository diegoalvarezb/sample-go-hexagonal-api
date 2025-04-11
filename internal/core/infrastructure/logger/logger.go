package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/config"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

// Logger defines the logging interface used across the app
type Logger interface {
	Infof(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// NewLogger returns a configured logrus.Logger that implements Logger
func NewLogger(config *config.Config) Logger {
	// Create logs directory if it doesn't exist
	logsDir := config.Log.Path
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		fmt.Printf("Error creating logs directory: %v\n", err)
	}

	// Create log file with date
	writer, err := rotatelogs.New(
		filepath.Join(logsDir, "app-%Y-%m-%d.log"),
		rotatelogs.WithMaxAge(config.Log.MaxAge),
		rotatelogs.WithRotationTime(24*time.Hour),
	)
	if err != nil {
		fmt.Printf("Error configuring log rotation: %v\n", err)
	}

	// Configure logrus
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Write to both stdout and file
	if writer != nil {
		log.SetOutput(io.MultiWriter(os.Stdout, writer))
	}

	return log
}
