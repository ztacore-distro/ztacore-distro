package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStandaloneEvidenceForGenerate(t *testing.T, inPath, id, status string) {
	t.Helper()
	src := map[string]any{
		"schemaVersion": 1,
		"gitSha":        "abc123",
		"profile":       "fips",
		"chartVersion":  "0.1.8",
		"disclaimer":    "test disclaimer",
		"components": []map[string]any{
			{"name": "ztactl", "type": "owned", "claimLevel": "L1", "status": "pass", "image": map[string]any{"repository": "ghcr.io/x", "tag": "fips", "digest": "sha256:aaa"}, "build": map[string]any{"goFips140": "GOFIPS140=latest"}},
		},
		"checks": []map[string]any{
			{"id": id, "component": "ztactl", "level": "L1", "expected": "latest", "observed": "latest", "status": status},
		},
		"summary": map[string]any{"pass": 1, "fail": 0, "unknown": 0, "not_observed": 0, "not_applicable": 0},
	}
	b, _ := json.Marshal(src)
	if err := os.WriteFile(inPath, b, 0o644); err != nil {
		t.Fatalf("write evidence: %v", err)
	}
}

func TestFipsEvidenceGenerate(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "evidence.json")
	out := filepath.Join(dir, "oscal.json")
	writeStandaloneEvidenceForGenerate(t, in, "ztactl.build.gofips140", "pass")

	if err := generateFipsOscal(in, out); err != nil {
		t.Fatalf("generate: %v", err)
	}
	data, _ := os.ReadFile(out)
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	cd := doc["component-definition"].(map[string]any)
	if cd["components"] == nil {
		t.Fatal("missing components")
	}
	meta := cd["metadata"].(map[string]any)
	props := meta["props"].([]any)
	found := false
	for _, p := range props {
		pm := p.(map[string]any)
		if pm["name"] == "fips-evidence-disclaimer" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing disclaimer prop")
	}
}

func TestFipsEvidenceGenerateRejectsUnsafeCheckIDs(t *testing.T) {
	for _, id := range []string{
		"", " ", "tls probe", "tls/probe", "tls:probe", ".tls.probe", strings.Repeat("a", 129),
	} {
		dir := t.TempDir()
		in := filepath.Join(dir, "evidence.json")
		out := filepath.Join(dir, "oscal.json")
		writeStandaloneEvidenceForGenerate(t, in, id, "unknown")
		err := generateFipsOscal(in, out)
		if err == nil || !strings.Contains(err.Error(), "not CRD-safe") {
			t.Fatalf("error for %q = %v, want not CRD-safe", id, err)
		}
		if _, statErr := os.Stat(out); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("output exists for %q: %v", id, statErr)
		}
	}
}

func TestFipsEvidenceGenerateAccepts128CharCheckID(t *testing.T) {
	id := strings.Repeat("a", 128)
	dir := t.TempDir()
	in := filepath.Join(dir, "evidence.json")
	out := filepath.Join(dir, "oscal.json")
	writeStandaloneEvidenceForGenerate(t, in, id, "unknown")
	if err := generateFipsOscal(in, out); err != nil {
		t.Fatalf("generate: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	cd := mergedDoc(t, data)
	components, ok := cd["components"].([]any)
	if !ok {
		t.Fatal("missing components")
	}
	for _, item := range components {
		c := item.(map[string]any)
		if c["title"] == "ztactl" {
			got := propsByName(t, c["props"])["check:"+id+":status"]
			if got != "unknown" {
				t.Fatalf("check status = %v, want unknown", got)
			}
			return
		}
	}
	t.Fatal("ztactl component missing")
}
