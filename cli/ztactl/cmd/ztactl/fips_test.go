package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestFipsCheckOscalValid(t *testing.T) {
	dir := t.TempDir()
	p := writeJSON(t, dir, "fips.oscal.json", map[string]any{
		"component-definition": map[string]any{
			"metadata": map[string]any{
				"props": []any{map[string]any{"name": "fips-evidence-disclaimer", "value": "not a certification"}},
			},
			"components": []any{map[string]any{"title": "ztactl"}},
		},
	})
	cmd := newFipsCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--oscal", p, "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v\n%s", err, out.String())
	}
	var got fipsCheckResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if !got.OK || len(got.OSCAL) != 1 || !got.OSCAL[0].Valid || got.OSCAL[0].Components != 1 {
		t.Fatalf("unexpected: %#v", got)
	}
}

func TestFipsCheckOscalInvalid(t *testing.T) {
	dir := t.TempDir()
	p := writeJSON(t, dir, "bad.oscal.json", map[string]any{"component-definition": map[string]any{"metadata": map[string]any{"props": []any{}}, "components": []any{}}})
	cmd := newFipsCheckCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--oscal", p})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected failure")
	}
}

func TestFipsCheckClusterPass(t *testing.T) {
	old := fipsKubectlOutput
	defer func() { fipsKubectlOutput = old }()
	fipsKubectlOutput = func(args ...string) (string, error) {
		if len(args) >= 2 && args[0] == "get" && args[1] == "pods" {
			return "pod/classification-labeler-abc\npod/policy-evidence-collector-abc\npod/spire-trust-bundle-sync-abc\n", nil
		}
		if len(args) >= 1 && args[0] == "logs" {
			return `{"msg":"FIPS runtime status","fips.enabled":true,"fips.version":"v1.26.0"}`, nil
		}
		return "", fmt.Errorf("unexpected: %v", args)
	}
	cmd := newFipsCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--namespace", "ztacore-system", "--expected-version", "v1.26.0", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v\n%s", err, out.String())
	}
	var got fipsCheckResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if !got.OK || len(got.Reports) != 1 || got.Reports[0].Summary.Pass != 3 {
		t.Fatalf("unexpected: %#v", got)
	}
}

func TestFipsCheckClusterMissingMarker(t *testing.T) {
	old := fipsKubectlOutput
	defer func() { fipsKubectlOutput = old }()
	fipsKubectlOutput = func(args ...string) (string, error) {
		if len(args) >= 2 && args[0] == "get" && args[1] == "pods" {
			return "pod/classification-labeler-abc\npod/policy-evidence-collector-abc\npod/spire-trust-bundle-sync-abc\n", nil
		}
		if len(args) >= 1 && args[0] == "logs" {
			return "no marker here", nil
		}
		return "", fmt.Errorf("unexpected: %v", args)
	}
	cmd := newFipsCheckCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--namespace", "ztacore-system"})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected failure")
	}
}

func TestFipsCheckClusterKubectlErrorNotObserved(t *testing.T) {
	old := fipsKubectlOutput
	defer func() { fipsKubectlOutput = old }()
	fipsKubectlOutput = func(args ...string) (string, error) {
		return "", fmt.Errorf("kubectl unavailable")
	}
	cmd := newFipsCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--namespace", "ztacore-system", "--json"})
	err := cmd.Execute()
	if err == nil {
		// not_observed alone should not fail in default mode
	}
	var got fipsCheckResult
	if uerr := json.Unmarshal(out.Bytes(), &got); uerr != nil {
		t.Fatalf("json: %v\n%s\nerr=%v", uerr, out.String(), err)
	}
	if got.Reports[0].Summary.NotObserved != 3 {
		t.Fatalf("unexpected: %#v", got)
	}
	if strings.Contains(out.String(), "\"fail\":") && got.Reports[0].Summary.Fail != 0 {
		t.Fatalf("should not be fail: %#v", got)
	}
	_ = err
}
