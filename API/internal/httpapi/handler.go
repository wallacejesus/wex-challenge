package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"wex-challenge/API/internal/repository"
	"wex-challenge/API/internal/service"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Handler struct {
	purchaseService *service.PurchaseService
}

type createPurchaseRequest struct {
	Description     string          `json:"description"`
	TransactionDate string          `json:"transaction_date"`
	PurchaseAmount  json.RawMessage `json:"purchase_amount"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(purchaseService *service.PurchaseService) *Handler {
	return &Handler{purchaseService: purchaseService}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))
	r.Post("/api/v1/purchases", h.CreatePurchase)
	r.Get("/api/v1/purchases", h.ListPurchases)
	r.Get("/purchases", h.ListPurchases)
	r.Get("/api/v1/purchases/{id}", h.GetPurchaseInCurrency)
	return r
}

// CreatePurchase godoc
// @Summary Store a purchase transaction
// @Description Stores a purchase in USD with validation and generated unique identifier.
// @Tags Purchases
// @Accept json
// @Produce json
// @Param body body createPurchaseRequest true "Purchase payload"
// @Success 201 {object} service.PurchaseResult
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/purchases [post]
func (h *Handler) CreatePurchase(w http.ResponseWriter, r *http.Request) {
	var req createPurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	purchaseAmount, err := parseAmount(req.PurchaseAmount)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "purchase_amount must be a valid positive amount"})
		return
	}

	result, err := h.purchaseService.CreatePurchase(r.Context(), service.CreatePurchaseInput{
		Description:     req.Description,
		TransactionDate: req.TransactionDate,
		PurchaseAmount:  purchaseAmount,
	})
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// ListPurchases godoc
// @Summary List stored purchases
// @Description Returns all stored purchase transactions when no id is provided. When target_currency is sent, returns converted values per transaction.
// @Tags Purchases
// @Produce json
// @Param target_currency query string false "Target currency description from Treasury rates API"
// @Success 200 {array} service.PurchaseResult
// @Success 200 {array} service.ConvertedPurchaseResult
// @Failure 422 {object} errorResponse
// @Failure 502 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/purchases [get]
// @Router /purchases [get]
func (h *Handler) ListPurchases(w http.ResponseWriter, r *http.Request) {
	targetCurrency := strings.TrimSpace(r.URL.Query().Get("target_currency"))
	if targetCurrency != "" {
		results, err := h.purchaseService.ListPurchasesInCurrency(r.Context(), targetCurrency)
		if err != nil {
			handleServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, results)
		return
	}

	results, err := h.purchaseService.ListPurchases(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, results)
}

// GetPurchaseInCurrency godoc
// @Summary Retrieve purchase converted to target currency
// @Description Retrieves a purchase and converts the original USD amount to a target country currency using Treasury rates on or before purchase date within six months.
// @Tags Purchases
// @Produce json
// @Param id path string true "Purchase identifier"
// @Param target_currency query string true "Target currency description from Treasury rates API"
// @Success 200 {object} service.ConvertedPurchaseResult
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 422 {object} errorResponse
// @Failure 502 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/purchases/{id} [get]
func (h *Handler) GetPurchaseInCurrency(w http.ResponseWriter, r *http.Request) {
	purchaseID := chi.URLParam(r, "id")
	targetCurrency := strings.TrimSpace(r.URL.Query().Get("target_currency"))
	if targetCurrency == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "target_currency is required"})
		return
	}

	result, err := h.purchaseService.GetPurchaseInCurrency(r.Context(), purchaseID, targetCurrency)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDescription),
		errors.Is(err, service.ErrInvalidTransactionDate),
		errors.Is(err, service.ErrInvalidPurchaseAmount):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	case errors.Is(err, repository.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrConversionUnavailable):
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrRateProviderFailure):
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

func parseAmount(raw json.RawMessage) (float64, error) {
	var valueFloat float64
	if err := json.Unmarshal(raw, &valueFloat); err == nil {
		return valueFloat, nil
	}

	var valueString string
	if err := json.Unmarshal(raw, &valueString); err == nil {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(valueString), 64)
		if err == nil {
			return parsed, nil
		}
	}

	return 0, errors.New("invalid amount")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
