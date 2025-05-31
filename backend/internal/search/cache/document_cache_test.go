package cache

import (
	"testing"

	"github.com/ffarham/personal-website/internal/models"
)

func TestInitialiseDocumentCache(t *testing.T) {
	dc := make(DocumentCache)

	documents := []models.Document{
		{DocID: 0, Compound: models.Compound{}},
		{DocID: 1, Compound: models.Compound{}},
	}

	dc.InitialiseCache(documents)

	if len(dc) != 2 {
		t.Errorf("Expected cache size to be 2, got %d", len(dc))
	}

	if _, exists := dc[0]; !exists {
		t.Errorf("Document with ID 0 should exist in the cache")
	}

	if _, exists := dc[1]; !exists {
		t.Errorf("Document with ID 1 should exist in the cache")
	}
}
