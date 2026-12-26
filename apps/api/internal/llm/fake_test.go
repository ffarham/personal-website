package llm

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/ffarham/personal-website/internal/search/utils"
)

func TestFakeEmbed(t *testing.T) {
	f := &Fake{}
	ctx := context.Background()

	a, err := f.Embed(ctx, "Built a RAG chat bot in Python", TextTypeDocument)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	again, _ := f.Embed(ctx, "Built a RAG chat bot in Python", TextTypeDocument)
	related, _ := f.Embed(ctx, "python chat bot", TextTypeQuery)
	unrelated, _ := f.Embed(ctx, "regulatory reporting on AWS", TextTypeQuery)

	if len(a) != fakeEmbeddingDims {
		t.Errorf("expected %d dims, got %d", fakeEmbeddingDims, len(a))
	}
	if utils.CosineSimilarity(a, again) < 0.9999 {
		t.Errorf("expected identical text to produce identical embeddings")
	}
	if utils.CosineSimilarity(a, related) <= utils.CosineSimilarity(a, unrelated) {
		t.Errorf("expected text sharing words to be more similar than unrelated text")
	}

	var norm float64
	for _, v := range a {
		norm += float64(v * v)
	}
	if math.Abs(norm-1) > 1e-5 {
		t.Errorf("expected unit-length embedding, got squared norm %f", norm)
	}

	if _, err := f.Embed(ctx, "", TextTypeQuery); err == nil {
		t.Errorf("expected error for empty text")
	}
}

func TestFakeGenerateStream(t *testing.T) {
	f := &Fake{}
	out := make(chan string)

	errCh := make(chan error, 1)
	go func() { errCh <- f.GenerateStream(context.Background(), "prompt", out) }()

	var sb strings.Builder
	for chunk := range out {
		sb.WriteString(chunk)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sb.String() != fakeSummary {
		t.Errorf("expected streamed text to equal the canned summary, got %q", sb.String())
	}
}

func TestFakeGenerateStreamCancelled(t *testing.T) {
	f := &Fake{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	out := make(chan string)
	if err := f.GenerateStream(ctx, "prompt", out); err == nil {
		t.Errorf("expected context error")
	}
	if _, open := <-out; open {
		t.Errorf("expected channel to be closed")
	}
}
