package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Hotkey      byte
	HotkeyLabel string
	URL         string
	TitleMatch  string
	ClickInput  bool
	ClickXRatio float64
	ClickYUp    int
	Browser     string
	LoadWaitMs  int
	Theme       string // "auto", "dark", "light"
	Opacity     int    // 흰 테마 창 불투명도(%)
	AppShortcut string // Duet 앱 바로가기(.lnk) 경로 (비우면 자동으로 찾음)
	CareerSync  bool   // 보낼 때 커리어 프로그램에도 넘기기
	CareerTitle string // 커리어 프로그램 창(탭) 제목에 들어 있는 글자
	CareerURL   string // 커리어 프로그램 주소
	CareerClick bool   // 붙여넣기 전 페이지 오른쪽 여백 클릭
}

func defaultConfig() Config {
	return Config{
		Hotkey:      'D',
		HotkeyLabel: "D",
		URL:         "https://claude.ai/duet",
		TitleMatch:  "Duet",
		ClickInput:  true,
		ClickXRatio: 0.5,
		ClickYUp:    70,
		Browser:     "auto",
		LoadWaitMs:  3500,
		Theme:       "light",
		Opacity:     90,
		CareerSync:  true,
		CareerClick: true,
		CareerTitle: "오늘에서 커리어로",
		CareerURL:   "https://claude.ai/artifact/MeF24dif23gqiZyZtwdZQq",
	}
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func loadConfig() Config {
	cfg := defaultConfig()
	iniPath := filepath.Join(exeDir(), "duet-quick.ini")
	f, err := os.Open(iniPath)
	if err != nil {
		return cfg
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(line[:eq]))
		v := strings.TrimSpace(line[eq+1:])
		switch k {
		case "hotkey":
			if len(v) > 0 {
				ch := strings.ToUpper(v)[0]
				if ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' {
					cfg.Hotkey = ch
					cfg.HotkeyLabel = string(ch)
				}
			}
		case "url":
			if v != "" {
				cfg.URL = v
			}
		case "title_match":
			if v != "" {
				cfg.TitleMatch = v
			}
		case "click_input":
			cfg.ClickInput = v == "1" || strings.EqualFold(v, "true")
		case "click_x_ratio":
			if fval, err := strconv.ParseFloat(v, 64); err == nil && fval >= 0.05 && fval <= 0.95 {
				cfg.ClickXRatio = fval
			}
		case "click_y_up":
			if ival, err := strconv.Atoi(v); err == nil && ival >= 0 {
				cfg.ClickYUp = ival
			}
		case "career_sync":
			cfg.CareerSync = v == "1" || strings.EqualFold(v, "true")
		case "career_click":
			cfg.CareerClick = v == "1" || strings.EqualFold(v, "true")
		case "career_title":
			cfg.CareerTitle = v
		case "career_url":
			cfg.CareerURL = v
		case "app_shortcut":
			cfg.AppShortcut = strings.Trim(v, `"`)
		case "browser":
			lv := strings.ToLower(v)
			if lv == "auto" || lv == "chrome" || lv == "msedge" {
				cfg.Browser = lv
			}
		case "load_wait_ms":
			if ival, err := strconv.Atoi(v); err == nil && ival >= 500 {
				cfg.LoadWaitMs = ival
			}
		case "opacity":
			if ival, err := strconv.Atoi(v); err == nil && ival >= 40 && ival <= 100 {
				cfg.Opacity = ival
			}
		case "theme":
			lv := strings.ToLower(v)
			if lv == "auto" || lv == "dark" || lv == "light" {
				cfg.Theme = lv
			}
		}
	}
	return cfg
}
