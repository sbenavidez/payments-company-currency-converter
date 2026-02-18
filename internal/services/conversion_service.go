package services

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/payments-company/currency-converter/internal/models"
	"github.com/payments-company/currency-converter/internal/rates"
	"github.com/payments-company/currency-converter/internal/repository"
)

type ConversionService interface {
	ConvertCurrency(req *models.ConversionRequest) (*models.ConversionResponse, error)
	GetConversion(id string) (*models.ConversionResponse, error)
	ListConversions(page, pageSize int) ([]models.ConversionResponse, int64, error)
	GetExchangeRates() []models.ExchangeRateInfo
	GetExchangeRate(currency string) (*models.ExchangeRateInfo, error)
}

type conversionService struct {
	repo          repository.ConversionRepository
	rateProvider  rates.ExchangeRateProvider
}

func NewConversionService(repo repository.ConversionRepository, rateProvider rates.ExchangeRateProvider) ConversionService {
	return &conversionService{
		repo:         repo,
		rateProvider: rateProvider,
	}
}

func (s *conversionService) ConvertCurrency(req *models.ConversionRequest) (*models.ConversionResponse, error) {
	now := time.Now().UTC()
	sourceCurrency := strings.ToUpper(req.SourceCurrency)
	targetCurrency := strings.ToUpper(req.TargetCurrency)

	if targetCurrency == "" {
		targetCurrency = "USD"
	}

	conversion := &models.Conversion{
		ID:               uuid.New().String(),
		TransactionID:    req.TransactionID,
		OriginalAmount:   req.Amount,
		OriginalCurrency: sourceCurrency,
		TargetCurrency:   targetCurrency,
		Status:           models.StatusPending,
		RequestSource:    req.RequestSource,
		RequestTimestamp: now,
	}

	if err := s.repo.Create(conversion); err != nil {
		return nil, fmt.Errorf("failed to create conversion record: %w", err)
	}

	result, err := s.performConversion(conversion, sourceCurrency, targetCurrency, req.Amount)
	if err != nil {
		conversion.Status = models.StatusFailed
		conversion.ErrorMessage = err.Error()
		s.repo.Update(conversion)
		return nil, fmt.Errorf("conversion failed: %w", err)
	}

	completedTime := time.Now().UTC()
	conversion.ConvertedAmount = result.convertedAmount
	conversion.ExchangeRate = result.exchangeRate
	conversion.InverseRate = result.inverseRate
	conversion.Status = models.StatusCompleted
	conversion.CompletedTimestamp = &completedTime

	if err := s.repo.Update(conversion); err != nil {
		return nil, fmt.Errorf("failed to update conversion record: %w", err)
	}

	return conversion.ToResponse(), nil
}

type conversionResult struct {
	convertedAmount float64
	exchangeRate    float64
	inverseRate     float64
}

func (s *conversionService) performConversion(conversion *models.Conversion, sourceCurrency, targetCurrency string, amount float64) (*conversionResult, error) {
	if sourceCurrency == targetCurrency {
		return &conversionResult{
			convertedAmount: amount,
			exchangeRate:    1.0,
			inverseRate:     1.0,
		}, nil
	}

	if !s.rateProvider.IsSupportedCurrency(sourceCurrency) {
		return nil, fmt.Errorf("unsupported source currency: %s", sourceCurrency)
	}

	if !s.rateProvider.IsSupportedCurrency(targetCurrency) {
		return nil, fmt.Errorf("unsupported target currency: %s", targetCurrency)
	}

	sourceToUSD, err := s.rateProvider.GetRateToUSD(sourceCurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to get rate for source currency: %w", err)
	}

	amountInUSD := amount * sourceToUSD

	var finalAmount float64
	var exchangeRate float64

	if targetCurrency == "USD" {
		finalAmount = amountInUSD
		exchangeRate = sourceToUSD
	} else {
		usdToTarget, err := s.rateProvider.GetRateFromUSD(targetCurrency)
		if err != nil {
			return nil, fmt.Errorf("failed to get rate for target currency: %w", err)
		}
		finalAmount = amountInUSD * usdToTarget
		exchangeRate = sourceToUSD * usdToTarget
	}

	finalAmount = math.Round(finalAmount*10000) / 10000

	var inverseRate float64
	if exchangeRate != 0 {
		inverseRate = 1.0 / exchangeRate
	}

	return &conversionResult{
		convertedAmount: finalAmount,
		exchangeRate:    exchangeRate,
		inverseRate:     inverseRate,
	}, nil
}

func (s *conversionService) GetConversion(id string) (*models.ConversionResponse, error) {
	conversion, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("conversion not found: %w", err)
	}
	return conversion.ToResponse(), nil
}

func (s *conversionService) ListConversions(page, pageSize int) ([]models.ConversionResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	conversions, err := s.repo.FindAll(pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list conversions: %w", err)
	}

	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count conversions: %w", err)
	}

	responses := make([]models.ConversionResponse, len(conversions))
	for i, conv := range conversions {
		responses[i] = *conv.ToResponse()
	}

	return responses, total, nil
}

func (s *conversionService) GetExchangeRates() []models.ExchangeRateInfo {
	rates := s.rateProvider.GetAllRates()
	lastUpdated := s.rateProvider.GetLastUpdated()

	result := make([]models.ExchangeRateInfo, 0, len(rates))
	for currency, rateToUSD := range rates {
		var rateFromUSD float64
		if rateToUSD != 0 {
			rateFromUSD = 1.0 / rateToUSD
		}

		result = append(result, models.ExchangeRateInfo{
			Currency:    currency,
			RateToUSD:   rateToUSD,
			RateFromUSD: rateFromUSD,
			UpdatedAt:   lastUpdated.Format(time.RFC3339),
		})
	}

	return result
}

func (s *conversionService) GetExchangeRate(currency string) (*models.ExchangeRateInfo, error) {
	currency = strings.ToUpper(currency)

	if !s.rateProvider.IsSupportedCurrency(currency) {
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}

	rateToUSD, err := s.rateProvider.GetRateToUSD(currency)
	if err != nil {
		return nil, err
	}

	rateFromUSD, err := s.rateProvider.GetRateFromUSD(currency)
	if err != nil {
		return nil, err
	}

	return &models.ExchangeRateInfo{
		Currency:    currency,
		RateToUSD:   rateToUSD,
		RateFromUSD: rateFromUSD,
		UpdatedAt:   s.rateProvider.GetLastUpdated().Format(time.RFC3339),
	}, nil
}
