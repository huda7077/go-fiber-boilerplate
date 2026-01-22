package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/huda7077/starticket-api/internal/config"
	"github.com/huda7077/starticket-api/internal/database"
)

func main() {
	config.Load()
	database.OpenConnection()

	app := fiber.New(fiber.Config{
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 5,
		Prefork:      true,
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	err := app.Listen(fmt.Sprintf(":%s", config.Cfg.AppPort))
	if err != nil {
		panic(err)
	}
}
