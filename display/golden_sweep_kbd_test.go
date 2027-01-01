package display

import (
	"testing"

	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

func TestGoldenSweepKbd(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "kbd_default", HTML: utils.Render(t, Kbd(KbdProps{Key: "K"}))},
		{
			Name: "kbd_enter",
			HTML: utils.Render(t, Kbd(KbdProps{
				BaseProps: utils.BaseProps{ID: "kbd-enter", AriaLabel: "Enter"},
				Key:       "Enter",
			})),
		},
		{
			Name: "kbd_group",
			HTML: utils.Render(t, KbdGroup(KbdGroupProps{Keys: []string{"⌘", "K"}})),
		},
		{
			Name: "kbd_group_class",
			HTML: utils.Render(t, KbdGroup(KbdGroupProps{
				BaseProps: utils.BaseProps{Class: "ms-2"},
				Keys:      []string{"Ctrl", "Shift", "P"},
			})),
		},
	})
}
