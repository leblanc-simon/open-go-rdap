package config

type Config struct {
	Server struct {
		Host           string   `yaml:"host" env:"OGR_HOST"`
		Port           int      `yaml:"port" env:"OGR_PORT" env-default:"8080"`
		RateLimit      int      `yaml:"rate_limit" env:"OGR_RATE_LIMIT" env-default:"12"`
		TrustedProxies []string `yaml:"trusted_proxies" env:"OGR_TRUSTED_PROXIES"`
	} `yaml:"server"`

	Cors struct {
		Origin string `yaml:"origin" env:"OGR_CORS_ORIGIN"`
	} `yaml:"cors"`

	LogLevel string `yaml:"log_level" env:"OGR_LOG_LEVEL" env-default:"info"`
}

// IsDebug returns true when the configured log level is "debug".
func (c *Config) IsDebug() bool {
	return c.LogLevel == "debug"
}
