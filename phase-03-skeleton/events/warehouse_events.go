package events

import "time"

// ArticleCreated is recorded when a new Article is published.
type ArticleCreated struct {
	ArticleID   string
	SKU         string
	ArticleName string
	PriceCents  int64
	Currency    string
	At          time.Time
}

func (e ArticleCreated) EventName() string     { return "ArticleCreated" }
func (e ArticleCreated) OccurredAt() time.Time { return e.At }

// ArticlePriceChanged is recorded when an Article's price changes.
// The currency never changes on this event (changing currency is a separate
// migration flow, not a price change).
type ArticlePriceChanged struct {
	ArticleID     string
	OldPriceCents int64
	NewPriceCents int64
	Currency      string
	At            time.Time
}

func (e ArticlePriceChanged) EventName() string     { return "ArticlePriceChanged" }
func (e ArticlePriceChanged) OccurredAt() time.Time { return e.At }

// InventoryAdjusted is recorded when an InventoryLevel's quantity changes
// (positive or negative delta).
type InventoryAdjusted struct {
	ArticleID    string
	LocationCode string
	Delta        int
	NewQuantity  int
	Reason       string
	At           time.Time
}

func (e InventoryAdjusted) EventName() string     { return "InventoryAdjusted" }
func (e InventoryAdjusted) OccurredAt() time.Time { return e.At }

// StockReserved is recorded when units are reserved against an InventoryLevel
// on behalf of an order.
type StockReserved struct {
	ArticleID     string
	LocationCode  string
	Quantity      int
	ReservationID string
	OrderID       string
	At            time.Time
}

func (e StockReserved) EventName() string     { return "StockReserved" }
func (e StockReserved) OccurredAt() time.Time { return e.At }

// StockReservationReleased is recorded when reserved units are released
// (cancelled, expired or confirmed).
type StockReservationReleased struct {
	ArticleID    string
	LocationCode string
	Quantity     int
	Reason       string
	At           time.Time
}

func (e StockReservationReleased) EventName() string     { return "StockReservationReleased" }
func (e StockReservationReleased) OccurredAt() time.Time { return e.At }
