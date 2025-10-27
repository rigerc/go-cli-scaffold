# Konfetty Documentation

## Overview

Konfetty is a Go library that solves the challenge of managing default values in complex configuration hierarchies. Whether you're using Viper, Koanf, or any other configuration solution, Konfetty adds powerful post-processing capabilities while maintaining complete type safety.

## Key Features

- 🔍 Recursively applies defaults through nested structures
- 🏗️ Respects type hierarchies, allowing base type defaults to be overridden by more specific types
- 🛡️ Maintains compile-time type safety and eliminates the need for error-prone struct tags
- 🔌 Integrates with existing configuration loading solutions as a post-processing step
- 🧩 Applies to any struct-based hierarchies, not just configurations (e.g., middleware chains, complex domain models)
- 🔧 Supports custom transformations and validations as part of the processing pipeline

## Installation

```bash
go get -u github.com/nikoksr/konfetty
```

## Quick Start Example

```go
package main

import "github.com/nikoksr/konfetty"

type BaseDevice struct {
    Enabled bool
}

type LightDevice struct {
    BaseDevice
    Brightness int
}

type ThermostatDevice struct {
    BaseDevice
    Temperature float64
}

type RoomConfig struct {
    Devices []any
}

func main() {
    // Stub configuration, typically pre-populated by your config provider (e.g., Viper or Koanf)
    cfg := &RoomConfig{
        Devices: []any{
            // A light device that's enabled by default
            &LightDevice{BaseDevice: BaseDevice{Enabled: true}},

            // A light device with a custom brightness
            &LightDevice{Brightness: 75},

            // An empty thermostat device
            &ThermostatDevice{},
        },
    }

    cfg, err := konfetty.FromStruct(cfg).
        WithDefaults(
            // Devices are disabled by default
            BaseDevice{Enabled: false},

            // Light devices have a default brightness of 50
            LightDevice{Brightness: 50},

            // Thermostat devices have a default temperature of 20.0 and are enabled by default
            ThermostatDevice{
                // Override the base device default for thermostats
                BaseDevice: BaseDevice{Enabled: true},
                Temperature: 20.0,
            },
        ).
        WithTransformer(func(cfg *RoomConfig) {
            // Optional custom transformation logic for more complex processing
        }).
        WithValidator(func(cfg *RoomConfig) error {
            // Optional custom validation logic
            return nil
        }).
        Build()

    // Handle error ...

    // Continue using your config struct as usual ...
}
```

## Integration with Koanf

Here's a complete example of integrating Konfetty with Koanf:

```go
package main

import (
	"errors"
	"log"
	"os"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"

	"github.com/nikoksr/konfetty"
)

type DatabaseConfig struct {
	Host     string `koanf:"host"`
	Port     int    `koanf:"port"`
	Username string `koanf:"username"`
	Password string `koanf:"password"`
}

type ServerConfig struct {
	Name string `koanf:"name"`
	Host string `koanf:"host"`
	Port int    `koanf:"port"`
}

type AppConfig struct {
	Database DatabaseConfig `koanf:"database"`
	Server   ServerConfig   `koanf:"server"`
	LogLevel string         `koanf:"log_level"`
}

func main() {
	cfg := new(AppConfig)
	var err error

	//
	// Your (existing) koanf setup.
	//

	k := koanf.New(".")
	if err := k.Load(file.Provider("./app.config.yaml"), yaml.Parser()); err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	if err := k.Unmarshal("", cfg); err != nil {
		log.Fatalf("Error unmarshalling config: %v", err)
	}

	//
	// Simply pass the config to konfetty and let it handle the rest.
	//

	cfg, err = konfetty.FromStruct(cfg).
		WithDefaults(
			AppConfig{
				Database: DatabaseConfig{
					Host: "localhost",
					Port: 5432,
				},
				Server: ServerConfig{
					Port: 8080,
				},
				LogLevel: "info",
			},
		).
		WithTransformer(func(c *AppConfig) {
			if c.Server.Host == "localhost" {
				c.Server.Name = "Procrastination Station"
			}
		}).
		WithValidator(func(c *AppConfig) error {
			if c.Database.Username == "" || c.Database.Password == "" {
				return errors.New("database credentials are required")
			}
			return nil
		}).
		Build()
	if err != nil {
		log.Fatalf("Error building config: %v", err)
	}

	// Use the final config as needed...
}
```

## Core Concepts

### Default Value Resolution

Konfetty applies defaults in a specific order:

1. Base type defaults are applied first
2. More specific type defaults override base defaults
3. Existing non-zero values are always preserved (e.g., values set by your configuration provider)
4. Nested structures are processed recursively

### Type Safety

Unlike solutions that rely on struct tags, Konfetty leverages Go's type system to enforce type safety at compile time. This prevents accidentally setting default values of the wrong type.

### Processing Pipeline

The processing pipeline follows this order:
1. Recursively apply defaults
2. Apply (optional) transformations
3. Run (optional) validations

## Usage Notes

- Konfetty is designed for use in single-threaded contexts, typically during application startup for configuration processing
- Each `Processor` instance should be used by a single goroutine
- Konfetty complements your current config loading mechanism rather than replacing it

## Links

- [GitHub Repository](https://github.com/nikoksr/konfetty)
- [Go.dev Reference](https://pkg.go.dev/github.com/nikoksr/konfetty)
- [Examples](https://github.com/nikoksr/konfetty/tree/main/examples)

*Documentation fetched from GitHub repository on 2025-10-27*