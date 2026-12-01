package desktop

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemPowerStatus    = kernel32.NewProc("GetSystemPowerStatus")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	procGetProcessHandleCount   = kernel32.NewProc("GetProcessHandleCount")
	procGetProcessMemoryInfo    = kernel32.NewProc("K32GetProcessMemoryInfo")
	procGetGuiResources         = user32.NewProc("GetGuiResources")
)

// OnBattery reports whether the laptop is running on battery; false if Windows will not say.
func OnBattery() bool {
	var status struct {
		ACLineStatus, BatteryFlag, BatteryLifePercent, SystemStatusFlag byte
		BatteryLifeTime, BatteryFullLifeTime                            uint32
	}
	ok, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	const offline = 0
	return ok != 0 && status.ACLineStatus == offline
}

// KeepAwake stops Windows sleeping or turning the screen off while on is true, which a class
// recording needs; it reports whether Windows accepted. Call it from one long-lived goroutine.
func KeepAwake(on bool) bool {
	const continuous, systemRequired, displayRequired = 0x80000000, 0x00000001, 0x00000002
	flags := uintptr(continuous)
	if on {
		flags |= systemRequired | displayRequired
	}
	previous, _, _ := procSetThreadExecutionState.Call(flags)
	return previous != 0
}

// FreeBytes is the space left on the drive holding path.
func FreeBytes(path string) (uint64, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	var free uint64
	err = windows.GetDiskFreeSpaceEx(p, &free, nil, nil)
	return free, err
}

// SingleInstance claims name for this process, so a second agent exits instead of fighting the
// first over OBS. It waits up to wait for an agent that is exiting, as after a self-update. The
// claim lasts until the process ends.
func SingleInstance(name string, wait time.Duration) error {
	n, err := windows.UTF16PtrFromString(`Local\` + name)
	if err != nil {
		return err
	}
	for deadline := time.Now().Add(wait); ; time.Sleep(time.Second) {
		handle, err := windows.CreateMutex(nil, false, n)
		if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return err
		}
		windows.CloseHandle(handle)
		if time.Now().After(deadline) {
			return errors.New("another classrec agent is already running")
		}
	}
}

// HideConsole detaches from the console window, so an agent started at logon runs out of sight.
func HideConsole() { kernel32.NewProc("FreeConsole").Call() }

// Usage is what classrec's own process holds: a count that keeps climbing is a leak building up
// to a crash.
type Usage struct {
	PrivateMB, Handles, GDIObjects, UserObjects int
}

// OwnUsage reads Usage for this process; a count Windows will not give is 0.
func OwnUsage() Usage {
	process := uintptr(windows.CurrentProcess())
	var handles uint32
	procGetProcessHandleCount.Call(process, uintptr(unsafe.Pointer(&handles)))
	const gdiObjects, userObjects = 0, 1
	gdi, _, _ := procGetGuiResources.Call(process, gdiObjects)
	user, _, _ := procGetGuiResources.Call(process, userObjects)
	var memory struct { // PROCESS_MEMORY_COUNTERS
		Size, PageFaults                                 uint32
		PeakWorkingSet, WorkingSet                       uintptr
		PeakPagedPool, PagedPool, PeakNonPaged, NonPaged uintptr
		Private, PeakPrivate                             uintptr
	}
	memory.Size = uint32(unsafe.Sizeof(memory))
	procGetProcessMemoryInfo.Call(process, uintptr(unsafe.Pointer(&memory)), uintptr(memory.Size))
	return Usage{PrivateMB: int(memory.Private >> 20), Handles: int(handles), GDIObjects: int(gdi), UserObjects: int(user)}
}
