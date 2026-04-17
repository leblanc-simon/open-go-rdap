package query

import "testing"

func TestDetect(t *testing.T) {
	tests := []struct {
		input string
		want  Type
	}{
		// Domains
		{"example.com", TypeDomain},
		{"google.fr", TypeDomain},
		{"bbc.co.uk", TypeDomain},
		{"", TypeDomain},
		{"hello", TypeDomain},

		// IPv4
		{"8.8.8.8", TypeIPv4},
		{"192.168.1.1", TypeIPv4},
		{"1.1.1.1", TypeIPv4},
		{"192.0.2.0/24", TypeIPv4},

		// IPv6
		{"2001:4860:4860::8888", TypeIPv6},
		{"::1", TypeIPv6},
		{"2001:db8::/32", TypeIPv6},
		{"fe80::1", TypeIPv6},

		// ASN
		{"AS15169", TypeASN},
		{"as15169", TypeASN},
		{"AS1", TypeASN},
		{"AS0", TypeASN},

		// Not ASN
		{"ASDF", TypeDomain},
		{"AS", TypeDomain},
		{"AS15169x", TypeDomain},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := Detect(tt.input); got != tt.want {
				t.Errorf("Detect(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestTypeString(t *testing.T) {
	tests := []struct {
		t    Type
		want string
	}{
		{TypeDomain, "domain"},
		{TypeIPv4, "ipv4"},
		{TypeIPv6, "ipv6"},
		{TypeASN, "asn"},
	}
	for _, tt := range tests {
		if got := tt.t.String(); got != tt.want {
			t.Errorf("Type(%d).String() = %q, want %q", tt.t, got, tt.want)
		}
	}
}
