package utils

import (
	"testing"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	l := NewLoginLimiter()
	now := time.Now()
	for i := 0; i < maxLoginAttempts; i++ {
		if l.Take("a", now) != 0 {
			t.Fatalf("percobaan %d seharusnya boleh", i+1)
		}
	}
	if wait := l.Take("a", now.Add(time.Minute)); wait != loginWindow-time.Minute {
		t.Errorf("waktu tunggu %v", wait)
	}
	if l.Take("b", now) != 0 {
		t.Error("kunci lain tidak boleh ikut terblokir")
	}
	if l.Take("a", now.Add(loginWindow)) != 0 {
		t.Error("setelah waktu tunggu habis seharusnya boleh")
	}
	if len(l.attempts) != 1 {
		t.Errorf("catatan lama belum dibuang: %d", len(l.attempts))
	}
	for i := 0; i < maxLoginAttempts; i++ {
		l.Take("c", now)
	}
	l.Reset("c")
	if l.Take("c", now) != 0 {
		t.Error("setelah berhasil masuk hitungan seharusnya kembali nol")
	}
}
