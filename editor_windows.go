package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

type keyEditor struct {
	pad                   *padControl
	w, instance, callback uintptr
	current, draft        []shortcut
	capture               int
	controls              map[int]uintptr
	apply                 func([]shortcut) error
	fonts                 [3]uintptr
	scale                 float64
	glass, dark           bool
}

func (e *keyEditor) px(x int) uintptr { return uintptr(float64(x)*e.scale + .5) }
func (e *keyEditor) redraw() {
	if e.pad != nil {
		e.padRedraw()
		return
	}
	for i, k := range e.draft {
		s := k.combo()
		if e.capture == i {
			s = "Press keys…"
		}
		u.NewProc("SetWindowTextW").Call(e.controls[10+i], uintptr(unsafe.Pointer(wide(s))))
	}
	u.NewProc("RedrawWindow").Call(e.w, 0, 0, 0x85)
}
func (e *keyEditor) open() {
	if e.w != 0 {
		u.NewProc("SetForegroundWindow").Call(e.w)
		return
	}
	class, title := "DeskTVKeys", "DeskTV   •   Keyboard shortcuts"
	if e.pad != nil {
		class = "DeskTVPad"
		title = "DeskTV   •   Controller shortcut"
		e.pad.capture = false
		e.pad.feedback = ""
		e.pad.lastHit = time.Time{}
		e.pad.previewHolds = [4]padHold{}
		e.pad.draft = e.pad.saved
		e.pad.holds = [4]padHold{}
	}
	if e.callback == 0 {
		e.instance, _, _ = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
		cursor, _, _ := u.NewProc("LoadCursorW").Call(0, 32512)
		icon, _, _ := u.NewProc("LoadIconW").Call(e.instance, 1)
		e.callback = syscall.NewCallback(e.proc)
		wc := struct {
			Style                         uint32
			Proc                          uintptr
			Extra, Window                 int32
			Instance, Icon, Cursor, Brush uintptr
			Menu, Name                    *uint16
		}{Proc: e.callback, Instance: e.instance, Icon: icon, Cursor: cursor, Name: wide(class)}
		if r, _, err := u.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			e.callback = 0
			msg(err.Error(), 16)
			return
		}
	}
	e.capture = -1
	e.draft = append([]shortcut(nil), e.current...)
	e.controls = map[int]uintptr{}
	e.scale = 1
	if p := u.NewProc("GetDpiForSystem"); p.Find() == nil {
		d, _, _ := p.Call()
		if d > 0 {
			e.scale = float64(d) / 96
		}
	}
	px := e.px
	area := rect{0, 0, 1024, 768}
	u.NewProc("SystemParametersInfoW").Call(48, 0, uintptr(unsafe.Pointer(&area)), 0)
	e.scale = min(e.scale, float64(area.R-area.L-32)/584, float64(area.B-area.T-72)/350)
	bounds := rect{0, 0, int32(px(584)), int32(px(350))}
	const style = 0x2c80000
	u.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&bounds)), style, 0, 0)
	width, height := bounds.R-bounds.L, bounds.B-bounds.T
	w, _, err := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(title))), style, uintptr((area.L+area.R-width)/2), uintptr((area.T+area.B-height)/2), uintptr(width), uintptr(height), 0, 0, e.instance, 0)
	if w == 0 {
		msg(err.Error(), 16)
		return
	}
	e.w = w
	e.dark = preference("AppsUseLightTheme", 1) == 0
	theme.NewProc("BufferedPaintInit").Call()
	e.glass = acrylic(w, e.dark)
	for i, size := range []int{15, 17, 26} {
		weight := uintptr(400)
		if i > 0 {
			weight = 600
		}
		e.fonts[i], _, _ = syscall.NewLazyDLL("gdi32.dll").NewProc("CreateFontW").Call(0-px(size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	}
	add := func(id int, s string, x, y, b int) {
		h, _, _ := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wide("BUTTON"))), uintptr(unsafe.Pointer(wide(s))), 0x5001000b, px(x), px(y), px(b), px(38), w, uintptr(id), e.instance, 0)
		e.controls[id] = h
	}
	if e.pad != nil {
		add(10, padLabel(e.pad.draft.Buttons), 221, 109, 239)
		add(20, "Clear", 468, 109, 78)
		add(11, e.pad.draft.duration(), 330, 187, 216)
		add(30, "Menu + View", 24, 288, 132)
		add(31, "Menu + X", 166, 288, 126)
	} else {
		for i, k := range e.draft {
			add(10+i, k.combo(), 237, 109+i*78, 218)
			add(20+i, "Clear", 464, 109+i*78, 82)
		}
		add(30, "Reset defaults", 24, 288, 146)
	}
	add(2, "Cancel", 328, 288, 110)
	add(1, "Save", 450, 288, 110)
	u.NewProc("ShowWindow").Call(w, 5)
	u.NewProc("SetForegroundWindow").Call(w)
	u.NewProc("SetFocus").Call(e.controls[10])
}
func (e *keyEditor) record(b binding) {
	if !b.valid() {
		msg("Use Ctrl, Alt or Shift with a letter, number or navigation key. F1–F11 also work alone. F12 is reserved.", 48)
		return
	}
	e.draft[e.capture].binding = b
	e.capture = -1
	e.redraw()
}
func (e *keyEditor) keyboard(ev [6]uintptr) bool {
	if e.w == 0 {
		return false
	}
	m := uint32(ev[1])
	k := ev[2]
	if m == 0x312 && e.capture >= 0 {
		for _, v := range e.current {
			if v.id == k && v.active {
				e.record(v.binding)
				return true
			}
		}
	}
	if (m == 0x100 || m == 0x104) && e.capture >= 0 {
		if k == 27 {
			e.capture = -1
			e.redraw()
			return true
		}
		if k == 9 {
			e.capture = -1
			e.redraw()
			return false
		}
		if k >= 16 && k <= 18 || k == 91 || k == 92 {
			return true
		}
		if ev[3]&(1<<30) != 0 {
			return true
		}
		var mods uintptr
		for i, key := range []uintptr{18, 17, 16} {
			v, _, _ := u.NewProc("GetKeyState").Call(key)
			if v&0x8000 != 0 {
				mods |= 1 << i
			}
		}
		if k == 115 && mods == 1 {
			return false
		}
		e.record(binding{k, mods})
		return true
	}
	return false
}
func (e *keyEditor) proc(h, m, a, b uintptr) uintptr {
	switch m {
	case 0x14:
		return 1
	case 0xf:
		if e.w != 0 {
			e.paint(0)
			return 0
		}
	case 0x2b:
		if b != 0 && a != 0 {
			e.paint(b)
			return 1
		}
	case 0x111:
		if e.pad != nil {
			e.padAction(a)
			return 0
		}
		switch a {
		case 10, 11:
			e.capture = int(a) - 10
		case 20, 21:
			e.capture = -1
			e.draft[a-20].binding = binding{}
		case 30:
			e.capture = -1
			e.draft = shortcuts()
		case 1:
			if e.capture >= 0 {
				msg("Press your new combination or press Escape to stop recording.", 48)
				return 0
			}
			if err := e.apply(e.draft); err != nil {
				msg(err.Error(), 48)
				e.redraw()
				return 0
			}
			u.NewProc("DestroyWindow").Call(h)
			return 0
		case 2:
			u.NewProc("DestroyWindow").Call(h)
			return 0
		default:
			return 0
		}
		e.redraw()
		return 0
	case 0x10:
		u.NewProc("DestroyWindow").Call(h)
		return 0
	case 2:
		for _, f := range e.fonts {
			syscall.NewLazyDLL("gdi32.dll").NewProc("DeleteObject").Call(f)
		}
		theme.NewProc("BufferedPaintUnInit").Call()
		e.w = 0
		if e.pad != nil {
			e.pad.syncWorker(e.pad.saved)
		}
		e.capture = -1
		return 0
	}
	r, _, _ := u.NewProc("DefWindowProcW").Call(h, m, a, b)
	return r
}
func (e *keyEditor) paint(data uintptr) {
	var dc uintptr
	px := e.px
	box := func(x, y, w, h int) rect { return rect{int32(px(x)), int32(px(y)), int32(px(x + w)), int32(px(y + h))} }
	r := box(0, 0, 584, 350)
	var id, flags uint32
	if data == 0 {
		var ps [16]uintptr
		dc, _, _ = u.NewProc("BeginPaint").Call(e.w, uintptr(unsafe.Pointer(&ps)))
		defer u.NewProc("EndPaint").Call(e.w, uintptr(unsafe.Pointer(&ps)))
	} else {
		var d struct {
			Kind, ID, Item, Action, State uint32
			Window, DC                    uintptr
			Area                          rect
			Info                          uintptr
		}
		syscall.NewLazyDLL("kernel32.dll").NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&d)), data, unsafe.Sizeof(d))
		dc, id, flags, r = d.DC, d.ID, d.State, d.Area
	}
	var bg, panel, fg, muted, blue, face, contrast uintptr = 0xf7f0eb, 0xfdfcfc, 0x211e1a, 0x615754, 0xb45b00, 0xeee8e4, 0xffffff
	if e.dark {
		bg, panel, fg, muted, blue, face, contrast = 0x27211f, 0x35302e, 0xfdfbfa, 0xd6cbc6, 0xfcd260, 0x514946, 0x241b12
	}
	dc, end := surface(dc, r, e.glass, bg, panel)
	defer end()
	g := syscall.NewLazyDLL("gdi32.dll")
	saved, _, _ := g.NewProc("SaveDC").Call(dc)
	defer g.NewProc("RestoreDC").Call(dc, saved)
	draw := func(q rect, color uintptr, radius int) {
		brush, _, _ := g.NewProc("CreateSolidBrush").Call(color)
		if radius == 0 {
			u.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&q)), brush)
		} else {
			pen, _, _ := g.NewProc("GetStockObject").Call(8)
			g.NewProc("SelectObject").Call(dc, pen)
			old, _, _ := g.NewProc("SelectObject").Call(dc, brush)
			g.NewProc("RoundRect").Call(dc, uintptr(q.L), uintptr(q.T), uintptr(q.R), uintptr(q.B), px(radius), px(radius))
			g.NewProc("SelectObject").Call(dc, old)
		}
		g.NewProc("DeleteObject").Call(brush)
	}
	text := func(q rect, s string, font int, c, align uintptr) {
		g.NewProc("SelectObject").Call(dc, e.fonts[font])
		g.NewProc("SetTextColor").Call(dc, c)
		g.NewProc("SetBkMode").Call(dc, 1)
		u.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&q)), 0x8824|align)
	}
	draw(r, bg, 0)
	if data == 0 && e.pad != nil {
		p := e.pad
		text(box(24, 13, 535, 40), "Controller shortcut", 2, fg, 0)
		text(box(24, 52, 540, 24), "Click the button field, hold up to four buttons together, then release.", 0, muted, 0)
		draw(box(24, 93, 536, 70), panel, 20)
		draw(box(24, 171, 536, 70), panel, 20)
		text(box(40, 103, 177, 25), "Switch displays", 1, fg, 0)
		status := "Connect a controller"
		if p.proc == nil {
			status = "XInput unavailable"
		} else if p.connected() {
			status = "Controller ready"
			if p.capture {
				status = "Listening…"
			} else if p.draft.Buttons == 0 {
				status = "Disabled"
			} else if p.draft != p.saved {
				status = "Unsaved"
			}
		}
		text(box(40, 129, 180, 23), status, 0, muted, 0)
		text(box(40, 181, 270, 25), "Hold duration", 1, fg, 0)
		text(box(40, 207, 280, 23), "Release fully before switching again.", 0, muted, 0)
		text(box(25, 248, 540, 26), p.feedback, 0, muted, 0)
		return
	}
	if data == 0 {
		text(box(24, 13, 535, 40), "Keyboard shortcuts", 2, fg, 0)
		text(box(24, 52, 540, 24), "Click a shortcut, then press the keys you want to use.", 0, muted, 0)
		for i, k := range e.draft {
			y := 93 + i*78
			draw(box(24, y, 536, 70), panel, 20)
			text(box(40, y+10, 190, 25), k.label, 1, fg, 0)
			s := "Active"
			color := muted
			switch {
			case e.capture == i:
				s = "Listening…"
			case k.Key == 0:
				s = "Disabled"
			case k.binding != e.current[i].binding:
				s = "Unsaved"
			case !e.current[i].active:
				s = "Unavailable"
				color = blue
			}
			text(box(40, y+36, 190, 23), s, 0, color, 0)
		}
		text(box(25, 248, 540, 26), "Use Ctrl, Alt or Shift with a key, or F1–F11 alone. Esc stops recording.", 0, muted, 0)
		return
	}
	if id >= 10 && id <= 21 {
		draw(r, panel, 0)
	}
	var buf [128]uint16
	u.NewProc("GetWindowTextW").Call(e.controls[int(id)], uintptr(unsafe.Pointer(&buf[0])), 128)
	if id == 10 && e.pad != nil && e.pad.capture || id == 1 || int(id) == 10+e.capture || flags&1 != 0 {
		face, fg = blue, contrast
	}
	draw(r, face, 14)
	text(r, fmt.Sprint(syscall.UTF16ToString(buf[:])), 0, fg, 1)
	if flags&16 != 0 && flags&512 == 0 {
		r.L += 3
		r.T += 3
		r.R -= 3
		r.B -= 3
		u.NewProc("DrawFocusRect").Call(dc, uintptr(unsafe.Pointer(&r)))
	}
}
