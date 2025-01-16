//go:build openrouter
// +build openrouter

package openrouter_test

import (
	"context"
	"os"
	"testing"

	"github.com/dshills/wiggle/llm"
	"github.com/dshills/wiggle/llm/openrouter"
)

func TestChat(t *testing.T) {
	baseURL := os.Getenv("OPENROUTER_API_URL")
	if baseURL == "" {
		baseURL = "https://openrouter.ai/api" // Set default if env var not present
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		t.Skip("OPENROUTER_API_KEY not set") // Skip test if no API key
	}

	model := "gpt-4"
	openRouter := openrouter.New(baseURL, model, apiKey, nil)

	ctx := context.TODO()
	msgs := llm.MessageList{
		llm.Message{Role: llm.RoleUser, Content: "Why is the sky blue?"},
	}
	respMsg, err := openRouter.Chat(ctx, msgs)
	if err != nil {
		t.Fatal(err)
	}

	if respMsg.Content == "" {
		t.Errorf("Expected non-empty response from OpenRouter API but received empty content")
	}
}
