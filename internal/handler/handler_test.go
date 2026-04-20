package handler

import "testing"

func TestSanitize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Domains
		{"  Example.COM  ", "example.com"},
		{"https://www.example.com/path?q=1", "example.com"},
		{"http://example.com/", "example.com"},
		{"example.com.", "example.com"},
		{"ex<script>ample.com", "exscriptample.com"},
		{"  ", ""},
		{"EXAMPLE.COM", "example.com"},

		// IP (passthrough)
		{"8.8.8.8", "8.8.8.8"},
		{"  8.8.8.8  ", "8.8.8.8"},
		{"2001:4860:4860::8888", "2001:4860:4860::8888"},

		// ASN (uppercase)
		{"as15169", "AS15169"},
		{"AS15169", "AS15169"},
		{"  as1  ", "AS1"},
	}
	for _, tt := range tests {
		if got := sanitize(tt.input); got != tt.want {
			t.Errorf("sanitize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
