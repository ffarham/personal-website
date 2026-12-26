package llm

import (
	"context"
	"errors"
	"hash/fnv"
	"math"
	"strings"
	"time"
	"unicode"
)

const (
	fakeEmbeddingDims = 256
	fakeChunkDelay    = 30 * time.Millisecond
	fakeSummary       = "This is a locally generated placeholder summary. " +
		"No Gemini API key is configured, so the search results above come from " +
		"the real search engine but this text is canned."
)

// Fake is a deterministic provider for local development and tests. Embeddings
// are hashed bags of words, so texts sharing words are similar. Generation
// streams a canned summary word by word.
type Fake struct {
	ChunkDelay time.Duration
}

func NewFake() *Fake {
	return &Fake{ChunkDelay: fakeChunkDelay}
}

func (f *Fake) Embed(_ context.Context, text string, _ TextType) ([]float32, error) {
	if text == "" {
		return nil, errors.New("text is empty")
	}

	emb := make([]float32, fakeEmbeddingDims)
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for _, word := range words {
		h := fnv.New32a()
		h.Write([]byte(word))
		emb[h.Sum32()%fakeEmbeddingDims]++
	}

	var norm float64
	for _, v := range emb {
		norm += float64(v * v)
	}
	if norm == 0 {
		return emb, nil
	}
	norm = math.Sqrt(norm)
	for i := range emb {
		emb[i] = float32(float64(emb[i]) / norm)
	}
	return emb, nil
}

func (f *Fake) GenerateStream(ctx context.Context, prompt string, out chan<- string) error {
	defer close(out)

	if prompt == "" {
		return errors.New("prompt is empty")
	}

	for i, word := range strings.Fields(fakeSummary) {
		if i > 0 {
			word = " " + word
		}
		select {
		case out <- word:
		case <-ctx.Done():
			return ctx.Err()
		}
		time.Sleep(f.ChunkDelay)
	}
	return nil
}
