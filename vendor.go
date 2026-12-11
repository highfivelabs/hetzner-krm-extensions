// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"net/http"

	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Vendor is how the manager reaches the Hetzner Cloud API: one host, with a
// project's API token as a bearer token.
var Vendor = &rest.Vendor{
	Name:           "hetzner",
	DefaultBaseURL: "https://api.hetzner.cloud/v1",
	// AllowedHosts: under the "public" endpoint policy (--endpoints),
	// only the API's host.
	AllowedHosts: []string{"api.hetzner.cloud"},
	// Hetzner allows a project 3,600 requests an hour, refilled at one a
	// second (its API reference, "Rate Limiting"): 0.9 a second leaves
	// room for other callers. --api-qps names another.
	RateLimit:      rest.RateLimit{QPS: 0.9, Burst: 20},
	CredentialKeys: []string{"token"},
	Authorize:      func(r *http.Request, c map[string]string) { r.Header.Set("Authorization", "Bearer "+c["token"]) },
}
