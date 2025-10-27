package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"

	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"
	"go-cli-scaffold/internal/config"
)

var (
	// Version information (can be set during build)
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	var (
		cfg *config.Config
		logger *log.Logger
	)

	// Initialize logger with default settings first
	logger = log.Default()
	logger.SetPrefix("go-cli-scaffold")
	logger.SetLevel(log.InfoLevel)

	cmd := &cli.Command{
		Name:    "go-cli-scaffold",
		Version: Version,
		Usage:   "A scaffolded Go CLI application",
		Description: `This is a scaffolded Go CLI application built with urfave/cli v3
and Charm libraries. It provides a solid foundation for building command-line
applications with proper logging and configuration management.`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"d"},
				Usage:   "enable debug logging output",
			},
			&cli.StringFlag{
				Name:     "config",
				Aliases:  []string{"c"},
				Usage:    "path to configuration file",
				Sources: cli.NewValueSourceChain(
					cli.EnvVar("CONFIG_FILE"),
					cli.EnvVar("APP_CONFIG"),
				),
			},
			&cli.BoolFlag{
				Name:  "version-info",
				Usage: "show detailed version information",
				Action: func(ctx context.Context, cmd *cli.Command, v bool) error {
					if v {
						fmt.Printf("Version: %s\n", Version)
						fmt.Printf("Commit: %s\n", Commit)
						fmt.Printf("Build Date: %s\n", BuildDate)
						os.Exit(0)
					}
					return nil
				},
			},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			// Load configuration
			configPath := cmd.String("config")
			var err error

			if configPath != "" {
				// Load specified config file
				cfg, err = config.Load(configPath)
			} else {
				// Auto-load from standard locations
				cfg, err = config.LoadAuto()
			}

			if err != nil {
				logger.Fatal("Failed to load configuration", "error", err)
			}

			// If we auto-loaded, get the actual config file path from the function
			// This will be the path that LoadAuto() found or created
			if cmd.String("config") == "" {
				// For auto-loaded configs, we want to show the actual path
				// Since LoadAuto() doesn't return the path, we'll use a generic message
				configPath = getActualConfigPath()
			}

			// Configure logger based on config and flags
			// Flags override config file settings
			if cmd.Bool("debug") || cfg.Log.Level == "debug" {
				logger.SetLevel(log.DebugLevel)
				logger.Debug("Debug logging enabled")
			} else {
				// Apply log level from config if not debug
				if level, err := log.ParseLevel(cfg.Log.Level); err == nil {
					logger.SetLevel(level)
				}
			}

			// Set logger prefix from config
			if cfg.Log.Prefix != "" {
				logger.SetPrefix(cfg.Log.Prefix)
			}

			logger.Info("Starting go-cli-scaffold",
				"version", Version,
				"commit", Commit,
				"config_file", configPath,
				"log_level", cfg.Log.Level,
			)

			return ctx, nil
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cfg == nil {
				logger.Fatal("Configuration not loaded")
			}

			logger.Info("Hello from go-cli-scaffold!")
			logger.Debug("This is a debug message")
			logger.Warn("This is a warning message")

			fmt.Println("🎉 go-cli-scaffold is running!")
			fmt.Printf("App Name: %s\n", cfg.App.Name)
			fmt.Printf("Version: %s\n", cfg.App.Version)
			fmt.Printf("Description: %s\n", cfg.App.Description)
			fmt.Printf("Log Level: %s\n", cfg.Log.Level)
			fmt.Printf("Log Prefix: %s\n", cfg.Log.Prefix)
			fmt.Printf("Server: %s:%d\n", cfg.Server.Host, cfg.Server.Port)
			fmt.Printf("Config File: %s\n", cmd.String("config"))

			logger.Debug("Configuration loaded successfully",
				"app_name", cfg.App.Name,
				"server_host", cfg.Server.Host,
				"server_port", cfg.Server.Port,
			)

			return nil
		},
		Commands: []*cli.Command{
			{
				Name:    "hello",
				Aliases: []string{"hi"},
				Usage:   "Say hello with a custom message",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "name",
						Aliases:  []string{"n"},
						Value:    "World",
						Usage:    "name to greet",
						Required: false,
					},
					&cli.StringFlag{
						Name:    "greeting",
						Aliases: []string{"g"},
						Value:   "Hello",
						Usage:   "greeting message",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					name := cmd.String("name")
					greeting := cmd.String("greeting")

					message := fmt.Sprintf("%s, %s!", greeting, name)
					logger.Info("Greeting", "message", message)
					fmt.Println(message)

					return nil
				},
			},
			{
				Name:  "status",
				Usage: "Check application status",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cfg == nil {
						logger.Fatal("Configuration not loaded")
					}

					logger.Info("Status check requested")

					fmt.Println("✅ Application is healthy")

					// Display application info
					fmt.Println("\n📋 Application:")
					fmt.Printf("  Name: %s\n", cfg.App.Name)
					fmt.Printf("  Version: %s\n", cfg.App.Version)
					fmt.Printf("  Description: %s\n", cfg.App.Description)

					// Display runtime info
					fmt.Println("\n🏃 Runtime:")
					fmt.Printf("  Go Version: %s\n", goVersion())
					fmt.Printf("  Log Level: %s\n", logger.GetLevel())

					// Display configuration values dynamically
					fmt.Println("\n⚙️  Configuration:")
					printAllConfigSections(cfg)

					return nil
				},
			},
			{
				Name:  "config",
				Usage: "Show current configuration",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cfg == nil {
						logger.Fatal("Configuration not loaded")
					}

					fmt.Println("📋 Current Configuration:")
					fmt.Printf("App:\n")
					fmt.Printf("  Name: %s\n", cfg.App.Name)
					fmt.Printf("  Version: %s\n", cfg.App.Version)
					fmt.Printf("  Description: %s\n", cfg.App.Description)
					fmt.Printf("Log:\n")
					fmt.Printf("  Level: %s\n", cfg.Log.Level)
					fmt.Printf("  Prefix: %s\n", cfg.Log.Prefix)
					fmt.Printf("  Format: %s\n", cfg.Log.Format)
					fmt.Printf("Server:\n")
					fmt.Printf("  Host: %s\n", cfg.Server.Host)
					fmt.Printf("  Port: %d\n", cfg.Server.Port)

					return nil
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		logger.Fatal("Application failed", "error", err)
	}
}

// getActualConfigPath returns the actual config file path being used
func getActualConfigPath() string {
	// Check current directory first
	if _, err := os.Stat("config.json"); err == nil {
		return "config.json (local)"
	}

	// Check home directory
	home, err := os.UserHomeDir()
	if err == nil {
		homeConfig := filepath.Join(home, ".config", "go-cli-scaffold", "config.json")
		if _, err := os.Stat(homeConfig); err == nil {
			return homeConfig + " (home)"
		}
	}

	return "config.json (auto-created)"
}

// printConfigValue prints a configuration value with consistent formatting
func printConfigValue(key, value string) {
	if value != "" {
		fmt.Printf("  %s: %s\n", key, value)
	} else {
		fmt.Printf("  %s: %s\n", key, "(not set)")
	}
}

// printAllConfigSections dynamically prints all configuration sections
func printAllConfigSections(config interface{}) {
	val := reflect.ValueOf(config)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)

		// Only process struct fields (nested configurations)
		if fieldValue.Kind() == reflect.Struct {
			// Get section name from koanf tag if available, otherwise use field name
			sectionName := field.Tag.Get("koanf")
			if sectionName == "" {
				// Convert field name to title case for display
				sectionName = toTitleCase(field.Name)
			}

			fmt.Printf("  %s:\n", sectionName)
			printStructFields(fieldValue, "    ")
		}
	}
}

// printStructFields prints all fields of a struct with given indentation
func printStructFields(structVal reflect.Value, indent string) {
	if structVal.Kind() == reflect.Ptr {
		structVal = structVal.Elem()
	}

	if structVal.Kind() != reflect.Struct {
		return
	}

	typ := structVal.Type()
	for i := 0; i < structVal.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := structVal.Field(i)

		// Get the field name from koanf tag if available, otherwise use field name
		fieldName := field.Tag.Get("koanf")
		if fieldName == "" {
			fieldName = toTitleCase(field.Name)
		}

		// Convert field value to string
		var valueStr string
		switch fieldValue.Kind() {
		case reflect.String:
			valueStr = fieldValue.String()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			valueStr = fmt.Sprintf("%d", fieldValue.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			valueStr = fmt.Sprintf("%d", fieldValue.Uint())
		case reflect.Float32, reflect.Float64:
			valueStr = fmt.Sprintf("%.2f", fieldValue.Float())
		case reflect.Bool:
			valueStr = fmt.Sprintf("%t", fieldValue.Bool())
		default:
			valueStr = fmt.Sprintf("%v", fieldValue.Interface())
		}

		// Print with given indentation
		if valueStr != "" {
			fmt.Printf("%s%s: %s\n", indent, fieldName, valueStr)
		} else {
			fmt.Printf("%s%s: %s\n", indent, fieldName, "(not set)")
		}
	}
}

// toTitleCase converts a field name like "AppName" to "App Name"
func toTitleCase(s string) string {
	// Simple conversion: insert space before capital letters
	var result string
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			result += " "
		}
		result += string(unicode.ToLower(r))
	}

	// Capitalize first letter
	if len(result) > 0 {
		result = strings.ToUpper(result[:1]) + result[1:]
	}

	return result
}

// goVersion returns the current Go runtime version
func goVersion() string {
	return os.Getenv("GO_VERSION")
}