package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

type Store struct {
	Dir string
	TTL time.Duration
	Now func() time.Time
}

type OSVClient interface {
	QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error)
}

type ForgeClient interface {
	Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error)
}

type CachedOSVClient struct {
	Next  OSVClient
	Store Store
}

type CachedForgeClient struct {
	Next  ForgeClient
	Store Store
}

type envelope struct {
	StoredAt time.Time       `json:"stored_at"`
	Value    json.RawMessage `json:"value"`
}

func (s Store) Get(key string, target interface{}) bool {
	if s.Dir == "" || s.TTL <= 0 {
		return false
	}
	data, err := os.ReadFile(s.fileName(key))
	if err != nil {
		return false
	}
	var cached envelope
	if err := json.Unmarshal(data, &cached); err != nil {
		return false
	}
	if s.now().Sub(cached.StoredAt) > s.TTL {
		return false
	}
	return json.Unmarshal(cached.Value, target) == nil
}

func (s Store) Set(key string, value interface{}) {
	if s.Dir == "" || s.TTL <= 0 {
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	cached, err := json.MarshalIndent(envelope{StoredAt: s.now(), Value: data}, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(s.fileName(key), cached, 0o644)
}

func (s Store) fileName(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(s.Dir, hex.EncodeToString(sum[:])+".json")
}

func (s Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (c CachedOSVClient) QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error) {
	result := map[string][]model.Vulnerability{}
	var missing []model.Module
	for _, module := range modules {
		if module.Main || module.Version == "" {
			continue
		}
		var cached []model.Vulnerability
		if c.Store.Get(osvKey(module), &cached) {
			if len(cached) > 0 {
				result[module.Path] = cached
			}
			continue
		}
		missing = append(missing, module)
	}
	if len(missing) == 0 || c.Next == nil {
		return result, nil
	}

	fetched, err := c.Next.QueryBatch(ctx, missing)
	if err != nil {
		return nil, err
	}
	for _, module := range missing {
		vulns := fetched[module.Path]
		if len(vulns) > 0 {
			result[module.Path] = vulns
		}
		c.Store.Set(osvKey(module), vulns)
	}
	return result, nil
}

func (c CachedForgeClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	var cached cachedForgeSignal
	if c.Store.Get(forgeKey(module), &cached) {
		return cached.Signal, nil
	}
	if c.Next == nil {
		return nil, nil
	}
	signal, err := c.Next.Fetch(ctx, module)
	if err != nil {
		return nil, err
	}
	c.Store.Set(forgeKey(module), cachedForgeSignal{Signal: signal})
	return signal, nil
}

type cachedForgeSignal struct {
	Signal *model.ForgeSignal `json:"signal,omitempty"`
}

func osvKey(module model.Module) string {
	return strings.Join([]string{"osv", module.Path, module.Version}, "\x00")
}

func forgeKey(module model.Module) string {
	return strings.Join([]string{"forge", module.Path}, "\x00")
}
