package entities

import (
	"fmt"
	"regexp"
)

// currencyPattern approximates ISO-4217: exactly three uppercase letters.
// A full ISO-4217 code-list check is a deliberate simplification for CP3
// (see design-decisions.md).
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// Money is a value object: an integer amount in minor units (cents) paired
// with a currency. No identity; equality is by value (comparable struct);
// replaced, never mutated.
type Money struct {
	amountCents int64
	currency    string
}

// NewMoney builds a valid Money or fails loudly.
//
// Money(0, "EUR") is a valid Money. The stricter "price > 0" rule is an
// aggregate invariant and lives on Article, not here: a value object defines
// what is expressible, the aggregate defines what is acceptable in context.
func NewMoney(amountCents int64, currency string) (Money, error) {
	if amountCents < 0 {
		return Money{}, fmt.Errorf("invalid money: amountCents %d must be >= 0", amountCents)
	}
	if !currencyPattern.MatchString(currency) {
		return Money{}, fmt.Errorf("invalid currency %q: must be 3 uppercase letters (ISO-4217)", currency)
	}
	return Money{amountCents: amountCents, currency: currency}, nil
}

// AmountCents returns the amount in minor units.
func (m Money) AmountCents() int64 { return m.amountCents }

// Currency returns the ISO-4217 currency code.
func (m Money) Currency() string { return m.currency }

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.amountCents == 0 }

// String implements fmt.Stringer, e.g. "1099 EUR".
func (m Money) String() string { return fmt.Sprintf("%d %s", m.amountCents, m.currency) }
