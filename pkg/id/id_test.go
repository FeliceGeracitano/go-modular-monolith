package id_test

import (
	"testing"

	"github.com/FeliceGeracitano/go-modular-monolith/pkg/id"
)

func TestNewProducesValidUniqueIDs(t *testing.T) {
	first := id.New()
	second := id.New()

	if !id.Valid(first) || !id.Valid(second) {
		t.Fatalf("generated IDs must be valid: %q, %q", first, second)
	}
	if first == second {
		t.Fatalf("generated IDs must be unique: %q", first)
	}
}

func TestValidRejectsInvalidStrings(t *testing.T) {
	for _, s := range []string{"", "not-a-uuid", "12345"} {
		if id.Valid(s) {
			t.Errorf("Valid(%q) = true, want false", s)
		}
	}
}
