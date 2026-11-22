package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestVersionCommandJSON(t *testing.T) {
	cmd := newVersionCmd("1.2.3", "abc", "2026-11-22T00:00:00Z", "test")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if got["version"] != "1.2.3" || got["fipsEnabled"] != false {
		t.Fatalf("unexpected output: %#v", got)
	}
	if _, ok := got["goVersion"]; !ok {
		t.Fatalf("missing goVersion: %#v", got)
	}
}
