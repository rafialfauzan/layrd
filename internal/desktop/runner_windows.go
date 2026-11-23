//go:build windows

package desktop

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/logger"
)

const (
	windowClassName   = "LayrdDesktopConsoleWindow"
	singleInstanceKey = "Local\\LayrdDesktopConsoleMutex"

	trayIconID = 1

	idMenuToggleConsole = 1001
	idMenuOpenBrowser   = 1002
	idMenuExit          = 1003

	wmNull           = 0x0000
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmGetTextLength  = 0x000E
	wmClose          = 0x0010
	wmSetFont        = 0x0030
	wmContextMenu    = 0x007B
	wmCommand        = 0x0111
	wmCtlColorEdit   = 0x0133
	wmCtlColorStatic = 0x0138
	wmLButtonUp      = 0x0202
	wmLButtonDblClk  = 0x0203
	wmRButtonUp      = 0x0205
	wmApp            = 0x8000

	wmTrayCallback  = wmApp + 1
	wmAppFlushLogs  = wmApp + 2
	wmAppUpdateMeta = wmApp + 3
	wmAppServerDone = wmApp + 4

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsVScroll          = 0x00200000
	wsHScroll          = 0x00100000

	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	esAutoHScroll = 0x0080
	esReadOnly    = 0x0800

	emSetSel       = 0x00B1
	emScrollCaret  = 0x00B7
	emReplaceSel   = 0x00C2
	emSetLimitText = 0x00C5

	swHide       = 0
	swShowNormal = 1
	swShow       = 5
	swRestore    = 9

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010
	niifInfo   = 0x00000001

	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmLeftAlign   = 0x0000
	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020

	mbYesNo         = 0x00000004
	mbIconQuestion  = 0x00000020
	mbDefButton2    = 0x00000100
	mbSetForeground = 0x00010000
	mbTopMost       = 0x00040000
	idYes           = 6

	idiApplication = 32512
	idcArrow       = 32512
	imageIcon      = 1
	lrLoadFromFile = 0x00000010

	smCXScreen = 0
	smCYScreen = 1
	smCXIcon   = 11
	smCYIcon   = 12
	smCXSmIcon = 49
	smCYSmIcon = 50

	fwNormal         = 400
	defaultCharset   = 1
	outDefaultPrecis = 0
	clipDefaultPrec  = 0
	clearTypeQuality = 5
	fixedPitch       = 1
	ffModern         = 0x30
	logPixelsY       = 90

	// Win32 COLORREF uses 0x00BBGGRR byte order.
	colorDarkBg    = 0x001A1612 // RGB(18, 22, 26)
	colorLightText = 0x00F3EDE6 // RGB(230, 237, 243)

	maxConsoleChars  = 200000
	trimConsoleChars = 120000

	errAlreadyExists = syscall.Errno(183)
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW     = kernel32.NewProc("CreateMutexW")
	procCloseHandle      = kernel32.NewProc("CloseHandle")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procSendMessageW           = user32.NewProc("SendMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procShowWindow             = user32.NewProc("ShowWindow")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procIsWindowVisible        = user32.NewProc("IsWindowVisible")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procMoveWindow             = user32.NewProc("MoveWindow")
	procGetClientRect          = user32.NewProc("GetClientRect")
	procSetWindowTextW         = user32.NewProc("SetWindowTextW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procLoadIconW              = user32.NewProc("LoadIconW")
	procLoadImageW             = user32.NewProc("LoadImageW")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procSetProcessDPIAware     = user32.NewProc("SetProcessDPIAware")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")

	procCreateFontW      = gdi32.NewProc("CreateFontW")
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSetBkColor       = gdi32.NewProc("SetBkColor")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procGetDeviceCaps    = gdi32.NewProc("GetDeviceCaps")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winPoint struct {
	X int32
	Y int32
}

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
	cbSize            uint32
	hWnd              uintptr
	uID               uint32
	uFlags            uint32
	uCallbackMessage  uint32
	hIcon             uintptr
	szTip             [128]uint16
	dwState           uint32
	dwStateMask       uint32
	szInfo            [256]uint16
	uTimeoutOrVersion uint32
	szInfoTitle       [64]uint16
	dwInfoFlags       uint32
	guidItem          winGUID
	hBalloonIcon      uintptr
}

type trayApp struct {
	hwnd              uintptr
	editHwnd          uintptr
	bgBrush           uintptr
	font              uintptr
	largeIcon         uintptr
	smallIcon         uintptr
	ownedLargeIcon    bool
	ownedSmallIcon    bool
	trayAdded         bool
	shownHideBalloon  bool
	confirmingExit    bool
	taskbarCreatedMsg uint32
	wndProcCB         uintptr

	serverCancel context.CancelFunc

	mu          sync.Mutex
	title       string
	browserURL  string
	pendingLogs strings.Builder
	flushQueued bool
	serverDone  bool
	serverErr   error
	exiting     bool
}

// Run launches the Windows native console window with System Tray protection.
// When opts.Headless is true, the server runs directly in CLI mode instead.
func Run(opts Options) error {
	if opts.InitApp == nil || opts.RunApp == nil {
		return fmt.Errorf("desktop runner requires InitApp and RunApp callbacks")
	}
	if opts.Headless {
		return runHeadless(opts)
	}

	mutexHandle, alreadyRunning := acquireSingleInstanceMutex(singleInstanceKey)
	if alreadyRunning {
		if existing := findWindowByClass(windowClassName); existing != 0 {
			showAndFocusWindow(existing)
		}
		return nil
	}
	if mutexHandle != 0 {
		defer procCloseHandle.Call(mutexHandle)
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_, _, _ = procSetProcessDPIAware.Call()
	dpi := systemDPI()

	initialTitle := strings.TrimSpace(opts.DefaultTitle)
	if initialTitle == "" {
		initialTitle = "Layrd Server"
	}

	serverCtx, serverCancel := context.WithCancel(context.Background())
	defer serverCancel()

	appState := &trayApp{
		title:        initialTitle,
		browserURL:   BrowserURL(nil),
		serverCancel: serverCancel,
	}
	appState.wndProcCB = syscall.NewCallback(appState.wndProc)

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	appState.largeIcon, appState.ownedLargeIcon, appState.smallIcon, appState.ownedSmallIcon = loadIcons(opts.IconICO)
	defer appState.cleanupResources()

	appState.bgBrush, _, _ = procCreateSolidBrush.Call(colorDarkBg)
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	className := toUTF16Slice(windowClassName)
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		style:         csHRedraw | csVRedraw,
		lpfnWndProc:   appState.wndProcCB,
		hInstance:     hInstance,
		hIcon:         appState.largeIcon,
		hCursor:       cursor,
		hbrBackground: appState.bgBrush,
		lpszClassName: &className[0],
		hIconSm:       appState.smallIcon,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(className)
	if atom == 0 {
		return fmt.Errorf("register desktop console window class: %w", regErr)
	}

	taskbarMsgName := toUTF16Slice("TaskbarCreated")
	tbMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(&taskbarMsgName[0])))
	runtime.KeepAlive(taskbarMsgName)
	appState.taskbarCreatedMsg = uint32(tbMsg)

	winW, winH := scaledWindowSize(dpi)
	winX, winY := centeredWindowOrigin(winW, winH)

	titleUTF16 := toUTF16Slice(initialTitle)
	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(&className[0])),
		uintptr(unsafe.Pointer(&titleUTF16[0])),
		wsOverlappedWindow,
		uintptr(winX),
		uintptr(winY),
		uintptr(winW),
		uintptr(winH),
		0,
		0,
		hInstance,
		0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(titleUTF16)
	if hwnd == 0 {
		return fmt.Errorf("create desktop console window: %w", createErr)
	}
	appState.hwnd = hwnd

	editClass := toUTF16Slice("EDIT")
	emptyText := toUTF16Slice("")
	editStyle := uint32(wsChild | wsVisible | wsVScroll | wsHScroll | esMultiline | esAutoVScroll | esAutoHScroll | esReadOnly)
	editHwnd, _, editErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(&editClass[0])),
		uintptr(unsafe.Pointer(&emptyText[0])),
		uintptr(editStyle),
		0, 0, uintptr(winW), uintptr(winH),
		hwnd,
		0,
		hInstance,
		0,
	)
	runtime.KeepAlive(editClass)
	runtime.KeepAlive(emptyText)
	if editHwnd == 0 {
		procDestroyWindow.Call(hwnd)
		return fmt.Errorf("create desktop console log view: %w", editErr)
	}
	appState.editHwnd = editHwnd

	appState.font = createConsoleFont(dpi)
	if appState.font != 0 {
		procSendMessageW.Call(editHwnd, wmSetFont, appState.font, 1)
	}
	procSendMessageW.Call(editHwnd, emSetLimitText, 512*1024, 0)
	appState.resizeEdit()

	appState.addTrayIcon()

	// Show console window immediately on first launch.
	procShowWindow.Call(hwnd, swShowNormal)
	procUpdateWindow.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)

	restoreOutput, err := appState.captureOutput()
	if err != nil {
		appState.removeTrayIcon()
		procDestroyWindow.Call(hwnd)
		return fmt.Errorf("capture server output: %w", err)
	}
	defer restoreOutput()

	go func() {
		app, initErr := opts.InitApp()
		if initErr != nil {
			logger.FatalErrorf("[Error] %v", initErr)
			appState.markServerDone(initErr)
			return
		}

		appState.setMeta(
			WindowTitle(app.Config, opts.DefaultTitle),
			BrowserURL(app.Config),
		)

		runErr := opts.RunApp(serverCtx, app)
		if runErr != nil {
			logger.FatalErrorf("[Error] %v", runErr)
		}
		appState.markServerDone(runErr)
	}()

	var msg winMsg
	for {
		r1, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r1) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	return nil
}

func (t *trayApp) cleanupResources() {
	t.removeTrayIcon()
	if t.font != 0 {
		procDeleteObject.Call(t.font)
		t.font = 0
	}
	if t.bgBrush != 0 {
		procDeleteObject.Call(t.bgBrush)
		t.bgBrush = 0
	}
	if t.ownedLargeIcon && t.largeIcon != 0 {
		procDestroyIcon.Call(t.largeIcon)
		t.largeIcon = 0
	}
	if t.ownedSmallIcon && t.smallIcon != 0 {
		procDestroyIcon.Call(t.smallIcon)
		t.smallIcon = 0
	}
}

func (t *trayApp) captureOutput() (func(), error) {
	origStdout := os.Stdout
	origStderr := os.Stderr
	origLogOut := log.Writer()
	origGinOut := gin.DefaultWriter
	origGinErr := gin.DefaultErrorWriter

	pipeR, pipeW, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	gin.DisableConsoleColor()
	os.Stdout = pipeW
	os.Stderr = pipeW
	log.SetOutput(pipeW)
	gin.DefaultWriter = pipeW
	gin.DefaultErrorWriter = pipeW

	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		buf := make([]byte, 4096)
		for {
			n, readErr := pipeR.Read(buf)
			if n > 0 {
				chunk := normalizeCRLF(stripANSI(string(buf[:n])))
				t.enqueueLog(chunk)
			}
			if readErr != nil {
				if readErr != io.EOF {
					t.enqueueLog(normalizeCRLF(fmt.Sprintf("[Desktop] Output capture stopped: %v\n", readErr)))
				}
				return
			}
		}
	}()

	restore := func() {
		os.Stdout = origStdout
		os.Stderr = origStderr
		log.SetOutput(origLogOut)
		gin.DefaultWriter = origGinOut
		gin.DefaultErrorWriter = origGinErr
		_ = pipeW.Close()
		<-readerDone
		_ = pipeR.Close()
	}

	return restore, nil
}

func (t *trayApp) enqueueLog(text string) {
	if text == "" {
		return
	}
	t.mu.Lock()
	t.pendingLogs.WriteString(text)
	shouldPost := !t.flushQueued && t.hwnd != 0
	if shouldPost {
		t.flushQueued = true
	}
	hwnd := t.hwnd
	t.mu.Unlock()

	if shouldPost {
		procPostMessageW.Call(hwnd, wmAppFlushLogs, 0, 0)
	}
}

func (t *trayApp) flushLogs() {
	t.mu.Lock()
	text := t.pendingLogs.String()
	t.pendingLogs.Reset()
	t.flushQueued = false
	t.mu.Unlock()

	if text == "" || t.editHwnd == 0 {
		return
	}
	t.appendEditText(text)
}

func (t *trayApp) appendEditText(text string) {
	encoded := toUTF16Slice(text)
	addLen := len(encoded) - 1
	if addLen <= 0 {
		return
	}

	curLen, _, _ := procSendMessageW.Call(t.editHwnd, wmGetTextLength, 0, 0)
	if int(curLen)+addLen > maxConsoleChars {
		trimCount := int(curLen) + addLen - trimConsoleChars
		if trimCount > int(curLen) {
			trimCount = int(curLen)
		}
		if trimCount > 0 {
			empty := toUTF16Slice("")
			procSendMessageW.Call(t.editHwnd, emSetSel, 0, uintptr(trimCount))
			procSendMessageW.Call(t.editHwnd, emReplaceSel, 0, uintptr(unsafe.Pointer(&empty[0])))
			runtime.KeepAlive(empty)
			curLen, _, _ = procSendMessageW.Call(t.editHwnd, wmGetTextLength, 0, 0)
		}
	}

	procSendMessageW.Call(t.editHwnd, emSetSel, curLen, curLen)
	procSendMessageW.Call(t.editHwnd, emReplaceSel, 0, uintptr(unsafe.Pointer(&encoded[0])))
	runtime.KeepAlive(encoded)
	procSendMessageW.Call(t.editHwnd, emScrollCaret, 0, 0)
}

func (t *trayApp) setMeta(title, browserURL string) {
	t.mu.Lock()
	t.title = title
	t.browserURL = browserURL
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppUpdateMeta, 0, 0)
	}
}

func (t *trayApp) getMeta() (title, browserURL string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.title, t.browserURL
}

func (t *trayApp) markServerDone(err error) {
	t.mu.Lock()
	t.serverDone = true
	t.serverErr = err
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppServerDone, 0, 0)
	}
}

func (t *trayApp) isServerDone() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.serverDone
}

func (t *trayApp) isExiting() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.exiting
}

func (t *trayApp) setExiting() {
	t.mu.Lock()
	t.exiting = true
	t.mu.Unlock()
}

func (t *trayApp) getServerErr() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.serverErr
}

func (t *trayApp) resizeEdit() {
	if t.hwnd == 0 || t.editHwnd == 0 {
		return
	}
	var rc winRect
	procGetClientRect.Call(t.hwnd, uintptr(unsafe.Pointer(&rc)))
	procMoveWindow.Call(
		t.editHwnd,
		0,
		0,
		uintptr(rc.Right-rc.Left),
		uintptr(rc.Bottom-rc.Top),
		1,
	)
}

func (t *trayApp) addTrayIcon() {
	if t.hwnd == 0 {
		return
	}
	title, _ := t.getMeta()
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = t.hwnd
	nid.uID = trayIconID
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayCallback
	nid.hIcon = t.smallIcon
	copyUTF16(nid.szTip[:], title)

	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	t.trayAdded = true
}

func (t *trayApp) updateTrayTooltip(title string) {
	if !t.trayAdded || t.hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = t.hwnd
	nid.uID = trayIconID
	nid.uFlags = nifTip
	copyUTF16(nid.szTip[:], title)

	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (t *trayApp) showHideToTrayBalloon() {
	if !t.trayAdded || t.hwnd == 0 {
		return
	}
	title, _ := t.getMeta()
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = t.hwnd
	nid.uID = trayIconID
	nid.uFlags = nifInfo
	nid.dwInfoFlags = niifInfo
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], "Server masih berjalan di System Tray. Klik ikon untuk menampilkan console kembali.")

	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (t *trayApp) removeTrayIcon() {
	if !t.trayAdded || t.hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = t.hwnd
	nid.uID = trayIconID

	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	t.trayAdded = false
}

func (t *trayApp) showTrayMenu() {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	visible, _, _ := procIsWindowVisible.Call(t.hwnd)
	toggleLabel := "Show Console"
	if visible != 0 {
		toggleLabel = "Hide Console"
	}

	appendMenuItem(hMenu, mfString, idMenuToggleConsole, toggleLabel)
	appendMenuItem(hMenu, mfString, idMenuOpenBrowser, "Open WEB in Browser")
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuItem(hMenu, mfString, idMenuExit, "Exit")

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	// Required by Win32 so clicking outside the tray popup menu dismisses it cleanly.
	procSetForegroundWindow.Call(t.hwnd)
	procTrackPopupMenu.Call(
		hMenu,
		tpmBottomAlign|tpmLeftAlign|tpmRightButton,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		t.hwnd,
		0,
	)
	procPostMessageW.Call(t.hwnd, wmNull, 0, 0)
}

func (t *trayApp) handleExitRequest() {
	if t.confirmingExit || t.isExiting() {
		return
	}

	if t.isServerDone() {
		t.setExiting()
		t.removeTrayIcon()
		procDestroyWindow.Call(t.hwnd)
		return
	}

	t.confirmingExit = true
	title, _ := t.getMeta()
	msgText := toUTF16Slice("Yakin ingin mematikan server?")
	caption := toUTF16Slice(title)
	result, _, _ := procMessageBoxW.Call(
		t.hwnd,
		uintptr(unsafe.Pointer(&msgText[0])),
		uintptr(unsafe.Pointer(&caption[0])),
		mbYesNo|mbIconQuestion|mbDefButton2|mbSetForeground|mbTopMost,
	)
	runtime.KeepAlive(msgText)
	runtime.KeepAlive(caption)
	t.confirmingExit = false

	if int32(result) != idYes {
		return
	}

	t.setExiting()
	t.appendEditText("\r\n[Desktop] Mematikan server...\r\n")
	if t.serverCancel != nil {
		t.serverCancel()
	}

	// Safety fallback if shutdown exceeds the 10-second graceful shutdown timeout.
	go func(hwnd uintptr) {
		time.Sleep(12 * time.Second)
		if hwnd != 0 {
			procPostMessageW.Call(hwnd, wmAppServerDone, 0, 0)
		}
	}(t.hwnd)
}

func (t *trayApp) wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if t.taskbarCreatedMsg != 0 && msg == t.taskbarCreatedMsg {
		t.addTrayIcon()
		return 0
	}

	switch msg {
	case wmSize:
		t.resizeEdit()
		return 0

	case wmCtlColorStatic, wmCtlColorEdit:
		procSetTextColor.Call(wParam, colorLightText)
		procSetBkColor.Call(wParam, colorDarkBg)
		return t.bgBrush

	case wmAppFlushLogs:
		t.flushLogs()
		return 0

	case wmAppUpdateMeta:
		title, _ := t.getMeta()
		titleUTF16 := toUTF16Slice(title)
		procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&titleUTF16[0])))
		runtime.KeepAlive(titleUTF16)
		t.updateTrayTooltip(title)
		return 0

	case wmAppServerDone:
		t.flushLogs()
		if t.isExiting() {
			t.removeTrayIcon()
			procDestroyWindow.Call(hwnd)
			return 0
		}
		showAndFocusWindow(hwnd)
		t.appendEditText("\r\n[Desktop] Server berhenti. Klik tombol X atau pilih Exit di System Tray untuk menutup jendela ini.\r\n")
		return 0

	case wmClose:
		if !t.isServerDone() && !t.isExiting() {
			procShowWindow.Call(hwnd, swHide)
			if !t.shownHideBalloon {
				t.shownHideBalloon = true
				t.showHideToTrayBalloon()
			}
			return 0
		}
		t.removeTrayIcon()
		procDestroyWindow.Call(hwnd)
		return 0

	case wmTrayCallback:
		switch uint32(lParam & 0xFFFF) {
		case wmLButtonUp, wmLButtonDblClk:
			showAndFocusWindow(hwnd)
		case wmRButtonUp, wmContextMenu:
			t.showTrayMenu()
		}
		return 0

	case wmCommand:
		switch uint16(wParam & 0xFFFF) {
		case idMenuToggleConsole:
			visible, _, _ := procIsWindowVisible.Call(hwnd)
			if visible != 0 {
				procShowWindow.Call(hwnd, swHide)
			} else {
				showAndFocusWindow(hwnd)
			}
		case idMenuOpenBrowser:
			_, url := t.getMeta()
			openBrowser(url)
		case idMenuExit:
			t.handleExitRequest()
		}
		return 0

	case wmDestroy:
		t.removeTrayIcon()
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func appendMenuItem(hMenu uintptr, flags uint32, id uintptr, label string) {
	text := toUTF16Slice(label)
	procAppendMenuW.Call(hMenu, uintptr(flags), id, uintptr(unsafe.Pointer(&text[0])))
	runtime.KeepAlive(text)
}

func openBrowser(url string) {
	if strings.TrimSpace(url) == "" {
		return
	}
	verb := toUTF16Slice("open")
	target := toUTF16Slice(url)
	procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(&verb[0])),
		uintptr(unsafe.Pointer(&target[0])),
		0,
		0,
		swShowNormal,
	)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(target)
}

func showAndFocusWindow(hwnd uintptr) {
	procShowWindow.Call(hwnd, swRestore)
	procShowWindow.Call(hwnd, swShow)
	procSetForegroundWindow.Call(hwnd)
}

func acquireSingleInstanceMutex(name string) (uintptr, bool) {
	mutexName := toUTF16Slice(name)
	handle, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(&mutexName[0])))
	runtime.KeepAlive(mutexName)
	if handle != 0 && err == errAlreadyExists {
		procCloseHandle.Call(handle)
		return 0, true
	}
	return handle, false
}

func findWindowByClass(className string) uintptr {
	cls := toUTF16Slice(className)
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(&cls[0])), 0)
	runtime.KeepAlive(cls)
	return hwnd
}

func loadIcons(icoBytes []byte) (large uintptr, ownedLarge bool, small uintptr, ownedSmall bool) {
	if len(icoBytes) > 0 {
		if tmpFile, err := os.CreateTemp("", "layrd-tray-*.ico"); err == nil {
			tmpPath := tmpFile.Name()
			_, writeErr := tmpFile.Write(icoBytes)
			closeErr := tmpFile.Close()
			if writeErr == nil && closeErr == nil {
				pathUTF16 := toUTF16Slice(tmpPath)
				cxLarge, _, _ := procGetSystemMetrics.Call(smCXIcon)
				cyLarge, _, _ := procGetSystemMetrics.Call(smCYIcon)
				cxSmall, _, _ := procGetSystemMetrics.Call(smCXSmIcon)
				cySmall, _, _ := procGetSystemMetrics.Call(smCYSmIcon)

				if h, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(&pathUTF16[0])), imageIcon, cxLarge, cyLarge, lrLoadFromFile); h != 0 {
					large = h
					ownedLarge = true
				}
				if h, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(&pathUTF16[0])), imageIcon, cxSmall, cySmall, lrLoadFromFile); h != 0 {
					small = h
					ownedSmall = true
				}
				runtime.KeepAlive(pathUTF16)
			}
			_ = os.Remove(tmpPath)
		}
	}

	if large == 0 {
		large, _, _ = procLoadIconW.Call(0, idiApplication)
	}
	if small == 0 {
		small, _, _ = procLoadIconW.Call(0, idiApplication)
	}
	return large, ownedLarge, small, ownedSmall
}

func systemDPI() int32 {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return 96
	}
	defer procReleaseDC.Call(0, hdc)
	dpi, _, _ := procGetDeviceCaps.Call(hdc, logPixelsY)
	if dpi < 72 {
		return 96
	}
	return int32(dpi)
}

func scaledWindowSize(dpi int32) (int32, int32) {
	w := (860 * dpi) / 96
	h := (540 * dpi) / 96
	scrW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCYScreen)
	if maxW := int32(scrW) - 80; maxW > 400 && w > maxW {
		w = maxW
	}
	if maxH := int32(scrH) - 100; maxH > 300 && h > maxH {
		h = maxH
	}
	return w, h
}

func centeredWindowOrigin(w, h int32) (int32, int32) {
	scrW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCYScreen)
	x := (int32(scrW) - w) / 2
	y := (int32(scrH) - h) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	return x, y
}

func createConsoleFont(dpi int32) uintptr {
	height := -((10 * dpi) / 72)
	if height > -12 {
		height = -12
	}
	face := toUTF16Slice("Consolas")
	font, _, _ := procCreateFontW.Call(
		uintptr(height),
		0,
		0,
		0,
		fwNormal,
		0,
		0,
		0,
		defaultCharset,
		outDefaultPrecis,
		clipDefaultPrec,
		clearTypeQuality,
		fixedPitch|ffModern,
		uintptr(unsafe.Pointer(&face[0])),
	)
	runtime.KeepAlive(face)
	return font
}

func toUTF16Slice(s string) []uint16 {
	cleaned := strings.ReplaceAll(s, "\x00", "")
	encoded := utf16.Encode([]rune(cleaned))
	return append(encoded, 0)
}

func copyUTF16(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	for i := range dst {
		dst[i] = 0
	}
	encoded := utf16.Encode([]rune(strings.ReplaceAll(s, "\x00", "")))
	limit := len(dst) - 1
	if len(encoded) > limit {
		if limit > 0 && encoded[limit-1] >= 0xD800 && encoded[limit-1] <= 0xDBFF {
			limit--
		}
		encoded = encoded[:limit]
	}
	copy(dst, encoded)
}
