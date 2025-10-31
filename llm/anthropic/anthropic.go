// Package anthropic provides an implementation of the llm.LLM interface for Anthropic's Claude models.
// It supports Claude 3 and Claude 4 model families including Opus, Sonnet, and Haiku variants.
package anthropic

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dshills/wiggle/llm"
)

const (
	// Claude 4 Models (2025)
	ModelSonnet45 = "claude-sonnet-4-5-20250929" // Best for complex agents and coding
	ModelHaiku45  = "claude-haiku-4-5-20251001"  // Fastest and most intelligent Haiku
	ModelOpus41   = "claude-opus-4-1-20250805"   // Latest Opus 4.1
	ModelOpus4    = "claude-opus-4-20250514"     // Opus 4
	ModelSonnet4  = "claude-sonnet-4-20250514"   // Sonnet 4
	ModelSonnet37 = "claude-3-7-sonnet-20250219" // Claude 3.7 Sonnet
	ModelHaiku35  = "claude-3-5-haiku-20241022"  // Claude 3.5 Haiku

	// Claude 3 Models (2024) - Legacy
	ModelSonnet35 = "claude-3-5-sonnet-20240620"
	ModelSonnet3  = "claude-3-sonnet-20240229"
	ModelOpus3    = "claude-3-opus-20240229"
	ModelHaiku3   = "claude-3-haiku-20240307"
)

// Compile-time check
var _ llm.LLM = (*Anthropic)(nil)

type Anthropic struct {
	model      string
	baseURL    string
	httpClient *http.Client
	apiKey     string
	maxTokens  int
	options    *Options
}

func New(baseURL, model, apiKey string, maxTokens int, options *Options) *Anthropic {
	ant := Anthropic{
		baseURL:    baseURL,
		model:      model,
		httpClient: http.DefaultClient,
		apiKey:     apiKey,
		maxTokens:  maxTokens,
		options:    options,
	}
	if maxTokens < 10 {
		ant.maxTokens = 1024
	}
	return &ant
}

func (ant *Anthropic) SetModel(model string) {
	ant.model = model
}

func (ant *Anthropic) Model() string {
	return ant.model
}

func (ant *Anthropic) GenEmbed(_ context.Context, _ string) ([]float32, error) {
	// Requires Voyage HTTP API
	return nil, fmt.Errorf("not implemented")
}

func (ant *Anthropic) AvailableModels() ([]llm.Model, error) {
	// Anthropic does not appear to have an API to get a list of models
	models := []llm.Model{
		// Claude 4 Models (2025) - Latest
		{Name: ModelSonnet45},
		{Name: ModelHaiku45},
		{Name: ModelOpus41},
		{Name: ModelOpus4},
		{Name: ModelSonnet4},
		{Name: ModelSonnet37},
		{Name: ModelHaiku35},

		// Claude 3 Models (2024) - Legacy but still available
		{Name: ModelSonnet35},
		{Name: ModelSonnet3},
		{Name: ModelOpus3},
		{Name: ModelHaiku3},
	}
	return models, nil
}
