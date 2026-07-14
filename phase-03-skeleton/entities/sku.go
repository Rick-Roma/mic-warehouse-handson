package entities

import (
	"fmt"
	"regexp"
)

// skuPattern: uppercase letters, digits and hyphens; length 3..32.
var skuPattern = regexp.MustCompile(`^[A-Z0-9-]{3,32}$`)

// SKU is a value object: the stock-keeping code of an Article.
//
// No identity: two SKUs with the same Code are the same thing. It is
// comparable (== works) and immutable — the field is unexported and only set
// by the failing-loud factory NewSKU.
type SKU struct {
	code string
}

// NewSKU builds a valid SKU or fails loudly.
func NewSKU(code string) (SKU, error) {
	if !skuPattern.MatchString(code) {
		return SKU{}, fmt.Errorf("invalid SKU %q: must match %s", code, skuPattern.String())
	}
	return SKU{code: code}, nil
}

// Code returns the raw SKU string.
func (s SKU) Code() string { return s.code }

// String implements fmt.Stringer.
func (s SKU) String() string { return s.code }
