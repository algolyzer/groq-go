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

	// Generate Audio
	audioData, err := client.CreateSpeech(context.Background(), groq.CreateSpeechRequest{
		Model:          "canopylabs/orpheus-v1-english", // Ensure you use a valid TTS model ID from Groq docs
		Input:          "Hello! This is a test of the Groq Go SDK speech generation.",
		Voice:          "autumn", // Replace with valid voice ID
		ResponseFormat: "mp3",
	})
	if err != nil {
		log.Fatalf("Speech generation failed: %v", err)
	}

	// Save to file
	filename := "output.mp3"
	if err := os.WriteFile(filename, audioData, 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Audio saved to %s\n", filename)
}
