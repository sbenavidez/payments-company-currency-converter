package repository

import (
	"github.com/payments-company/currency-converter/internal/models"
	"gorm.io/gorm"
)

type ConversionRepository interface {
	Create(conversion *models.Conversion) error
	Update(conversion *models.Conversion) error
	FindByID(id string) (*models.Conversion, error)
	FindByTransactionID(transactionID string) (*models.Conversion, error)
	FindAll(limit, offset int) ([]models.Conversion, error)
	FindByCurrency(currency string, limit, offset int) ([]models.Conversion, error)
	Count() (int64, error)
}

type conversionRepository struct {
	db *gorm.DB
}

func NewConversionRepository(db *gorm.DB) ConversionRepository {
	return &conversionRepository{db: db}
}

func (r *conversionRepository) Create(conversion *models.Conversion) error {
	return r.db.Create(conversion).Error
}

func (r *conversionRepository) Update(conversion *models.Conversion) error {
	return r.db.Save(conversion).Error
}

func (r *conversionRepository) FindByID(id string) (*models.Conversion, error) {
	var conversion models.Conversion
	err := r.db.Where("id = ?", id).First(&conversion).Error
	if err != nil {
		return nil, err
	}
	return &conversion, nil
}

func (r *conversionRepository) FindByTransactionID(transactionID string) (*models.Conversion, error) {
	var conversion models.Conversion
	err := r.db.Where("transaction_id = ?", transactionID).First(&conversion).Error
	if err != nil {
		return nil, err
	}
	return &conversion, nil
}

func (r *conversionRepository) FindAll(limit, offset int) ([]models.Conversion, error) {
	var conversions []models.Conversion
	err := r.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&conversions).Error
	return conversions, err
}

func (r *conversionRepository) FindByCurrency(currency string, limit, offset int) ([]models.Conversion, error) {
	var conversions []models.Conversion
	err := r.db.Where("original_currency = ?", currency).Order("created_at DESC").Limit(limit).Offset(offset).Find(&conversions).Error
	return conversions, err
}

func (r *conversionRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Conversion{}).Count(&count).Error
	return count, err
}
