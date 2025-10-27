package logger

import (
	"github.com/charmbracelet/log"
)

type Logger struct {
	*log.Logger
}

func NewLogger() *Logger {
	logger := log.Default()
	logger.SetPrefix("go-cli-scaffold")
	logger.SetLevel(log.InfoLevel)

	return &Logger{Logger: logger}
}

func (l *Logger) LogStartup(version, commit string) {
	l.Info("Starting go-cli-scaffold",
		"version", version,
		"commit", commit,
	)
}

func (l *Logger) LogHello() {
	l.Info("Hello from go-cli-scaffold!")
	l.Debug("This is a debug message")
	l.Warn("This is a warning message")
}

func (l *Logger) LogSuccessfulStartup() {
	l.Debug("Application started successfully")
}