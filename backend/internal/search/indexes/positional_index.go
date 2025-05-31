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

type PositionalIndex map[sModels.Token][]PositionalIndexPosting

func NewPositionalIndex() PositionalIndex {
	return make(PositionalIndex)
}

// method to add a parsed document to the positional index.
func (pi *PositionalIndex) Add(parsedDoc sModels.ParsedDocument) {
	if doesUniquePositionPropertyBreak(len(parsedDoc.Tokens)) {
		log.Panicf(
			"unqiue position property breaks when constructing the positional index for doc %d",
			parsedDoc.DocID,
		)
	}

	tracker := make(map[sModels.Token][]Position)

	for index, token := range parsedDoc.Tokens {
		if _, ok := tracker[token]; !ok {
			tracker[token] = make([]Position, 0)
		}
		tracker[token] = append(tracker[token], Position(index))
	}

	for token, positions := range tracker {
		newPosting := PositionalIndexPosting{
			DocID:     parsedDoc.DocID,
			Positions: positions,
		}

		if _, ok := (*pi)[token]; !ok {
			(*pi)[token] = make([]PositionalIndexPosting, 0)
		}
		(*pi)[token] = append((*pi)[token], newPosting)
	}
}
