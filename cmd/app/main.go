package main

import (
	"log/slog"
	"os"

	notifierapp "github.com/zhanssj/steam-news-notifier/internal/app"
)

func main() {
	app, err := notifierapp.NewApp(getConfigPath())
	if err != nil {
		slog.Error("Failed to init notifier app", "err", err)
		os.Exit(1)
	}

	if err = app.Run(); err != nil {
		slog.Error("Failed to run notifier app", "err", err)
		os.Exit(1)
	}
}

func getConfigPath() string {
	configPath := os.Getenv("BOT_CONFIG_PATH")
	if configPath != "" {
		return configPath
	}

	return "configs/config_local.json"
}
