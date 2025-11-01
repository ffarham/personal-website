package parser

import (
	"log"
	"regexp"
	"strings"

	"github.com/ffarham/personal-website/internal/models"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

var stopWords = map[sModels.Token]bool{
	"farham": true, "where": true, "the": true, "and": true,
	"to": true, "of": true, "a": true, "in": true,
	"for": true, "is": true, "on": true, "with": true,
	"this": true, "that": true, "it": true, "as": true,
	"by": true, "at": true, "an": true, "be": true,
	"are": true, "was": true, "were": true, "not": true,
	"from": true, "or": true, "but": true, "all": true,
	"any": true, "if": true, "so": true, "can": true,
	"do": true, "has": true, "have": true, "had": true,
	"used": true, "more": true, "than": true, "about": true,
	"like": true, "just": true, "such": true, "no": true,
	"yes": true, "my": true, "your": true, "his": true,
	"which": true, "who": true, "what": true, "when": true,
	"whereas": true, "there": true, "here": true,
}

type Parser struct {
	tokeniser regexp.Regexp
	stopWords map[sModels.Token]bool
}

func NewParser() *Parser {
	return &Parser{
		tokeniser: *regexp.MustCompile(`\s+`), // whitespace + linebreaks
		stopWords: stopWords,
	}
}

func (p *Parser) ParseQuery(query sModels.Query) sModels.ParsedQuery {
	terms := p.Tokenise(string(query))
	return terms
}

func (p *Parser) ParseDocument(document models.Document) *sModels.ParsedDocument {
	text := document.GetTextRepresentation()
	if text == "" {
		log.Printf("doc %d has an empty text representation", document.DocID)
		return nil
	}

	text = strings.ToLower(text)
	terms := p.Tokenise(text)

	return &sModels.ParsedDocument{
		DocID: document.DocID,
		Terms: terms,
	}
}

func (p *Parser) Tokenise(text string) []sModels.Term {
	if len(text) == 0 {
		return []sModels.Term{}
	}

	terms := []sModels.Term{}

	pattern := regexp.MustCompile(`[a-zA-Z0-9]+`)
	words := p.tokeniser.Split(text, -1)
	for _, word := range words {

		// seperate out hyphenated words
		word = strings.Replace(word, "-", " ", -1)
		hyphenatedWordArr := pattern.FindAllString(word, -1)

		for _, word := range hyphenatedWordArr {
			wordArr := pattern.FindAllString(word, -1)
			token := sModels.Token(strings.Join(wordArr, ""))
			if p.isStopWord(token) {
				continue
			}
			term := token.Normalise()
			terms = append(terms, term)
		}
	}

	return terms
}

func (p *Parser) isStopWord(token sModels.Token) bool {
	_, ok := p.stopWords[token]
	return ok
}
