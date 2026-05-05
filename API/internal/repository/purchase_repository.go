package repository

import (
	"context"
	"errors"

	"wex-challenge/API/internal/domain"

	"gorm.io/gorm"
)

type PurchaseRepository interface {
	Create(ctx context.Context, purchase *domain.Purchase) error
	GetByID(ctx context.Context, id string) (*domain.Purchase, error)
	List(ctx context.Context) ([]domain.Purchase, error)
}

var ErrNotFound = errors.New("purchase not found")

type GormPurchaseRepository struct {
	db *gorm.DB
}

func NewPurchaseRepository(db *gorm.DB) *GormPurchaseRepository {
	return &GormPurchaseRepository{db: db}
}

func (r *GormPurchaseRepository) Create(ctx context.Context, purchase *domain.Purchase) error {
	return r.db.WithContext(ctx).Create(purchase).Error
}

func (r *GormPurchaseRepository) GetByID(ctx context.Context, id string) (*domain.Purchase, error) {
	var purchase domain.Purchase
	if err := r.db.WithContext(ctx).First(&purchase, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &purchase, nil
}

func (r *GormPurchaseRepository) List(ctx context.Context) ([]domain.Purchase, error) {
	var purchases []domain.Purchase
	if err := r.db.WithContext(ctx).Order("transaction_date desc").Order("created_at desc").Find(&purchases).Error; err != nil {
		return nil, err
	}
	return purchases, nil
}
