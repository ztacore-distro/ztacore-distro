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

package kubeconfig

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

// LoadKubeConfig loads the raw kubeconfig for the current context
func LoadKubeConfig(ctx context.Context, path string) (string, error) {
	cmd := exec.CommandContext(ctx, "kubectl", "config", "view", "--raw")
	if path != "" {
		cmd.Env = append(os.Environ(), "KUBECONFIG="+path)
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to load kubeconfig: %w", err)
	}
	return string(out), nil
}

// IsClusterReady checks if the cluster is reachable and ready
func IsClusterReady(ctx context.Context) bool {
	return exec.CommandContext(ctx, "kubectl", "cluster-info").Run() == nil
}
