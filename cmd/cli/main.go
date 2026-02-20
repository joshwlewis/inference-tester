package main

import (
	"fmt"
	"os"

	"inf-tester/internal/llm"
)

func main() {
	// Get configuration from environment variables
	baseURL := os.Getenv("INFERENCE_URL")
	apiKey := os.Getenv("INFERENCE_KEY")

	if baseURL == "" {
		fmt.Fprintln(os.Stderr, "Error: INFERENCE_URL environment variable not set")
		os.Exit(1)
	}

	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: INFERENCE_KEY environment variable not set")
		os.Exit(1)
	}

	// Create LLM client
	client, err := llm.NewClient(baseURL, apiKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating client: %v\n", err)
		os.Exit(1)
	}

	// Create the chat request
	messages := []llm.ChatMessage{
		{
			Role:    "user",
			Content: "hello, how are you",
		},
	}

	// Send request
	resp, err := client.SendChatRequest(messages, "claude-sonnet-4-5")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print the assistant's response
	fmt.Println(resp.Choices[0].Message.Content)
}
