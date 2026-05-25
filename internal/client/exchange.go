package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"currency-converter/internal/model"
)

const baseURL = "https://v6.exchangerate-api.com/v6/"

type ExchangeClient struct {
    httpClient *http.Client
    apiKey     string
    baseURL    string
}

func New(apiKey string, timeout time.Duration) *ExchangeClient {
    return &ExchangeClient{
        httpClient: &http.Client{Timeout: timeout},
        apiKey:     apiKey,
        baseURL:    baseURL,
    }
}

func (c *ExchangeClient) FetchRates(ctx context.Context, baseCurrency string) (*model.ExchangeAPIResponse, error) {
    url := c.baseURL + c.apiKey + "/latest/" + baseCurrency

    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read body: %w", err)
    }

    var response model.ExchangeAPIResponse
    if err := json.Unmarshal(body, &response); err != nil {
        return nil, fmt.Errorf("failed to parse response: %w", err)
    }

    if response.Result != "success" {
        return nil, fmt.Errorf("API returned error result: %s", response.Result)
    }

    return &response, nil
}