# OpenGoRDAP

<img src="./static/img/logo.png" width="256" height="256" align="center"  alt="OpenGoRDAP's logo"/>

A Go web application that queries the **RDAP** protocol (RFC 7483/7484) to
retrieve domain name registration information, with **automatic WHOIS fallback**
(RFC 3912) when the TLD is not covered.

## How it works

```
1. Load IANA bootstrap (dns.json, RFC 7484)
   → find the exact RDAP server for each TLD
2. Direct RDAP query + registrar referral link follow
3. If TLD is missing from bootstrap → WHOIS fallback (TCP port 43)
   → WHOIS referral follow ("WHOIS Server:" field)
```

## Quick start

```bash
go run .
# or
go build -o rdap-lookup && ./rdap-lookup
```

Then open http://localhost:8080

## Configuration

Configuration is done via a YAML file and/or environment variables
(using [cleanenv](https://github.com/ilyakaznacheev/cleanenv)).  
By default, the `config.yaml` file is read if it exists; otherwise only
environment variables are used.

```bash
# Specify an alternative configuration file
./rdap-lookup -c /path/to/config.yaml
```

### YAML file

```yaml
server:
  host: ""
  port: 8080
  rate_limit: 12

cors:
  origin: ""

log_level: "info"  # "debug" to enable request logging
```

### Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OGR_HOST` | Server listen IP (empty = all interfaces) | |
| `OGR_PORT` | Server listen port | `8080` |
| `OGR_RATE_LIMIT` | Number of requests allowed per minute per IP | `12` |
| `OGR_CORS_ORIGIN` | Allowed CORS origin (empty = disabled) | |
| `OGR_LOG_LEVEL` | Log level (`info` or `debug`) | `info` |

Example:

```bash
OGR_PORT=9090 OGR_RATE_LIMIT=30 ./rdap-lookup
# Listen on localhost only
OGR_HOST=127.0.0.1 ./rdap-lookup
```

## Endpoints

| URL | Description |
|-----|-------------|
| `GET /` | Web interface |
| `GET /lookup?domain=example.com` | HTML result |
| `GET /api/lookup?domain=example.com` | JSON result |
| `GET /api/status` | IANA bootstrap status |

## Structure

```
.
├── main.go                        # HTTP server, routing, embedded assets
├── templates/
│   ├── index.html                 # Search page
│   └── result.html                # Results page (RDAP + WHOIS)
├── static/                        # Static assets (CSS, JS, fonts)
└── internal/
    ├── config/config.go           # Configuration struct (cleanenv)
    ├── domain/domain.go           # Domain utilities (ExtractTLD)
    ├── model/model.go             # Shared types + API DTO
    ├── bootstrap/bootstrap.go     # IANA Bootstrap RFC 7484 (24h cache)
    ├── handler/
    │   ├── handler.go             # App, rate limiter, middleware, lookup
    │   ├── api.go                 # JSON API handler
    │   ├── index.go               # Home page handler
    │   ├── lookup.go              # HTML result handler
    │   └── status.go              # Bootstrap status handler
    ├── rdap/rdap.go               # RDAP client + vCard/jCard parsing
    ├── status/status.go           # EPP status descriptions
    └── whois/whois.go             # WHOIS TCP port 43 client + parsing
```

## What is extracted

**Via RDAP:**
- EPP statuses (with RFC 7483 tooltips)
- Dates (registration, expiration, last modified)
- Registrar (name, IANA ID, email, phone)
- Registrant / Admin / Tech (vCard/jCard, RFC 6350)
- Nameservers
- DNSSEC (delegation signed, DS records)
- RDAP server used + registrar referral followed
- Full raw JSON

**Via WHOIS (fallback):**
- Dates, statuses, nameservers
- Registrar + contacts (depending on registry availability)
- Basic DNSSEC
- Full raw text
- Clear indication that RDAP was not available

## Tests

```bash
go test ./...
```

## References

- RFC 7483 — RDAP Object Classes
- RFC 7484 — Finding the RDAP Service (IANA Bootstrap)
- RFC 7095 — jCard
- RFC 3912 — WHOIS Protocol
- [client.rdap.org](https://github.com/rdap-org/client.rdap.org) (inspiration)

## License

[WTFPL](https://www.wtfpl.net/)

## Authors

* Simon Leblanc <contact@leblanc-simon.eu>
* [Claude.ai](https://claude.ai/)
* [Junie](https://www.jetbrains.com/fr-fr/junie/)