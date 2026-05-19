package main

import (
	"grpc-auth-go/internal/app"
	"grpc-auth-go/internal/config"
	"log/slog"
)

func main() {
	cfg := config.MustLoad(config.Local)
	application := app.New(cfg.GRPC.Port, cfg.StoragePath)
	if application == nil {
		slog.Error("failed to initialize app")
		return
	}
	
	if err := application.Run(); err != nil {
		slog.Error("failed to run app", slog.Any("err", err))
	}
}
