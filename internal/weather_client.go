package internal

import "os"

type WeatherImpl struct {
	viaCEPBase  string
	weatherBase string
	getenv      getenvFn
}

func NewWeatherImpl() *WeatherImpl {
	return &WeatherImpl{
		viaCEPBase:  "https://viacep.com.br",
		weatherBase: "https://api.weatherapi.com",
		getenv:      os.Getenv,
	}
}

func (w *WeatherImpl) WithBases(viaCEPBase, weatherBase string) *WeatherImpl {
	w.viaCEPBase, w.weatherBase = viaCEPBase, weatherBase
	return w
}

func (w *WeatherImpl) WithGetenv(f getenvFn) *WeatherImpl { w.getenv = f; return w }
