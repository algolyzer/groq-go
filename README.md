# Groq Go SDK

The unofficial Go client library for the Groq Cloud API. This SDK provides idiomatic Go access to Groq's high-speed
inference engine.

## Installation

```bash
go get github.com/algolyzer/groq-go

```

## Features

* 🚀 **Full Chat Completion Support** (including JSON mode)
* 📡 **Streaming Support** (Server-Sent Events) with simple iterator pattern
* 🎙️ **Audio Transcription** (Whisper-v3)
* ⚙️ **Configurable** (Timeouts, Custom HTTP Clients, Base URLs)

## Quick Start

### 1. Chat Completion (Simple)

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"github.com/algolyzer/groq-go"
)

func main() {
	client := groq.NewClient(os.Getenv("GROQ_API_KEY"))

	resp, err := client.CreateChatCompletion(context.Background(), groq.ChatCompletionRequest{
		Model: "openai/gpt-oss-20b",
		Messages: []groq.ChatMessage{
			{Role: "user", Content: "Explain quantum computing in 2 sentences."},
		},
		Temperature: groq.Float64(0.5),
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
}

```

### 2. Streaming Responses

```go
stream, err := client.CreateChatCompletionStream(ctx, groq.ChatCompletionRequest{
Model: "openai/gpt-oss-20b",
Messages: []groq.ChatMessage{
{Role: "user", Content: "Write a long poem about the sea."},
},
})
if err != nil {
log.Fatal(err)
}
defer stream.Close()

for {
chunk, err := stream.Recv()
if err == io.EOF {
break
}
if err != nil {
log.Fatal(err)
}

fmt.Print(chunk.Choices[0].Delta.Content)
}

```

### 3. Audio Transcription (Whisper)

```go
resp, err := client.CreateTranscription(ctx, groq.AudioTranscriptionRequest{
FilePath: "./recording.m4a",
Model:    "whisper-large-v3",
Language: "en",
})
fmt.Println(resp.Text)

```

## Supported Models

* `llama-3.3-70b-versatile`
* `llama-3.1-8b-instant`
* `GPT OSS 120B`
* `GPT OSS 20B`
* `mixtral-8x7b-32768`
* `gemma-7b-it`
* `whisper-large-v3` and more...

See [Groq Docs](https://console.groq.com/docs/models) for the latest list.
