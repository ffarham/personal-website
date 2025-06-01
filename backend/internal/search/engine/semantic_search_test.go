package engine

import (
	"math"
	"testing"

	"github.com/ffarham/personal-website/internal/search/cache"
)

func TestSemanticSearch(t *testing.T) {
	tests := []struct {
		testName               string
		queryEmb               []float32
		documentEmbeddingCache cache.DocumentEmbeddingCache
		expectedResult         SemanticSearchResult
	}{
		{
			"empty document embedding cache",
			nil,
			cache.DocumentEmbeddingCache{},
			SemanticSearchResult{},
		},
		{
			"query similarity below threshold",
			[]float32{.2, .2},
			cache.DocumentEmbeddingCache{
				0: []float32{-.2, .2},
				1: []float32{-.2, -.2},
			},
			SemanticSearchResult{
				0: 0,
			},
		},
		{
			"query similarity above threshold",
			[]float32{.2, .2},
			cache.DocumentEmbeddingCache{
				0: []float32{.2, .2},
				1: []float32{-.2, -.2},
			},
			SemanticSearchResult{
				0: 1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			actualResult := NewSemanticSearch(test.documentEmbeddingCache).Search(test.queryEmb)
			if !areSemanticSearchResultsEqual(actualResult, test.expectedResult) {
				t.Errorf(
					"expected semantic search result to be %v, got %v",
					test.expectedResult, actualResult,
				)
			}
		})
	}

}

func areSemanticSearchResultsEqual(a, b SemanticSearchResult) bool {
	if len(a) != len(b) {
		return false
	}

	for docID1, similarity1 := range a {
		similarity2, ok := b[docID1]
		if !ok {
			return false
		}

		if math.Abs(float64(similarity1-similarity2)) > 0.0001 {
			return false
		}
	}
	return true
}
