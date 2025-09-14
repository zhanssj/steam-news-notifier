package notifier

import (
	"fmt"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramBot struct {
	bot    *tgbotapi.BotAPI
	chatID int64
}

func NewTelegramBot(token string, chatID int64) (*TelegramBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	return &TelegramBot{
		bot:    bot,
		chatID: chatID,
	}, nil
}

func (t *TelegramBot) Send(gameName, title, url string) error {
	text := fmt.Sprintf("📰 *%s* — %s\n%s", gameName, title, url)
	msg := tgbotapi.NewMessage(t.chatID, text)
	msg.ParseMode = "Markdown"

	_, err := t.bot.Send(msg)
	if err != nil {
		slog.Error("failed to send TelegramBot message", slog.String("error", err.Error()))
	}

	return err
}
