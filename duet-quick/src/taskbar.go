package main

import (
	"os"
	"syscall"
	"unsafe"
)

// Duet 창(Chrome 창)에 별도의 작업 표시줄 정체성을 붙인다.
// Chrome --app 창은 Chrome과 같은 앱으로 취급돼서 고정하면 Chrome 아이콘이 되므로,
// 앱 ID / 다시 실행 명령 / 이름 / 아이콘을 직접 지정해 "Claude Duet"으로 고정되게 한다.

var (
	ole32                        = syscall.NewLazyDLL("ole32.dll")
	pCoInitializeEx              = ole32.NewProc("CoInitializeEx")
	pSHGetPropertyStoreForWindow = shell32.NewProc("SHGetPropertyStoreForWindow")
)

type guid struct {
	Data1        uint32
	Data2, Data3 uint16
	Data4        [8]byte
}

type propertyKey struct {
	Fmtid guid
	Pid   uint32
}

type propVariant struct {
	Vt       uint16
	r1, r2   uint16
	r3       uint16
	Val      uintptr
	Reserved uintptr
}

var (
	iidIPropertyStore = guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	fmtAppUserModel   = guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}
)

const (
	pidRelaunchCommand     = 2
	pidRelaunchIcon        = 3
	pidRelaunchDisplayName = 4
	pidAppID               = 5

	duetAppID = "Claude.Duet.QuickPin"
)

var stamped = map[uintptr]bool{}

func comInit() {
	pCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
}

func setWindowStrings(hwnd uintptr, props [][2]any) bool {
	if pSHGetPropertyStoreForWindow.Find() != nil {
		return false
	}
	var store uintptr
	hr, _, _ := pSHGetPropertyStoreForWindow.Call(hwnd, uintptr(unsafe.Pointer(&iidIPropertyStore)), uintptr(unsafe.Pointer(&store)))
	if int32(hr) < 0 || store == 0 {
		return false
	}
	vtbl := *(*[8]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(store))))
	defer syscall.SyscallN(vtbl[2], store) // Release
	ok := true
	for _, p := range props {
		key := propertyKey{fmtAppUserModel, p[0].(uint32)}
		s := utf16Ptr(p[1].(string))
		pv := propVariant{Vt: 31, Val: uintptr(unsafe.Pointer(s))}                                               // VT_LPWSTR
		r, _, _ := syscall.SyscallN(vtbl[6], store, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&pv))) // SetValue
		if int32(r) < 0 {
			ok = false
		}
	}
	syscall.SyscallN(vtbl[7], store) // Commit
	return ok
}

// stampDuetWindow: 한 번만 정체성을 붙인다. 고정한 아이콘을 누르면 Chrome 앱 창으로 Duet이 열린다.
func stampDuetWindow(cfg Config, hwnd uintptr) {
	if hwnd == 0 || stamped[hwnd] {
		return
	}
	if valid, _, _ := pIsWindow.Call(hwnd); valid == 0 {
		return
	}
	bin := browserPath(cfg.Browser)
	if bin == "" {
		return
	}
	exe, _ := os.Executable()
	relaunch := `"` + bin + `" --app=` + cfg.URL
	ok := setWindowStrings(hwnd, [][2]any{
		{uint32(pidRelaunchCommand), relaunch},
		{uint32(pidRelaunchDisplayName), "Claude Duet"},
		{uint32(pidRelaunchIcon), exe + ",0"},
		{uint32(pidAppID), duetAppID}, // 앱 ID는 마지막에
	})
	if ok {
		stamped[hwnd] = true
	}
}

// 몇 초마다 열려 있는 Duet 창을 찾아 정체성을 붙인다 (직접 연 Duet 창도 포함)
func stampOpenDuetWindows(cfg Config, exclude1, exclude2 uintptr) {
	for h := range stamped {
		if valid, _, _ := pIsWindow.Call(h); valid == 0 {
			delete(stamped, h)
		}
	}
	stampDuetWindow(cfg, findDuet(cfg.TitleMatch, exclude1, exclude2))
}
