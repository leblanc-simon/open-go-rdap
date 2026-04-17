package whois

import "testing"

func TestFindServer(t *testing.T) {
	tests := []struct {
		tld  string
		want string
	}{
		{"com", "whois.verisign-grs.com"},
		{"fr", "whois.nic.fr"},
		{"uk", "whois.nic.uk"},
		{"unknowntld", "whois.iana.org"},
		{"COM", "whois.verisign-grs.com"},
	}
	for _, tt := range tests {
		if got := FindServer(tt.tld); got != tt.want {
			t.Errorf("FindServer(%q) = %q, want %q", tt.tld, got, tt.want)
		}
	}
}

func TestSanitizeDomain(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"example.com", false},
		{"example.com\r\nother.com", true},
		{"example\x00.com", true},
		{"normal-domain.fr", false},
	}
	for _, tt := range tests {
		err := sanitizeDomain(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("sanitizeDomain(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
		}
	}
}

func TestFmtWhoisDate(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"2024-01-15T10:30:00Z", "15 Jan 2024"},
		{"2024-01-15", "15 Jan 2024"},
		{"not-a-date", "not-a-date"},
		{"15-Jan-2024", "15 Jan 2024"},
	}
	for _, tt := range tests {
		if got := fmtWhoisDate(tt.input); got != tt.want {
			t.Errorf("fmtWhoisDate(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCleanRaw(t *testing.T) {
	input := "line1\n\n\n\nline2\n\nline3\n"
	got := cleanRaw(input)
	want := "line1\n\nline2\n\nline3\n"
	if got != want {
		t.Errorf("cleanRaw() = %q, want %q", got, want)
	}
}

func TestHasUsefulData(t *testing.T) {
	if hasUsefulData(nil) {
		t.Error("nil parsed should not have useful data")
	}
	if hasUsefulData(&parsed{}) {
		t.Error("empty parsed should not have useful data")
	}
	if !hasUsefulData(&parsed{DomainName: "example.com"}) {
		t.Error("parsed with DomainName should have useful data")
	}
	if !hasUsefulData(&parsed{Nameservers: []string{"ns1.example.com"}}) {
		t.Error("parsed with Nameservers should have useful data")
	}
}

func TestParseText(t *testing.T) {
	raw := `Domain Name: EXAMPLE.COM
Registrar: Example Registrar Inc.
Registrar IANA ID: 9999
Creation Date: 2020-01-01T00:00:00Z
Registry Expiry Date: 2025-01-01T00:00:00Z
Domain Status: clientTransferProhibited
Name Server: NS1.EXAMPLE.COM
Name Server: NS2.EXAMPLE.COM
DNSSEC: signedDelegation
`
	p := parseText(raw)
	if p.DomainName != "EXAMPLE.COM" {
		t.Errorf("DomainName = %q, want EXAMPLE.COM", p.DomainName)
	}
	if p.Registrar != "Example Registrar Inc." {
		t.Errorf("Registrar = %q", p.Registrar)
	}
	if p.RegistrarIANA != "9999" {
		t.Errorf("RegistrarIANA = %q", p.RegistrarIANA)
	}
	if len(p.Nameservers) != 2 {
		t.Errorf("Nameservers count = %d, want 2", len(p.Nameservers))
	}
	if p.DNSSec != "signedDelegation" {
		t.Errorf("DNSSec = %q", p.DNSSec)
	}
}

func TestBuildQuery(t *testing.T) {
	tests := []struct {
		server string
		domain string
		want   string
	}{
		{"whois.verisign-grs.com", "example.com", "example.com\r\n"},
		{"whois.denic.de", "example.de", "-T dn example.de\r\n"},
		{"whois.dk-hostmaster.dk", "example.dk", "--show-handles example.dk\r\n"},
		{"whois.jprs.jp", "example.jp", "DOM EXAMPLE.JP\r\n"},
	}
	for _, tt := range tests {
		if got := buildQuery(tt.server, tt.domain); got != tt.want {
			t.Errorf("buildQuery(%q, %q) = %q, want %q", tt.server, tt.domain, got, tt.want)
		}
	}
}
