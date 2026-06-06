package cache

import (
	"context"
	"testing"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestCachedOSVClientUsesStoredResult(t *testing.T) {
	now := time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC)
	store := Store{Dir: t.TempDir(), TTL: time.Hour, Now: func() time.Time { return now }}
	module := model.Module{Path: "github.com/acme/lib", Version: "v1.0.0"}
	store.Set(osvKey(module), []model.Vulnerability{{ID: "GHSA-1111"}})

	client := CachedOSVClient{
		Next:  failingOSVClient{},
		Store: store,
	}
	got, err := client.QueryBatch(context.Background(), []model.Module{module})
	if err != nil {
		t.Fatalf("QueryBatch() error = %v", err)
	}
	if got[module.Path][0].ID != "GHSA-1111" {
		t.Fatalf("vulns = %#v, want cached GHSA", got)
	}
}

func TestCachedForgeClientStoresResult(t *testing.T) {
	now := time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC)
	module := model.Module{Path: "github.com/acme/lib"}
	next := countingForgeClient{signal: &model.ForgeSignal{Host: "github.com", Owner: "acme", Repo: "lib"}}
	client := CachedForgeClient{
		Next:  &next,
		Store: Store{Dir: t.TempDir(), TTL: time.Hour, Now: func() time.Time { return now }},
	}

	first, err := client.Fetch(context.Background(), module)
	if err != nil {
		t.Fatalf("first Fetch() error = %v", err)
	}
	second, err := client.Fetch(context.Background(), module)
	if err != nil {
		t.Fatalf("second Fetch() error = %v", err)
	}
	if first.Repo != "lib" || second.Repo != "lib" {
		t.Fatalf("signals = %#v %#v, want cached lib", first, second)
	}
	if next.calls != 1 {
		t.Fatalf("calls = %d, want 1", next.calls)
	}
}

type failingOSVClient struct{}

func (failingOSVClient) QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error) {
	panic("unexpected OSV call")
}

type countingForgeClient struct {
	signal *model.ForgeSignal
	calls  int
}

func (c *countingForgeClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	c.calls++
	return c.signal, nil
}
