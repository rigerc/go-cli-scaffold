# urfave/cli v3

urfave/cli is a declarative, simple, fast, and fun package for building command line tools in Go, featuring commands, flexible help, shell completion, and various input flag types.

## Overview

urfave/cli v3 is the latest version of the popular CLI framework for Go. It provides a simple, declarative way to create command-line interfaces with support for subcommands, flags, arguments, help generation, and shell completion.

## Installation

```bash
go get github.com/urfave/cli/v3@latest
```

```go
import (
    "github.com/urfave/cli/v3" // imports as package "cli"
)
```

## Basic Usage

### Minimal CLI Application

```go
package main

import (
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    (&cli.Command{}).Run(context.Background(), os.Args)
}
```

### CLI Application with Action

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name:  "boom",
        Usage: "make an explosive entrance",
        Action: func(context.Context, *cli.Command) error {
            fmt.Println("boom! I say!")
            return nil
        },
    }

    if err := cmd.Run(context.Background(), os.Args); err != nil {
        log.Fatal(err)
    }
}
```

### Basic CLI App with Greeting

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name: "greet",
        Usage: "say a greeting",
        Action: func(c *cli.Command) error {
            fmt.Println("Greetings")
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

## Commands and Subcommands

### Application with Multiple Commands

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name: "greet",
        Usage: "fight the loneliness!",
        Commands: []*cli.Command{
            {
                Name:    "add",
                Aliases: []string{"a"},
                Usage:   "add a task to the list",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("added task: ", cCtx.Args().First())
                    return nil
                },
            },
            {
                Name:    "complete",
                Aliases: []string{"c"},
                Usage:   "complete a task on the list",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("completed task: ", cCtx.Args().First())
                    return nil
                },
            },
        },
    }

    if err := cmd.Run(context.Background(), os.Args); err != nil {
        log.Fatal(err)
    }
}
```

### Nested Subcommands

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name: "template",
        Usage: "options for task templates",
        Commands: []*cli.Command{
            {
                Name:  "add",
                Usage: "add a new template",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("new task template: ", cCtx.Args().First())
                    return nil
                },
            },
            {
                Name:  "remove",
                Usage: "remove an existing template",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("removed task template: ", cCtx.Args().First())
                    return nil
                },
            },
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

## Flags

### Basic Flag Usage

```go
package main

import (
    "fmt"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name: "greet",
        Flags: []cli.Flag{
            &cli.StringFlag{
                Name:     "lang",
                Aliases:  []string{"l"},
                Value:    "english",
                Usage:    "language for the greeting",
            },
        },
        Action: func(ctx context.Context, cmd *cli.Command) error {
            name := "Nefertiti"
            if cmd.NArg() > 0 {
                name = cmd.Args().First()
            }

            if cmd.String("lang") == "spanish" {
                fmt.Println("Hola", name)
            } else {
                fmt.Println("Hello", name)
            }
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

### Command Line Execution Examples

```bash
$ greet
Hello Nefertiti

$ greet --lang spanish
Hola Nefertiti

$ greet --lang=spanish
Hola Nefertiti

$ greet --lang=spanish my-friend
Hola my-friend
```

## Arguments

### Working with Arguments

```go
package main

import (
    "fmt"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name: "greet",
        Action: func(ctx context.Context, cmd *cli.Command) error {
            fmt.Printf("Number of args : %d\n", cmd.NArg())
            fmt.Printf("Hello %s\n", cmd.Args().First())
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

### Running with Arguments

```bash
$ greet Friend 1 bar 2.0
Number of args : 4
Hello Friend 1 bar 2.0

$ greet friend
Hello "Friend"
```

## Advanced Features

### Bash Completion

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        EnableBashCompletion: true,
        Commands: []*cli.Command{
            {
                Name:    "add",
                Aliases: []string{"a"},
                Usage:   "add a task to the list",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("added task: ", cCtx.Args().First())
                    return nil
                },
            },
            {
                Name:    "complete",
                Aliases: []string{"c"},
                Usage:   "complete a task on the list",
                Action: func(cCtx *cli.Context) error {
                    fmt.Println("completed task: ", cCtx.Args().First())
                    return nil
                },
            },
        },
    }

    if err := cmd.Run(context.Background(), os.Args); err != nil {
        log.Fatal(err)
    }
}
```

### Short Option Handling

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        UseShortOptionHandling: true,
        Commands: []*cli.Command{
            {
                Name:  "short",
                Usage: "complete a task on the list",
                Flags: []cli.Flag{
                    &cli.BoolFlag{Name: "serve", Aliases: []string{"s"}},
                    &cli.BoolFlag{Name: "option", Aliases: []string{"o"}},
                    &cli.StringFlag{Name: "message", Aliases: []string{"m"}},
                },
                Action: func(c *cli.Context) error {
                    fmt.Println("serve:", c.Bool("serve"))
                    fmt.Println("option:", c.Bool("option"))
                    fmt.Println("message:", c.String("message"))
                    return nil
                },
            },
        },
    }

    err := cmd.Run(context.Background(), os.Args)
    if err != nil {
        log.Fatal(err)
    }
}
```

### Combining Short Options

```bash
$ cmd -s -o -m "Some message"

$ cmd -som "Some message"
```

## Value Sources

### File-based Configuration

```go
package main

import (
    "fmt"
    "log"
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Flags: []cli.Flag{
            &cli.StringFlag{
                Name:     "config",
                Sources: cli.NewValueSourceChain(
                    cli.File("/path/to/config"),
                    cli.EnvVar("APP_CONFIG"),
                ),
            },
        },
        Action: func(ctx context.Context, cmd *cli.Command) error {
            config := cmd.String("config")
            fmt.Println("Config:", config)
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

## Help and Documentation

### Generated Help Text

```bash
$ greet help
NAME:
    greet - fight the loneliness!

USAGE:
    greet [global options] command [command options] [arguments...]

COMMANDS:
    help, h  Shows a list of commands or help for one command

GLOBAL OPTIONS
    --help, -h  show help (default: false)
```

### Custom Help Text

```go
package main

import (
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Name:  "greet",
        Usage: "fight the loneliness!",
        Description: `This is a longer description that
spans multiple lines and explains
what the application does in more
detail.`,
    }

    cmd.Run(context.Background(), os.Args)
}
```

## Migration from v2 to v3

### Import Path Change

```go
// v2
import "github.com/urfave/cli/v2"

// v3
import "github.com/urfave/cli/v3"
```

### FilePath Source Change

```go
// v2
cli.StringFlag{
    FilePath: "/path/to/foo",
}

// v3
cli.StringFlag{
    Sources: cli.Files("/path/to/foo"),
}

// v3 alternative
cli.StringFlag{
    Sources: cli.NewValueSourceChain(
        cli.File("/path/to/foo"),
    ),
}
```

## Installation and Running

### Install and Run

```bash
$ go install
$ greet
```

### Building Documentation

```bash
# Install documentation dependencies
make ensure-mkdocs

# Serve documentation locally
make serve-docs
```

## Features

- **Declarative API**: Simple, declarative syntax for defining CLI applications
- **Commands and Subcommands**: Support for nested commands with aliases
- **Flags**: Various flag types (string, bool, int, float, duration, etc.)
- **Arguments**: Command-line arguments with validation
- **Help Generation**: Automatic help text generation
- **Shell Completion**: Built-in bash completion support
- **Value Sources**: Support for environment variables, config files, and other sources
- **Short Option Handling**: Combine multiple short flags
- **Context Support**: Integration with Go's context package
- **Error Handling**: Comprehensive error handling and reporting

## Flag Types

- **StringFlag**: String values with defaults
- **BoolFlag**: Boolean values
- **IntFlag**: Integer values
- **Float64Flag**: Float values
- **DurationFlag**: Time duration values
- **TimestampFlag**: Timestamp values
- **PathFlag**: File path values
- **GenericFlag**: Custom types

## Common Patterns

### Configuration Management

```go
package main

import (
    "os"
    "context"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Flags: []cli.Flag{
            &cli.StringFlag{
                Name:     "config",
                Aliases:  []string{"c"},
                Sources: cli.NewValueSourceChain(
                    cli.File("config.json"),
                    cli.EnvVar("CONFIG_FILE"),
                    cli.EnvVar("APP_CONFIG"),
                ),
            },
            &cli.StringFlag{
                Name:  "port",
                Value: "8080",
                Sources: cli.NewValueSourceChain(
                    cli.EnvVar("PORT"),
                ),
            },
        },
        Action: func(ctx context.Context, cmd *cli.Command) error {
            // Application logic here
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```

### Logging Integration

```go
package main

import (
    "os"
    "context"
    "github.com/urfave/cli/v3"
    "github.com/charmbracelet/log"
)

func main() {
    cmd := &cli.Command{
        Flags: []cli.Flag{
            &cli.BoolFlag{
                Name:    "verbose",
                Aliases: []string{"v"},
                Usage:   "enable verbose logging",
            },
            &cli.StringFlag{
                Name:  "log-level",
                Value: "info",
                Usage: "set log level (debug, info, warn, error)",
            },
        },
        Before: func(ctx context.Context, cmd *cli.Command) error {
            if cmd.Bool("verbose") {
                log.SetLevel(log.DebugLevel)
            }
            return nil
        },
        Action: func(ctx context.Context, cmd *cli.Command) error {
            log.Info("Application started")
            return nil
        },
    }

    cmd.Run(context.Background(), os.Args)
}
```