package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func LoadConfig(mode string) (*Config, error) {
	viper.SetConfigName("app")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	if mode == "development" {
		viper.SetConfigName(".secrets")
		err := viper.MergeInConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to read secrets config: %w", err)
		}
	}

	viper.SetEnvKeyReplacer(strings.NewReplacer(`.`, `__`))
	viper.AutomaticEnv()

	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
