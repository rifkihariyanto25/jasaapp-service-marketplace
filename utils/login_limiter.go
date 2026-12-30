package utils

import (
	"sync"
	"time"
)

const (
	maxLoginAttempts = 5
	loginWindow      = 15 * time.Minute
)

type loginAttempts struct {
	count int
	reset time.Time
}

// LoginLimiter membatasi percobaan masuk per kunci (IP dan email).
// shortcut: hitungan disimpan di memori satu proses, pindahkan ke database atau Redis bila server lebih dari satu.
type LoginLimiter struct {
	mu        sync.Mutex
	attempts  map[string]loginAttempts
	nextSweep time.Time
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{attempts: map[string]loginAttempts{}}
}

// Take mencatat satu percobaan sebelum kata sandi diperiksa, supaya percobaan serentak ikut terhitung.
// Bila jatahnya habis, hasilnya lama waktu tunggu. Bila masih boleh, hasilnya 0.
func (l *LoginLimiter) Take(key string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.nextSweep) {
		for k, a := range l.attempts {
			if !now.Before(a.reset) {
				delete(l.attempts, k)
			}
		}
		l.nextSweep = now.Add(time.Minute)
	}

	a, ok := l.attempts[key]
	if !ok || !now.Before(a.reset) {
		a = loginAttempts{reset: now.Add(loginWindow)}
	}
	if a.count >= maxLoginAttempts {
		return a.reset.Sub(now)
	}
	a.count++
	l.attempts[key] = a
	return 0
}

// Reset menghapus hitungan setelah berhasil masuk.
func (l *LoginLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
