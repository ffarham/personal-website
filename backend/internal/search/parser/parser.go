package parser

import (
	"log"
	"regexp"
	"strings"

	"github.com/ffarham/personal-website/internal/models"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

var stopWords = map[string]bool{
	"farham": true,
}

type Parser struct {
	tokeniser regexp.Regexp
	stopWords map[string]bool
}

func NewParser() *Parser {
	return &Parser{
		tokeniser: *regexp.MustCompile(`\s+`), // whitespace + linebreaks
		stopWords: stopWords,
	}
}

// method to parse the models.Document.
func (p *Parser) ParseDocument(document models.Document) *sModels.ParsedDocument {
	text := document.GetTextRepresentation()
	if text == "" {
		log.Printf("doc %d has an empty text representation", document.ID)
		return nil
	}

	tokens := p.Tokenise(text)
	tokens = p.RemoveStopWords(tokens)

	return &sModels.ParsedDocument{
		ID:     document.ID,
		Tokens: tokens,
	}
}

// method to tokenise the given string.
func (p *Parser) Tokenise(text string) []string {
	if len(text) == 0 {
		return []string{}
	}

	tokens := []string{}

	pattern := regexp.MustCompile(`[a-zA-Z0-9]+`)
	words := p.tokeniser.Split(text, -1)
	for _, word := range words {

		wordArr := pattern.FindAllString(word, -1)
		token := strings.Join(wordArr, "")

		token = p.Normalise(token)
		tokens = append(tokens, word)
	}

	return tokens
}

// method to normalise the given token.
// TODO: stemming
func (p *Parser) Normalise(token string) string {
	token = strings.ToLower(token)
	return token
}

// method to remove stop words from the lsit of tokens.
func (p *Parser) RemoveStopWords(tokens []string) []string {
	filteredTokens := []string{}
	for _, token := range tokens {
		if !p.stopWords[token] {
			filteredTokens = append(filteredTokens, token)
		}
	}
	return filteredTokens
}
