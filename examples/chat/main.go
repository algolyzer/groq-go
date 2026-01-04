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

	// 1. Standard Chat
	fmt.Println("--- Standard Chat ---")
	resp, err := client.CreateChatCompletion(context.Background(), groq.ChatCompletionRequest{
		Model: "openai/gpt-oss-20b",
		Messages: []groq.ChatMessage{
			{Role: "system", Content: "You are a helpful assistant."},
			{Role: "user", Content: "What is 2+2?"},
		},
	})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Printf("Response: %s\n", resp.Choices[0].Message.Content)

	// 2. JSON Mode
	fmt.Println("\n--- JSON Mode ---")
	jsonResp, err := client.CreateChatCompletion(context.Background(), groq.ChatCompletionRequest{
		Model: "llama-3.1-8b-instant",
		Messages: []groq.ChatMessage{
			{Role: "user", Content: "Return a JSON object with a student basic information"},
		},
		Format: &groq.ResponseFormat{Type: "json_object"},
	})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Printf("JSON Response: %s\n", jsonResp.Choices[0].Message.Content)
}
