package config

type Config struct {
	Netbox  Netbox   `mapstructure:"netbox"`
	Sources []Source `mapstructure:"sources"`
}

type Netbox struct {
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	DisableTLS          bool   `mapstructure:"disable_tls"`
	ValidateCertificate bool   `mapstructure:"validate_certificate"`
	ApiToken            string `mapstructure:"api_token"`
}

type Source struct {
	Enabled             bool   `mapstructure:"enabled"`
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	DisableTLS          bool   `mapstructure:"disable_tls"`
	ValidateCertificate bool   `mapstructure:"validate_certificate"`
	TokenId             string `mapstructure:"token_id"`
	TokenSecret         string `mapstructure:"token_secret"`
}
