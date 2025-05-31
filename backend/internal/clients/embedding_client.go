package clients

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ffarham/personal-website/internal/config"
	"github.com/ffarham/personal-website/internal/models"
)

const (
	textEndpoint = "/api/v1/text"
)

var (
	EmbServiceConfig = &config.WebServiceClientConfig{
		Name:                "embedding-service",
		BaseURL:             "http://49.13.238.251:8102",
		RequestTimeout:      2 * time.Second,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     0, // enforces no limit
		DisableKeepAlives:   false,
	}

	embServiceClient = EmbServiceConfig.CreateClient()
)

func GetTextEmbedding(text string) ([]float32, error) {
	payload, err := createPayload(text)
	if err != nil {
		log.Printf(
			"failed to create the payload for the POST request to the text embedding endpoint: %v",
			err,
		)
		return nil, err
	}

	req := models.MyRequest{
		Url:     EmbServiceConfig.BaseURL + textEndpoint,
		Method:  http.MethodPost,
		Payload: payload,
		Client:  embServiceClient,
	}
	res, err := req.Execute()
	if err != nil {
		log.Printf("failed to execute the POST request to the text embedding endpoint: %v", err)
		return nil, err
	}

	embRes := models.EmbeddingResponse{}
	err = json.NewDecoder(res.Body).Decode(&embRes)
	if err != nil {
		log.Printf("failed to decode the response body: %v", err)
		return nil, err
	}

	return embRes.Embedding, nil
}

// createPayload creates the payload for the request.
func createPayload(text string) ([]byte, error) {
	if text == "" {
		return nil, fmt.Errorf("attempting to generate embedding of an empty string")
	}

	body := map[string]string{
		"text": text,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return payload, nil
}
