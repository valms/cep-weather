package internal

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestFetchCityFromCEP_InvalidCEP(t *testing.T) {
	// CEP inválido (menos dígitos ou caracteres inválidos, por exemplo)
	invalidCEP := "123"

	impl := NewWeatherImpl(invalidCEP)

	city, err, status := impl.FetchCityFromCEP(invalidCEP)

	if status != http.StatusUnprocessableEntity {
		t.Errorf("esperava status %d, mas veio %d", http.StatusUnprocessableEntity, status)
	}

	if err == nil {
		t.Errorf("esperava um erro, mas veio nil")
	}

	if city != "" {
		t.Errorf("esperava cidade vazia, mas veio %s", city)
	}
}

type WeatherResponse struct {
	temp_C float64 `json:"temp_C"`
	temp_F float64 `json:"temp_F"`
	temp_K float64 `json:"temp_K"`
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	resp := WeatherResponse{
		temp_C: 35.6,
		temp_F: 96.08,
		temp_K: 308.6,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
