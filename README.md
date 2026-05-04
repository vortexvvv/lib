# Libs

My collections of useful utils.

## app

Package `app` provides helpers for loading configuration from environment variables and YAML files.

### Usage

Define your config struct with `env` and `yaml` tags:

```go
type Config struct {
    Host string `env:"HOST" yaml:"host"`
    Port int    `env:"PORT" yaml:"port"`
}
```

#### Load

Loads config from env and optionally from a YAML file.

```go
package main

import (
    "context"
    "fmt"

    "github.com/vortexvvv/lib/app"
)

type сonfig struct {
	Host string `env:"HOST" yaml:"host"`
	Port int    `env:"PORT" yaml:"port"`
}

func main() {
    cfg := &сonfig{}
    if err := app.Load(context.Background(), cfg); err != nil {
        panic(err)
    }
    fmt.Println(cfg.Host, cfg.Port)
}
```

Run with a config file:

```bash
HOST=localhost go run . -config config.yaml
```

Run with env override after file:

```bash
go run . -config config.yaml -with-env
```

#### LoadAndRun

Loads config and runs the application. Handles `SIGINT` and `SIGTERM` gracefully.

```go
package main

import (
    "context"

    "github.com/vortexvvv/lib/app"
)

type сonfig struct {
	Host string `env:"HOST" yaml:"host"`
	Port int    `env:"PORT" yaml:"port"`
}

func main() {
    if err := app.LoadAndRun(&сonfig{}, run); err != nil {
        panic(err)
    }
}

func run(ctx context.Context, cfg *сonfig) error {
    // your application logic here
    <-ctx.Done()
    return nil
}
```

#### Optional interfaces

If your config implements `Init() error`, it will be called after loading:

```go
func (c *Config) Init() error {
    if c.Port == 0 {
        c.Port = 8080
    }
    return nil
}
```

If your config implements `SetMeta`, it will receive the file path and raw YAML bytes:

```go
func (c *Config) SetMeta(filePath string, rawData []byte) {
    c.FilePath = filePath
}
```

### Flags

| Flag        | Default | Description                                       |
|-------------|---------|---------------------------------------------------|
| `-config`   | `""`    | Path to YAML config file                          |
| `-with-env` | `false` | Re-apply env vars after file (env takes priority) |
