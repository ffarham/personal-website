package cache

import (
	"net/http/httptest"
	"testing"

	"github.com/ffarham/personal-website/internal/clients"
	"github.com/ffarham/personal-website/internal/models"
	"github.com/ffarham/personal-website/internal/testutils"
)

func TestInitialiseDocumentEmbeddingCache(t *testing.T) {

	paragraphs := []models.Paragraph{
		{
			Context: "Proof of concept (PoC)",
			Content: []models.Text{
				{
					Text: "Developed a Java-based AWS ECS service to reconcile trades reported to" +
						" multiple financial regulators via a third-party.",
					Link: "",
				},
				{
					Text: " The service interacts with a Windows fileshare as well as AWS: S3," +
						" Secrets Manager, and IAM.",
					Link: "",
				},
			},
		},
		{
			Context: "Typical day",
			Content: []models.Text{
				{
					Text: "Contributed to PR reviews and several production deployments of the" +
						" team's Java-based AWS ECS services to reflect changes in the" +
						" business rules.",
					Link: "",
				},
			},
		},
	}

	content := models.Content{
		models.Compound{
			Heading:    models.Text{Text: "Vanguard Asset Management", Link: ""},
			Subheading: models.Text{Text: "September 2024 - Present", Link: ""},
			Molecules: []models.Molecule{
				{
					Heading:    models.Text{Text: "Graduate Software Engineer", Link: ""},
					Subheading: models.Text{Text: "", Link: ""},
					Atoms: []models.Atom{
						{
							Heading:    models.Text{Text: "Rotation 1", Link: ""},
							Paragraphs: paragraphs,
						},
					},
				},
			},
		},
	}
	collection := models.NewCollection()
	collection.AddDocuments(content.ParseToDocument(0))

	// setup mock server
	originalBaseURL := clients.EmbServiceConfig.BaseURL
	t.Cleanup(func() {
		clients.EmbServiceConfig.BaseURL = originalBaseURL
	})
	server := httptest.NewServer(testutils.GetMockEmbeddingServer(t, []float32{0.1, 0.2, 0.3}))
	defer server.Close()
	clients.EmbServiceConfig.BaseURL = server.URL

	dec := NewDocumentEmbeddingCache()
	dec.InitialiseCache(collection)

	if len(dec) != 2 {
		t.Errorf("Expected cache size to be 2, got %d", len(dec))
	}
}
