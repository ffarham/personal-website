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
				Text: "Delivered Python-based AWS Lambdas.",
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
	doc1Terms := []sModels.Term{
		"heading1", "heading2", "heading3",
		"this", "is", "the", "paragraph", "context",
		"delivered", "python", "based", "aws", "lambdas",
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
				DocID: 1,
				Terms: doc1Terms,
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

	if len(a.Terms) != len(b.Terms) {
		return false
	}

	for i := range a.Terms {
		if a.Terms[i] != b.Terms[i] {
			return false
		}
	}
	return true
}
