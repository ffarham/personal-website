package llm

import (
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/genai"
)

const (
	geminiEmbeddingModel = "models/gemini-embedding-001"
	geminiTextModel      = "models/gemini-2.5-flash"

	maxEmbeddingTextLength = 1000
	maxPromptLength        = 1 << 16
)

type Gemini struct {
	client *genai.Client
}

// NewGemini creates a single client that is reused across requests.
func NewGemini(apiKey string) *Gemini {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Panicf("failed to create gemini client: %v", err)
	}
	return &Gemini{client: client}
}

func (g *Gemini) Embed(ctx context.Context, text string, textType TextType) ([]float32, error) {
	if text == "" {
		return nil, errors.New("text is empty")
	}
	if len(text) > maxEmbeddingTextLength {
		text = text[:maxEmbeddingTextLength]
	}

	var taskType string
	switch textType {
	case TextTypeQuery:
		taskType = "RETRIEVAL_QUERY"
	case TextTypeDocument:
		taskType = "RETRIEVAL_DOCUMENT"
	default:
		return nil, fmt.Errorf("invalid text type: %s", textType)
	}

	result, err := g.client.Models.EmbedContent(
		ctx,
		geminiEmbeddingModel,
		[]*genai.Content{genai.NewContentFromText(text, genai.RoleUser)},
		&genai.EmbedContentConfig{TaskType: taskType},
	)
	if err != nil {
		return nil, fmt.Errorf("gemini embed: %w", err)
	}
	if len(result.Embeddings) == 0 {
		return nil, errors.New("gemini embed: no embeddings returned")
	}
	return result.Embeddings[0].Values, nil
}

func (g *Gemini) GenerateStream(ctx context.Context, prompt string, out chan<- string) error {
	defer close(out)

	if prompt == "" {
		return errors.New("prompt is empty")
	}
	if len(prompt) > maxPromptLength {
		return errors.New("prompt is too long")
	}

	for chunk, err := range g.client.Models.GenerateContentStream(
		ctx, geminiTextModel, genai.Text(prompt), nil,
	) {
		if err != nil {
			return fmt.Errorf("gemini generate: %w", err)
		}
		if text := chunk.Text(); text != "" {
			select {
			case out <- text:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return nil
}
