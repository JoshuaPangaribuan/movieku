package config

import (
	"context"
	"time"
)

type Config interface {
	Load(target any) error
	Has(key string) bool

	GetString(key string) (string, error)
	GetBool(key string) (bool, error)
	GetInt(key string) (int, error)
	GetInt32(key string) (int32, error)
	GetInt64(key string) (int64, error)
	GetUint(key string) (uint, error)
	GetUint32(key string) (uint32, error)
	GetUint64(key string) (uint64, error)
	GetFloat64(key string) (float64, error)
	GetDuration(key string) (time.Duration, error)
	GetTime(key string) (time.Time, error)
	GetStringSlice(key string) ([]string, error)
	GetIntSlice(key string) ([]int, error)
	GetStringMap(key string) (map[string]any, error)
	GetStringMapString(key string) (map[string]string, error)
	GetStringMapStringSlice(key string) (map[string][]string, error)
}

type Secret interface {
	Get(ctx context.Context, key string) (SecretValue, error)
}
