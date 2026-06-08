package config

type EndpointConfig struct {
	Name      string `mapstructure:"name"`
	URL       string `mapstructure:"url"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
}
