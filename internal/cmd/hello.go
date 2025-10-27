package cmd

import (
	"context"
	"fmt"

	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"
)

type HelloCommand struct {
	logger *log.Logger
}

func NewHelloCommand(logger *log.Logger) *HelloCommand {
	return &HelloCommand{
		logger: logger,
	}
}

func (h *HelloCommand) Command() *cli.Command {
	return &cli.Command{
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
		Action: h.action,
	}
}

func (h *HelloCommand) action(ctx context.Context, cmd *cli.Command) error {
	name := cmd.String("name")
	greeting := cmd.String("greeting")

	message := fmt.Sprintf("%s, %s!", greeting, name)
	h.logger.Info("Greeting", "message", message)
	fmt.Println(message)

	return nil
}