package app

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"go-cli-scaffold/internal/cmd"
	"go-cli-scaffold/internal/config"
	"go-cli-scaffold/internal/logger"
	"go-cli-scaffold/internal/version"
)

type App struct {
	cmd     *cli.Command
	logger  *logger.Logger
	config  *config.Config
	version *version.Info
}

func NewApp() *App {
	logger := logger.NewLogger()
	
	// Initialize config with Koanf
	cfg, err := config.NewConfig()
	if err != nil {
		logger.Fatal("Failed to load configuration", "error", err)
	}
	
	versionInfo := version.NewInfo()

	app := &App{
		logger:  logger,
		config:  cfg,
		version: versionInfo,
	}

	cliApp := &cli.Command{
		Name:    cfg.App.Name,
		Version: versionInfo.Version,
		Usage:   "A scaffolded Go CLI application",
		Description: `This is a scaffolded Go CLI application built with urfave/cli v3
and Charm libraries. It provides a solid foundation for building command-line
applications with proper logging and configuration management.`,
		Flags:   app.buildFlags(),
		Before:  app.before,
		Action:  app.action,
		Commands: []*cli.Command{
			cmd.NewHelloCommand(logger.Logger).Command(),
			cmd.NewStatusCommand(logger.Logger, versionInfo.Version, versionInfo.Commit, versionInfo.BuildDate).Command(),
			cmd.NewInitCommand(logger.Logger).Command(),
		},
	}

	app.cmd = cliApp
	return app
}

func (a *App) buildFlags() []cli.Flag {
	return []cli.Flag{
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
					a.version.PrintDetailed()
					os.Exit(0)
				}
				return nil
			},
		},
		&cli.BoolFlag{
			Name:  "show-config",
			Usage: "show current configuration and exit",
		},
	}
}

func (a *App) before(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	// Load CLI flags into config
	flagMap := map[string]interface{}{}
	
	if cmd.Bool("debug") {
		flagMap["app.debug"] = true
	}
	
	if len(flagMap) > 0 {
		if err := a.config.LoadFromCLI(flagMap); err != nil {
			return ctx, fmt.Errorf("failed to load CLI flags: %w", err)
		}
	}
	
	// Handle show-config flag
	if cmd.Bool("show-config") {
		a.config.Print(a.logger.Logger)
		os.Exit(0)
	}
	
	a.config.ConfigureLogger(a.logger.Logger)
	a.logger.LogStartup(a.version.Version, a.version.Commit)
	return ctx, nil
}

func (a *App) action(ctx context.Context, cmd *cli.Command) error {
	a.logger.LogHello()

	fmt.Printf("🎉 %s is running!\n", a.config.App.Name)
	fmt.Printf("Environment: %s\n", a.config.App.Environment)
	a.version.PrintSimple()

	a.logger.LogSuccessfulStartup()

	return nil
}

func (a *App) Run() error {
	return a.cmd.Run(context.Background(), os.Args)
}

func (a *App) Fatal(msg string, keyvals ...interface{}) {
	a.logger.Fatal(msg, keyvals...)
}