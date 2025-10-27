package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"

	"go-cli-scaffold/internal/config"
)

type InitCommand struct {
	logger *log.Logger
}

func NewInitCommand(logger *log.Logger) *InitCommand {
	return &InitCommand{
		logger: logger,
	}
}

func (i *InitCommand) Command() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initialize a new configuration file",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "file",
				Aliases:  []string{"f"},
				Value:    "config.json",
				Usage:    "configuration file name",
				Required: false,
			},
			&cli.BoolFlag{
				Name:    "force",
				Aliases: []string{"F"},
				Usage:   "overwrite existing configuration file",
			},
		},
		Action: i.action,
	}
}

func (i *InitCommand) action(ctx context.Context, cmd *cli.Command) error {
	filename := cmd.String("file")
	force := cmd.Bool("force")

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil && !force {
		return fmt.Errorf("configuration file '%s' already exists. Use --force to overwrite", filename)
	}

	i.logger.Info("Initializing configuration", "file", filename)

	// Create default configuration
	defaultConfig := config.DefaultConfig()

	// Generate JSON content
	content, err := i.generateJSON(defaultConfig)
	if err != nil {
		return fmt.Errorf("failed to generate JSON config: %w", err)
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(filename)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory '%s': %w", dir, err)
		}
	}

	// Write configuration file
	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write configuration file '%s': %w", filename, err)
	}

	fmt.Printf("✅ Configuration file created: %s\n", filename)
	fmt.Printf("💡 You can now edit this file to customize your application settings.\n")

	return nil
}

func (i *InitCommand) generateJSON(configData map[string]interface{}) (string, error) {
	// Marshal the config data to JSON with proper indentation
	jsonBytes, err := json.MarshalIndent(configData, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(jsonBytes), nil
}