package indexes

import (
	"testing"

	sModels "github.com/ffarham/personal-website/internal/search/models"
)

func TestPositionalIndexAdd(t *testing.T) {
	tests := []struct {
		testName                string
		parsedDocument          sModels.ParsedDocument
		expectedPositionalIndex PositionalIndex
	}{
		{
			testName: "empty parsed document",
			parsedDocument: sModels.ParsedDocument{
				DocID:  0,
				Tokens: []sModels.Token{},
			},
			expectedPositionalIndex: PositionalIndex{},
		},
		{
			testName: "single token",
			parsedDocument: sModels.ParsedDocument{
				DocID:  0,
				Tokens: []sModels.Token{"test"},
			},
			expectedPositionalIndex: PositionalIndex{
				sModels.Token("test"): []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{0},
					},
				},
			},
		},
		{
			testName: "multiple tokens",
			parsedDocument: sModels.ParsedDocument{
				DocID: 0,
				Tokens: []sModels.Token{
					"hello", "world", "hello",
				},
			},
			expectedPositionalIndex: PositionalIndex{
				sModels.Token("hello"): []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{0, 2},
					},
				},
				sModels.Token("world"): []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{1},
					},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			positionalIndex := NewPositionalIndex()
			positionalIndex.Add(test.parsedDocument)
			if !arePositionalIndexesEqual(positionalIndex, test.expectedPositionalIndex) {
				t.Errorf(
					"expected positional index to be %v, got %v",
					test.expectedPositionalIndex, positionalIndex,
				)
			}
		})
	}
}

func arePositionalIndexesEqual(a, b PositionalIndex) bool {
	if len(a) != len(b) {
		return false
	}

	for term1, postingsList1 := range a {
		postingsList2, ok := b[term1]
		if !ok {
			return false
		}

		if len(postingsList1) != len(postingsList2) {
			return false
		}

		for i := range postingsList1 {
			if postingsList1[i].DocID != postingsList2[i].DocID {
				return false
			}
			if len(postingsList1[i].Positions) != len(postingsList2[i].Positions) {
				return false
			}
			for j := range postingsList1[i].Positions {
				if postingsList1[i].Positions[j] != postingsList2[i].Positions[j] {
					return false
				}
			}
		}
	}
	return true
}
