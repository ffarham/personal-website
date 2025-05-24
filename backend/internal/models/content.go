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

type Atom struct {
	Heading    Text        `json:"heading"`
	Paragraphs []Paragraph `json:"paragraphs"`
}

type Molecule struct {
	Heading    Text   `json:"heading"`
	Subheading Text   `json:"subheading"`
	Atoms      []Atom `json:"atoms"`
}

type Compound struct {
	Heading    Text       `json:"heading"`
	Subheading Text       `json:"subheading"`
	Molecules  []Molecule `json:"molecules"`
}

type Content []Compound

// GetExperienceContent reads the experience content file and returns its content
// as a Content struct.
func GetExperienceContent() Content {
	return getContent(EXPERIENCE_FILE_NAME)
}

// GetProjectContent reads the project content file and returns its content
// as a Content struct.
func GetProjectContent() Content {
	return getContent(PROJECT_FILE_NAME)
}

// GetEducationContent reads the education content file and returns its content
// as a Content struct.
func GetEducationContent() Content {
	return getContent(EDUCATION_FILE_NAME)
}

// getContent reads a JSON file and unmarshals its content into a Content struct.
func getContent(filename string) Content {
	bytes, err := os.ReadFile(RESOURCE_DIR + filename)
	if err != nil {
		log.Fatalf("error reading %s: %v", filename, err)
	}

	var content Content
	err = json.Unmarshal(bytes, &content)
	if err != nil {
		log.Fatalf("error unmarshalling the contents of %s: %v", filename, err)
	}

	log.Printf("successfully parsed %s", filename)
	return content
}
