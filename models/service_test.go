package models

import (
	"reflect"
	"testing"
	"time"
)

func TestServiceSlots(t *testing.T) {
	friday := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	service := Service{Duration: 60, Hours: []OpenHour{{Day: 5, Open: "08:00", Close: "11:00"}, {Day: 6, Open: "22:30", Close: "00:00"}}}
	taken := []Booking{
		{ID: 1, BookingDate: friday, BookingTime: "09:30", Duration: 45},
		{ID: 2, BookingDate: friday, BookingTime: "23:00", Duration: 24 * 60}, // melewati tengah malam
	}
	now := time.Date(2026, 3, 20, 8, 10, 0, 0, WIB)

	want := []Slot{{"08:00", SlotPast}, {"08:30", SlotAvailable}, {"09:00", SlotBooked}, {"09:30", SlotBooked}, {"10:00", SlotBooked}}
	if got := service.Slots(friday, taken, now); !reflect.DeepEqual(got, want) {
		t.Errorf("Jumat: %v", got)
	}
	want = []Slot{{"22:30", SlotBooked}, {"23:00", SlotAvailable}}
	if got := service.Slots(friday.AddDate(0, 0, 1), taken, now); !reflect.DeepEqual(got, want) {
		t.Errorf("Sabtu: %v", got)
	}
	if got := service.Slots(friday.AddDate(0, 0, 2), nil, now); len(got) != 0 {
		t.Errorf("Minggu tutup: %v", got)
	}
}
