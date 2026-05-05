package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"wex-challenge/API/internal/domain"
	"wex-challenge/API/internal/repository"
	"wex-challenge/API/internal/treasury"

	"github.com/google/uuid"
)

var (
	ErrInvalidDescription      = errors.New("description must be between 1 and 50 characters")
	ErrInvalidTransactionDate  = errors.New("transaction_date must be in format YYYY-MM-DD")
	ErrInvalidPurchaseAmount   = errors.New("purchase_amount must be a valid positive amount")
	ErrConversionUnavailable   = errors.New("purchase cannot be converted to target currency")
	ErrRateProviderFailure     = errors.New("currency rate provider unavailable")
)

type ExchangeRateProvider interface {
	GetRate(ctx context.Context, targetCurrency string, purchaseDate time.Time) (float64, time.Time, error)
}

type PurchaseService struct {
	repo         repository.PurchaseRepository
	rateProvider ExchangeRateProvider
}

type CreatePurchaseInput struct {
	Description     string
	TransactionDate string
	PurchaseAmount  float64
}

type PurchaseResult struct {
	ID              string  `json:"id"`
	Description     string  `json:"description"`
	TransactionDate string  `json:"transaction_date"`
	PurchaseAmount  float64 `json:"purchase_amount"`
}

type ConvertedPurchaseResult struct {
	ID                string  `json:"id"`
	Description       string  `json:"description"`
	TransactionDate   string  `json:"transaction_date"`
	OriginalUSDAmount float64 `json:"original_usd_amount"`
	ExchangeRate      float64 `json:"exchange_rate"`
	TargetCurrency    string  `json:"target_currency"`
	ConvertedAmount   float64 `json:"converted_amount"`
}

func NewPurchaseService(repo repository.PurchaseRepository, rateProvider ExchangeRateProvider) *PurchaseService {
	return &PurchaseService{repo: repo, rateProvider: rateProvider}
}

func (s *PurchaseService) CreatePurchase(ctx context.Context, input CreatePurchaseInput) (*PurchaseResult, error) {
	description := strings.TrimSpace(input.Description)
	if len(description) == 0 || len(description) > 50 {
		return nil, ErrInvalidDescription
	}

	transactionDate, err := time.Parse(time.DateOnly, input.TransactionDate)
	if err != nil {
		return nil, ErrInvalidTransactionDate
	}

	if input.PurchaseAmount <= 0 {
		return nil, ErrInvalidPurchaseAmount
	}

	amountCents := int64(math.Round(input.PurchaseAmount * 100))
	if amountCents <= 0 {
		return nil, ErrInvalidPurchaseAmount
	}

	purchase := &domain.Purchase{
		ID:              uuid.NewString(),
		Description:     description,
		TransactionDate: transactionDate,
		AmountUSDCents:  amountCents,
	}

	if err := s.repo.Create(ctx, purchase); err != nil {
		return nil, fmt.Errorf("create purchase: %w", err)
	}

	return &PurchaseResult{
		ID:              purchase.ID,
		Description:     purchase.Description,
		TransactionDate: purchase.TransactionDate.Format(time.DateOnly),
		PurchaseAmount:  centsToAmount(purchase.AmountUSDCents),
	}, nil
}

func (s *PurchaseService) GetPurchaseInCurrency(ctx context.Context, purchaseID string, targetCurrency string) (*ConvertedPurchaseResult, error) {
	if strings.TrimSpace(targetCurrency) == "" {
		return nil, fmt.Errorf("target_currency is required")
	}

	purchase, err := s.repo.GetByID(ctx, purchaseID)
	if err != nil {
		return nil, err
	}

	exchangeRate, _, err := s.rateProvider.GetRate(ctx, targetCurrency, purchase.TransactionDate)
	if err != nil {
		if errors.Is(err, treasury.ErrNoRateFound) {
			return nil, ErrConversionUnavailable
		}
		return nil, ErrRateProviderFailure
	}

	originalUSD := centsToAmount(purchase.AmountUSDCents)
	converted := roundToTwoDecimals(originalUSD * exchangeRate)

	return &ConvertedPurchaseResult{
		ID:                purchase.ID,
		Description:       purchase.Description,
		TransactionDate:   purchase.TransactionDate.Format(time.DateOnly),
		OriginalUSDAmount: originalUSD,
		ExchangeRate:      exchangeRate,
		TargetCurrency:    targetCurrency,
		ConvertedAmount:   converted,
	}, nil
}

func (s *PurchaseService) ListPurchases(ctx context.Context) ([]PurchaseResult, error) {
	purchases, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list purchases: %w", err)
	}

	results := make([]PurchaseResult, 0, len(purchases))
	for _, purchase := range purchases {
		results = append(results, PurchaseResult{
			ID:              purchase.ID,
			Description:     purchase.Description,
			TransactionDate: purchase.TransactionDate.Format(time.DateOnly),
			PurchaseAmount:  centsToAmount(purchase.AmountUSDCents),
		})
	}

	return results, nil
}

func (s *PurchaseService) ListPurchasesInCurrency(ctx context.Context, targetCurrency string) ([]ConvertedPurchaseResult, error) {
	if strings.TrimSpace(targetCurrency) == "" {
		return nil, fmt.Errorf("target_currency is required")
	}

	purchases, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list purchases: %w", err)
	}

	results := make([]ConvertedPurchaseResult, 0, len(purchases))
	for _, purchase := range purchases {
		exchangeRate, _, err := s.rateProvider.GetRate(ctx, targetCurrency, purchase.TransactionDate)
		if err != nil {
			if errors.Is(err, treasury.ErrNoRateFound) {
				return nil, ErrConversionUnavailable
			}
			return nil, ErrRateProviderFailure
		}

		originalUSD := centsToAmount(purchase.AmountUSDCents)
		converted := roundToTwoDecimals(originalUSD * exchangeRate)

		results = append(results, ConvertedPurchaseResult{
			ID:                purchase.ID,
			Description:       purchase.Description,
			TransactionDate:   purchase.TransactionDate.Format(time.DateOnly),
			OriginalUSDAmount: originalUSD,
			ExchangeRate:      exchangeRate,
			TargetCurrency:    targetCurrency,
			ConvertedAmount:   converted,
		})
	}

	return results, nil
}

func centsToAmount(cents int64) float64 {
	return float64(cents) / 100.0
}

func roundToTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}
