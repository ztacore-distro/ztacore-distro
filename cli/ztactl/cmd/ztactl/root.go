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
	"fmt"

	"github.com/spf13/cobra"
)

// Execute runs the ztactl CLI
func Execute(version, commit, date, builtBy string) error {
	var rootCmd = &cobra.Command{
		Use:   "ztactl",
		Short: "ZTA Core Distro CLI - DoD IL4/IL5 Zero Trust Architecture",
		Long: `ztactl is the command-line interface for ZTA Core Distro,
a production-hardened Zero Trust distribution for DoD Impact Levels 4/5.

Components:
  - SPIFFE/SPIRE: Workload identity and mTLS
  - Cilium: Microsegmentation, encryption, observability
  - OPA Gatekeeper: Admission control (Rego policies)
  - Cedar: Runtime ABAC authorization

Examples:
  ztactl demo          Run local kind-based demo
  ztactl deploy        Deploy ZTA Core Distro to cluster
  ztactl evidence      Generate OSCAL policy evidence
  ztactl version       Print version information`,
		Version: version,
	}

	rootCmd.AddCommand(demoCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(evidenceCmd)
	rootCmd.AddCommand(complianceCmd)
	rootCmd.AddCommand(spireCmd)
	rootCmd.AddCommand(bundleCmd)
	rootCmd.AddCommand(newFipsCmd())
	rootCmd.AddCommand(newVersionCmd(version, commit, date, builtBy))

	// Set version template to include commit and date
	rootCmd.SetVersionTemplate(fmt.Sprintf(
		"ztactl version %s\ncommit: %s\ndate: %s\nbuilt by: %s\n",
		version, commit, date, builtBy,
	))

	return rootCmd.Execute()
}
