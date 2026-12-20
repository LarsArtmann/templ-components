package visualtest

import (
	"context"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// shiftKeyEvent is one event of the Shift key, a key down or a key up, sent
// through DevTools to whatever has the focus.
func shiftKeyEvent(typ input.DispatchKeyEventType) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, input.DispatchKeyEvent, input.DispatchKeyEventParams{
			Type:                  typ,
			Key:                   "Shift",
			Code:                  "ShiftLeft",
			WindowsVirtualKeyCode: 16,
			NativeVirtualKeyCode:  16,
		})

		return err
	})
}
