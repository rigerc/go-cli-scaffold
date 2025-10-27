# Charmbracelet Log

A minimal and colorful Go logging library that provides leveled structured human-readable logging with a small API, supporting customizable output formats and context integration.

## Overview

Charmbracelet Log is designed for simple, beautiful logging in Go applications. It provides structured logging with key-value pairs, colorful output, multiple log levels, and easy integration with both the standard library and third-party logging frameworks.

## Installation

```bash
go get github.com/charmbracelet/log@latest
```

## Basic Usage

### Import and Basic Global Logging

```go
import "github.com/charmbracelet/log"

func main() {
    log.Debug("Cookie 🍪") // won't print anything (default level is info)
    log.Info("Hello World!")
}
```

### Log Messages at Different Levels

```go
err := errors.New("Baking error 101")
log.Debug(err)
log.Info(err)
log.Warn(err)
log.Error(err)
log.Fatal(err) // this calls os.Exit(1)
log.Print(err) // prints regardless of log level
```

### Available Log Levels

```go
log.DebugLevel
log.InfoLevel
log.WarnLevel
log.ErrorLevel
log.FatalLevel
```

## Structured Logging

### Log Messages with Key-Value Arguments

```go
for temp := 375; temp <= 400; temp++ {
    log.Info("Increasing temperature", "degree", fmt.Sprintf("%d°F", temp))
}
```

### Implement Structured Logging with Key-Value Pairs

```go
ingredients := []string{"flour", "butter", "sugar", "chocolate"}
log.Debug("Available ingredients", "ingredients", ingredients)
// DEBUG Available ingredients ingredients="[flour butter sugar chocolate]"
```

### Log Errors with Key-Value Pairs

```go
err := fmt.Errorf("too much sugar")
log.Error("failed to bake cookies", "err", err)
```

## Formatted Logging

### Use Formatted Logging Functions

```go
format := "%s %d"
log.Debugf(format, "chocolate", 10)
log.Warnf(format, "adding more", 5)
log.Errorf(format, "increasing temp", 420)
log.Fatalf(format, "too hot!", 500) // this calls os.Exit(1)
log.Printf(format, "baking cookies") // prints regardless of log level

// Use these in conjunction with `With(...)` to add more context
log.With("err", err).Errorf("unable to start %s", "oven")
```

### Format Log Messages with fmt.Sprintf

```go
for item := 1; item <= 100; item++ {
    log.Info(fmt.Sprintf("Baking %d/100...", item))
}
```

### Print Messages Without Level Prefix

```go
log.Print("Baking 101")
// 2023/01/04 10:04:06 Baking 101
```

## Custom Logger Instances

### Create New Logger Instance

```go
logger := log.New(os.Stderr)
if butter {
    logger.Warn("chewy!", "butter", true)
}
```

### Create Sub-loggers with Specific Fields

```go
logger := log.NewWithOptions(os.Stderr, log.Options{
    Prefix: "Baking 🍪 "
})
batch2 := logger.With("batch", 2, "chocolateChips", true)
batch2.Debug("Preparing batch 2...")
batch2.Debug("Adding chocolate chips")
```

## Logger Configuration

### Customize Logger with Options

```go
logger := log.NewWithOptions(os.Stderr, log.Options{
    ReportCaller: true,
    ReportTimestamp: true,
    TimeFormat: time.Kitchen,
    Prefix: "Baking 🍪 ",
})
logger.Info("Starting oven!", "degree", 375)
time.Sleep(10 * time.Minute)
logger.Info("Finished baking")
```

### Customize Logger with Setter Methods

```go
logger := log.New(os.Stderr)
logger.SetReportTimestamp(false)
logger.SetReportCaller(false)
logger.SetLevel(log.DebugLevel)
```

## Styling and Output

### Customize Logger Output Styles with Lipgloss

```go
// Override the default error level style
styles := log.DefaultStyles()
styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().
    SetString("ERROR!!").
    Padding(0, 1, 0, 1).
    Background(lipgloss.Color("204")).
    Foreground(lipgloss.Color("0"))

// Add a custom style for key `err`
styles.Keys["err"] = lipgloss.NewStyle().Foreground(lipgloss.Color("204"))
styles.Values["err"] = lipgloss.NewStyle().Bold(true)

logger := log.New(os.Stderr)
logger.SetStyles(styles)
logger.Error("Whoops!", "err", "kitchen on fire")
```

## Integration with Standard Library

### Adapt to Go's Standard log.Logger Interface

```go
logger := log.NewWithOptions(os.Stderr, log.Options{Prefix: "http"})
stdlog := logger.StandardLog(log.StandardLogOptions{
    ForceLevel: log.ErrorLevel,
})
s := &http.Server{
    Addr:     ":8080",
    Handler:  handler,
    ErrorLog: stdlog,
}
stdlog.Printf("Failed to make bake request, %s", fmt.Errorf("temperature is too low"))
// ERROR http: Failed to make bake request, temperature is too low
```

### Integrate with Go's log/slog Handler

```go
handler := log.New(os.Stderr)
logger := slog.New(handler)
logger.Error("meow?")
```

## Advanced Features

### Skip Caller Frames in Helper Functions

```go
func startOven(degree int) {
    log.Helper()
    log.Info("Starting oven", "degree", degree)
}

log.SetReportCaller(true)
startOven(400) // INFO <cookies/oven.go:123> Starting oven degree=400
```

## Features

- **Leveled Logging**: Debug, Info, Warn, Error, Fatal levels
- **Structured Logging**: Key-value pair support for structured output
- **Colorful Output**: Beautiful colored terminal output
- **Customizable Styles**: Integration with Lipgloss for custom styling
- **Multiple Loggers**: Support for multiple logger instances
- **Sub-loggers**: Create loggers with inherited context
- **Standard Library Integration**: Compatible with Go's standard logger
- **slog Integration**: Works with Go's structured logging package
- **Caller Information**: Optional source location reporting
- **Timestamps**: Configurable timestamp formatting
- **Prefixes**: Custom prefixes for log messages
- **Helper Function Support**: Proper caller reporting through helper functions

## Use Cases

Charmbracelet Log is ideal for:
- CLI applications with beautiful output
- Development and debugging logging
- Structured logging for better log analysis
- Applications requiring colorful terminal output
- Projects using the Charmbracelet ecosystem
- Any Go application needing simple, effective logging

## Configuration Options

```go
type Options struct {
    Prefix          string        // Prefix for all log messages
    Level           Level         // Minimum log level to output
    ReportTimestamp bool          // Whether to include timestamps
    ReportCaller    bool          // Whether to include caller information
    TimeFormat      string        // Time format for timestamps
    Formatter       Formatter     // Custom formatter (optional)
}
```

## Standard Log Options

```go
type StandardLogOptions struct {
    ForceLevel    Level  // Force a specific log level
    LogPrefix     string // Prefix for standard log messages
}
```