package main

import (
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		ReadTimeout: time.Second * time.Duration(5),
	})

	app.Post("/private", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"msg": "test",
		})
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"msg": "Hi, I'am service 1",
		})
	})

	// Create channel for iddle connections.
	idleConnClose := make(chan struct{})

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt) // Catch OS Signal
		<-sigint

		// Received an interupted signal, shutdown.
		if err := app.Shutdown(); err != nil {
			log.Printf("Oops... Server is not shutting down!: %v", err)
		}

		close(idleConnClose)
	}()

	if err := app.Listen(":9091"); err != nil {
		log.Printf("Oops... Server is not running!: %v", err)
	}

	<-idleConnClose
}
