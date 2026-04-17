package rdap

import "testing"

func TestIsSafeURL(t *testing.T) {
	tests := []struct {
		url  string
		safe bool
	}{
		{"https://rdap.example.com/domain/test.com", true},
		{"http://rdap.example.com/domain/test.com", true},
		{"ftp://rdap.example.com/domain/test.com", false},
		{"https://localhost/domain/test.com", false},
		{"https://127.0.0.1/domain/test.com", false},
		{"https://10.0.0.1/domain/test.com", false},
		{"https://192.168.1.1/domain/test.com", false},
		{"https://169.254.169.254/latest/meta-data", false},
		{"https://[::1]/domain/test.com", false},
		{"", false},
		{"not-a-url", false},
	}
	for _, tt := range tests {
		if got := isSafeURL(tt.url); got != tt.safe {
			t.Errorf("isSafeURL(%q) = %v, want %v", tt.url, got, tt.safe)
		}
	}
}

func TestFormatRDAPDate(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"2024-01-15T10:30:00Z", "15 Jan 2024 10:30 UTC"},
		{"2024-01-15T10:30:00.000Z", "15 Jan 2024 10:30 UTC"},
		{"not-a-date", "not-a-date"},
	}
	for _, tt := range tests {
		if got := formatRDAPDate(tt.input); got != tt.want {
			t.Errorf("formatRDAPDate(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestMergeEntities(t *testing.T) {
	base := []rdapEntity{
		{Handle: "REG-1", Roles: []string{"registrar"}},
	}
	extra := []rdapEntity{
		{Handle: "REG-1", Roles: []string{"registrar"}}, // doublon
		{Handle: "REG-2", Roles: []string{"registrant"}},
		{Handle: "", Roles: []string{"tech"}}, // sans handle → toujours ajouté
	}
	result := mergeEntities(base, extra)
	if len(result) != 3 {
		t.Errorf("mergeEntities: got %d entities, want 3", len(result))
	}
}
