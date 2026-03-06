package models

import (
	"time"

	"gorm.io/gorm"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	ServiceID   uint           `json:"service_id" gorm:"not null;index"`
	BookingDate time.Time      `json:"booking_date" gorm:"not null"`
	BookingTime string         `json:"booking_time" gorm:"type:varchar(5);not null"` // format HH:MM
	Duration    int            `json:"duration" gorm:"not null"`                     // durasi dalam menit
	Status      BookingStatus  `json:"status" gorm:"type:varchar(20);default:'pending'"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	User    User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Service Service  `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
	Payment *Payment `json:"payment,omitempty" gorm:"foreignKey:BookingID"`
}
