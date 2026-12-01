package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fipsMergeTestDisclaimer = "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."

const fipsMergeBase = `{"component-definition":{"metadata":{"oscal-version":"1.1.2","props":[{"name":"policy-engine","value":"OPA"}]},"components":[{"title":"policy-base"}]}}`

func writeFipsEvidenceForMerge(t *testing.T, dir, status string) string {
	return writeFipsEvidenceForMergeWithID(t, dir, status, "tls.probe")
}

func writeFipsEvidenceForMergeWithID(t *testing.T, dir, status, id string) string {
	t.Helper()
	src := map[string]any{
		"schemaVersion": 1,
		"profile":       "fips",
		"disclaimer":    fipsMergeTestDisclaimer,
		"components": []map[string]any{
			{"name": "tls-endpoint", "type": "runtime-probe", "claimLevel": "L2", "status": status},
		},
		"checks": []map[string]any{
			{"id": id, "component": "tls-endpoint", "level": "L2", "status": status, "observed": ""},
		},
		"summary": map[string]any{"pass": 0, "fail": 0, "unknown": 0, "not_observed": 1, "not_applicable": 0},
	}
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	path := filepath.Join(dir, "fips-evidence.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write evidence: %v", err)
	}
	return path
}

func mergedDoc(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse merged document: %v", err)
	}
	cd, ok := doc["component-definition"].(map[string]any)
	if !ok {
		t.Fatal("missing component-definition")
	}
	return cd
}

func propsByName(t *testing.T, raw any) map[string]any {
	t.Helper()
	props, ok := raw.([]any)
	if !ok {
		t.Fatal("missing props array")
	}
	out := map[string]any{}
	for _, item := range props {
		p, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if name, ok := p["name"].(string); ok {
			out[name] = p["value"]
		}
	}
	return out
}

func TestMergeFipsEvidencePreservesStatuses(t *testing.T) {
	path := writeFipsEvidenceForMerge(t, t.TempDir(), "not_observed")
	out, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	cd := mergedDoc(t, out)
	metadata, ok := cd["metadata"].(map[string]any)
	if !ok {
		t.Fatal("missing metadata")
	}
	if metadata["oscal-version"] != "1.1.3" {
		t.Fatalf("oscal-version = %v, want 1.1.3", metadata["oscal-version"])
	}
	metaProps := propsByName(t, metadata["props"])
	if metaProps["policy-engine"] != "OPA" {
		t.Fatalf("policy prop lost: %v", metaProps)
	}
	if metaProps["fips-evidence-disclaimer"] != fipsMergeTestDisclaimer {
		t.Fatalf("disclaimer prop = %v", metaProps["fips-evidence-disclaimer"])
	}
	components, ok := cd["components"].([]any)
	if !ok {
		t.Fatal("missing components array")
	}
	titles := map[string]bool{}
	var fipsProps map[string]any
	for _, item := range components {
		c, ok := item.(map[string]any)
		if !ok {
			continue
		}
		title, _ := c["title"].(string)
		titles[title] = true
		if title == "tls-endpoint" {
			fipsProps = propsByName(t, c["props"])
		}
	}
	if !titles["policy-base"] || !titles["tls-endpoint"] {
		t.Fatalf("components = %v", titles)
	}
	if fipsProps["check:tls.probe:status"] != "not_observed" {
		t.Fatalf("check status = %v", fipsProps["check:tls.probe:status"])
	}
}

func TestMergeFipsEvidenceRejectsUnknownStatus(t *testing.T) {
	path := writeFipsEvidenceForMerge(t, t.TempDir(), "definitely-pass")
	if _, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path); err == nil {
		t.Fatal("expected error for out-of-vocabulary status")
	}
}

func TestMergeFipsEvidenceRejectsInvalidBase(t *testing.T) {
	path := writeFipsEvidenceForMerge(t, t.TempDir(), "not_observed")
	if _, err := mergeFipsEvidenceIntoOscal([]byte("{}"), path); err == nil {
		t.Fatal("expected error for invalid base document")
	}
}

func TestMergeFipsEvidenceRejectsUnsafeCheckIDs(t *testing.T) {
	for _, id := range []string{
		"",
		"tls probe",
		"tls/probe",
		"tls:probe",
		".tls.probe",
		"-tls.probe",
		strings.Repeat("a", 129),
	} {
		path := writeFipsEvidenceForMergeWithID(t, t.TempDir(), "not_observed", id)
		_, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path)
		if err == nil {
			t.Fatalf("expected error for check ID %q", id)
		}
		want := fmt.Sprintf("check ID %q is not CRD-safe", id)
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q, want substring %q", err, want)
		}
	}
}

func TestMergeFipsEvidenceAcceptsCrdSafeCheckID(t *testing.T) {
	id := "L2_tls-probe.1"
	path := writeFipsEvidenceForMergeWithID(t, t.TempDir(), "unknown", id)
	out, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	for _, item := range mergedDoc(t, out)["components"].([]any) {
		c := item.(map[string]any)
		if c["title"] == "tls-endpoint" {
			got := propsByName(t, c["props"])["check:"+id+":status"]
			if got != "unknown" {
				t.Fatalf("check status = %v, want unknown", got)
			}
			return
		}
	}
	t.Fatal("tls-endpoint component missing")
}
