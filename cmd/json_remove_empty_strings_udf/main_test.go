package main

import (
	"bytes"
	"testing"
)

func TestProcessLineRemovesEmptyStrings(t *testing.T) {
	tests := map[string]string{
		`{"a":"","b":"x","c":null}`:                           `{"a":null,"b":"x","c":null}`,
		`{"a":"","a":"x","nested":{"b":""}}`:                  `{"a":null,"a":"x","nested":{"b":null}}`,
		`{"arr":["",{"a":""},"x"],"obj.x":"","obj":{"x":""}}`: `{"arr":[null,{"a":null},"x"],"obj.x":null,"obj":{"x":null}}`,
	}

	for input, want := range tests {
		var buf bytes.Buffer
		if err := processLine([]byte(input), &buf); err != nil {
			t.Fatalf("processLine(%s) returned error: %v", input, err)
		}
		if got := buf.String(); got != want {
			t.Fatalf("processLine(%s) = %s, want %s", input, got, want)
		}
	}
}

func TestProcessLineErrorsOnMalformedJSON(t *testing.T) {
	var buf bytes.Buffer
	err := processLine([]byte("{\"a\":"), &buf)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestShouldStringifyNumber(t *testing.T) {
	tests := map[string]bool{
		"0":                    false,
		"42":                   false,
		"9223372036854775807":  false,
		"9223372036854775808":  true,
		"-9223372036854775808": false,
		"-9223372036854775809": true,
		"1.25":                 false,
		"1e6":                  false,
	}

	for input, want := range tests {
		if got := shouldStringifyNumber(input); got != want {
			t.Fatalf("shouldStringifyNumber(%q) = %v, want %v", input, got, want)
		}
	}
}
