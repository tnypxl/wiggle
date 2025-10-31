package anthropic

// Options provides additional configuration parameters for Anthropic API calls
type Options struct {
	Temperature   *float32 `json:"temperature,omitempty"`    // Amount of randomness (0.0 - 1.0)
	MaxTokens     *int     `json:"max_tokens,omitempty"`     // Maximum tokens to generate
	TopP          *float32 `json:"top_p,omitempty"`          // Nucleus sampling threshold
	TopK          *int     `json:"top_k,omitempty"`          // Only sample from top K options
	StopSequences []string `json:"stop_sequences,omitempty"` // Custom sequences that stop generation
	System        string   `json:"system,omitempty"`         // System prompt for context/instructions
}
