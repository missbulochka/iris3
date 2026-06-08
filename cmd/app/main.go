package main

import (
	"flag"
	"iris3/internal/config"

	"go.uber.org/zap"
)

func main() {
	var mode string
	flag.StringVar(&mode, "mode", "production", "application mode (development)")
	flag.Parse()

	var zapLogger *zap.Logger

	if mode == "production" {
		zapLogger, _ = zap.NewProduction()
	} else {
		zapLogger, _ = zap.NewDevelopment()
	}

	defer zapLogger.Sync()
	zapLogger.Info("Running in " + mode + " mode")

	config, err := config.LoadConfig(mode)
	if err != nil {
		panic(err)
	}

	zapLogger.Info("application started", zap.Any("config", config))
}
