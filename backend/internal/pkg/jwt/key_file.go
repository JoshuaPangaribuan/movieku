package jwt

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
)

type keyFile struct {
	path            string
	refreshInterval time.Duration

	mutex     sync.Mutex
	keys      *jose.JSONWebKeySet
	checkedAt time.Time
}

func openKeyFile(path string, refreshInterval time.Duration) (*keyFile, error) {
	keys, err := readPublicKeys(path)
	if err != nil {
		return nil, err
	}
	return &keyFile{path: path, refreshInterval: refreshInterval, keys: keys, checkedAt: time.Now()}, nil
}

func (f *keyFile) current() *jose.JSONWebKeySet {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if time.Since(f.checkedAt) < f.refreshInterval {
		return f.keys
	}
	f.checkedAt = time.Now()
	refreshed, err := readPublicKeys(f.path)
	if err != nil {
		slog.Error("keeping previous token verification keys", slog.Any("error", err))
		return f.keys
	}
	f.keys = refreshed
	return f.keys
}

func readPublicKeys(path string) (*jose.JSONWebKeySet, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read token verification keys: %w", err)
	}
	var keys jose.JSONWebKeySet
	if err := json.Unmarshal(content, &keys); err != nil {
		return nil, fmt.Errorf("parse token verification keys in %s: %w", path, err)
	}
	for _, key := range keys.Keys {
		if !key.Valid() || !key.IsPublic() {
			return nil, fmt.Errorf("token verification key %q in %s is not a valid public key", key.KeyID, path)
		}
	}
	return &keys, nil
}
