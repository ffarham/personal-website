package models

import (
	"log"
	"math"
)

// Document represents a document that can be searched by the search engine.
// The compound of the document only contains a sinple paragraph, thus molecules and
// atoms are of length 1.
type Document struct {
	ID uint8
	Compound
}

func (d *Document) GetTextRepresentation() string {
	return d.Compound.GetTextRepresentation()
}

type Collection []Document

// AddDocuments adds a slice of Documents to the Collection.
func (c *Collection) AddDocuments(documents []Document) {
	if len(documents) == 0 {
		return
	}
	*c = append(*c, documents...)
}

// GetCollection creates a collection from all content files.
func InitialiseCollection(contentGetters []ContentGetter) Collection {
	uniqueDocId := uint8(0)
	collection := Collection{}

	for _, contentGetter := range contentGetters {
		content := contentGetter.GetContent()
		documents := content.ParseToDocument(uniqueDocId)

		if doesUniqueDocIdPropertyBreak(uniqueDocId, len(documents)) {
			log.Panicf(
				"current unique id is %d and the length of content %d breaks the "+
					"unique id property of the documents",
				uniqueDocId, len(content),
			)
		}

		collection.AddDocuments(documents)
		uniqueDocId += uint8(len(documents))
	}
	return collection
}

// doesUniqueDocIdPropertyBreak checks if the unique document ID property is broken
// by adding a n new documents to the collection.
func doesUniqueDocIdPropertyBreak(uniqueId uint8, n int) bool {
	maxDocId := int(math.MaxUint8)
	return int(uniqueId)+n > int(maxDocId)
}
