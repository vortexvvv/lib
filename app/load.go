package app

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sethvargo/go-envconfig"
	"gopkg.in/yaml.v3"
)

type (
	initer interface {
		Init() error
	}
	metaSetter interface {
		SetMeta(filePath string, rawData []byte)
	}
)

func Load[T any](ctx context.Context, cfg T) error {
	if err := envconfig.Process(ctx, cfg); err != nil {
		return fmt.Errorf("loading config from env: %w", err)
	}

	var (
		filePath string
		withEnv  bool
	)

	flag.StringVar(&filePath, "config", "", "path to file to read")
	flag.BoolVar(&withEnv, "with-env", false, "env will override")
	flag.Parse()

	var cfgAny any = cfg

	if filePath != "" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("can't read configuration file: %s", err)
		}

		if err = yaml.Unmarshal(data, cfg); err != nil {
			return fmt.Errorf("can't parse file %s: %s", filePath, err)
		}

		if target, ok := cfgAny.(metaSetter); ok {
			target.SetMeta(filePath, data)
		}
	}

	if withEnv {
		if err := envconfig.Process(ctx, cfg); err != nil {
			return fmt.Errorf("loading config from with-env: %w", err)
		}
	}

	// Init configuration if it is allowed.
	if initable, ok := cfgAny.(initer); ok {
		if err := initable.Init(); err != nil {
			return fmt.Errorf("initializing config: %w", err)
		}
	}

	return nil
}

func LoadAndRun[T any](cfg T, run func(ctx context.Context, cfg T) error) error {
	// Note: SIGKILL cannot be caught - it's a hard kill by OS.
	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := Load(ctx, cfg); err != nil {
		return fmt.Errorf("%w: config loading problem", err)
	}

	if err := run(ctx, cfg); err != nil {
		return fmt.Errorf("%w: app runing problem", err)
	}

	return nil
}
