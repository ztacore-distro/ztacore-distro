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
	"fmt"
)

// InstallChart installs a Helm chart with the given values
func InstallChart(chart, release, namespace, valuesFile string) error {
	fmt.Printf("Installing chart %s as release %s in namespace %s with values %s\n",
		chart, release, namespace, valuesFile)
	return nil
}

// TemplateChart renders a Helm chart to YAML
func TemplateChart(chart, release, namespace, valuesFile string) (string, error) {
	return fmt.Sprintf("rendered chart %s for release %s", chart, release), nil
}
