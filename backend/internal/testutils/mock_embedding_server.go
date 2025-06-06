package testutils

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ffarham/personal-website/internal/models"
)

func GetMockEmbeddingServer(t *testing.T, embedding []float32) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		var reqBody map[string]string
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
			http.Error(w, "bad request body", http.StatusBadRequest)
			return
		}
		_, ok := reqBody["text"]
		if !ok {
			t.Errorf("expected 'text' field in request body")
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(models.EmbeddingResponse{Embedding: embedding})
	}
}
