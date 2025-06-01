package engine

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/search/cache"
	"github.com/ffarham/personal-website/internal/testutils"
)

func TestSemanticSearch(t *testing.T) {

	originalBaseURL := clients.EmbServiceConfig.BaseURL
	t.Cleanup(func() {
		clients.EmbServiceConfig.BaseURL = originalBaseURL
	})

	tests := []struct {
		testName               string
		query                  string
		handlerFunc            http.Handler
		documentEmbeddingCache cache.DocumentEmbeddingCache
		expectedResult         SemanticSearchResult
	}{
		{
			"empty query",
			"",
			nil,
			cache.DocumentEmbeddingCache{},
			SemanticSearchResult{},
		},
		{
			"empty document embedding cache",
			"test",
			nil,
			cache.DocumentEmbeddingCache{},
			SemanticSearchResult{},
		},
		{
			"query similarity below threshold",
			"test",
			testutils.GetMockEmbeddingServer(t, []float32{.2, .2}),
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
			"test",
			testutils.GetMockEmbeddingServer(t, []float32{.2, .2}),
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
			server := httptest.NewServer(test.handlerFunc)
			defer server.Close()
			clients.EmbServiceConfig.BaseURL = server.URL

			actualResult := NewSemanticSearch(test.documentEmbeddingCache).Search(test.query)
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
