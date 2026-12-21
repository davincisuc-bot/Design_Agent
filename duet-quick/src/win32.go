package main

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
)

var (
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW                  = kernel32.NewProc("CreateMutexW")
	pGetLastError                  = kernel32.NewProc("GetLastError")
	pGlobalAlloc                   = kernel32.NewProc("GlobalAlloc")
	pGlobalLock                    = kernel32.NewProc("GlobalLock")
	pGlobalUnlock                  = kernel32.NewProc("GlobalUnlock")
	pGlobalFree                    = kernel32.NewProc("GlobalFree")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pMoveWindow                    = user32.NewProc("MoveWindow")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pRegisterHotKey                = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey              = user32.NewProc("UnregisterHotKey")
	pSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	pCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	pAppendMenuW                   = user32.NewProc("AppendMenuW")
	pTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                   = user32.NewProc("DestroyMenu")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pSetCursor                     = user32.NewProc("SetCursor")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pSetFocus                      = user32.NewProc("SetFocus")
	pGetFocus                      = user32.NewProc("GetFocus")
	pGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pBringWindowToTop              = user32.NewProc("BringWindowToTop")
	pGetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")
	pAttachThreadInput             = user32.NewProc("AttachThreadInput")
	pIsWindow                      = user32.NewProc("IsWindow")
	pIsWindowVisible               = user32.NewProc("IsWindowVisible")
	pIsIconic                      = user32.NewProc("IsIconic")
	pEnumWindows                   = user32.NewProc("EnumWindows")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW               = user32.NewProc("CallWindowProcW")
	pGetKeyState                   = user32.NewProc("GetKeyState")
	pSendInput                     = user32.NewProc("SendInput")
	pSetCursorPos                  = user32.NewProc("SetCursorPos")
	pOpenClipboard                 = user32.NewProc("OpenClipboard")
	pCloseClipboard                = user32.NewProc("CloseClipboard")
	pEmptyClipboard                = user32.NewProc("EmptyClipboard")
	pGetClipboardData              = user32.NewProc("GetClipboardData")
	pSetClipboardData              = user32.NewProc("SetClipboardData")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pTrackMouseEvent               = user32.NewProc("TrackMouseEvent")
	pScreenToClient                = user32.NewProc("ScreenToClient")
	pReleaseCapture                = user32.NewProc("ReleaseCapture")
	pFindWindowW                   = user32.NewProc("FindWindowW")
	pSetWindowCompositionAttribute = user32.NewProc("SetWindowCompositionAttribute")
	pDestroyIcon                   = user32.NewProc("DestroyIcon")
	pCloseHandle                   = kernel32.NewProc("CloseHandle")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pSetWindowRgn                  = user32.NewProc("SetWindowRgn")
	pClientToScreen                = user32.NewProc("ClientToScreen")
	pOpenProcess                   = kernel32.NewProc("OpenProcess")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pQueryFullProcessImageNameW    = kernel32.NewProc("QueryFullProcessImageNameW")
	pSetLayeredWindowAttributes    = user32.NewProc("SetLayeredWindowAttributes")
	pSetTextCharacterExtra         = gdi32.NewProc("SetTextCharacterExtra")
	pCreateRoundRectRgn            = gdi32.NewProc("CreateRoundRectRgn")
	pGetTextExtentPoint32W         = gdi32.NewProc("GetTextExtentPoint32W")
	pAddFontMemResourceEx          = gdi32.NewProc("AddFontMemResourceEx")
	pKeybdEvent                    = user32.NewProc("keybd_event")
	pGetClassNameW                 = user32.NewProc("GetClassNameW")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pBitBlt             = gdi32.NewProc("BitBlt")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")

	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")

	pOpenThemeData   = uxtheme.NewProc("OpenThemeData")
	pCloseThemeData  = uxtheme.NewProc("CloseThemeData")
	pDrawThemeTextEx = uxtheme.NewProc("DrawThemeTextEx")

	pGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	pGdiplusShutdown             = gdiplus.NewProc("GdiplusShutdown")
	pGdipCreateFromHDC           = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipCreateLineBrushI        = gdiplus.NewProc("GdipCreateLineBrushI")
	pGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
	pGdipFillPolygonI            = gdiplus.NewProc("GdipFillPolygonI")
	pGdipFillEllipseI            = gdiplus.NewProc("GdipFillEllipseI")
	pGdipFillRectangleI          = gdiplus.NewProc("GdipFillRectangleI")
	pGdipCreateBitmapFromScan0   = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	pGdipGetImageGraphicsContext = gdiplus.NewProc("GdipGetImageGraphicsContext")
	pGdipCreateHICONFromBitmap   = gdiplus.NewProc("GdipCreateHICONFromBitmap")
	pGdipDisposeImage            = gdiplus.NewProc("GdipDisposeImage")

	pRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	pRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	pRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	ERROR_ALREADY_EXISTS = 183

	WM_DESTROY       = 0x0002
	WM_PAINT         = 0x000F
	WM_CLOSE         = 0x0010
	WM_ACTIVATE      = 0x0006
	WM_KILLFOCUS     = 0x0008
	WM_SETFONT       = 0x0030
	WM_NCHITTEST     = 0x0084
	WM_NCLBUTTONDOWN = 0x00A1
	WM_KEYDOWN       = 0x0100
	WM_CHAR          = 0x0102
	WM_COMMAND       = 0x0111
	WM_TIMER         = 0x0113
	WM_CTLCOLOREDIT  = 0x0133
	WM_MOUSEMOVE     = 0x0200
	WM_LBUTTONDOWN   = 0x0201
	WM_LBUTTONUP     = 0x0202
	WM_RBUTTONUP     = 0x0205
	WM_MOUSELEAVE    = 0x02A3
	WM_HOTKEY        = 0x0312
	WM_DPICHANGED    = 0x02E0
	WM_APP           = 0x8000
	WM_TRAY          = WM_APP + 1

	HTCAPTION = 2

	WA_INACTIVE = 0

	WS_OVERLAPPED   = 0x00000000
	WS_POPUP        = 0x80000000
	WS_CHILD        = 0x40000000
	WS_VISIBLE      = 0x10000000
	WS_CLIPCHILDREN = 0x02000000
	WS_CLIPSIBLINGS = 0x04000000
	WS_VSCROLL      = 0x00200000

	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080
	WS_EX_LAYERED    = 0x00080000
	LWA_ALPHA        = 0x00000002

	ES_LEFT        = 0x0000
	ES_MULTILINE   = 0x0004
	ES_AUTOVSCROLL = 0x0040
	ES_WANTRETURN  = 0x1000

	EN_CHANGE = 0x0300

	SW_HIDE    = 0
	SW_SHOW    = 5
	SW_RESTORE = 9

	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOZORDER   = 0x0004
	SWP_NOACTIVATE = 0x0010
	SWP_SHOWWINDOW = 0x0040

	HWND_TOPMOST = ^uintptr(0) // -1

	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_NOREPEAT = 0x4000

	VK_RETURN  = 0x0D
	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_ESCAPE  = 0x1B

	SPI_GETWORKAREA = 0x0030

	NIM_ADD    = 0x00000000
	NIM_MODIFY = 0x00000001
	NIM_DELETE = 0x00000002

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004

	MF_STRING    = 0x00000000
	MF_SEPARATOR = 0x00000800

	TPM_RIGHTALIGN  = 0x0008
	TPM_BOTTOMALIGN = 0x0020
	TPM_RETURNCMD   = 0x0100

	IDC_ARROW = 32512
	IDC_HAND  = 32649

	GWLP_WNDPROC   = -4
	EM_SETMARGINS  = 0x00D3
	EC_LEFTMARGIN  = 0x0001
	EC_RIGHTMARGIN = 0x0002

	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002

	INPUT_KEYBOARD       = 1
	INPUT_MOUSE          = 0
	KEYEVENTF_KEYUP      = 0x0002
	MOUSEEVENTF_LEFTDOWN = 0x0002
	MOUSEEVENTF_LEFTUP   = 0x0004

	SRCCOPY     = 0x00CC0020
	TRANSPARENT = 1
	OPAQUE      = 2

	DT_LEFT       = 0x00000000
	DT_CENTER     = 0x00000001
	DT_RIGHT      = 0x00000002
	DT_VCENTER    = 0x00000004
	DT_SINGLELINE = 0x00000020
	DT_NOPREFIX   = 0x00000800

	DTT_TEXTCOLOR  = 0x00000001
	DTT_COMPOSITED = 0x00002000

	DWMWA_USE_IMMERSIVE_DARK_MODE  = 20
	DWMWA_WINDOW_CORNER_PREFERENCE = 33
	DWMWA_BORDER_COLOR             = 34
	DWMWCP_ROUND                   = 2

	WCA_ACCENT_POLICY               = 19
	ACCENT_ENABLE_ACRYLICBLURBEHIND = 4

	TME_LEAVE = 0x00000002

	HKEY_CURRENT_USER = 0x80000001
	KEY_READ          = 0x20019

	SmoothingModeAntiAlias = 4
	FillModeWinding        = 1
	WrapModeTileFlipXY     = 3
	PixelFormat32bppARGB   = 0x26200A
)

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type WNDCLASSEXW struct {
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

type MSG struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       POINT
	LPrivate uint32
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type NOTIFYICONDATAW struct {
	CbSize           uint32
	Hwnd             uintptr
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

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]uint32
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type ACCENT_POLICY struct {
	AccentState   uint32
	AccentFlags   uint32
	GradientColor uint32
	AnimationId   uint32
}

type WINDOWCOMPOSITIONATTRIBDATA struct {
	Attribute  uint32
	Data       unsafe.Pointer
	SizeOfData uintptr
}

type DTTOPTS struct {
	DwSize              uint32
	DwFlags             uint32
	CrText              uint32
	CrBorder            uint32
	CrShadow            uint32
	ITextShadowType     int32
	PtShadowOffset      POINT
	IBorderSize         int32
	IFontPropId         int32
	IColorPropId        int32
	IOverlay            int32
	IGlowSize           int32
	PfnDrawTextCallback uintptr
	LParam              uintptr
}

type GdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type MOUSEINPUT struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type INPUT struct {
	Type uint32
	Ki   KEYBDINPUT
	Pad  [8]byte // ensures sizeof(INPUT) == 40 on amd64
}

type MINPUT struct {
	Type uint32
	Mi   MOUSEINPUT // sizeof(INPUT) == 40 on amd64
}

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func utf16Slice(s string) []uint16 {
	u, _ := syscall.UTF16FromString(s)
	return u
}

func enableDpiAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3))
	}
}

func getWindowDpi(hwnd uintptr) int {
	if pGetDpiForWindow.Find() == nil {
		r, _, _ := pGetDpiForWindow.Call(hwnd)
		if r >= 96 {
			return int(r)
		}
	}
	return 96
}

func isSystemDarkMode() bool {
	subkey := utf16Ptr(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	var hKey uintptr
	r, _, _ := pRegOpenKeyExW.Call(HKEY_CURRENT_USER, uintptr(unsafe.Pointer(subkey)), 0, KEY_READ, uintptr(unsafe.Pointer(&hKey)))
	if r != 0 {
		return true
	}
	defer pRegCloseKey.Call(hKey)

	valName := utf16Ptr("AppsUseLightTheme")
	var val uint32
	var valSize uint32 = 4
	var valType uint32
	r, _, _ = pRegQueryValueExW.Call(hKey, uintptr(unsafe.Pointer(valName)), 0, uintptr(unsafe.Pointer(&valType)), uintptr(unsafe.Pointer(&val)), uintptr(unsafe.Pointer(&valSize)))
	if r != 0 {
		return true
	}
	return val == 0
}

func textWidth(hdc, font uintptr, text string) int32 {
	old, _, _ := pSelectObject.Call(hdc, font)
	defer pSelectObject.Call(hdc, old)
	u := utf16Slice(text)
	var sz struct{ CX, CY int32 }
	pGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz.CX
}

func applyGlassEffect(hwnd uintptr, dark bool, tintABGR uint32) {
	// Windows 11 rounded corners + borderless frame
	cornerPref := uint32(DWMWCP_ROUND)
	pDwmSetWindowAttribute.Call(hwnd, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&cornerPref)), 4)

	darkVal := uint32(0)
	if dark {
		darkVal = 1
	}
	pDwmSetWindowAttribute.Call(hwnd, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&darkVal)), 4)

	// Subtle glass border color on Win11
	borderColor := uint32(0x40FFFFFF)
	if dark {
		borderColor = uint32(0x28FFFFFF)
	} else {
		borderColor = uint32(0x60D4CFC9)
	}
	pDwmSetWindowAttribute.Call(hwnd, DWMWA_BORDER_COLOR, uintptr(unsafe.Pointer(&borderColor)), 4)

	// Windows 10/11 Acrylic Blur Behind (흰 테마는 불투명 흰색이라 사용 안 함)
	if dark && pSetWindowCompositionAttribute.Find() == nil {
		policy := ACCENT_POLICY{
			AccentState:   ACCENT_ENABLE_ACRYLICBLURBEHIND,
			AccentFlags:   2,
			GradientColor: tintABGR,
		}
		data := WINDOWCOMPOSITIONATTRIBDATA{
			Attribute:  WCA_ACCENT_POLICY,
			Data:       unsafe.Pointer(&policy),
			SizeOfData: unsafe.Sizeof(policy),
		}
		pSetWindowCompositionAttribute.Call(hwnd, uintptr(unsafe.Pointer(&data)))
	}
}

func gdiplusStartup() uintptr {
	var token uintptr
	input := GdiplusStartupInput{GdiplusVersion: 1}
	pGdiplusStartup.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&input)), 0)
	return token
}

func gdiplusShutdown(token uintptr) {
	if token != 0 {
		pGdiplusShutdown.Call(token)
	}
}

// roundRectPoints generates a smooth rounded-rectangle polygon for GdipFillPolygonI
func roundRectPoints(x, y, w, h, r int) []POINT {
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	if r <= 0 {
		return []POINT{
			{int32(x), int32(y)},
			{int32(x + w), int32(y)},
			{int32(x + w), int32(y + h)},
			{int32(x), int32(y + h)},
		}
	}
	const segs = 10
	pts := make([]POINT, 0, (segs+1)*4)
	corners := []struct {
		cx, cy float64
		start  float64
	}{
		{float64(x + w - r), float64(y + r), -math.Pi / 2},
		{float64(x + w - r), float64(y + h - r), 0},
		{float64(x + r), float64(y + h - r), math.Pi / 2},
		{float64(x + r), float64(y + r), math.Pi},
	}
	for _, c := range corners {
		for i := 0; i <= segs; i++ {
			a := c.start + (math.Pi/2)*float64(i)/float64(segs)
			px := int32(math.Round(c.cx + float64(r)*math.Cos(a)))
			py := int32(math.Round(c.cy + float64(r)*math.Sin(a)))
			pts = append(pts, POINT{px, py})
		}
	}
	return pts
}

func gdipFillRoundRect(g uintptr, brush uintptr, x, y, w, h, r int) {
	pts := roundRectPoints(x, y, w, h, r)
	pGdipFillPolygonI.Call(g, brush, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), FillModeWinding)
}

func gdipFillRoundRectSolid(g uintptr, argb uint32, x, y, w, h, r int) {
	var brush uintptr
	pGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer pGdipDeleteBrush.Call(brush)
	gdipFillRoundRect(g, brush, x, y, w, h, r)
}

func gdipFillRoundRectGradient(g uintptr, argb1, argb2 uint32, x, y, w, h, r int) {
	pt1 := POINT{int32(x), int32(y)}
	pt2 := POINT{int32(x + w), int32(y + h)}
	var brush uintptr
	pGdipCreateLineBrushI.Call(uintptr(unsafe.Pointer(&pt1)), uintptr(unsafe.Pointer(&pt2)), uintptr(argb1), uintptr(argb2), WrapModeTileFlipXY, uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		gdipFillRoundRectSolid(g, argb1, x, y, w, h, r)
		return
	}
	defer pGdipDeleteBrush.Call(brush)
	gdipFillRoundRect(g, brush, x, y, w, h, r)
}

// drawClaudeSparkle draws a crisp 4-point/8-ray Claude-inspired starburst emblem
func drawClaudeSparkle(g uintptr, argb uint32, cx, cy, outerR, innerR float64) {
	var brush uintptr
	pGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer pGdipDeleteBrush.Call(brush)

	const points = 8
	pts := make([]POINT, points*2)
	for i := 0; i < points*2; i++ {
		angle := -math.Pi/2 + float64(i)*math.Pi/float64(points)
		r := outerR
		if i%2 == 1 {
			r = innerR
		} else if i%4 == 2 {
			r = outerR * 0.78
		}
		pts[i] = POINT{
			X: int32(math.Round(cx + r*math.Cos(angle))),
			Y: int32(math.Round(cy + r*math.Sin(angle))),
		}
	}
	pGdipFillPolygonI.Call(g, brush, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), FillModeWinding)
}

func createClaudeTrayIcon() uintptr {
	const size = 32
	var bmp uintptr
	pGdipCreateBitmapFromScan0.Call(size, size, 0, PixelFormat32bppARGB, 0, uintptr(unsafe.Pointer(&bmp)))
	if bmp == 0 {
		return 0
	}
	defer pGdipDisposeImage.Call(bmp)

	var g uintptr
	pGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&g)))
	if g == 0 {
		return 0
	}
	defer pGdipDeleteGraphics.Call(g)

	pGdipSetSmoothingMode.Call(g, SmoothingModeAntiAlias)
	gdipFillRoundRectGradient(g, 0xFFFF8C42, 0xFFFF7066, 1, 1, 30, 30, 8)
	drawClaudeSparkle(g, 0xFFFFFFFF, 16, 16, 10.5, 3.2)

	var hicon uintptr
	pGdipCreateHICONFromBitmap.Call(bmp, uintptr(unsafe.Pointer(&hicon)))
	return hicon
}

func makeFont(name string, heightPx int, weight int) uintptr {
	return func() uintptr {
		h, _, _ := pCreateFontW.Call(
			uintptr(int32(-heightPx)),
			0, 0, 0,
			uintptr(weight),
			0, 0, 0,
			1, // DEFAULT_CHARSET
			0, 0,
			5, // CLEARTYPE_QUALITY
			0,
			uintptr(unsafe.Pointer(utf16Ptr(name))),
		)
		return h
	}()
}

func drawCompositedText(hdc, hTheme, hFont uintptr, text string, rect *RECT, flags uint32, colorBGR uint32) {
	oldFont, _, _ := pSelectObject.Call(hdc, hFont)
	defer pSelectObject.Call(hdc, oldFont)

	u := utf16Slice(text)
	if len(u) <= 1 {
		return
	}
	if hTheme != 0 {
		opts := DTTOPTS{
			DwSize:  uint32(unsafe.Sizeof(DTTOPTS{})),
			DwFlags: DTT_TEXTCOLOR | DTT_COMPOSITED,
			CrText:  colorBGR,
		}
		pDrawThemeTextEx.Call(
			hTheme,
			hdc,
			0, 0,
			uintptr(unsafe.Pointer(&u[0])),
			uintptr(len(u)-1),
			uintptr(flags),
			uintptr(unsafe.Pointer(rect)),
			uintptr(unsafe.Pointer(&opts)),
		)
		return
	}
	// Fallback if visual styles disabled
	pSetBkMode.Call(hdc, TRANSPARENT)
	pSetTextColor.Call(hdc, uintptr(colorBGR))
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(rect)), uintptr(flags))
}

// drawGear: 톱니바퀴 아이콘 (톱니 8개 + 가운데 구멍)
func drawGear(g uintptr, argb, holeARGB uint32, cx, cy, outerR, innerR, holeR float64) {
	var brush uintptr
	pGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer pGdipDeleteBrush.Call(brush)
	const teeth = 8
	const steps = 4 // 톱니 하나당 점 4개: 안-밖-밖-안
	pts := make([]POINT, 0, teeth*steps)
	for i := 0; i < teeth; i++ {
		base := float64(i) * 2 * math.Pi / teeth
		half := math.Pi / teeth
		for j, a := range []float64{base - half*0.55, base - half*0.30, base + half*0.30, base + half*0.55} {
			r := innerR
			if j == 1 || j == 2 {
				r = outerR
			}
			pts = append(pts, POINT{int32(math.Round(cx + r*math.Cos(a))), int32(math.Round(cy + r*math.Sin(a)))})
		}
		// 다음 톱니까지 안쪽 원을 따라 잇기
		a := base + half
		pts = append(pts, POINT{int32(math.Round(cx + innerR*math.Cos(a))), int32(math.Round(cy + innerR*math.Sin(a)))})
	}
	pGdipFillPolygonI.Call(g, brush, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), FillModeWinding)
	var hole uintptr
	pGdipCreateSolidFill.Call(uintptr(holeARGB), uintptr(unsafe.Pointer(&hole)))
	if hole != 0 {
		d := int(math.Round(holeR * 2))
		pGdipFillEllipseI.Call(g, hole, uintptr(int(math.Round(cx-holeR))), uintptr(int(math.Round(cy-holeR))), uintptr(d), uintptr(d))
		pGdipDeleteBrush.Call(hole)
	}
}
