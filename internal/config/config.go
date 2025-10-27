package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/knadh/koanf/v2"
	koanfjson "github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/confmap"
	koanfyaml "github.com/knadh/koanf/parsers/yaml"
	koanftoml "github.com/knadh/koanf/parsers/toml"
)


// Options holds configuration loading options
type Options struct {
	// File options
	ConfigFileName string
	ConfigDirName  string
	ConfigDirPath  string
	EnvPrefix      string

	// Search paths (in order of priority)
	SearchPaths []string

	// Validation options
	MinPort         int
	MaxPort         int
	ValidLogLevels  []string

	// File format options
	Format         string // "json", "yaml", "toml"
	PrettyPrint    bool
	FileMode       os.FileMode
}

// DefaultOptions returns sensible default configuration options
func DefaultOptions() *Options {
	return &Options{
		// File options
		ConfigFileName: "config.json",
		ConfigDirName:  "go-cli-scaffold",
		ConfigDirPath:  ".config",
		EnvPrefix:      "APP_",

		// Search paths (in order of priority)
		SearchPaths: []string{
			"./config.json", // Current directory
		},

		// Validation options
		MinPort: 1,
		MaxPort: 65535,
		ValidLogLevels: []string{"debug", "info", "warn", "error", "fatal"},

		// File format options
		Format:      "json",
		PrettyPrint: true,
		FileMode:    0644,
	}
}

// Config holds the application configuration
type Config struct {
	App struct {
		Name        string `koanf:"name" default:"go-cli-scaffold"`
		Version     string `koanf:"version" default:"dev"`
		Description string `koanf:"description" default:"A scaffolded Go CLI application"`
	} `koanf:"app"`

	Log struct {
		Level  string `koanf:"level" default:"info"`
		Prefix string `koanf:"prefix" default:"go-cli-scaffold"`
		Format string `koanf:"format" default:"text"`
	} `koanf:"log"`

	Server struct {
		Host string `koanf:"host" default:"localhost"`
		Port int    `koanf:"port" default:"8080"`
	} `koanf:"server"`
}

// extractDefaultsFromStruct extracts default values from struct tags
func extractDefaultsFromStruct(config interface{}) (map[string]interface{}, error) {
	log.Helper()

	defaults := make(map[string]interface{})
	val := reflect.ValueOf(config)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return defaults, fmt.Errorf("config must be a struct or pointer to struct")
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)
		koanfTag := field.Tag.Get("koanf")
		defaultTag := field.Tag.Get("default")

		if koanfTag != "" && defaultTag != "" {
			// Handle nested structs
			if fieldValue.Kind() == reflect.Struct {
				nestedDefaults, err := extractDefaultsFromStruct(fieldValue.Interface())
				if err != nil {
					return nil, fmt.Errorf("failed to extract defaults from nested struct %s: %w", koanfTag, err)
				}
				// Prefix nested keys with parent key
				for nestedKey, nestedValue := range nestedDefaults {
					defaults[koanfTag+"."+nestedKey] = nestedValue
				}
			} else {
				// Convert default value to appropriate type
				convertedValue, err := convertDefaultValue(defaultTag, fieldValue.Type())
				if err != nil {
					log.Warn("Failed to convert default value", "key", koanfTag, "default", defaultTag, "type", fieldValue.Type(), "error", err)
					continue
				}
				defaults[koanfTag] = convertedValue
			}
		}
	}

	return defaults, nil
}

// convertDefaultValue converts string default value to appropriate type
func convertDefaultValue(value string, targetType reflect.Type) (interface{}, error) {
	switch targetType.Kind() {
	case reflect.String:
		return value, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.ParseInt(value, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.ParseUint(value, 10, 64)
	case reflect.Float32, reflect.Float64:
		return strconv.ParseFloat(value, 64)
	case reflect.Bool:
		return strconv.ParseBool(value)
	default:
		return value, nil
	}
}

// getParser returns the appropriate parser based on format
func getParser(format string) (koanf.Parser, error) {
	log.Helper()

	switch strings.ToLower(format) {
	case "json":
		return koanfjson.Parser(), nil
	case "yaml", "yml":
		return koanfyaml.Parser(), nil
	case "toml":
		return koanftoml.Parser(), nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

// newDefaultConfig creates a new configuration with default values
func newDefaultConfig() *Config {
	return &Config{}
}

// findConfigFile searches for config files in standard locations
func findConfigFile(options *Options) (string, error) {
	log.Helper()

	// Check each search path in order
	for _, path := range options.SearchPaths {
		if _, err := os.Stat(path); err == nil {
			log.Debug("Found config file", "path", path)
			return path, nil
		}
	}

	// Check home directory if not in search paths
	home, err := os.UserHomeDir()
	if err != nil {
		log.Warn("Could not determine home directory", "error", err)
	} else {
		homeConfig := filepath.Join(home, options.ConfigDirPath, options.ConfigDirName, options.ConfigFileName)
		if _, err := os.Stat(homeConfig); err == nil {
			log.Debug("Found config file in home directory", "path", homeConfig)
			return homeConfig, nil
		}
	}

	return "", nil
}

// LoadAuto loads configuration automatically from standard locations
// If no config file exists, it creates one with defaults in the current directory
func LoadAuto() (*Config, error) {
	return LoadAutoWithOptions(DefaultOptions())
}

// LoadAutoWithOptions loads configuration with custom options
func LoadAutoWithOptions(options *Options) (*Config, error) {
	log.Helper()

	// First try to find an existing config file
	configPath, err := findConfigFile(options)
	if err != nil {
		log.Error("Failed to search for config file", "error", err)
		return nil, fmt.Errorf("failed to search for config file: %w", err)
	}

	if configPath == "" {
		// No config file found, create one with defaults
		defaultConfig := newDefaultConfig()

		// Create config file in current directory
		if err := defaultConfig.SaveWithOptions(options.ConfigFileName, options); err != nil {
			log.Error("Failed to create default config file", "path", options.ConfigFileName, "error", err)
			return nil, fmt.Errorf("failed to create default config file: %w", err)
		}

		log.Info("Created default configuration file", "path", options.ConfigFileName)
		configPath = options.ConfigFileName
	}

	return LoadWithConfigPathAndOptions(configPath, options)
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	return LoadWithConfigPathAndOptions(configPath, DefaultOptions())
}

// LoadWithConfigPathAndOptions loads configuration with custom options
func LoadWithConfigPathAndOptions(configPath string, options *Options) (*Config, error) {
	log.Helper()

	k := koanf.New(".")

	// Extract defaults from struct tags
	defaultConfig := newDefaultConfig()
	defaults, err := extractDefaultsFromStruct(defaultConfig)
	if err != nil {
		log.Error("Failed to extract defaults from struct", "error", err)
		return nil, fmt.Errorf("failed to extract defaults from struct: %w", err)
	}

	// Load defaults
	if err := k.Load(confmap.Provider(defaults, "."), nil); err != nil {
		log.Error("Failed to load default configuration", "error", err)
		return nil, fmt.Errorf("failed to load default configuration: %w", err)
	}

	// Load config file if provided
	if configPath != "" {
		parser, err := getParser(options.Format)
		if err != nil {
			log.Error("Failed to get parser for format", "format", options.Format, "error", err)
			return nil, fmt.Errorf("failed to get parser for format %s: %w", options.Format, err)
		}

		if err := k.Load(file.Provider(configPath), parser); err != nil {
			log.Error("Failed to load config file", "path", configPath, "error", err)
			return nil, fmt.Errorf("failed to load config file from %s: %w", configPath, err)
		}
		log.Debug("Loaded configuration file", "path", configPath, "format", options.Format)
	}

	// Load environment variables
	if err := k.Load(env.Provider(options.EnvPrefix, ".", func(s string) string {
		// Remove prefix and replace underscores with dots for nested keys
		// e.g., APP_LOG_LEVEL becomes log.level
		return strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(s, options.EnvPrefix), "_", "."))
	}), nil); err != nil {
		log.Error("Failed to load environment variables", "error", err)
		return nil, fmt.Errorf("failed to load environment variables: %w", err)
	}

	var config Config
	if err := k.Unmarshal("", &config); err != nil {
		log.Error("Failed to unmarshal configuration", "error", err)
		return nil, fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	// Validate the loaded configuration
	if err := config.ValidateWithOptions(options); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	log.Debug("Configuration loaded successfully", "app_name", config.App.Name, "log_level", config.Log.Level)
	return &config, nil
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	return c.ValidateWithOptions(DefaultOptions())
}

// ValidateWithOptions validates the configuration values using custom options
func (c *Config) ValidateWithOptions(options *Options) error {
	log.Helper()

	// Validate server port
	if c.Server.Port < options.MinPort || c.Server.Port > options.MaxPort {
		err := fmt.Errorf("server port must be between %d and %d, got %d", options.MinPort, options.MaxPort, c.Server.Port)
		log.Error("Invalid server port", "port", c.Server.Port, "error", err)
		return err
	}

	// Validate log level
	validLevel := false
	for _, level := range options.ValidLogLevels {
		if c.Log.Level == level {
			validLevel = true
			break
		}
	}
	if !validLevel {
		err := fmt.Errorf("invalid log level: %s", c.Log.Level)
		log.Error("Invalid log level", "level", c.Log.Level, "error", err)
		return err
	}

	// Validate required fields
	if c.App.Name == "" {
		err := fmt.Errorf("application name cannot be empty")
		log.Error("Invalid application name", "name", c.App.Name, "error", err)
		return err
	}

	if c.Server.Host == "" {
		err := fmt.Errorf("server host cannot be empty")
		log.Error("Invalid server host", "host", c.Server.Host, "error", err)
		return err
	}

	log.Debug("Configuration validation passed")
	return nil
}

// Save saves the configuration to a file using atomic writes
func (c *Config) Save(path string) error {
	return c.SaveWithOptions(path, DefaultOptions())
}

// SaveWithOptions saves the configuration to a file with custom options
func (c *Config) SaveWithOptions(path string, options *Options) error {
	log.Helper()

	// Validate before saving
	if err := c.ValidateWithOptions(options); err != nil {
		log.Error("Configuration validation failed before saving", "error", err)
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	// Create a temporary koanf instance and load the config
	k := koanf.New(".")

	// Load the config struct into koanf using confmap provider
	saveMap := map[string]interface{}{
		"app.name":        c.App.Name,
		"app.version":     c.App.Version,
		"app.description": c.App.Description,
		"log.level":       c.Log.Level,
		"log.prefix":      c.Log.Prefix,
		"log.format":      c.Log.Format,
		"server.host":     c.Server.Host,
		"server.port":     c.Server.Port,
	}

	if err := k.Load(confmap.Provider(saveMap, "."), nil); err != nil {
		log.Error("Failed to load config into koanf", "error", err)
		return fmt.Errorf("failed to load config into koanf: %w", err)
	}

	// Marshal to the specified format
	var data []byte
	var err error

	if options.PrettyPrint {
		// Pretty print: unmarshal to map, then remarshal with indentation
		var configMap map[string]interface{}
		if err := k.Unmarshal("", &configMap); err != nil {
			log.Error("Failed to unmarshal config for formatting", "error", err)
			return fmt.Errorf("failed to unmarshal config for formatting: %w", err)
		}

		// Use appropriate formatting
		switch options.Format {
		case "json":
			data, err = json.MarshalIndent(configMap, "", "  ")
		default:
			// For non-JSON formats, use koanf marshal
			parser, err := getParser(options.Format)
			if err != nil {
				return fmt.Errorf("failed to get parser for format %s: %w", options.Format, err)
			}
			data, err = k.Marshal(parser)
		}
	} else {
		// Compact format: use koanf directly
		parser, err := getParser(options.Format)
		if err != nil {
			return fmt.Errorf("failed to get parser for format %s: %w", options.Format, err)
		}
		data, err = k.Marshal(parser)
	}

	if err != nil {
		log.Error("Failed to marshal configuration", "format", options.Format, "error", err)
		return fmt.Errorf("failed to marshal configuration as %s: %w", options.Format, err)
	}

	// Atomic write pattern: write to temp file first, then rename
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, options.FileMode); err != nil {
		log.Error("Failed to write temporary config file", "path", tempPath, "error", err)
		return fmt.Errorf("failed to write temporary config file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, path); err != nil {
		// Clean up temp file if rename fails
		os.Remove(tempPath)
		log.Error("Failed to atomically replace config file", "path", path, "error", err)
		return fmt.Errorf("failed to atomically replace config file: %w", err)
	}

	log.Info("Configuration saved successfully", "path", path, "format", options.Format)
	return nil
}

// getParserForFormat returns the appropriate parser for a format (fallback)
func getParserForFormat(format string) koanf.Parser {
	switch strings.ToLower(format) {
	case "json":
		return koanfjson.Parser()
	case "yaml", "yml":
		return koanfyaml.Parser()
	case "toml":
		return koanftoml.Parser()
	default:
		return koanfjson.Parser() // fallback to JSON
	}
}