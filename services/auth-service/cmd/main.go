package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		ReadTimeout: time.Second * time.Duration(5),
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"msg": "auth-service is running"})
	})

	app.Get("/validate", func(c *fiber.Ctx) error {
		token := c.Get("Authorization")

		// Validate token
		if token != "Bearer token" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"msg": "Unauthorized"})
		}

		return c.JSON(fiber.Map{"msg": "Authorized"})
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

	if err := app.Listen(":9090"); err != nil {
		log.Printf("Oops... Server is not running!: %v", err)
	}

	<-idleConnClose
}
