package models

import (
	"fmt"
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
	Hours       []OpenHour     `json:"hours" gorm:"type:jsonb;serializer:json"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Bookings []Booking `json:"bookings,omitempty" gorm:"foreignKey:ServiceID"`
	Reviews  []Review  `json:"reviews,omitempty" gorm:"foreignKey:ServiceID"`
}

// OpenHour adalah jam buka satu hari dalam WIB. Day mengikuti time.Weekday (0 = Minggu).
// Close "00:00" berarti buka sampai tengah malam.
type OpenHour struct {
	Day   int    `json:"day"`
	Open  string `json:"open"`
	Close string `json:"close"`
}

const slotStep = 30 // menit

type SlotStatus string

const (
	SlotAvailable SlotStatus = "available"
	SlotBooked    SlotStatus = "booked"
	SlotPast      SlotStatus = "past"
)

type Slot struct {
	Time   string     `json:"time"`
	Status SlotStatus `json:"status"`
}

// DefaultHours dipakai jasa yang belum mengatur jam buka: setiap hari 08:00 sampai 17:00.
func DefaultHours() []OpenHour {
	hours := make([]OpenHour, 7)
	for day := range hours {
		hours[day] = OpenHour{Day: day, Open: "08:00", Close: "17:00"}
	}
	return hours
}

func clockMinutes(clock string) int {
	t, _ := time.Parse("15:04", clock)
	return t.Hour()*60 + t.Minute()
}

// Range mengembalikan jam buka dan tutup dalam menit sejak 00:00.
func (h OpenHour) Range() (start, end int) {
	start, end = clockMinutes(h.Open), clockMinutes(h.Close)
	if end == 0 {
		end = 24 * 60
	}
	return start, end
}

// Slots menyusun semua jam mulai pada satu tanggal beserta statusnya.
// taken berisi booking aktif penyedia di semua jasanya.
func (s *Service) Slots(date time.Time, taken []Booking, now time.Time) []Slot {
	slots := []Slot{}
	for _, h := range s.Hours {
		if h.Day != int(date.Weekday()) {
			continue
		}
		start, end := h.Range()
		for m := start; m+s.Duration <= end; m += slotStep {
			b := Booking{BookingDate: date, BookingTime: fmt.Sprintf("%02d:%02d", m/60, m%60), Duration: s.Duration}
			status := SlotAvailable
			if b.Start().Before(now) {
				status = SlotPast
			} else if b.FindOverlap(taken) != nil {
				status = SlotBooked
			}
			slots = append(slots, Slot{Time: b.BookingTime, Status: status})
		}
	}
	return slots
}

// AfterFind mengisi jam buka bawaan untuk jasa lama yang belum mengaturnya.
func (s *Service) AfterFind(*gorm.DB) error {
	if len(s.Hours) == 0 {
		s.Hours = DefaultHours()
	}
	return nil
}
