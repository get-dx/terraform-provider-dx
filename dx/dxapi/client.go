package dxapi

import (
	"net/http"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	version    string
}

func NewClient(baseURL, token, version string, maxRetries int) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Transport: newRetryTransport(http.DefaultTransport, maxRetries),
		},
		version: version,
	}
}
