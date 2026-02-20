package main

import (
	"encoding/json"
	"fmt"
	"log"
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
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Method not allowed"})
		return
	}

	var req ChatRequestAPI
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Invalid request body"})
		return
	}

	if req.Message == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Message cannot be empty"})
		return
	}

	model := req.Model
	if model == "" {
		model = "claude-sonnet-4-5"
	}

	messages := []llm.ChatMessage{
		{
			Role:    "user",
			Content: req.Message,
		},
	}

	resp, err := llmClient.SendChatRequest(messages, model)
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
		log.Fatal("Error: INFERENCE_URL environment variable not set")
	}

	if apiKey == "" {
		log.Fatal("Error: INFERENCE_KEY environment variable not set")
	}

	if port == "" {
		port = "8080"
	}

	// Create LLM client
	var err error
	llmClient, err = llm.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalf("Error creating client: %v\n", err)
	}

	http.HandleFunc("/chat", handleChat)

	log.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v\n", err)
	}
}
