package entities

import (
	"fmt"
	"time"

	"warehouse.local/core/events"
)

// Article is the aggregate root of the Warehouse BC and the ONLY aggregate it
// exposes. Callers talk to Article and never to an InventoryLevel directly.
// Article owns its SKU (VO), price (Money VO), its InventoryLevel entities and
// the list of pending domain events it has recorded.
//
// Aggregate invariants:
//   - id and name are non-empty
//   - price > 0 (stricter than Money, which allows zero)
//   - price.currency never changes after construction
//   - every InventoryLevel keeps quantity >= 0, reserved >= 0, reserved <= quantity
type Article struct {
	id        string
	name      string
	sku       SKU
	price     Money
	inventory map[string]*InventoryLevel // keyed by locationCode
	pending   []events.DomainEvent

	// now is injectable so tests can assert OccurredAt deterministically;
	// defaults to time.Now.
	now func() time.Time
}

// NewArticle is the failing-loud factory for the aggregate. It records an
// ArticleCreated event.
func NewArticle(id, name string, sku SKU, price Money) (*Article, error) {
	if id == "" {
		return nil, fmt.Errorf("article id must not be empty")
	}
	if name == "" {
		return nil, fmt.Errorf("article name must not be empty")
	}
	if price.AmountCents() <= 0 {
		return nil, fmt.Errorf("article price must be > 0, got %s", price)
	}
	a := &Article{
		id:        id,
		name:      name,
		sku:       sku,
		price:     price,
		inventory: make(map[string]*InventoryLevel),
		now:       time.Now,
	}
	a.record(events.ArticleCreated{
		ArticleID:   id,
		SKU:         sku.Code(),
		ArticleName: name,
		PriceCents:  price.AmountCents(),
		Currency:    price.Currency(),
		At:          a.now(),
	})
	return a, nil
}

// ChangePrice sets a new price, keeping the currency, and records an
// ArticlePriceChanged fact. Changing currency is a separate migration flow and
// is rejected here.
func (a *Article) ChangePrice(newPrice Money) error {
	if newPrice.Currency() != a.price.Currency() {
		return fmt.Errorf("ChangePrice must not change currency (%s -> %s); use a migration flow",
			a.price.Currency(), newPrice.Currency())
	}
	if newPrice.AmountCents() <= 0 {
		return fmt.Errorf("article price must be > 0, got %s", newPrice)
	}
	old := a.price
	a.price = newPrice
	a.record(events.ArticlePriceChanged{
		ArticleID:     a.id,
		OldPriceCents: old.AmountCents(),
		NewPriceCents: newPrice.AmountCents(),
		Currency:      newPrice.Currency(),
		At:            a.now(),
	})
	return nil
}

// AdjustInventory changes the quantity at a location by a signed delta and
// records an InventoryAdjusted fact. If the location has no level yet and the
// delta is positive, the level is created.
func (a *Article) AdjustInventory(levelID, locationCode string, delta int, reason string) error {
	lvl, ok := a.inventory[locationCode]
	if !ok {
		if delta < 0 {
			return fmt.Errorf("cannot adjust unknown location %q by negative delta %d", locationCode, delta)
		}
		created, err := newInventoryLevel(levelID, locationCode, delta, 0)
		if err != nil {
			return err
		}
		a.inventory[locationCode] = created
		a.record(events.InventoryAdjusted{
			ArticleID: a.id, LocationCode: locationCode, Delta: delta,
			NewQuantity: created.quantity, Reason: reason, At: a.now(),
		})
		return nil
	}
	if err := lvl.adjust(delta); err != nil {
		return err
	}
	a.record(events.InventoryAdjusted{
		ArticleID: a.id, LocationCode: locationCode, Delta: delta,
		NewQuantity: lvl.quantity, Reason: reason, At: a.now(),
	})
	return nil
}

// ReserveStock reserves qty units at a location on behalf of an order and
// records a StockReserved fact. Fails if there is not enough available stock
// (the reserved <= quantity invariant).
func (a *Article) ReserveStock(locationCode string, qty int, reservationID, orderID string) error {
	lvl, ok := a.inventory[locationCode]
	if !ok {
		return fmt.Errorf("cannot reserve stock at unknown location %q", locationCode)
	}
	if err := lvl.reserve(qty); err != nil {
		return err
	}
	a.record(events.StockReserved{
		ArticleID: a.id, LocationCode: locationCode, Quantity: qty,
		ReservationID: reservationID, OrderID: orderID, At: a.now(),
	})
	return nil
}

// ReleaseStock releases qty reserved units at a location and records a
// StockReservationReleased fact.
func (a *Article) ReleaseStock(locationCode string, qty int, reason string) error {
	lvl, ok := a.inventory[locationCode]
	if !ok {
		return fmt.Errorf("cannot release stock at unknown location %q", locationCode)
	}
	if err := lvl.release(qty); err != nil {
		return err
	}
	a.record(events.StockReservationReleased{
		ArticleID: a.id, LocationCode: locationCode, Quantity: qty, Reason: reason, At: a.now(),
	})
	return nil
}

// --- accessors ---

// ID returns the aggregate identity.
func (a *Article) ID() string { return a.id }

// Name returns the article name.
func (a *Article) Name() string { return a.name }

// SKU returns the article's SKU value object.
func (a *Article) SKU() SKU { return a.sku }

// Price returns the article's price value object.
func (a *Article) Price() Money { return a.price }

// InventoryLevelAt returns the level at a location, or (nil, false).
func (a *Article) InventoryLevelAt(locationCode string) (*InventoryLevel, bool) {
	lvl, ok := a.inventory[locationCode]
	return lvl, ok
}

// --- domain events ---

// record appends a fact to the pending list. Events are recorded, not published.
func (a *Article) record(e events.DomainEvent) {
	a.pending = append(a.pending, e)
}

// PendingEvents returns a copy of the recorded-but-undrained events (read-only peek).
func (a *Article) PendingEvents() []events.DomainEvent {
	out := make([]events.DomainEvent, len(a.pending))
	copy(out, a.pending)
	return out
}

// PullPendingEvents returns the pending events and clears the list. A later
// layer (CP5) calls this after Save succeeds, then publishes them.
func (a *Article) PullPendingEvents() []events.DomainEvent {
	out := a.pending
	a.pending = nil
	return out
}
