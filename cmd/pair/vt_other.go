//go:build !windows

package main

// enableConsoleVT is a no-op on non-Windows platforms: POSIX terminals render
// ANSI escape sequences (and therefore the QR code) out of the box.
func enableConsoleVT() {}
