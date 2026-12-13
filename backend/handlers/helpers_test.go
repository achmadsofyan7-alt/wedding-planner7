package handlers

import "testing"

func TestNullStr_Scan(t *testing.T) {
	s := "initial"
	if err := (*NullStr)(&s).Scan(nil); err != nil {
		t.Fatalf("unexpected error scanning nil: %v", err)
	}
	if s != "" {
		t.Errorf("expected empty string for NULL, got %q", s)
	}

	if err := (*NullStr)(&s).Scan("2026-12-25"); err != nil {
		t.Fatalf("unexpected error scanning string: %v", err)
	}
	if s != "2026-12-25" {
		t.Errorf("expected %q, got %q", "2026-12-25", s)
	}
}

func TestNullInt64_Scan(t *testing.T) {
	v := int64(99)
	if err := (*NullInt64)(&v).Scan(nil); err != nil {
		t.Fatalf("unexpected error scanning nil: %v", err)
	}
	if v != 0 {
		t.Errorf("expected 0 for NULL, got %d", v)
	}

	if err := (*NullInt64)(&v).Scan(int64(42)); err != nil {
		t.Fatalf("unexpected error scanning int64: %v", err)
	}
	if v != 42 {
		t.Errorf("expected 42, got %d", v)
	}
}

func TestNullFloat64_Scan(t *testing.T) {
	v := 123.45
	if err := (*NullFloat64)(&v).Scan(nil); err != nil {
		t.Fatalf("unexpected error scanning nil: %v", err)
	}
	if v != 0 {
		t.Errorf("expected 0 for NULL, got %v", v)
	}

	if err := (*NullFloat64)(&v).Scan(50000.0); err != nil {
		t.Fatalf("unexpected error scanning float64: %v", err)
	}
	if v != 50000.0 {
		t.Errorf("expected 50000.0, got %v", v)
	}
}
