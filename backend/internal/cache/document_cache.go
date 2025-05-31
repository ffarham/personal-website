package cache

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
)

// DocumentCache maps document IDs to a pointer to the corresponding document.
type DocumentCache map[uint8]*models.Document

// InitialiseCache initializes the DocumentCache.
func (dc *DocumentCache) InitialiseCache(collection models.Collection) {
	if len(collection) == 0 {
		return
	}

	for _, doc := range collection {
		if _, exists := (*dc)[doc.ID]; exists {
			log.Panicf("document with ID %d already exists in the cache", doc.ID)
		}
		(*dc)[doc.ID] = &doc
	}
}
