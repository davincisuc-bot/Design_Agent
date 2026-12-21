package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

// 보낸 글을 커리어 프로그램(오늘에서 커리어로)으로 넘기기 위한 로컬 수신함.
// 분류는 커리어 페이지가 자기 프로젝트 목록으로 직접 한다 (토큰 0, 분류가 바뀌면 자동 반영).

type inboxItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	TS   int64  `json:"ts"` // ms
}

func inboxPath() string { return filepath.Join(exeDir(), "duet-inbox.json") }

func loadInbox() []inboxItem {
	var items []inboxItem
	if b, err := os.ReadFile(inboxPath()); err == nil {
		json.Unmarshal(b, &items)
	}
	return items
}

// 최근 7일 · 최대 200건만 보관 (페이지가 id로 중복을 걸러서 여러 번 보내도 안전)
func pruneInbox(items []inboxItem) []inboxItem {
	cut := time.Now().Add(-7 * 24 * time.Hour).UnixMilli()
	out := items[:0]
	for _, it := range items {
		if it.TS >= cut {
			out = append(out, it)
		}
	}
	if len(out) > 200 {
		out = out[len(out)-200:]
	}
	return out
}

func saveInbox(items []inboxItem) {
	b, err := json.Marshal(items)
	if err != nil {
		return
	}
	tmp := inboxPath() + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		os.Rename(tmp, inboxPath())
	}
}

func addToInbox(text string) {
	now := time.Now()
	items := loadInbox()
	items = append(items, inboxItem{
		ID:   fmt.Sprintf("%x%04x", now.UnixMilli(), now.Nanosecond()&0xffff),
		Text: text,
		TS:   now.UnixMilli(),
	})
	saveInbox(pruneInbox(items))
}

// syncCareer: 커리어 페이지 창에 수신함을 붙여넣는다. openIfMissing이면 창이 없을 때 연다.
// 성공 여부(창을 찾아 붙여넣었는지)를 돌려준다.
func syncCareer(cfg Config, popupHwnd, mainHwnd uintptr, openIfMissing bool) bool {
	if cfg.CareerTitle == "" {
		return false
	}
	items := pruneInbox(loadInbox())
	if len(items) == 0 {
		return false
	}
	win := findDuet(cfg.CareerTitle, popupHwnd, mainHwnd)
	if win == 0 && openIfMissing && cfg.CareerURL != "" {
		openInChrome(cfg, cfg.CareerURL)
		deadline := time.Now().Add(time.Duration(cfg.LoadWaitMs*2) * time.Millisecond)
		for win == 0 && time.Now().Before(deadline) {
			time.Sleep(200 * time.Millisecond)
			win = findDuet(cfg.CareerTitle, popupHwnd, mainHwnd)
		}
		if win != 0 {
			time.Sleep(3 * time.Second) // 페이지가 데이터를 불러올 시간
		}
	}
	if win == 0 {
		return false
	}
	b, err := json.Marshal(items)
	if err != nil {
		return false
	}
	oldClip, hadClip := getClipText()
	if !setClipText("DUETQ1\n" + string(b)) {
		return false
	}
	forceForeground(win)
	time.Sleep(350 * time.Millisecond)
	if cfg.CareerClick {
		// 페이지 안에 키보드 초점을 주려고 오른쪽 여백(빈 곳)을 한 번 클릭
		var rc RECT
		pGetWindowRect.Call(win, uintptr(unsafe.Pointer(&rc)))
		if rc.Right-rc.Left > 200 && rc.Bottom-rc.Top > 200 {
			clickAt(rc.Right-40, rc.Top+(rc.Bottom-rc.Top)*3/5)
			time.Sleep(120 * time.Millisecond)
		}
	}
	sendPaste()
	time.Sleep(200 * time.Millisecond)
	if hadClip {
		setClipText(oldClip)
	}
	return true
}
