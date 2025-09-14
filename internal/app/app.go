package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/zhanssj/steam-news-notifier/internal/config"
	"github.com/zhanssj/steam-news-notifier/internal/news"
	"github.com/zhanssj/steam-news-notifier/internal/notifier"
	"github.com/zhanssj/steam-news-notifier/internal/persistence"
	"github.com/zhanssj/steam-news-notifier/pkg/logger"
)

type App struct {
	conf        *config.Config
	state       *persistence.NotifiedState
	newsService *news.Service
	tgBot       *notifier.TelegramBot
}

func NewApp(configPath string) (*App, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	l := logger.NewSlog(cfg.LogLevel)
	slog.SetDefault(l)

	slog.Info("Loaded config", "conf", cfg)

	st, err := persistence.Load(cfg.StateFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load state: %w", err)
	}

	slog.Info("Loaded notified news state", "state", st)

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	newsService := news.NewService(httpClient)

	telegramBot, err := notifier.NewTelegramBot(cfg.TelegramToken, cfg.ChatID)
	if err != nil {
		return nil, err
	}

	app := &App{
		conf:        cfg,
		state:       st,
		newsService: newsService,
		tgBot:       telegramBot,
	}
	return app, nil
}

func (a *App) Run() (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("app.Run: %w", err)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	go func() {
		ticker := time.NewTicker(time.Duration(a.conf.IntervalMinutes) * time.Minute)

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err = a.runJobsParallel(ctx); err != nil {
					slog.Error("Error running jobs", "error", err)
					cancel()
					return
				}
			}
		}
	}()

	<-ctx.Done()

	slog.Info("shutdown signal received, stopping...")
	cancel()
	slog.Info("shutdown complete")

	return nil
}

func (a *App) runJobsParallel(ctx context.Context) error {
	wg := &sync.WaitGroup{}
	wg.Add(len(a.conf.Games))

	for _, game := range a.conf.Games {
		go func() {
			defer wg.Done()
			err := a.job(ctx, game)
			if err != nil {
				slog.Warn("Error running job", "game", game.Name)
			}
		}()
	}

	wg.Wait()

	return persistence.Save(a.conf.StateFilePath, a.state)
}

func (a *App) job(ctx context.Context, game news.Game) error {
	newsItems, err := a.newsService.Fetch(ctx, game.AppID, 3)
	if err != nil {
		return err
	}

	if len(newsItems) == 0 {
		return nil
	}

	for i := len(newsItems) - 1; i >= 0; i-- {
		item := newsItems[i]
		if item.Gid == a.state.LastNotified[game.AppID] {
			slog.Info("News already sent", "title", item.Title, "game", game.Name)
			break
		}

		if err = a.tgBot.Send(game.Name, item.Title, item.URL); err != nil {
			slog.Error("News not sent", "error", err, "title", item.Title, "game", game.Name)
		}
	}

	a.state.LastNotified[game.AppID] = newsItems[len(newsItems)-1].Gid

	return nil
}
