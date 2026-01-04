package groq

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// StreamResponseChunk represents a single chunk of data from the stream.
type StreamResponseChunk struct {
	ID                string         `json:"id"`
	Object            string         `json:"object"`
	Created           int64          `json:"created"`
	Model             string         `json:"model"`
	SystemFingerprint string         `json:"system_fingerprint"`
	Choices           []StreamChoice `json:"choices"`
	Usage             *Usage         `json:"usage,omitempty"`  // Groq sends usage in the last chunk
	XGroq             *XGroq         `json:"x_groq,omitempty"` // Internal metadata
}

type XGroq struct {
	ID    string `json:"id"`
	Usage *Usage `json:"usage"` // Sometimes usage is nested here
}

type StreamChoice struct {
	Index        int         `json:"index"`
	Delta        ChatMessage `json:"delta"` // Contains partial content or tool calls
	FinishReason *string     `json:"finish_reason"`
}

// ChatCompletionStream manages the stream connection.
type ChatCompletionStream struct {
	response *http.Response
	reader   *bufio.Reader
}

// CreateChatCompletionStream initiates a streaming request.
func (c *Client) CreateChatCompletionStream(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionStream, error) {
	req.Stream = true

	httpReq, err := c.newRequest(ctx, "POST", "/chat/completions", req)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}

	// Fix: Check for error status and RETURN the decoded error
	if resp.StatusCode >= 400 {
		apiErr := c.handleError(resp) // Decode the JSON error body
		resp.Body.Close()
		if apiErr != nil {
			return nil, apiErr
		}
		return nil, fmt.Errorf("stream failed with status code %d", resp.StatusCode)
	}

	return &ChatCompletionStream{
		response: resp,
		reader:   bufio.NewReader(resp.Body),
	}, nil
}

// Recv receives the next chunk from the stream.
func (s *ChatCompletionStream) Recv() (*StreamResponseChunk, error) {
	for {
		line, err := s.reader.ReadBytes('\n')
		// Handle case where EOF is returned but we still have data in `line`
		if err != nil && err != io.EOF {
			return nil, err
		}

		// Process the line we have
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 && bytes.HasPrefix(trimmed, []byte("data:")) {
			data := bytes.TrimPrefix(trimmed, []byte("data:"))
			data = bytes.TrimSpace(data)

			if string(data) == "[DONE]" {
				return nil, io.EOF
			}

			var chunk StreamResponseChunk
			if err := json.Unmarshal(data, &chunk); err != nil {
				return nil, fmt.Errorf("failed to unmarshal stream chunk: %w", err)
			}

			return &chunk, nil
		}

		// If we finished reading the line and it was EOF, we are done
		if err == io.EOF {
			return nil, io.EOF
		}
	}
}

func (s *ChatCompletionStream) Close() error {
	return s.response.Body.Close()
}
