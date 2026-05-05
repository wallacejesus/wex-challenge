package domain

import "time"

// Purchase is the persisted purchase transaction in USD cents.
type Purchase struct {
	ID              string    `gorm:"type:char(36);primaryKey"`
	Description     string    `gorm:"type:varchar(50);not null"`
	TransactionDate time.Time `gorm:"type:date;not null;index"`
	AmountUSDCents  int64     `gorm:"not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (Purchase) TableName() string {
	return "purchases"
}
