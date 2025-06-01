package indexes

import (
	"testing"

	"github.com/ffarham/personal-website/internal/models"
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
				DocID: 0,
				Terms: []sModels.Term{},
			},
			expectedPositionalIndex: PositionalIndex{},
		},
		{
			testName: "single term",
			parsedDocument: sModels.ParsedDocument{
				DocID: 0,
				Terms: []sModels.Term{"test"},
			},
			expectedPositionalIndex: PositionalIndex{
				"test": []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{0},
					},
				},
			},
		},
		{
			testName: "multiple terms",
			parsedDocument: sModels.ParsedDocument{
				DocID: 0,
				Terms: []sModels.Term{
					"hello", "world", "hello",
				},
			},
			expectedPositionalIndex: PositionalIndex{
				"hello": []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{0, 2},
					},
				},
				"world": []PositionalIndexPosting{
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
			positionalIndex.Add(&test.parsedDocument)
			if !arePositionalIndexesEqual(positionalIndex, test.expectedPositionalIndex) {
				t.Errorf(
					"expected positional index to be %v, got %v",
					test.expectedPositionalIndex, positionalIndex,
				)
			}
		})
	}
}

func TestInitialiseIndex(t *testing.T) {
	tests := []struct {
		testName         string
		parsedCollection sModels.ParsedCollection
		expectedIndex    PositionalIndex
	}{
		{
			testName:         "empty parsed collection",
			parsedCollection: sModels.ParsedCollection{},
			expectedIndex:    PositionalIndex{},
		},
		{
			testName: "non empty parsed collection",
			parsedCollection: sModels.ParsedCollection{
				&sModels.ParsedDocument{
					DocID: 0,
					Terms: []sModels.Term{
						"hello", "world",
					},
				},
				&sModels.ParsedDocument{
					DocID: 1,
					Terms: []sModels.Term{
						"new", "world",
					},
				},
			},
			expectedIndex: PositionalIndex{
				"hello": []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{0},
					},
				},
				"world": []PositionalIndexPosting{
					{
						DocID:     0,
						Positions: []Position{1},
					},
					{
						DocID:     1,
						Positions: []Position{1},
					},
				},
				"new": []PositionalIndexPosting{
					{
						DocID:     1,
						Positions: []Position{0},
					},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			positionalIndex := NewPositionalIndex()
			positionalIndex.InitialiseIndex(test.parsedCollection)
			if !arePositionalIndexesEqual(positionalIndex, test.expectedIndex) {
				t.Errorf(
					"expected positional index to be %v, got %v",
					test.expectedIndex, positionalIndex,
				)
			}
		})
	}
}

func TestGetTermFrequency(t *testing.T) {

	positionalIndex := PositionalIndex{
		"hello": []PositionalIndexPosting{
			{
				0,
				[]Position{1, 3, 5, 7},
			},
		},
	}

	tests := []struct {
		testName   string
		term       sModels.Term
		docID      models.DocID
		expectedTF int
	}{
		{
			testName:   "term not in positional index",
			term:       "EMPTY",
			docID:      0,
			expectedTF: 0,
		},
		{
			testName:   "term in positional index",
			term:       "hello",
			docID:      0,
			expectedTF: 4,
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			actualTF := positionalIndex.GetTermFrequency(test.term, test.docID)
			if actualTF != test.expectedTF {
				t.Errorf("expecting tf to be %d, but got %d", test.expectedTF, actualTF)
			}

		})
	}
}

func TestGetDocumentFrequency(t *testing.T) {

	positionalIndex := PositionalIndex{
		"hello": []PositionalIndexPosting{
			{
				0,
				[]Position{0},
			},
			{
				1,
				[]Position{0},
			},
		},
	}

	tests := []struct {
		testName   string
		term       sModels.Term
		docID      models.DocID
		expectedTF int
	}{
		{
			testName:   "term not in positional index",
			term:       "EMPTY",
			docID:      0,
			expectedTF: 0,
		},
		{
			testName:   "term in positional index",
			term:       "hello",
			docID:      0,
			expectedTF: 2,
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			actualTF := positionalIndex.GetDocumentFrequency(test.term)
			if actualTF != test.expectedTF {
				t.Errorf("expecting tf to be %d, but got %d", test.expectedTF, actualTF)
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
