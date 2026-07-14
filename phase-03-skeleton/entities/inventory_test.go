package entities

import "testing"

// White-box tests for the InventoryLevel invariants via its package-private
// factory and mutators (the same ones Article drives).

func TestNewInventoryLevelInvariants(t *testing.T) {
	cases := []struct {
		name             string
		id, loc          string
		quantity, reserv int
		valid            bool
	}{
		{"ok", "lvl-1", "IT-MILANO1", 10, 3, true},
		{"reserved equals quantity ok", "lvl-1", "IT-MILANO1", 5, 5, true},
		{"zero ok", "lvl-1", "IT-MILANO1", 0, 0, true},
		{"empty id", "", "IT-MILANO1", 10, 0, false},
		{"empty location", "lvl-1", "", 10, 0, false},
		{"negative quantity", "lvl-1", "IT-MILANO1", -1, 0, false},
		{"negative reserved", "lvl-1", "IT-MILANO1", 10, -1, false},
		{"reserved gt quantity", "lvl-1", "IT-MILANO1", 5, 6, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newInventoryLevel(tc.id, tc.loc, tc.quantity, tc.reserv)
			if tc.valid && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatalf("expected invalid, got no error")
			}
		})
	}
}

func TestInventoryLevelAdjustCannotGoNegative(t *testing.T) {
	lvl, _ := newInventoryLevel("lvl-1", "IT-MILANO1", 5, 0)
	if err := lvl.adjust(-10); err == nil {
		t.Fatal("adjusting below zero must fail")
	}
	if lvl.Quantity() != 5 {
		t.Fatalf("failed adjust must not mutate state, quantity = %d, want 5", lvl.Quantity())
	}
}

func TestInventoryLevelReserveCannotExceedQuantity(t *testing.T) {
	lvl, _ := newInventoryLevel("lvl-1", "IT-MILANO1", 5, 0)
	if err := lvl.reserve(6); err == nil {
		t.Fatal("reserving more than quantity must fail")
	}
	if lvl.Reserved() != 0 {
		t.Fatalf("failed reserve must not mutate state, reserved = %d, want 0", lvl.Reserved())
	}
	if err := lvl.reserve(5); err != nil {
		t.Fatalf("reserving up to quantity must succeed, got %v", err)
	}
	if lvl.Available() != 0 {
		t.Fatalf("Available() = %d, want 0", lvl.Available())
	}
}

func TestInventoryLevelReleaseCannotGoNegative(t *testing.T) {
	lvl, _ := newInventoryLevel("lvl-1", "IT-MILANO1", 5, 2)
	if err := lvl.release(3); err == nil {
		t.Fatal("releasing more than reserved must fail")
	}
	if lvl.Reserved() != 2 {
		t.Fatalf("failed release must not mutate state, reserved = %d, want 2", lvl.Reserved())
	}
}
