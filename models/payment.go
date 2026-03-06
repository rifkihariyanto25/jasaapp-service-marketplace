package models

import (
	"time"

	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusSuccess PaymentStatus = "success"
	PaymentStatusFailed  PaymentStatus = "failed"
)

type Payment struct {
	ID            uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	BookingID     uint           `json:"booking_id" gorm:"uniqueIndex;not null"`
	Amount        float64        `json:"amount" gorm:"type:decimal(12,2);not null"`
	Status        PaymentStatus  `json:"status" gorm:"type:varchar(20);default:'pending'"`
	PaymentMethod string         `json:"payment_method" gorm:"type:varchar(50)"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	Booking *Booking `json:"booking,omitempty" gorm:"foreignKey:BookingID"`
}
