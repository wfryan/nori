package rest

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"github.com/wfryan/nori/nama/internal/handlers"
)

func InitApi() {
	app := fiber.New(fiber.Config{
		Immutable: true,
	})

	app.Route("/api/v1", func(router fiber.Router) {
		router.Get("/transactions", handlers.GetTransactions)
	})

	log.Fatal().Msgf("Router exited: %s", app.Listen(":3001"))
}
