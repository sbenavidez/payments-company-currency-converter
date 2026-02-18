package models

import (
	"time"
)

type ConversionStatus string

const (
	StatusPending   ConversionStatus = "PENDING"
	StatusCompleted ConversionStatus = "COMPLETED"
	StatusFailed    ConversionStatus = "FAILED"
)

type Conversion struct {
	ID                 string           `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TransactionID      string           `gorm:"type:varchar(36);index" json:"transaction_id"`
	OriginalAmount     float64          `gorm:"type:decimal(15,4);not null" json:"original_amount"`
	OriginalCurrency   string           `gorm:"type:varchar(3);not null" json:"original_currency"`
	ConvertedAmount    float64          `gorm:"type:decimal(15,4);not null" json:"converted_amount"`
	TargetCurrency     string           `gorm:"type:varchar(3);not null;default:'USD'" json:"target_currency"`
	ExchangeRate       float64          `gorm:"type:decimal(15,8);not null" json:"exchange_rate"`
	InverseRate        float64          `gorm:"type:decimal(15,8);not null" json:"inverse_rate"`
	Status             ConversionStatus `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"`
	ErrorMessage       string           `gorm:"type:varchar(255)" json:"error_message,omitempty"`
	RequestSource      string           `gorm:"type:varchar(50)" json:"request_source"`
	RequestTimestamp   time.Time        `gorm:"not null" json:"request_timestamp"`
	CompletedTimestamp *time.Time       `json:"completed_timestamp,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

type ConversionRequest struct {
	TransactionID    string  `json:"transaction_id" binding:"required"`
	Amount           float64 `json:"amount" binding:"required,gt=0"`
	SourceCurrency   string  `json:"source_currency" binding:"required,len=3"`
	TargetCurrency   string  `json:"target_currency"`
	RequestSource    string  `json:"request_source"`
}

type ConversionResponse struct {
	ID                 string           `json:"id"`
	TransactionID      string           `json:"transaction_id"`
	OriginalAmount     float64          `json:"original_amount"`
	OriginalCurrency   string           `json:"original_currency"`
	ConvertedAmount    float64          `json:"converted_amount"`
	TargetCurrency     string           `json:"target_currency"`
	ExchangeRate       float64          `json:"exchange_rate"`
	InverseRate        float64          `json:"inverse_rate"`
	Status             ConversionStatus `json:"status"`
	ErrorMessage       string           `json:"error_message,omitempty"`
	RequestSource      string           `json:"request_source,omitempty"`
	RequestTimestamp   time.Time        `json:"request_timestamp"`
	CompletedTimestamp *time.Time       `json:"completed_timestamp,omitempty"`
}

type ExchangeRateInfo struct {
	Currency    string  `json:"currency"`
	RateToUSD   float64 `json:"rate_to_usd"`
	RateFromUSD float64 `json:"rate_from_usd"`
	UpdatedAt   string  `json:"updated_at"`
}

func (c *Conversion) ToResponse() *ConversionResponse {
	return &ConversionResponse{
		ID:                 c.ID,
		TransactionID:      c.TransactionID,
		OriginalAmount:     c.OriginalAmount,
		OriginalCurrency:   c.OriginalCurrency,
		ConvertedAmount:    c.ConvertedAmount,
		TargetCurrency:     c.TargetCurrency,
		ExchangeRate:       c.ExchangeRate,
		InverseRate:        c.InverseRate,
		Status:             c.Status,
		ErrorMessage:       c.ErrorMessage,
		RequestSource:      c.RequestSource,
		RequestTimestamp:   c.RequestTimestamp,
		CompletedTimestamp: c.CompletedTimestamp,
	}
}
