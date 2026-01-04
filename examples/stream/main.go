package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/algolyzer/groq-go"
)

func main() {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		log.Fatal("Please set GROQ_API_KEY environment variable")
	}
	client := groq.NewClient(apiKey)

	stream, err := client.CreateChatCompletionStream(context.Background(), groq.ChatCompletionRequest{
		Model: "llama-3.3-70b-versatile", // Use a reliable production model
		Messages: []groq.ChatMessage{
			{Role: "system", Content: "You are a helpful assistant."},
			{Role: "user", Content: "Count from 1 to 5 slowly."},
		},
		MaxCompletionTokens: 100,
		StreamOptions: &groq.StreamOptions{
			IncludeUsage: true, // Request token usage at the end of stream
		},
	})
	if err != nil {
		log.Fatalf("Stream creation failed: %v", err)
	}
	defer stream.Close()

	fmt.Print("Stream: ")
	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("\n\n[Stream Finished]")
			break
		}
		if err != nil {
			log.Fatalf("\nStream error: %v", err)
		}

		if len(chunk.Choices) > 0 {
			fmt.Print(chunk.Choices[0].Delta.Content)
		}

		// Check for usage stats (usually in the last chunk or x_groq)
		if chunk.Usage != nil {
			fmt.Printf("\n\n[Usage] Prompt: %d, Completion: %d, Total: %d",
				chunk.Usage.PromptTokens, chunk.Usage.CompletionTokens, chunk.Usage.TotalTokens)
		} else if chunk.XGroq != nil && chunk.XGroq.Usage != nil {
			u := chunk.XGroq.Usage
			fmt.Printf("\n\n[Usage] Prompt: %d, Completion: %d, Total: %d",
				u.PromptTokens, u.CompletionTokens, u.TotalTokens)
		}
	}
}
