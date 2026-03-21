// Package main initializes and starts the Flight Search API server.
// It wires together providers, aggregator, services, and HTTP handlers,
// and configures dependencies such as Redis and localization.
package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"flight-search/aggregator"
	"flight-search/apperror"
	"flight-search/apperror/locales"
	"flight-search/handler"
	"flight-search/provider"
	"flight-search/service"
	"flight-search/utils"
)

var redisClient *redis.Client

// InitRedis initializes a Redis client using environment variables.
//
// Environment variables:
//   - REDIS_HOST
//   - REDIS_PORT
//   - REDIS_PASSWORD (optional)
//   - REDIS_DB (optional, default: 0)
//
// The function validates the connection by sending a PING command.
// It will terminate the application if Redis is not reachable.
func InitRedis() *redis.Client {
	host := os.Getenv("REDIS_HOST")
	port := os.Getenv("REDIS_PORT")
	password := os.Getenv("REDIS_PASSWORD")
	dbStr := os.Getenv("REDIS_DB")

	db := 0
	if dbStr != "" {
		if val, err := strconv.Atoi(dbStr); err == nil {
			db = val
		}
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     host + ":" + port,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("Cannot connect to Redis: %v", err)
	}

	return rdb
}

func main() {
	_ = godotenv.Load()
	if err := locales.LoadLocales(); err != nil {
		log.Fatalf("Failed to load locales: %v", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			if ae, ok := err.(apperror.AppError); ok {
				return apperror.Send(c, ae.Code, ae.Message)
			}

			log.Printf("Unknown error: %v", err)

			return c.Status(500).JSON(fiber.Map{
				"error": locales.T(c.Get("Accept-Language", "id"), "internal_server_error"),
			})
		},
	})

	providers := []provider.Provider{
		provider.NewBatikAirProvider(),
		provider.NewLionAirProvider(),
		provider.NewGarudaProvider(),
		provider.NewAirAsiaProvider(),
	}

	redisClient := InitRedis()
	cache := utils.NewRedisCache(redisClient)

	agg := aggregator.NewAggregator(providers, cache)
	svc := service.NewFlightService(agg)
	h := handler.NewFlightHandler(svc)

	app.Get("/flights", h.SearchFlights)

	port := os.Getenv("PORT")
	log.Printf("Server running on %s\n", port)
	if err := app.Listen(port); err != nil {
		log.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
