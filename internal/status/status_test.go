package status

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"clientDeleteProhibited", "client delete prohibited"},
		{"client delete prohibited", "client delete prohibited"},
		{"serverTransferProhibited", "server transfer prohibited"},
		{"active", "active"},
		{"clientDeleteProhibited https://icann.org/epp#clientDeleteProhibited", "client delete prohibited"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := normalize(tt.input); got != tt.want {
			t.Errorf("normalize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		input   string
		wantNon bool // true si on attend une description non vide
	}{
		{"active", true},
		{"clientDeleteProhibited", true},
		{"client delete prohibited", true},
		{"server hold", true},
		{"unknown-status-xyz", false},
		{"", false},
	}
	for _, tt := range tests {
		got := Describe(tt.input)
		if tt.wantNon && got == "" {
			t.Errorf("Describe(%q) = \"\", want non-empty", tt.input)
		}
		if !tt.wantNon && got != "" {
			t.Errorf("Describe(%q) = %q, want \"\"", tt.input, got)
		}
	}
}
