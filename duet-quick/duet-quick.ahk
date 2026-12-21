#Requires AutoHotkey v2.0
#SingleInstance Force
CoordMode "Mouse", "Screen"

; ============ 설정 (필요하면 여기만 고치세요) ============
HOTKEY_OPEN   := "^!d"                    ; 입력창 호출 단축키 (Ctrl+Alt+D)
DUET_URL      := "https://claude.ai/duet" ; Duet 주소
TITLE_MATCH   := "Duet"                   ; Duet 창 제목에 들어 있는 글자
BROWSER_EXES  := ["msedge.exe", "chrome.exe"]
LAUNCH_CMD    := 'msedge.exe --app=' DUET_URL  ; Duet 창이 없을 때 여는 명령
CLICK_INPUT   := true   ; 붙여넣기 전에 Duet 입력칸을 클릭할지 (창 맨 아래 쪽)
CLICK_X_RATIO := 0.5    ; 클릭 위치: 창 가로 비율
CLICK_Y_UP    := 70     ; 클릭 위치: 창 아래쪽에서 위로 몇 px
LOAD_WAIT_MS  := 3500   ; 새로 열었을 때 페이지 로딩 대기
; =========================================================

global g := ""
global edt := ""

Hotkey HOTKEY_OPEN, ToggleQuick
TrayTip "Duet Quick 실행 중", "단축키: " HOTKEY_OPEN

ToggleQuick(*) {
    global g
    if IsObject(g) {
        CloseQuick()
        return
    }
    ShowQuick()
}

ShowQuick() {
    global g, edt
    g := Gui("-Caption +AlwaysOnTop +ToolWindow +Border", "Duet Quick")
    g.BackColor := "1F1E1D"
    g.SetFont("s9 c9A9890", "Segoe UI")
    g.AddText("x14 y10 w372", "Duet에게 보내기  ·  Enter 전송  ·  Shift+Enter 줄바꿈  ·  Esc 취소")
    g.SetFont("s11 cF5F4EE", "Segoe UI")
    edt := g.AddEdit("x14 y34 w372 h86 Multi Background2B2A28 -E0x200")
    MonitorGetWorkArea(, &l, &t, &r, &b)
    g.Show("w400 h134 x" (r - 412) " y" (b - 146))
    edt.Focus()
}

CloseQuick() {
    global g
    if IsObject(g) {
        g.Destroy()
        g := ""
    }
}

FindDuet() {
    for hwnd in WinGetList() {
        title := WinGetTitle(hwnd)
        if !InStr(title, TITLE_MATCH)
            continue
        exe := WinGetProcessName(hwnd)
        for b in BROWSER_EXES
            if (exe = b)
                return hwnd
    }
    return 0
}

SendToDuet() {
    global edt
    text := Trim(edt.Value, " `t`r`n")
    CloseQuick()
    if (text = "")
        return

    prev := WinExist("A")
    MouseGetPos &mx, &my
    saved := ClipboardAll()
    A_Clipboard := text

    hwnd := FindDuet()
    if !hwnd {
        Run LAUNCH_CMD
        if WinWait(TITLE_MATCH, , 15)
            hwnd := FindDuet()
        Sleep LOAD_WAIT_MS
    }
    if !hwnd {
        MsgBox "Duet 창을 찾지 못했습니다.`n메시지는 클립보드에 복사해 두었습니다.", "Duet Quick"
        return
    }

    WinActivate hwnd
    WinWaitActive hwnd, , 3
    Sleep 250
    if CLICK_INPUT {
        WinGetPos &x, &y, &w, &h, hwnd
        Click Integer(x + w * CLICK_X_RATIO), Integer(y + h - CLICK_Y_UP)
        Sleep 200
    }
    Send "^v"
    Sleep 200
    Send "{Enter}"
    Sleep 300

    MouseMove mx, my, 0
    if (prev && WinExist("ahk_id " prev))
        WinActivate "ahk_id " prev
    A_Clipboard := saved
}

#HotIf IsObject(g) && WinActive("ahk_id " g.Hwnd)
$Enter::SendToDuet()
$+Enter::EditPaste("`r`n", edt)
Esc::CloseQuick()
#HotIf
