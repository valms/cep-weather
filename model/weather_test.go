package model

import (
	"encoding/json"
	"testing"
)

func TestFloat64Marshal_MarshalJSON_NoScientificNotation(t *testing.T) {
	// Arrange
	data := TemperatureData{
		Celsius:    Float64Marshal(0.000000123456),
		Fahrenheit: Float64Marshal(12345678.9),
		Kelvin:     Float64Marshal(298.15),
	}

	// Act
	b, err := json.Marshal(data)

	// Assert
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	s := string(b)
	// Os valores devem sair como números "puros", sem notação científica
	if got := s; !( // checks basic expectations
	containsAll(got, `"temp_C":0.000000123456`) &&
		containsAll(got, `"temp_F":12345678.9`) &&
		containsAll(got, `"temp_K":298.15`)) {
		t.Fatalf("json=%s; want precise numbers without scientific notation", s)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !contains(s, sub) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	n, m := len(s), len(sub)
	if m == 0 {
		return 0
	}
	for i := 0; i+m <= n; i++ {
		ok := true
		for j := 0; j < m; j++ {
			if s[i+j] != sub[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
