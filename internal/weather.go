package internal

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"

	"github.com/valms/cep-weather/model"
	"github.com/valms/cep-weather/router"
)

type WeatherOps interface {
	FetchCityFromCEP() (string, error, int)
	FetchWeather(city string) (float64, error, int)
}

type getenvFn func(string) string

type WeatherOpsImpl struct {
	cep         string
	viaCEPBase  string
	weatherBase string
	getenv      getenvFn
}

func NewWeatherOpsImpl(cep string) *WeatherOpsImpl {
	return &WeatherOpsImpl{
		cep:         cep,
		viaCEPBase:  "https://viacep.com.br",
		weatherBase: "https://api.weatherapi.com",
		getenv:      os.Getenv,
	}
}

func (w *WeatherOpsImpl) WithBases(viaCEPBase, weatherBase string) *WeatherOpsImpl {
	w.viaCEPBase, w.weatherBase = viaCEPBase, weatherBase
	return w
}

func (w *WeatherOpsImpl) WithGetenv(f getenvFn) *WeatherOpsImpl {
	w.getenv = f
	return w
}

var _ WeatherOps = (*WeatherOpsImpl)(nil)

// IsValidZipCode checks if the given zipCode is a valid 8-digit number.
func isValidZipCode(zipCode string) bool {
	return regexp.MustCompile(`^\d{8}$`).MatchString(zipCode)
}

// FetchCityFromCEP retrieves the city name for a given CEP (Brazilian postal code).
// It returns the city name, an error if any occurred, and an HTTP status code.
func (w *WeatherOpsImpl) FetchCityFromCEP() (string, error, int) {
	if !isValidZipCode(w.cep) {
		return "", errors.New("invalid zipcode"), http.StatusUnprocessableEntity
	}

	uri := fmt.Sprintf("%s/ws/%s/json", w.viaCEPBase, w.cep)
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
func (w *WeatherOpsImpl) FetchWeather(city string) (float64, error, int) {
	apiKey := w.getenv("API_KEY")

	if apiKey == "" {
		return 0, errors.New("no API key set"), http.StatusBadRequest
	}

	encodedCity := url.QueryEscape(city)
	uri := fmt.Sprintf("%s/v1/current.json?key=%s&q=%s&lang=pt", w.weatherBase, apiKey, encodedCity)

	apiResponse, err, status := router.MakeHTTPRequest[model.WeatherResponse](uri, http.MethodGet)
	if err != nil {
		return 0, err, status
	}

	return apiResponse.Current.TemperatureCelsius, nil, status
}
