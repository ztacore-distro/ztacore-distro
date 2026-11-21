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

package helm

import (
	"context"
	"fmt"
	"os/exec"
)

// InstallChart installs a Helm chart with the given values
func InstallChart(ctx context.Context, chart, release, namespace, valuesFile string, dryRun bool) error {
	args := []string{"install"}
	if dryRun {
		args = append(args, "--dry-run")
	}
	args = append(args, release, chart, "--namespace", namespace)
	if valuesFile != "" {
		args = append(args, "--values", valuesFile)
	}

	cmd := exec.CommandContext(ctx, "helm", args...)
	out, err := cmd.CombinedOutput()
	fmt.Print(string(out))
	return err
}

// TemplateChart renders a Helm chart to YAML
func TemplateChart(ctx context.Context, chart, release, namespace, valuesFile string) (string, error) {
	args := []string{"template", release, chart, "--namespace", namespace}
	if valuesFile != "" {
		args = append(args, "--values", valuesFile)
	}

	cmd := exec.CommandContext(ctx, "helm", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("helm template failed: %w: %s", err, out)
	}
	return string(out), nil
}
