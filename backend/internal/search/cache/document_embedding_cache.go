package cache

import (
	"log"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/models"
)

// DocumentEmbeddingCache maps document IDs to the embeddings of the corresponding document.
type DocumentEmbeddingCache map[models.DocID][]float32

// InitialiseCache initializes the DocumentEmbeddingCache.
func (dec *DocumentEmbeddingCache) InitialiseCache(collection models.Collection) {
	if len(collection) == 0 {
		return
	}

	for _, doc := range collection {
		if _, exists := (*dec)[doc.DocID]; exists {
			log.Panicf("document with ID %d already exists in the cache", doc.DocID)
		}

		docText := doc.GetTextRepresentation()

		emb, err := clients.GetTextEmbedding(docText)
		if err != nil {
			log.Panicf("failed to get the embedding for the document with ID %d: %v", doc.DocID, err)
		}

		(*dec)[doc.DocID] = emb
	}

}
