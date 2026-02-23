package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"inf-tester/internal/llm"
)

type ChatRequestAPI struct {
	Message string `json:"message"`
	Model   string `json:"model,omitempty"`
}

type ChatResponseAPI struct {
	Response string `json:"response"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var llmClient *llm.Client

func handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Not found"})
		return
	}

	messages := llm.DefaultChatMessages

	resp, err := llmClient.SendChatRequest(messages, llm.DefaultModel)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: fmt.Sprintf("LLM request failed: %v", err)})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ChatResponseAPI{
		Response: resp.Choices[0].Message.Content,
	})
}

func main() {
	// Get configuration from environment variables
	baseURL := os.Getenv("INFERENCE_URL")
	apiKey := os.Getenv("INFERENCE_KEY")
	port := os.Getenv("PORT")

	if baseURL == "" {
		fmt.Println("Error: INFERENCE_URL environment variable not set")
		os.Exit(1)
	}

	if apiKey == "" {
		fmt.Println("Error: INFERENCE_KEY environment variable not set")
		os.Exit(1)
	}

	if port == "" {
		port = "8080"
	}

	// Create LLM client
	var err error
	llmClient, err = llm.NewClient(baseURL, apiKey)
	if err != nil {
		fmt.Printf("Error creating client: %v\n", err)
		os.Exit(1)
	}

	http.HandleFunc("/chat", handleChat)

	fmt.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
		os.Exit(1)
	}
}
