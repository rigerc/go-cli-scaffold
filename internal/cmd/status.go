package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"
)

type StatusCommand struct {
	logger  *log.Logger
	version string
	commit  string
	buildDate string
}

func NewStatusCommand(logger *log.Logger, version, commit, buildDate string) *StatusCommand {
	return &StatusCommand{
		logger:    logger,
		version:   version,
		commit:    commit,
		buildDate: buildDate,
	}
}

func (s *StatusCommand) Command() *cli.Command {
	return &cli.Command{
		Name:  "status",
		Usage: "Check application status",
		Action: s.action,
	}
}

func (s *StatusCommand) action(ctx context.Context, cmd *cli.Command) error {
	s.logger.Info("Status check requested")

	fmt.Println("✅ Application is healthy")

	// Display application info
	fmt.Println("\n📋 Application:")
	fmt.Printf("  Name: go-cli-scaffold\n")
	fmt.Printf("  Version: %s\n", s.version)
	fmt.Printf("  Commit: %s\n", s.commit)
	fmt.Printf("  Build Date: %s\n", s.buildDate)

	// Display runtime info
	fmt.Println("\n🏃 Runtime:")
	fmt.Printf("  Go Version: %s\n", goVersion())
	fmt.Printf("  Log Level: %s\n", s.logger.GetLevel())

	return nil
}

func goVersion() string {
	return os.Getenv("GO_VERSION")
}