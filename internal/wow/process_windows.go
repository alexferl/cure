//go:build windows

package wow

import (
	"os/exec"
	"syscall"
)

// hideWindow stops Windows from opening a console window for the child. Cure
// is a GUI process, but tasklist is a console program, and without this the
// five-second game check would flash a black terminal over the app each time.
const hideWindow = 0x08000000 // CREATE_NO_WINDOW

func init() {
	command = func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(name, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: hideWindow}
		return cmd
	}
}
