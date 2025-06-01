package engine

import (
	"log"
	"math"

	"github.com/ffarham/personal-website/internal/client"
	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/cache"
	sUtils "github.com/ffarham/personal-website/internal/search/utils"
)

const threhsold = 0.5

type SemanticSearchResult struct {
	models.DocID
	similarityScore float32
}

type SemanticSearch struct {
	documentEmbeddingCache cache.DocumentEmbeddingCache
	threshold              float32
}

func NewSemanticSearch(dec cache.DocumentEmbeddingCache) *SemanticSearch {
	return &SemanticSearch{
		documentEmbeddingCache: dec,
		threshold:              threhsold,
	}
}

func (ss *SemanticSearch) Search(query string) []SemanticSearchResult {
	queryEmb, err := client.GetTextEmbedding(query)
	if err != nil {
		log.Printf("failed to get embedding for query %v: %v", query, err)
		return []SemanticSearchResult{}
	}

	output := []SemanticSearchResult{}
	mostSimilarDoc, mostSimilarDocScore := models.DocID(0), float32(math.Inf(-1))
	for docID, docEmb := range ss.documentEmbeddingCache {
		similarity := sUtils.CosineSimilarity(queryEmb, docEmb)

		if similarity >= ss.threshold {
			output = append(output, SemanticSearchResult{docID, similarity})
		}

		if similarity > mostSimilarDocScore {
			mostSimilarDoc, mostSimilarDocScore = docID, similarity
		}
	}

	if len(output) == 0 {
		log.Printf(
			"not enough search results produced, adding most similar document to output "+
				" with similarity score %f", mostSimilarDocScore,
		)
		output = append(output, SemanticSearchResult{mostSimilarDoc, mostSimilarDocScore})
	}

	return output
}
