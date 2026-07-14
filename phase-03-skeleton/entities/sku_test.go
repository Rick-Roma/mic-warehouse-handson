package entities

import "testing"

func TestNewSKU(t *testing.T) {
	cases := []struct {
		name  string
		code  string
		valid bool
	}{
		{"simple", "ABC", true},
		{"with digits and hyphen", "SW-0001", true},
		{"max length 32", "A123456789012345678901234567890X", true}, // 32 chars
		{"too short", "AB", false},
		{"too long 33", "A123456789012345678901234567890XY", false}, // 33 chars
		{"lowercase rejected", "abc", false},
		{"space rejected", "AB C", false},
		{"underscore rejected", "AB_CD", false},
		{"empty rejected", "", false},
		{"unicode rejected", "ÀÉÌ", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewSKU(tc.code)
			if tc.valid && err != nil {
				t.Fatalf("expected %q valid, got error %v", tc.code, err)
			}
			if !tc.valid && err == nil {
				t.Fatalf("expected %q invalid, got SKU %q", tc.code, s.Code())
			}
			if tc.valid && s.Code() != tc.code {
				t.Fatalf("Code() = %q, want %q", s.Code(), tc.code)
			}
		})
	}
}

func TestSKUEqualityByValue(t *testing.T) {
	a, _ := NewSKU("WGT-001")
	b, _ := NewSKU("WGT-001")
	c, _ := NewSKU("WGT-002")
	if a != b {
		t.Fatal("SKUs with the same code must be equal (value object)")
	}
	if a == c {
		t.Fatal("SKUs with different codes must not be equal")
	}
}
