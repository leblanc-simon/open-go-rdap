// Package config defines the application configuration. The web server and
// logging blocks are composed from the shared open-go-base fragments; the
// project-specific env prefix (OGR_) is applied here at the composition point.
package config

import "leblanc.io/open-go-base/appconf"

type Config struct {
	// Server expose OGR_HOST, OGR_PORT, OGR_RATE_LIMIT, OGR_TRUSTED_PROXIES.
	Server appconf.Web `yaml:"server" env-prefix:"OGR_"`

	Cors struct {
		Origin string `yaml:"origin" env:"OGR_CORS_ORIGIN" env-description:"Allowed CORS origin (empty = disabled)"`
	} `yaml:"cors"`

	// Log expose OGR_LOG_LEVEL, OGR_LOG_FORMAT, OGR_LOG_SOURCE.
	Log appconf.Logging `yaml:"logging" env-prefix:"OGR_"`
}
