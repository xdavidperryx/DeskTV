package main

import (
	"syscall"
	"unsafe"
)

func preference(name string, fallback uint32) uint32 {
	var data uint32
	size := uint32(4)
	r, _, _ := syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW").Call(^uintptr(0x7ffffffe), uintptr(unsafe.Pointer(wide(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))), uintptr(unsafe.Pointer(wide(name))), 16, 0, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return fallback
	}
	return data
}
func acrylic(w uintptr, dark bool) bool {
	dwm := syscall.NewLazyDLL("dwmapi.dll")
	set := func(key uintptr, value int32) bool {
		r, _, _ := dwm.NewProc("DwmSetWindowAttribute").Call(w, key, uintptr(unsafe.Pointer(&value)), 4)
		return int32(r) >= 0
	}
	set(33, 2)
	if dark {
		set(20, 1)
	} else {
		set(20, 0)
	}
	if preference("EnableTransparency", 1) == 0 {
		return false
	}
	var hc struct {
		Size, Flags uint32
		Scheme      uintptr
	}
	hc.Size = uint32(unsafe.Sizeof(hc))
	u.NewProc("SystemParametersInfoW").Call(0x42, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0)
	if hc.Flags&1 != 0 || !set(38, 3) {
		return false
	}
	margins := [4]int32{-1, -1, -1, -1}
	r, _, _ := dwm.NewProc("DwmExtendFrameIntoClientArea").Call(w, uintptr(unsafe.Pointer(&margins)))
	if int32(r) < 0 {
		set(38, 1)
		return false
	}
	return true
}

type rect struct{ L, T, R, B int32 }

var theme = syscall.NewLazyDLL("uxtheme.dll")

func rgb(c uintptr) uint32 { return uint32((c&255)<<16 | c&0xff00 | (c>>16)&255) }

// Windows expects premultiplied BGRA on extended frames. Transmit only the
// backdrop and panel surfaces. Text, borders and control faces remain opaque.
func surface(dest uintptr, bounds rect, glass bool, base, panel uintptr) (uintptr, func()) {
	var dc uintptr
	handle, _, _ := theme.NewProc("BeginBufferedPaint").Call(dest, uintptr(unsafe.Pointer(&bounds)), 2, 0, uintptr(unsafe.Pointer(&dc)))
	if handle == 0 {
		return dest, func() {}
	}
	return dc, func() {
		defer theme.NewProc("EndBufferedPaint").Call(handle, 1)
		var data *uint32
		var stride int32
		r, _, _ := theme.NewProc("GetBufferedPaintBits").Call(handle, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&stride)))
		width, height := bounds.R-bounds.L, bounds.B-bounds.T
		if !glass || int32(r) < 0 || data == nil || stride < width {
			theme.NewProc("BufferedPaintSetAlpha").Call(handle, 0, 255)
			return
		}
		syscall.NewLazyDLL("gdi32.dll").NewProc("GdiFlush").Call()
		shade(unsafe.Slice(data, int(stride)*int(height)), int(stride), int(width), rgb(base), rgb(panel))
	}
}
