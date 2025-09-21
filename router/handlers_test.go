package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMakeHTTPRequest_Success(t *testing.T) {
	// Arrange
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer srv.Close()

	type Resp struct {
		OK bool `json:"ok"`
	}

	// Act
	got, err, status := MakeHTTPRequest[Resp](srv.URL, http.MethodGet)

	// Assert
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status=%d; want %d", status, http.StatusOK)
	}
	if !got.OK {
		t.Fatalf("got.OK=false; want true")
	}
}

func TestMakeHTTPRequest_StatusNotOK(t *testing.T) {
	// Arrange
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusTeapot) // 418
	}))
	defer srv.Close()

	type Resp struct{}

	// Act
	_, err, status := MakeHTTPRequest[Resp](srv.URL, http.MethodGet)

	// Assert
	if err == nil {
		t.Fatalf("err=nil; want non-nil")
	}
	if status != http.StatusTeapot {
		t.Fatalf("status=%d; want %d", status, http.StatusTeapot)
	}
}

func TestMakeHTTPRequest_InvalidJSON(t *testing.T) {
	// Arrange
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("{invalid-json"))
	}))
	defer srv.Close()

	type Resp struct{}

	// Act
	_, err, status := MakeHTTPRequest[Resp](srv.URL, http.MethodGet)

	// Assert
	if err == nil {
		t.Fatalf("err=nil; want non-nil")
	}
	if status != http.StatusInternalServerError {
		t.Fatalf("status=%d; want %d", status, http.StatusInternalServerError)
	}
}

func TestMakeHTTPRequest_InvalidRequestURI(t *testing.T) {
	// Arrange
	badURI := "://bad"

	type Resp struct{}

	// Act
	_, err, status := MakeHTTPRequest[Resp](badURI, http.MethodGet)

	// Assert
	if err == nil {
		t.Fatalf("err=nil; want non-nil")
	}
	if status != http.StatusInternalServerError {
		t.Fatalf("status=%d; want %d", status, http.StatusInternalServerError)
	}
}

func TestMakeHTTPRequest_DoError_NoServer(t *testing.T) {
	// Arrange
	bad := "http://127.0.0.1:0"

	type Resp struct{}

	// Act
	_, err, status := MakeHTTPRequest[Resp](bad, http.MethodGet)

	// Assert
	if err == nil {
		t.Fatalf("err=nil; want non-nil (dial error)")
	}
	if status != http.StatusInternalServerError {
		t.Fatalf("status=%d; want %d", status, http.StatusInternalServerError)
	}
}
