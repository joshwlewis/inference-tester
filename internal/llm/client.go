package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

// DefaultChatMessages contains the standard message set to send
var DefaultChatMessages = []ChatMessage{
	{
		Role:    "user",
		Content: "hello, how are you",
	},
}

// DefaultModel is the model to use for chat requests
const DefaultModel = "claude-sonnet-4-5"

type ChatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

type Client struct {
	BaseURL string
	APIKey  string
}

func NewClient(baseURL, apiKey string) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("base URL cannot be empty")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("API key cannot be empty")
	}
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
	}, nil
}

// CreateUserMessage creates a chat message array with a single user message
func CreateUserMessage(content string) []ChatMessage {
	return []ChatMessage{
		{
			Role:    "user",
			Content: content,
		},
	}
}

func (c *Client) SendChatRequest(messages []ChatMessage, model string) (*ChatResponse, error) {
	// Append the chat completions endpoint to the base URL
	url := strings.TrimSuffix(c.BaseURL, "/") + "/v1/chat/completions"

	// Create the chat request
	reqBody := ChatRequest{
		Model:    model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no response from the model")
	}

	return &chatResp, nil
}
