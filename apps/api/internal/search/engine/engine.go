package engine

import (
	"context"
	"log"
	"sort"

	"github.com/ffarham/personal-website/internal/llm"
	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/search/cache"
	"github.com/ffarham/personal-website/internal/search/indexes"
	sModels "github.com/ffarham/personal-website/internal/search/models"
	"github.com/ffarham/personal-website/internal/search/parser"
	"github.com/ffarham/personal-website/internal/search/utils"
)

type SearchResult []*models.Document

type SearchEngine struct {
	parser                 *parser.Parser
	documentCache          cache.DocumentCache
	documentEmbeddingCache cache.DocumentEmbeddingCache
	positionalIndex        indexes.PositionalIndex
	semanticSearch         *SemanticSearch
	lexicalSearch          *LexicalSearch
}

func NewSearchEngine() *SearchEngine {

	parser := parser.NewParser()

	collection := GetCollection()
	parsedCollection := parseCollection(parser, collection)

	documentCache, documentEmbeddingCache := initialiseCaches(collection)
	positionalIndex := initialiseIndexes(parsedCollection)

	semanticSearch := NewSemanticSearch(documentEmbeddingCache)
	lexicalSearch := NewLexicalSearch(positionalIndex)

	return &SearchEngine{
		parser:                 parser,
		documentCache:          documentCache,
		documentEmbeddingCache: documentEmbeddingCache,
		positionalIndex:        positionalIndex,
		semanticSearch:         semanticSearch,
		lexicalSearch:          lexicalSearch,
	}
}

func (se *SearchEngine) Search(ctx context.Context, query sModels.Query) SearchResult {

	if query == "" {
		return SearchResult{}
	}

	queryEmb, err := llm.Embed(ctx, string(query), llm.TextTypeQuery)
	if err != nil {
		log.Printf(
			"failed to get text embedding for query `%s`, skipping semantic retrieval: %v",
			query, err,
		)
	}

	lsResult, ssResult := se.retrieval(query, queryEmb)
	log.Printf(
		"user query `%s` produces\n%d lexical results\n%d semantic results",
		query, len(lsResult), len(ssResult),
	)
	docIDs := se.ranking(queryEmb, lsResult, ssResult)

	if len(docIDs) == 0 {
		log.Printf("search result is empty for query `%v`", query)
	}

	output := SearchResult{}
	for _, docID := range docIDs {
		doc, ok := se.documentCache[models.DocID(docID)]
		if !ok {
			log.Printf("failed to get docID %d from document cache", docID)
		}
		output = append(output, doc)
	}
	return output
}

func (se *SearchEngine) retrieval(
	query sModels.Query, queryEmb []float32,
) (LexicalSearchResult, SemanticSearchResult) {

	parsedQuery := se.parser.ParseQuery(query)
	lsResult := se.lexicalSearch.Search(parsedQuery)

	var ssResult SemanticSearchResult
	if queryEmb != nil {
		ssResult = se.semanticSearch.Search(queryEmb)
	}

	return lsResult, ssResult
}

func (se *SearchEngine) ranking(
	queryEmb []float32, lsResult LexicalSearchResult, ssSearch SemanticSearchResult,
) []models.DocID {

	docIDs := make([]models.DocID, 0)

	if queryEmb == nil {
		log.Printf("cannot rank the docID as the query embedding is nil, " +
			"returning docIDs as is in the lexical search result",
		)

		for docID := range lsResult {
			docIDs = append(docIDs, docID)
		}
		return docIDs
	}

	// store of relevant docIDs similarity store with the query
	similarityScoreMap := make(map[models.DocID]float32, 0)

	for docID, similarityScore := range ssSearch {
		similarityScoreMap[docID] = similarityScore
	}

	for docID := range lsResult {
		if _, ok := similarityScoreMap[docID]; !ok {
			docEmb, docEmbExists := se.documentEmbeddingCache[docID]
			if !docEmbExists {
				log.Printf("document embedding of doc %d does not exist in the cache", docID)
				continue
			}
			similarityScore := utils.CosineSimilarity(queryEmb, docEmb)
			similarityScoreMap[docID] = similarityScore
		}
	}

	// sort docIDs is descending order of similarity scores
	for docID := range similarityScoreMap {
		docIDs = append(docIDs, docID)
	}

	sort.SliceStable(docIDs, func(i, j int) bool {
		return similarityScoreMap[docIDs[i]] > similarityScoreMap[docIDs[j]]
	})

	return docIDs
}

func GetCollection() (collection models.Collection) {
	contentGetters := models.GetAllContentGetters()
	collection = models.InitialiseCollection(contentGetters)
	return
}

func parseCollection(
	parser *parser.Parser, collection models.Collection,
) (parsedCollection sModels.ParsedCollection) {
	for _, document := range collection {
		parsedDocument := parser.ParseDocument(document)
		if parsedDocument == nil {
			log.Panicf("failed to parse document %d", document.DocID)
			continue
		}
		parsedCollection = append(parsedCollection, parsedDocument)
	}
	return
}

func initialiseCaches(
	collection models.Collection,
) (dc cache.DocumentCache, dec cache.DocumentEmbeddingCache) {
	dc = cache.NewDocumentCache()
	dc.InitialiseCache(collection)

	dec = cache.NewDocumentEmbeddingCache()
	dec.InitialiseCache(collection)

	return
}

func initialiseIndexes(parsedCollection sModels.ParsedCollection) (pi indexes.PositionalIndex) {
	pi = indexes.NewPositionalIndex()
	pi.InitialiseIndex(parsedCollection)
	return
}
