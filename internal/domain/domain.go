// Package domain provides shared utilities for DNS domain name manipulation.
package domain

import "strings"

// ExtractTLD returns the TLD (last DNS label) of a domain.
// Returns an empty string if the domain does not contain a dot.
func ExtractTLD(domain string) string {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}
