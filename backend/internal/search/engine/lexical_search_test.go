package engine

import (
	"testing"

	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/indexes"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

func TestLexicalSearch(t *testing.T) {
	tests := []struct {
		testName       string
		terms          []sModels.Term
		LexicalSearch  LexicalSearch
		expectedResult LexicalSearchResult
	}{
		{
			"empty slice of terms",
			[]sModels.Term{},
			LexicalSearch{},
			LexicalSearchResult{},
		},
		{
			"missing term - empty positional index",
			[]sModels.Term{"EMPTY"},
			LexicalSearch{},
			LexicalSearchResult{},
		},
		{
			"missing term - nonempty positional index",
			[]sModels.Term{"EMPTY"},
			LexicalSearch{
				indexes.PositionalIndex{
					"hello": []indexes.PositionalIndexPosting{
						{
							DocID: 0,
							Positions: []indexes.Position{
								0,
							},
						},
					},
				},
			},
			LexicalSearchResult{},
		},
		{
			"single term",
			[]sModels.Term{"hello"},
			LexicalSearch{
				indexes.PositionalIndex{
					"hello": []indexes.PositionalIndexPosting{
						{
							DocID: 0,
							Positions: []indexes.Position{
								0,
							},
						},
					},
				},
			},
			map[models.DocID]map[sModels.Term][]indexes.Position{
				0: {
					"hello": {
						0,
					},
				},
			},
		},
		{
			"multiple terms",
			[]sModels.Term{"hello", "world"},
			LexicalSearch{
				indexes.PositionalIndex{
					"hello": []indexes.PositionalIndexPosting{
						{
							DocID: 0,
							Positions: []indexes.Position{
								0,
							},
						},
						{
							DocID: 1,
							Positions: []indexes.Position{
								1,
							},
						},
					},
					"world": []indexes.PositionalIndexPosting{
						{
							DocID: 0,
							Positions: []indexes.Position{
								1,
							},
						},
						{
							DocID: 1,
							Positions: []indexes.Position{
								0,
							},
						},
					},
				},
			},
			map[models.DocID]map[sModels.Term][]indexes.Position{
				0: {
					"hello": {
						0,
					},
					"world": {
						1,
					},
				},
				1: {
					"world": {
						0,
					},
					"hello": {
						1,
					},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			actualResult := test.LexicalSearch.Search(test.terms)
			if !areLexicalSearchResultsEqual(actualResult, test.expectedResult) {
				t.Errorf(
					"expected lexical search result to be %v, got %v",
					test.expectedResult, actualResult,
				)
			}
		})
	}
}

func areLexicalSearchResultsEqual(a, b LexicalSearchResult) bool {
	if len(a) != len(b) {
		return false
	}

	for docID1, termPosMap1 := range a {
		termPosMap2, ok := b[docID1]
		if !ok {
			return false
		}

		if len(termPosMap1) != len(termPosMap2) {
			return false
		}

		for term1, positions1 := range termPosMap1 {
			positions2, ok := termPosMap2[term1]
			if !ok {
				return false
			}

			if len(positions1) != len(positions2) {
				return false
			}

			for i := range positions1 {
				if positions1[i] != positions2[i] {
					return false
				}
			}
		}
	}
	return true
}
