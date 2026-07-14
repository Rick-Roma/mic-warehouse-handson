package entities

import "fmt"

// InventoryLevel is an entity (identity-bearing) that lives INSIDE the Article
// aggregate. There is one per (Article, location). It carries a UUID-like ID,
// so two levels with identical data but different IDs are different things.
//
// It is reachable only through Article: the constructor and all mutators are
// unexported. This is why there is no InventoryRepository — persisting or
// fetching a level independently would break the aggregate boundary.
//
// Invariants (enforced on construction and on every mutation):
//   - id and locationCode are non-empty
//   - quantity >= 0
//   - reserved >= 0
//   - reserved <= quantity
type InventoryLevel struct {
	id           string
	locationCode string
	quantity     int
	reserved     int
}

// newInventoryLevel is the failing-loud, package-private factory. Only Article
// (same package) may create a level.
func newInventoryLevel(id, locationCode string, quantity, reserved int) (*InventoryLevel, error) {
	lvl := &InventoryLevel{id: id, locationCode: locationCode, quantity: quantity, reserved: reserved}
	if err := lvl.validate(); err != nil {
		return nil, err
	}
	return lvl, nil
}

func (l *InventoryLevel) validate() error {
	if l.id == "" {
		return fmt.Errorf("inventory level id must not be empty")
	}
	if l.locationCode == "" {
		return fmt.Errorf("inventory level locationCode must not be empty")
	}
	if l.quantity < 0 {
		return fmt.Errorf("inventory level quantity %d must be >= 0", l.quantity)
	}
	if l.reserved < 0 {
		return fmt.Errorf("inventory level reserved %d must be >= 0", l.reserved)
	}
	if l.reserved > l.quantity {
		return fmt.Errorf("inventory level reserved %d must be <= quantity %d", l.reserved, l.quantity)
	}
	return nil
}

// adjust applies a signed delta to quantity, re-checking invariants. Used only
// by Article.
func (l *InventoryLevel) adjust(delta int) error {
	next := *l
	next.quantity += delta
	if err := next.validate(); err != nil {
		return err
	}
	*l = next
	return nil
}

// reserve adds qty to reserved, keeping reserved <= quantity. Used only by Article.
func (l *InventoryLevel) reserve(qty int) error {
	if qty <= 0 {
		return fmt.Errorf("reserve quantity %d must be > 0", qty)
	}
	next := *l
	next.reserved += qty
	if err := next.validate(); err != nil {
		return err
	}
	*l = next
	return nil
}

// release removes qty from reserved, keeping reserved >= 0. Used only by Article.
func (l *InventoryLevel) release(qty int) error {
	if qty <= 0 {
		return fmt.Errorf("release quantity %d must be > 0", qty)
	}
	next := *l
	next.reserved -= qty
	if err := next.validate(); err != nil {
		return err
	}
	*l = next
	return nil
}

// ID returns the entity identity.
func (l *InventoryLevel) ID() string { return l.id }

// LocationCode returns the warehouse location this level belongs to.
func (l *InventoryLevel) LocationCode() string { return l.locationCode }

// Quantity returns the total units held.
func (l *InventoryLevel) Quantity() int { return l.quantity }

// Reserved returns the units reserved against orders.
func (l *InventoryLevel) Reserved() int { return l.reserved }

// Available returns quantity minus reserved (units free to reserve).
func (l *InventoryLevel) Available() int { return l.quantity - l.reserved }
