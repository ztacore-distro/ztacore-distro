package main

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var demoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Run local kind-based demo",
	Long: `Run a 5-minute local demonstration of ZTA Core Distro
on a kind cluster with SPIFFE identity, mTLS, Gatekeeper policies,
Cedar ABAC, Cilium microsegmentation, and OSCAL evidence collection.

This wraps the demo/Makefile targets for setup and verification.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		// Run setup
		fmt.Println("=== Running demo setup ===")
		setupCmd := exec.Command("make", "-f", "../demo/Makefile", "setup")
		setupCmd.Dir = ".."
		setupOut, setupErr := setupCmd.CombinedOutput()
		fmt.Print(string(setupOut))
		if setupErr != nil {
			return fmt.Errorf("demo setup failed: %w", setupErr)
		}

		// Run verify
		fmt.Println("=== Running demo verification ===")
		verifyCmd := exec.Command("make", "-f", "../demo/Makefile", "verify")
		verifyCmd.Dir = ".."
		verifyOut, verifyErr := verifyCmd.CombinedOutput()
		fmt.Print(string(verifyOut))
		if verifyErr != nil {
			return fmt.Errorf("demo verification failed: %w", verifyErr)
		}

		fmt.Println("=== Demo complete ===")
		return nil
	},
}

func init() {
	demoCmd.Flags().BoolP("kind", "k", true, "Create kind cluster for demo")
}
