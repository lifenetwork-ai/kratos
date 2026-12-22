// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestIdentitySchemaTenant validates against the identity schema that is shipped in the Docker image.
func TestIdentitySchemaTenant(t *testing.T) {
	path, err := filepath.Abs("../stub/identity.schema.json")
	require.NoError(t, err)

	for _, tc := range []struct {
		name, traits, err string
	}{
		{name: "prevana with phone", traits: `{"tenant":"prevana","phone_number":"+84901234567"}`},
		{name: "prevana with email", traits: `{"tenant":"prevana","email":"user@example.com","lang":"vi"}`},
		{name: "life_ai", traits: `{"tenant":"life_ai","email":"user@example.com"}`},
		{name: "genetica", traits: `{"tenant":"genetica","email":"user@example.com"}`},
		{name: "ecommerce", traits: `{"tenant":"ecommerce","email":"user@example.com"}`},
		{name: "prevana without identifier", traits: `{"tenant":"prevana"}`, err: "missing properties"},
		{name: "unknown tenant", traits: `{"tenant":"unknown","phone_number":"+84901234567"}`, err: "#/traits/tenant"},
		{name: "missing tenant", traits: `{"phone_number":"+84901234567"}`, err: "missing properties"},
	} {
		t.Run("case="+tc.name, func(t *testing.T) {
			err := NewValidator().Validate(ctx, "file://"+path, json.RawMessage(`{"traits":`+tc.traits+`}`))
			if tc.err == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.err)
		})
	}
}
