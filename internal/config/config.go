package config

import (
	"github.com/charmbracelet/log"
)

type Config struct {
	Debug       bool
	VersionInfo bool
}

func NewConfig() *Config {
	return &Config{
		Debug:       false,
		VersionInfo: false,
	}
}

func (c *Config) ConfigureLogger(logger *log.Logger) {
	if c.Debug {
		logger.SetLevel(log.DebugLevel)
		logger.Debug("Debug logging enabled")
	}
}