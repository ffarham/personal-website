package engine

import (
	"log"
	"math"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/cache"
	sUtils "github.com/ffarham/personal-website/internal/search/utils"
)

const threhsold = 0.5

// map of docID and the similarity score of the query with the doc
type SemanticSearchResult map[models.DocID]float32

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

func (ss *SemanticSearch) Search(query string) SemanticSearchResult {
	if query == "" {
		log.Printf("attempted to perform semantic search with an empty query")
		return SemanticSearchResult{}
	}
	if len(ss.documentEmbeddingCache) == 0 {
		log.Printf("attempted to perform semantic search with an empty document embedding cache")
		return SemanticSearchResult{}
	}

	output := SemanticSearchResult{}

	queryEmb, err := clients.GetTextEmbedding(query)
	if err != nil {
		log.Printf("failed to get embedding for query %v: %v", query, err)
		return output
	}

	mostSimilarDocID, highestSimilarityScore := models.DocID(0), float32(math.Inf(-1))
	for docID, docEmb := range ss.documentEmbeddingCache {
		similarityScore := sUtils.CosineSimilarity(queryEmb, docEmb)

		if similarityScore >= ss.threshold {
			output[docID] = similarityScore
		}

		if similarityScore > highestSimilarityScore {
			mostSimilarDocID, highestSimilarityScore = docID, similarityScore
		}
	}

	if len(output) == 0 {
		log.Printf(
			"not enough search results produced for query `%v`, adding most similar document %d "+
				"to output with similarity score %f",
			query, mostSimilarDocID, highestSimilarityScore,
		)
		output[mostSimilarDocID] = highestSimilarityScore
	}

	return output
}
