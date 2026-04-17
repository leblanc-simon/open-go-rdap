// Package bootstrap manages the IANA bootstrap registry (RFC 7484)
// to find the appropriate RDAP server by TLD, IP address, or ASN.
package bootstrap

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ianaBootstrap represents the JSON structure of an IANA bootstrap file.
type ianaBootstrap struct {
	Description string       `json:"description"`
	Publication string       `json:"publication"`
	Version     string       `json:"version"`
	Services    [][][]string `json:"services"`
}

// Registry is a thread-safe cache of the IANA bootstrap data.
type Registry struct {
	mu         sync.RWMutex
	dns        ianaBootstrap
	ipv4       ianaBootstrap
	ipv6       ianaBootstrap
	asn        ianaBootstrap
	loadedAt   time.Time
	refreshing bool
	client     *http.Client
	once       sync.Once
	Debug      bool
}

// New creates a new Registry and triggers a non-blocking initial load.
func New() *Registry {
	r := &Registry{
		client: &http.Client{Timeout: 12 * time.Second},
	}
	// Initial load in a goroutine to avoid blocking startup
	go r.ensureLoaded()
	return r
}

// ensureLoaded guarantees a single load via sync.Once.
func (r *Registry) ensureLoaded() {
	r.once.Do(func() {
		if err := r.load(); err != nil {
			if r.Debug {
				log.Printf("[bootstrap] Initial load failed: %v", err)
			}
		}
	})
}

// FindRDAPServer returns the base URL of the RDAP server for a given TLD.
// Returns "" if no server is known, or an error if the bootstrap
// is not available at all.
func (r *Registry) FindRDAPServer(tld string) (string, error) {
	if err := r.ensureAndRefresh(); err != nil {
		return "", err
	}
	return r.searchDNS(strings.ToLower(tld)), nil
}

// FindIPServer returns the base URL of the RDAP server for an IP address.
func (r *Registry) FindIPServer(ipStr string) (string, error) {
	if err := r.ensureAndRefresh(); err != nil {
		return "", err
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return "", fmt.Errorf("invalid IP address: %s", ipStr)
	}

	if ip.To4() != nil {
		return r.searchIP(r.ipv4, ip), nil
	}
	return r.searchIP(r.ipv6, ip), nil
}

// FindASNServer returns the base URL of the RDAP server for an AS number.
func (r *Registry) FindASNServer(asn uint32) (string, error) {
	if err := r.ensureAndRefresh(); err != nil {
		return "", err
	}
	return r.searchASN(asn), nil
}

func (r *Registry) ensureAndRefresh() error {
	r.mu.RLock()
	loaded := !r.loadedAt.IsZero()
	stale := loaded && time.Since(r.loadedAt) > 24*time.Hour
	r.mu.RUnlock()

	if stale {
		go r.refreshAsync()
	}

	if !loaded {
		r.ensureLoaded()

		r.mu.RLock()
		loaded = !r.loadedAt.IsZero()
		r.mu.RUnlock()
		if !loaded {
			return fmt.Errorf("IANA bootstrap unavailable")
		}
	}
	return nil
}

// ServiceCount returns the number of loaded DNS services (for logs/status).
func (r *Registry) ServiceCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.dns.Services)
}

// Publication returns the publication date of the loaded DNS bootstrap.
func (r *Registry) Publication() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.dns.Publication
}

// LoadedAt returns the time of the last successful load.
func (r *Registry) LoadedAt() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.loadedAt
}

// searchDNS performs the lookup in the in-memory DNS data.
func (r *Registry) searchDNS(tld string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.dns.Services {
		if len(service) < 2 {
			continue
		}
		tlds := service[0]
		urls := service[1]
		for _, t := range tlds {
			if strings.EqualFold(t, tld) {
				return bestURL(urls)
			}
		}
	}
	return ""
}

// searchIP finds the RDAP server for an IP in the IPv4 or IPv6 bootstrap.
// The service format is: [ [ ["prefix/len", ...], ["url", ...] ], ... ]
func (r *Registry) searchIP(bs ianaBootstrap, ip net.IP) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var bestMatch string
	bestLen := -1

	for _, service := range bs.Services {
		if len(service) < 2 {
			continue
		}
		prefixes := service[0]
		urls := service[1]
		for _, prefix := range prefixes {
			_, network, err := net.ParseCIDR(prefix)
			if err != nil {
				continue
			}
			if network.Contains(ip) {
				ones, _ := network.Mask.Size()
				if ones > bestLen {
					bestLen = ones
					bestMatch = bestURL(urls)
				}
			}
		}
	}
	return bestMatch
}

// searchASN finds the RDAP server for an AS number.
// The service format is: [ [ ["startASN-endASN", ...], ["url", ...] ], ... ]
func (r *Registry) searchASN(asn uint32) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.asn.Services {
		if len(service) < 2 {
			continue
		}
		ranges := service[0]
		urls := service[1]
		for _, rng := range ranges {
			start, end, ok := parseASNRange(rng)
			if !ok {
				continue
			}
			if asn >= start && asn <= end {
				return bestURL(urls)
			}
		}
	}
	return ""
}

// parseASNRange parses an ASN range "start-end" or a single ASN "num".
func parseASNRange(s string) (uint32, uint32, bool) {
	before, after, found := strings.Cut(s, "-")
	start, err := strconv.ParseUint(strings.TrimSpace(before), 10, 32)
	if err != nil {
		return 0, 0, false
	}
	if !found {
		return uint32(start), uint32(start), true
	}
	end, err := strconv.ParseUint(strings.TrimSpace(after), 10, 32)
	if err != nil {
		return 0, 0, false
	}
	return uint32(start), uint32(end), true
}

func (r *Registry) refreshAsync() {
	r.mu.Lock()
	if r.refreshing {
		r.mu.Unlock()
		return
	}
	r.refreshing = true
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.refreshing = false
		r.mu.Unlock()
	}()

	if err := r.load(); err != nil {
		if r.Debug {
			log.Printf("[bootstrap] Refresh failed: %v", err)
		}
	}
}

// load downloads and parses all IANA bootstrap files.
func (r *Registry) load() error {
	type bootstrapSource struct {
		name   string
		urls   []string
		target *ianaBootstrap
	}

	sources := []bootstrapSource{
		{
			name: "DNS",
			urls: []string{
				"https://data.iana.org/rdap/dns.json",
				"https://rdap.org/bootstrap/dns.json",
			},
			target: &r.dns,
		},
		{
			name: "IPv4",
			urls: []string{
				"https://data.iana.org/rdap/ipv4.json",
			},
			target: &r.ipv4,
		},
		{
			name: "IPv6",
			urls: []string{
				"https://data.iana.org/rdap/ipv6.json",
			},
			target: &r.ipv6,
		},
		{
			name: "ASN",
			urls: []string{
				"https://data.iana.org/rdap/asn.json",
			},
			target: &r.asn,
		},
	}

	var firstErr error
	for _, src := range sources {
		data, err := r.fetchFirst(src.urls)
		if err != nil {
			if r.Debug {
				log.Printf("[bootstrap] %s: %v", src.name, err)
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		r.mu.Lock()
		*src.target = *data
		r.mu.Unlock()
		if r.Debug {
			log.Printf("[bootstrap] %s loaded — %d services, published %s",
				src.name, len(data.Services), data.Publication)
		}
	}

	// DNS bootstrap is required, others are optional
	r.mu.RLock()
	hasDNS := len(r.dns.Services) > 0
	r.mu.RUnlock()

	if hasDNS {
		r.mu.Lock()
		r.loadedAt = time.Now()
		r.mu.Unlock()
		return nil
	}

	// If we have stale cached data, keep it
	r.mu.RLock()
	hasCache := !r.loadedAt.IsZero()
	r.mu.RUnlock()
	if hasCache {
		if r.Debug {
			log.Printf("[bootstrap] Using stale cache (error: %v)", firstErr)
		}
		return nil
	}

	return firstErr
}

func (r *Registry) fetchFirst(urls []string) (*ianaBootstrap, error) {
	var lastErr error
	for _, url := range urls {
		data, err := r.fetch(url)
		if err != nil {
			lastErr = err
			continue
		}
		return data, nil
	}
	return nil, lastErr
}

func (r *Registry) fetch(url string) (*ianaBootstrap, error) {
	resp, err := r.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", url, resp.StatusCode)
	}

	// Verify it's actually JSON (not an HTML error page)
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/html") {
		return nil, fmt.Errorf("GET %s: HTML response (network filtering?)", url)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20)) // max 5 MB
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", url, err)
	}

	var b ianaBootstrap
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", url, err)
	}

	if len(b.Services) == 0 {
		return nil, fmt.Errorf("empty bootstrap from %s", url)
	}

	return &b, nil
}

// bestURL selects the best URL from a list:
// prefers HTTPS, otherwise the first available URL.
// Inspired by getBestURL() in client.rdap.org/assets/client.js.
func bestURL(urls []string) string {
	for _, u := range urls {
		if strings.HasPrefix(u, "https://") {
			return strings.TrimSuffix(u, "/")
		}
	}
	if len(urls) > 0 {
		return strings.TrimSuffix(urls[0], "/")
	}
	return ""
}
