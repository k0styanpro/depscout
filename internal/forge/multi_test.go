package forge

import (
	"context"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestMultiClientReturnsFirstSignal(t *testing.T) {
	client := MultiClient{Clients: []Client{
		staticForgeClient{},
		staticForgeClient{signal: &model.ForgeSignal{Host: "gitlab.com", Owner: "acme", Repo: "lib"}},
	}}

	got, err := client.Fetch(context.Background(), model.Module{Path: "gitlab.com/acme/lib"})
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if got.Host != "gitlab.com" {
		t.Fatalf("signal = %#v, want gitlab", got)
	}
}

type staticForgeClient struct {
	signal *model.ForgeSignal
}

func (s staticForgeClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	return s.signal, nil
}
