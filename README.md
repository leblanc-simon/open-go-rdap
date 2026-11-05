# OpenGoRDAP

<img src="./static/img/logo.png" width="256" height="256" align="center"  alt="OpenGoRDAP's logo"/>

A Go web application that queries the **RDAP** protocol (RFC 7483/7484) to
retrieve registration information for **domain names, IP addresses and AS
numbers**, with **automatic WHOIS fallback** (RFC 3912) when a domain's TLD is
not covered.

## How it works

```
0. Detect the query type (domain / IPv4 / IPv6 / ASN)
1. Load IANA bootstrap (dns.json / ipv4 / ipv6 / asn, RFC 7484)
   → find the exact RDAP server for the TLD, IP block or AS number
2. Direct RDAP query + registrar referral link follow
3. Domains only: if the TLD is missing from bootstrap → WHOIS fallback (TCP port 43)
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

Configuration is done via a YAML file and/or environment variables, using the
shared `open-go-base/appconf` package (built on
[cleanenv](https://github.com/ilyakaznacheev/cleanenv)).  
By default, the `config.yaml` file is read if it exists; otherwise only
environment variables are used. A fully commented starter file lives at
[`docs/examples/config.yaml`](docs/examples/config.yaml).

```bash
# Specify an alternative configuration file
./rdap-lookup -c /path/to/config.yaml
```

### YAML file

```yaml
server:
  host: "127.0.0.1"
  port: 8080
  rate_limit: 100
  # trusted_proxies: ["127.0.0.1/32"]  # required behind a reverse proxy

cors:
  origin: ""

logging:
  level: "error"  # default; set "debug" to enable per-request tracing
  format: "text"  # "text" or "json"
  source: false   # include source file:line in logs
```

### Environment variables

The server and logging settings come from the shared `open-go-base` `appconf.Web`
and `appconf.Logging` fragments (the `OGR_` prefix is applied at composition).

| Variable | Description | Default |
|----------|-------------|---------|
| `OGR_HOST` | Server listen IP | `127.0.0.1` |
| `OGR_PORT` | Server listen port | `8080` |
| `OGR_RATE_LIMIT` | Number of requests allowed per minute per IP | `100` |
| `OGR_TRUSTED_PROXIES` | Trusted proxy CIDRs (comma-separated) | |
| `OGR_CORS_ORIGIN` | Allowed CORS origin (empty = disabled) | |
| `OGR_LOG_LEVEL` | Log level (`debug`, `info`, `warn`, `error`) | `error` |
| `OGR_LOG_FORMAT` | Log output format (`text` or `json`) | `text` |
| `OGR_LOG_SOURCE` | Include source `file:line` in logs | `false` |

Example:

```bash
OGR_PORT=9090 OGR_RATE_LIMIT=30 ./rdap-lookup
# Bind all interfaces (default is loopback 127.0.0.1)
OGR_HOST=0.0.0.0 ./rdap-lookup
```

### Behind a reverse proxy

The default listen host is `127.0.0.1`, so the service is meant to run behind a
reverse proxy (see `docs/examples/`). `X-Forwarded-For` / `X-Real-IP` are only
trusted when the connection originates from an address listed in
`OGR_TRUSTED_PROXIES`. **Set it to your proxy's address**, otherwise every request
appears to come from the proxy and all clients share a single rate-limit bucket:

```bash
# nginx on the same host forwarding X-Forwarded-For / X-Real-IP
OGR_TRUSTED_PROXIES=127.0.0.1/32 ./rdap-lookup
```

### Upgrading notes

- **Listen host** now defaults to `127.0.0.1` (previously all interfaces). Set
  `OGR_HOST=0.0.0.0` to restore binding on every interface.
- **Logging config** moved from the top-level `log_level:` key to a nested
  `logging:` block (`level` / `format` / `source`). An old `log_level:` entry in a
  YAML file is silently ignored — migrate it to `logging.level:`. The
  `OGR_LOG_LEVEL` environment variable is unchanged. The default level is now
  `error` (was `info`).
- **Default rate limit** changed from `12` to `100` req/min per IP. Set
  `OGR_RATE_LIMIT` to keep a stricter value.

### Logging

Logs are emitted as **structured records** via `log/slog`, configured by the shared
`open-go-base/logx` logger.

- `OGR_LOG_LEVEL` controls verbosity. Set it to `debug` to see per-request tracing
  (RDAP server selection, referrals, bootstrap loads). At the default `error` level
  only errors are logged.
- `OGR_LOG_FORMAT=json` switches from the human-readable text handler to JSON, suitable
  for log shippers. `OGR_LOG_SOURCE=true` adds the source `file:line`.
- The startup banner (listen address, routes, settings) is always written to stderr,
  independently of the log level.

```bash
# Verbose JSON logs for debugging
OGR_LOG_LEVEL=debug OGR_LOG_FORMAT=json ./rdap-lookup
```

```json
{"time":"2026-06-03T00:28:08Z","level":"DEBUG","msg":"rdap: response received","url":"https://rdap.verisign.com/com/v1/domain/example.com"}
```

## Endpoints

| URL | Description |
|-----|-------------|
| `GET /` | Web interface |
| `GET /about` | About page |
| `GET /lookup?query=example.com` | HTML result |
| `GET /api/lookup?query=example.com` | JSON result |
| `GET /api/status` | IANA bootstrap status |

The `query` parameter accepts a **domain name**, an **IPv4/IPv6 address** or an
**AS number** (e.g. `8.8.8.8`, `AS15169`); the query type is auto-detected. The
legacy `domain` parameter is still accepted as an alias for backward
compatibility.

## Localization

The UI and error messages are available in **7 languages** (English, French, German,
Italian, Spanish, Chinese, Russian), powered by the shared `open-go-base/i18n` library.
Translations live in `locales/*.yaml` and are embedded into the binary (no files to
deploy alongside it).

The language is negotiated per request: the optional `?lang=` query parameter wins,
otherwise the `Accept-Language` header is matched, falling back to English.

```bash
# Force French regardless of the browser's Accept-Language
curl 'http://localhost:8080/?lang=fr'
```

## Structure

```
.
├── main.go                        # HTTP server, routing, embedded assets
├── templates/
│   ├── index.html                 # Search page
│   ├── about.html                 # About page
│   └── result.html                # Results page (RDAP + WHOIS)
├── locales/                       # Embedded UI translations (open-go-base/i18n, one YAML per language)
├── static/                        # Static assets (CSS, JS, fonts)
└── internal/
    ├── config/config.go           # Configuration struct (open-go-base/appconf fragments)
    ├── domain/domain.go           # Domain utilities (ExtractTLD)
    ├── query/query.go             # Query type detection (domain / IPv4 / IPv6 / ASN)
    ├── model/model.go             # Shared types + API DTO
    ├── bootstrap/bootstrap.go     # IANA Bootstrap RFC 7484 (24h cache)
    ├── middleware/                # HTTP middleware (rate limit, CORS, real IP, Link, security headers)
    ├── handler/
    │   ├── handler.go             # App, lookup dispatch, template helpers
    │   ├── api.go                 # JSON API handler
    │   ├── index.go               # Home page handler
    │   ├── about.go               # About page handler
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