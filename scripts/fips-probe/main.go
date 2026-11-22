// Verify that a binary built with GOFIPS140 actually linked the Go
// Cryptographic Module and booted in FIPS 140-3 mode.
package main

import (
	"crypto/fips140"
	"fmt"
)

func main() {
	fmt.Printf("enabled=%t version=%s\n", fips140.Enabled(), fips140.Version())
}
