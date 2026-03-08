package app

import (
	"context"
	"fmt"

	"github.com/Shemistan/agen-router/internal/client/node_client"
)

func (a *application) getNodeClient(ctx context.Context) (*node_client.Client, error) {
	if a.nodeClient == nil {
		cfg := a.getConfig(ctx)

		client, err := node_client.New(node_client.Config{
			BaseURL:  cfg.Node.URL,
			CertFile: cfg.Node.CertFile,
			KeyFile:  cfg.Node.KeyFile,
			CAFile:   cfg.Node.CAFile,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to initialize node client: %w", err)
		}

		a.nodeClient = client
	}
	return a.nodeClient, nil
}
