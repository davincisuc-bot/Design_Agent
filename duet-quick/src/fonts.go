package main

import (
	"embed"
	"unsafe"
)

// Poppins (SIL Open Font License, fonts/OFL.txt) — 설치 없이 이 프로그램 안에서만 사용
//
//go:embed fonts/*.ttf
var fontFS embed.FS

var fontData [][]byte // 등록한 동안 메모리에 유지

func loadEmbeddedFonts() {
	entries, err := fontFS.ReadDir("fonts")
	if err != nil {
		return
	}
	for _, e := range entries {
		b, err := fontFS.ReadFile("fonts/" + e.Name())
		if err != nil || len(b) == 0 {
			continue
		}
		fontData = append(fontData, b)
		var n uint32
		pAddFontMemResourceEx.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, uintptr(unsafe.Pointer(&n)))
	}
}
