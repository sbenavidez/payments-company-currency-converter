package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/payments-company/currency-converter/internal/models"
	"github.com/payments-company/currency-converter/internal/services"
)

type ConversionHandler struct {
	service services.ConversionService
}

func NewConversionHandler(service services.ConversionService) *ConversionHandler {
	return &ConversionHandler{service: service}
}

func (h *ConversionHandler) ConvertCurrency(c *gin.Context) {
	var req models.ConversionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	if req.RequestSource == "" {
		req.RequestSource = "transaction-manager"
	}

	if req.TargetCurrency == "" {
		req.TargetCurrency = "USD"
	}

	response, err := h.service.ConvertCurrency(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to convert currency",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *ConversionHandler) GetConversion(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Conversion ID is required",
		})
		return
	}

	response, err := h.service.GetConversion(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Conversion not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *ConversionHandler) ListConversions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	conversions, total, err := h.service.ListConversions(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list conversions",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      conversions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *ConversionHandler) GetExchangeRates(c *gin.Context) {
	rates := h.service.GetExchangeRates()
	c.JSON(http.StatusOK, gin.H{
		"data":  rates,
		"count": len(rates),
	})
}

func (h *ConversionHandler) GetExchangeRate(c *gin.Context) {
	currency := c.Param("currency")
	if currency == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Currency code is required",
		})
		return
	}

	rate, err := h.service.GetExchangeRate(currency)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Exchange rate not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, rate)
}
