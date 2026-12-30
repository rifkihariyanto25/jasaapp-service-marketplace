package utils

import (
	"strings"
	"testing"
)

func TestCheckJWTSecret(t *testing.T) {
	for _, secret := range append([]string{"", strings.Repeat("a", 31)}, publicSecrets...) {
		if CheckJWTSecret(secret) == nil {
			t.Errorf("%q seharusnya ditolak", secret)
		}
	}
	if err := CheckJWTSecret(strings.Repeat("a", 32)); err != nil {
		t.Error(err)
	}
}
