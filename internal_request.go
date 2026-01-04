package groq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// fullRequest handles standard Request/Response cycles (non-streaming).
func (c *Client) fullRequest(ctx context.Context, method, path string, payload interface{}, result interface{}) error {
	req, err := c.newRequest(ctx, method, path, payload)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check for API errors (4xx, 5xx)
	if resp.StatusCode >= 400 {
		return c.handleError(resp)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// newRequest constructs the http.Request.
func (c *Client) newRequest(ctx context.Context, method, path string, payload interface{}) (*http.Request, error) {
	var bodyReader io.Reader

	if payload != nil {
		jsonBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshaling error: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "groq-go/1.0.0")

	return req, nil
}

// handleError parses Groq JSON errors.
func (c *Client) handleError(resp *http.Response) error {
	var errRes ErrorResponse
	// Try to decode the error body
	if err := json.NewDecoder(resp.Body).Decode(&errRes); err != nil {
		return fmt.Errorf("api error (status %d): could not parse error JSON", resp.StatusCode)
	}
	return &errRes
}
