package model

import "fmt"

// Source indicates which protocol provided the data.
type Source int

const (
	SourceRDAP Source = iota
	SourceWhois
	SourceNone
)

func (s Source) String() string {
	switch s {
	case SourceRDAP:
		return "RDAP"
	case SourceWhois:
		return "WHOIS"
	default:
		return "unknown"
	}
}

// QueryType indicates the type of query performed.
type QueryType string

const (
	QueryDomain QueryType = "domain"
	QueryIP     QueryType = "ip"
	QueryASN    QueryType = "asn"
)

// DomainInfo holds all retrieved data for a lookup query.
type DomainInfo struct {
	Domain      string
	AsciiDomain string // punycode if IDN
	QueryType   QueryType
	Source      Source
	RDAPServer  string
	WhoisServer string
	Status      []string
	Registrar   *EntityInfo
	Registrant  *EntityInfo
	Admin       *EntityInfo
	Tech        *EntityInfo
	Abuse       *EntityInfo
	Nameservers []string
	Events      []EventRow
	DNSSEC      bool
	DSData      []DSData
	RawJSON     string // raw RDAP response
	WhoisRaw    string // raw WHOIS response
	Error       string
	Warnings    []string // non-blocking warnings

	// IP-specific fields
	IPVersion    string // v4 or v6
	StartAddr    string
	EndAddr      string
	Handle       string
	Name         string // network or ASN name
	Type         string // allocation type (ALLOCATED, ASSIGNED, etc.)
	Country      string
	ParentHandle string
	CIDRs        []CIDREntry

	// ASN-specific fields
	ASN      uint32
	StartASN uint32
	EndASN   uint32
}

// CIDREntry represents a CIDR block in an RDAP IP response.
type CIDREntry struct {
	V4Prefix string `json:"v4prefix,omitzero"`
	V6Prefix string `json:"v6prefix,omitzero"`
	Length   int    `json:"length"`
}

// APIResponse is the JSON representation exposed by the API.
type APIResponse struct {
	QueryType   string      `json:"queryType"`
	Domain      string      `json:"domain,omitzero"`
	AsciiDomain string      `json:"asciiDomain,omitzero"`
	Source      string      `json:"source"`
	RDAPServer  string      `json:"rdapServer,omitzero"`
	WhoisServer string      `json:"whoisServer,omitzero"`
	Status      []string    `json:"status,omitzero"`
	Registrar   *EntityInfo `json:"registrar,omitzero"`
	Registrant  *EntityInfo `json:"registrant,omitzero"`
	Admin       *EntityInfo `json:"admin,omitzero"`
	Tech        *EntityInfo `json:"tech,omitzero"`
	Abuse       *EntityInfo `json:"abuse,omitzero"`
	Nameservers []string    `json:"nameservers,omitzero"`
	Events      []EventRow  `json:"events,omitzero"`
	DNSSEC      bool        `json:"dnssec,omitzero"`
	DSData      []DSData    `json:"dsData,omitzero"`
	Warnings    []string    `json:"warnings,omitzero"`
	Error       string      `json:"error,omitzero"`

	// IP fields
	IP           string      `json:"ip,omitzero"`
	IPVersion    string      `json:"ipVersion,omitzero"`
	StartAddr    string      `json:"startAddress,omitzero"`
	EndAddr      string      `json:"endAddress,omitzero"`
	Handle       string      `json:"handle,omitzero"`
	Name         string      `json:"name,omitzero"`
	Type         string      `json:"type,omitzero"`
	Country      string      `json:"country,omitzero"`
	ParentHandle string      `json:"parentHandle,omitzero"`
	CIDRs        []CIDREntry `json:"cidrs,omitzero"`

	// ASN fields
	ASN      uint32 `json:"asn,omitzero"`
	StartASN uint32 `json:"startAutnum,omitzero"`
	EndASN   uint32 `json:"endAutnum,omitzero"`
}

// ToAPIResponse converts DomainInfo to APIResponse for JSON serialization.
func (d *DomainInfo) ToAPIResponse() APIResponse {
	qt := string(d.QueryType)
	if qt == "" {
		qt = "domain"
	}

	r := APIResponse{
		QueryType:   qt,
		Source:      d.Source.String(),
		RDAPServer:  d.RDAPServer,
		WhoisServer: d.WhoisServer,
		Status:      d.Status,
		Registrar:   d.Registrar,
		Registrant:  d.Registrant,
		Admin:       d.Admin,
		Tech:        d.Tech,
		Abuse:       d.Abuse,
		Nameservers: d.Nameservers,
		Events:      d.Events,
		DNSSEC:      d.DNSSEC,
		DSData:      d.DSData,
		Warnings:    d.Warnings,
		Error:       d.Error,
	}

	switch d.QueryType {
	case QueryIP:
		r.IP = d.Domain
		r.IPVersion = d.IPVersion
		r.StartAddr = d.StartAddr
		r.EndAddr = d.EndAddr
		r.Handle = d.Handle
		r.Name = d.Name
		r.Type = d.Type
		r.Country = d.Country
		r.ParentHandle = d.ParentHandle
		r.CIDRs = d.CIDRs
	case QueryASN:
		r.ASN = d.ASN
		r.Name = d.Name
		r.Handle = d.Handle
		r.Type = d.Type
		r.Country = d.Country
		r.StartASN = d.StartASN
		r.EndASN = d.EndASN
	default:
		r.Domain = d.Domain
		r.AsciiDomain = d.AsciiDomain
	}

	return r
}

type EntityInfo struct {
	Handle  string `json:"handle,omitzero"`
	Name    string `json:"name,omitzero"`
	Org     string `json:"org,omitzero"`
	Email   string `json:"email,omitzero"`
	Phone   string `json:"phone,omitzero"`
	Address string `json:"address,omitzero"`
	Country string `json:"country,omitzero"`
	IANA    string `json:"iana,omitzero"` // IANA Registrar ID
}

type EventRow struct {
	Action string `json:"action"`
	Date   string `json:"date"`
}

type DSData struct {
	KeyTag     int    `json:"keyTag"`
	Algorithm  int    `json:"algorithm"`
	DigestType int    `json:"digestType"`
	Digest     string `json:"digest"`
}

// NoRDAPError signals that the TLD is not supported by RDAP.
type NoRDAPError struct {
	Domain string
	TLD    string
}

func (e *NoRDAPError) Error() string {
	return "no RDAP server available for ." + e.TLD
}

// HTTPStatusError signals an HTTP error with an explicit status code.
type HTTPStatusError struct {
	Code int
	URL  string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("HTTP %d from %s", e.Code, e.URL)
}
