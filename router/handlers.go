package router

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// MakeHTTPRequest performs an HTTP request and unmarshals the response into the specified type T.
// It returns the unmarshaled response, an error if any occurred, and an HTTP status code. update
func MakeHTTPRequest[T any](uri string, method string) (T, error, int) {
	var result T

	req, err := http.NewRequest(method, uri, nil)

	if err != nil {
		return result, fmt.Errorf("error creating request: %w", err), http.StatusInternalServerError
	}

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		return result, fmt.Errorf("error sending request: %w", err), http.StatusInternalServerError
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("unexpected status code: %d", resp.StatusCode), resp.StatusCode
	}

	err = json.NewDecoder(resp.Body).Decode(&result)

	if err != nil {
		return result, fmt.Errorf("error parsing response: %w", err), http.StatusInternalServerError
	}

	return result, nil, http.StatusOK
}
