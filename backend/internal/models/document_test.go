package models

import (
	"testing"
)

func TestAddDocuments(t *testing.T) {
	collection := Collection{
		&Document{ID: 1, Compound: &Compound{Heading: Text{"Document 1", ""}}},
	}

	doc1 := &Document{ID: 2, Compound: &Compound{Heading: Text{"Document 2", ""}}}
	doc2 := &Document{ID: 3, Compound: &Compound{Heading: Text{"Document 3", ""}}}

	collection.AddDocuments([]*Document{doc1, doc2})

	if len(collection) != 3 {
		t.Errorf("Expected collection length to be 2, got %d", len(collection))
	}

	if collection[0].ID != 1 || collection[1].ID != 2 || collection[2].ID != 3 {
		t.Errorf("Expected IDs to be 1 and 2, got %d and %d", collection[0].ID, collection[1].ID)
	}
}

type MockContentGetter struct{}

func (m MockContentGetter) GetContent() Content {
	paragraphs := []Paragraph{
		{Content: []Text{{"Mock Paragraph 1", ""}}},
		{Content: []Text{{"Mock Paragraph 2", ""}}},
		{Content: []Text{{"Mock Paragraph 3", ""}}},
	}
	atoms := []Atom{
		{
			Heading:    Text{"Mock Atom Heading", ""},
			Paragraphs: paragraphs,
		},
	}
	molecules := []Molecule{
		{
			Heading: Text{"Mock Molecule Heading", ""},
			Atoms:   atoms,
		},
	}

	content := Content{}
	for i := 0; i < 50; i++ {
		content = append(content, Compound{
			Heading:   Text{"Mock Heading", ""},
			Molecules: molecules,
		})
	}
	return content
}

func TestInitialiseCollection(t *testing.T) {

	mockContentGetter := MockContentGetter{}

	collection := InitialiseCollection([]ContentGetter{mockContentGetter})

	if len(collection) == 0 {
		t.Error("expected collection to have documents, got empty collection")
	}

	for index, doc := range collection {
		if doc == nil {
			t.Errorf("expected document at index %d to not be nil", index)
			break
		}

		if int(doc.ID) != index {
			t.Error("expected document ID to match index, got", doc.ID, "at index", index)
			break
		}

		if doc.Compound == nil {
			t.Errorf("expected compound in the document at index %d to not be nil", index)
			break
		}

		if len(doc.Compound.Molecules) != 1 {
			t.Errorf(
				"Expected document to have just one molecule, got %d molecules",
				len(doc.Compound.Molecules),
			)
			break
		}

		if len(doc.Compound.Molecules[0].Atoms) != 1 {
			t.Errorf(
				"Expected molecule to have just one atom, got %d atoms",
				len(doc.Compound.Molecules[0].Atoms),
			)
			break
		}

		if len(doc.Compound.Molecules[0].Atoms[0].Paragraphs) != 1 {
			t.Errorf(
				"Expected atom to have just one paragraph, got %d paragraphs",
				len(doc.Compound.Molecules[0].Atoms[0].Paragraphs),
			)
			break
		}
	}
}

func TestUniqueDocIdProperty(t *testing.T) {
	mockContentGetter := MockContentGetter{}

	defer func() {
		recover()
	}()
	InitialiseCollection([]ContentGetter{mockContentGetter, mockContentGetter})

	t.Error("expected unique document ID property to break, but it did not")
}
