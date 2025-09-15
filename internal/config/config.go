package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/zhanssj/steam-news-notifier/internal/news"
)

type Config struct {
	TelegramToken   string
	ChatID          int64
	IntervalMinutes int
	StateFilePath   string      `json:"state_path"`
	LogLevel        string      `json:"log_level"`
	Games           []news.Game `json:"games"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if err = godotenv.Load(); err != nil {
		slog.Warn("Error loading .env file", "error", err)
	}

	if token := os.Getenv("TELEGRAM_TOKEN"); token != "" {
		cfg.TelegramToken = token
	} else {
		return nil, fmt.Errorf("telegram token not provided")
	}

	if chat := os.Getenv("TELEGRAM_CHAT_ID"); chat != "" {
		var chatId int64
		if chatId, err = strconv.ParseInt(chat, 10, 64); err == nil {
			cfg.ChatID = chatId
		}
	}

	if cfg.ChatID == 0 {
		return nil, fmt.Errorf("telegram chat id not provided")
	}

	if pollInterval := os.Getenv("POLLING_INTERVAL_MINUTES"); pollInterval != "" {
		var pollIntervalMinutes int
		if pollIntervalMinutes, err = strconv.Atoi(pollInterval); err == nil {
			cfg.IntervalMinutes = pollIntervalMinutes
		}
	}

	if cfg.IntervalMinutes == 0 {
		cfg.IntervalMinutes = 1
	}

	return &cfg, nil
}
