package app

import (
	"context"
	"errors"
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resetFlags resets global flag state before each test to avoid "flag redefined" panics.
func resetFlags(args ...string) {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	os.Args = append([]string{os.Args[0]}, args...)
}

func writeTempYAML(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	defer f.Close()
	_, err = f.WriteString(content)
	require.NoError(t, err)
	return f.Name()
}

type simpleCfg struct {
	Name  string `env:"TEST_NAME" yaml:"name"`
	Value int    `env:"TEST_VALUE" yaml:"value"`
}

type cfgWithMeta struct {
	Name     string `env:"TEST_NAME" yaml:"name"`
	filePath string
	rawData  []byte
}

func (c *cfgWithMeta) SetMeta(fp string, data []byte) {
	c.filePath = fp
	c.rawData = data
}

type cfgWithInit struct {
	Name       string `env:"TEST_NAME" yaml:"name"`
	initCalled bool
	initErr    error
}

func (c *cfgWithInit) Init() error {
	c.initCalled = true
	return c.initErr
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) (cfg *simpleCfg, args []string)
		wantErr bool
		check   func(t *testing.T, cfg *simpleCfg)
	}{
		{
			name: "no file no env returns zero values",
			setup: func(t *testing.T) (*simpleCfg, []string) {
				return &simpleCfg{}, nil
			},
			check: func(t *testing.T, cfg *simpleCfg) {
				assert.Empty(t, cfg.Name)
				assert.Zero(t, cfg.Value)
			},
		},
		{
			name: "env vars are loaded",
			setup: func(t *testing.T) (*simpleCfg, []string) {
				t.Setenv("TEST_NAME", "hello")
				t.Setenv("TEST_VALUE", "42")
				return &simpleCfg{}, nil
			},
			check: func(t *testing.T, cfg *simpleCfg) {
				assert.Equal(t, "hello", cfg.Name)
				assert.Equal(t, 42, cfg.Value)
			},
		},
		{
			name: "yaml file is parsed",
			setup: func(t *testing.T) (*simpleCfg, []string) {
				path := writeTempYAML(t, "name: from-file\nvalue: 99\n")
				return &simpleCfg{}, []string{"-config", path}
			},
			check: func(t *testing.T, cfg *simpleCfg) {
				assert.Equal(t, "from-file", cfg.Name)
				assert.Equal(t, 99, cfg.Value)
			},
		},
		{
			name: "missing config file returns error",
			setup: func(t *testing.T) (*simpleCfg, []string) {
				return &simpleCfg{}, []string{"-config", "/nonexistent/config.yaml"}
			},
			wantErr: true,
		},
		{
			name: "invalid yaml returns error",
			setup: func(t *testing.T) (*simpleCfg, []string) {
				path := writeTempYAML(t, "name: [invalid yaml")
				return &simpleCfg{}, []string{"-config", path}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, args := tt.setup(t)
			resetFlags(args...)

			err := Load(context.Background(), cfg)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestLoad_SetMeta(t *testing.T) {
	yamlContent := "name: meta-test\n"
	path := writeTempYAML(t, yamlContent)
	resetFlags("-config", path)

	cfg := &cfgWithMeta{}
	require.NoError(t, Load(context.Background(), cfg))

	assert.Equal(t, path, cfg.filePath)
	assert.Equal(t, yamlContent, string(cfg.rawData))
}

func TestLoad_Init(t *testing.T) {
	tests := []struct {
		name    string
		initErr error
		wantErr bool
	}{
		{
			name:    "Init is called and succeeds",
			initErr: nil,
			wantErr: false,
		},
		{
			name:    "Init error is propagated",
			initErr: errors.New("init failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetFlags()
			cfg := &cfgWithInit{initErr: tt.initErr}

			err := Load(context.Background(), cfg)

			assert.True(t, cfg.initCalled, "expected Init() to be called")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestLoad_WithEnv(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantName string
	}{
		{
			name:     "file value is used when no -with-env",
			args:     []string{"-config", ""},
			wantName: "from-file",
		},
		{
			name:     "-with-env flag is accepted without error",
			args:     []string{"-config", "", "-with-env"},
			wantName: "from-file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTempYAML(t, "name: from-file\n")

			args := make([]string, len(tt.args))
			copy(args, tt.args)
			for i, a := range args {
				if a == "" {
					args[i] = path
				}
			}

			resetFlags(args...)

			cfg := &simpleCfg{}
			require.NoError(t, Load(context.Background(), cfg))
			assert.Equal(t, tt.wantName, cfg.Name)
		})
	}
}
