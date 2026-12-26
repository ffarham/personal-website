// Package llm provides text embeddings and streamed text generation.
//
// The provider is chosen at startup: Gemini when GEMINI_API_KEY is set,
// otherwise a deterministic fake so local development and tests never need
// real API keys. In prod a missing key is a startup error.
package llm

import (
	"context"
	"log"

	"github.com/ffarham/personal-website/internal/config"
)

type TextType string

const (
	TextTypeQuery    TextType = "query"
	TextTypeDocument TextType = "document"
)

type Provider interface {
	// Embed returns the embedding of text, tuned for its role in retrieval.
	Embed(ctx context.Context, text string, textType TextType) ([]float32, error)

	// GenerateStream sends generated text to out as it is produced. It always
	// closes out before returning.
	GenerateStream(ctx context.Context, prompt string, out chan<- string) error
}

var provider Provider = newProviderFromConfig(config.MyAppConfig)

func newProviderFromConfig(cfg *config.AppConfig) Provider {
	if cfg.GeminiAPIKey != "" {
		log.Printf("using gemini llm provider")
		return NewGemini(cfg.GeminiAPIKey)
	}
	if cfg.RTE == config.RTE_PROD {
		log.Panicf("GEMINI_API_KEY must be set when RTE=%s", config.RTE_PROD)
	}
	log.Printf("GEMINI_API_KEY not set, using fake llm provider")
	return NewFake()
}

func Embed(ctx context.Context, text string, textType TextType) ([]float32, error) {
	return provider.Embed(ctx, text, textType)
}

func GenerateStream(ctx context.Context, prompt string, out chan<- string) error {
	return provider.GenerateStream(ctx, prompt, out)
}

// SetProvider swaps the active provider and returns a function that restores
// the previous one. Intended for tests.
func SetProvider(p Provider) (restore func()) {
	previous := provider
	provider = p
	return func() { provider = previous }
}
