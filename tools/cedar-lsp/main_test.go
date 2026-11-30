package main

import "testing"

func TestAnalyzeBalanced(t *testing.T) {
	d := Analyze("permit (principal, action, resource);")
	if len(d) != 0 {
		t.Fatalf("expected 0 diagnostics, got %d: %+v", len(d), d)
	}
}

func TestAnalyzeUnbalanced(t *testing.T) {
	d := Analyze("permit (principal, action, resource) {")
	if len(d) == 0 {
		t.Fatal("expected diagnostics")
	}
}

func TestAnalyzeMissingKeyword(t *testing.T) {
	d := Analyze("// just a comment")
	found := false
	for _, x := range d {
		if x.Message == "policy should contain permit or forbid" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected keyword diagnostic")
	}
}
