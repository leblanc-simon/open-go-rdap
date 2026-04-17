// Package whois implements data retrieval via the WHOIS protocol (RFC 3912).
package whois

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
	"unicode"

	domainutil "rdap-lookup/internal/domain"
	"rdap-lookup/internal/model"
)

// ─── WHOIS server table by TLD ───────────────────────────────────────────────
// Source: IANA + community data
var servers = map[string]string{
	// gTLDs
	"com": "whois.verisign-grs.com", "net": "whois.verisign-grs.com",
	"org": "whois.pir.org", "info": "whois.afilias.net",
	"biz": "whois.biz", "int": "whois.iana.org",
	"edu": "whois.educause.edu", "gov": "whois.dotgov.gov",
	"mil": "whois.nic.mil", "arpa": "whois.iana.org",
	"aero": "whois.aero", "coop": "whois.nic.coop",
	"museum": "whois.museum", "travel": "whois.nic.travel",
	"jobs": "whois.nic.jobs", "tel": "whois.nic.tel",
	"mobi": "whois.dotmobiregistry.net", "pro": "whois.registrypro.pro",
	"cat": "whois.cat", "xxx": "whois.nic.xxx",
	"post": "whois.dotpostregistry.net",

	// ccTLDs Europe
	"ac": "whois.nic.ac", "ad": "whois.ripe.net", "ae": "whois.aeda.net.ae",
	"at": "whois.nic.at", "au": "whois.auda.org.au", "ax": "whois.ax",
	"az": "whois.ripe.net", "ba": "whois.ripe.net", "be": "whois.dns.be",
	"bg": "whois.register.bg", "by": "whois.ripe.net", "ch": "whois.nic.ch",
	"cy": "whois.ripe.net", "cz": "whois.nic.cz",
	"de": "whois.denic.de", "dk": "whois.dk-hostmaster.dk",
	"ee": "whois.tld.ee", "es": "whois.nic.es",
	"eu": "whois.eu", "fi": "whois.fi",
	"fo": "whois.fo", "fr": "whois.nic.fr",
	"gb": "whois.ripe.net", "gg": "whois.gg",
	"gi": "whois.afilias-srs.net", "gl": "whois.nic.gl",
	"gr": "whois.ripe.net", "hr": "whois.dns.hr",
	"hu": "whois.ripe.net", "ie": "whois.domainregistry.ie",
	"im": "whois.nic.im", "is": "whois.isnic.is",
	"it": "whois.nic.it", "je": "whois.je",
	"li": "whois.nic.li", "lt": "whois.domreg.lt",
	"lu": "whois.dns.lu", "lv": "whois.nic.lv",
	"mc": "whois.ripe.net", "md": "whois.ripe.net",
	"me": "whois.nic.me", "mk": "whois.ripe.net",
	"mt": "whois.ripe.net", "nl": "whois.domain-registry.nl",
	"no": "whois.norid.no", "pl": "whois.dns.pl",
	"pt": "whois.dns.pt", "ro": "whois.rotld.ro",
	"rs": "whois.rnids.rs", "ru": "whois.tcinet.ru",
	"se": "whois.iis.se", "si": "whois.arnes.si",
	"sk": "whois.sk-nic.sk", "sm": "whois.ripe.net",
	"su": "whois.tcinet.ru", "sx": "whois.sx",
	"tr": "whois.nic.tr", "ua": "whois.ua",
	"uk": "whois.nic.uk", "va": "whois.ripe.net",

	// ccTLDs Americas
	"ag": "whois.nic.ag", "ai": "whois.nic.ai",
	"ar": "whois.nic.ar", "as": "whois.nic.as",
	"bb": "whois.nic.bb", "bm": "whois.afilias-srs.net",
	"bo": "whois.nic.bo", "br": "whois.registro.br",
	"bs": "whois.nic.bs", "bz": "whois.belizenic.bz",
	"ca": "whois.cira.ca", "cl": "whois.nic.cl",
	"co": "whois.nic.co", "cr": "whois.nic.cr",
	"cu": "whois.nic.cu", "dm": "whois.nic.dm",
	"do": "whois.nic.do", "ec": "whois.nic.ec",
	"gd": "whois.nic.gd", "gp": "whois.ripe.net",
	"gs": "whois.nic.gs", "gt": "whois.nic.gt",
	"gy": "whois.registry.gy", "hn": "whois.ripe.net",
	"ht": "whois.nic.ht", "jm": "whois.jacada.com",
	"kn": "whois.nic.kn", "ky": "whois.kyregistry.ky",
	"lc": "whois.afilias-srs.net", "ms": "whois.nic.ms",
	"mx": "whois.mx", "ni": "whois.ripe.net",
	"pa": "whois.ripe.net", "pe": "kero.yachay.pe",
	"pr": "whois.nic.pr", "py": "whois.ripe.net",
	"sv": "whois.ripe.net", "tc": "whois.nic.tc",
	"tt": "whois.ripe.net", "us": "whois.nic.us",
	"uy": "whois.rau.net.uy", "vc": "whois.afilias-srs.net",
	"vi": "whois.ripe.net",

	// ccTLDs Asia-Pacific
	"af": "whois.nic.af", "am": "whois.amnic.net",
	"au_2ld": "whois.auda.org.au", "bn": "whois.bnnic.bn",
	"bt": "whois.netnames.net", "cc": "whois.nic.cc",
	"ck": "whois.nic.ck", "cn": "whois.cnnic.cn",
	"cx": "whois.nic.cx", "fj": "whois.fj.whois-servers.net",
	"ge": "whois.ripe.net", "gu": "whois.afilias-srs.net",
	"hk": "whois.hkirc.hk", "hm": "whois.registry.hm",
	"id": "whois.pandi.or.id", "il": "whois.isoc.org.il",
	"in": "whois.inregistry.net", "io": "whois.nic.io",
	"iq": "whois.cmc.iq", "ir": "whois.nic.ir",
	"jp": "whois.jprs.jp", "kg": "whois.domain.kg",
	"kh": "whois.cambodia.org", "ki": "whois.nic.ki",
	"kr": "whois.kr", "kz": "whois.nic.kz",
	"la": "whois.nic.la", "lk": "whois.nic.lk",
	"mn": "whois.nic.mn", "mo": "whois.monic.mo",
	"mp": "whois.nic.mp", "mv": "whois.nic.mv",
	"my": "whois.mynic.my", "nc": "whois.nc",
	"nf": "whois.nic.nf", "np": "whois.ripe.net",
	"nr": "whois.ripe.net", "nu": "whois.iis.nu",
	"nz": "whois.srs.net.nz", "pf": "whois.registry.pf",
	"pg": "whois.ripe.net", "ph": "whois.dot.ph",
	"pk": "whois.pknic.net.pk", "pw": "whois.nic.pw",
	"sb": "whois.nic.net.sb", "sg": "whois.sgnic.sg",
	"th": "whois.thnic.co.th", "tl": "whois.nic.tl",
	"tm": "whois.nic.tm", "to": "whois.tonic.to",
	"tv": "whois.nic.tv", "tw": "whois.twnic.net.tw",
	"tz": "whois.tznic.or.tz", "vn": "whois.vnnic.vn",
	"vu": "whois.nic.vu", "ws": "whois.website.ws",

	// ccTLDs Africa & Middle East
	"ae_2": "whois.aeda.net.ae", "ao": "whois.ripe.net",
	"bh": "whois.nic.bh", "bi": "whois.nic.bi",
	"bj": "whois.ripe.net", "bw": "whois.ripe.net",
	"cd": "whois.nic.cd", "cg": "whois.ripe.net",
	"ci": "whois.ripe.net", "cm": "whois.ripe.net",
	"cv": "whois.ripe.net", "dj": "whois.ripe.net",
	"dz": "whois.ripe.net", "eg": "whois.ripe.net",
	"er": "whois.ripe.net", "et": "whois.ripe.net",
	"ga": "whois.ripe.net", "gh": "whois.ripe.net",
	"gm": "whois.ripe.net", "gn": "whois.ripe.net",
	"gq": "whois.ripe.net", "gw": "whois.ripe.net",
	"jo": "whois.ripe.net", "ke": "whois.kenic.or.ke",
	"km": "whois.ripe.net", "kw": "whois.ripe.net",
	"lb": "whois.lbdr.org.lb", "lr": "whois.ripe.net",
	"ls": "whois.ripe.net", "ly": "whois.nic.ly",
	"ma": "whois.iam.net.ma", "mg": "whois.nic.mg",
	"ml": "whois.dot.ml", "mr": "whois.ripe.net",
	"mu": "whois.nic.mu", "mw": "whois.ripe.net",
	"mz": "whois.ripe.net", "na": "whois.na-nic.com.na",
	"ne": "whois.ripe.net", "ng": "whois.nira.org.ng",
	"om": "whois.registry.om", "qa": "whois.registry.qa",
	"re": "whois.nic.re", "rw": "whois.ripe.net",
	"sa": "whois.nic.net.sa", "sc": "whois.nic.sc",
	"sd": "whois.ripe.net", "sl": "whois.ripe.net",
	"sn": "whois.ripe.net", "so": "whois.nic.so",
	"sr": "whois.ripe.net", "st": "whois.nic.st",
	"sy": "whois.tld.sy", "sz": "whois.ripe.net",
	"td": "whois.ripe.net", "tg": "whois.nic.tg",
	"tn": "whois.ripe.net", "ug": "whois.co.ug",
	"ye": "whois.ripe.net", "za": "whois.registry.net.za",
	"zm": "whois.ripe.net", "zw": "whois.ripe.net",
}

// FindServer returns the WHOIS server for a given TLD.
// Falls back to whois.iana.org if the TLD is unknown.
func FindServer(tld string) string {
	tld = strings.ToLower(tld)
	if srv, ok := servers[tld]; ok {
		return srv
	}
	return "whois.iana.org"
}

// ─── WHOIS Client ─────────────────────────────────────────────────────────────

// sanitizeDomain rejects domains containing control characters
// to prevent WHOIS command injection.
func sanitizeDomain(domain string) error {
	for _, r := range domain {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("control character forbidden in domain: %q", domain)
		}
	}
	return nil
}

// Lookup performs a WHOIS query for a domain.
// Automatically follows WHOIS redirections ("WHOIS Server:" field).
func Lookup(ctx context.Context, domain string) (*model.DomainInfo, error) {
	if err := sanitizeDomain(domain); err != nil {
		return nil, err
	}

	info := &model.DomainInfo{
		Domain:      domain,
		AsciiDomain: domain,
		Source:      model.SourceWhois,
	}

	tld := domainutil.ExtractTLD(domain)
	server := FindServer(tld)
	info.WhoisServer = server

	raw, err := query(ctx, server, domain)
	if err != nil {
		return nil, fmt.Errorf("WHOIS %s: %v", server, err)
	}
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("empty WHOIS response from %s", server)
	}

	// Look for a referral server in the response
	parsed := parseText(raw)
	if parsed.WhoisServer != "" && !strings.EqualFold(parsed.WhoisServer, server) {
		raw2, err2 := query(ctx, parsed.WhoisServer, domain)
		if err2 == nil && strings.TrimSpace(raw2) != "" {
			// Only follow referral if it provides useful data.
			// Some registrars (e.g. whois.ovh.com for a .io) respond
			// "% 404" and would overwrite the registry response with nothing.
			parsed2 := parseText(raw2)
			if hasUsefulData(parsed2) {
				info.WhoisServer = parsed.WhoisServer + " (via " + server + ")"
				raw = raw2
				parsed = parsed2
			}
		}
	}

	info.WhoisRaw = cleanRaw(raw)
	mapParsedToInfo(parsed, info)
	return info, nil
}

// query performs the TCP connection on port 43 and sends the WHOIS query.
func query(ctx context.Context, server, domain string) (string, error) {
	var d net.Dialer
	d.Timeout = 10 * time.Second
	conn, err := d.DialContext(ctx, "tcp", server+":43")
	if err != nil {
		return "", fmt.Errorf("TCP connection: %w", err)
	}
	defer conn.Close()

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(20 * time.Second)
	}
	conn.SetDeadline(deadline)

	// Special queries depending on the registry
	q := buildQuery(server, domain)
	if _, err := fmt.Fprint(conn, q); err != nil {
		return "", fmt.Errorf("sending query: %w", err)
	}

	data, err := io.ReadAll(io.LimitReader(conn, 512<<10)) // max 512 KB
	if err != nil {
		return "", fmt.Errorf("reading: %w", err)
	}
	return string(data), nil
}

// buildQuery builds the WHOIS query adapted to the server.
func buildQuery(server, domain string) string {
	switch {
	case strings.Contains(server, "denic.de"):
		// DENIC (.de) requires a special flag
		return "-T dn " + domain + "\r\n"
	case strings.Contains(server, "dk-hostmaster"):
		// .dk uses "--show-handles"
		return "--show-handles " + domain + "\r\n"
	case strings.Contains(server, "jprs.jp"):
		// JPRS prefers "DOM "
		return "DOM " + strings.ToUpper(domain) + "\r\n"
	default:
		return domain + "\r\n"
	}
}

// ─── WHOIS text parsing ───────────────────────────────────────────────────────

type parsed struct {
	DomainName        string
	Registrar         string
	RegistrarURL      string
	RegistrarIANA     string
	CreatedDate       string
	UpdatedDate       string
	ExpiryDate        string
	Status            []string
	Nameservers       []string
	RegistrantName    string
	RegistrantOrg     string
	RegistrantEmail   string
	RegistrantCountry string
	AdminName         string
	AdminEmail        string
	TechName          string
	TechEmail         string
	DNSSec            string
	WhoisServer       string
}

// parseText extracts structured fields from a raw WHOIS text response.
func parseText(raw string) *parsed {
	p := &parsed{}
	lines := strings.Split(raw, "\n")

	get := func(keys ...string) string {
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "%") || strings.HasPrefix(trimmed, "#") {
				continue // comment
			}
			lower := strings.ToLower(trimmed)
			for _, key := range keys {
				prefix := strings.ToLower(key) + ":"
				if strings.HasPrefix(lower, prefix) {
					val := strings.TrimSpace(trimmed[len(key)+1:])
					if val != "" {
						return val
					}
				}
			}
		}
		return ""
	}

	getMulti := func(keys ...string) []string {
		seen := map[string]bool{}
		var result []string
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "%") || strings.HasPrefix(trimmed, "#") {
				continue
			}
			lower := strings.ToLower(trimmed)
			for _, key := range keys {
				prefix := strings.ToLower(key) + ":"
				if strings.HasPrefix(lower, prefix) {
					val := strings.TrimSpace(trimmed[len(key)+1:])
					// Take only the first token (hostname without comment)
					if fields := strings.Fields(val); len(fields) > 0 {
						val = fields[0]
					}
					low := strings.ToLower(val)
					if val != "" && !seen[low] {
						seen[low] = true
						result = append(result, val)
					}
				}
			}
		}
		return result
	}

	p.DomainName = get("Domain Name", "domain", "Domain")
	p.Registrar = get("Registrar", "Registrar Name", "Registrar Organization")
	p.RegistrarURL = get("Registrar URL", "Registrar Website")
	p.RegistrarIANA = get("Registrar IANA ID", "IANA ID")
	p.CreatedDate = get("Creation Date", "Created Date", "Created On", "Registered",
		"Registration Date", "created", "Domain Registration Date")
	p.UpdatedDate = get("Updated Date", "Last Updated Date", "Last Modified",
		"last-update", "changed", "Modified")
	p.ExpiryDate = get("Registry Expiry Date", "Registrar Registration Expiration Date",
		"Expiry Date", "Expiration Date", "Expires On", "paid-till", "Renewal Date")
	p.Status = getMulti("Domain Status", "Status", "state")
	p.Nameservers = getMulti("Name Server", "nserver", "Nameserver", "DNS")
	p.RegistrantName = get("Registrant Name", "Registrant")
	p.RegistrantOrg = get("Registrant Organization", "Registrant Organisation")
	p.RegistrantEmail = get("Registrant Email")
	p.RegistrantCountry = get("Registrant Country")
	p.AdminName = get("Admin Name", "Administrative Contact Name")
	p.AdminEmail = get("Admin Email")
	p.TechName = get("Tech Name", "Technical Contact Name")
	p.TechEmail = get("Tech Email")
	p.DNSSec = get("DNSSEC", "dnssec")
	p.WhoisServer = get("WHOIS Server", "Whois Server", "Registrar Whois Server")

	// Normalize nameservers to lowercase
	for i := range p.Nameservers {
		p.Nameservers[i] = strings.ToLower(p.Nameservers[i])
	}

	return p
}

func mapParsedToInfo(p *parsed, info *model.DomainInfo) {
	info.Status = p.Status

	// Deduplicate and clean nameservers
	seen := map[string]bool{}
	for _, ns := range p.Nameservers {
		ns = strings.TrimSuffix(strings.ToLower(ns), ".")
		if ns != "" && !seen[ns] {
			seen[ns] = true
			info.Nameservers = append(info.Nameservers, ns)
		}
	}

	if p.Registrar != "" || p.RegistrarIANA != "" {
		info.Registrar = &model.EntityInfo{
			Name: p.Registrar,
			IANA: p.RegistrarIANA,
		}
	}
	if p.RegistrantName != "" || p.RegistrantOrg != "" || p.RegistrantEmail != "" {
		info.Registrant = &model.EntityInfo{
			Name:    p.RegistrantName,
			Org:     p.RegistrantOrg,
			Email:   p.RegistrantEmail,
			Country: p.RegistrantCountry,
		}
	}
	if p.AdminName != "" || p.AdminEmail != "" {
		info.Admin = &model.EntityInfo{Name: p.AdminName, Email: p.AdminEmail}
	}
	if p.TechName != "" || p.TechEmail != "" {
		info.Tech = &model.EntityInfo{Name: p.TechName, Email: p.TechEmail}
	}

	// Dates → events (use i18n keys, resolved at template rendering time)
	if p.CreatedDate != "" {
		info.Events = append(info.Events, model.EventRow{Action: "event.registration", Date: fmtWhoisDate(p.CreatedDate)})
	}
	if p.UpdatedDate != "" {
		info.Events = append(info.Events, model.EventRow{Action: "event.last_changed", Date: fmtWhoisDate(p.UpdatedDate)})
	}
	if p.ExpiryDate != "" {
		info.Events = append(info.Events, model.EventRow{Action: "event.expiration", Date: fmtWhoisDate(p.ExpiryDate)})
	}

	dnssecLow := strings.ToLower(p.DNSSec)
	info.DNSSEC = strings.Contains(dnssecLow, "signed") || dnssecLow == "yes"
}

func fmtWhoisDate(raw string) string {
	raw = strings.TrimSpace(raw)
	// Try common formats
	for _, layout := range []string{
		time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05-07:00", "02-Jan-2006", "2006-01-02",
		"01/02/2006", "2006.01.02", "02.01.2006", "20060102",
		"January 2, 2006", "2 January 2006",
	} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.Format("02 Jan 2006")
		}
	}
	return raw
}

// cleanRaw removes excessive blank lines and non-printable characters.
func cleanRaw(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	blanks := 0
	for _, l := range lines {
		l = strings.TrimRightFunc(l, unicode.IsSpace)
		if l == "" {
			blanks++
			if blanks <= 1 {
				out = append(out, "")
			}
		} else {
			blanks = 0
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// hasUsefulData returns true if the parsed response contains at least one
// significant field (domain, registrar, dates, nameservers, or contact).
// Used to reject "% 404" or comment-only responses from some referral servers.
func hasUsefulData(p *parsed) bool {
	if p == nil {
		return false
	}
	if p.DomainName != "" || p.Registrar != "" || p.RegistrarIANA != "" {
		return true
	}
	if p.CreatedDate != "" || p.UpdatedDate != "" || p.ExpiryDate != "" {
		return true
	}
	if len(p.Nameservers) > 0 || len(p.Status) > 0 {
		return true
	}
	if p.RegistrantName != "" || p.RegistrantOrg != "" || p.RegistrantEmail != "" {
		return true
	}
	return false
}
