package groq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// --- Transcription & Translation ---

type AudioTranscriptionRequest struct {
	FilePath       string
	Model          string   // e.g., "whisper-large-v3"
	Language       string   // Optional "en", "es", etc.
	Prompt         string   // Optional
	Temperature    *float64 // Optional
	ResponseFormat string   // "json", "text", "verbose_json"
}

type AudioResponse struct {
	Text string `json:"text"`
}

// CreateTranscription transcribes audio to the input language.
func (c *Client) CreateTranscription(ctx context.Context, req AudioTranscriptionRequest) (*AudioResponse, error) {
	return c.handleAudioUpload(ctx, "/audio/transcriptions", req)
}

// CreateTranslation translates audio into English.
func (c *Client) CreateTranslation(ctx context.Context, req AudioTranscriptionRequest) (*AudioResponse, error) {
	return c.handleAudioUpload(ctx, "/audio/translations", req)
}

func (c *Client) handleAudioUpload(ctx context.Context, endpoint string, req AudioTranscriptionRequest) (*AudioResponse, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// File
	file, err := os.Open(req.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open audio file: %w", err)
	}
	defer file.Close()

	part, err := writer.CreateFormFile("file", filepath.Base(req.FilePath))
	if err != nil {
		return nil, fmt.Errorf("create form file failed: %w", err)
	}
	if _, err = io.Copy(part, file); err != nil {
		return nil, err
	}

	// Fields
	writer.WriteField("model", req.Model)
	if req.Language != "" {
		writer.WriteField("language", req.Language)
	}
	if req.Prompt != "" {
		writer.WriteField("prompt", req.Prompt)
	}
	if req.ResponseFormat != "" {
		writer.WriteField("response_format", req.ResponseFormat)
	}
	if req.Temperature != nil {
		writer.WriteField("temperature", fmt.Sprintf("%f", *req.Temperature))
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+endpoint, body)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, c.handleError(resp)
	}

	// If response format is text, handle raw string
	if req.ResponseFormat == "text" {
		textBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		return &AudioResponse{Text: string(textBytes)}, nil
	}

	var result AudioResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// --- Speech (Text to Audio) ---

type CreateSpeechRequest struct {
	Model          string  `json:"model"` // e.g., "playai-tts" or "whisper-v3" depending on availability
	Input          string  `json:"input"`
	Voice          string  `json:"voice"`
	ResponseFormat string  `json:"response_format,omitempty"` // mp3, wav, flac, etc.
	Speed          float64 `json:"speed,omitempty"`
}

// CreateSpeech generates audio from text. Returns the raw audio bytes (e.g. MP3/WAV data).
func (c *Client) CreateSpeech(ctx context.Context, req CreateSpeechRequest) ([]byte, error) {
	httpReq, err := c.newRequest(ctx, "POST", "/audio/speech", req)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, c.handleError(resp)
	}

	return io.ReadAll(resp.Body)
}
