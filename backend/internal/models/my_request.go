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
}

// Execute executes the request using the given http client.
func (v *MyRequest) Execute(client *http.Client) (*http.Response, error) {
	req, err := http.NewRequest(v.Method, v.Url, bytes.NewReader(v.Payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create a http request: %w", err)
	}

	for key, value := range v.Headers {
		req.Header.Set(key, value)
	}

	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute a http request: %w", err)
	}

	return res, nil
}
