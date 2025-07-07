package models

import (
	"log"
	"math"
)

type DocID uint8

// Document represents a document that can be searched by the search engine.
// The compound of the document only contains a sinple paragraph, thus molecules and
// atoms are of length 1.
type Document struct {
	DocID
	Compound
}

func (d *Document) GetTextRepresentation() string {
	return d.Compound.GetTextRepresentation()
}

type Collection []Document

func NewCollection() Collection {
	return Collection{}
}

func (c *Collection) AddDocuments(documents []Document) {
	if len(documents) == 0 {
		return
	}
	*c = append(*c, documents...)
}

func InitialiseCollection(contentGetters []ContentGetter) Collection {
	uniqueDocId := DocID(0)
	collection := NewCollection()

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
		uniqueDocId += DocID(len(documents))
	}
	return collection
}

func (c Collection) GetTextRepresentation() string {
	if len(c) == 0 {
		log.Printf("attempted to get text representation of an empty collection")
		return ""
	}

	text := ""
	for _, document := range c {
		text += document.GetTextRepresentation()
		text += "\n"
	}
	return text
}

// doesUniqueDocIdPropertyBreak checks if the unique document ID property is broken
// by adding a n new documents to the collection.
func doesUniqueDocIdPropertyBreak(uniqueId DocID, n int) bool {
	maxDocId := int(math.MaxUint8)
	return int(uniqueId)+n > int(maxDocId)
}
