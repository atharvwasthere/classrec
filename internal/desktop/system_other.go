//go:build !windows

package desktop

import "time"

// OnBattery is unknown outside Windows.
func OnBattery() bool { return false }

// KeepAwake does nothing outside Windows.
func KeepAwake(bool) bool { return false }

// FreeBytes is unknown outside Windows.
func FreeBytes(string) (uint64, error) { return 0, nil }

// SingleInstance does nothing outside Windows.
func SingleInstance(string, time.Duration) error { return nil }

// HideConsole does nothing outside Windows.
func HideConsole() {}

// Usage is what classrec's own process holds; only Windows says.
type Usage struct {
	PrivateMB, Handles, GDIObjects, UserObjects int
}

// OwnUsage is unknown outside Windows.
func OwnUsage() Usage { return Usage{} }
