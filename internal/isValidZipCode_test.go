package internal

import (
	"testing"
)

func TestIsValidZipCode(t *testing.T) {
	impl := &WeatherImpl{}
	//Define a list of case tests for zip function
	validZipCodes := []string{
		"60320040",
		"60742300",
	}

	for _, zip := range validZipCodes {

		if !impl.IsValidZipCode(zip) {
			t.Errorf("Expected zip code %s to be valid, but it was not.", zip)
		}
	}

	invalidZipCodes := []string{
		"1234567",   // 7 digits
		"123456789", // 9 digits
		"abcdefgh",  // non-numeric
		"1234abcd",  // mixed characters
		"12345 678", // space included
		"",          // empty string
		"<>:{}[];",  // special characters
	}

	for _, zip := range invalidZipCodes {

		if impl.IsValidZipCode(zip) {
			t.Errorf("Expected zip code %s to be invalid, but it was valid.", zip)
		}
	}
}
