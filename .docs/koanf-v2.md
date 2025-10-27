# Koanf v2

Koanf is a Go library for reading configuration from various sources and formats, offering a cleaner, lighter alternative to Viper with enhanced abstractions and extensibility.

## Overview

Koanf provides a simple, lightweight configuration management library for Go applications. It supports loading configuration from multiple sources and formats, merging configurations, and watching for configuration changes. The library is designed to be minimal yet powerful, with a focus on performance and simplicity.

## Installation

```bash
# Core library
go get -u github.com/knadh/koanf/v2

# Providers
go get -u github.com/knadh/koanf/providers/file
go get -u github.com/knadh/koanf/providers/env/v2
go get -u github.com/knadh/koanf/providers/posflag
go get -u github.com/knadh/koanf/providers/s3

# Parsers
go get -u github.com/knadh/koanf/parsers/json
go get -u github.com/knadh/koanf/parsers/yaml
go get -u github.com/knadh/koanf/parsers/toml
```

## Basic Usage

### Initialize Koanf Instance

```go
package main

import (
    "github.com/knadh/koanf/v2"
)

// Global koanf instance. Use "." as the key path delimiter. This can be "/" or any character.
var k = koanf.New(".")
```

### Load Configuration from File

```go
package main

import (
    "log"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/file"
)

var k = koanf.New(".")

func main() {
    // Load JSON config.
    if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    // Access configuration values
    name := k.String("app.name")
    port := k.Int("server.port")
    debug := k.Bool("debug")
}
```

### Load and Merge Multiple Configurations

```go
package main

import (
    "fmt"
    "log"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/parsers/yaml"
    "github.com/knadh/koanf/providers/file"
)

var k = koanf.New(".")

func main() {
    // Load JSON config.
    if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    // Load YAML config and merge into the previously loaded config.
    k.Load(file.Provider("config.yaml"), yaml.Parser())

    fmt.Println("parent's name is = ", k.String("parent1.name"))
    fmt.Println("parent's ID is = ", k.Int("parent1.id"))
}
```

## Configuration Sources

### Environment Variables

```go
package main

import (
    "fmt"
    "log"
    "strings"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/env/v2"
    "github.com/knadh/koanf/providers/file"
)

var k = koanf.New(".")

func main() {
    // Load JSON config first.
    if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    // Load environment variables with prefix "MYVAR_" and merge into config.
    k.Load(env.Provider(".", env.Opt{
        Prefix: "MYVAR_",
        TransformFunc: func(k, v string) (string, any) {
            // Transform the key.
            k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "MYVAR_")), "_", ".")

            // Transform the value into slices, if they contain spaces.
            if strings.Contains(v, " ") {
                return k, strings.Split(v, " ")
            }

            return k, v
        },
    }), nil)

    fmt.Println("name is =", k.String("parent1.child1.name"))
}
```

### Go Struct

```go
package main

import (
    "fmt"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/providers/structs"
)

type parentStruct struct {
    Name   string      `koanf:"name"`
    ID     int         `koanf:"id"`
    Child1 childStruct `koanf:"child1"`
}

type childStruct struct {
    Name        string            `koanf:"name"`
    Type        string            `koanf:"type"`
    Empty       map[string]string `koanf:"empty"`
    Grandchild1 grandchildStruct  `koanf:"grandchild1"`
}

type grandchildStruct struct {
    Ids []int `koanf:"ids"`
    On  bool  `koanf:"on"`
}

type sampleStruct struct {
    Type    string            `koanf:"type"`
    Empty   map[string]string `koanf:"empty"`
    Parent1 parentStruct      `koanf:"parent1"`
}

var k = koanf.New(".")

func main() {
    // Load default values using the structs provider.
    k.Load(structs.Provider(sampleStruct{
        Type:  "json",
        Empty: make(map[string]string),
        Parent1: parentStruct{
            Name: "parent1",
            ID:   1234,
            Child1: childStruct{
                Name:  "child1",
                Type:  "json",
                Empty: make(map[string]string),
                Grandchild1: grandchildStruct{
                    Ids: []int{1, 2, 3},
                    On:  true,
                },
            },
        },
    }, "koanf"), nil)

    fmt.Printf("name is = `%s`\n", k.String("parent1.child1.name"))
}
```

### Go Map

```go
package main

import (
    "fmt"
    "log"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/providers/confmap"
    "github.com/knadh/koanf/providers/file"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/parsers/yaml"
)

var k = koanf.New(".")

func main() {
    // Load default values using the confmap provider.
    k.Load(confmap.Provider(map[string]interface{}{
        "parent1.name": "Default Name",
        "parent3.name": "New name here",
    }, "."), nil)

    // Load JSON config on top of the default values.
    if err := k.Load(file.Provider("config.json"), json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    // Load YAML config and merge into the previously loaded config.
    k.Load(file.Provider("config.yaml"), yaml.Parser())

    fmt.Println("parent's name is = ", k.String("parent1.name"))
    fmt.Println("parent's ID is = ", k.Int("parent1.id"))
}
```

### Raw Bytes

```go
package main

import (
    "fmt"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/rawbytes"
)

var k = koanf.New(".")

func main() {
    b := []byte(`{"type": "rawbytes", "parent1": {"child1": {"type": "rawbytes"}}}`)
    k.Load(rawbytes.Provider(b), json.Parser())
    fmt.Println("type is = ", k.String("parent1.child1.type"))
}
```

### Command Line Flags

```go
package main

import (
    "fmt"
    "log"
    "os"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/toml"
    "github.com/knadh/koanf/providers/file"
    "github.com/knadh/koanf/providers/posflag"
    flag "github.com/spf13/pflag"
)

var k = koanf.New(".")

func main() {
    // Use the POSIX compliant pflag lib instead of Go's flag lib.
    f := flag.NewFlagSet("config", flag.ContinueOnError)
    f.Usage = func() {
        fmt.Println(f.FlagUsages())
        os.Exit(0)
    }

    // Define flags
    f.StringSlice("conf", []string{"config.toml"}, "path to one or more .toml config files")
    f.String("time", "2020-01-01", "a time string")
    f.String("type", "xxx", "type of the app")
    f.Parse(os.Args[1:])

    // Load the config files provided in the commandline.
    cFiles, _ := f.GetStringSlice("conf")
    for _, c := range cFiles {
        if err := k.Load(file.Provider(c), toml.Parser()); err != nil {
            log.Fatalf("error loading file: %v", err)
        }
    }

    // Load command line flags and override config file values.
    if err := k.Load(posflag.Provider(f, ".", k), nil); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    fmt.Println("time is = ", k.String("time"))
}
```

### AWS S3

```go
package main

import (
    "log"
    "os"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/s3"
)

var k = koanf.New(".")

func main() {
    // Load JSON config from S3.
    if err := k.Load(s3.Provider(s3.Config{
        AccessKey: os.Getenv("AWS_S3_ACCESS_KEY"),
        SecretKey: os.Getenv("AWS_S3_SECRET_KEY"),
        Region:    os.Getenv("AWS_S3_REGION"),
        Bucket:    os.Getenv("AWS_S3_BUCKET"),
        ObjectKey: "config.json",
    }), json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }
}
```

## Advanced Features

### Watching Configuration Changes

```go
package main

import (
    "fmt"
    "log"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/file"
)

var k = koanf.New(".")

func main() {
    // Load JSON config.
    f := file.Provider("config.json")
    if err := k.Load(f, json.Parser()); err != nil {
        log.Fatalf("error loading config: %v", err)
    }

    fmt.Println("parent's name is = ", k.String("parent1.name"))

    // Watch the file and get a callback on change.
    f.Watch(func(event interface{}, err error) {
        if err != nil {
            log.Printf("watch error: %v", err)
            return
        }

        // Throw away the old config and load a fresh copy.
        log.Println("config changed. Reloading ...")
        k = koanf.New(".")
        k.Load(f, json.Parser())
        k.Print()
    })

    // Block forever (and manually make a change to config.json) to reload the config.
    log.Println("waiting forever. Try making a change to config.json to live reload")
    <-make(chan bool)
}
```

### Custom Merge Functions

```go
package main

import (
    "fmt"
    "github.com/knadh/koanf/v2"
    "github.com/knadh/koanf/parsers/json"
    "github.com/knadh/koanf/providers/file"
)

var k = koanf.New(".")

func main() {
    // Load first config.
    k.Load(file.Provider("config1.json"), json.Parser())

    // Load second config with custom merge function.
    k.Load(file.Provider("config2.json"), json.Parser(), koanf.WithMergeFunc(func(src, dest map[string]interface{}) error {
        // Custom merge logic
        for key, value := range src {
            dest[key] = value
        }
        return nil
    }))
}
```

## Configuration Access Methods

### Basic Access Methods

```go
// Get raw value
value := k.Get("parent1.child1.name")

// Type-specific getters
str := k.String("app.name")
num := k.Int("server.port")
fl := k.Float64("timeout.rate")
bl := k.Bool("debug.enabled")

// Time parsing
t := k.Time("app.start_time", time.RFC3339)

// Slice getters
strings := k.Strings("app.tags")
ints := k.Ints("server.ports")
floats := k.Float64s("thresholds")
bools := k.Bools("features")

// Map getters
m := k.StringMap("app.labels")
m2 := k.StringMapString("config.sections")
```

### Advanced Access Methods

```go
// Check if key exists
exists := k.Exists("app.name")

// Get all keys
keys := k.Keys()

// Get all keys with a prefix
prefixedKeys := k.Keys("server")

// Get key paths from root
paths := k.KeyPaths()

// Get raw configuration map
configMap := k.Raw()

// Cut a subtree
subK := k.Cut("server")

// Marshal configuration
data, err := k.Marshal(json.Parser())

// Unmarshal into struct
var config AppConfig
err := k.Unmarshal("", &config)
```

## Providers

### Available Providers

```go
// File system
file.Provider(filepath string)
fs.Provider(f fs.FS, filepath string)

// Environment variables
env.Provider(prefix, delim string, f func(s string) string)

// Command line flags
basicflag.Provider(f *flag.FlagSet, delim string)
posflag.Provider(f *pflag.FlagSet, delim string)
cliflagv2.Provider(ctx *cli.Context, delimiter string)
cliflagv3.Provider(ctx *cli.Context, delimiter string)

// Data structures
confmap.Provider(mp map[string]interface{}, delim string)
structs.Provider(s interface{}, tag string)
rawbytes.Provider(b []byte)

// Cloud services
s3.Provider(s3.S3Config{})
vault.Provider(vault.Config{})
appconfig.Provider(appconfig.Config{})
parameterstore.Provider(parameterstore.Config{})

// Distributed systems
etcd.Provider(etcd.Config{})
consul.Provider(consul.Config{})
```

## Parsers

### Available Parsers

```go
// Standard formats
json.Parser()
yaml.Parser()
toml.Parser()
xml.Parser()
hcl.Parser()

// TOML v2
toml/v2.Parser()
```

## Configuration Management

### Configuration Merging

Koanf supports merging configurations from multiple sources. When configurations are loaded:

1. Later loaded configurations override earlier ones for the same keys
2. Type conflicts during merging can be handled with `StrictMerge: true`
3. Custom merge functions can be provided for complex scenarios

```go
// Enable strict merging
k := koanf.New(".", koanf.WithConf(koanf.Conf{
    Delim:       ".",
    StrictMerge: true,
}))
```

### Delimiter Configuration

The delimiter determines how nested keys are represented:

```go
// Use "." as delimiter (default)
k := koanf.New(".")

// Use "/" as delimiter
k := koanf.New("/")

// Use any character as delimiter
k := koanf.New("_")
```

## Features

- **Multiple Sources**: Load from files, environment variables, flags, structs, maps, cloud services
- **Multiple Formats**: JSON, YAML, TOML, XML, HCL, and more
- **Configuration Merging**: Combine configurations from multiple sources
- **Live Reloading**: Watch configuration files for changes
- **Type Safety**: Type-specific getters for configuration values
- **Nested Keys**: Support for nested configuration structures
- **Custom Providers**: Extensible provider system
- **Custom Parsers**: Extensible parser system
- **Lightweight**: Minimal dependencies and small binary size
- **Performance**: Optimized for speed and memory usage

## Comparison with Viper

Koanf is designed as a lighter alternative to Viper:

- **Smaller binary size**: Fewer dependencies
- **Cleaner API**: More intuitive interface
- **Better performance**: Optimized for speed
- **More flexible**: Easier to extend and customize
- **Better abstractions**: Cleaner separation of concerns

## Best Practices

1. **Use a consistent delimiter** throughout your application
2. **Layer configurations** from least to most specific (defaults → files → env → flags)
3. **Watch for changes** in development environments
4. **Use strict merging** in production to catch type conflicts
5. **Initialize defaults** using structs provider
6. **Transform environment variables** for consistent naming
7. **Validate configuration** after loading

## Error Handling

```go
if err := k.Load(provider, parser); err != nil {
    log.Fatalf("failed to load config: %v", err)
}

// Type-specific access with defaults
value := k.String("key", "default_value")

// Check existence before access
if k.Exists("optional_key") {
    value := k.String("optional_key")
}
```