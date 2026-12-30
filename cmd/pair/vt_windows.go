//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// enableVirtualTerminalProcessing is the Windows console mode flag that turns
// on ANSI escape sequence (VT) processing. It is supported by the Windows 10+
// console host and by Windows Terminal.
const enableVirtualTerminalProcessing = 0x0004

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

// enableConsoleVT enables ANSI escape sequence processing on the standard
// output console so that the QR code renders correctly in cmd.exe and other
// legacy Windows consoles. It is a no-op when stdout is not a console (e.g.
// it is redirected to a file) or when the OS does not support VT mode.
func enableConsoleVT() {
	var mode uintptr
	r1, _, _ := procGetConsoleMode.Call(uintptr(syscall.Stdout), uintptr(unsafe.Pointer(&mode)))
	if r1 == 0 {
		// Not a console or the call failed - nothing to enable.
		return
	}
	_, _, _ = procSetConsoleMode.Call(uintptr(syscall.Stdout), mode|enableVirtualTerminalProcessing)
}
