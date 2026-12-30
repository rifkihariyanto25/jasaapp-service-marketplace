package services

import (
	"jasaapp/models"
	"testing"
	"time"
)

func TestCanChangeStatus(t *testing.T) {
	const p, c, d, x = models.BookingStatusPending, models.BookingStatusConfirmed, models.BookingStatusCompleted, models.BookingStatusCancelled
	allowed := map[[2]models.BookingStatus][2]bool{ // {pelanggan, penyedia}
		{p, c}: {false, true},
		{c, d}: {false, true},
		{p, x}: {true, true},
		{c, x}: {true, true},
	}
	all := []models.BookingStatus{p, c, d, x, "ngawur"}
	for _, from := range all {
		for _, to := range all {
			want := allowed[[2]models.BookingStatus{from, to}]
			for i, byProvider := range []bool{false, true} {
				if got := canChangeStatus(byProvider, from, to); got != want[i] {
					t.Errorf("penyedia=%v %s ke %s: dapat %v, harusnya %v", byProvider, from, to, got, want[i])
				}
			}
		}
	}
}

func TestBookingOverlaps(t *testing.T) {
	day := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	b := func(offset int, clock string, minutes int) *models.Booking {
		return &models.Booking{BookingDate: day.AddDate(0, 0, offset), BookingTime: clock, Duration: minutes}
	}
	cases := []struct {
		a, b *models.Booking
		want bool
	}{
		{b(0, "09:00", 90), b(0, "10:00", 30), true},
		{b(0, "09:00", 90), b(0, "10:30", 30), false},
		{b(0, "23:30", 120), b(1, "00:30", 60), true},
		{b(0, "23:30", 120), b(1, "01:30", 60), false},
		{b(0, "09:00", 60), b(1, "09:00", 60), false},
	}
	for _, c := range cases {
		if c.a.Overlaps(c.b) != c.want || c.b.Overlaps(c.a) != c.want {
			t.Errorf("%s dan %s: harusnya %v", c.a.Start(), c.b.Start(), c.want)
		}
	}
}
