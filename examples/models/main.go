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

	models, err := client.ListModels(context.Background())
	if err != nil {
		log.Fatalf("Failed to list models: %v", err)
	}

	fmt.Println("Available Models:")
	for _, m := range models.Data {
		if m.Active {
			fmt.Printf("- %s (Context: %d)\n", m.ID, m.ContextWindow)
		}
	}
}
