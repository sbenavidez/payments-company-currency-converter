package config

import "os"

type Config struct {
	DatabaseURL         string
	Port                string
	ExchangeRatesConfig ExchangeRatesConfig
}

type ExchangeRatesConfig struct {
	DefaultRates map[string]float64
}

func Load() *Config {
	return &Config{
		DatabaseURL:         getEnv("DATABASE_URL", "root:password@tcp(localhost:3306)/currency_converter_db?charset=utf8mb4&parseTime=True&loc=Local"),
		Port:                getEnv("PORT", "8080"),
		ExchangeRatesConfig: loadExchangeRatesConfig(),
	}
}

func loadExchangeRatesConfig() ExchangeRatesConfig {
	return ExchangeRatesConfig{
		DefaultRates: map[string]float64{
			"EUR": 1.0850,
			"GBP": 1.2650,
			"JPY": 0.0067,
			"CAD": 0.7400,
			"AUD": 0.6550,
			"CHF": 1.1200,
			"CNY": 0.1400,
			"INR": 0.0120,
			"MXN": 0.0580,
			"BRL": 0.2000,
			"KRW": 0.00075,
			"SGD": 0.7450,
			"HKD": 0.1280,
			"SEK": 0.0950,
			"NOK": 0.0920,
			"DKK": 0.1455,
			"NZD": 0.6100,
			"ZAR": 0.0550,
			"RUB": 0.0110,
			"TRY": 0.0310,
			"PLN": 0.2500,
			"THB": 0.0280,
			"IDR": 0.000063,
			"MYR": 0.2200,
			"PHP": 0.0180,
			"CZK": 0.0440,
			"ILS": 0.2750,
			"CLP": 0.0011,
			"AED": 0.2720,
			"SAR": 0.2665,
			"USD": 1.0000,
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
