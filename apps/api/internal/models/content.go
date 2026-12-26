package models

import (
	"encoding/json"
	"log"

	"github.com/ffarham/personal-website/resources"
)

const (
	RESOURCE_DIR         = "content/"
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
	Context    string      `json:"context"`
	Paragraphs []Paragraph `json:"paragraphs"`
}

func (a *Atom) GetTextRepresentation() string {
	text := ""

	if a.Heading.Text != "" {
		text += a.Heading.Text + "\n"
	}
	if a.Context != "" {
		text += a.Context + "\n"
	}

	for index, paragraph := range a.Paragraphs {
		text += paragraph.GetTextRepresentation()
		if index != len(a.Paragraphs)-1 {
			text += "\n"
		}
	}
	return text
}

func (a *Atom) ParseToDocument() (atoms []Atom) {
	if len(a.Paragraphs) == 0 {
		atoms = append(atoms, Atom{
			Heading: a.Heading,
			Context: a.Context,
		})
		return
	}

	for _, paragraph := range a.Paragraphs {
		atoms = append(atoms, Atom{
			Heading:    a.Heading,
			Paragraphs: []Paragraph{paragraph},
		})
	}
	return
}

type Molecule struct {
	Heading    Text   `json:"heading"`
	Subheading Text   `json:"subheading"`
	Context    string `json:"context"`
	Atoms      []Atom `json:"atoms"`
}

func (m *Molecule) GetTextRepresentation() string {
	text := ""

	if m.Heading.Text != "" {
		text += m.Heading.Text + "\n"
	}
	if m.Subheading.Text != "" {
		text += m.Subheading.Text + "\n"
	}
	if m.Context != "" {
		text += m.Context + "\n"
	}

	for index, atom := range m.Atoms {
		text += atom.GetTextRepresentation()
		if index != len(m.Atoms)-1 {
			text += "\n"
		}
	}
	return text
}

func (m *Molecule) ParseToDocument() (molecules []Molecule) {
	if len(m.Atoms) == 0 {
		molecules = append(molecules, Molecule{
			Heading:    m.Heading,
			Subheading: m.Subheading,
			Context:    m.Context,
		})
		return
	}

	for _, atom := range m.Atoms {
		for _, parsedAtom := range atom.ParseToDocument() {
			molecules = append(molecules, Molecule{
				Heading:    m.Heading,
				Subheading: m.Subheading,
				Context:    m.Context,
				Atoms:      []Atom{parsedAtom},
			})
		}
	}
	return
}

type Compound struct {
	Heading    Text       `json:"heading"`
	Subheading Text       `json:"subheading"`
	Molecules  []Molecule `json:"molecules"`
}

func (c *Compound) GetTextRepresentation() (text string) {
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
	return
}

func (c *Compound) ParseToDocument() (documents []Compound) {
	if len(c.Molecules) == 0 {
		documents = append(documents, Compound{
			Heading:    c.Heading,
			Subheading: c.Subheading,
		})
		return
	}

	for _, molecule := range c.Molecules {
		for _, parsedMolecule := range molecule.ParseToDocument() {
			documents = append(documents, Compound{
				Heading:    c.Heading,
				Subheading: c.Subheading,
				Molecules:  []Molecule{parsedMolecule},
			})
		}
	}
	return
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
		EducationContentGetter{},
	}
}

type ExperienceContentGetter struct{}

func (cg ExperienceContentGetter) GetContent() Content {
	return getContent(EXPERIENCE_FILE_NAME)
}

type EducationContentGetter struct{}

func (cg EducationContentGetter) GetContent() Content {
	return getContent(EDUCATION_FILE_NAME)
}

// getContent reads a JSON file and unmarshals its content into a Content struct.
func getContent(filename string) Content {
	bytes, err := resources.Content.ReadFile(RESOURCE_DIR + filename)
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
