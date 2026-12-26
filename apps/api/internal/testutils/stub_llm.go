package testutils

import (
	"context"

	"github.com/ffarham/personal-website/internal/llm"
)

// StubLLM returns a fixed embedding for every text and streams nothing.
type StubLLM struct {
	Embedding []float32
}

func (s StubLLM) Embed(context.Context, string, llm.TextType) ([]float32, error) {
	return s.Embedding, nil
}

func (s StubLLM) GenerateStream(_ context.Context, _ string, out chan<- string) error {
	close(out)
	return nil
}
