package main

import (
	"log"
	"os"

	"github.com/payments-company/currency-converter/internal/config"
	"github.com/payments-company/currency-converter/internal/handlers"
	"github.com/payments-company/currency-converter/internal/rates"
	"github.com/payments-company/currency-converter/internal/repository"
	"github.com/payments-company/currency-converter/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := repository.NewDBConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := repository.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	exchangeRates := rates.NewExchangeRateProvider(cfg.ExchangeRatesConfig)
	conversionRepo := repository.NewConversionRepository(db)
	conversionService := services.NewConversionService(conversionRepo, exchangeRates)
	conversionHandler := handlers.NewConversionHandler(conversionService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	api := router.Group("/api/v1")
	{
		api.POST("/conversions", conversionHandler.ConvertCurrency)
		api.GET("/conversions/:id", conversionHandler.GetConversion)
		api.GET("/conversions", conversionHandler.ListConversions)
		api.GET("/rates", conversionHandler.GetExchangeRates)
		api.GET("/rates/:currency", conversionHandler.GetExchangeRate)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting currency converter service on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
