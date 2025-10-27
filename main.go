package main

import (
	"context"
	"fmt"
	"os"

	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"
)

var (
	// Version information (can be set during build)
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	var logger *log.Logger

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
applications with proper logging.`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"d"},
				Usage:   "enable debug logging output",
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
			// Configure logger based on flags
			if cmd.Bool("debug") {
				logger.SetLevel(log.DebugLevel)
				logger.Debug("Debug logging enabled")
			}

			logger.Info("Starting go-cli-scaffold",
				"version", Version,
				"commit", Commit,
			)

			return ctx, nil
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			logger.Info("Hello from go-cli-scaffold!")
			logger.Debug("This is a debug message")
			logger.Warn("This is a warning message")

			fmt.Println("🎉 go-cli-scaffold is running!")
			fmt.Printf("Version: %s\n", Version)
			fmt.Printf("Commit: %s\n", Commit)
			fmt.Printf("Build Date: %s\n", BuildDate)

			logger.Debug("Application started successfully")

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
					logger.Info("Status check requested")

					fmt.Println("✅ Application is healthy")

					// Display application info
					fmt.Println("\n📋 Application:")
					fmt.Printf("  Name: go-cli-scaffold\n")
					fmt.Printf("  Version: %s\n", Version)
					fmt.Printf("  Commit: %s\n", Commit)
					fmt.Printf("  Build Date: %s\n", BuildDate)

					// Display runtime info
					fmt.Println("\n🏃 Runtime:")
					fmt.Printf("  Go Version: %s\n", goVersion())
					fmt.Printf("  Log Level: %s\n", logger.GetLevel())

					return nil
				},
		},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		logger.Fatal("Application failed", "error", err)
	}
}


// goVersion returns the current Go runtime version
func goVersion() string {
	return os.Getenv("GO_VERSION")
}