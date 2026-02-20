package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type ChatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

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

	// Append the chat completions endpoint to the base URL
	baseURL = strings.TrimSuffix(baseURL, "/") + "/v1/chat/completions"

	// Create the chat request
	reqBody := ChatRequest{
		Model: "claude-sonnet-4-5", // Default model, will work with most APIs
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: "hello, how are you",
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling request: %v\n", err)
		os.Exit(1)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error sending request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Error: API returned status %d\n%s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	// Parse the response
	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing response: %v\n", err)
		os.Exit(1)
	}

	// Print the assistant's response
	if len(chatResp.Choices) > 0 {
		fmt.Println(chatResp.Choices[0].Message.Content)
	} else {
		fmt.Fprintln(os.Stderr, "Error: No response from the model")
		os.Exit(1)
	}
}
