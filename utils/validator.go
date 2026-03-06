package utils

import (
	"regexp"
	"strings"
)

func IsValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

func IsValidPassword(password string) bool {
	return len(password) >= 6
}

func IsValidTime(t string) bool {
	re := regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)
	return re.MatchString(t)
}

func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}
