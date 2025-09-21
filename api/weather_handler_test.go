package api

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

type fakeOps struct {
	city       string
	cityErr    error
	cityStatus int
	temp       float64
	tempErr    error
	tempStatus int

	calledWithCEP string
}

func (f *fakeOps) FetchCityFromCEP() (string, error, int) {
	if f.cityErr != nil {
		return "", f.cityErr, f.cityStatus
	}
	return f.city, nil, http.StatusOK
}

func (f *fakeOps) FetchWeather(city string) (float64, error, int) {
	if f.tempErr != nil {
		return 0, f.tempErr, f.tempStatus
	}
	return f.temp, nil, http.StatusOK
}

func doRequest(t *testing.T, method, url string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, body)
	rr := httptest.NewRecorder()
	HandleRequest(rr, req)
	return rr
}

func withMockFactory(t *testing.T, mk func(cep string) *fakeOps, fn func()) {
	t.Helper()
	orig := newWeatherOps
	newWeatherOps = func(cep string) weatherOps {
		return mk(cep)
	}
	defer func() { newWeatherOps = orig }()
	fn()
}

func decodeJSONToMap(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("falha ao decodificar o corpo como JSON: %v; body=%s", err, string(b))
	}
	return m
}

func getNumberFrom(m map[string]any, primary string, aliases ...string) float64 {
	try := append([]string{primary}, aliases...)
	for _, k := range try {
		if v, ok := m[k]; ok {
			switch x := v.(type) {
			case float64:
				return x
			case string:
				f, err := strconv.ParseFloat(x, 64)
				if err != nil {
					panic("chave " + k + " é string mas não é um float: " + x)
				}
				return f
			}
			panic("chave " + k + " possui tipo inesperado")
		}
	}
	panic("chaves ausentes: " + stringsJoin(try, ", "))
}

func stringsJoin(a []string, sep string) string {
	if len(a) == 0 {
		return ""
	}
	out := a[0]
	for i := 1; i < len(a); i++ {
		out += sep + a[i]
	}
	return out
}

func Test_HandleRequest(t *testing.T) {
	t.Parallel()

	t.Run("method not allowed -> 405 + JSON error", func(t *testing.T) {
		rr := doRequest(t, http.MethodPost, "/weather?cep=12345678", bytes.NewBuffer(nil))
		if rr.Code != http.StatusMethodNotAllowed {
			t.Fatalf("esperado status 405, obtido %d", rr.Code)
		}
		if ct := rr.Header().Get("Content-Type"); ct == "" {
			t.Fatalf("esperado Content-Type definido")
		}
		m := decodeJSONToMap(t, rr.Body.Bytes())
		if m["error"] != "method not allowed" {
			t.Fatalf(`esperado erro "method not allowed", obtido %v`, m["error"])
		}
	})

	t.Run("bad request - invalid CEP sizes -> 400", func(t *testing.T) {
		cases := []string{
			"",
			"123",
			"1234567890",
		}

		for _, q := range cases {
			t.Run(q, func(t *testing.T) {
				rr := doRequest(t, http.MethodGet, "/weather?cep="+q, nil)
				if rr.Code != http.StatusBadRequest {
					t.Fatalf("para %q esperado 400, obtido %d", q, rr.Code)
				}
				m := decodeJSONToMap(t, rr.Body.Bytes())
				if m["error"] != "cep must have 8 digits" {
					t.Fatalf(`para %q esperado erro "cep must have 8 digits", obtido %v`, q, m["error"])
				}
			})
		}
	})

	t.Run("fetch city error is propagated (status + message)", func(t *testing.T) {
		withMockFactory(t, func(cep string) *fakeOps {
			if cep != "12345678" {
				t.Fatalf("esperado uso do cep limpo; obtido %q", cep)
			}
			return &fakeOps{
				cityErr:    errString("cep not found"),
				cityStatus: http.StatusNotFound,
			}
		}, func() {
			rr := doRequest(t, http.MethodGet, "/weather?cep=12345-678", nil)
			if rr.Code != http.StatusNotFound {
				t.Fatalf("esperado status 404, obtido %d", rr.Code)
			}
			m := decodeJSONToMap(t, rr.Body.Bytes())
			if m["error"] != "cep not found" {
				t.Fatalf(`esperado erro "cep not found", obtido %v`, m["error"])
			}
		})
	})

	t.Run("fetch weather error is propagated (status + message)", func(t *testing.T) {
		withMockFactory(t, func(cep string) *fakeOps {
			return &fakeOps{
				city:       "Fortaleza",
				tempErr:    errString("weather unavailable"),
				tempStatus: http.StatusServiceUnavailable,
			}
		}, func() {
			rr := doRequest(t, http.MethodGet, "/weather?cep=60123456", nil)
			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("esperado status 503, obtido %d", rr.Code)
			}
			m := decodeJSONToMap(t, rr.Body.Bytes())
			if m["error"] != "weather unavailable" {
				t.Fatalf(`esperado erro "weather unavailable", obtido %v`, m["error"])
			}
		})
	})

	t.Run("success path returns JSON with units and content-type", func(t *testing.T) {
		withMockFactory(t, func(cep string) *fakeOps {
			return &fakeOps{
				city: "Fortaleza",
				temp: 30.0,
			}
		}, func() {
			rr := doRequest(t, http.MethodGet, "/weather?cep=60.123-456", nil)
			if rr.Code != http.StatusOK {
				t.Fatalf("esperado status 200, obtido %d; body=%s", rr.Code, rr.Body.String())
			}
			if ct := rr.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type inesperado: %s", ct)
			}

			m := decodeJSONToMap(t, rr.Body.Bytes())

			c := getNumberFrom(m, "celsius", "temp_C")
			f := getNumberFrom(m, "fahrenheit", "temp_F")
			k := getNumberFrom(m, "kelvin", "temp_K")

			const eps = 1e-9
			if math.Abs(c-30.0) > eps {
				t.Fatalf("celsius/temp_C esperado 30.0, obtido %v (body=%v)", c, m)
			}
			if math.Abs(f-86.0) > eps {
				t.Fatalf("fahrenheit/temp_F esperado 86.0, obtido %v (body=%v)", f, m)
			}
			if math.Abs(k-303.15) > eps {
				t.Fatalf("kelvin/temp_K esperado 303.15, obtido %v (body=%v)", k, m)
			}
		})
	})
}

type errString string

func (e errString) Error() string { return string(e) }
