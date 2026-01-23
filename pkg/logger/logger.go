package logger

import (
	"log/slog"
	"os"

	"github.com/huda7077/go-fiber-boilerplate/internal/config"
)

func NewLogger(cfg *config.Config) *slog.Logger {
	var handler slog.Handler

	slogLevel := slog.LevelInfo
	if cfg.IsDevelopment() {
		slogLevel = slog.LevelDebug
	}

	if cfg.IsDevelopment() {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slogLevel,
			AddSource: true,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slogLevel,
		})
	}

	return slog.New(handler).With(
		slog.String("service", "go-fiber-boilerplate"),
		slog.String("env", cfg.Env),
	)
}

func SetupDefault(cfg *config.Config) {
	slog.SetDefault(NewLogger(cfg))
}
