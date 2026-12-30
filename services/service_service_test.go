package services

import (
	"jasaapp/models"
	"testing"
)

func TestValidateHours(t *testing.T) {
	h := func(day int, open, close string) models.OpenHour {
		return models.OpenHour{Day: day, Open: open, Close: close}
	}
	cases := []struct {
		name     string
		hours    []models.OpenHour
		duration int
		ok       bool
	}{
		{"bawaan", models.DefaultHours(), 90, true},
		{"pas selebar jam buka", []models.OpenHour{h(1, "08:00", "09:30")}, 90, true},
		{"sampai tengah malam", []models.OpenHour{h(1, "22:00", "00:00")}, 120, true},
		{"durasi terlalu lama", []models.OpenHour{h(1, "08:00", "09:00")}, 90, false},
		{"tutup sebelum buka", []models.OpenHour{h(1, "17:00", "08:00")}, 30, false},
		{"hari dobel", []models.OpenHour{h(1, "08:00", "12:00"), h(1, "13:00", "17:00")}, 30, false},
		{"hari salah", []models.OpenHour{h(7, "08:00", "12:00")}, 30, false},
		{"format salah", []models.OpenHour{h(1, "8:00", "12:00")}, 30, false},
		{"tidak pernah buka", nil, 30, false},
	}
	for _, c := range cases {
		if err := validateHours(c.hours, c.duration); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
