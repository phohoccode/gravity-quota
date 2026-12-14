//go:build windows

package tray

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
	"gravityquota/internal/profiles"
)

const (
	wmApp           = 0x8000
	wmTrayIcon      = wmApp + 1
	wmTrayUpdate    = wmApp + 2
	wmTrayReload    = wmApp + 3
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmCommand       = 0x0111
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmContextMenu   = 0x007B

	nimAdd     = 0x00000000
	nimModify  = 0x00000001
	nimDelete  = 0x00000002
	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfChecked   = 0x00000008
	mfPopup     = 0x00000010
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100

	menuOpenDashboard = 1001
	menuRefreshAll    = 1002
	menuToggleMute    = 1003
	menuTestAlert     = 1004
	menuQuit          = 1005
	menuFocusAll      = 2000
	menuFocusBase     = 2001

	trayIconID            = 1
	createNewConsole      = 0x00000010
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
	trayClassName         = "GravityQuotaTrayWindow"
)

var (
	shell32                    = syscall.NewLazyDLL("shell32.dll")
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procUnregisterClassW       = user32.NewProc("UnregisterClassW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winPoint struct{ X, Y int32 }

type winMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

func trayWindowTitle(root string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(root))))
	return trayClassName + "-" + hex.EncodeToString(sum[:8])
}

// NotifyReload signals a running gq tray process for the same data directory to immediately
// reload settings/focus and update its icon and tooltip.
func NotifyReload(root string) bool {
	classPtr, err := syscall.UTF16PtrFromString(trayClassName)
	if err != nil {
		return false
	}
	titlePtr, err := syscall.UTF16PtrFromString(trayWindowTitle(root))
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(classPtr)), uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return false
	}
	_, _, _ = procPostMessageW.Call(hwnd, wmTrayReload, 0, 0)
	return true
}

// LaunchDetached starts gq tray in the background without a console window and returns immediately.
func LaunchDetached(opts Options) error {
	exe := opts.Executable
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return err
		}
	}
	args := []string{"tray"}
	if opts.Root != "" {
		args = append(args, "--data-dir", opts.Root)
	}
	if opts.Binary != "" {
		args = append(args, "--agy", opts.Binary)
	}
	if opts.Account != "" {
		args = append(args, "--account", opts.Account)
	}
	if opts.Timeout > 0 {
		args = append(args, "--timeout", opts.Timeout.String())
	}
	if opts.TTL > 0 {
		args = append(args, "--cache-ttl", opts.TTL.String())
	}
	if opts.Workers > 0 {
		args = append(args, "--concurrency", fmt.Sprintf("%d", opts.Workers))
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow | createNewProcessGroup,
	}
	return cmd.Start()
}

type controller struct {
	ctx            context.Context
	cancel         context.CancelFunc
	opts           Options
	store          profiles.Store
	notifier       alerts.Notifier
	refreshCh      chan bool
	reloadCh       chan struct{}
	hwnd           uintptr
	taskbarCreated uint32

	mu       sync.Mutex
	level    StatusLevel
	tooltip  string
	muted    bool
	focus    string
	accounts []string
	hIcon    uintptr
	iconLvl  StatusLevel
	iconInit bool
}

var (
	activeMu         sync.Mutex
	activeController *controller
)

// Run runs the Windows System Tray icon and background quota monitor until ctx is canceled or Quit is selected.
func Run(ctx context.Context, opts Options) error {
	store, err := profiles.Open(opts.Root)
	if err != nil {
		return err
	}
	unlockTray, err := store.LockTray(ctx)
	if err != nil {
		return err
	}
	defer unlockTray()

	if opts.Account != "" {
		saveCtx, cancelSave := context.WithTimeout(ctx, 10*time.Second)
		if settings, loadErr := store.LoadDashboardSettings(saveCtx); loadErr == nil {
			settings.TrayFocus = opts.Account
			_ = store.SaveDashboardSettings(saveCtx, settings)
		}
		cancelSave()
	}

	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.Workers <= 0 {
		opts.Workers = 2
	}
	notifier := opts.Notifier
	if notifier == nil {
		notifier = alerts.NotifierFunc(alerts.SendToast)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	ctrl := &controller{
		ctx:       runCtx,
		cancel:    cancel,
		opts:      opts,
		store:     store,
		notifier:  notifier,
		refreshCh: make(chan bool, 1),
		reloadCh:  make(chan struct{}, 1),
		level:     StatusUnknown,
		tooltip:   "GravityQuota · Starting…",
		focus:     opts.Account,
	}

	activeMu.Lock()
	activeController = ctrl
	activeMu.Unlock()
	defer func() {
		activeMu.Lock()
		if activeController == ctrl {
			activeController = nil
		}
		activeMu.Unlock()
	}()

	errCh := make(chan error, 1)
	go func() {
		errCh <- ctrl.runWin32Loop()
	}()

	go ctrl.monitorLoop()

	go func() {
		<-runCtx.Done()
		ctrl.mu.Lock()
		hwnd := ctrl.hwnd
		ctrl.mu.Unlock()
		if hwnd != 0 {
			_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
	}()

	err = <-errCh
	cancel()
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (c *controller) runWin32Loop() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, err := syscall.UTF16PtrFromString(trayClassName)
	if err != nil {
		return err
	}
	winTitle, err := syscall.UTF16PtrFromString(trayWindowTitle(c.store.Root))
	if err != nil {
		return err
	}
	taskbarMsgName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	tbMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarMsgName)))
	c.taskbarCreated = uint32(tbMsg)

	wndProc := syscall.NewCallback(trayWndProc)
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   wndProc,
		HInstance:     hInst,
		LpszClassName: className,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW failed: %w", regErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(className)), hInst)

	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(winTitle)),
		0, 0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %w", createErr)
	}

	c.mu.Lock()
	c.hwnd = hwnd
	c.mu.Unlock()

	if err := c.syncIcon(nimAdd); err != nil {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return err
	}
	defer func() {
		c.removeIcon()
		c.mu.Lock()
		if c.hIcon != 0 {
			DestroyIcon(c.hIcon)
			c.hIcon = 0
		}
		c.hwnd = 0
		c.mu.Unlock()
	}()

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func (c *controller) syncIcon(action uint32) error {
	c.mu.Lock()
	hwnd := c.hwnd
	level := c.level
	tooltip := c.tooltip
	oldIcon := c.hIcon
	needNewIcon := !c.iconInit || c.iconLvl != level || oldIcon == 0
	c.mu.Unlock()

	if hwnd == 0 {
		return nil
	}

	hIcon := oldIcon
	if needNewIcon {
		created, err := CreateStatusIcon(level)
		if err != nil {
			return err
		}
		hIcon = created
	}

	nid := notifyIconData{
		CbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:             hwnd,
		UID:              trayIconID,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayIcon,
		HIcon:            hIcon,
	}
	tipUTF16, _ := syscall.UTF16FromString(tooltip)
	copy(nid.SzTip[:len(nid.SzTip)-1], tipUTF16)

	ok, _, err := procShellNotifyIconW.Call(uintptr(action), uintptr(unsafe.Pointer(&nid)))
	if ok == 0 {
		if needNewIcon && hIcon != 0 {
			DestroyIcon(hIcon)
		}
		return fmt.Errorf("Shell_NotifyIconW failed: %w", err)
	}

	if needNewIcon {
		c.mu.Lock()
		prev := c.hIcon
		c.hIcon = hIcon
		c.iconLvl = level
		c.iconInit = true
		c.mu.Unlock()
		if prev != 0 && prev != hIcon {
			DestroyIcon(prev)
		}
	}
	return nil
}

func (c *controller) removeIcon() {
	c.mu.Lock()
	hwnd := c.hwnd
	c.mu.Unlock()
	if hwnd == 0 {
		return
	}
	nid := notifyIconData{
		CbSize: uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:   hwnd,
		UID:    trayIconID,
	}
	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func (c *controller) updateVisual(level StatusLevel, tooltip string, muted bool, focus string, accounts []string) {
	c.mu.Lock()
	c.level = level
	c.tooltip = tooltip
	c.muted = muted
	c.focus = focus
	c.accounts = slices.Clone(accounts)
	hwnd := c.hwnd
	c.mu.Unlock()
	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmTrayUpdate, 0, 0)
	}
}

func (c *controller) showContextMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	c.mu.Lock()
	muted := c.muted
	focus := c.focus
	accounts := slices.Clone(c.accounts)
	c.mu.Unlock()

	appendItem := func(target uintptr, flags uintptr, id uintptr, label string) {
		if label == "" {
			_, _, _ = procAppendMenuW.Call(target, flags, id, 0)
			return
		}
		ptr, _ := syscall.UTF16PtrFromString(label)
		_, _, _ = procAppendMenuW.Call(target, flags, id, uintptr(unsafe.Pointer(ptr)))
	}

	appendItem(menu, mfString, menuOpenDashboard, "Open Dashboard")
	appendItem(menu, mfString, menuRefreshAll, "Refresh All Now")

	focusMenu, _, _ := procCreatePopupMenu.Call()
	if focusMenu != 0 {
		allFlags := uintptr(mfString)
		if focus == "" {
			allFlags |= mfChecked
		}
		appendItem(focusMenu, allFlags, menuFocusAll, "All accounts")
		if len(accounts) > 0 {
			appendItem(focusMenu, mfSeparator, 0, "")
			for i, name := range accounts {
				flags := uintptr(mfString)
				if strings.EqualFold(focus, name) {
					flags |= mfChecked
				}
				appendItem(focusMenu, flags, uintptr(menuFocusBase+i), name)
			}
		}
		focusLabel := "Focus account (All)"
		if focus != "" {
			focusLabel = "Focus account (" + focus + ")"
		}
		appendItem(menu, mfString|mfPopup, focusMenu, focusLabel)
	}

	if muted {
		appendItem(menu, mfString, menuToggleMute, "Unmute Alerts")
	} else {
		appendItem(menu, mfString, menuToggleMute, "Mute Alerts (1h)")
	}
	appendItem(menu, mfString, menuTestAlert, "Send Test Alert")
	appendItem(menu, mfSeparator, 0, "")
	appendItem(menu, mfString, menuQuit, "Quit GravityQuota Tray")

	var pt winPoint
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmBottomAlign|tpmReturnCmd,
		uintptr(pt.X), uintptr(pt.Y),
		0, hwnd, 0,
	)
	if cmd != 0 {
		c.handleCommand(uint32(cmd), accounts)
	}
}

func (c *controller) handleCommand(cmd uint32, menuAccounts []string) {
	switch {
	case cmd == menuOpenDashboard:
		go c.openDashboard()
	case cmd == menuRefreshAll:
		select {
		case c.refreshCh <- true:
		default:
		}
	case cmd == menuFocusAll:
		go c.setFocus("")
	case cmd >= menuFocusBase && int(cmd-menuFocusBase) < len(menuAccounts):
		selected := menuAccounts[int(cmd-menuFocusBase)]
		go c.setFocus(selected)
	case cmd == menuToggleMute:
		go c.toggleMute()
	case cmd == menuTestAlert:
		go func() {
			_ = c.notifier.Notify(c.ctx, "GravityQuota · Test notification", "Desktop alerts are working on this device.")
		}()
	case cmd == menuQuit:
		c.cancel()
	}
}

func (c *controller) setFocus(account string) {
	ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
	defer cancel()
	settings, err := c.store.LoadDashboardSettings(ctx)
	if err != nil {
		return
	}
	settings.TrayFocus = account
	if err := c.store.SaveDashboardSettings(ctx, settings); err != nil {
		return
	}
	c.runCycle(false, true)
}

func (c *controller) openDashboard() {
	exe := c.opts.Executable
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return
		}
	}
	args := []string{}
	if c.opts.Root != "" {
		args = append(args, "--data-dir", c.opts.Root)
	}
	if c.opts.Binary != "" {
		args = append(args, "--agy", c.opts.Binary)
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewConsole,
	}
	_ = cmd.Start()
}

func (c *controller) toggleMute() {
	ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
	defer cancel()
	settings, err := c.store.LoadDashboardSettings(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	if settings.Alerts.IsMuted(now) {
		settings.Alerts.MutedUntil = time.Time{}
	} else {
		settings.Alerts.MutedUntil = now.Add(time.Hour).UTC()
	}
	if err := c.store.SaveDashboardSettings(ctx, settings); err != nil {
		return
	}
	c.runCycle(false, true)
}

func (c *controller) monitorLoop() {
	// Initial cached pass to display immediate status and establish alert baseline.
	c.runCycle(false, true)

	// Initial live refresh unless user explicitly chose manual mode or SkipInitial.
	if settings, err := c.loadSettings(); err == nil {
		if settings.Mode != "manual" && !settings.SkipInitial {
			c.runCycle(false, false)
		}
	}

	for {
		interval := c.nextInterval()
		timer := time.NewTimer(interval)
		select {
		case <-c.ctx.Done():
			timer.Stop()
			return
		case <-c.reloadCh:
			timer.Stop()
			c.runCycle(false, true)
		case force := <-c.refreshCh:
			timer.Stop()
			c.runCycle(force, false)
		case <-timer.C:
			if settings, err := c.loadSettings(); err == nil && settings.Mode == "manual" {
				// Still refresh cached status & mute/focus state in case settings changed.
				c.runCycle(false, true)
			} else {
				c.runCycle(false, false)
			}
		}
	}
}

func (c *controller) loadSettings() (profiles.DashboardSettings, error) {
	ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
	defer cancel()
	return c.store.LoadDashboardSettings(ctx)
}

func (c *controller) nextInterval() time.Duration {
	settings, err := c.loadSettings()
	if err != nil {
		return 2 * time.Minute
	}
	switch settings.Mode {
	case "fixed":
		if settings.Interval >= 15*time.Second {
			return settings.Interval
		}
		return profiles.DefaultRefreshInterval
	case "manual":
		return 30 * time.Second
	default: // adaptive background cadence
		return 2 * time.Minute
	}
}

func (c *controller) runCycle(force, cachedOnly bool) {
	ctx, cancel := context.WithTimeout(c.ctx, max(c.opts.Timeout*2, time.Minute))
	defer cancel()

	settings, err := c.store.LoadDashboardSettings(ctx)
	if err != nil {
		c.updateVisual(StatusUnknown, "GravityQuota · Could not read settings", false, "", nil)
		return
	}
	names, err := c.store.List(ctx)
	if err != nil {
		c.updateVisual(StatusUnknown, "GravityQuota · Could not list profiles", settings.Alerts.IsMuted(time.Now()), settings.TrayFocus, nil)
		return
	}
	slices.Sort(names)

	focus := settings.TrayFocus
	if focus != "" && !slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, focus) }) {
		focus = ""
	}

	if len(names) == 0 {
		level, tip := ComputeStatus(nil, settings.Alerts, "", time.Now())
		c.updateVisual(level, tip, settings.Alerts.IsMuted(time.Now()), "", nil)
		return
	}

	var results []profiles.Result
	if cachedOnly {
		svc := profiles.Service{Store: c.store, TTL: c.opts.TTL}
		results, err = svc.CachedResults(ctx, names)
	} else {
		client, agyVersion, readyErr := agy.Ready(ctx, c.opts.Binary)
		if readyErr != nil {
			svc := profiles.Service{Store: c.store, TTL: c.opts.TTL}
			results, _ = svc.CachedResults(ctx, names)
			level, _ := ComputeStatus(results, settings.Alerts, focus, time.Now())
			c.updateVisual(level, "GravityQuota · Antigravity CLI unavailable", settings.Alerts.IsMuted(time.Now()), focus, names)
			return
		}
		svc := profiles.Service{
			Store:   c.store,
			Client:  client,
			Timeout: c.opts.Timeout,
			TTL:     c.opts.TTL,
			Workers: c.opts.Workers,
			History: c.store.HistoryManager(settings.History, agyVersion),
		}
		defer func() { _ = svc.CloseHistory() }()
		results, err = svc.Query(ctx, names, force)
	}
	if err != nil {
		return
	}

	now := time.Now()
	level, tip := ComputeStatus(results, settings.Alerts, focus, now)
	c.updateVisual(level, tip, settings.Alerts.IsMuted(now), focus, names)

	// Always evaluate alerts across ALL accounts so resets and switch suggestions stay active.
	events, evalErr := c.store.EvaluateAlerts(ctx, settings.Alerts, now, results)
	if evalErr == nil && len(events) > 0 {
		title, body := alerts.FormatToast(events)
		if title != "" || body != "" {
			_ = c.notifier.Notify(ctx, title, body)
		}
	}
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	activeMu.Lock()
	ctrl := activeController
	activeMu.Unlock()

	if ctrl != nil {
		if ctrl.taskbarCreated != 0 && msg == ctrl.taskbarCreated {
			_ = ctrl.syncIcon(nimAdd)
			return 0
		}
		switch msg {
		case wmTrayUpdate:
			_ = ctrl.syncIcon(nimModify)
			return 0
		case wmTrayReload:
			select {
			case ctrl.reloadCh <- struct{}{}:
			default:
			}
			return 0
		case wmTrayIcon:
			switch uint32(lParam) {
			case wmLButtonDblClk:
				ctrl.handleCommand(menuOpenDashboard, nil)
			case wmRButtonUp, wmContextMenu:
				ctrl.showContextMenu(hwnd)
			}
			return 0
		case wmCommand:
			ctrl.handleCommand(uint32(wParam&0xffff), nil)
			return 0
		case wmClose:
			_, _, _ = procDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			_, _, _ = procPostQuitMessage.Call(0)
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
