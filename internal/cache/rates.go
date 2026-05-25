package cache

import (
	"sync"
	"time"
)

// кеш валют
type RatesCache struct {
	mu				 	 sync.RWMutex
	rates 			 map[string]float64
	updatedAt	 	 time.Time
	baseCurrency string
}

func New() *RatesCache {
	return &RatesCache{
		rates: make(map[string]float64),
	}
}

func (c *RatesCache) Set(baseCurrency string, rates map[string]float64){

	c.mu.Lock()
	defer c.mu.Unlock()

	c.rates = rates
	c.updatedAt = time.Now()

	c.baseCurrency = baseCurrency
}

func (c *RatesCache) Get(Currency string) (float64, bool){
	c.mu.RLock()
	defer c.mu.RUnlock()

	rate, ok := c.rates[Currency]
	return rate, ok
}

func (c *RatesCache) GetAll() (map[string]float64, string, time.Time){
	c.mu.RLock()
	defer c.mu.RUnlock()

	lengh := len(c.rates)
	allRates := make(map[string]float64, lengh)
	for k, v := range c.rates{
		allRates[k] = v
	}
	return allRates, c.baseCurrency, c.updatedAt
}

func (c *RatesCache) LastUpdated() (time.Time) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.updatedAt
}

func (c *RatesCache) IsEmpty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cache := (len(c.rates) == 0)
	return cache
}