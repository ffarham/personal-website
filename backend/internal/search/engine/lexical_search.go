package engine

import (
	"log"

	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/indexes"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

type LexicalSearchResult map[models.DocID]map[sModels.Term][]indexes.Position

type LexicalSearch struct {
	positionalIndex indexes.PositionalIndex
}

func NewLexicalSearch(pi indexes.PositionalIndex) *LexicalSearch {
	return &LexicalSearch{
		positionalIndex: pi,
	}
}

// TODO: maybe look at intersection + query relaxation
// TODO: look at removing adjacent terms that are similar
func (ls *LexicalSearch) Search(terms []sModels.Term) LexicalSearchResult {
	if len(terms) == 0 {
		log.Printf("attempted to perform lexical search with empty list of terms")
		return LexicalSearchResult{}
	}
	if len(ls.positionalIndex) == 0 {
		log.Printf("attempted to perform lexical search with empty positional index")
		return LexicalSearchResult{}
	}

	visited := make(map[sModels.Term]bool)
	output := LexicalSearchResult{}
	for _, term := range terms {
		if _, ok := visited[term]; ok {
			continue
		}
		visited[term] = true

		postingsList, ok := ls.positionalIndex[term]
		if !ok {
			continue
		}

		for _, posting := range postingsList {
			if _, ok := output[posting.DocID]; !ok {
				output[posting.DocID] = make(map[sModels.Term][]indexes.Position)
				output[posting.DocID][term] = make([]indexes.Position, 0)
			}
			output[posting.DocID][term] = append(output[posting.DocID][term], posting.Positions...)
		}
	}
	return output
}
