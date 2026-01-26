package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/huda7077/go-fiber-boilerplate/configs"
	"github.com/huda7077/go-fiber-boilerplate/internal/delivery/http/middleware"
	"github.com/huda7077/go-fiber-boilerplate/pkg/exception"
	"github.com/huda7077/go-fiber-boilerplate/pkg/logger"
)

func main() {
	configs.Load()
	logger.SetupDefault(configs.Cfg)

	if !fiber.IsChild() {
		slog.Info("application starting", "port", configs.Cfg.AppPort)
	}
	db := configs.MustConnect()
	_ = db

	app := fiber.New(fiber.Config{
		AppName:      "Go Fiber Boilerplate",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  5 * time.Second,
		// Prefork:      configs.Cfg.IsProduction(), // if you want to use prefork in production uncomment this
		ErrorHandler: exception.ErrorHandler,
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
			"env":    configs.Cfg.Env,
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	listenAddr := fmt.Sprintf(":%d", configs.Cfg.AppPort)
	if !fiber.IsChild() {
		slog.Info("server listening", "address", listenAddr)
	}

	if err := app.Listen(listenAddr); err != nil {
		slog.Error("server failed to start", slog.Any("error", err))
		os.Exit(1)
	}
}
