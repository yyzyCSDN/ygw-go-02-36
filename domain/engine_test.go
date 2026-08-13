package domain

import (
	"encoding/json"
	"testing"
)

func TestStockSnapshotLifecycle(t *testing.T) {
	engine := NewStockSnapshot()
	if err := engine.OpenWarehouse(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterStock(StockSnapshotRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.CaptureSnapshot("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.DeleteSnapshot("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountItems(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseWarehouse(); err != nil {
		t.Fatal(err)
	}
}

func TestStockSnapshotPrioritiesAndExport(t *testing.T) {
	engine := NewStockSnapshot()
	_ = engine.RegisterStock(StockSnapshotRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterStock(StockSnapshotRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeStock("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportSnapshots()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestStockSnapshotRejectsInvalidOperations(t *testing.T) {
	engine := NewStockSnapshot()
	if err := engine.RegisterStock(StockSnapshotRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterStock(StockSnapshotRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterStock(StockSnapshotRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.DeleteSnapshot("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeStock("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
