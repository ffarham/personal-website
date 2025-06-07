package models

import (
	"bytes"
	"fmt"
	"net/http"
)

type MyRequest struct {
	Url     string
	Method  string
	Payload []byte
	Headers map[string]string
	Client  *http.Client
}

// Execute executes the request using the given http client.
// TODO: add retry mechanism
func (v *MyRequest) Execute() (*http.Response, error) {
	req, err := http.NewRequest(v.Method, v.Url, bytes.NewReader(v.Payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create a http request: %w", err)
	}

	for key, value := range v.Headers {
		req.Header.Set(key, value)
	}

	res, err := v.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute a http request: %w", err)
	}

	return res, nil
}
