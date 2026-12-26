package engine

import (
	"testing"

	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/cache"
)

func TestRankingOrdersByDescendingSimilarity(t *testing.T) {
	queryEmb := []float32{1, 0}

	se := SearchEngine{
		documentEmbeddingCache: cache.DocumentEmbeddingCache{
			1: {0, 1},   // similarity 0
			2: {1, 0},   // similarity 1
			3: {1, 1},   // similarity ~0.71
			4: {-1, 0},  // similarity -1
			5: {1, 0.2}, // similarity ~0.98
		},
	}
	lsResult := LexicalSearchResult{1: nil, 2: nil, 3: nil, 4: nil, 5: nil}

	got := se.ranking(queryEmb, lsResult, SemanticSearchResult{})

	want := []models.DocID{2, 5, 3, 1, 4}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}
