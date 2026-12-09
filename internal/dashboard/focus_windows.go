package dashboard

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getWindowThread     = user32.NewProc("GetWindowThreadProcessId")
	getWindowClass      = user32.NewProc("GetClassNameW")
	getWindowTitle      = user32.NewProc("GetWindowTextW")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	getConsoleWindow    = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")
)

func captureTerminalFocus() func() {
	window, _, _ := getForegroundWindow.Call()
	if window == 0 {
		return nil
	}
	console, _, _ := getConsoleWindow.Call()
	// Under ConPTY the console HWND is hidden. Recognize the Windows Terminal
	// window only while its active tab exposes the title set by this dashboard.
	isTerminal := func() bool {
		return windowLabel(getWindowClass, window) == "CASCADIA_HOSTING_WINDOW_CLASS" &&
			windowLabel(getWindowTitle, window) == dashboardTitle
	}
	if window != console && !isTerminal() {
		return nil
	}
	thread, _, _ := getWindowThread.Call(window, 0)
	return func() {
		current, _, _ := getForegroundWindow.Call()
		owner, _, _ := getWindowThread.Call(window, 0)
		if current != window && thread != 0 && owner == thread && (window == console || isTerminal()) {
			// Request activation once and let Windows enforce its foreground policy.
			_, _, _ = setForegroundWindow.Call(window)
		}
	}
}

func windowLabel(proc *windows.LazyProc, window uintptr) string {
	var buffer [256]uint16
	n, _, _ := proc.Call(window, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return windows.UTF16ToString(buffer[:n])
}
