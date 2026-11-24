package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFipsEvidenceGenerate(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "evidence.json")
	out := filepath.Join(dir, "oscal.json")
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
			{"id": "ztactl.build.gofips140", "component": "ztactl", "level": "L1", "expected": "latest", "observed": "latest", "status": "pass"},
		},
		"summary": map[string]any{"pass": 1, "fail": 0, "unknown": 0, "not_observed": 0, "not_applicable": 0},
	}
	b, _ := json.Marshal(src)
	os.WriteFile(in, b, 0o644)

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
	// disclaimer present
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
