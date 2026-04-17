package bootstrap

import (
	"net"
	"testing"
)

func TestBestURL(t *testing.T) {
	tests := []struct {
		urls []string
		want string
	}{
		{[]string{"http://a.com/", "https://b.com/"}, "https://b.com"},
		{[]string{"https://a.com/"}, "https://a.com"},
		{[]string{"http://a.com/"}, "http://a.com"},
		{nil, ""},
		{[]string{}, ""},
	}
	for _, tt := range tests {
		if got := bestURL(tt.urls); got != tt.want {
			t.Errorf("bestURL(%v) = %q, want %q", tt.urls, got, tt.want)
		}
	}
}

func TestSearchIP(t *testing.T) {
	r := &Registry{}
	bs := ianaBootstrap{
		Services: [][][]string{
			{{"192.0.0.0/8"}, {"https://rdap.example.com/"}},
			{{"192.168.0.0/16"}, {"https://rdap.specific.com/"}},
		},
	}

	// Plus spécifique doit gagner
	ip := net.ParseIP("192.168.1.1")
	got := r.searchIP(bs, ip)
	if got != "https://rdap.specific.com" {
		t.Errorf("searchIP(192.168.1.1) = %q, want %q", got, "https://rdap.specific.com")
	}

	// IP dans le préfixe large mais pas le spécifique
	ip2 := net.ParseIP("192.1.1.1")
	got2 := r.searchIP(bs, ip2)
	if got2 != "https://rdap.example.com" {
		t.Errorf("searchIP(192.1.1.1) = %q, want %q", got2, "https://rdap.example.com")
	}

	// IP hors de toute plage
	ip3 := net.ParseIP("10.0.0.1")
	got3 := r.searchIP(bs, ip3)
	if got3 != "" {
		t.Errorf("searchIP(10.0.0.1) = %q, want empty", got3)
	}
}

func TestSearchASN(t *testing.T) {
	r := &Registry{
		asn: ianaBootstrap{
			Services: [][][]string{
				{{"1-1000"}, {"https://rdap.arin.net/"}},
				{{"13335-13335"}, {"https://rdap.cloudflare.com/"}},
				{{"15000-20000"}, {"https://rdap.ripe.net/"}},
			},
		},
	}

	tests := []struct {
		asn  uint32
		want string
	}{
		{500, "https://rdap.arin.net"},
		{13335, "https://rdap.cloudflare.com"},
		{15169, "https://rdap.ripe.net"},
		{99999, ""},
	}
	for _, tt := range tests {
		got := r.searchASN(tt.asn)
		if got != tt.want {
			t.Errorf("searchASN(%d) = %q, want %q", tt.asn, got, tt.want)
		}
	}
}

func TestParseASNRange(t *testing.T) {
	tests := []struct {
		input string
		start uint32
		end   uint32
		ok    bool
	}{
		{"100-200", 100, 200, true},
		{"13335-13335", 13335, 13335, true},
		{"42", 42, 42, true},
		{"abc", 0, 0, false},
		{"1-abc", 0, 0, false},
	}
	for _, tt := range tests {
		s, e, ok := parseASNRange(tt.input)
		if ok != tt.ok || s != tt.start || e != tt.end {
			t.Errorf("parseASNRange(%q) = (%d, %d, %v), want (%d, %d, %v)",
				tt.input, s, e, ok, tt.start, tt.end, tt.ok)
		}
	}
}
