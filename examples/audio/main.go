package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/algolyzer/groq-go"
)

func main() {
	apiKey := os.Getenv("GROQ_API_KEY")
	client := groq.NewClient(apiKey)

	// Ensure you have a file named "test_audio.m4a" in this folder
	resp, err := client.CreateTranscription(context.Background(), groq.AudioTranscriptionRequest{
		FilePath: "test_audio.m4a",
		Model:    "whisper-large-v3",
		Language: "en",
	})
	if err != nil {
		log.Fatalf("Transcription failed: %v", err)
	}

	fmt.Printf("Transcription: %s\n", resp.Text)
}
