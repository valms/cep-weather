package internal

import (
	"cep-weather/model"
	"cep-weather/router"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
)

type Weather interface {
	IsValidZipCode(zipCode string) bool
	FetchCityFromCEP(cep string) (string, error, int)
	FetchWeather(city string) (float64, error, int)
}

type WeatherImpl struct {
	cep string
}

func NewWeatherImpl(cep string) *WeatherImpl {
	return &WeatherImpl{
		cep: cep,
	}
}

// IsValidZipCode checks if the given zipCode is a valid 8-digit number.
func (w *WeatherImpl) IsValidZipCode(zipCode string) bool {
	return regexp.MustCompile(`^\d{8}$`).MatchString(zipCode)
}

// FetchCityFromCEP retrieves the city name for a given CEP (Brazilian postal code).
// It returns the city name, an error if any occurred, and an HTTP status code.
func (w *WeatherImpl) FetchCityFromCEP(cep string) (string, error, int) {
	if !w.IsValidZipCode(cep) {
		return "", errors.New("invalid zipcode"), http.StatusUnprocessableEntity
	}

	uri := fmt.Sprintf("https://viacep.com.br/ws/%s/json", cep)
	apiResponse, err, status := router.MakeHTTPRequest[model.ZipCodeResponse](uri, http.MethodGet)

	if err != nil {
		return "", err, status
	}

	if apiResponse.City == "" || status == http.StatusNotFound {
		return "", errors.New("can not find zipcode"), http.StatusNotFound
	}

	return apiResponse.City, nil, status
}

// FetchWeather retrieves the current temperature for a given city.
// It returns the temperature in Celsius, an error if any occurred, and an HTTP status code.
func (w *WeatherImpl) FetchWeather(city string) (float64, error, int) {
	apiKey := os.Getenv("API_KEY")

	if apiKey == "" {
		return 0, errors.New("no API key set"), http.StatusBadRequest
	}

	encodedCity := url.QueryEscape(city)

	uri := fmt.Sprintf("https://api.weatherapi.com/v1/current.json?key=%s&q=%s&lang=pt", apiKey, encodedCity)
	apiResponse, err, status := router.MakeHTTPRequest[model.WeatherResponse](uri, http.MethodGet)

	if err != nil {
		return 0, err, status
	}

	return apiResponse.Current.TemperatureCelsius, nil, status
}
