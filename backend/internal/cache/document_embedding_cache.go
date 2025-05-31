package cache

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
)

// DocumentEmbeddingCache maps document IDs to the embeddings of the corresponding document.
type DocumentEmbeddingCache map[uint8][]float32

// InitialiseCache initializes the DocumentEmbeddingCache.
func (dec *DocumentEmbeddingCache) InitialiseCache(collection models.Collection) {
	if len(collection) == 0 {
		return
	}

	for _, doc := range collection {
		if _, exists := (*dec)[doc.ID]; exists {
			log.Panicf("document with ID %d already exists in the cache", doc.ID)
		}

		// TODO: get the doc text
		docText := doc.GetTextRepresentation()
		log.Printf("Initialising embedding for document ID %d with text: %s", doc.ID, docText)

		// TODO: get the embedding for the doc text
		// TODO: cache the embedding

	}

}
