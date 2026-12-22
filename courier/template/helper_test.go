// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetNormalizedTenantFromTraits(t *testing.T) {
	// The display names are parsed by the SMS webhook consumer, changing one breaks OTP delivery.
	for raw, expected := range map[string]string{
		"life_ai":   "LIFE AI",
		"lifeai":    "LIFE AI",
		"life ai":   "LIFE AI",
		"genetica":  "GENETICA",
		"ecommerce": "Life AI VN",
		"prevana":   "Prevana",
		"PREVANA":   "Prevana",
		"other":     "other",
	} {
		t.Run("tenant="+raw, func(t *testing.T) {
			t.Setenv("TENANT_NAME", "from-env")
			tenant := map[string]interface{}{"tenant": raw}

			assert.Equal(t, expected, GetNormalizedTenantFromTraits(tenant, nil))
			assert.Equal(t, expected, GetNormalizedTenantFromTraits(nil, tenant))

			t.Setenv("TENANT_NAME", raw)
			assert.Equal(t, expected, GetNormalizedTenantFromTraits(nil, nil))
		})
	}
}
