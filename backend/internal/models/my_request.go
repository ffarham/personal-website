package models

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"
)

const (
	maxRetries         = 3
	initialBackOffTime = 1 * time.Second
)

var retryableStatusCodes = map[int]bool{
	http.StatusTooManyRequests:     true, // 429
	http.StatusInternalServerError: true, // 500
	http.StatusBadGateway:          true, // 502
	http.StatusServiceUnavailable:  true, // 503
	http.StatusGatewayTimeout:      true, // 504
}

type MyRequest struct {
	Url     string
	Method  string
	Payload []byte
	Headers map[string]string
	Client  *http.Client
}

func (v *MyRequest) Execute() (*http.Response, error) {

	var retryReason string

	for attempt := 1; attempt <= maxRetries+1; attempt++ {
		req, err := http.NewRequest(v.Method, v.Url, bytes.NewReader(v.Payload))
		if err != nil {
			return nil, fmt.Errorf("failed to create a http request: %w", err)
		}

		for key, value := range v.Headers {
			req.Header.Set(key, value)
		}

		res, err := v.Client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to execute http request: %w", err)
		}

		if res.StatusCode != http.StatusOK {
			if !retryableStatusCodes[res.StatusCode] {
				return nil, fmt.Errorf(
					"request to url %s was unsuccessful with status %s", v.Url, res.Status,
				)
			}
		} else {
			return res, nil
		}

		// retry
		retryReason = res.Status
		if attempt == maxRetries+1 {
			break
		}
		waitTime := calculateExponentialBackoff(attempt)
		time.Sleep(waitTime)
	}
	return nil, fmt.Errorf("retry to url %s failed with reason: %s", v.Url, retryReason)
}

func calculateExponentialBackoff(attemptNumber int) time.Duration {
	if attemptNumber <= 1 {
		return initialBackOffTime
	}

	backoff := initialBackOffTime + (1<<uint(attemptNumber-1))*time.Second
	jitter := time.Duration(rand.Float32())
	return backoff + jitter

}
