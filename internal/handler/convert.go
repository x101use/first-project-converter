package handler

import (
	"currency-converter/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	service *service.ConverterService
}

func New(service *service.ConverterService) *Handler {
	return &Handler{service: service}
}

func writeJSON(w http.ResponseWriter, status int, data any)error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func (h *Handler) ConvertHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	from := r.URL.Query().Get("from")
	if from == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"errors": "\"from\" parapetr is required",
			})
			return
	}

	to := r.URL.Query().Get("to")
	if to == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"errors": "\"to\" parapetr is required",
		})
		return
	}

	amountStr := r.URL.Query().Get("amount")
	if amountStr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"errors": "\"amount\" parapetr is required",
		})
		return
	}

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "amount must be a valid number",
		})
		return
	}

	if amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "amount must be greated than zero",
		})
		return
	}

	result, err := h.service.Convert(from, to, amount)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) RatesHandler(w http.ResponseWriter, r *http.Request) {
	allRates, baseCurrency, lastUpdated := h.service.GetAllRates()
	writeJSON(w, http.StatusOK, map[string]any{
		"base_currency":  baseCurrency,
		"last_updated": lastUpdated,
		"rates": allRates,
	})
}

func (h * Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "active",
	})
}