package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/dshills/wiggle/llm"
)

func (o *OpenRouter) GenerateResponse(info string, instruct string) (string, error) {
	msgList := llm.MessageList{llm.UserMsg(fmt.Sprintf("%s %s", info, instruct))}
	resp, err := o.Chat(context.TODO(), msgList)

	return resp.Content, err
}

func (o *OpenRouter) Chat(ctx context.Context, msgs llm.MessageList) (llm.Message, error) {
	req := chatRequest{
		Model:    o.model,
		Messages: msgs,
	}

	js, err := json.Marshal(&req)
	if err != nil {
		return llm.Message{}, fmt.Errorf("encoding request: %w", err)
	}

	resp, err := o.send(ctx, bytes.NewReader(js))
	if err != nil {
		return llm.Message{}, err
	}

	if len(resp.Choices) == 0 {
		return llm.Message{}, fmt.Errorf("no content returned")
	}

	return resp.Choices[0].Message, nil
}

func (o *OpenRouter) send(ctx context.Context, body io.Reader) (*chatResponse, error) {
	const chatEP = "/v1/chat/completions"

	ep, err := url.JoinPath(o.baseURL, chatEP)
	if err != nil {
		return nil, fmt.Errorf("joing URL path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", o.apiKey))

	if o.referer != "" {
		req.Header.Add("Referer", o.referer)
	}

	if o.title != "" {
		req.Header.Add("Title", o.title)
	}

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	var chatResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("OpenRouter error: %w", err)
	}

	return &chatResp, nil
}

type chatRequest struct {
	Model    string          `json:"model"`
	Messages llm.MessageList `json:"messages"`
	Stream   bool            `json:"stream,omitempty"`
}

type chatResponse struct {
	ID                string `json:"id"`
	Object            string `json:"object"`
	Created           int    `json:"created"`
	Model             string `json:"model"`
	SystemFingerprint string `json:"system_fingerprint"`
	Choices           []struct {
		Index        int         `json:"index"`
		Message      llm.Message `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}
