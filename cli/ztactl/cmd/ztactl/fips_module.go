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
	"crypto/fips140"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

type fipsModuleStatus struct {
	Enabled bool   `json:"enabled"`
	Version string `json:"version"`
	Module  string `json:"module"`
}

func newFipsModuleCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "module",
		Short: "Report FIPS 140-3 module status",
		Long:  "Report whether the Go FIPS 140-3 validated cryptographic module is enabled and its version.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceUsage = true
			status := fipsModuleStatus{
				Enabled: fips140.Enabled(),
				Version: fips140.Version(),
				Module:  "Go FIPS 140-3 module (CMVP #5581)",
			}
			if jsonOut {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(status)
			}
			fmt.Printf("FIPS module: %s\n", status.Module)
			fmt.Printf("  enabled: %t\n", status.Enabled)
			fmt.Printf("  version: %s\n", status.Version)
			if !status.Enabled {
				return fmt.Errorf("FIPS 140-3 module is not enabled (set GOFIPS140)")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func init() {
	// registered in newFipsCmd via AddCommand at construction time
}
