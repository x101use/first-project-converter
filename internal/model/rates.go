package model

import "time"

// получение этой структуры от exchagegreate-api
type ExchangeAPIResponse struct {
	Result					string			`json:"result"`
	BaseCode				string			`json:"base_code"`
	LastUpdateUnix	int64			`json:"time_last_update_unix"`
	ConversionRates map[string]float64			`json:"conversion_rates"`
}

// пользовательский ввод читаеться из query-параметров
type ConvertRequest struct {
	From string
	To string
	Amount float64
}

// получение ответа пользователем от сервера
type ConvertResponse struct {
	From				string		`json:"from"`
	To					string		`json:"to"`
	Amount			float64		`json:"amount"`
	Result			float64 	`json:"result"`
	Rate				float64		`json:"rate"`
	LastUpdated time.Time `json:"last_updated"`
}

type ErrorResponse struct {
	Error string `json:"error"`
	Code  int			`json:"code"`
}