package parser

import (
	"testing"

	"github.com/ffarham/personal-website/internal/models"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

func TestParseDocument(t *testing.T) {

	paragraph := models.Paragraph{
		Context: "This is the paragraph context",
		Content: []models.Text{
			{
				Text: "This is the text",
				Link: "",
			},
		},
	}
	doc1 := models.Document{
		DocID: 1,
		Compound: models.Compound{
			Heading: models.Text{Text: "Heading1", Link: ""},
			Molecules: []models.Molecule{
				{
					Heading: models.Text{Text: "Heading2", Link: ""},
					Atoms: []models.Atom{
						{
							Heading:    models.Text{Text: "Heading3", Link: ""},
							Paragraphs: []models.Paragraph{paragraph},
						},
					},
				},
			},
		},
	}
	doc1Tokens := []sModels.Token{
		"heading1", "heading2", "heading3",
		"this", "is", "the", "paragraph", "context",
		"this", "is", "the", "text",
	}

	parser := NewParser()

	tests := []struct {
		testName string
		document models.Document
		expected *sModels.ParsedDocument
	}{
		{
			testName: "empty document",
			document: models.Document{},
			expected: nil,
		},
		{
			testName: "document",
			document: doc1,
			expected: &sModels.ParsedDocument{
				DocID:  1,
				Tokens: doc1Tokens,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			actual := parser.ParseDocument(tt.document)
			if tt.expected == nil {
				if actual != nil {
					t.Errorf("expected nil when parsing document %v", tt.document.DocID)
					return
				}
			} else {
				if !areProcessedDocumentsEqual(*actual, *tt.expected) {
					t.Errorf("expected %v, got %v", tt.expected, actual)
					return
				}
			}
		})
	}
}

func areProcessedDocumentsEqual(a, b sModels.ParsedDocument) bool {
	if a.DocID != b.DocID {
		return false
	}

	if len(a.Tokens) != len(b.Tokens) {
		return false
	}

	for i := range a.Tokens {
		if a.Tokens[i] != b.Tokens[i] {
			return false
		}
	}
	return true
}
