// Package rdap implements data retrieval via the RDAP protocol (RFC 7483).
package rdap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"rdap-lookup/internal/bootstrap"
	domainutil "rdap-lookup/internal/domain"
	"rdap-lookup/internal/model"
)

// ─── RDAP JSON structures (RFC 7483) ──────────────────────────────────────────

type rdapResponse struct {
	ObjectClassName string       `json:"objectClassName"`
	Handle          string       `json:"handle"`
	LDHName         string       `json:"ldhName"`
	UnicodeName     string       `json:"unicodeName"`
	Status          []string     `json:"status"`
	Entities        []rdapEntity `json:"entities"`
	Events          []rdapEvent  `json:"events"`
	Nameservers     []nameserver `json:"nameservers"`
	SecureDNS       *secureDNS   `json:"secureDNS"`
	Links           []rdapLink   `json:"links"`
	Notices         []rdapNotice `json:"notices"`
	Port43          string       `json:"port43"`
	RdapConformance []string     `json:"rdapConformance"`

	// IP network fields (RFC 7483 §5.4)
	StartAddress string     `json:"startAddress"`
	EndAddress   string     `json:"endAddress"`
	IPVersion    string     `json:"ipVersion"`
	Name         string     `json:"name"`
	Type         string     `json:"type"`
	Country      string     `json:"country"`
	ParentHandle string     `json:"parentHandle"`
	CIDR0        []rdapCIDR `json:"cidr0_cidrs"`

	// Autnum fields (RFC 7483 §5.5)
	StartAutnum *uint32 `json:"startAutnum"`
	EndAutnum   *uint32 `json:"endAutnum"`
}

type rdapEntity struct {
	ObjectClassName string        `json:"objectClassName"`
	Handle          string        `json:"handle"`
	Roles           []string      `json:"roles"`
	VCard           []interface{} `json:"vcardArray"`
	Events          []rdapEvent   `json:"events"`
	Entities        []rdapEntity  `json:"entities"`
	PublicIDs       []publicID    `json:"publicIds"`
	Remarks         []rdapNotice  `json:"remarks"`
}

type rdapEvent struct {
	EventAction string `json:"eventAction"`
	EventDate   string `json:"eventDate"`
	EventActor  string `json:"eventActor"`
}

type nameserver struct {
	LDHName     string `json:"ldhName"`
	UnicodeName string `json:"unicodeName"`
}

type secureDNS struct {
	DelegationSigned bool           `json:"delegationSigned"`
	ZoneSigned       bool           `json:"zoneSigned"`
	MaxSigLife       int            `json:"maxSigLife"`
	DSData           []model.DSData `json:"dsData"`
}

type rdapLink struct {
	Href  string `json:"href"`
	Rel   string `json:"rel"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

type rdapCIDR struct {
	V4Prefix string `json:"v4prefix"`
	V6Prefix string `json:"v6prefix"`
	Length   int    `json:"length"`
}

type rdapNotice struct {
	Title       string   `json:"title"`
	Type        string   `json:"type"`
	Description []string `json:"description"`
}

type publicID struct {
	Type       string `json:"type"`
	Identifier string `json:"identifier"`
}

// ─── RDAP Client ──────────────────────────────────────────────────────────────

type Client struct {
	bootstrap *bootstrap.Registry
	http      *http.Client
	Debug     bool
}

func NewClient(bs *bootstrap.Registry) *Client {
	return &Client{
		bootstrap: bs,
		http:      &http.Client{Timeout: 15 * time.Second},
	}
}

// LookupIP performs an RDAP query for an IP address.
func (c *Client) LookupIP(ctx context.Context, ipStr string) (*model.DomainInfo, error) {
	info := &model.DomainInfo{
		Domain:    ipStr,
		QueryType: model.QueryIP,
		Source:    model.SourceRDAP,
	}

	// 1. Find the RDAP server via IANA bootstrap
	serverBase, err := c.bootstrap.FindIPServer(ipStr)
	if err != nil {
		info.Warnings = append(info.Warnings,
			fmt.Sprintf("IANA bootstrap unavailable (%v), using rdap.org", err))
	}

	// 2. Build the list of URLs to try
	var rdapURLs []string
	if serverBase != "" {
		rdapURLs = append(rdapURLs, serverBase+"/ip/"+ipStr)
		info.RDAPServer = serverBase
		if c.Debug {
			log.Printf("[rdap] IP %s → bootstrap server: %s", ipStr, serverBase)
		}
	}
	rdapURLs = append(rdapURLs, "https://rdap.org/ip/"+ipStr)

	// 3. RDAP request
	rdapResp, usedURL, httpErr := c.fetchRDAP(ctx, rdapURLs)
	if httpErr != nil {
		var statusErr *model.HTTPStatusError
		if errors.As(httpErr, &statusErr) && statusErr.Code == 404 {
			return nil, fmt.Errorf("IP address '%s' not found (HTTP 404)", ipStr)
		}
		return nil, httpErr
	}

	if info.RDAPServer == "" {
		if before, _, ok := strings.Cut(usedURL, "/ip/"); ok {
			info.RDAPServer = before
		}
	}
	if c.Debug {
		log.Printf("[rdap] IP response received from %s", usedURL)
	}

	// 4. Parse response
	return c.parseIPResponse(rdapResp, info), nil
}

// LookupASN performs an RDAP query for an AS number.
func (c *Client) LookupASN(ctx context.Context, asn uint32) (*model.DomainInfo, error) {
	asnStr := fmt.Sprintf("%d", asn)
	info := &model.DomainInfo{
		Domain:    "AS" + asnStr,
		QueryType: model.QueryASN,
		Source:    model.SourceRDAP,
		ASN:       asn,
	}

	// 1. Find the RDAP server via IANA bootstrap
	serverBase, err := c.bootstrap.FindASNServer(asn)
	if err != nil {
		info.Warnings = append(info.Warnings,
			fmt.Sprintf("IANA bootstrap unavailable (%v), using rdap.org", err))
	}

	// 2. Build the list of URLs to try
	var rdapURLs []string
	if serverBase != "" {
		rdapURLs = append(rdapURLs, serverBase+"/autnum/"+asnStr)
		info.RDAPServer = serverBase
		if c.Debug {
			log.Printf("[rdap] AS%s → bootstrap server: %s", asnStr, serverBase)
		}
	}
	rdapURLs = append(rdapURLs, "https://rdap.org/autnum/"+asnStr)

	// 3. RDAP request
	rdapResp, usedURL, httpErr := c.fetchRDAP(ctx, rdapURLs)
	if httpErr != nil {
		var statusErr *model.HTTPStatusError
		if errors.As(httpErr, &statusErr) && statusErr.Code == 404 {
			return nil, fmt.Errorf("AS%s not found (HTTP 404)", asnStr)
		}
		return nil, httpErr
	}

	if info.RDAPServer == "" {
		if before, _, ok := strings.Cut(usedURL, "/autnum/"); ok {
			info.RDAPServer = before
		}
	}
	if c.Debug {
		log.Printf("[rdap] ASN response received from %s", usedURL)
	}

	// 4. Parse response
	return c.parseASNResponse(rdapResp, info), nil
}

// Lookup performs an RDAP query for a domain.
// Returns *model.NoRDAPError if RDAP is not available for this TLD.
func (c *Client) Lookup(ctx context.Context, domain string) (*model.DomainInfo, error) {
	info := &model.DomainInfo{
		Domain:      domain,
		AsciiDomain: domain,
		QueryType:   model.QueryDomain,
		Source:      model.SourceRDAP,
	}

	tld := domainutil.ExtractTLD(domain)
	if tld == "" {
		return nil, fmt.Errorf("invalid domain: '%s'", domain)
	}

	// 1. Find the RDAP server via IANA bootstrap
	serverBase, err := c.bootstrap.FindRDAPServer(tld)
	if err != nil {
		info.Warnings = append(info.Warnings,
			fmt.Sprintf("IANA bootstrap unavailable (%v), using rdap.org", err))
	}

	// 2. Build the list of URLs to try
	var rdapURLs []string
	if serverBase != "" {
		rdapURLs = append(rdapURLs, serverBase+"/domain/"+domain)
		info.RDAPServer = serverBase
		if c.Debug {
			log.Printf("[rdap] TLD .%s → bootstrap server: %s", tld, serverBase)
		}
	} else if err == nil {
		// Bootstrap loaded but TLD absent = no RDAP
		return nil, &model.NoRDAPError{Domain: domain, TLD: tld}
	}
	// Always add rdap.org as a universal fallback proxy
	rdapURLs = append(rdapURLs, "https://rdap.org/domain/"+domain)

	// 3. RDAP request
	rdapResp, usedURL, httpErr := c.fetchRDAP(ctx, rdapURLs)
	if httpErr != nil {
		// Distinguish "not found" from "server unavailable"
		var statusErr *model.HTTPStatusError
		if errors.As(httpErr, &statusErr) && statusErr.Code == 404 {
			return nil, fmt.Errorf("domain '%s' not found (HTTP 404)", domain)
		}
		// If we couldn't reach the bootstrap server, signal NoRDAP
		if serverBase == "" {
			return nil, &model.NoRDAPError{Domain: domain, TLD: tld}
		}
		return nil, httpErr
	}

	// Update the actually used server
	if info.RDAPServer == "" {
		parts := strings.SplitN(usedURL, "/domain/", 2)
		if len(parts) > 0 {
			info.RDAPServer = parts[0]
		}
	}
	if c.Debug {
		log.Printf("[rdap] Response received from %s", usedURL)
	}

	// 4. Follow referral link to registrar (if present)
	// Inspired by handleResponse() in client.rdap.org/assets/client.js
	referralRDAP := c.followReferral(ctx, rdapResp)
	if referralRDAP != nil {
		if c.Debug {
			log.Printf("[rdap] Registrar referral followed, merging entities")
		}
		// Merge referral entities into the main response
		rdapResp.Entities = mergeEntities(rdapResp.Entities, referralRDAP.Entities)
	}

	// 5. Parse response
	return c.parseResponse(rdapResp, info), nil
}

// fetchRDAP tries URLs in order and returns the first 200 response.
func (c *Client) fetchRDAP(ctx context.Context, urls []string) (*rdapResponse, string, error) {
	var lastErr error
	for _, u := range urls {
		rdapResp, err := c.doRequest(ctx, u)
		if err == nil {
			return rdapResp, u, nil
		}
		lastErr = err
		if c.Debug {
			log.Printf("[rdap] %s → %v", u, err)
		}
	}
	return nil, "", lastErr
}

func (c *Client) doRequest(ctx context.Context, u string) (*rdapResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/rdap+json, application/json")
	req.Header.Set("User-Agent", "rdap-lookup/2.0 (golang)")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code BEFORE reading the body
	if resp.StatusCode != http.StatusOK {
		return nil, &model.HTTPStatusError{Code: resp.StatusCode, URL: u}
	}

	// Verify it's JSON (not a captive portal page)
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/html") {
		return nil, fmt.Errorf("unexpected HTML response (network filtering?)")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20)) // max 2 MB
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var r rdapResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return &r, nil
}

// isPrivateIP returns true if the IP belongs to a private, loopback,
// link-local, or otherwise reserved range.
func isPrivateIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() ||
		ip.Equal(net.ParseIP("169.254.169.254"))
}

// isSafeURL checks that a referral URL does not point to internal
// resources (SSRF protection). It resolves hostnames to guard against
// DNS rebinding attacks.
func isSafeURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}

	// Only HTTP and HTTPS are allowed
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}

	host := parsed.Hostname()
	if host == "" {
		return false
	}

	// Block localhost
	if strings.EqualFold(host, "localhost") {
		return false
	}

	// Check if it's a literal IP address
	if ip := net.ParseIP(host); ip != nil {
		return !isPrivateIP(ip)
	}

	// Resolve hostname to protect against DNS rebinding
	ips, err := net.LookupIP(host)
	if err != nil {
		return false
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return false
		}
	}

	return true
}

// followReferral follows the "related" link of type rdap+json.
// See handleResponse() in client.rdap.org/assets/client.js.
func (c *Client) followReferral(ctx context.Context, r *rdapResponse) *rdapResponse {
	for _, link := range r.Links {
		if link.Rel == "related" && strings.Contains(link.Type, "rdap+json") {
			if !strings.HasPrefix(link.Href, "http") {
				continue
			}
			// SSRF protection: validate referral URL
			if !isSafeURL(link.Href) {
				if c.Debug {
					log.Printf("[rdap] Referral blocked (unsafe URL): %s", link.Href)
				}
				continue
			}
			ref, err := c.doRequest(ctx, link.Href)
			if err != nil {
				if c.Debug {
					log.Printf("[rdap] Referral %s → %v", link.Href, err)
				}
				return nil
			}
			return ref
		}
	}
	return nil
}

// mergeEntities merges two entity lists, avoiding duplicates (by handle).
func mergeEntities(base, extra []rdapEntity) []rdapEntity {
	seen := map[string]bool{}
	for _, e := range base {
		if e.Handle != "" {
			seen[e.Handle] = true
		}
	}
	for _, e := range extra {
		if e.Handle == "" || !seen[e.Handle] {
			base = append(base, e)
		}
	}
	return base
}

// ─── Parsing ──────────────────────────────────────────────────────────────────

// eventLabelKeys maps RDAP event action names to i18n translation keys.
// The actual localized label is resolved at template rendering time.
var eventLabelKeys = map[string]string{
	"registration":                 "event.registration",
	"expiration":                   "event.expiration",
	"last changed":                 "event.last_changed",
	"last update of rdap database": "event.rdap_update",
	"transfer":                     "event.transfer",
	"locked":                       "event.locked",
	"unlocked":                     "event.unlocked",
	"reregistration":               "event.reregistration",
	"reinstantiation":              "event.reinstantiation",
	"deletion":                     "event.deletion",
}

func (c *Client) parseResponse(r *rdapResponse, info *model.DomainInfo) *model.DomainInfo {
	// Raw JSON for display
	pretty, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		if c.Debug {
			log.Printf("[rdap] MarshalIndent: %v", err)
		}
		pretty = []byte(`{"error":"internal json error"}`)
	}
	info.RawJSON = string(pretty)
	info.Status = r.Status

	// Unicode name if available
	if r.UnicodeName != "" {
		info.Domain = r.UnicodeName
		info.AsciiDomain = r.LDHName
	}

	// Nameservers
	seen := map[string]bool{}
	for _, ns := range r.Nameservers {
		name := strings.ToLower(ns.LDHName)
		if name == "" {
			name = strings.ToLower(ns.UnicodeName)
		}
		if name != "" && !seen[name] {
			seen[name] = true
			info.Nameservers = append(info.Nameservers, name)
		}
	}

	// Events
	for _, ev := range r.Events {
		label := ev.EventAction
		if l, ok := eventLabelKeys[strings.ToLower(ev.EventAction)]; ok {
			label = l
		}
		date := formatRDAPDate(ev.EventDate)
		info.Events = append(info.Events, model.EventRow{Action: label, Date: date})
	}

	// DNSSEC
	if r.SecureDNS != nil {
		info.DNSSEC = r.SecureDNS.DelegationSigned
		info.DSData = r.SecureDNS.DSData
	}

	// Entities (registrar, registrant, admin, tech)
	c.assignEntities(r.Entities, info)
	// Sub-entities
	for _, e := range r.Entities {
		c.assignEntities(e.Entities, info)
	}

	return info
}

func (c *Client) assignEntities(entities []rdapEntity, info *model.DomainInfo) {
	for _, e := range entities {
		ei := parseEntityInfo(e)
		for _, role := range e.Roles {
			switch strings.ToLower(role) {
			case "registrar":
				if info.Registrar == nil {
					info.Registrar = ei
				}
			case "registrant":
				if info.Registrant == nil {
					info.Registrant = ei
				}
			case "administrative":
				if info.Admin == nil {
					info.Admin = ei
				}
			case "technical":
				if info.Tech == nil {
					info.Tech = ei
				}
			case "abuse":
				if info.Abuse == nil {
					info.Abuse = ei
				}
			}
		}
	}
}

// ─── Parsing IP / ASN ─────────────────────────────────────────────────────────

func (c *Client) parseIPResponse(r *rdapResponse, info *model.DomainInfo) *model.DomainInfo {
	pretty, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Printf("[rdap] parseIPResponse: marshal error: %v", err)
	}
	info.RawJSON = string(pretty)
	info.Status = r.Status
	info.Handle = r.Handle
	info.Name = r.Name
	info.Type = r.Type
	info.Country = r.Country
	info.IPVersion = r.IPVersion
	info.StartAddr = r.StartAddress
	info.EndAddr = r.EndAddress
	info.ParentHandle = r.ParentHandle

	for _, cidr := range r.CIDR0 {
		info.CIDRs = append(info.CIDRs, model.CIDREntry{
			V4Prefix: cidr.V4Prefix,
			V6Prefix: cidr.V6Prefix,
			Length:   cidr.Length,
		})
	}

	// Events
	for _, ev := range r.Events {
		label := ev.EventAction
		if l, ok := eventLabelKeys[strings.ToLower(ev.EventAction)]; ok {
			label = l
		}
		date := formatRDAPDate(ev.EventDate)
		info.Events = append(info.Events, model.EventRow{Action: label, Date: date})
	}

	// Entities
	c.assignEntities(r.Entities, info)
	for _, e := range r.Entities {
		c.assignEntities(e.Entities, info)
	}

	return info
}

func (c *Client) parseASNResponse(r *rdapResponse, info *model.DomainInfo) *model.DomainInfo {
	pretty, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Printf("[rdap] parseASNResponse: marshal error: %v", err)
	}
	info.RawJSON = string(pretty)
	info.Status = r.Status
	info.Handle = r.Handle
	info.Name = r.Name
	info.Type = r.Type
	info.Country = r.Country

	if r.StartAutnum != nil {
		info.StartASN = *r.StartAutnum
	}
	if r.EndAutnum != nil {
		info.EndASN = *r.EndAutnum
	}

	// Events
	for _, ev := range r.Events {
		label := ev.EventAction
		if l, ok := eventLabelKeys[strings.ToLower(ev.EventAction)]; ok {
			label = l
		}
		date := formatRDAPDate(ev.EventDate)
		info.Events = append(info.Events, model.EventRow{Action: label, Date: date})
	}

	// Entities
	c.assignEntities(r.Entities, info)
	for _, e := range r.Entities {
		c.assignEntities(e.Entities, info)
	}

	return info
}

// parseEntityInfo extracts entity info from an RDAP entity (vCard + publicIds).
// See processVCardArray() in client.rdap.org/assets/client.js.
func parseEntityInfo(e rdapEntity) *model.EntityInfo {
	info := &model.EntityInfo{Handle: e.Handle}

	if len(e.VCard) >= 2 {
		parseVCard(e.VCard, info)
	}

	for _, pid := range e.PublicIDs {
		if strings.Contains(strings.ToLower(pid.Type), "iana") {
			info.IANA = pid.Identifier
		}
	}
	return info
}

// parseVCard extracts fields from a vCard array (jCard/RFC 7095 format).
func parseVCard(vcard []interface{}, info *model.EntityInfo) {
	if len(vcard) < 2 {
		return
	}
	arr, ok := vcard[1].([]interface{})
	if !ok {
		return
	}

	for _, item := range arr {
		row, ok := item.([]interface{})
		if !ok || len(row) < 4 {
			continue
		}
		field, _ := row[0].(string)
		params, _ := row[1].(map[string]interface{})
		// row[2] = type, row[3..] = value(s)
		last := row[len(row)-1]

		switch strings.ToLower(field) {
		case "fn":
			info.Name = fmt.Sprintf("%v", last)
		case "org":
			// org can be an array or a string
			switch v := last.(type) {
			case []interface{}:
				if len(v) > 0 {
					info.Org = fmt.Sprintf("%v", v[0])
				}
			default:
				info.Org = fmt.Sprintf("%v", v)
			}
		case "email":
			info.Email = fmt.Sprintf("%v", last)
		case "tel":
			val := fmt.Sprintf("%v", last)
			val = strings.TrimPrefix(val, "tel:")
			info.Phone = val
		case "adr":
			info.Address = parseVCardAddress(last, params)
		}

		// Country code from vCard parameters
		if params != nil && info.Country == "" {
			if cc, ok := params["cc"]; ok {
				info.Country = fmt.Sprintf("%v", cc)
			}
		}
	}
}

func parseVCardAddress(val interface{}, params map[string]interface{}) string {
	// Priority to the free-text label
	if params != nil {
		if label, ok := params["label"]; ok {
			s := fmt.Sprintf("%v", label)
			s = strings.ReplaceAll(s, "\\n", ", ")
			return strings.TrimSpace(s)
		}
	}
	// Array of components [po_box, ext, street, city, region, postal, country]
	if arr, ok := val.([]interface{}); ok {
		var parts []string
		for _, p := range arr {
			s := strings.TrimSpace(fmt.Sprintf("%v", p))
			if s != "" && s != "<nil>" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	}
	return fmt.Sprintf("%v", val)
}

func formatRDAPDate(raw string) string {
	layouts := []string{time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02T15:04:05.000Z"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format("02 Jan 2006 15:04 UTC")
		}
	}
	return raw
}
