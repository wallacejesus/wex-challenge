package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"wex-challenge/API/internal/domain"
	"wex-challenge/API/internal/repository"
	"wex-challenge/API/internal/service"
)

type inMemoryRepo struct {
	items map[string]*domain.Purchase
}

func (r *inMemoryRepo) Create(_ context.Context, purchase *domain.Purchase) error {
	if r.items == nil {
		r.items = make(map[string]*domain.Purchase)
	}
	r.items[purchase.ID] = purchase
	return nil
}

func (r *inMemoryRepo) GetByID(_ context.Context, id string) (*domain.Purchase, error) {
	purchase, ok := r.items[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return purchase, nil
}

func (r *inMemoryRepo) List(_ context.Context) ([]domain.Purchase, error) {
	purchases := make([]domain.Purchase, 0, len(r.items))
	for _, purchase := range r.items {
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

type fixedRateProvider struct{}

func (fixedRateProvider) GetRate(_ context.Context, _ string, _ time.Time) (float64, time.Time, error) {
	return 5.0, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), nil
}

func TestCreateAndRetrievePurchase(t *testing.T) {
	repo := &inMemoryRepo{}
	svc := service.NewPurchaseService(repo, fixedRateProvider{})
	h := NewHandler(svc)
	router := h.Routes()

	createPayload := []byte(`{"description":"Book","transaction_date":"2025-02-10","purchase_amount":12.34}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(createPayload))
	createRes := httptest.NewRecorder()
	router.ServeHTTP(createRes, createReq)

	if createRes.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", createRes.Code)
	}

	var created service.PurchaseResult
	if err := json.Unmarshal(createRes.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/purchases/"+created.ID+"?target_currency=Brazil-Real", nil)
	getRes := httptest.NewRecorder()
	router.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRes.Code)
	}
}

func TestListPurchasesWithoutID(t *testing.T) {
	repo := &inMemoryRepo{}
	svc := service.NewPurchaseService(repo, fixedRateProvider{})
	h := NewHandler(svc)
	router := h.Routes()

	payload1 := []byte(`{"description":"Book","transaction_date":"2025-02-10","purchase_amount":12.34}`)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(payload1))
	res1 := httptest.NewRecorder()
	router.ServeHTTP(res1, req1)

	payload2 := []byte(`{"description":"Coffee","transaction_date":"2025-02-11","purchase_amount":7.40}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(payload2))
	res2 := httptest.NewRecorder()
	router.ServeHTTP(res2, req2)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/purchases", nil)
	listRes := httptest.NewRecorder()
	router.ServeHTTP(listRes, listReq)

	if listRes.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRes.Code)
	}

	var purchases []service.PurchaseResult
	if err := json.Unmarshal(listRes.Body.Bytes(), &purchases); err != nil {
		t.Fatalf("decode list response: %v", err)
	}

	if len(purchases) != 2 {
		t.Fatalf("expected 2 purchases, got %d", len(purchases))
	}
}

func TestListPurchasesWithoutIDWithTargetCurrency(t *testing.T) {
	repo := &inMemoryRepo{}
	svc := service.NewPurchaseService(repo, fixedRateProvider{})
	h := NewHandler(svc)
	router := h.Routes()

	payload := []byte(`{"description":"Book","transaction_date":"2025-02-10","purchase_amount":12.34}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(payload))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/purchases?target_currency=Brazil-Real", nil)
	listRes := httptest.NewRecorder()
	router.ServeHTTP(listRes, listReq)

	if listRes.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRes.Code)
	}

	var purchases []service.ConvertedPurchaseResult
	if err := json.Unmarshal(listRes.Body.Bytes(), &purchases); err != nil {
		t.Fatalf("decode converted list response: %v", err)
	}

	if len(purchases) != 1 {
		t.Fatalf("expected 1 purchase, got %d", len(purchases))
	}

	if purchases[0].TargetCurrency != "Brazil-Real" {
		t.Fatalf("expected target currency Brazil-Real, got %s", purchases[0].TargetCurrency)
	}
}

func TestListPurchasesAliasWithTargetCurrency(t *testing.T) {
	repo := &inMemoryRepo{}
	svc := service.NewPurchaseService(repo, fixedRateProvider{})
	h := NewHandler(svc)
	router := h.Routes()

	payload := []byte(`{"description":"Book","transaction_date":"2025-02-10","purchase_amount":12.34}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/purchases", bytes.NewReader(payload))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	listReq := httptest.NewRequest(http.MethodGet, "/purchases?target_currency=Brazil-Real", nil)
	listRes := httptest.NewRecorder()
	router.ServeHTTP(listRes, listReq)

	if listRes.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRes.Code)
	}
}
