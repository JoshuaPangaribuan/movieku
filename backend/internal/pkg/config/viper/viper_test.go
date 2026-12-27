package viper_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config/viper"
)

const sampleYAML = `
text: hello
enabled: true
disabled: false
number: 42
negative: -1
ratio: 1.5
timeout: 30s
unitless: 30
created: 2026-01-02T03:04:05Z
tags: [a, b]
ports: [80, 443]
labels:
  team: movie
groups:
  admin: [ana, budi]
empty:
blank: ""
`

func TestProviderAsSecret(t *testing.T) {
	var secret config.Secret = newConfig(t)

	got, err := secret.Get(context.Background(), "text")
	if err != nil || got.Reveal() != "hello" {
		t.Errorf("got %q, %v", got.Reveal(), err)
	}

	for key, want := range map[string]error{
		"missing": config.ErrNotFound,
		"empty":   config.ErrNotFound,
		"blank":   config.ErrNotFound,
		"number":  config.ErrInvalidType,
	} {
		_, err := secret.Get(context.Background(), key)
		if !errors.Is(err, want) {
			t.Errorf("Get(%q): err = %v, want %v", key, err, want)
		}
		if err != nil && strings.Contains(err.Error(), "42") {
			t.Errorf("Get(%q) leaked the value: %v", key, err)
		}
	}
}

func TestNewRejectsMissingFile(t *testing.T) {
	_, err := viper.New(filepath.Join(t.TempDir(), "nope.yaml"))
	if !errors.Is(err, config.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestNewRejectsMalformedYAML(t *testing.T) {
	if _, err := viper.New(writeYAML(t, "app: [")); err == nil {
		t.Error("expected an error")
	}
}

func TestLoad(t *testing.T) {
	const validYAML = "app:\n  name: movieku\n  env: test\n"

	provider, err := viper.New(writeYAML(t, validYAML))
	if err != nil {
		t.Fatal(err)
	}
	var target struct {
		App struct {
			Title string `config:"name"`
			Env   string
		}
	}
	if err := provider.Load(&target); err != nil {
		t.Fatal(err)
	}
	if target.App.Title != "movieku" || target.App.Env != "test" {
		t.Errorf("target = %+v", target)
	}

	provider, err = viper.New(writeYAML(t, validYAML+"typo: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := provider.Load(&target); err == nil || !strings.Contains(err.Error(), "typo") {
		t.Errorf("unknown key: err = %v, want it to mention typo", err)
	}
}

func writeYAML(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func newConfig(t *testing.T) *viper.Provider {
	t.Helper()
	cfg, err := viper.New(writeYAML(t, sampleYAML))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func untyped[T any](getter func(string) (T, error)) func(string) (any, error) {
	return func(key string) (any, error) { return getter(key) }
}

func TestGetters(t *testing.T) {
	cfg := newConfig(t)

	tests := map[string]struct {
		get        func(string) (any, error)
		key        string
		want       any
		invalidKey string
	}{
		"GetString":               {untyped(cfg.GetString), "text", "hello", "tags"},
		"GetBool":                 {untyped(cfg.GetBool), "enabled", true, "text"},
		"GetInt":                  {untyped(cfg.GetInt), "number", 42, "text"},
		"GetInt32":                {untyped(cfg.GetInt32), "number", int32(42), "text"},
		"GetInt64":                {untyped(cfg.GetInt64), "number", int64(42), "text"},
		"GetUint":                 {untyped(cfg.GetUint), "number", uint(42), "negative"},
		"GetUint32":               {untyped(cfg.GetUint32), "number", uint32(42), "negative"},
		"GetUint64":               {untyped(cfg.GetUint64), "number", uint64(42), "negative"},
		"GetFloat64":              {untyped(cfg.GetFloat64), "ratio", 1.5, "text"},
		"GetDuration":             {untyped(cfg.GetDuration), "timeout", 30 * time.Second, "unitless"},
		"GetTime":                 {untyped(cfg.GetTime), "created", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "text"},
		"GetStringSlice":          {untyped(cfg.GetStringSlice), "tags", []string{"a", "b"}, "labels"},
		"GetIntSlice":             {untyped(cfg.GetIntSlice), "ports", []int{80, 443}, "tags"},
		"GetStringMap":            {untyped(cfg.GetStringMap), "labels", map[string]any{"team": "movie"}, "text"},
		"GetStringMapString":      {untyped(cfg.GetStringMapString), "labels", map[string]string{"team": "movie"}, "text"},
		"GetStringMapStringSlice": {untyped(cfg.GetStringMapStringSlice), "groups", map[string][]string{"admin": {"ana", "budi"}}, "text"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := tt.get(tt.key)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
			if _, err := tt.get("missing"); !errors.Is(err, config.ErrNotFound) {
				t.Errorf("missing key: err = %v, want ErrNotFound", err)
			}
			if _, err := tt.get(tt.invalidKey); !errors.Is(err, config.ErrInvalidType) {
				t.Errorf("key %q: err = %v, want ErrInvalidType", tt.invalidKey, err)
			}
		})
	}
}

func TestGetReadsNestedKey(t *testing.T) {
	got, err := newConfig(t).GetString("labels.team")
	if err != nil || got != "movie" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestGetReturnsExplicitFalse(t *testing.T) {
	got, err := newConfig(t).GetBool("disabled")
	if err != nil || got {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestHas(t *testing.T) {
	cfg := newConfig(t)
	for key, want := range map[string]bool{"text": true, "disabled": true, "labels.team": true, "empty": false, "missing": false} {
		if got := cfg.Has(key); got != want {
			t.Errorf("Has(%q) = %v, want %v", key, got, want)
		}
	}
}
