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
	"runtime"

	"github.com/spf13/cobra"
)

type versionInfo struct {
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Date        string `json:"date"`
	BuiltBy     string `json:"builtBy"`
	GoVersion   string `json:"goVersion"`
	FIPSEnabled bool   `json:"fipsEnabled"`
	FIPSVersion string `json:"fipsVersion,omitempty"`
}

func newVersionCmd(version, commit, date, builtBy string) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  `Print version information for ztactl CLI.`,
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output version information as JSON")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		fipsEnabled := fips140.Enabled()
		fipsVersion := fips140.Version()
		if !fipsEnabled || fipsVersion == "latest" {
			fipsVersion = ""
		}
		info := versionInfo{
			Version:     version,
			Commit:      commit,
			Date:        date,
			BuiltBy:     builtBy,
			GoVersion:   runtime.Version(),
			FIPSEnabled: fipsEnabled,
			FIPSVersion: fipsVersion,
		}
		if jsonOut {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(info)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "ztactl version %s\n  commit: %s\n  date: %s\n  built by: %s\n  fips: %t", info.Version, info.Commit, info.Date, info.BuiltBy, info.FIPSEnabled)
		if info.FIPSVersion != "" {
			fmt.Fprintf(cmd.OutOrStdout(), " (%s)", info.FIPSVersion)
		}
		fmt.Fprintln(cmd.OutOrStdout())
		return nil
	}
	return cmd
}