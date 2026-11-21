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


package spire

import (
	"fmt"
)

// RegisterWorkload registers a SPIFFE workload identity
func RegisterWorkload(spiffeID, trustDomain string) error {
	fmt.Printf("Registering workload %s in trust domain %s\n", spiffeID, trustDomain)
	return nil
}

// GetTrustBundle retrieves the SPIFFE trust bundle
func GetTrustBundle(trustDomain string) (string, error) {
	return fmt.Sprintf("trust bundle for %s", trustDomain), nil
}
