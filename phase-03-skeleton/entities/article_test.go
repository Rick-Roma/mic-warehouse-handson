package entities

import (
	"testing"

	"warehouse.local/core/events"
)

func mustSKU(t *testing.T, code string) SKU {
	t.Helper()
	s, err := NewSKU(code)
	if err != nil {
		t.Fatalf("NewSKU(%q): %v", code, err)
	}
	return s
}

func mustMoney(t *testing.T, cents int64, cur string) Money {
	t.Helper()
	m, err := NewMoney(cents, cur)
	if err != nil {
		t.Fatalf("NewMoney(%d,%q): %v", cents, cur, err)
	}
	return m
}

func newValidArticle(t *testing.T) *Article {
	t.Helper()
	a, err := NewArticle("art-1", "NAS Lite 4 Bay", mustSKU(t, "HW-0001"), mustMoney(t, 13480, "EUR"))
	if err != nil {
		t.Fatalf("NewArticle: %v", err)
	}
	return a
}

func TestNewArticleFactory(t *testing.T) {
	cases := []struct {
		name        string
		id, artName string
		priceCents  int64
		valid       bool
	}{
		{"ok", "art-1", "Widget", 100, true},
		{"empty id", "", "Widget", 100, false},
		{"empty name", "art-1", "", 100, false},
		{"zero price rejected on aggregate", "art-1", "Widget", 0, false},
		{"negative price impossible via money but guard holds", "art-1", "Widget", 100, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// price 0 must still build a valid Money (zero allowed) but fail on Article.
			price := mustMoney(t, tc.priceCents, "EUR")
			_, err := NewArticle(tc.id, tc.artName, mustSKU(t, "HW-0001"), price)
			if tc.valid && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatalf("expected invalid, got no error")
			}
		})
	}
}

func TestNewArticleRecordsArticleCreated(t *testing.T) {
	a := newValidArticle(t)
	pending := a.PendingEvents()
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending event, got %d", len(pending))
	}
	ev, ok := pending[0].(events.ArticleCreated)
	if !ok {
		t.Fatalf("expected ArticleCreated, got %T", pending[0])
	}
	if ev.ArticleID != "art-1" || ev.SKU != "HW-0001" || ev.PriceCents != 13480 || ev.Currency != "EUR" {
		t.Fatalf("ArticleCreated payload wrong: %+v", ev)
	}
}

func TestChangePriceKeepsCurrencyAndRecordsFact(t *testing.T) {
	a := newValidArticle(t)
	a.PullPendingEvents() // drain the creation event

	if err := a.ChangePrice(mustMoney(t, 9999, "EUR")); err != nil {
		t.Fatalf("ChangePrice: %v", err)
	}
	if a.Price().AmountCents() != 9999 {
		t.Fatalf("price not updated, got %s", a.Price())
	}
	pending := a.PendingEvents()
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending event, got %d", len(pending))
	}
	if _, ok := pending[0].(events.ArticlePriceChanged); !ok {
		t.Fatalf("expected ArticlePriceChanged, got %T", pending[0])
	}
}

func TestChangePriceRejectsCurrencyChange(t *testing.T) {
	a := newValidArticle(t)
	if err := a.ChangePrice(mustMoney(t, 9999, "USD")); err == nil {
		t.Fatal("ChangePrice must reject a currency change")
	}
	if a.Price().Currency() != "EUR" {
		t.Fatalf("currency must not change on failure, got %s", a.Price().Currency())
	}
}

func TestChangePriceRejectsNonPositive(t *testing.T) {
	a := newValidArticle(t)
	if err := a.ChangePrice(mustMoney(t, 0, "EUR")); err == nil {
		t.Fatal("ChangePrice must reject a zero price on the aggregate")
	}
}

func TestAdjustInventoryCreatesAndRecords(t *testing.T) {
	a := newValidArticle(t)
	a.PullPendingEvents()

	if err := a.AdjustInventory("lvl-1", "IT-MILANO1", 10, "initial stock"); err != nil {
		t.Fatalf("AdjustInventory: %v", err)
	}
	lvl, ok := a.InventoryLevelAt("IT-MILANO1")
	if !ok || lvl.Quantity() != 10 {
		t.Fatalf("level not created correctly: ok=%v lvl=%+v", ok, lvl)
	}
	pending := a.PendingEvents()
	if len(pending) != 1 {
		t.Fatalf("expected 1 event, got %d", len(pending))
	}
	if _, ok := pending[0].(events.InventoryAdjusted); !ok {
		t.Fatalf("expected InventoryAdjusted, got %T", pending[0])
	}
}

func TestAdjustInventoryRejectsNegativeOnUnknownLocation(t *testing.T) {
	a := newValidArticle(t)
	if err := a.AdjustInventory("lvl-1", "IT-MILANO1", -5, "bad"); err == nil {
		t.Fatal("negative delta on unknown location must fail")
	}
}

func TestReserveStockRespectsAvailability(t *testing.T) {
	a := newValidArticle(t)
	if err := a.AdjustInventory("lvl-1", "IT-MILANO1", 10, "initial"); err != nil {
		t.Fatalf("AdjustInventory: %v", err)
	}
	a.PullPendingEvents()

	if err := a.ReserveStock("IT-MILANO1", 4, "res-1", "ord-1"); err != nil {
		t.Fatalf("ReserveStock: %v", err)
	}
	lvl, _ := a.InventoryLevelAt("IT-MILANO1")
	if lvl.Reserved() != 4 || lvl.Available() != 6 {
		t.Fatalf("reserved=%d available=%d, want 4/6", lvl.Reserved(), lvl.Available())
	}
	// reserving beyond availability must fail and not mutate
	if err := a.ReserveStock("IT-MILANO1", 7, "res-2", "ord-2"); err == nil {
		t.Fatal("reserving beyond available must fail")
	}
	if lvl.Reserved() != 4 {
		t.Fatalf("failed reserve must not mutate, reserved=%d", lvl.Reserved())
	}
	pending := a.PendingEvents()
	if len(pending) != 1 {
		t.Fatalf("expected 1 StockReserved event, got %d", len(pending))
	}
	if _, ok := pending[0].(events.StockReserved); !ok {
		t.Fatalf("expected StockReserved, got %T", pending[0])
	}
}

func TestReserveStockUnknownLocationFails(t *testing.T) {
	a := newValidArticle(t)
	if err := a.ReserveStock("NOWHERE", 1, "r", "o"); err == nil {
		t.Fatal("reserving at unknown location must fail")
	}
}

func TestReleaseStockRecordsFact(t *testing.T) {
	a := newValidArticle(t)
	_ = a.AdjustInventory("lvl-1", "IT-MILANO1", 10, "initial")
	_ = a.ReserveStock("IT-MILANO1", 5, "res-1", "ord-1")
	a.PullPendingEvents()

	if err := a.ReleaseStock("IT-MILANO1", 2, "cancelled"); err != nil {
		t.Fatalf("ReleaseStock: %v", err)
	}
	lvl, _ := a.InventoryLevelAt("IT-MILANO1")
	if lvl.Reserved() != 3 {
		t.Fatalf("reserved=%d, want 3", lvl.Reserved())
	}
	pending := a.PendingEvents()
	if len(pending) != 1 {
		t.Fatalf("expected 1 event, got %d", len(pending))
	}
	if _, ok := pending[0].(events.StockReservationReleased); !ok {
		t.Fatalf("expected StockReservationReleased, got %T", pending[0])
	}
}

func TestPullPendingEventsDrains(t *testing.T) {
	a := newValidArticle(t) // records ArticleCreated
	first := a.PullPendingEvents()
	if len(first) != 1 {
		t.Fatalf("expected 1 drained event, got %d", len(first))
	}
	if len(a.PullPendingEvents()) != 0 {
		t.Fatal("second pull must return empty (events drained)")
	}
}
