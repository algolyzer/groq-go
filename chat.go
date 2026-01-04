package groq

import "context"

// Constants for Roles
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// ChatMessage represents a message in the conversation.
type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`                // Text content
	Name       string     `json:"name,omitempty"`         // Author name (optional)
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // For assistant to request tools
	ToolCallID string     `json:"tool_call_id,omitempty"` // For tool role to reference the call
}

// Tool represents a tool that the model can call.
type Tool struct {
	Type     string       `json:"type"` // Currently only "function"
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Parameters  interface{} `json:"parameters,omitempty"` // JSON Schema object
}

// ToolCall represents a request from the model to call a tool.
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string of arguments
}

// ResponseFormat allows forcing JSON mode or JSON Schema.
type ResponseFormat struct {
	Type       string      `json:"type"`                  // "json_object", "json_schema", or "text"
	JSONSchema interface{} `json:"json_schema,omitempty"` // Structure for Strict Structured Outputs
}

// StreamOptions configuration for streaming responses.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

// ChatCompletionRequest is the payload for /chat/completions.
type ChatCompletionRequest struct {
	Model               string          `json:"model"`
	Messages            []ChatMessage   `json:"messages"`
	Temperature         *float64        `json:"temperature,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"` // Replaces MaxTokens
	MaxTokens           int             `json:"max_tokens,omitempty"`            // Deprecated but supported
	TopP                *float64        `json:"top_p,omitempty"`
	Stream              bool            `json:"stream,omitempty"`
	StreamOptions       *StreamOptions  `json:"stream_options,omitempty"` // Added for usage stats
	Stop                interface{}     `json:"stop,omitempty"`           // string or []string
	Seed                *int            `json:"seed,omitempty"`
	Format              *ResponseFormat `json:"response_format,omitempty"`
	Tools               []Tool          `json:"tools,omitempty"`
	ToolChoice          interface{}     `json:"tool_choice,omitempty"` // "auto", "none", "required", or specific object
	User                string          `json:"user,omitempty"`
	ServiceTier         string          `json:"service_tier,omitempty"` // "auto", "on_demand", "flex"
	ParallelToolCalls   *bool           `json:"parallel_tool_calls,omitempty"`
}

// ChatCompletionResponse is the standard response object.
type ChatCompletionResponse struct {
	ID                string   `json:"id"`
	Object            string   `json:"object"`
	Created           int64    `json:"created"`
	Model             string   `json:"model"`
	SystemFingerprint string   `json:"system_fingerprint"`
	Choices           []Choice `json:"choices"`
	Usage             Usage    `json:"usage"`
}

type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"` // "stop", "length", "tool_calls"
}

// CreateChatCompletion makes a blocking (non-streaming) chat request.
func (c *Client) CreateChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	req.Stream = false
	var resp ChatCompletionResponse
	if err := c.fullRequest(ctx, "POST", "/chat/completions", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
