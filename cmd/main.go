package main

import (
	"log/slog"
	"meeting-room-booking/internal/config"

	slogzap "github.com/samber/slog-zap"
	"go.uber.org/zap"
)

const (
	EnvLocal = "local"
	EnvDev   = "dev"
	EnvProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)
	log.Info("starting application", slog.String("env", cfg.Env))	
}

func setupLogger(env string) *slog.Logger {
	var zapLogger *zap.Logger
	var err error

	switch env {
	case EnvLocal:
		zapLogger, err = zap.NewDevelopment()
	case EnvDev:
		zapLogger, err = zap.NewDevelopment()
	case EnvProd:
		zapLogger, err = zap.NewProduction()

	default:
		zapLogger, err = zap.NewProduction()
	}

	if err != nil {
		panic(err)
	}

	handler := slogzap.Option{
		Logger: zapLogger,
		Level:  slog.LevelDebug,
	}.NewZapHandler()

	log := slog.New(handler)

	return log
}
