package openrouter

import (
	"context"
	"net/http"

	"github.com/dshills/wiggle/llm"
)

type OpenRouter struct {
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
	referer    string
	title      string
}

type Options struct {
	Referer string
	Title   string
}

func New(baseURL, model, apiKey string, options *Options) *OpenRouter {
	o := OpenRouter{
		baseURL:    baseURL,
		model:      model,
		apiKey:     apiKey,
		httpClient: http.DefaultClient,
	}
	if options != nil {
		o.referer = options.Referer
		o.title = options.Title
	}
	return &o
}

func (o *OpenRouter) SetModel(model string) {
	o.model = model
}

func (o *OpenRouter) Model() string {
	return o.model
}

func (o *OpenRouter) AvailableModels() ([]llm.Model, error) {
	return nil, nil
}

func (o *OpenRouter) GenEmbed(_ context.Context, _ string) ([]float32, error) {
	return nil, nil
}

var _ llm.LLM = (*OpenRouter)(nil)
