package fipsstatus

import "crypto/fips140"

// Fields returns stable log key/value pairs for FIPS runtime status.
func Fields() []any {
	enabled := fips140.Enabled()
	version := fips140.Version()
	if !enabled || version == "latest" {
		version = ""
	}
	return []any{"fips.enabled", enabled, "fips.version", version}
}
