package models

import (
	"encoding/json"
	"log"
	"os"
)

const (
	RESOURCE_DIR         = "resources/content/"
	EXPERIENCE_FILE_NAME = "experience.json"
	PROJECT_FILE_NAME    = "project.json"
	EDUCATION_FILE_NAME  = "education.json"
)

type Text struct {
	Text string `json:"text"`
	Link string `json:"link"`
}

type Paragraph struct {
	Context string `json:"context"`
	Content []Text `json:"content"`
}

// GetTextRepresentation returns the text representation of the Paragraph.
func (p *Paragraph) GetTextRepresentation() string {
	var text string

	if p.Context != "" {
		text += p.Context + "\n"
	}
	for _, content := range p.Content {
		text += content.Text
	}
	return text
}

type Atom struct {
	Heading    Text        `json:"heading"`
	Paragraphs []Paragraph `json:"paragraphs"`
}

// GetTextRepresentation returns the text representation of the Atom.
func (a *Atom) GetTextRepresentation() string {
	text := ""

	if a.Heading.Text != "" {
		text += a.Heading.Text + "\n"
	}

	for index, paragraph := range a.Paragraphs {
		text += paragraph.GetTextRepresentation()
		if index != len(a.Paragraphs)-1 {
			text += "\n"
		}
	}
	return text
}

// ParseToDocument converts an Atom into a slice of Atoms, each containing a single paragraph
// from the original Atom.
func (a *Atom) ParseToDocument() []Atom {
	var atoms []Atom
	for _, paragraph := range a.Paragraphs {
		atoms = append(atoms, Atom{
			Heading:    a.Heading,
			Paragraphs: []Paragraph{paragraph},
		})
	}
	return atoms
}

type Molecule struct {
	Heading    Text   `json:"heading"`
	Subheading Text   `json:"subheading"`
	Atoms      []Atom `json:"atoms"`
}

// GetTextRepresentation returns the text representation of the Molecule.
func (m *Molecule) GetTextRepresentation() string {
	text := ""

	if m.Heading.Text != "" {
		text += m.Heading.Text + "\n"
	}
	if m.Subheading.Text != "" {
		text += m.Subheading.Text + "\n"
	}

	for index, atom := range m.Atoms {
		text += atom.GetTextRepresentation()
		if index != len(m.Atoms)-1 {
			text += "\n"
		}
	}
	return text
}

// ParseToDocument converts a Molecule into a slice of Molecules, each containing a single atom
// from the original Molecule.
func (m *Molecule) ParseToDocument() []Molecule {
	var molecules []Molecule
	for _, atom := range m.Atoms {
		for _, parsedAtom := range atom.ParseToDocument() {
			molecules = append(molecules, Molecule{
				Heading:    m.Heading,
				Subheading: m.Subheading,
				Atoms:      []Atom{parsedAtom},
			})
		}
	}
	return molecules
}

type Compound struct {
	Heading    Text       `json:"heading"`
	Subheading Text       `json:"subheading"`
	Molecules  []Molecule `json:"molecules"`
}

func (c *Compound) GetTextRepresentation() string {
	text := ""

	if c.Heading.Text != "" {
		text += c.Heading.Text + "\n"
	}
	if c.Subheading.Text != "" {
		text += c.Subheading.Text + "\n"
	}

	for index, molecule := range c.Molecules {
		text += molecule.GetTextRepresentation()
		if index != len(c.Molecules)-1 {
			text += "\n"
		}
	}
	return text
}

// ParseToDocument converts a Compound into a slice of Compounds, each containing a single molecule
// from the original Compound.
func (c *Compound) ParseToDocument() []Compound {
	var documents []Compound
	for _, molecule := range c.Molecules {
		for _, parsedMolecule := range molecule.ParseToDocument() {
			documents = append(documents, Compound{
				Heading:    c.Heading,
				Subheading: c.Subheading,
				Molecules:  []Molecule{parsedMolecule},
			})
		}
	}
	return documents
}

type Content []Compound

// ParseToDocument converts the Content into a slice of Documents.
// It starts assigning unique IDs to each document based on
// the provided startId.
func (c *Content) ParseToDocument(startDocId DocID) []Document {
	currDocId := startDocId
	var documents []Document
	for _, compound := range *c {
		for _, parsedCompound := range compound.ParseToDocument() {
			documents = append(documents, Document{
				DocID:    currDocId,
				Compound: parsedCompound,
			})
			currDocId++
		}
	}
	return documents
}

type ContentGetter interface {
	GetContent() Content
}

func GetAllContentGetters() []ContentGetter {
	return []ContentGetter{
		ExperienceContentGetter{},
		ProjectContentGetter{},
		EducationContentGetter{},
	}
}

// ExperienceContent is responsible for the experience content file.
type ExperienceContentGetter struct{}

func (cg ExperienceContentGetter) GetContent() Content {
	return getContent(EXPERIENCE_FILE_NAME)
}

// ProjectContent is responsible for the project content file.
type ProjectContentGetter struct{}

func (cg ProjectContentGetter) GetContent() Content {
	return getContent(PROJECT_FILE_NAME)
}

// GetEducationContent is responsible for the education content file.
type EducationContentGetter struct{}

func (cg EducationContentGetter) GetContent() Content {
	return getContent(EDUCATION_FILE_NAME)
}

// getContent reads a JSON file and unmarshals its content into a Content struct.
func getContent(filename string) Content {
	bytes, err := os.ReadFile(RESOURCE_DIR + filename)
	if err != nil {
		log.Panicf("error reading %s: %v", filename, err)
	}

	var content Content
	err = json.Unmarshal(bytes, &content)
	if err != nil {
		log.Panicf("error unmarshalling the contents of %s: %v", filename, err)
	}

	log.Printf("successfully parsed %s", filename)
	return content
}
