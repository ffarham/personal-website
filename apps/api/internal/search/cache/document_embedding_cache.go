package cache

import (
	"context"
	"log"
	"time"

	"github.com/ffarham/personal-website/internal/llm"
	"github.com/ffarham/personal-website/internal/models"
)

// DocumentEmbeddingCache maps document IDs to the embeddings of the corresponding document.
type DocumentEmbeddingCache map[models.DocID][]float32

func NewDocumentEmbeddingCache() DocumentEmbeddingCache {
	return make(DocumentEmbeddingCache)
}

func (dec *DocumentEmbeddingCache) InitialiseCache(collection models.Collection) {
	if len(collection) == 0 {
		log.Printf("attempted to initialise document embedding cache with an empty collection")
		return
	}

	for _, doc := range collection {
		if _, exists := (*dec)[doc.DocID]; exists {
			log.Panicf("document with ID %d already exists in the cache", doc.DocID)
		}

		docText := doc.GetTextRepresentation()

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		emb, err := llm.Embed(ctx, docText, llm.TextTypeDocument)
		cancel()
		if err != nil {
			log.Panicf("failed to get the embedding for the document with ID %d: %v", doc.DocID, err)
		}

		(*dec)[doc.DocID] = emb
	}

}
