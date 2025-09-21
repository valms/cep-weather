package internal

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestFetchCityFromCEP_InvalidCEP(t *testing.T) {

	// CEPs inválidos para status 422
	invalidCEP := []string{
		"1234567",   // 7 digits
		"123456789", // 9 digits
		"abcdefgh",  // non-numeric
		"1234abcd",  // mixed characters
		"12345 678", // space included
		"",          // empty string
		"<>:{}[];",  // special characters
	}

	for _, cep := range invalidCEP {
		impl := NewWeatherImpl(cep)
		city, err, status := impl.FetchCityFromCEP(cep)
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

	// CEPs válidos mas que não existem para status 404
	invalidCEPNotFound := []string{
		"63195001",
		"60811162",
		"63746003",
		"63185004",
	}

	for _, cep := range invalidCEPNotFound {
		impl := NewWeatherImpl(cep)
		city, err, status := impl.FetchCityFromCEP(cep)
		if status != http.StatusNotFound {
			t.Errorf("esperava status %d, mas veio %d", http.StatusNotFound, status)
		}

		if err.Error() != "can not find zipcode" {
			t.Errorf("erro esperado: 'can not find zipcode' e erro atual: '%s'", err.Error())
		}

		if city != "" {
			t.Errorf("esperava cidade vazia, mas veio %s", city)
		}
	}
}

func TestFetchCityFromCEP_ValidCEP(t *testing.T) {

	//ceps válidos para status 200
	validCEP := []string{
		"63195000",
		"60811160",
		"63746000",
		"63185000",
	}

	for _, cep := range validCEP {
		impl := NewWeatherImpl(cep)
		city, err, status := impl.FetchCityFromCEP(cep)

		if status != http.StatusOK {
			t.Errorf("esperava status %d, mas veio %d", http.StatusOK, status)
		}

		if err != nil {
			t.Errorf("nao esperava um erro, mas ocorreu: %s", err)
		}

		if city == "" {
			t.Errorf("esperava alguma cidade, mas veio vazia")
		}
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
