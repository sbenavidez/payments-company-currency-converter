package rates

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/payments-company/currency-converter/internal/config"
)

type ExchangeRateProvider interface {
	GetRateToUSD(currency string) (float64, error)
	GetRateFromUSD(currency string) (float64, error)
	GetAllRates() map[string]float64
	GetLastUpdated() time.Time
	IsSupportedCurrency(currency string) bool
}

type exchangeRateProvider struct {
	rates       map[string]float64
	lastUpdated time.Time
	mu          sync.RWMutex
}

func NewExchangeRateProvider(cfg config.ExchangeRatesConfig) ExchangeRateProvider {
	provider := &exchangeRateProvider{
		rates:       make(map[string]float64),
		lastUpdated: time.Now().UTC(),
	}

	for currency, rate := range cfg.DefaultRates {
		provider.rates[strings.ToUpper(currency)] = rate
	}

	return provider
}

func (p *exchangeRateProvider) GetRateToUSD(currency string) (float64, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	currency = strings.ToUpper(currency)

	if currency == "USD" {
		return 1.0, nil
	}

	rate, exists := p.rates[currency]
	if !exists {
		return 0, fmt.Errorf("unsupported currency: %s", currency)
	}

	return rate, nil
}

func (p *exchangeRateProvider) GetRateFromUSD(currency string) (float64, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	currency = strings.ToUpper(currency)

	if currency == "USD" {
		return 1.0, nil
	}

	rate, exists := p.rates[currency]
	if !exists {
		return 0, fmt.Errorf("unsupported currency: %s", currency)
	}

	if rate == 0 {
		return 0, fmt.Errorf("invalid exchange rate for currency: %s", currency)
	}

	return 1.0 / rate, nil
}

func (p *exchangeRateProvider) GetAllRates() map[string]float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	ratesCopy := make(map[string]float64)
	for k, v := range p.rates {
		ratesCopy[k] = v
	}

	return ratesCopy
}

func (p *exchangeRateProvider) GetLastUpdated() time.Time {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastUpdated
}

func (p *exchangeRateProvider) IsSupportedCurrency(currency string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	currency = strings.ToUpper(currency)
	_, exists := p.rates[currency]
	return exists
}
