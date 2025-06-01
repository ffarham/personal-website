package cache

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
)

// DocumentCache maps document IDs to a pointer to the corresponding document.
type DocumentCache map[models.DocID]*models.Document

// NewCache creates a new empty cache.
func NewDocumentCache() DocumentCache {
	return make(DocumentCache)
}

// InitialiseCache initializes the DocumentCache.
func (dc *DocumentCache) InitialiseCache(collection models.Collection) {
	if len(collection) == 0 {
		log.Printf("attempting to initialise document cache but the given collection is empty")
		return
	}

	for _, doc := range collection {
		if _, exists := (*dc)[doc.DocID]; exists {
			log.Panicf("document with ID %d already exists in the cache", doc.DocID)
		}
		(*dc)[doc.DocID] = &doc
	}
}
