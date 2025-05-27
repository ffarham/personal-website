package cache

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
)

type Cache[T any] interface {
	InitialiseCache([]T)
}

type DocumentCache map[uint8]*models.Document

func (dc *DocumentCache) InitialiseCache(documents []*models.Document) {
	if len(documents) == 0 {
		return
	}

	for _, doc := range documents {
		if _, exists := (*dc)[doc.ID]; exists {
			log.Panicf("Document with ID %d already exists in the cache", doc.ID)
		}
		(*dc)[doc.ID] = doc
	}
}
