package models

import (
	"time"

	"gorm.io/gorm"
)

type Service struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"type:varchar(150);not null"`
	Description string         `json:"description" gorm:"type:text"`
	Category    string         `json:"category" gorm:"type:varchar(100);index"`
	Price       float64        `json:"price" gorm:"type:decimal(12,2);not null"`
	Duration    int            `json:"duration" gorm:"not null"` // durasi dalam menit
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Bookings []Booking `json:"bookings,omitempty" gorm:"foreignKey:ServiceID"`
	Reviews  []Review  `json:"reviews,omitempty" gorm:"foreignKey:ServiceID"`
}
