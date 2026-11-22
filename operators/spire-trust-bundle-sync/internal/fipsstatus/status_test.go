package fipsstatus

import "testing"

func TestFields(t *testing.T) {
	fields := Fields()
	if len(fields) != 4 {
		t.Fatalf("expected 4 fields, got %d: %#v", len(fields), fields)
	}
	if fields[0] != "fips.enabled" {
		t.Fatalf("unexpected key: %#v", fields[0])
	}
	if _, ok := fields[1].(bool); !ok {
		t.Fatalf("expected bool enabled value, got %T", fields[1])
	}
	if fields[2] != "fips.version" {
		t.Fatalf("unexpected key: %#v", fields[2])
	}
	if _, ok := fields[3].(string); !ok {
		t.Fatalf("expected string version value, got %T", fields[3])
	}
}
