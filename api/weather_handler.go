package api

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/valms/cep-weather/internal"
	"github.com/valms/cep-weather/model"
)

var reDigits = regexp.MustCompile(`\D`)

type apiError struct {
	Error string `json:"error"`
}

type weatherOps interface {
	FetchCityFromCEP() (string, error, int)
	FetchWeather(city string) (float64, error, int)
}

var newWeatherOps = func(cep string) weatherOps {
	return internal.NewWeatherOpsImpl(cep)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func HandleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
		return
	}

	cep := r.URL.Query().Get("cep")
	cep = reDigits.ReplaceAllString(cep, "") // só dígitos

	if len(cep) != 8 {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "cep must have 8 digits"})
		return
	}

	impl := newWeatherOps(cep)

	city, err, status := impl.FetchCityFromCEP()
	if err != nil {
		writeJSON(w, status, apiError{Error: err.Error()})
		return
	}

	temperature, err, status := impl.FetchWeather(city)
	if err != nil {
		writeJSON(w, status, apiError{Error: err.Error()})
		return
	}

	resp := model.TemperatureData{
		Celsius:    model.Float64Marshal(temperature),
		Fahrenheit: model.Float64Marshal(temperature*1.8 + 32),
		Kelvin:     model.Float64Marshal(temperature + 273.15),
	}

	writeJSON(w, http.StatusOK, resp)
}
