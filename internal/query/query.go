// Package query provides query type detection (domain, IP, ASN).
package query

import (
	"net"
	"strings"
)

// Type represents the RDAP query type.
type Type int

const (
	TypeDomain Type = iota
	TypeIPv4
	TypeIPv6
	TypeASN
)

func (t Type) String() string {
	switch t {
	case TypeDomain:
		return "domain"
	case TypeIPv4:
		return "ipv4"
	case TypeIPv6:
		return "ipv6"
	case TypeASN:
		return "asn"
	default:
		return "unknown"
	}
}

// Detect determines the query type from user input.
func Detect(input string) Type {
	s := strings.TrimSpace(input)

	// ASN: prefix "AS" or "as" followed by digits
	upper := strings.ToUpper(s)
	if strings.HasPrefix(upper, "AS") {
		rest := s[2:]
		if rest != "" && isAllDigits(rest) {
			return TypeASN
		}
	}

	// IP: test with net.ParseIP
	if ip := net.ParseIP(s); ip != nil {
		if ip.To4() != nil {
			return TypeIPv4
		}
		return TypeIPv6
	}

	// CIDR: 192.0.2.0/24 or 2001:db8::/32
	if strings.Contains(s, "/") {
		if _, _, err := net.ParseCIDR(s); err == nil {
			if strings.Contains(s, ":") {
				return TypeIPv6
			}
			return TypeIPv4
		}
	}

	return TypeDomain
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
