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
