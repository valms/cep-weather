package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsValidZipCode_Valid8Digits(t *testing.T) {
	// Arrange
	in := "60100000"

	// Act
	got := isValidZipCode(in)

	// Assert
	if !got {
		t.Fatalf("isValidZipCode(%q) = false; want true", in)
	}
}

func TestIsValidZipCode_InvalidPatterns(t *testing.T) {
	// Arrange
	cases := []string{"1234567", "123456789", "12AB5678", "60100-000", ""}

	// Act & Assert
	for _, in := range cases {
		if got := isValidZipCode(in); got {
			t.Fatalf("isValidZipCode(%q) = true; want false", in)
		}
	}
}

func TestWeatherOpsImpl_FetchCityFromCEP_InvalidZip(t *testing.T) {
	// Arrange
	svc := NewWeatherOpsImpl("123").
		WithBases("https://viacep.com.br", "https://api.weatherapi.com").
		WithGetenv(func(string) string { return "" })

	// Act
	city, err, status := svc.FetchCityFromCEP()

	// Assert
	if city != "" {
		t.Fatalf("city = %q; want empty", city)
	}
	if err == nil || err.Error() != "invalid zipcode" {
		t.Fatalf("err = %v; want invalid zipcode", err)
	}
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d; want %d", status, http.StatusUnprocessableEntity)
	}
}

func TestWeatherOpsImpl_FetchCityFromCEP_HTTPErrorFromViaCEP(t *testing.T) {
	// Arrange
	viaCEPErrSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer viaCEPErrSrv.Close()

	svc := NewWeatherOpsImpl("60100000").WithBases(viaCEPErrSrv.URL, "https://api.weatherapi.com")

	// Act
	city, err, status := svc.FetchCityFromCEP()

	// Assert
	if city != "" {
		t.Fatalf("city = %q; want empty", city)
	}
	if err == nil {
		t.Fatalf("err = nil; want non-nil")
	}
	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", status, http.StatusInternalServerError)
	}
}

func TestWeatherOpsImpl_FetchCityFromCEP_NotFoundByEmptyCity(t *testing.T) {
	// Arrange
	viaCEPOkEmptyCity := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 200 OK mas sem campo de cidade -> nosso código converte para 404
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			// intencionalmente vazio
		})
	}))
	defer viaCEPOkEmptyCity.Close()

	svc := NewWeatherOpsImpl("60100000").WithBases(viaCEPOkEmptyCity.URL, "https://api.weatherapi.com")

	// Act
	city, err, status := svc.FetchCityFromCEP()

	// Assert
	if city != "" {
		t.Fatalf("city = %q; want empty", city)
	}
	if err == nil || err.Error() != "can not find zipcode" {
		t.Fatalf("err = %v; want can not find zipcode", err)
	}
	if status != http.StatusNotFound {
		t.Fatalf("status = %d; want %d", status, http.StatusNotFound)
	}
}

func TestWeatherOpsImpl_FetchCityFromCEP_Success(t *testing.T) {
	// Arrange
	var gotPath string
	viaCEPSuccess := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		// retornamos as duas chaves caso seu ZipCodeResponse use "city" ou "localidade"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"city":        "Fortaleza",
			"localidade":  "Fortaleza",
			"uf":          "CE",
			"cep":         "60100000",
			"logradouro":  "Av. Exemplo",
			"complemento": "",
			"bairro":      "Meireles",
		})
	}))
	defer viaCEPSuccess.Close()

	svc := NewWeatherOpsImpl("60100000").WithBases(viaCEPSuccess.URL, "https://api.weatherapi.com")

	// Act
	city, err, status := svc.FetchCityFromCEP()

	// Assert
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status = %d; want %d", status, http.StatusOK)
	}
	if city != "Fortaleza" {
		t.Fatalf("city = %q; want Fortaleza", city)
	}
	wantPath := "/ws/60100000/json"
	if gotPath != wantPath {
		t.Fatalf("path = %s; want %s", gotPath, wantPath)
	}
}

func TestWeatherOpsImpl_FetchWeather_NoAPIKey(t *testing.T) {
	// Arrange
	svc := NewWeatherOpsImpl("60100000").
		WithGetenv(func(string) string { return "" })

	// Act
	temp, err, status := svc.FetchWeather("Fortaleza")

	// Assert
	if temp != 0 {
		t.Fatalf("temp = %v; want 0", temp)
	}
	if err == nil || err.Error() != "no API key set" {
		t.Fatalf("err = %v; want no API key set", err)
	}
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d; want %d", status, http.StatusBadRequest)
	}
}

func TestWeatherOpsImpl_FetchWeather_HTTPErrorFromWeatherAPI(t *testing.T) {
	// Arrange
	weatherErrSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "weather down", http.StatusServiceUnavailable)
	}))
	defer weatherErrSrv.Close()

	svc := NewWeatherOpsImpl("60100000").
		WithBases("https://viacep.com.br", weatherErrSrv.URL).
		WithGetenv(func(k string) string {
			if k == "API_KEY" {
				return "abc123"
			}
			return ""
		})

	// Act
	temp, err, status := svc.FetchWeather("Rio de Janeiro")

	// Assert
	if temp != 0 {
		t.Fatalf("temp = %v; want 0", temp)
	}
	if err == nil {
		t.Fatalf("err = nil; want non-nil")
	}
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d; want %d", status, http.StatusServiceUnavailable)
	}
}

func TestWeatherOpsImpl_FetchWeather_Success_URLEncodeAndKey(t *testing.T) {
	// Arrange
	var gotQuery, gotMethod string
	weatherOKSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temp_c": 27.5, // casa exatamente com seu model.WeatherResponse
			},
		})
	}))
	defer weatherOKSrv.Close()

	svc := NewWeatherOpsImpl("60100000").
		WithBases("https://viacep.com.br", weatherOKSrv.URL).
		WithGetenv(func(k string) string {
			if k == "API_KEY" {
				return "abc123"
			}
			return ""
		})

	// Act
	temp, err, status := svc.FetchWeather("São Paulo")

	// Assert
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status = %d; want %d", status, http.StatusOK)
	}
	if temp != 27.5 {
		t.Fatalf("temp = %v; want 27.5", temp)
	}
	// valida QueryEscape e key na querystring
	if !strings.Contains(gotQuery, "q=S%C3%A3o+Paulo") {
		t.Fatalf("query = %s; want contains q=S%%C3%%A3o+Paulo", gotQuery)
	}
	if !strings.Contains(gotQuery, "key=abc123") {
		t.Fatalf("query = %s; want contains key=abc123", gotQuery)
	}
	if gotMethod != http.MethodGet {
		t.Fatalf("method = %s; want GET", gotMethod)
	}
}
