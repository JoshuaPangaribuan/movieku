package viper

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/cast"
	spfviper "github.com/spf13/viper"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
)

type Provider struct {
	v *spfviper.Viper
}

var (
	_ config.Config = (*Provider)(nil)
	_ config.Secret = (*Provider)(nil)
)

func New(path string) (*Provider, error) {
	v := spfviper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("config file %q: %w", path, config.ErrNotFound)
		}
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}
	return &Provider{v: v}, nil
}

func (p *Provider) Load(target any) error {
	useConfigTag := func(dc *mapstructure.DecoderConfig) { dc.TagName = "config" }
	if err := p.v.UnmarshalExact(target, useConfigTag); err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	return nil
}

func (p *Provider) Has(key string) bool {
	return p.v.IsSet(key)
}

func (p *Provider) Get(_ context.Context, key string) (config.SecretValue, error) {
	raw := p.v.Get(key)
	if raw == nil || raw == "" {
		return config.SecretValue{}, fmt.Errorf("secret %q: %w", key, config.ErrNotFound)
	}

	text, isString := raw.(string)
	if !isString {
		return config.SecretValue{}, fmt.Errorf("secret %q must be a quoted string: %w", key, config.ErrInvalidType)
	}
	return config.NewSecretValue(text), nil
}

func (p *Provider) GetString(key string) (string, error) {
	return get(p, key, cast.ToStringE)
}

func (p *Provider) GetBool(key string) (bool, error) {
	return get(p, key, cast.ToBoolE)
}

func (p *Provider) GetInt(key string) (int, error) {
	return get(p, key, cast.ToIntE)
}

func (p *Provider) GetInt32(key string) (int32, error) {
	return get(p, key, cast.ToInt32E)
}

func (p *Provider) GetInt64(key string) (int64, error) {
	return get(p, key, cast.ToInt64E)
}

func (p *Provider) GetUint(key string) (uint, error) {
	return get(p, key, cast.ToUintE)
}

func (p *Provider) GetUint32(key string) (uint32, error) {
	return get(p, key, cast.ToUint32E)
}

func (p *Provider) GetUint64(key string) (uint64, error) {
	return get(p, key, cast.ToUint64E)
}

func (p *Provider) GetFloat64(key string) (float64, error) {
	return get(p, key, cast.ToFloat64E)
}

func (p *Provider) GetDuration(key string) (time.Duration, error) {
	return get(p, key, parseDurationWithUnit)
}

func (p *Provider) GetTime(key string) (time.Time, error) {
	return get(p, key, cast.ToTimeE)
}

func (p *Provider) GetStringSlice(key string) ([]string, error) {
	return get(p, key, cast.ToStringSliceE)
}

func (p *Provider) GetIntSlice(key string) ([]int, error) {
	return get(p, key, cast.ToIntSliceE)
}

func (p *Provider) GetStringMap(key string) (map[string]any, error) {
	return get(p, key, cast.ToStringMapE)
}

func (p *Provider) GetStringMapString(key string) (map[string]string, error) {
	return get(p, key, cast.ToStringMapStringE)
}

func (p *Provider) GetStringMapStringSlice(key string) (map[string][]string, error) {
	return get(p, key, cast.ToStringMapStringSliceE)
}

func get[T any](p *Provider, key string, convert func(any) (T, error)) (T, error) {
	var zero T

	raw := p.v.Get(key)
	if raw == nil {
		return zero, fmt.Errorf("config %q: %w", key, config.ErrNotFound)
	}

	value, err := convert(raw)
	if err != nil {
		return zero, fmt.Errorf("config %q: %w: %w", key, config.ErrInvalidType, err)
	}
	return value, nil
}

func parseDurationWithUnit(raw any) (time.Duration, error) {
	text, err := cast.ToStringE(raw)
	if err != nil {
		return 0, err
	}
	return time.ParseDuration(text)
}
