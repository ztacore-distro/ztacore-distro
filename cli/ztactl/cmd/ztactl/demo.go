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
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true

		// Run setup
		fmt.Println("=== Running demo setup ===")
		setupCmd := exec.CommandContext(cmd.Context(), "make", "-f", "../demo/Makefile", "setup")
		setupCmd.Dir = ".."
		setupOut, setupErr := setupCmd.CombinedOutput()
		fmt.Print(string(setupOut))
		if setupErr != nil {
			return fmt.Errorf("demo setup failed: %w", setupErr)
		}

		// Run verify
		fmt.Println("=== Running demo verification ===")
		verifyCmd := exec.CommandContext(cmd.Context(), "make", "-f", "../demo/Makefile", "verify")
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
