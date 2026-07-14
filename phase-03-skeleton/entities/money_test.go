package entities

import "testing"

func TestNewMoney(t *testing.T) {
	cases := []struct {
		name     string
		cents    int64
		currency string
		valid    bool
	}{
		{"positive eur", 1099, "EUR", true},
		{"zero is valid money", 0, "EUR", true},
		{"usd", 500, "USD", true},
		{"negative rejected", -1, "EUR", false},
		{"lowercase currency rejected", 100, "eur", false},
		{"two-letter currency rejected", 100, "EU", false},
		{"four-letter currency rejected", 100, "EURO", false},
		{"digits in currency rejected", 100, "EU1", false},
		{"empty currency rejected", 100, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := NewMoney(tc.cents, tc.currency)
			if tc.valid && err != nil {
				t.Fatalf("expected valid, got error %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatalf("expected invalid, got Money %s", m)
			}
			if tc.valid {
				if m.AmountCents() != tc.cents || m.Currency() != tc.currency {
					t.Fatalf("Money = %s, want %d %s", m, tc.cents, tc.currency)
				}
			}
		})
	}
}

func TestMoneyEqualityByValue(t *testing.T) {
	a, _ := NewMoney(1099, "EUR")
	b, _ := NewMoney(1099, "EUR")
	c, _ := NewMoney(1099, "USD")
	if a != b {
		t.Fatal("Money with same data must be equal (value object)")
	}
	if a == c {
		t.Fatal("Money with different currency must not be equal")
	}
}
