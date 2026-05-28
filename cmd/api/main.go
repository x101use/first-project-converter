package main

import (
	"context"
	"currency-converter/config"
	"currency-converter/internal/cache"
	"currency-converter/internal/client"
	"currency-converter/internal/handler"
	"currency-converter/internal/middleware"
	"currency-converter/internal/service"
	"currency-converter/internal/worker"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main(){
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	cache := cache.New()

	client := client.New(cfg.APIKey, cfg.RequestTimeout)

	service := service.New(cache)

	handler := handler.New(service)

	worker := worker.New(client, cache, cfg.RefreshInterval, cfg.BaseCurrency)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go worker.Start(ctx)

	r := chi.NewRouter()

	r.Use(middleware.LoggerMiddleware)

	r.Get("/convert", handler.ConvertHandler)
	r.Get("/rates", handler.RatesHandler)
	r.Get("/health", handler.HealthHandler)

	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}