// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package sms_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ory/kratos/courier"
	"github.com/ory/kratos/courier/template/sms"
	"github.com/ory/kratos/identity"
	"github.com/ory/kratos/internal"
	"github.com/ory/kratos/x"
)

func TestPrevanaSMSBody(t *testing.T) {
	// The tenant has to come from the traits, not from the environment.
	t.Setenv("TENANT_NAME", "")
	ctx := context.Background()
	_, reg := internal.NewVeryFastRegistryWithoutDB(t)

	const (
		phone = "+84901234567"
		otp   = "482916"
	)

	// Build the models like selfservice/strategy/code.Sender does: login and verification pass the
	// whole identity, registration passes only the traits because no identity exists yet.
	id := &identity.Identity{Traits: identity.Traits(`{"tenant":"prevana","phone_number":"` + phone + `"}`)}
	identityModel, err := x.StructToMap(id)
	require.NoError(t, err)
	traitsModel, err := x.StructToMap(id.Traits)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		tpl      courier.SMSTemplate
		expected string
	}{
		{
			name:     "login",
			tpl:      sms.NewLoginCodeValid(reg, &sms.LoginCodeValidModel{To: phone, LoginCode: otp, Identity: identityModel, ExpiresInMinutes: 5}),
			expected: "[Prevana] Your login code is: " + otp + "\n",
		},
		{
			name:     "registration",
			tpl:      sms.NewRegistrationCodeValid(reg, &sms.RegistrationCodeValidModel{To: phone, RegistrationCode: otp, Identity: traitsModel, ExpiresInMinutes: 5}),
			expected: "[Prevana] Your registration code is: " + otp + "\n",
		},
		{
			name:     "verification",
			tpl:      sms.NewVerificationCodeValid(reg, &sms.VerificationCodeValidModel{To: phone, VerificationCode: otp, Identity: identityModel, ExpiresInMinutes: 5}),
			expected: "[Prevana] Your verification code is: " + otp + "\n",
		},
	} {
		t.Run("type="+tc.name, func(t *testing.T) {
			body, err := tc.tpl.SMSBody(ctx)
			require.NoError(t, err)
			assert.Regexp(t, `^\[Prevana\] `, body)
			assert.Contains(t, body, tc.expected)

			// The courier worker rebuilds the template from the queued message.
			data, err := json.Marshal(tc.tpl)
			require.NoError(t, err)
			queued, err := courier.NewSMSTemplateFromMessage(reg, courier.Message{TemplateType: tc.tpl.TemplateType(), TemplateData: data})
			require.NoError(t, err)
			queuedBody, err := queued.SMSBody(ctx)
			require.NoError(t, err)
			assert.Equal(t, body, queuedBody)
		})
	}
}
