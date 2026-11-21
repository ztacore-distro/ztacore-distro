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
	rootCmd.AddCommand(versionCmd)

	// Set version template to include commit and date
	rootCmd.SetVersionTemplate(fmt.Sprintf(
		"ztactl version %s\ncommit: %s\ndate: %s\nbuilt by: %s\n",
		version, commit, date, builtBy,
	))

	return rootCmd.Execute()
}
