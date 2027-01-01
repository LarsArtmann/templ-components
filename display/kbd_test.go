package display

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

func TestKbdRender(t *testing.T) {
	t.Parallel()

	t.Run("renders the key label in a kbd element", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, Kbd(DefaultKbdProps()))
		utils.AssertContains(t, output, "<kbd")
		utils.AssertContains(t, output, "font-mono")
		utils.AssertContains(t, output, "dark:bg-gray-900")
		utils.AssertNotContains(t, output, `role="img"`)
	})

	t.Run("renders key text and propagates base props", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, Kbd(KbdProps{
			ID:        "kbd-k",
			Class:     "text-base",
			AriaLabel: "Command K",
			Attrs:     templ.Attributes{"data-shortcut": "palette"},
			Key:       "K",
		}))
		utils.AssertContains(t, output, `id="kbd-k"`)
		utils.AssertContains(t, output, "text-base")
		utils.AssertContains(t, output, `role="img"`)
		utils.AssertContains(t, output, `aria-label="Command K"`)
		utils.AssertContains(t, output, `data-shortcut="palette"`)
		utils.AssertContains(t, output, ">K</kbd>")
	})
}

func TestKbdGroupRender(t *testing.T) {
	t.Parallel()

	t.Run("renders one key cap per key", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, KbdGroup(KbdGroupProps{Keys: []string{"⌘", "K"}}))
		utils.AssertContains(t, output, "⌘")
		utils.AssertContains(t, output, ">K</kbd>")
		utils.AssertContains(t, output, "gap-1")
	})

	t.Run("empty key list renders the group wrapper only", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, KbdGroup(DefaultKbdGroupProps()))
		utils.AssertContains(t, output, "<span")
		utils.AssertNotContains(t, output, "<kbd")
	})

	t.Run("propagates base props", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, KbdGroup(KbdGroupProps{
			ID:        "shortcut",
			Class:     "ms-2",
			AriaLabel: "Command K",
			Attrs:     templ.Attributes{"data-hint": "1"},
			Keys:      []string{"Ctrl", "K"},
		}))
		utils.AssertContains(t, output, `id="shortcut"`)
		utils.AssertContains(t, output, "ms-2")
		utils.AssertContains(t, output, `aria-label="Command K"`)
		utils.AssertContains(t, output, `data-hint="1"`)
	})
}
