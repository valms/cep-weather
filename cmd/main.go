package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/valms/cep-weather/internal"
	"github.com/valms/cep-weather/model"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		fmt.Printf(" error")
	}

	http.HandleFunc("/", handleRequest)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}
	fmt.Printf("Listening on port %s\n", port)

	http.ListenAndServe(":"+port, nil)
}

// handleRequest is the main HTTP handler for the CEP weather API.
// It processes the incoming request, fetches the city and weather data, and returns the response.
func handleRequest(w http.ResponseWriter, r *http.Request) {

	cep := r.URL.Query().Get("cep")

	impl := internal.NewWeatherOpsImpl(cep)

	city, err, status := impl.FetchCityFromCEP()

	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}

	temperature, err, status := impl.FetchWeather(city)

	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}

	tempResponse := model.TemperatureData{
		Celsius:    model.Float64Marshal(temperature),
		Fahrenheit: model.Float64Marshal(temperature*1.8 + 32),
		Kelvin:     model.Float64Marshal(temperature + 273),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tempResponse)
}
