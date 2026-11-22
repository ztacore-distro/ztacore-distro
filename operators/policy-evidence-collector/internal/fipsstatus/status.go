package fipsstatus

import "crypto/fips140"

// Fields returns stable log key/value pairs for FIPS runtime status.
func Fields() []any {
	return []any{"fips.enabled", fips140.Enabled(), "fips.version", fips140.Version()}
}
