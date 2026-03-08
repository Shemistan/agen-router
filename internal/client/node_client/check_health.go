package node_client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

// CheckHealth calls GET /health on the node service and returns an error if it is unhealthy.
func (c *Client) CheckHealth(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close() // nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unhealthy status %d: %s", resp.StatusCode, string(body))
	}

	var hr healthResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if hr.Status != "success" {
		return fmt.Errorf("node returned non-success status: %s", hr.Status)
	}

	return nil
}
