package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/algolyzer/groq-go"
)

// Define the tool parameters structure
type WeatherParams struct {
	Location string `json:"location"`
	Unit     string `json:"unit,omitempty"`
}

func main() {
	client := groq.NewClient(os.Getenv("GROQ_API_KEY"))

	// 1. Define the tool
	tools := []groq.Tool{
		{
			Type: "function",
			Function: groq.ToolFunction{
				Name:        "get_weather",
				Description: "Get the current weather in a given location",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]interface{}{
							"type":        "string",
							"description": "The city and state, e.g. San Francisco, CA",
						},
						"unit": map[string]interface{}{
							"type": "string",
							"enum": []string{"celsius", "fahrenheit"},
						},
					},
					"required": []string{"location"},
				},
			},
		},
	}

	// 2. Initial Request
	req := groq.ChatCompletionRequest{
		Model: "llama-3.1-8b-instant",
		Messages: []groq.ChatMessage{
			{Role: groq.RoleUser, Content: "What's the weather like in Boston today?"},
		},
		Tools:      tools,
		ToolChoice: "auto",
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		log.Fatal(err)
	}

	msg := resp.Choices[0].Message

	// 3. Check for tool calls
	if len(msg.ToolCalls) > 0 {
		fmt.Printf("Model wants to call tool: %s\n", msg.ToolCalls[0].Function.Name)
		fmt.Printf("Arguments: %s\n", msg.ToolCalls[0].Function.Arguments)

		// Simulate tool execution
		// In a real app, parse arguments and call your actual Go function
		toolResult := "The weather in Boston is 15°C and rainy."

		// 4. Send result back to model
		req.Messages = append(req.Messages, msg) // Add assistant's thought process
		req.Messages = append(req.Messages, groq.ChatMessage{
			Role:       groq.RoleTool,
			ToolCallID: msg.ToolCalls[0].ID,
			Content:    toolResult,
		})

		finalResp, err := client.CreateChatCompletion(context.Background(), req)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Final Answer: %s\n", finalResp.Choices[0].Message.Content)
	} else {
		fmt.Println(msg.Content)
	}
}
