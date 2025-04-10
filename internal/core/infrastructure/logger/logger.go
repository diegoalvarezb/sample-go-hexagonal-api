package logger

import (
	"github.com/sirupsen/logrus"
)

// Logger defines the logging interface used across the app
type Logger interface {
	Infof(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// NewLogger returns a configured logrus.Logger that implements Logger
func NewLogger() Logger {
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	return log
}
