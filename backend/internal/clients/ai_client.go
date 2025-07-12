package clients

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ffarham/personal-website/internal/config"
	"github.com/ffarham/personal-website/internal/models"
)

const (
	textEmbeddingEndpoint  = "/api/v1/text-embedding"
	textGenerationEndpoint = "/api/v1/text-generation"
)

var (
	AiServiceConfig = &config.WebServiceClientConfig{
		Name:                "embedding-service",
		BaseURL:             fmt.Sprintf("http://%s:8102", config.MyAppConfig.ServerIP),
		RequestTimeout:      2 * time.Second,
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 50,
		IdleConnTimeout:     0, // enforces no limit
		DisableKeepAlives:   false,
	}

	AiServiceSSEConfig = &config.WebServiceClientConfig{
		Name:                "embedding-service",
		BaseURL:             fmt.Sprintf("http://%s:8102", config.MyAppConfig.ServerIP),
		RequestTimeout:      10 * time.Second,
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 50,
		IdleConnTimeout:     0, // enforces no limit
		DisableKeepAlives:   false,
	}

	aiServiceClient    = AiServiceConfig.CreateClient()
	aiServiceSSEClient = AiServiceSSEConfig.CreateClient()
)

func GetTextEmbedding(text string, textType string) ([]float32, error) {
	payload, err := createPayload(text, textType)
	if err != nil {
		log.Printf(
			"failed to create the payload for the POST request to the text embedding endpoint: %v",
			err,
		)
		return nil, err
	}

	req := models.MyRequest{
		Url:     AiServiceConfig.BaseURL + textEmbeddingEndpoint,
		Method:  http.MethodPost,
		Payload: payload,
		Client:  aiServiceClient,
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

func GetTextGeneration(text string, outputStream chan<- string) error {
	payload, err := createPayload(text, "")
	if err != nil {
		log.Printf(
			"failed to create the payload for the POST request to the text generation endpoint: %v",
			err,
		)
		return err
	}

	req := models.MyRequest{
		Url:     AiServiceConfig.BaseURL + textGenerationEndpoint,
		Method:  http.MethodPost,
		Payload: payload,
		Headers: map[string]string{
			"Accept":        "text/event-stream",
			"Cache-Control": "no-cache",
			"Connection":    "keep-alive",
		},
		Client: aiServiceSSEClient,
	}
	res, err := req.Execute()
	if err != nil {
		log.Printf("failed to execute the POST request to the text generation endpoint: %v", err)
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"request to text generation endpoint failed with status: %s", res.Status,
		)
	}

	reader := bufio.NewReader(res.Body)
	for {
		line, readErr := reader.ReadBytes('\n')
		outputStream <- string(line)
		if readErr != nil {
			close(outputStream)
			break
		}
	}
	return nil
}

func createPayload(text, textType string) ([]byte, error) {
	if text == "" {
		return nil, fmt.Errorf("attempting to generate embedding of an empty string")
	}

	body := map[string]string{
		"text": text,
		"type": textType,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return payload, nil
}
