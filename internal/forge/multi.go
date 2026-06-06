package forge

import (
	"context"

	"github.com/k0styanpro/depscout/internal/model"
)

type Client interface {
	Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error)
}

type MultiClient struct {
	Clients []Client
}

func (m MultiClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	for _, client := range m.Clients {
		if client == nil {
			continue
		}
		signal, err := client.Fetch(ctx, module)
		if err != nil {
			return nil, err
		}
		if signal != nil {
			return signal, nil
		}
	}
	return nil, nil
}
