package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/huda7077/go-fiber-boilerplate/internal/config"
	"github.com/huda7077/go-fiber-boilerplate/internal/database"
	"github.com/huda7077/go-fiber-boilerplate/internal/middleware"
	"github.com/huda7077/go-fiber-boilerplate/pkg/logger"
)

func main() {
	config.Load()
	logger.SetupDefault(config.Cfg)

	if !fiber.IsChild() {
		slog.Info("application starting", "port", config.Cfg.AppPort)
	}
	db := database.MustConnect()
	_ = db

	app := fiber.New(fiber.Config{
		AppName:      "Go Fiber Boilerplate",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  5 * time.Second,
		// Prefork:      config.Cfg.IsProduction(), // if you want to use prefork in production uncomment this
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			slog.Error("fiber error occurred",
				slog.String("path", c.Path()),
				slog.String("method", c.Method()),
				slog.Any("error", err),
			)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "internal server error",
			})
		},
	})

	app.Use(middleware.Recover())

	app.Use(middleware.Logger())

	app.Get("/", func(c *fiber.Ctx) error {
		slog.Info("root endpoint accessed", slog.String("ip", c.IP()))
		return c.SendString("Hello, World! 🌍")
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"env":    config.Cfg.Env,
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	listenAddr := fmt.Sprintf(":%d", config.Cfg.AppPort)
	if !fiber.IsChild() {
		slog.Info("server listening", "address", listenAddr)
	}

	if err := app.Listen(listenAddr); err != nil {
		slog.Error("server failed to start", slog.Any("error", err))
		os.Exit(1)
	}
}
