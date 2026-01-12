package main

import (
	"fmt"
	"log"
	"url-shortener/database"
	"url-shortener/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatal(" خطأ في قاعدة البيانات:", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "URL Shortener API",
	})

	app.Use(logger.New())
	app.Use(cors.New())

	api := app.Group("/api")

	api.Post("/shorten", handlers.ShortenURL)
	
	app.Get("/:code", handlers.RedirectURL)

	fmt.Println("http://localhost:8080")
	log.Fatal(app.Listen(":8080"))
}