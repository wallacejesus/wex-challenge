package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"wex-challenge/API/internal/domain"
	"wex-challenge/API/internal/repository"
	"wex-challenge/API/internal/treasury"
)

type fakeRepo struct {
	stored map[string]*domain.Purchase
}

func (r *fakeRepo) Create(_ context.Context, purchase *domain.Purchase) error {
	if r.stored == nil {
		r.stored = make(map[string]*domain.Purchase)
	}
	r.stored[purchase.ID] = purchase
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id string) (*domain.Purchase, error) {
	purchase, ok := r.stored[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return purchase, nil
}

func (r *fakeRepo) List(_ context.Context) ([]domain.Purchase, error) {
	purchases := make([]domain.Purchase, 0, len(r.stored))
	for _, purchase := range r.stored {
		purchases = append(purchases, *purchase)
	}
	sort.Slice(purchases, func(i, j int) bool {
		if purchases[i].TransactionDate.Equal(purchases[j].TransactionDate) {
			return purchases[i].CreatedAt.After(purchases[j].CreatedAt)
		}
		return purchases[i].TransactionDate.After(purchases[j].TransactionDate)
	})
	return purchases, nil
}

type fakeRateProvider struct {
	rate float64
	err  error
}

func (f fakeRateProvider) GetRate(_ context.Context, _ string, _ time.Time) (float64, time.Time, error) {
	if f.err != nil {
		return 0, time.Time{}, f.err
	}
	return f.rate, time.Date(2024, 10, 1, 0, 0, 0, 0, time.UTC), nil
}

func TestCreatePurchaseRoundsToNearestCent(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewPurchaseService(repo, fakeRateProvider{rate: 1.2})

	result, err := svc.CreatePurchase(context.Background(), CreatePurchaseInput{
		Description:     "Coffee",
		TransactionDate: "2025-04-10",
		PurchaseAmount:  10.125,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.PurchaseAmount != 10.13 {
		t.Fatalf("expected 10.13, got %.2f", result.PurchaseAmount)
	}
}

func TestGetPurchaseInCurrency(t *testing.T) {
	repo := &fakeRepo{
		stored: map[string]*domain.Purchase{
			"id-1": {
				ID:              "id-1",
				Description:     "Notebook",
				TransactionDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				AmountUSDCents:  1000,
			},
		},
	}
	svc := NewPurchaseService(repo, fakeRateProvider{rate: 1.5})

	result, err := svc.GetPurchaseInCurrency(context.Background(), "id-1", "Brazil-Real")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ConvertedAmount != 15.0 {
		t.Fatalf("expected converted amount 15.0, got %.2f", result.ConvertedAmount)
	}
}

func TestGetPurchaseInCurrencyWithoutRate(t *testing.T) {
	repo := &fakeRepo{
		stored: map[string]*domain.Purchase{
			"id-1": {
				ID:              "id-1",
				Description:     "Notebook",
				TransactionDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				AmountUSDCents:  1000,
			},
		},
	}
	svc := NewPurchaseService(repo, fakeRateProvider{err: treasury.ErrNoRateFound})

	_, err := svc.GetPurchaseInCurrency(context.Background(), "id-1", "Brazil-Real")
	if !errors.Is(err, ErrConversionUnavailable) {
		t.Fatalf("expected ErrConversionUnavailable, got %v", err)
	}
}

func TestGetPurchaseInCurrencyWhenProviderFails(t *testing.T) {
	repo := &fakeRepo{
		stored: map[string]*domain.Purchase{
			"id-1": {
				ID:              "id-1",
				Description:     "Notebook",
				TransactionDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				AmountUSDCents:  1000,
			},
		},
	}
	svc := NewPurchaseService(repo, fakeRateProvider{err: errors.New("upstream timeout")})

	_, err := svc.GetPurchaseInCurrency(context.Background(), "id-1", "Brazil-Real")
	if !errors.Is(err, ErrRateProviderFailure) {
		t.Fatalf("expected ErrRateProviderFailure, got %v", err)
	}
}

func TestListPurchasesInCurrency(t *testing.T) {
	repo := &fakeRepo{
		stored: map[string]*domain.Purchase{
			"id-1": {
				ID:              "id-1",
				Description:     "Notebook",
				TransactionDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				AmountUSDCents:  1000,
			},
		},
	}
	svc := NewPurchaseService(repo, fakeRateProvider{rate: 1.5})

	result, err := svc.ListPurchasesInCurrency(context.Background(), "Brazil-Real")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result))
	}

	if result[0].ConvertedAmount != 15.0 {
		t.Fatalf("expected converted amount 15.0, got %.2f", result[0].ConvertedAmount)
	}
}

func TestListPurchasesInCurrencyWithoutRate(t *testing.T) {
	repo := &fakeRepo{
		stored: map[string]*domain.Purchase{
			"id-1": {
				ID:              "id-1",
				Description:     "Notebook",
				TransactionDate: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
				AmountUSDCents:  1000,
			},
		},
	}
	svc := NewPurchaseService(repo, fakeRateProvider{err: treasury.ErrNoRateFound})

	_, err := svc.ListPurchasesInCurrency(context.Background(), "Brazil-Real")
	if !errors.Is(err, ErrConversionUnavailable) {
		t.Fatalf("expected ErrConversionUnavailable, got %v", err)
	}
}
