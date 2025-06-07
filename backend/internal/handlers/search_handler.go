package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/ffarham/personal-website/internal/search/engine"
	sModels "github.com/ffarham/personal-website/internal/search/models"
)

var searchEngine *engine.SearchEngine = engine.NewSearchEngine()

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
	searchResults := searchEngine.Search(searchQuery)

	resultsJSON, err := json.Marshal(searchResults)
	if err != nil {
		log.Printf("Error marshalling search results: %v", err)
		fmt.Fprintf(w, "event: error\ndata: {\"message\": \"Error processing search results\"}\n\n")
		flusher.Flush()
		return
	}
	fmt.Fprintf(w, "event: searchResults\ndata: %s\n\n", string(resultsJSON))
	flusher.Flush()

}
