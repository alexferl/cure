package app

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CopyToClipboard copies user-visible text such as a device code or an error
// message. The Wails clipboard is used instead of navigator.clipboard because
// the webview may deny browser clipboard permissions.
func (a *App) CopyToClipboard(text string) error {
	if text == "" {
		return nil
	}
	if len(text) > 1<<20 {
		return fmt.Errorf("text is too large to copy")
	}
	app := application.Get()
	if app == nil || app.Clipboard == nil || !app.Clipboard.SetText(text) {
		return fmt.Errorf("the clipboard is not available")
	}
	return nil
}
