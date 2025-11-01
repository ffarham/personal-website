package config

import (
	"log"
	"net/http"
	"time"
)

type WebServiceClientConfig struct {
	Name                string
	BaseURL             string
	RequestTimeout      time.Duration
	MaxIdleConns        int
	MaxIdleConnsPerHost int
	IdleConnTimeout     time.Duration
	DisableKeepAlives   bool
}

func GetAIServiceBaseURL() string {
	if MyAppConfig.RTE == RTE_PROD {
		return "https://ai.farhamahmad.com"
	}
	return "http://0.0.0.0:8102"
}

// method to create a http client using the given config.
func (v *WebServiceClientConfig) CreateClient() (client *http.Client) {

	transport := &http.Transport{
		MaxIdleConns:        v.MaxIdleConns,
		MaxIdleConnsPerHost: v.MaxIdleConnsPerHost,
		IdleConnTimeout:     v.IdleConnTimeout,
		DisableKeepAlives:   v.DisableKeepAlives,
	}
	client = &http.Client{
		Transport: transport,
		Timeout:   v.RequestTimeout,
	}

	log.Printf("created %s http client", v.Name)
	return
}
