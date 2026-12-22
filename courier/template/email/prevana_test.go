// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package email_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ory/kratos/courier"
	"github.com/ory/kratos/courier/template/email"
	"github.com/ory/kratos/internal"
)

func TestPrevanaCodeEmails(t *testing.T) {
	t.Setenv("TENANT_NAME", "")
	ctx := context.Background()
	_, reg := internal.NewVeryFastRegistryWithoutDB(t)

	const otp = "482916"
	templates := map[string]func(traits, payload map[string]interface{}) courier.EmailTemplate{
		"login": func(traits, payload map[string]interface{}) courier.EmailTemplate {
			return email.NewLoginCodeValid(reg, &email.LoginCodeValidModel{
				LoginCode: otp, ExpiresInMinutes: 5, TransientPayload: payload,
				Identity: map[string]interface{}{"traits": traits},
			})
		},
		"registration": func(traits, payload map[string]interface{}) courier.EmailTemplate {
			return email.NewRegistrationCodeValid(reg, &email.RegistrationCodeValidModel{
				RegistrationCode: otp, ExpiresInMinutes: 5, TransientPayload: payload,
				Traits: traits,
			})
		},
		"verification": func(traits, payload map[string]interface{}) courier.EmailTemplate {
			return email.NewVerificationCodeValid(reg, &email.VerificationCodeValidModel{
				VerificationCode: otp, ExpiresInMinutes: 5, TransientPayload: payload,
				Identity: map[string]interface{}{"traits": traits},
			})
		},
	}

	render := func(t *testing.T, tpl courier.EmailTemplate) (subject, html, plain string) {
		t.Helper()
		subject, err := tpl.EmailSubject(ctx)
		require.NoError(t, err)
		html, err = tpl.EmailBody(ctx)
		require.NoError(t, err)
		plain, err = tpl.EmailBodyPlaintext(ctx)
		require.NoError(t, err)

		for _, body := range []string{html, plain} {
			assert.Contains(t, body, otp)
			assert.Contains(t, body, "Prevana")
		}
		for _, foreign := range []string{"life ai", "life unity", "genetica", "lifenetwork"} {
			assert.NotContains(t, strings.ToLower(subject+html+plain), foreign)
		}
		return subject, html, plain
	}

	const enValidity, viValidity = "Your OTP will be valid for 5 minutes.", "Mã OTP của bạn sẽ có hiệu lực trong 5 phút."

	for _, tc := range []struct {
		lang, validity string
		subjects       map[string]string
	}{
		{lang: "en", validity: enValidity, subjects: map[string]string{
			"login": "OTP for Prevana login", "registration": "OTP for Prevana registration", "verification": "OTP for Prevana verification",
		}},
		{lang: "vi", validity: viValidity, subjects: map[string]string{
			"login": "Mã OTP đăng nhập Prevana", "registration": "Mã OTP đăng ký Prevana", "verification": "Mã OTP xác thực Prevana",
		}},
		{lang: "ko", validity: enValidity, subjects: map[string]string{ // no such directory, falls back to en
			"login": "OTP for Prevana login", "registration": "OTP for Prevana registration", "verification": "OTP for Prevana verification",
		}},
	} {
		for kind, newTemplate := range templates {
			t.Run("lang="+tc.lang+"/type="+kind, func(t *testing.T) {
				traits := map[string]interface{}{"tenant": "prevana", "lang": tc.lang}

				subject, _, plain := render(t, newTemplate(traits, nil))
				assert.Equal(t, tc.subjects[kind], subject)
				assert.Contains(t, plain, tc.validity)

				if kind == "login" {
					return
				}

				payload := map[string]interface{}{
					"render_as_verification": true,
					"subject":                "Reset your PIN",
					"profile_name":           "Alex",
					"action_description":     "reset your PIN",
				}
				subject, html, plain := render(t, newTemplate(traits, payload))
				assert.Equal(t, "Reset your PIN", subject)
				for _, body := range []string{html, plain} {
					assert.Contains(t, body, "Alex,")
					assert.Contains(t, body, "reset your PIN.")
				}

				subject, _, _ = render(t, newTemplate(traits, map[string]interface{}{"render_as_verification": true}))
				assert.Equal(t, tc.subjects["verification"], subject)
			})
		}
	}
}
