package main

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	hotkeyID = 1
	trayUID  = 1

	menuOpenID = 1001
	menuExitID = 1002

	WM_SHOW_POPUP = WM_APP + 2
	WM_DO_SEND    = WM_APP + 3

	stampTimerID = 7
)

var (
	mainHwnd uintptr
	trayIcon uintptr
	hMutex   uintptr
)

func addTray(hwnd uintptr, cfg Config) {
	trayIcon = createClaudeTrayIcon()
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = hwnd
	nid.UID = trayUID
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAY
	nid.HIcon = trayIcon
	tip := utf16Slice("Claude Duet Quick (Ctrl+Alt+" + cfg.HotkeyLabel + ")")
	copy(nid.SzTip[:], tip)
	pShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
}

func removeTray(hwnd uintptr) {
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = hwnd
	nid.UID = trayUID
	pShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
	if trayIcon != 0 {
		pDestroyIcon.Call(trayIcon)
		trayIcon = 0
	}
}

func showTrayMenu(hwnd uintptr, cfg Config) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)

	openLabel := utf16Ptr("열기 (Ctrl+Alt+" + cfg.HotkeyLabel + ")")
	exitLabel := utf16Ptr("종료")

	pAppendMenuW.Call(menu, MF_STRING, menuOpenID, uintptr(unsafe.Pointer(openLabel)))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, menuExitID, uintptr(unsafe.Pointer(exitLabel)))

	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, TPM_RIGHTALIGN|TPM_BOTTOMALIGN|TPM_RETURNCMD, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	switch cmd {
	case menuOpenID:
		if globalUI != nil {
			globalUI.show()
		}
	case menuExitID:
		pPostMessageW.Call(hwnd, WM_CLOSE, 0, 0)
	}
}

func mainWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_HOTKEY:
		if wParam == hotkeyID && globalUI != nil {
			globalUI.toggle()
		}
		return 0

	case WM_TRAY:
		switch lParam {
		case WM_LBUTTONUP:
			if globalUI != nil {
				globalUI.toggle()
			}
		case WM_RBUTTONUP:
			if globalUI != nil {
				showTrayMenu(hwnd, globalUI.cfg)
			}
		}
		return 0

	case WM_TIMER:
		if wParam == stampTimerID && globalUI != nil {
			stampOpenDuetWindows(globalUI.cfg, globalUI.hwnd, mainHwnd)
		}
		return 0

	case WM_DO_SEND:
		if globalUI != nil {
			u := globalUI
			sendToDuet(u.cfg, u.pendingText, u.prevHwnd, u.hwnd, u.mainHwnd)
			u.pendingText = ""
			u.sending = false
		}
		return 0

	case WM_SHOW_POPUP:
		if globalUI != nil {
			globalUI.show()
		}
		return 0

	case WM_CLOSE:
		pDestroyWindow.Call(hwnd)
		return 0

	case WM_DESTROY:
		pUnregisterHotKey.Call(hwnd, hotkeyID)
		removeTray(hwnd)
		if globalUI != nil {
			globalUI.cleanupFontsAndBrushes()
			if globalUI.hTheme != 0 {
				pCloseThemeData.Call(globalUI.hTheme)
			}
		}
		pPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func main() {
	runtime.LockOSThread()
	enableDpiAwareness()

	className := utf16Ptr("DuetQuickMainGlass")

	// Prevent duplicate instances; if already running, show its popup
	var err error
	hMutex, _, err = pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr(`Local\DuetQuickSingleInstance`))))
	if errno, ok := err.(syscall.Errno); ok && errno == ERROR_ALREADY_EXISTS {
		if existing, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(className)), 0); existing != 0 {
			pPostMessageW.Call(existing, WM_SHOW_POPUP, 0, 0)
		}
		if hMutex != 0 {
			pCloseHandle.Call(hMutex)
		}
		return
	}

	loadEmbeddedFonts()
	comInit()
	gpToken := gdiplusStartup()

	cfg := loadConfig()
	hInst, _, _ := pGetModuleHandleW.Call(0)

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(mainWndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	mainHwnd, _, _ = pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("Duet Quick"))),
		WS_OVERLAPPED,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)

	globalUI = &PopupUI{
		cfg:      cfg,
		mainHwnd: mainHwnd,
	}
	globalUI.create(hInst)

	addTray(mainHwnd, cfg)
	pRegisterHotKey.Call(mainHwnd, hotkeyID, MOD_CONTROL|MOD_ALT|MOD_NOREPEAT, uintptr(cfg.Hotkey))
	pSetTimer.Call(mainHwnd, stampTimerID, 2000, 0) // Duet 창 작업 표시줄 정체성 붙이기
	stampOpenDuetWindows(cfg, globalUI.hwnd, mainHwnd)

	var m MSG
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	gdiplusShutdown(gpToken)
	if hMutex != 0 {
		pCloseHandle.Call(hMutex)
		hMutex = 0
	}
	os.Exit(0)
}
