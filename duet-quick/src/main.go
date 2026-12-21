//go:build windows

// Duet Quick: 단축키로 작은 입력창을 띄워 Claude Duet 창에 메시지를 붙여넣어 보내는 트레이 프로그램.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// ---------- 설정 (exe 옆의 duet-quick.ini 로 바꿀 수 있음) ----------
type config struct {
	hotkey     string  // Ctrl+Alt+<이 글자>
	url        string  // Duet 주소
	titleMatch string  // Duet 창 제목에 들어 있는 글자
	clickInput bool    // 붙여넣기 전에 입력칸을 클릭할지
	clickX     float64 // 클릭 위치: 창 가로 비율
	clickYUp   int     // 클릭 위치: 창 아래에서 위로 px
	loadWaitMs int     // 새로 열었을 때 로딩 대기
	browser    string  // auto | chrome | msedge
	glass      bool    // 유리(아크릴) 효과
	accent     string  // 포인트 색 RRGGBB
}

var cfg = config{hotkey: "D", url: "https://claude.ai/duet", titleMatch: "Duet",
	clickInput: true, clickX: 0.5, clickYUp: 70, loadWaitMs: 3500, browser: "auto", glass: true, accent: "D97757"}

func loadConfig() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "duet-quick.ini"))
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "hotkey":
			if len(v) == 1 {
				cfg.hotkey = strings.ToUpper(v)
			}
		case "url":
			cfg.url = v
		case "title_match":
			cfg.titleMatch = v
		case "click_input":
			cfg.clickInput = v == "1" || strings.EqualFold(v, "true")
		case "click_x_ratio":
			if f, e := strconv.ParseFloat(v, 64); e == nil {
				cfg.clickX = f
			}
		case "click_y_up":
			if n, e := strconv.Atoi(v); e == nil {
				cfg.clickYUp = n
			}
		case "glass":
			cfg.glass = v == "1" || strings.EqualFold(v, "true")
		case "accent":
			cfg.accent = strings.TrimPrefix(v, "#")
		case "browser":
			cfg.browser = strings.ToLower(v)
		case "load_wait_ms":
			if n, e := strconv.Atoi(v); e == nil {
				cfg.loadWaitMs = n
			}
		}
	}
}

// ---------- Win32 ----------
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassEx    = user32.NewProc("RegisterClassExW")
	pCreateWindowEx     = user32.NewProc("CreateWindowExW")
	pDefWindowProc      = user32.NewProc("DefWindowProcW")
	pCallWindowProc     = user32.NewProc("CallWindowProcW")
	pGetMessage         = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessage    = user32.NewProc("DispatchMessageW")
	pPostMessage        = user32.NewProc("PostMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pRegisterHotKey     = user32.NewProc("RegisterHotKey")
	pShowWindow         = user32.NewProc("ShowWindow")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pSetForeground      = user32.NewProc("SetForegroundWindow")
	pGetForeground      = user32.NewProc("GetForegroundWindow")
	pSetFocus           = user32.NewProc("SetFocus")
	pIsIconic           = user32.NewProc("IsIconic")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pEnumWindows        = user32.NewProc("EnumWindows")
	pGetWindowText      = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen   = user32.NewProc("GetWindowTextLengthW")
	pGetClassName       = user32.NewProc("GetClassNameW")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pSetWindowLongPtr   = user32.NewProc("SetWindowLongPtrW")
	pSendMessage        = user32.NewProc("SendMessageW")
	pGetKeyState        = user32.NewProc("GetKeyState")
	pKeybdEvent         = user32.NewProc("keybd_event")
	pMouseEvent         = user32.NewProc("mouse_event")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pSetCursorPos       = user32.NewProc("SetCursorPos")
	pLoadCursor         = user32.NewProc("LoadCursorW")
	pLoadIcon           = user32.NewProc("LoadIconW")
	pCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	pAppendMenu         = user32.NewProc("AppendMenuW")
	pTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	pDestroyMenu        = user32.NewProc("DestroyMenu")
	pSystemParamsInfo   = user32.NewProc("SystemParametersInfoW")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem    = user32.NewProc("GetDpiForSystem")
	pOpenClipboard      = user32.NewProc("OpenClipboard")
	pCloseClipboard     = user32.NewProc("CloseClipboard")
	pEmptyClipboard     = user32.NewProc("EmptyClipboard")
	pSetClipboardData   = user32.NewProc("SetClipboardData")
	pGetClipboardData   = user32.NewProc("GetClipboardData")
	pIsClipboardFormat  = user32.NewProc("IsClipboardFormatAvailable")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc     = kernel32.NewProc("GlobalAlloc")
	pGlobalLock      = kernel32.NewProc("GlobalLock")
	pGlobalUnlock    = kernel32.NewProc("GlobalUnlock")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")
	pGetLastError    = kernel32.NewProc("GetLastError")

	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pCreateFont       = gdi32.NewProc("CreateFontW")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pSetBkColor       = gdi32.NewProc("SetBkColor")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")

	dwmapi                         = syscall.NewLazyDLL("dwmapi.dll")
	pDwmSetWindowAttribute         = dwmapi.NewProc("DwmSetWindowAttribute")
	pSetWindowCompositionAttribute = user32.NewProc("SetWindowCompositionAttribute")
	pSetWindowRgn                  = user32.NewProc("SetWindowRgn")
	pFillRect                      = user32.NewProc("FillRect")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pDrawText                      = user32.NewProc("DrawTextW")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pCreateRoundRectRgn            = gdi32.NewProc("CreateRoundRectRgn")
	pRoundRect                     = gdi32.NewProc("RoundRect")
	pEllipse                       = gdi32.NewProc("Ellipse")
	pCreatePen                     = gdi32.NewProc("CreatePen")
	pSelectObject                  = gdi32.NewProc("SelectObject")
	pDeleteObject                  = gdi32.NewProc("DeleteObject")
	pGetStockObject                = gdi32.NewProc("GetStockObject")
	pSetBkMode                     = gdi32.NewProc("SetBkMode")
)

const (
	wmNull        = 0x0000
	wmActivate    = 0x0006
	wmClose       = 0x0010
	wmPaint       = 0x000F
	wmEraseBkgnd  = 0x0014
	wmLButtonDown = 0x0201
	wmSetFont     = 0x0030
	wmKeyDown     = 0x0100
	wmChar        = 0x0102
	wmCommand     = 0x0111
	wmHotkey      = 0x0312
	wmCtlColorEd  = 0x0133
	wmCtlColorSt  = 0x0138
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmApp         = 0x8000
	wmTray        = wmApp + 1
	wmDoSend      = wmApp + 2

	wsPopup       = 0x80000000
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsBorder      = 0x00800000
	wsVScroll     = 0x00200000
	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	wsExTopmost   = 0x00000008
	wsExToolWin   = 0x00000080

	swHide    = 0
	swShow    = 5
	swRestore = 9

	vkReturn  = 0x0D
	vkEscape  = 0x1B
	vkShift   = 0x10
	vkControl = 0x11
	vkF24     = 0x87

	idQuit = 1001

	nimAdd     = 0
	nimDelete  = 2
	nifMessage = 1
	nifIcon    = 2
	nifTip     = 4
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type accentPolicy struct {
	State, Flags, Color, AnimID uint32
}

type winCompAttrData struct {
	Attr uint32
	Data uintptr
	Size uintptr
}

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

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
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

func utf16(s string) *uint16     { p, _ := syscall.UTF16PtrFromString(s); return p }
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var (
	hInst      uintptr
	mainHwnd   uintptr
	popHwnd    uintptr
	editHwnd   uintptr
	origEdit   uintptr
	font       uintptr
	brushBG    uintptr
	brushEdit  uintptr
	scale      = 1.0
	popReady   bool // 한 번이라도 활성화됐는지(바로 닫히는 것 방지)
	pendingTxt string
	prevFG     uintptr
	fontTitle  uintptr
	fontHint   uintptr
	titleHwnd  uintptr
	hintHwnd   uintptr
	accentRef  uintptr // COLORREF
	glassOK    bool
)

// 입력창 레이아웃 (96dpi 기준 px)
const (
	popW, popH       = 420, 128
	pillX, pillY     = 16, 46
	pillW, pillH     = 336, 60
	btnX, btnY, btnD = 362, 56, 40
	pillRadius       = 20
)

func sc(n int) int32 { return int32(float64(n)*scale + 0.5) }

// ---------- 창 만들기 ----------
func registerClass(name string, proc uintptr, bg uintptr) {
	wc := wndClassEx{Instance: hInst, WndProc: proc, Background: bg, ClassName: utf16(name)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	cur, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	wc.Cursor = cur
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
}

func main() {
	// 이미 실행 중이면 종료
	pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(utf16("DuetQuickSingleton"))))
	if e, _, _ := pGetLastError.Call(); e == 183 { // ERROR_ALREADY_EXISTS
		return
	}
	loadConfig()
	pSetProcessDPIAware.Call()
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			scale = float64(d) / 96
		}
	}
	hInst, _, _ = pGetModuleHandle.Call(0)
	brushBG, _, _ = pCreateSolidBrush.Call(rgb(0x1F, 0x1E, 0x1D))
	brushEdit, _, _ = pCreateSolidBrush.Call(rgb(0x2E, 0x2B, 0x29))

	accentRef = parseAccent(cfg.accent)
	mk := func(px int, weight int) uintptr {
		f, _, _ := pCreateFont.Call(uintptr(^uint(sc(px))+1), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
			uintptr(unsafe.Pointer(utf16("Segoe UI"))))
		return f
	}
	font = mk(18, 400)
	fontTitle = mk(19, 700)
	fontHint = mk(14, 400)

	registerClass("DuetQuickMain", syscall.NewCallback(mainProc), 0)
	registerClass("DuetQuickPopup", syscall.NewCallback(popProc), 0)

	mainHwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("DuetQuickMain"))),
		uintptr(unsafe.Pointer(utf16("Duet Quick"))), 0, 0, 0, 0, 0, 0, 0, hInst, 0)

	vk := uintptr(cfg.hotkey[0])
	ok, _, _ := pRegisterHotKey.Call(mainHwnd, 1, 0x0001|0x0002|0x4000, vk) // ALT|CTRL|NOREPEAT
	addTray(ok != 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func addTray(hotkeyOK bool) {
	icon, _, _ := pLoadIcon.Call(0, 32512) // IDI_APPLICATION
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = mainHwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTray
	nid.HIcon = icon
	tip := "Duet Quick  (Ctrl+Alt+" + cfg.hotkey + ")"
	if !hotkeyOK {
		tip = "Duet Quick: 단축키 등록 실패(다른 프로그램이 사용 중)"
	}
	copy(nid.SzTip[:127], syscall.StringToUTF16(tip))
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func removeTray() {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = mainHwnd
	nid.UID = 1
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func mainProc(hwnd, m, wp, lp uintptr) uintptr {
	switch m {
	case wmHotkey:
		togglePopup()
		return 0
	case wmTray:
		switch lp {
		case wmLButtonUp:
			togglePopup()
		case wmRButtonUp:
			trayMenu(hwnd)
		}
		return 0
	case wmCommand:
		if wp&0xFFFF == idQuit {
			removeTray()
			pPostQuitMessage.Call(0)
		}
		return 0
	case wmDoSend:
		sendToDuet(pendingTxt)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
	return r
}

func trayMenu(hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	pAppendMenu.Call(menu, 0, idQuit, uintptr(unsafe.Pointer(utf16("종료"))))
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForeground.Call(hwnd)
	pTrackPopupMenu.Call(menu, 0, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, wmNull, 0, 0)
	pDestroyMenu.Call(menu)
}

// ---------- 입력창 ----------
func parseAccent(h string) uintptr {
	if len(h) == 6 {
		if v, err := strconv.ParseUint(h, 16, 32); err == nil {
			return rgb(uint32(v>>16)&0xFF, uint32(v>>8)&0xFF, uint32(v)&0xFF)
		}
	}
	return rgb(0xD9, 0x77, 0x57)
}

func togglePopup() {
	if popHwnd != 0 {
		if v, _, _ := pIsWindowVisible.Call(popHwnd); v != 0 {
			hidePopup()
			return
		}
	}
	showPopup()
}

// 둥근 모서리 + 유리(아크릴) 효과
func applyChrome(h uintptr, w, hh int32) {
	dark := int32(1)
	pDwmSetWindowAttribute.Call(h, 20, uintptr(unsafe.Pointer(&dark)), 4) // 다크 모드
	pref := int32(2)                                                      // DWMWCP_ROUND
	hr, _, _ := pDwmSetWindowAttribute.Call(h, 33, uintptr(unsafe.Pointer(&pref)), 4)
	if int32(hr) != 0 { // Windows 10: 직접 둥근 영역으로 자르기
		rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(hh+1), uintptr(sc(36)), uintptr(sc(36)))
		pSetWindowRgn.Call(h, rgn, 1)
	} else { // Windows 11: 테두리를 포인트 색으로
		bc := uint32(accentRef)
		pDwmSetWindowAttribute.Call(h, 34, uintptr(unsafe.Pointer(&bc)), 4)
	}
	glassOK = false
	if cfg.glass && pSetWindowCompositionAttribute.Find() == nil {
		ap := accentPolicy{State: 4, Flags: 2, Color: 0xB8<<24 | 0x17<<16 | 0x19<<8 | 0x1B} // ACRYLICBLURBEHIND + 어두운 틴트
		d := winCompAttrData{Attr: 19, Data: uintptr(unsafe.Pointer(&ap)), Size: unsafe.Sizeof(ap)}
		r, _, _ := pSetWindowCompositionAttribute.Call(h, uintptr(unsafe.Pointer(&d)))
		glassOK = r != 0
	}
}

func showPopup() {
	prevFG, _, _ = pGetForeground.Call()
	w, h := sc(popW), sc(popH)
	if popHwnd == 0 {
		popHwnd, _, _ = pCreateWindowEx.Call(wsExTopmost|wsExToolWin,
			uintptr(unsafe.Pointer(utf16("DuetQuickPopup"))), uintptr(unsafe.Pointer(utf16("Duet Quick"))),
			wsPopup|0x02000000, 0, 0, uintptr(w), uintptr(h), 0, 0, hInst, 0) // WS_CLIPCHILDREN
		applyChrome(popHwnd, w, h)

		titleHwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("STATIC"))),
			uintptr(unsafe.Pointer(utf16("●  Duet"))), wsChild|wsVisible,
			uintptr(sc(20)), uintptr(sc(14)), uintptr(sc(120)), uintptr(sc(26)), popHwnd, 0, hInst, 0)
		pSendMessage.Call(titleHwnd, wmSetFont, fontTitle, 1)

		hintHwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("STATIC"))),
			uintptr(unsafe.Pointer(utf16("Enter 전송 · Shift+Enter 줄바꿈 · Esc 닫기"))), wsChild|wsVisible|0x2, // SS_RIGHT
			uintptr(sc(140)), uintptr(sc(18)), uintptr(sc(264)), uintptr(sc(22)), popHwnd, 0, hInst, 0)
		pSendMessage.Call(hintHwnd, wmSetFont, fontHint, 1)

		editHwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("EDIT"))), 0,
			wsChild|wsVisible|esMultiline|esAutoVScroll,
			uintptr(sc(pillX)), uintptr(sc(pillY)), uintptr(sc(pillW)), uintptr(sc(pillH)), popHwnd, 0, hInst, 0)
		pSendMessage.Call(editHwnd, wmSetFont, font, 1)
		// 글자가 둥근 모서리에 붙지 않게 안쪽 여백
		in := rect{Left: sc(16), Top: sc(9), Right: sc(pillW) - sc(16), Bottom: sc(pillH) - sc(6)}
		pSendMessage.Call(editHwnd, 0x00B3, 0, uintptr(unsafe.Pointer(&in))) // EM_SETRECT
		rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(sc(pillW)+1), uintptr(sc(pillH)+1), uintptr(sc(pillRadius)*2), uintptr(sc(pillRadius)*2))
		pSetWindowRgn.Call(editHwnd, rgn, 1)
		origEdit, _, _ = pSetWindowLongPtr.Call(editHwnd, ^uintptr(3), syscall.NewCallback(editProc)) // GWLP_WNDPROC=-4
	}
	var wa rect
	pSystemParamsInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0) // SPI_GETWORKAREA
	x, y := wa.Right-w-sc(14), wa.Bottom-h-sc(14)
	empty, _ := syscall.UTF16FromString("")
	pSendMessage.Call(editHwnd, 0x000C, 0, uintptr(unsafe.Pointer(&empty[0]))) // WM_SETTEXT
	popReady = false
	pSetWindowPos.Call(popHwnd, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x0040) // TOPMOST, SHOWWINDOW
	pInvalidateRect.Call(popHwnd, 0, 1)
	forceForeground(popHwnd)
	pSetFocus.Call(editHwnd)
}

func hidePopup() {
	if popHwnd != 0 {
		pShowWindow.Call(popHwnd, swHide)
	}
}

func submit() {
	pendingTxt = editText()
	hidePopup()
	pPostMessage.Call(mainHwnd, wmDoSend, 0, 0)
}

func paintPopup(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	nullBr, _, _ := pGetStockObject.Call(5)

	// 입력칸 테두리(포인트 색)
	pen, _, _ := pCreatePen.Call(0, 1, accentRef)
	oldPen, _, _ := pSelectObject.Call(hdc, pen)
	oldBr, _, _ := pSelectObject.Call(hdc, nullBr)
	rr := uintptr(sc(pillRadius+1) * 2)
	pRoundRect.Call(hdc, uintptr(sc(pillX)-1), uintptr(sc(pillY)-1), uintptr(sc(pillX+pillW)+1), uintptr(sc(pillY+pillH)+1), rr, rr)

	// 보내기 버튼(주황 원 + 화살표)
	br, _, _ := pCreateSolidBrush.Call(accentRef)
	pSelectObject.Call(hdc, br)
	pEllipse.Call(hdc, uintptr(sc(btnX)), uintptr(sc(btnY)), uintptr(sc(btnX+btnD)), uintptr(sc(btnY+btnD)))
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, rgb(0xFF, 0xFF, 0xFF))
	oldFont, _, _ := pSelectObject.Call(hdc, fontTitle)
	r := rect{Left: sc(btnX), Top: sc(btnY), Right: sc(btnX + btnD), Bottom: sc(btnY + btnD)}
	pDrawText.Call(hdc, uintptr(unsafe.Pointer(utf16("↑"))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25) // CENTER|VCENTER|SINGLELINE

	pSelectObject.Call(hdc, oldFont)
	pSelectObject.Call(hdc, oldBr)
	pSelectObject.Call(hdc, oldPen)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(br)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func popProc(hwnd, m, wp, lp uintptr) uintptr {
	switch m {
	case wmEraseBkgnd:
		var rc rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		var b uintptr
		if glassOK {
			b, _, _ = pGetStockObject.Call(4) // 검정 = 유리가 비쳐 보이는 부분
		} else {
			b = brushBG
		}
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&rc)), b)
		return 1
	case wmPaint:
		paintPopup(hwnd)
		return 0
	case wmCtlColorEd:
		pSetTextColor.Call(wp, rgb(0xF7, 0xF5, 0xF0))
		pSetBkColor.Call(wp, rgb(0x2E, 0x2B, 0x29))
		return brushEdit
	case wmCtlColorSt:
		pSetBkMode.Call(wp, 1)
		if lp == titleHwnd {
			pSetTextColor.Call(wp, accentRef)
		} else {
			pSetTextColor.Call(wp, rgb(0xA8, 0xA3, 0x9A))
		}
		nb, _, _ := pGetStockObject.Call(5)
		return nb
	case wmLButtonDown:
		x, y := int32(int16(lp&0xFFFF)), int32(int16((lp>>16)&0xFFFF))
		if x >= sc(btnX) && x <= sc(btnX+btnD) && y >= sc(btnY) && y <= sc(btnY+btnD) {
			submit()
		}
		return 0
	case wmActivate:
		if wp&0xFFFF == 0 { // WA_INACTIVE
			if popReady {
				hidePopup()
			}
		} else {
			popReady = true
		}
		return 0
	case wmClose:
		hidePopup()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
	return r
}

func shiftDown() bool {
	s, _, _ := pGetKeyState.Call(vkShift)
	return s&0x8000 != 0
}

// Enter=전송, Shift+Enter=줄바꿈, Esc=닫기
func editProc(hwnd, m, wp, lp uintptr) uintptr {
	switch m {
	case wmKeyDown:
		if wp == vkReturn && !shiftDown() {
			submit()
			return 0
		}
		if wp == vkEscape {
			hidePopup()
			return 0
		}
	case wmChar:
		if (wp == vkReturn && !shiftDown()) || wp == vkEscape {
			return 0
		}
	}
	r, _, _ := pCallWindowProc.Call(origEdit, hwnd, m, wp, lp)
	return r
}

func editText() string {
	n, _, _ := pGetWindowTextLen.Call(editHwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowText.Call(editHwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}

// ---------- Duet 창으로 보내기 ----------
func forceForeground(h uintptr) {
	if ic, _, _ := pIsIconic.Call(h); ic != 0 {
		pShowWindow.Call(h, swRestore)
	}
	// 입력 이벤트를 하나 보내서 포그라운드 전환 제한을 피한다
	pKeybdEvent.Call(vkF24, 0, 0, 0)
	pKeybdEvent.Call(vkF24, 0, 2, 0)
	pSetForeground.Call(h)
}

var found uintptr

func findDuet() uintptr {
	found = 0
	want := strings.ToLower(cfg.titleMatch)
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
			return 1
		}
		cls := make([]uint16, 64)
		pGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), 64)
		if syscall.UTF16ToString(cls) != "Chrome_WidgetWin_1" { // Edge/Chrome 창
			return 1
		}
		n, _, _ := pGetWindowTextLen.Call(hwnd)
		if n == 0 {
			return 1
		}
		buf := make([]uint16, n+1)
		pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
		if strings.Contains(strings.ToLower(syscall.UTF16ToString(buf)), want) {
			found = hwnd
			return 0
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return found
}

func browserPath(name string) string {
	var rel string
	if name == "chrome" {
		rel = `Google\Chrome\Application\chrome.exe`
	} else {
		rel = `Microsoft\Edge\Application\msedge.exe`
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if base := os.Getenv(env); base != "" {
			p := filepath.Join(base, rel)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// Duet을 앱 창으로 연다. 설치된 Chrome → Edge → 기본 브라우저 순서(설정으로 고정 가능).
func launchDuet() {
	order := []string{"chrome", "msedge"}
	if cfg.browser == "chrome" || cfg.browser == "msedge" {
		order = []string{cfg.browser}
	}
	for _, b := range order {
		if p := browserPath(b); p != "" {
			if exec.Command(p, "--app="+cfg.url).Start() == nil {
				return
			}
		}
	}
	c := exec.Command("cmd", "/c", "start", "", cfg.url)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Run()
}

func getClipText() (string, bool) {
	if a, _, _ := pIsClipboardFormat.Call(13); a == 0 {
		return "", false
	}
	if r, _, _ := pOpenClipboard.Call(0); r == 0 {
		return "", false
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(13)
	if h == 0 {
		return "", false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return "", false
	}
	defer pGlobalUnlock.Call(h)
	var u []uint16
	for i := uintptr(0); ; i += 2 {
		c := *(*uint16)(unsafe.Pointer(p + i))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return syscall.UTF16ToString(u), true
}

func setClipText(s string) bool {
	u, _ := syscall.UTF16FromString(s)
	for i := 0; i < 10; i++ {
		if r, _, _ := pOpenClipboard.Call(0); r != 0 {
			break
		}
		time.Sleep(30 * time.Millisecond)
		if i == 9 {
			return false
		}
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := pGlobalAlloc.Call(0x0002, uintptr(len(u)*2)) // GMEM_MOVEABLE
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	for i, c := range u {
		*(*uint16)(unsafe.Pointer(p + uintptr(i)*2)) = c
	}
	pGlobalUnlock.Call(h)
	pSetClipboardData.Call(13, h)
	return true
}

func key(vk uintptr, up bool) {
	var f uintptr
	if up {
		f = 2
	}
	pKeybdEvent.Call(vk, 0, f, 0)
}

func sendToDuet(text string) {
	if text == "" {
		return
	}
	var cur point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&cur)))
	old, hadOld := getClipText()
	if !setClipText(text) {
		return
	}

	h := findDuet()
	if h == 0 {
		launchDuet()
		for i := 0; i < 60 && h == 0; i++ {
			time.Sleep(250 * time.Millisecond)
			h = findDuet()
		}
		if h == 0 {
			return // 메시지는 클립보드에 남겨 둔다
		}
		time.Sleep(time.Duration(cfg.loadWaitMs) * time.Millisecond)
	}

	forceForeground(h)
	time.Sleep(350 * time.Millisecond)
	if cfg.clickInput {
		var r rect
		pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
		x := r.Left + int32(float64(r.Right-r.Left)*cfg.clickX)
		y := r.Bottom - sc(cfg.clickYUp)
		pSetCursorPos.Call(uintptr(x), uintptr(y))
		pMouseEvent.Call(0x0002, 0, 0, 0, 0) // LEFTDOWN
		pMouseEvent.Call(0x0004, 0, 0, 0, 0) // LEFTUP
		time.Sleep(200 * time.Millisecond)
	}
	key(vkControl, false)
	key('V', false)
	key('V', true)
	key(vkControl, true)
	time.Sleep(250 * time.Millisecond)
	key(vkReturn, false)
	key(vkReturn, true)
	time.Sleep(400 * time.Millisecond)

	pSetCursorPos.Call(uintptr(cur.X), uintptr(cur.Y))
	if prevFG != 0 && prevFG != h {
		forceForeground(prevFG)
	}
	if hadOld {
		time.Sleep(300 * time.Millisecond)
		setClipText(old)
	}
}
