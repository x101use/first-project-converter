package config

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port						string
	APIKey 					string
	BaseCurrency string
	RefreshInterval time.Duration
	RequestTimeout	time.Duration
}

// Проверка на default значений при чтении их из .env файла
func getEnvOrDefault(key, defaultVal string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultVal
	}
	return value
}

// Функция Load чтения данных из .env файла и передачи их в main 
func Load()(*Config, error) {
	if err := godotenv.Load(); err != nil{
		log.Println("Error with loading env file")
	}
	port := getEnvOrDefault("PORT", "8080")

	base := getEnvOrDefault("BASE_CURRENCY", "USD")

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		return nil, errors.New("API_KEY is required but not set")
	}

	interval, err := time.ParseDuration(os.Getenv("REFRESH_INTERVAL"))
	if err != nil {
		interval = 5 * time.Minute
	}

	timeout, err := time.ParseDuration(os.Getenv("REQUEST_TIMEOUT"))
	if err != nil {
		timeout = 10 * time.Second
	}

	cfg := &Config {
		Port: port,
		APIKey: apiKey,
		BaseCurrency: base,
		RefreshInterval: interval,
		RequestTimeout: timeout,
	}
	return cfg, nil
}