package main

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idEditCtrl = 101
	idSendCmd  = 102

	timerAnimID = 1
)

type ThemePalette struct {
	Dark            bool
	AcrylicTintABGR uint32 // 0xAABBGGRR for SetWindowCompositionAttribute
	GlassFillARGB   uint32 // 0xAARRGGBB overlay tint
	GlassRimARGB    uint32 // 1px inner specular border
	InputBgARGB     uint32 // 0xAARRGGBB (alpha FF)
	InputBgBGR      uint32 // 0x00BBGGRR for WM_CTLCOLOREDIT
	InputBorderARGB uint32
	InputFocusARGB  uint32
	TextBGR         uint32 // 0x00BBGGRR
	MutedBGR        uint32
	PlaceholderBGR  uint32
	PillBgARGB      uint32
	PillTextBGR     uint32
	CloseHoverARGB  uint32
	AccentTopARGB   uint32 // Claude Orange top
	AccentBotARGB   uint32 // Claude Orange bottom
	AccentHoverTop  uint32
	AccentHoverBot  uint32
	AccentPressTop  uint32
	AccentPressBot  uint32
	AccentMutedARGB uint32
	AccentMutedText uint32
}

func getPalette(cfg Config) ThemePalette {
	dark := cfg.Theme == "dark" || (cfg.Theme == "auto" && isSystemDarkMode())

	if dark {
		return ThemePalette{
			Dark:            true,
			AcrylicTintABGR: 0xCC181513, // warm obsidian frosted glass
			GlassFillARGB:   0x281A1715,
			GlassRimARGB:    0x26FFFFFF,
			InputBgARGB:     0xFF25211E,
			InputBgBGR:      0x001E2125,
			InputBorderARGB: 0x22FFFFFF,
			InputFocusARGB:  0xCCFF843D,
			TextBGR:         0x00EEF2F5,
			MutedBGR:        0x008A929A,
			PlaceholderBGR:  0x00727980,
			PillBgARGB:      0x29FF843D,
			PillTextBGR:     0x00428CFF,
			CloseHoverARGB:  0x24FFFFFF,
			AccentTopARGB:   0xFFFF8C42,
			AccentBotARGB:   0xFFFF7066,
			AccentHoverTop:  0xFFFF9B57,
			AccentHoverBot:  0xFFFF7E75,
			AccentPressTop:  0xFFE8732E,
			AccentPressBot:  0xFFE05950,
			AccentMutedARGB: 0xFF3A332F,
			AccentMutedText: 0x00858C94,
		}
	}

	// Warm cream frosted glass + glossy orange-coral accent (matching reference images)
	return ThemePalette{
		Dark:            false,
		AcrylicTintABGR: 0xFFFFFFFF,
		GlassFillARGB:   0xFFFFFFFF, // 흰 배경
		GlassRimARGB:    0xD8FFFFFF,
		InputBgARGB:     0xFFFFFFFF,
		InputBgBGR:      0x00FFFFFF,
		InputBorderARGB: 0xFFE8DFD5,
		InputFocusARGB:  0xE8FF843D,
		TextBGR:         0x00333333, // 80% 검정
		MutedBGR:        0x008A8A8A,
		PlaceholderBGR:  0x00A0A0A0,
		PillBgARGB:      0xFFEFE3D4, // warm beige pill like "Button"
		PillTextBGR:     0x002C5FD9, // #D95F2C
		CloseHoverARGB:  0x18000000,
		AccentTopARGB:   0xFFFF8C42, // #FF8C42 -> #FF7066 glossy gradient
		AccentBotARGB:   0xFFFF7066,
		AccentHoverTop:  0xFFFF9B57,
		AccentHoverBot:  0xFFFF7E75,
		AccentPressTop:  0xFFE8732E,
		AccentPressBot:  0xFFE05950,
		AccentMutedARGB: 0xFFF2E6D8, // warm cream-beige pill when empty
		AccentMutedText: 0x006E747A,
	}
}

type PopupUI struct {
	cfg          Config
	pal          ThemePalette
	mainHwnd     uintptr
	hwnd         uintptr
	editHwnd     uintptr
	origEditProc uintptr
	hTheme       uintptr

	dpi       int
	width     int
	height    int
	targetX   int
	targetY   int
	animStep  int
	animating bool
	sending   bool
	prevHwnd  uintptr

	fontTitle   uintptr
	fontBadge   uintptr
	fontEdit    uintptr
	fontHint    uintptr
	fontBtn     uintptr
	editBgBrush uintptr

	btnRect     RECT
	closeRect   RECT
	headerRect  RECT
	hoverSend   bool
	pressSend   bool
	hoverClose  bool
	hoverGear   bool
	pressGear   bool
	pressBadge  bool
	gearRect    RECT
	badgeRect   RECT
	pressClose  bool
	tracking    bool
	hasText     bool
	pendingText string
}

var globalUI *PopupUI

func (u *PopupUI) scale(px int) int {
	return int(math.Round(float64(px) * float64(u.dpi) / 96.0))
}

func (u *PopupUI) initFontsAndBrushes() {
	u.cleanupFontsAndBrushes()
	u.fontTitle = makeFont("Poppins SemiBold", u.scale(16), 600)
	u.fontBadge = makeFont("Poppins", u.scale(12), 400)
	u.fontEdit = makeFont("Malgun Gothic", u.scale(15), 400)
	u.fontHint = makeFont("Malgun Gothic", u.scale(11), 400)
	u.fontBtn = makeFont("Malgun Gothic", u.scale(13), 600)
	u.editBgBrush, _, _ = pCreateSolidBrush.Call(uintptr(u.pal.InputBgBGR))

	if u.editHwnd != 0 {
		pSendMessageW.Call(u.editHwnd, WM_SETFONT, u.fontEdit, 1)
	}
}

func (u *PopupUI) cleanupFontsAndBrushes() {
	for _, f := range []*uintptr{&u.fontTitle, &u.fontBadge, &u.fontEdit, &u.fontHint, &u.fontBtn, &u.editBgBrush} {
		if *f != 0 {
			pDeleteObject.Call(*f)
			*f = 0
		}
	}
}

const cornerRadius = 16

// 자간: 글자 사이를 살짝 좁힘 (음수 = 좁게)
func (u *PopupUI) letterSpacing() int32 {
	v := -int32(math.Round(0.6 * float64(u.dpi) / 96.0))
	if v == 0 {
		v = -1
	}
	return v
}

func lerpARGB(a, b uint32, t float64) uint32 {
	ch := func(sh uint) uint32 {
		x := float64((a>>sh)&0xFF)*(1-t) + float64((b>>sh)&0xFF)*t
		return uint32(math.Round(x)) << sh
	}
	return ch(24) | ch(16) | ch(8) | ch(0)
}

// 창 자체를 둥근 사각형 모양으로 (Windows 10/11 공통)
func (u *PopupUI) applyRoundRegion() {
	if u.hwnd == 0 {
		return
	}
	d := u.scale(cornerRadius) * 2
	rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(u.width+1), uintptr(u.height+1), uintptr(d), uintptr(d))
	pSetWindowRgn.Call(u.hwnd, rgn, 1)
}

func (u *PopupUI) layout() {
	u.width = u.scale(420)
	u.height = u.scale(176)
	defer u.applyRoundRegion()

	u.headerRect = RECT{0, 0, int32(u.width), int32(u.scale(48))}
	u.badgeRect = RECT{int32(u.scale(12)), int32(u.scale(8)), int32(u.scale(44)), int32(u.scale(40))}
	u.gearRect = RECT{
		Left:   int32(u.width - u.scale(66)),
		Top:    int32(u.scale(12)),
		Right:  int32(u.width - u.scale(42)),
		Bottom: int32(u.scale(36)),
	}
	u.closeRect = RECT{
		Left:   int32(u.width - u.scale(38)),
		Top:    int32(u.scale(12)),
		Right:  int32(u.width - u.scale(14)),
		Bottom: int32(u.scale(36)),
	}
	u.btnRect = RECT{
		Left:   int32(u.width - u.scale(108)),
		Top:    int32(u.height - u.scale(46)),
		Right:  int32(u.width - u.scale(16)),
		Bottom: int32(u.height - u.scale(14)),
	}

	if u.editHwnd != 0 {
		ex := u.scale(20)
		ey := u.scale(54)
		ew := u.width - u.scale(40)
		eh := u.scale(64)
		pMoveWindow.Call(u.editHwnd, uintptr(ex), uintptr(ey), uintptr(ew), uintptr(eh), 1)
	}
}

func (u *PopupUI) create(hInst uintptr) {
	className := utf16Ptr("DuetQuickPopupGlass")
	cursorArrow, _, _ := pLoadCursorW.Call(0, IDC_ARROW)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(popupWndProc),
		HInstance:     hInst,
		HCursor:       cursorArrow,
		LpszClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	u.dpi = 96
	u.pal = getPalette(u.cfg)
	u.layout()

	exStyle := uintptr(WS_EX_TOPMOST | WS_EX_TOOLWINDOW)
	if !u.pal.Dark {
		exStyle |= WS_EX_LAYERED
	}
	u.hwnd, _, _ = pCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("Claude Duet"))),
		WS_POPUP|WS_CLIPCHILDREN|WS_CLIPSIBLINGS,
		0, 0, uintptr(u.width), uintptr(u.height),
		u.mainHwnd, 0, hInst, 0,
	)

	if !u.pal.Dark {
		alpha := u.cfg.Opacity * 255 / 100
		pSetLayeredWindowAttributes.Call(u.hwnd, 0, uintptr(alpha), LWA_ALPHA)
	}

	u.dpi = getWindowDpi(u.hwnd)
	u.layout()
	u.hTheme, _, _ = pOpenThemeData.Call(u.hwnd, uintptr(unsafe.Pointer(utf16Ptr("Window"))))
	applyGlassEffect(u.hwnd, u.pal.Dark, u.pal.AcrylicTintABGR)

	u.editHwnd, _, _ = pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("EDIT"))),
		0,
		WS_CHILD|WS_VISIBLE|ES_LEFT|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN,
		uintptr(u.scale(20)), uintptr(u.scale(54)),
		uintptr(u.width-u.scale(40)), uintptr(u.scale(64)),
		u.hwnd, idEditCtrl, hInst, 0,
	)
	u.origEditProc, _, _ = pSetWindowLongPtrW.Call(u.editHwnd, ^uintptr(3), syscall.NewCallback(editSubclassProc)) // GWLP_WNDPROC = -4
	u.initFontsAndBrushes()
}

func (u *PopupUI) updatePosition() {
	var wa RECT
	pSystemParametersInfoW.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&wa)), 0)
	margin := u.scale(18)
	u.targetX = int(wa.Right) - u.width - margin
	u.targetY = int(wa.Bottom) - u.height - margin
}

func (u *PopupUI) show() {
	u.pal = getPalette(u.cfg)
	u.dpi = getWindowDpi(u.hwnd)
	u.layout()
	u.initFontsAndBrushes()
	applyGlassEffect(u.hwnd, u.pal.Dark, u.pal.AcrylicTintABGR)
	u.updatePosition()

	fg, _, _ := pGetForegroundWindow.Call()
	if fg != u.hwnd && fg != u.mainHwnd {
		u.prevHwnd = fg
	}

	u.hoverSend, u.pressSend = false, false
	u.hoverClose, u.pressClose = false, false
	u.hoverGear, u.pressGear, u.pressBadge = false, false, false
	u.hasText = strings.TrimSpace(getWindowText(u.editHwnd)) != ""

	startY := u.targetY + u.scale(14)
	pSetWindowPos.Call(u.hwnd, HWND_TOPMOST, uintptr(u.targetX), uintptr(startY), uintptr(u.width), uintptr(u.height), SWP_SHOWWINDOW)
	forceForeground(u.hwnd)
	pSetFocus.Call(u.editHwnd)

	u.animStep = 0
	u.animating = true
	pSetTimer.Call(u.hwnd, timerAnimID, 15, 0)
	pInvalidateRect.Call(u.hwnd, 0, 0)
}

func (u *PopupUI) hide() {
	if u.animating {
		pKillTimer.Call(u.hwnd, timerAnimID)
		u.animating = false
	}
	pShowWindow.Call(u.hwnd, SW_HIDE)
}

func (u *PopupUI) toggle() {
	vis, _, _ := pIsWindowVisible.Call(u.hwnd)
	if vis != 0 {
		u.hide()
	} else {
		u.show()
	}
}

func (u *PopupUI) triggerSend() {
	text := getWindowText(u.editHwnd)
	if strings.TrimSpace(text) == "" {
		return
	}
	u.sending = true
	u.hide()
	pSendMessageW.Call(u.editHwnd, 0x000C, 0, uintptr(unsafe.Pointer(utf16Ptr("")))) // WM_SETTEXT = ""
	u.hasText = false

	u.pendingText = text
	pPostMessageW.Call(u.mainHwnd, WM_DO_SEND, 0, 0)
}

func (u *PopupUI) paint(hdcDest uintptr) {
	w, h := u.width, u.height
	if w <= 0 || h <= 0 {
		return
	}

	memDC, _, _ := pCreateCompatibleDC.Call(hdcDest)
	defer pDeleteDC.Call(memDC)

	bmi := BITMAPINFO{
		BmiHeader: BITMAPINFOHEADER{
			BiSize:        uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
			BiWidth:       int32(w),
			BiHeight:      int32(-h), // top-down DIB
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: 0, // BI_RGB
		},
	}
	var bits unsafe.Pointer
	hBmp, _, _ := pCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hBmp == 0 {
		return
	}
	oldBmp, _, _ := pSelectObject.Call(memDC, hBmp)
	defer func() {
		pSelectObject.Call(memDC, oldBmp)
		pDeleteObject.Call(hBmp)
	}()

	var g uintptr
	pGdipCreateFromHDC.Call(memDC, uintptr(unsafe.Pointer(&g)))
	if g != 0 {
		pGdipSetSmoothingMode.Call(g, SmoothingModeAntiAlias)

		// 둥근 창 배경
		cr := u.scale(cornerRadius)
		if u.pal.Dark {
			gdipFillRoundRectSolid(g, 0xFF3A3633, 0, 0, w, h, cr)
			gdipFillRoundRectSolid(g, u.pal.GlassFillARGB, 1, 1, w-2, h-2, cr-1)
		} else {
			// 가장자리로 갈수록 살짝 어두워지는 음영(안쪽 그림자) → 가운데는 흰색
			n := u.scale(9)
			for i := 0; i < n; i++ {
				t := float64(i) / float64(n) // 0=가장 바깥
				k := 1 - (1-t)*(1-t)         // 바깥에서 빠르게 밝아짐
				var c uint32
				if i == 0 {
					c = 0xFFC9CACF // 바깥 1px 테두리
				} else {
					c = lerpARGB(0xFFDCDDE2, 0xFFFFFFFF, k)
				}
				gdipFillRoundRectSolid(g, c, i, i, w-2*i, h-2*i, cr-i)
			}
			gdipFillRoundRectSolid(g, 0xFFFFFFFF, n, n, w-2*n, h-2*n, cr-n)
		}

		// Claude Sparkle badge in header
		badgeSize := u.scale(24)
		bx := u.scale(16)
		by := u.scale(12)
		gdipFillRoundRectGradient(g, u.pal.AccentTopARGB, u.pal.AccentBotARGB, bx, by, badgeSize, badgeSize, u.scale(7))
		drawClaudeSparkle(g, 0xFFFFFFFF, float64(bx)+float64(badgeSize)/2.0, float64(by)+float64(badgeSize)/2.0, float64(u.scale(8)), float64(u.scale(25))/10.0)

		// Hotkey pill badge next to title
		pillX := u.scale(138)
		pillY := u.scale(14)
		pillW := u.scale(72)
		pillH := u.scale(20)
		_, _, _, _ = pillX, pillY, pillW, pillH // 배지 배경 없음: 글자만

		// 설정(톱니) 아이콘
		if u.hoverGear || u.pressGear {
			gx, gy := int(u.gearRect.Left), int(u.gearRect.Top)
			gw, gh := int(u.gearRect.Right-u.gearRect.Left), int(u.gearRect.Bottom-u.gearRect.Top)
			gdipFillRoundRectSolid(g, u.pal.CloseHoverARGB, gx, gy, gw, gh, gw/2)
		}
		{
			cx := float64(u.gearRect.Left+u.gearRect.Right) / 2
			cy := float64(u.gearRect.Top+u.gearRect.Bottom) / 2
			gearColor := uint32(0xFF8A8A8A)
			bgColor := uint32(0xFFFFFFFF)
			if u.hoverGear || u.pressGear {
				bgColor = 0xFFE7E7E7
			}
			if u.pal.Dark {
				bgColor = 0xFF1A1715
			}
			drawGear(g, gearColor, bgColor, cx, cy, float64(u.scale(8)), float64(u.scale(6)), float64(u.scale(3)))
		}

		// Close button hover circle
		if u.hoverClose || u.pressClose {
			cx := int(u.closeRect.Left)
			cy := int(u.closeRect.Top)
			cw := int(u.closeRect.Right - u.closeRect.Left)
			ch := int(u.closeRect.Bottom - u.closeRect.Top)
			gdipFillRoundRectSolid(g, u.pal.CloseHoverARGB, cx, cy, cw, ch, cw/2)
		}

		// Send Pill Button
		sx := int(u.btnRect.Left)
		sy := int(u.btnRect.Top)
		sw := int(u.btnRect.Right - u.btnRect.Left)
		sh := int(u.btnRect.Bottom - u.btnRect.Top)
		sr := sh / 2
		if !u.pal.Dark {
			// 흰 테마: 흰 버튼 + 옅은 회색 테두리
			fill := uint32(0xFFFFFFFF)
			if u.hasText && u.pressSend {
				fill = 0xFFEDEDED
			} else if u.hasText && u.hoverSend {
				fill = 0xFFF6F6F6
			}
			edge := uint32(0xFFE2E2E2)
			if u.hasText {
				edge = 0xFFCFCFCF
			}
			b := u.scale(1)
			gdipFillRoundRectSolid(g, edge, sx, sy, sw, sh, sr)
			gdipFillRoundRectSolid(g, fill, sx+b, sy+b, sw-2*b, sh-2*b, sr-b)
		} else if u.hasText {
			c1, c2 := u.pal.AccentTopARGB, u.pal.AccentBotARGB
			if u.pressSend {
				c1, c2 = u.pal.AccentPressTop, u.pal.AccentPressBot
			} else if u.hoverSend {
				c1, c2 = u.pal.AccentHoverTop, u.pal.AccentHoverBot
			}
			gdipFillRoundRectGradient(g, c1, c2, sx, sy, sw, sh, sr)
			// Glossy inner top highlight like reference Submit button
			gdipFillRoundRectSolid(g, 0x36FFFFFF, sx+u.scale(4), sy+u.scale(2), sw-u.scale(8), sh/2-u.scale(2), sr/2)
		} else {
			gdipFillRoundRectSolid(g, u.pal.AccentMutedARGB, sx, sy, sw, sh, sr)
		}

		// Three orange accent dots in footer (matching reference bottom bar)
		dotSize := u.scale(6)
		dotY := u.height - u.scale(32)
		for i := 0; i < 3; i++ {
			dotX := u.scale(18 + i*12)
			var dotBrush uintptr
			pGdipCreateSolidFill.Call(0xFFFF843D, uintptr(unsafe.Pointer(&dotBrush)))
			if dotBrush != 0 {
				pGdipFillEllipseI.Call(g, dotBrush, uintptr(dotX), uintptr(dotY), uintptr(dotSize), uintptr(dotSize))
				pGdipDeleteBrush.Call(dotBrush)
			}
		}

		pGdipDeleteGraphics.Call(g)
	}

	// Composited Text Rendering (DrawThemeTextEx preserves 32-bit alpha!)
	pSetTextCharacterExtra.Call(memDC, uintptr(u.letterSpacing()))
	defer pSetTextCharacterExtra.Call(memDC, 0)
	theme := u.hTheme
	if !u.pal.Dark {
		theme = 0
	}
	pSetTextCharacterExtra.Call(memDC, 0) // 제목은 기본 자간(조금 넓게)
	titleW := textWidth(memDC, u.fontTitle, "Duet")
	titleRc := RECT{int32(u.scale(48)), int32(u.scale(11)), int32(u.scale(48)) + titleW + 2, int32(u.scale(37))}
	drawCompositedText(memDC, theme, u.fontTitle, "Duet", &titleRc, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX, u.pal.TextBGR)
	pSetTextCharacterExtra.Call(memDC, uintptr(u.letterSpacing()))

	closeRc := u.closeRect
	drawCompositedText(memDC, theme, u.fontTitle, "×", &closeRc, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX, u.pal.MutedBGR)

	btnTextBGR := uint32(0x00FFFFFF)
	if !u.pal.Dark {
		btnTextBGR = u.pal.TextBGR // 흰 테마: 80% 검정
	}
	if !u.hasText {
		btnTextBGR = u.pal.AccentMutedText
		if !u.pal.Dark {
			btnTextBGR = 0x00A0A0A0 // 글이 없을 때: 옅은 회색 글자
		}
	}
	btnRc := u.btnRect
	drawCompositedText(memDC, theme, u.fontBtn, "보내기", &btnRc, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_NOPREFIX, btnTextBGR)

	pBitBlt.Call(hdcDest, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, SRCCOPY)
}

func ptInRect(rc RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func popupWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := globalUI
	if u == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	}

	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		u.paint(hdc)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case WM_TIMER:
		if wParam == timerAnimID && u.animating {
			u.animStep++
			const totalSteps = 7
			t := float64(u.animStep) / float64(totalSteps)
			if t >= 1.0 {
				t = 1.0
				u.animating = false
				pKillTimer.Call(hwnd, timerAnimID)
			}
			// Ease-out cubic
			ease := 1.0 - math.Pow(1.0-t, 3)
			curY := u.targetY + int(math.Round(float64(u.scale(14))*(1.0-ease)))
			pSetWindowPos.Call(hwnd, HWND_TOPMOST, uintptr(u.targetX), uintptr(curY), 0, 0, SWP_NOSIZE|SWP_NOACTIVATE)
			return 0
		}

	case WM_CTLCOLOREDIT:
		if lParam == u.editHwnd {
			pSetTextColor.Call(wParam, uintptr(u.pal.TextBGR))
			pSetBkColor.Call(wParam, uintptr(u.pal.InputBgBGR))
			return u.editBgBrush
		}

	case WM_COMMAND:
		id := uint16(wParam & 0xFFFF)
		code := uint16((wParam >> 16) & 0xFFFF)
		if id == idEditCtrl && code == EN_CHANGE {
			pInvalidateRect.Call(u.editHwnd, 0, 1) // 안내 문구 잔상 지우기
			newHas := strings.TrimSpace(getWindowText(u.editHwnd)) != ""
			if newHas != u.hasText {
				u.hasText = newHas
				pInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&u.btnRect)), 0)
			}
		} else if id == idSendCmd {
			u.triggerSend()
			return 0
		}

	case WM_MOUSEMOVE:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if !u.tracking {
			tme := TRACKMOUSEEVENT{
				CbSize:    uint32(unsafe.Sizeof(TRACKMOUSEEVENT{})),
				DwFlags:   TME_LEAVE,
				HwndTrack: hwnd,
			}
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			u.tracking = true
		}
		hs := ptInRect(u.btnRect, x, y)
		hc := ptInRect(u.closeRect, x, y)
		hg := ptInRect(u.gearRect, x, y)
		hb := ptInRect(u.badgeRect, x, y)
		if hs != u.hoverSend || hc != u.hoverClose || hg != u.hoverGear {
			u.hoverSend = hs
			u.hoverClose = hc
			u.hoverGear = hg
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		if hs || hc || hg || hb {
			cur, _, _ := pLoadCursorW.Call(0, IDC_HAND)
			pSetCursor.Call(cur)
		} else {
			cur, _, _ := pLoadCursorW.Call(0, IDC_ARROW)
			pSetCursor.Call(cur)
		}
		return 0

	case WM_MOUSELEAVE:
		u.tracking = false
		if u.hoverSend || u.hoverClose || u.pressSend || u.pressClose || u.hoverGear || u.pressGear {
			u.hoverSend, u.pressSend = false, false
			u.hoverClose, u.pressClose = false, false
			u.hoverGear, u.pressGear, u.pressBadge = false, false, false
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case WM_LBUTTONDOWN:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if ptInRect(u.btnRect, x, y) {
			u.pressSend = true
			pInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&u.btnRect)), 0)
			return 0
		}
		if ptInRect(u.closeRect, x, y) {
			u.pressClose = true
			pInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&u.closeRect)), 0)
			return 0
		}
		if ptInRect(u.gearRect, x, y) {
			u.pressGear = true
			pInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if ptInRect(u.badgeRect, x, y) {
			u.pressBadge = true
			return 0
		}
		if ptInRect(u.headerRect, x, y) {
			pReleaseCapture.Call()
			pSendMessageW.Call(hwnd, WM_NCLBUTTONDOWN, HTCAPTION, 0)
			return 0
		}
		pSetFocus.Call(u.editHwnd)
		return 0

	case WM_LBUTTONUP:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		wasSend := u.pressSend
		wasClose := u.pressClose
		wasGear, wasBadge := u.pressGear, u.pressBadge
		u.pressSend = false
		u.pressClose = false
		u.pressGear, u.pressBadge = false, false
		pInvalidateRect.Call(hwnd, 0, 0)
		if wasSend && ptInRect(u.btnRect, x, y) {
			u.triggerSend()
			return 0
		}
		if wasClose && ptInRect(u.closeRect, x, y) {
			u.hide()
			return 0
		}
		if wasBadge && ptInRect(u.badgeRect, x, y) {
			u.hide()
			openInChrome(u.cfg, "https://claude.ai/new")
			return 0
		}
		if wasGear && ptInRect(u.gearRect, x, y) {
			u.showSettingsMenu()
			return 0
		}
		return 0

	case WM_ACTIVATE:
		if (wParam&0xFFFF) == WA_INACTIVE && !u.sending {
			u.hide()
		}
		return 0

	case WM_DPICHANGED:
		u.dpi = int(wParam & 0xFFFF)
		u.layout()
		u.initFontsAndBrushes()
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case WM_CLOSE:
		u.hide()
		return 0
	}

	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func editSubclassProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	u := globalUI
	switch msg {
	case WM_KEYDOWN:
		if wParam == 'A' {
			ctrl, _, _ := pGetKeyState.Call(VK_CONTROL)
			if ctrl&0x8000 != 0 { // Ctrl+A: 전체 선택
				// 끝→처음 방향으로 전체 선택: 커서(캐럿)가 맨 앞에 위치
				n, _, _ := pGetWindowTextLengthW.Call(hwnd)
				pSendMessageW.Call(hwnd, 0x00B1, n, 0) // EM_SETSEL(len, 0)
				pSendMessageW.Call(hwnd, 0x00B7, 0, 0) // EM_SCROLLCARET
				return 0
			}
		}
		if wParam == VK_ESCAPE {
			if u != nil {
				u.hide()
			}
			return 0
		}
		if wParam == VK_RETURN {
			shiftState, _, _ := pGetKeyState.Call(VK_SHIFT)
			if (shiftState & 0x8000) == 0 {
				if u != nil {
					pPostMessageW.Call(u.hwnd, WM_COMMAND, idSendCmd, 0)
				}
				return 0
			}
		}

	case WM_CHAR:
		if wParam == 0x01 { // Ctrl+A 가 만드는 문자: 삑 소리 없이 무시
			return 0
		}
		if wParam == VK_RETURN {
			shiftState, _, _ := pGetKeyState.Call(VK_SHIFT)
			if (shiftState & 0x8000) == 0 {
				return 0
			}
		}
	}

	r, _, _ := pCallWindowProcW.Call(u.origEditProc, hwnd, msg, wParam, lParam)

	if msg == WM_PAINT && u != nil {
		txtLen, _, _ := pGetWindowTextLengthW.Call(hwnd)
		if txtLen == 0 {
			hdc, _, _ := pGetDCProc.Call(hwnd)
			if hdc != 0 {
				var rc RECT
				pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
				oldFont, _, _ := pSelectObject.Call(hdc, u.fontEdit)
				pSetBkMode.Call(hdc, TRANSPARENT)
				pSetTextColor.Call(hdc, uintptr(u.pal.PlaceholderBGR))
				pSetTextCharacterExtra.Call(hdc, uintptr(u.letterSpacing()))
				ph := utf16Slice("Claude Duet에게 무엇이든 물어보세요...")
				pDrawTextWProc.Call(hdc, uintptr(unsafe.Pointer(&ph[0])), uintptr(len(ph)-1), uintptr(unsafe.Pointer(&rc)), DT_LEFT|DT_NOPREFIX)
				pSelectObject.Call(hdc, oldFont)
				pReleaseDCProc.Call(hwnd, hdc)
			}
		}
	}
	return r
}

var (
	pGetDCProc     = user32.NewProc("GetDC")
	pReleaseDCProc = user32.NewProc("ReleaseDC")
	pDrawTextWProc = user32.NewProc("DrawTextW")
)

const (
	menuAccountID = 2001
	menuIniID     = 2002
	menuCareerID  = 2003
)

// 설정(톱니) 메뉴
func (u *PopupUI) showSettingsMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	pAppendMenuW.Call(menu, MF_STRING, menuAccountID, uintptr(unsafe.Pointer(utf16Ptr("연결된 Claude 계정 확인 (Chrome에서 열기)"))))
	pAppendMenuW.Call(menu, MF_STRING, menuCareerID, uintptr(unsafe.Pointer(utf16Ptr(fmt.Sprintf("커리어 프로그램에 넘기기 (최근 %d건)", len(pruneInbox(loadInbox())))))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, menuIniID, uintptr(unsafe.Pointer(utf16Ptr("설정 파일 열기 (duet-quick.ini)"))))

	pt := POINT{X: u.gearRect.Left, Y: u.gearRect.Bottom}
	pClientToScreen.Call(u.hwnd, uintptr(unsafe.Pointer(&pt)))
	u.sending = true // 메뉴가 떠 있는 동안 창이 닫히지 않게
	cmd, _, _ := pTrackPopupMenu.Call(menu, TPM_RETURNCMD, uintptr(pt.X), uintptr(pt.Y), 0, u.hwnd, 0)
	u.sending = false
	switch cmd {
	case menuAccountID:
		u.hide()
		openInChrome(u.cfg, "https://claude.ai/settings")
	case menuCareerID:
		u.hide()
		func() {
			if !syncCareer(u.cfg, u.hwnd, 0, true) {
				pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16Ptr("커리어 프로그램 창을 찾지 못했거나 넘길 글이 없어요.\n\nChrome에서 \"오늘에서 커리어로\" 탭을 앞에 띄워 두고 다시 해 주세요."))),
					uintptr(unsafe.Pointer(utf16Ptr("Duet Quick"))), 0x40|0x40000)
			}
		}()
	case menuIniID:
		u.hide()
		openIniFile()
	}
}
