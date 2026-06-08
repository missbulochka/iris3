package config

type Config struct {
	AppConfig AppConfig `mapstructure:"app"`
}

type AppConfig struct {
	Endpoints []EndpointConfig `mapstructure:"endpoints"`
}
