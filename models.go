package groq

import "context"

type Model struct {
	ID            string `json:"id"`
	Object        string `json:"object"`
	OwnedBy       string `json:"owned_by"`
	Active        bool   `json:"active"`
	ContextWindow int    `json:"context_window"`
}

type ModelListResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

func (c *Client) ListModels(ctx context.Context) (*ModelListResponse, error) {
	var resp ModelListResponse
	if err := c.fullRequest(ctx, "GET", "/models", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
