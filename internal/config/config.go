package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Config holds all application configuration
type Config struct {
	App      AppConfig      `koanf:"app"`
	Logger   LoggerConfig   `koanf:"logger"`
	Features FeaturesConfig `koanf:"features"`
	
	k *koanf.Koanf
}

// AppConfig contains application-level settings
type AppConfig struct {
	Name        string `koanf:"name"`
	Environment string `koanf:"environment"`
	Debug       bool   `koanf:"debug"`
}

// LoggerConfig contains logging settings
type LoggerConfig struct {
	Level  string `koanf:"level"`
	Format string `koanf:"format"`
	Prefix string `koanf:"prefix"`
}

// FeaturesConfig contains feature flags
type FeaturesConfig struct {
	EnableMetrics bool `koanf:"enable_metrics"`
	EnableTracing bool `koanf:"enable_tracing"`
}

// DefaultConfig returns the default configuration values
// This is the single source of truth for default values
func DefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"app": map[string]interface{}{
			"name":        "go-cli-scaffold",
			"environment": "development",
			"debug":       false,
		},
		"logger": map[string]interface{}{
			"level":  "info",
			"format": "text",
			"prefix": "go-cli-scaffold",
		},
		"features": map[string]interface{}{
			"enable_metrics": false,
			"enable_tracing": false,
		},
	}
}

// NewConfig creates a new Config instance with the following priority (highest to lowest):
// 1. CLI flags (loaded later via LoadFromCLI)
// 2. Config file (if specified)
// 3. Default values
func NewConfig() (*Config, error) {
	k := koanf.New(".")
	
	// Load default configuration
	if err := k.Load(confmap.Provider(DefaultConfig(), "."), nil); err != nil {
		return nil, fmt.Errorf("error loading default config: %w", err)
	}
	
	// Load from config file if it exists
	configFile := "config.json" // default config file name
	
	if _, err := os.Stat(configFile); err == nil {
		var parser koanf.Parser
		
		// Determine parser based on file extension
		switch {
		case strings.HasSuffix(configFile, ".yaml") || strings.HasSuffix(configFile, ".yml"):
			parser = yaml.Parser()
		case strings.HasSuffix(configFile, ".json"):
			parser = json.Parser()
		case strings.HasSuffix(configFile, ".toml"):
			parser = toml.Parser()
		default:
			parser = yaml.Parser() // default to YAML
		}
		
		if err := k.Load(file.Provider(configFile), parser); err != nil {
			return nil, fmt.Errorf("error loading config file %s: %w", configFile, err)
		}
	}
	
	config := &Config{k: k}
	
	// Unmarshal into struct
	if err := k.Unmarshal("", config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}
	
	return config, nil
}

// LoadFromCLI loads configuration from CLI flags
// This should be called after CLI flags are parsed
func (c *Config) LoadFromCLI(flagMap map[string]interface{}) error {
	if err := c.k.Load(confmap.Provider(flagMap, "."), nil); err != nil {
		return fmt.Errorf("error loading CLI flags: %w", err)
	}
	
	// Re-unmarshal to update struct
	if err := c.k.Unmarshal("", c); err != nil {
		return fmt.Errorf("error unmarshaling config after CLI load: %w", err)
	}
	
	return nil
}

// ConfigureLogger configures the logger based on the config
func (c *Config) ConfigureLogger(logger *log.Logger) {
	logger.SetPrefix(c.Logger.Prefix)
	
	// Set log level
	switch strings.ToLower(c.Logger.Level) {
	case "debug":
		logger.SetLevel(log.DebugLevel)
	case "info":
		logger.SetLevel(log.InfoLevel)
	case "warn", "warning":
		logger.SetLevel(log.WarnLevel)
	case "error":
		logger.SetLevel(log.ErrorLevel)
	default:
		logger.SetLevel(log.InfoLevel)
	}
	
	if c.App.Debug {
		logger.SetLevel(log.DebugLevel)
		logger.Debug("Debug logging enabled via config")
	}
}

// Get returns a config value by key path
func (c *Config) Get(key string) interface{} {
	return c.k.Get(key)
}

// GetString returns a string config value
func (c *Config) GetString(key string) string {
	return c.k.String(key)
}

// GetBool returns a boolean config value
func (c *Config) GetBool(key string) bool {
	return c.k.Bool(key)
}

// GetInt returns an integer config value
func (c *Config) GetInt(key string) int {
	return c.k.Int(key)
}

// Print prints the current configuration (useful for debugging)
func (c *Config) Print(logger *log.Logger) {
	logger.Info("Current configuration",
		"app.name", c.App.Name,
		"app.environment", c.App.Environment,
		"app.debug", c.App.Debug,
		"logger.level", c.Logger.Level,
		"logger.format", c.Logger.Format,
		"features.enable_metrics", c.Features.EnableMetrics,
		"features.enable_tracing", c.Features.EnableTracing,
	)
}