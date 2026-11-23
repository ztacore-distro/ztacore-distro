package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeJSON(t *testing.T, dir, name string, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return p
}

func TestFipsCheckRequiresInput(t *testing.T) {
	cmd := newFipsCheckCmd()
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected error")
	}
}

func TestFipsCheckPass(t *testing.T) {
	dir := t.TempDir()
	p := writeJSON(t, dir, "evidence.json", map[string]any{
		"summary": map[string]any{"pass": 2, "fail": 0, "unknown": 0, "not_observed": 1, "not_applicable": 0},
	})
	cmd := newFipsCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--evidence", p, "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v\n%s", err, out.String())
	}
	var got fipsCheckResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if !got.OK || len(got.Reports) != 1 || got.Reports[0].Summary.Pass != 2 {
		t.Fatalf("unexpected: %#v", got)
	}
}

func TestFipsCheckFail(t *testing.T) {
	dir := t.TempDir()
	p := writeJSON(t, dir, "evidence.json", map[string]any{
		"summary": map[string]any{"pass": 1, "fail": 1, "unknown": 0, "not_observed": 0, "not_applicable": 0},
	})
	cmd := newFipsCheckCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--evidence", p})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected failure")
	}
}

func TestFipsCheckStrictUnknown(t *testing.T) {
	dir := t.TempDir()
	p := writeJSON(t, dir, "runtime.json", map[string]any{
		"summary": map[string]any{"pass": 1, "fail": 0, "unknown": 1, "not_observed": 0, "not_applicable": 0},
	})
	cmd := newFipsCheckCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--runtime-report", p, "--strict"})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected strict failure")
	}
}
