package groq

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	apiKey := "test-key"
	client := NewClient(apiKey)

	if client.apiKey != apiKey {
		t.Errorf("expected api key %s, got %s", apiKey, client.apiKey)
	}
	if client.baseURL != defaultBaseURL {
		t.Errorf("expected base url %s, got %s", defaultBaseURL, client.baseURL)
	}
}

func TestWithBaseURL(t *testing.T) {
	customURL := "https://custom.api.com/v1"
	client := NewClient("test", WithBaseURL(customURL))

	if client.baseURL != customURL {
		t.Errorf("expected custom url %s, got %s", customURL, client.baseURL)
	}
}
