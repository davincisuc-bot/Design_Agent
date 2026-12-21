package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func getWindowText(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func findDuet(titleMatch string, exclude1, exclude2 uintptr) uintptr {
	var found uintptr
	needle := strings.ToLower(titleMatch)
	cb := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		if hwnd == exclude1 || hwnd == exclude2 {
			return 1
		}
		vis, _, _ := pIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		cls := make([]uint16, 64)
		pGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), 64)
		if syscall.UTF16ToString(cls) != "Chrome_WidgetWin_1" {
			return 1
		}
		// Claude 데스크톱 앱(Claude Code 등)도 같은 창 종류라서, 실제 프로그램이 Chrome/Edge인지 확인
		if !isBrowserProcess(hwnd) {
			return 1
		}
		title := getWindowText(hwnd)
		if title == "" {
			return 1
		}
		if strings.Contains(strings.ToLower(title), needle) {
			found = hwnd
			return 0
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return found
}

func browserPath(pref string) string {
	chromeCandidates := []string{
		filepath.Join(os.Getenv("ProgramFiles"), `Google\Chrome\Application\chrome.exe`),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Google\Chrome\Application\chrome.exe`),
		filepath.Join(os.Getenv("LocalAppData"), `Google\Chrome\Application\chrome.exe`),
	}
	edgeCandidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("ProgramFiles"), `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(os.Getenv("LocalAppData"), `Microsoft\Edge\Application\msedge.exe`),
	}

	var list []string
	switch pref {
	case "chrome":
		list = chromeCandidates
	case "msedge":
		list = edgeCandidates
	default:
		list = append(chromeCandidates, edgeCandidates...)
	}

	for _, p := range list {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func launchDuet(cfg Config, exclude1, exclude2 uintptr) uintptr {
	if lnk := findDuetShortcut(cfg); lnk != "" {
		// Chrome에서 만든 Duet 앱 바로가기: 작업 표시줄 고정 시에도 Duet 아이콘 유지
		c := exec.Command("cmd", "/c", "start", "", lnk)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if c.Run() != nil {
			return 0
		}
	} else {
		bin := browserPath(cfg.Browser)
		if bin == "" {
			return 0
		}
		cmd := exec.Command(bin, "--app="+cfg.URL)
		if err := cmd.Start(); err != nil {
			return 0
		}
	}
	deadline := time.Now().Add(time.Duration(cfg.LoadWaitMs) * time.Millisecond)
	for time.Now().Before(deadline) {
		time.Sleep(150 * time.Millisecond)
		if h := findDuet(cfg.TitleMatch, exclude1, exclude2); h != 0 {
			time.Sleep(600 * time.Millisecond)
			return h
		}
	}
	return findDuet(cfg.TitleMatch, exclude1, exclude2)
}

func forceForeground(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	iconic, _, _ := pIsIconic.Call(hwnd)
	if iconic != 0 {
		pShowWindow.Call(hwnd, SW_RESTORE)
	}
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == hwnd {
		return
	}
	pKeybdEvent.Call(0x87, 0, 0, 0) // VK_F24 down/up
	pKeybdEvent.Call(0x87, 0, 2, 0)
	var fgTid, targetTid uintptr
	if fg != 0 {
		fgTid, _, _ = pGetWindowThreadProcessId.Call(fg, 0)
	}
	targetTid, _, _ = pGetWindowThreadProcessId.Call(hwnd, 0)

	if fgTid != 0 && targetTid != 0 && fgTid != targetTid {
		pAttachThreadInput.Call(fgTid, targetTid, 1)
		pSetForegroundWindow.Call(hwnd)
		pBringWindowToTop.Call(hwnd)
		pAttachThreadInput.Call(fgTid, targetTid, 0)
	} else {
		pSetForegroundWindow.Call(hwnd)
		pBringWindowToTop.Call(hwnd)
	}
}

func getClipText() (string, bool) {
	ok, _, _ := pOpenClipboard.Call(0)
	if ok == 0 {
		return "", false
	}
	defer pCloseClipboard.Call()

	h, _, _ := pGetClipboardData.Call(CF_UNICODETEXT)
	if h == 0 {
		return "", false
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return "", false
	}
	defer pGlobalUnlock.Call(h)

	// Read null-terminated UTF-16 string safely
	var u []uint16
	for i := uintptr(0); i < 1<<20; i++ {
		ch := *(*uint16)(unsafe.Pointer(ptr + i*2))
		if ch == 0 {
			break
		}
		u = append(u, ch)
	}
	return syscall.UTF16ToString(u), true
}

func setClipText(text string) bool {
	u := utf16Slice(text)
	byteLen := uintptr(len(u) * 2)
	hMem, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE, byteLen)
	if hMem == 0 {
		return false
	}
	ptr, _, _ := pGlobalLock.Call(hMem)
	if ptr == 0 {
		pGlobalFree.Call(hMem)
		return false
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u))
	copy(dst, u)
	pGlobalUnlock.Call(hMem)

	ok, _, _ := pOpenClipboard.Call(0)
	if ok == 0 {
		pGlobalFree.Call(hMem)
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	r, _, _ := pSetClipboardData.Call(CF_UNICODETEXT, hMem)
	if r == 0 {
		pGlobalFree.Call(hMem)
		return false
	}
	return true
}

func sendKey(vk uint16, up bool) {
	var flags uint32
	if up {
		flags = KEYEVENTF_KEYUP
	}
	inp := INPUT{
		Type: INPUT_KEYBOARD,
		Ki: KEYBDINPUT{
			WVk:     vk,
			DwFlags: flags,
		},
	}
	pSendInput.Call(1, uintptr(unsafe.Pointer(&inp)), unsafe.Sizeof(inp))
}

func sendPaste() {
	inps := [4]INPUT{
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: VK_CONTROL}},
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: 'V'}},
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: 'V', DwFlags: KEYEVENTF_KEYUP}},
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: VK_CONTROL, DwFlags: KEYEVENTF_KEYUP}},
	}
	pSendInput.Call(4, uintptr(unsafe.Pointer(&inps[0])), unsafe.Sizeof(inps[0]))
}

func sendEnter() {
	inps := [2]INPUT{
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: VK_RETURN}},
		{Type: INPUT_KEYBOARD, Ki: KEYBDINPUT{WVk: VK_RETURN, DwFlags: KEYEVENTF_KEYUP}},
	}
	pSendInput.Call(2, uintptr(unsafe.Pointer(&inps[0])), unsafe.Sizeof(inps[0]))
}

func clickAt(x, y int32) {
	pSetCursorPos.Call(uintptr(x), uintptr(y))
	time.Sleep(25 * time.Millisecond)
	inps := [2]MINPUT{
		{Type: INPUT_MOUSE, Mi: MOUSEINPUT{DwFlags: MOUSEEVENTF_LEFTDOWN}},
		{Type: INPUT_MOUSE, Mi: MOUSEINPUT{DwFlags: MOUSEEVENTF_LEFTUP}},
	}
	pSendInput.Call(2, uintptr(unsafe.Pointer(&inps[0])), unsafe.Sizeof(inps[0]))
}

func sendToDuet(cfg Config, text string, prevHwnd, popupHwnd, mainHwnd uintptr) {
	if strings.TrimSpace(text) == "" {
		return
	}
	addToInbox(text)
	duet := findDuet(cfg.TitleMatch, popupHwnd, mainHwnd)
	if duet == 0 {
		duet = launchDuet(cfg, popupHwnd, mainHwnd)
	}
	if duet == 0 {
		setClipText(text)
		pMessageBoxW.Call(0,
			uintptr(unsafe.Pointer(utf16Ptr("Chrome에서 Duet 창(claude.ai/duet)을 찾지 못했어요.\n\n보내려던 글은 클립보드에 복사해 두었으니 Duet 창에 붙여넣기(Ctrl+V) 해 주세요.\n\nDuet 창 제목에 \""+cfg.TitleMatch+"\"이 없다면 duet-quick.ini의 title_match 값을 창 제목에 맞게 바꿔 주세요."))),
			uintptr(unsafe.Pointer(utf16Ptr("Duet Quick"))), 0x40|0x40000) // MB_ICONINFORMATION | MB_TOPMOST
		return
	}

	stampDuetWindow(cfg, duet)
	oldClip, hadClip := getClipText()
	if !setClipText(text) {
		return
	}

	forceForeground(duet)
	time.Sleep(300 * time.Millisecond)

	if cfg.ClickInput {
		var rc RECT
		pGetWindowRect.Call(duet, uintptr(unsafe.Pointer(&rc)))
		w := float64(rc.Right - rc.Left)
		cx := rc.Left + int32(w*cfg.ClickXRatio)
		cy := rc.Bottom - int32(cfg.ClickYUp)
		if cy > rc.Top+20 {
			clickAt(cx, cy)
			time.Sleep(70 * time.Millisecond)
		}
	}

	sendPaste()
	time.Sleep(90 * time.Millisecond)
	sendEnter()
	time.Sleep(130 * time.Millisecond)

	if hadClip {
		setClipText(oldClip)
	}

	// 커리어 프로그램이 Chrome에 열려 있으면 바로 넘김 (분류는 페이지가 함)
	if cfg.CareerSync {
		time.Sleep(250 * time.Millisecond)
		syncCareer(cfg, popupHwnd, mainHwnd, false)
	}

	if prevHwnd != 0 && prevHwnd != popupHwnd && prevHwnd != mainHwnd {
		if valid, _, _ := pIsWindow.Call(prevHwnd); valid != 0 {
			forceForeground(prevHwnd)
		}
	}
}

// openInChrome: Chrome의 일반 탭으로 주소를 연다 (없으면 기본 브라우저)
func openInChrome(cfg Config, url string) {
	pref := cfg.Browser
	if pref == "auto" {
		pref = "chrome"
	}
	bin := browserPath(pref)
	if bin == "" {
		bin = browserPath("auto")
	}
	if bin != "" {
		if exec.Command(bin, url).Start() == nil {
			return
		}
	}
	c := exec.Command("cmd", "/c", "start", "", url)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	c.Run()
}

// openIniFile: 설정 파일을 메모장으로 연다
func openIniFile() {
	exec.Command("notepad.exe", filepath.Join(exeDir(), "duet-quick.ini")).Start()
}

// isBrowserProcess: 창을 만든 프로그램이 chrome.exe 또는 msedge.exe 인지
func isBrowserProcess(hwnd uintptr) bool {
	var pid uint32
	pGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return false
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	r, _, _ := pQueryFullProcessImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return false
	}
	name := strings.ToLower(filepath.Base(syscall.UTF16ToString(buf[:n])))
	return name == "chrome.exe" || name == "msedge.exe"
}

// findDuetShortcut: Chrome/Edge에서 만든 Duet 앱 바로가기(.lnk)를 찾는다.
// duet-quick.ini 의 app_shortcut 이 있으면 그것을 쓴다.
func findDuetShortcut(cfg Config) string {
	if cfg.AppShortcut != "" {
		if _, err := os.Stat(cfg.AppShortcut); err == nil {
			return cfg.AppShortcut
		}
	}
	programs := filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)
	dirs := []string{
		filepath.Join(programs, "Chrome Apps"),
		filepath.Join(programs, "Chrome 앱"),
		programs, // Edge 앱 바로가기
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop"),
		filepath.Join(os.Getenv("OneDrive"), "Desktop"),
		filepath.Join(os.Getenv("OneDrive"), "바탕 화면"),
	}
	needle := strings.ToLower(cfg.TitleMatch)
	for _, d := range dirs {
		if !filepath.IsAbs(d) { // 환경 변수가 비어 있으면 건너뜀
			continue
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := strings.ToLower(e.Name())
			if e.IsDir() || !strings.HasSuffix(name, ".lnk") {
				continue
			}
			// 이 프로그램(Duet Quick) 바로가기는 제외
			if strings.Contains(name, needle) && !strings.Contains(name, "quick") {
				return filepath.Join(d, e.Name())
			}
		}
	}
	return ""
}
