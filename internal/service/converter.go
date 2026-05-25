package service

import (
	"currency-converter/internal/cache"
	"currency-converter/internal/model"
	"fmt"
	"time"
)

type ConverterService struct {
	cache  *cache.RatesCache
}

func New(cache *cache.RatesCache) *ConverterService {
	newConvert := ConverterService{
		cache: cache,
	}
	return &newConvert
}

func (c *ConverterService) GetAllRates() (map[string]float64, string, time.Time){
	dataRates, baseCurrency, LastUpdated := c.cache.GetAll()
	return dataRates, baseCurrency, LastUpdated
}

func (c *ConverterService) Convert(rateFrom string, rateTo string, amount float64) (*model.ConvertResponse, error){

	rateFromValue, ok := c.cache.Get(rateFrom)
	if !ok {
		return nil, fmt.Errorf("invalid currency: %s", rateFrom)
	}

	rateToValue, ok := c.cache.Get(rateTo)
	if ! ok {
		return nil, fmt.Errorf("invalid cuurency: %s", rateTo)
	}

	result := rateToValue * amount / rateFromValue

	return &model.ConvertResponse{
		From:					rateFrom,
		To:						rateTo,
		Amount: 			amount,
		Result:				result,
		Rate:					rateToValue,
		LastUpdated:  c.cache.LastUpdated(),
	}, nil
}