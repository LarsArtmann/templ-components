package forms

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

func TestGoldenSweepInputOTP(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{
			Name: "input_otp_default",
			HTML: utils.Render(t, InputOTP(InputOTPProps{
				BaseProps: utils.BaseProps{ID: "otp-code", Nonce: "n"},
				Name:      "code",
			})),
		},
		{
			Name: "input_otp_filled_error",
			HTML: utils.Render(t, InputOTP(InputOTPProps{
				BaseProps: utils.BaseProps{ID: "otp-code"},
				Name:      "code",
				Value:     "123",
				Label:     "Verification code",
				Required:  true,
				Error:     "Enter all six digits.",
				HelpText:  "The code from your authenticator app.",
			})),
		},
		{
			Name: "input_otp_grouped_alphanumeric",
			HTML: utils.Render(t, InputOTP(InputOTPProps{
				BaseProps:    utils.BaseProps{ID: "otp-recovery"},
				Name:         "recovery",
				Length:       6,
				GroupSize:    3,
				Alphanumeric: true,
				Label:        "Recovery code",
			})),
		},
		{
			Name: "input_otp_disabled_stacked",
			HTML: utils.Render(t, InputOTP(InputOTPProps{
				BaseProps: utils.BaseProps{
					ID:    "otp-disabled",
					Class: "justify-center",
					Attrs: templ.Attributes{"data-test": "otp"},
				},
				Name:     "code",
				Length:   4,
				Disabled: true,
				Stacked:  true,
			})),
		},
	})
}
