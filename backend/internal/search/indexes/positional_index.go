package indexes

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

type PositionalIndexPosting struct {
	models.DocID
	Positions []Position
}

type PositionalIndex map[sModels.Term][]PositionalIndexPosting

func NewPositionalIndex() PositionalIndex {
	return make(PositionalIndex)
}

func (pi *PositionalIndex) Add(parsedDoc *sModels.ParsedDocument) {
	if doesUniquePositionPropertyBreak(len(parsedDoc.Terms)) {
		log.Panicf(
			"unqiue position property breaks when constructing the positional index for doc %d",
			parsedDoc.DocID,
		)
	}

	tracker := make(map[sModels.Term][]Position)

	for index, term := range parsedDoc.Terms {
		if _, ok := tracker[term]; !ok {
			tracker[term] = make([]Position, 0)
		}
		tracker[term] = append(tracker[term], Position(index))
	}

	for term, positions := range tracker {
		newPosting := PositionalIndexPosting{
			DocID:     parsedDoc.DocID,
			Positions: positions,
		}

		if _, ok := (*pi)[term]; !ok {
			(*pi)[term] = make([]PositionalIndexPosting, 0)
		}
		(*pi)[term] = append((*pi)[term], newPosting)
	}
}

func (pi *PositionalIndex) InitialiseIndex(parsedCollection sModels.ParsedCollection) {
	if len(parsedCollection) == 0 {
		log.Printf("attempted to initialise positional index with an empty parsed collection")
		return
	}

	for _, parsedDoc := range parsedCollection {
		pi.Add(parsedDoc)
	}
}

func (pi *PositionalIndex) GetTermFrequency(term sModels.Term, docID models.DocID) int {
	postingsList, ok := (*pi)[term]
	if !ok {
		log.Printf("term %s does not exists in positional index", term)
		return 0
	}

	for _, posting := range postingsList {
		if posting.DocID == docID {
			return len(posting.Positions)
		}
	}

	log.Printf("term %s does not exists in document %d", term, docID)
	return 0
}

func (pi *PositionalIndex) GetDocumentFrequency(term sModels.Term) int {
	postingsList, ok := (*pi)[term]
	if !ok {
		log.Printf("term %s does not exists in positional index", term)
		return 0
	}
	return len(postingsList)
}
