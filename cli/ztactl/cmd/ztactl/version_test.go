package main

import (
	"bytes"
	"crypto/fips140"
	"encoding/json"
	"strings"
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
	if got["version"] != "1.2.3" {
		t.Fatalf("unexpected version: %#v", got["version"])
	}
	enabled, ok := got["fipsEnabled"].(bool)
	if !ok {
		t.Fatalf("fipsEnabled not bool: %#v", got["fipsEnabled"])
	}
	if enabled != fips140.Enabled() {
		t.Fatalf("fipsEnabled=%v, want %v", enabled, fips140.Enabled())
	}
	if _, ok := got["goVersion"]; !ok {
		t.Fatalf("missing goVersion: %#v", got)
	}
	fipsVersion, _ := got["fipsVersion"].(string)
	if enabled {
		if fipsVersion == "" || fipsVersion == "latest" {
			t.Fatalf("expected concrete fipsVersion when enabled, got %#v", fipsVersion)
		}
	} else if fipsVersion == "latest" {
		t.Fatalf("standard build should not report fipsVersion=latest: %#v", got)
	}
}

func TestVersionCommandHumanOutput(t *testing.T) {
	cmd := newVersionCmd("1.2.3", "abc", "2026-11-22T00:00:00Z", "test")
	var out bytes.Buffer
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	s := out.String()
	for _, want := range []string{"ztactl version 1.2.3", "commit: abc", "date: 2026-11-22T00:00:00Z", "built by: test", "fips: "} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in output:\n%s", want, s)
		}
	}
	if !fips140.Enabled() && strings.Contains(s, "(latest)") {
		t.Fatalf("standard build should not report (latest):\n%s", s)
	}
}
