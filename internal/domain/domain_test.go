package domain

import "testing"

func TestExtractTLD(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"example.com", "com"},
		{"sub.example.co.uk", "uk"},
		{"example", ""},
		{"a.b.c.d.fr", "fr"},
		{"", ""},
		{"example.ORG", "ORG"},
	}
	for _, tt := range tests {
		if got := ExtractTLD(tt.input); got != tt.want {
			t.Errorf("ExtractTLD(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
