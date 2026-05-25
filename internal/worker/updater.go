package worker

import (
	"context"
	"currency-converter/internal/cache"
	"currency-converter/internal/client"
	"log"
	"time"
)

type Worker struct {
	client	*client.ExchangeClient
	cache 	*cache.RatesCache
	refreshInterval  time.Duration
	baseCurrency	string
}

func New(client *client.ExchangeClient, cache *cache.RatesCache, refreshInterval time.Duration, baseCurrency string) *Worker {
	return &Worker {
		client:	client,
		cache:	cache,
		refreshInterval:	refreshInterval,
		baseCurrency:	baseCurrency,
	}
}

func (c *Worker) fetchAndUpdate(ctx context.Context) {
	response, err := c.client.FetchRates(ctx, c.baseCurrency)
	if err != nil{
		log.Println("Invalid API response", err)
		return
	}

	rates := response.ConversionRates
	code := response.BaseCode

	c.cache.Set(code, rates)
}

func (c *Worker) Start(ctx context.Context) {

	c.fetchAndUpdate(ctx)

	ticker := time.NewTicker(c.refreshInterval)
	defer ticker.Stop()

	for{
		select{
		case <- ticker.C:
			c.fetchAndUpdate(ctx)
		case <- ctx.Done():
			return
		}
	}
}