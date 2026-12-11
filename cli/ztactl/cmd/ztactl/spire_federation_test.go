// Copyright The ZTA Core Distro Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSpireFederationWritesConfig(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "fed.json")
	cmd := spireCmd
	cmd.SetArgs([]string{"federation", "create", "--output", out, "--local-trust-domain", "a.mil", "--remote", "b.mil=https://b/bundle"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var c SpireFederationConfig
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if c.LocalTrustDomain != "a.mil" {
		t.Fatalf("local: %s", c.LocalTrustDomain)
	}
	if len(c.Clusters) != 1 || c.Clusters[0].TrustDomain != "b.mil" {
		t.Fatalf("clusters: %+v", c.Clusters)
	}
	if !c.AutoSync {
		t.Fatal("autosync false")
	}
}
