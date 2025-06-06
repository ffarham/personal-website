package engine

import (
	"net/http/httptest"
	"testing"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/cache"
	"github.com/ffarham/personal-website/internal/search/indexes"
	sModels "github.com/ffarham/personal-website/internal/search/models"
	"github.com/ffarham/personal-website/internal/search/parser"
	"github.com/ffarham/personal-website/internal/testutils"
)

func TestSearch(t *testing.T) {

	originalBaseURL := clients.EmbServiceConfig.BaseURL
	t.Cleanup(func() {
		clients.EmbServiceConfig.BaseURL = originalBaseURL
	})

	paragraph1 := models.Paragraph{
		Context: "Hackathon",
		Content: []models.Text{
			{
				Text: "Prototyped a RAG based chat bot in python.",
				Link: "",
			},
		},
	}

	doc1 := models.Document{
		DocID: 1,
		Compound: models.Compound{
			Heading: models.Text{Text: "Vanguard", Link: ""},
			Molecules: []models.Molecule{
				{
					Heading: models.Text{Text: "Graduate Software Engineer", Link: ""},
					Atoms: []models.Atom{
						{
							Heading:    models.Text{Text: "Rotation 1", Link: ""},
							Paragraphs: []models.Paragraph{paragraph1},
						},
					},
				},
			},
		},
	}

	collection := models.NewCollection()
	collection.AddDocuments([]models.Document{doc1})

	parsedCollection := sModels.ParsedCollection{
		&sModels.ParsedDocument{
			DocID: 1,
			Terms: []sModels.Term{
				"vanguard", "graduate", "software", "engineer", "rotation", "1",
				"prototyped", "a", "rag", "based", "chat", "bot", "in", "python",
			},
		},
	}

	server := httptest.NewServer(
		testutils.GetMockEmbeddingServer(t, []float32{0.1, 0.2, 0.3}),
	)
	defer server.Close()

	dc := cache.NewDocumentCache()
	dc.InitialiseCache(collection)

	dec := cache.NewDocumentEmbeddingCache()
	dec.InitialiseCache(collection)

	pi := indexes.NewPositionalIndex()
	pi.InitialiseIndex(parsedCollection)

	tests := []struct {
		testName             string
		query                sModels.Query
		SearchEngine         SearchEngine
		expectedSearchResult SearchResult
	}{
		{
			testName: "empty query",
			query:    "",
			SearchEngine: SearchEngine{
				parser:                 nil,
				documentCache:          nil,
				documentEmbeddingCache: nil,
				positionalIndex:        nil,
				lexicalSearch:          nil,
				semanticSearch:         nil,
			},
			expectedSearchResult: SearchResult{},
		},
		{
			testName: "search for python",
			query:    "python",
			SearchEngine: SearchEngine{
				parser:                 parser.NewParser(),
				documentCache:          dc,
				documentEmbeddingCache: dec,
				positionalIndex:        pi,
				lexicalSearch:          NewLexicalSearch(pi),
				semanticSearch:         NewSemanticSearch(dec),
			},
			expectedSearchResult: SearchResult{
				&doc1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			actualSearchResult := test.SearchEngine.Search(test.query)
			if !areSearchResultsEqual(actualSearchResult, test.expectedSearchResult) {
				t.Errorf(
					"expected search result to be %v, got %v",
					test.expectedSearchResult, actualSearchResult,
				)
			}
		})
	}
}

func areSearchResultsEqual(a, b SearchResult) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i].DocID != b[i].DocID {
			return false
		}
	}
	return true
}
