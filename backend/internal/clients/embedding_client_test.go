package clients

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ffarham/personal-website/internal/testutils"
)

func TestGetTextEmbedding(t *testing.T) {
	originalBaseURL := EmbServiceConfig.BaseURL
	t.Cleanup(func() {
		EmbServiceConfig.BaseURL = originalBaseURL
	})

	tests := []struct {
		testName          string
		handler           http.HandlerFunc
		inputText         string
		expectedEmbedding []float32
		expectedErr       bool
	}{
		{
			testName:          "successful embedding retrieval",
			handler:           testutils.GetMockEmbeddingServer(t),
			inputText:         "test",
			expectedEmbedding: []float32{0.1, 0.2, 0.3},
			expectedErr:       false,
		},
		{
			testName: "embedding service returns 500 error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			},
			inputText:         "test error",
			expectedEmbedding: nil,
			expectedErr:       true,
		},
		{
			testName: "embedding service returns 400 error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "bad request", http.StatusBadRequest)
			},
			inputText:         "test error",
			expectedEmbedding: nil,
			expectedErr:       true,
		},
		{
			testName: "embedding service returns non-JSON 200 OK",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(http.StatusOK)
				fmt.Fprintln(w, "this is not json")
			},
			inputText:         "bad json",
			expectedEmbedding: nil,
			expectedErr:       true,
		},
		{
			testName: "embedding service returns malformed JSON in embedding field",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprintln(w, `{"embedding": "not-a-float-array"}`)
			},
			inputText:         "malformed field",
			expectedEmbedding: nil,
			expectedErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			EmbServiceConfig.BaseURL = server.URL

			actualEmbedding, err := GetTextEmbedding(tt.inputText)

			if (err != nil) != tt.expectedErr {
				t.Errorf("GetTextEmbedding() error = %v, wantErr %v", err, tt.expectedErr)
				return
			}

			if !floatSlicesEqual(actualEmbedding, tt.expectedEmbedding) {
				t.Errorf(
					"GetTextEmbedding() gotEmbedding = %v, want %v",
					actualEmbedding, tt.expectedEmbedding,
				)
			}
		})
	}

	t.Run("network error - server down", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("test server was unexpectedly called for network error test")
		}))
		EmbServiceConfig.BaseURL = server.URL
		server.Close()

		_, err := GetTextEmbedding("network test")
		if err == nil {
			t.Errorf("GetTextEmbedding expected an error for network issue, got nil")
		}
	})
}

func TestCreatePayload(t *testing.T) {

	tests := []struct {
		testName        string
		text            string
		expectedPayload []byte
		expectedErr     bool
	}{
		{
			testName:        "invalid text",
			text:            "",
			expectedPayload: nil,
			expectedErr:     true,
		},
		{
			testName:        "valid text",
			text:            "hello world",
			expectedPayload: []byte(`{"text":"hello world"}`),
			expectedErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			actualPayload, err := createPayload(tt.text)
			if (err != nil) != tt.expectedErr {
				t.Errorf("expected createPayload to produce an error")
				return
			}
			if !bytes.Equal(actualPayload, tt.expectedPayload) {
				t.Errorf(
					"actualPayload %s does not match expectedPayload %s",
					actualPayload, tt.expectedPayload,
				)
			}
		})
	}
}

// floatSlicesEqual compares two float32 slices for equality.
func floatSlicesEqual(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
