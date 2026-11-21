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

package spire

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const defaultServerSocket = "/tmp/spire-server/private/api.sock"

// RegisterWorkload registers a SPIFFE workload identity via the SPIRE server CLI.
func RegisterWorkload(spiffeID, trustDomain string) error {
	if spiffeID == "" {
		return fmt.Errorf("spiffeID is required")
	}
	if trustDomain == "" {
		return fmt.Errorf("trustDomain is required")
	}

	socket := os.Getenv("SPIRE_SERVER_SOCKET")
	if socket == "" {
		socket = defaultServerSocket
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "spire-server", "entry", "create",
		"-socketPath", socket,
		"-spiffeID", spiffeID,
		"-selector", "k8s:ns:default",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("register workload %s: %w: %s", spiffeID, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// GetTrustBundle retrieves the SPIFFE trust bundle via the SPIRE server CLI.
func GetTrustBundle(trustDomain string) (string, error) {
	if trustDomain == "" {
		return "", fmt.Errorf("trustDomain is required")
	}

	socket := os.Getenv("SPIRE_SERVER_SOCKET")
	if socket == "" {
		socket = defaultServerSocket
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "spire-server", "bundle", "show",
		"-socketPath", socket,
		"-format", "pem",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("get trust bundle for %s: %w: %s", trustDomain, err, strings.TrimSpace(string(out)))
	}
	bundle := strings.TrimSpace(string(out))
	if bundle == "" {
		return "", fmt.Errorf("empty trust bundle returned for %s", trustDomain)
	}
	return bundle, nil
}
