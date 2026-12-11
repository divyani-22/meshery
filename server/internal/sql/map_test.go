package sql

import (
	"database/sql/driver"
	"testing"
)

// Test cases for sql.Map
func TestSMap(t *testing.T) {
	// Test sql.Map.Scan
	m := Map{}
	err := m.Scan([]byte(`{"foo": "bar"}`))
	if err != nil {
		t.Errorf("Scan error: %v", err)
	}
	if m["foo"] != "bar" {
		t.Errorf("Scan error: expected %v, got %v", "bar", m["foo"])
	}

	// Test sql.Map.Value
	v, err := m.Value()
	if err != nil {
		t.Errorf("Value error: %v", err)
	}

	if v != driver.Value(`{"foo":"bar"}`) {
		t.Errorf("Value error: expected %v, got %v", `{"foo":"bar"}`, string(v.([]byte)))
	}

	// Test sql.Map.UnmarshalJSON
	err = m.UnmarshalJSON([]byte(`{"foo": "bar"}`))
	if err != nil {
		t.Errorf("UnmarshalJSON error: %v", err)
	}
	if m["foo"] != "bar" {
		t.Errorf("UnmarshalJSON error: expected %v, got %v", "bar", m["foo"])
	}
}

func TestMapScanNull(t *testing.T) {
	m := Map{"stale": "value"}
	if err := m.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) error: %v", err)
	}
	if m != nil {
		t.Fatalf("Scan(nil): expected nil map, got %v", m)
	}

	// A model struct holding a NULL column must still decode through
	// database/sql's Scanner contract.
	var nilMap Map
	if err := nilMap.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) on nil map error: %v", err)
	}
	if nilMap != nil {
		t.Fatalf("Scan(nil) on nil map: expected nil, got %v", nilMap)
	}
}

func TestMapScanRejectsUnsupportedSource(t *testing.T) {
	var m Map
	if err := m.Scan(42); err == nil {
		t.Fatal("Scan(42): expected an error for a non-[]byte, non-string source")
	}
}

func TestMapUnmarshalTextIntoNilMap(t *testing.T) {
	var m Map
	if err := m.UnmarshalText([]byte(`{"a": 1, "b": "two"}`)); err != nil {
		t.Fatalf("UnmarshalText error: %v", err)
	}
	if m["a"] != float64(1) || m["b"] != "two" {
		t.Fatalf("UnmarshalText: expected decoded keys, got %v", m)
	}
}

func TestMapUnmarshalTextInvalid(t *testing.T) {
	var m Map
	if err := m.UnmarshalText([]byte(`not json`)); err == nil {
		t.Fatal("UnmarshalText: expected an error for invalid JSON")
	}
}
