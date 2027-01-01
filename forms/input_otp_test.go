package forms

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

func TestInputOTPRender(t *testing.T) {
	t.Parallel()

	t.Run("default renders six numeric slots and the hidden mirror", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(DefaultInputOTPProps()))

		if got := strings.Count(output, `data-tc-otp-slot="`); got != 6 {
			t.Errorf("slot count = %d, want 6", got)
		}

		utils.AssertContains(t, output, `data-tc-otp-value=`)
		utils.AssertContains(t, output, `role="group"`)
		utils.AssertContains(t, output, `aria-label="One-time code"`)
		utils.AssertContains(t, output, `autocomplete="one-time-code"`)
		utils.AssertContains(t, output, `autocomplete="off"`)
		utils.AssertContains(t, output, `inputmode="numeric"`)
		utils.AssertContains(t, output, `pattern="[0-9]"`)
		utils.AssertContains(t, output, `aria-label="Digit 1 of 6"`)
		utils.AssertContains(t, output, `aria-label="Digit 6 of 6"`)
		utils.AssertContains(t, output, `maxlength="1"`)
	})

	t.Run("script singleton is rendered with the guard and rebinder", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{Name: "code", Label: "Code"}))
		utils.AssertContains(t, output, "window.tcInputOTPAttached")
		utils.AssertContains(t, output, "__tcRebindRegister('InputOTP',tcBindOTP)")
		utils.AssertContains(t, output, "e.isComposing")
		utils.AssertContains(t, output, "keyCode===229")
		utils.AssertContains(t, output, "closest('[dir]')")
		utils.AssertNotContains(t, output, `nonce=""`)
	})

	t.Run("explicit nonce lands on the script", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			Nonce: "abc123",
			Name:  "code",
		}))
		utils.AssertContains(t, output, `<script nonce="abc123">`)
	})

	t.Run("propagates base props to the group", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			ID:        "otp-code",
			Class:     "justify-center",
			AriaLabel: "Login code",
			Attrs:     templ.Attributes{"data-x": "1"},
			Name:      "code",
			Label:     "Verification code",
		}))
		utils.AssertContains(t, output, `id="otp-code"`)
		utils.AssertContains(t, output, "justify-center")
		utils.AssertContains(t, output, `aria-label="Login code"`)
		utils.AssertContains(t, output, `data-x="1"`)
		utils.AssertContains(t, output, `<label for="otp-code"`)
	})

	t.Run("error and help wire aria attributes on every slot", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			ID:       "otp-code",
			Name:     "code",
			Length:   4,
			Error:    "Invalid code",
			HelpText: "Six digits from your app.",
		}))

		if got := strings.Count(output, `aria-invalid="true"`); got != 4 {
			t.Errorf("aria-invalid count = %d, want 4", got)
		}

		utils.AssertContains(t, output, `aria-describedby="otp-code-error otp-code-help"`)
		utils.AssertContains(t, output, `id="otp-code-error"`)
		utils.AssertContains(t, output, "Invalid code")
		utils.AssertContains(t, output, `id="otp-code-help"`)
		utils.AssertContains(t, output, "border-red-400")
	})

	t.Run("required and disabled propagate", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			Name:     "code",
			Required: true,
			Disabled: true,
			Length:   3,
		}))

		if got := strings.Count(output, "required"); got < 3 {
			t.Errorf("required occurrences = %d, want >= 3", got)
		}

		if got := strings.Count(output, "disabled"); got < 4 {
			t.Errorf("disabled occurrences = %d, want >= 4 (3 slots + hidden)", got)
		}

		utils.AssertContains(t, output, `aria-required="true"`)
	})

	t.Run("alphanumeric switches keyboard, pattern, and labels", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			Name:         "code",
			Length:       4,
			Alphanumeric: true,
		}))
		utils.AssertContains(t, output, `inputmode="text"`)
		utils.AssertContains(t, output, `pattern="[A-Za-z0-9]"`)
		utils.AssertContains(t, output, `aria-label="Character 1 of 4"`)
		utils.AssertContains(t, output, `data-tc-otp-alpha="true"`)
		utils.AssertNotContains(t, output, `inputmode="numeric"`)
	})

	t.Run("value is distributed and oversized lengths are capped", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			Name:   "code",
			Value:  "123456789",
			Length: 4,
		}))
		utils.AssertContains(t, output, `value="1"`)
		utils.AssertContains(t, output, `value="4"`)
		utils.AssertNotContains(t, output, `value="5"`)

		capped := utils.Render(t, InputOTP(InputOTPProps{Name: "code", Length: 40}))

		if got := strings.Count(capped, `data-tc-otp-slot="`); got != inputOTPMaxLength {
			t.Errorf("capped slot count = %d, want %d", got, inputOTPMaxLength)
		}
	})

	t.Run("group separator appears after each full group but not the last slot", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, InputOTP(InputOTPProps{
			Name:      "code",
			Length:    6,
			GroupSize: 3,
		}))

		if got := strings.Count(output, `aria-hidden="true">–</span>`); got != 1 {
			t.Errorf("separator count = %d, want 1", got)
		}

		two := utils.Render(t, InputOTP(InputOTPProps{Name: "code", Length: 5, GroupSize: 2}))

		if got := strings.Count(two, `aria-hidden="true">–</span>`); got != 2 {
			t.Errorf("two-group separator count = %d, want 2", got)
		}
	})
}

func TestInputOTPHelpers(t *testing.T) {
	t.Parallel()

	lengths := []struct {
		in, want int
	}{
		{0, 6}, {-3, 6}, {4, 4}, {12, 12}, {99, 12},
	}

	for _, tt := range lengths {
		if got := otpLength(tt.in); got != tt.want {
			t.Errorf("otpLength(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}

	values := inputOTPSlotValues("äb", 3)
	if values[0] != "ä" || values[1] != "b" || values[2] != "" {
		t.Errorf("inputOTPSlotValues = %#v, want rune distribution", values)
	}

	if inputOTPSlotID("code", 0) != "code" || inputOTPSlotID("code", 2) != "code-2" {
		t.Errorf("inputOTPSlotID derivation broken: %q %q",
			inputOTPSlotID("code", 0), inputOTPSlotID("code", 2))
	}

	separatorCases := []struct {
		index, length, group int
		want                 bool
	}{
		{2, 6, 3, true}, {5, 6, 3, false}, {1, 5, 2, true}, {0, 4, 0, false}, {0, 4, 4, false},
	}

	for _, tt := range separatorCases {
		if got := inputOTPSeparatorAfter(tt.index, tt.length, tt.group); got != tt.want {
			t.Errorf("inputOTPSeparatorAfter(%d,%d,%d) = %v, want %v",
				tt.index, tt.length, tt.group, got, tt.want)
		}
	}

	if !strings.Contains(inputOTPClass(false), "dark:border-gray-600") {
		t.Error("normal slot class lost its dark border")
	}

	if !strings.Contains(inputOTPClass(true), "focus:ring-red-500") {
		t.Error("error slot class lost its error ring")
	}
}

func TestOTPFormValue(t *testing.T) {
	t.Parallel()

	if got := OTPFormValue(nil, "code"); got != "" {
		t.Errorf("nil request = %q, want empty", got)
	}

	if got := OTPFormValue(&http.Request{}, "code"); got != "" {
		t.Errorf("empty name/request = %q, want empty", got)
	}

	single := httptest.NewRequestWithContext(
		t.Context(), http.MethodPost, "/verify", strings.NewReader("code=123456"),
	)
	single.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if got := OTPFormValue(single, "code"); got != "123456" {
		t.Errorf("single hidden-mirror value = %q, want 123456", got)
	}

	repeated := httptest.NewRequestWithContext(
		t.Context(), http.MethodPost, "/verify",
		strings.NewReader("code=1&code=2&code=3&code=4&code=5&code=6"),
	)
	repeated.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if got := OTPFormValue(repeated, "code"); got != "123456" {
		t.Errorf("no-JS repeated slot values = %q, want 123456", got)
	}

	query := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/verify?code=654321", nil)

	if got := OTPFormValue(query, "code"); got != "654321" {
		t.Errorf("query value = %q, want 654321", got)
	}
}
