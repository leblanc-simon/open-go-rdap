package i18n

import "testing"

func TestDetect(t *testing.T) {
	tests := []struct {
		header string
		want   Lang
	}{
		{"", En},
		{"en", En},
		{"fr", Fr},
		{"fr-FR", Fr},
		{"en-US", En},
		{"fr-FR,fr;q=0.9,en;q=0.8", Fr},
		{"en-US,en;q=0.9,fr;q=0.5", En},
		{"de,fr;q=0.8,en;q=0.5", De},
		{"de,ja;q=0.9", De},
		{"*", En},
		{"FR", Fr},
		{"EN-GB", En},
	}
	for _, tt := range tests {
		got := Detect(tt.header)
		if got != tt.want {
			t.Errorf("Detect(%q) = %q, want %q", tt.header, got, tt.want)
		}
	}
}

func TestT(t *testing.T) {
	// English
	got := T(En, "index.submit")
	if got != "Search" {
		t.Errorf("T(En, index.submit) = %q, want %q", got, "Search")
	}

	// French
	got = T(Fr, "index.submit")
	if got != "Rechercher" {
		t.Errorf("T(Fr, index.submit) = %q, want %q", got, "Rechercher")
	}

	// Missing key falls back to key itself
	got = T(En, "nonexistent.key")
	if got != "nonexistent.key" {
		t.Errorf("T(En, nonexistent.key) = %q, want %q", got, "nonexistent.key")
	}
}

func TestFor(t *testing.T) {
	tr := For(Fr)
	got := tr("result.back")
	if got != "Retour" {
		t.Errorf("For(Fr)(result.back) = %q, want %q", got, "Retour")
	}
}
