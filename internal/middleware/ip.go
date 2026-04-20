package middleware

import (
	"net"
	"net/http"
	"strings"
)

// trustedProxies holds the set of trusted proxy CIDRs.
// Only requests from these addresses will have X-Forwarded-For / X-Real-IP
// headers honoured. When empty, only RemoteAddr is used.
var trustedProxies []*net.IPNet

// SetTrustedProxies configures the list of trusted proxy CIDRs.
// Each entry can be a plain IP ("10.0.0.1") or a CIDR ("10.0.0.0/8").
func SetTrustedProxies(proxies []string) {
	trustedProxies = nil
	for _, p := range proxies {
		if !strings.Contains(p, "/") {
			if net.ParseIP(p) != nil {
				if strings.Contains(p, ":") {
					p += "/128"
				} else {
					p += "/32"
				}
			}
		}
		_, cidr, err := net.ParseCIDR(p)
		if err == nil {
			trustedProxies = append(trustedProxies, cidr)
		}
	}
}

// isTrustedProxy returns true when the remote address belongs to a
// configured trusted proxy network.
func isTrustedProxy(remoteAddr string) bool {
	if len(trustedProxies) == 0 {
		return false
	}
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, cidr := range trustedProxies {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// ExtractIP returns the client IP. X-Forwarded-For and X-Real-IP headers
// are only honoured when the request comes from a trusted proxy.
func ExtractIP(r *http.Request) string {
	if isTrustedProxy(r.RemoteAddr) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if parts := strings.SplitN(xff, ",", 2); len(parts) > 0 {
				return strings.TrimSpace(parts[0])
			}
		}
		if xri := r.Header.Get("X-Real-IP"); xri != "" {
			return strings.TrimSpace(xri)
		}
	}
	addr := r.RemoteAddr
	if i := strings.LastIndex(addr, ":"); i != -1 {
		return addr[:i]
	}
	return addr
}
