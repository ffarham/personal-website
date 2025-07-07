package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/search/engine"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

var (
	searchEngine     *engine.SearchEngine = engine.NewSearchEngine()
	collectionAsText string               = engine.GetCollection().GetTextRepresentation()
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		log.Printf("query parameter is missing")
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	log.Printf("user query: %s", query)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		log.Printf("streaming unsupported")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	searchQuery := sModels.Query(query)
	if !searchQuery.Validate() {
		log.Printf("invalid search query %s", query)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		searchResults := searchEngine.Search(searchQuery)

		resultsJSON, err := json.Marshal(searchResults)
		if err != nil {
			log.Printf("error marshalling search results: %v", err)
			fmt.Fprintf(w, "event: error\ndata: {\"message\": \"internal server error\"\n\n")
			flusher.Flush()
			return
		}
		fmt.Fprintf(w, "event: documents\ndata: %s\n\n", string(resultsJSON))
		flusher.Flush()
	}()

	go func() {
		defer wg.Done()

		streamChan := make(chan string)
		summaryText := fmt.Sprintf(
			`CONTEXT:
You are an assisstant that answers recruiter queries with responses that are truthful, and also sells myself as an ideal candidate for the open role.

My name is Farham, and below is a dump of my resume:
%s


A recruiter is using the following query to see if I am well suited for an open role.
Using the information above, answer the following recruiter query in at most five sentences:
%s
	`,
			collectionAsText, query,
		)
		go func() {
			err := clients.GetTextGeneration(summaryText, streamChan)
			if err != nil {
				log.Printf("error generating summary: %v", err)
				fmt.Fprintf(w, "event: error\ndata: {\"message\": \"internal server error\"\n\n")
				flusher.Flush()
				close(streamChan)
			}
		}()
		for content := range streamChan {
			log.Printf("received content from text generation stream: %s", content)
			fmt.Fprintf(w, "event: summary\ndata: %s\n\n", content)
			flusher.Flush()
		}
	}()

	wg.Wait()

	fmt.Fprintf(w, "event: complete\ndata: {}\n\n")
	flusher.Flush()
}
