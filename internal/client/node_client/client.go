package node_client

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Client communicates with the node (second) service over mTLS.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// Config holds the mTLS configuration for the node client.
type Config struct {
	BaseURL  string // e.g. https://node-service:8443
	CertFile string // path to client certificate
	KeyFile  string // path to client private key
	CAFile   string // path to CA certificate
}

// New creates a node client. If cert files are provided, mTLS is configured;
// otherwise a plain HTTP client is used (suitable for local development).
func New(cfg Config) (*Client, error) {
	var httpClient *http.Client

	if cfg.CertFile != "" || cfg.KeyFile != "" || cfg.CAFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}

		caCert, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read CA certificate: %w", err)
		}

		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("failed to append CA certificate")
		}

		tlsConfig := &tls.Config{
			Certificates: []tls.Certificate{cert},
			RootCAs:      caCertPool,
			MinVersion:   tls.VersionTLS12,
		}

		httpClient = &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
		}
	} else {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	return &Client{
		httpClient: httpClient,
		baseURL:    cfg.BaseURL,
	}, nil
}
