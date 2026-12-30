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

// ActiveBookingStatuses adalah status yang masih memakai slot jadwal.
var ActiveBookingStatuses = []BookingStatus{BookingStatusPending, BookingStatusConfirmed}

type Booking struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	ServiceID   uint           `json:"service_id" gorm:"not null;index"`
	BookingDate time.Time      `json:"booking_date" gorm:"not null"`
	BookingTime string         `json:"booking_time" gorm:"type:varchar(5);not null"`       // format HH:MM
	Duration    int            `json:"duration" gorm:"not null"`                           // durasi dalam menit
	Price       float64        `json:"price" gorm:"type:decimal(12,2);not null;default:0"` // harga jasa saat dipesan
	Status      BookingStatus  `json:"status" gorm:"type:varchar(20);default:'pending'"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	User    User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Service Service  `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
	Payment *Payment `json:"payment,omitempty" gorm:"foreignKey:BookingID"`
}

// WIB dipakai untuk semua jadwal, sama dengan TimeZone koneksi database.
var WIB = time.FixedZone("WIB", 7*60*60)

// Start menggabungkan tanggal (disimpan sebagai 00:00 UTC) dengan jam mulai dalam WIB.
func (b *Booking) Start() time.Time {
	t, _ := time.Parse("15:04", b.BookingTime)
	y, m, d := b.BookingDate.UTC().Date()
	return time.Date(y, m, d, t.Hour(), t.Minute(), 0, 0, WIB)
}

func (b *Booking) End() time.Time {
	return b.Start().Add(time.Duration(b.Duration) * time.Minute)
}

func (b *Booking) Overlaps(other *Booking) bool {
	return b.Start().Before(other.End()) && other.Start().Before(b.End())
}

// FindOverlap mengembalikan booking lain yang bertabrakan, atau nil.
func (b *Booking) FindOverlap(others []Booking) *Booking {
	for i := range others {
		if others[i].ID != b.ID && b.Overlaps(&others[i]) {
			return &others[i]
		}
	}
	return nil
}

// AmountDue memakai harga saat dipesan. Booking lama belum menyimpannya, jadi memakai harga jasa.
func (b *Booking) AmountDue() float64 {
	if b.Price > 0 {
		return b.Price
	}
	return b.Service.Price
}
