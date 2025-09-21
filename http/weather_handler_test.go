package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type rewriteTransport struct {
	base  http.RoundTripper
	hosts map[string]*url.URL
}

func (rt rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if target, ok := rt.hosts[req.URL.Host]; ok {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
	}
	return rt.base.RoundTrip(req)
}

func setRewriteTransport(t *testing.T, hosts map[string]*url.URL) func() {
	t.Helper()
	orig := http.DefaultTransport
	http.DefaultTransport = rewriteTransport{
		base:  orig,
		hosts: hosts,
	}
	return func() { http.DefaultTransport = orig }
}

//func TestHandleRequest_InvalidCEP(t *testing.T) {
//	// Arrange
//	req := httptest.NewRequest(http.MethodGet, "/?cep=123", nil)
//	rr := httptest.NewRecorder()
//
//	// Act
//	HandleRequest(rr, req)
//
//	// Assert
//	if rr.Code != http.StatusUnprocessableEntity {
//		t.Fatalf("status=%d; want %d", rr.Code, http.StatusUnprocessableEntity)
//	}
//	if body := rr.Body.String(); !strings.Contains(body, "invalid zipcode") {
//		t.Fatalf("body=%q; want to contain 'invalid zipcode'", body)
//	}
//}

func TestHandleRequest_ViaCEPOk_WeatherError(t *testing.T) {
	// Arrange: ViaCEP ok (retorna city/localidade) e Weather 503
	viaCEPSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"city":       "Fortaleza",
			"localidade": "Fortaleza",
		})
	}))
	defer viaCEPSrv.Close()

	weatherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer weatherSrv.Close()

	viaURL, _ := url.Parse(viaCEPSrv.URL)
	weatherURL, _ := url.Parse(weatherSrv.URL)
	undo := setRewriteTransport(t, map[string]*url.URL{
		"viacep.com.br":      viaURL,
		"api.weatherapi.com": weatherURL,
	})
	defer undo()

	// Precisa de API_KEY para o fluxo alcançar o Weather (senão para em 400)
	t.Setenv("API_KEY", "abc123")

	req := httptest.NewRequest(http.MethodGet, "/?cep=60100000", nil)
	rr := httptest.NewRecorder()

	// Act
	HandleRequest(rr, req)

	// Assert
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d; want %d", rr.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(rr.Body.String(), "unexpected status code: 503") {
		t.Fatalf("body=%q; want contains 'unexpected status code: 503'", rr.Body.String())
	}
}

func TestHandleRequest_Success_JSONPayload(t *testing.T) {
	// Arrange: ViaCEP ok (com path validado) e Weather ok (25.0 ºC)
	viaCEPSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/60100000/json" {
			t.Fatalf("path=%s; want /ws/60100000/json", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"city":       "Fortaleza",
			"localidade": "Fortaleza",
		})
	}))
	defer viaCEPSrv.Close()

	weatherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Encode()
		// A query deve conter a key e q=Fortaleza (o próprio serviço escapa)
		if !strings.Contains(q, "key=") || !strings.Contains(q, "q=Fortaleza") {
			t.Fatalf("query=%s; want contains key=... and q=Fortaleza", q)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{"temp_c": 25.0},
		})
	}))
	defer weatherSrv.Close()

	viaURL, _ := url.Parse(viaCEPSrv.URL)
	weatherURL, _ := url.Parse(weatherSrv.URL)
	undo := setRewriteTransport(t, map[string]*url.URL{
		"viacep.com.br":      viaURL,
		"api.weatherapi.com": weatherURL,
	})
	defer undo()

	t.Setenv("API_KEY", "abc123")

	req := httptest.NewRequest(http.MethodGet, "/?cep=60100000", nil)
	rr := httptest.NewRecorder()

	// Act
	HandleRequest(rr, req)

	// Assert
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d; want %d", rr.Code, http.StatusOK)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["temp_C"] != 25.0 {
		t.Fatalf("temp_C=%v; want 25.0", body["temp_C"])
	}
	if body["temp_F"] != 77.0 {
		t.Fatalf("temp_F=%v; want 77.0", body["temp_F"])
	}
	if body["temp_K"] != 298.0 {
		t.Fatalf("temp_K=%v; want 298.0", body["temp_K"])
	}
}
