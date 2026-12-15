package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func launch(action string) {
	exe, e := os.Executable()
	if e == nil {
		e = exec.Command(filepath.Join(filepath.Dir(exe), "DeskTV.exe"), action).Start()
	}
	if e != nil {
		msg(e.Error(), 16)
	}
}
func menu(w uintptr, dir string) uintptr {
	m, _, _ := u.NewProc("CreatePopupMenu").Call()
	defer u.NewProc("DestroyMenu").Call(m)
	items := []string{"Active layout   •   " + []string{"Other", "PC", "TV"}[status(dir)], "Switch to PC", "Switch to TV", "", "Settings...", "Google TV...", "Save current as PC", "Save current as TV", "Keyboard shortcuts...", "Controller shortcut...", "Sleep TV on return to desktop", "Display setup...", "", "Exit DeskTV"}
	for i, s := range items {
		var f uintptr
		if i == 10 && prefs(dir).Sleep {
			f = 8
		}
		if i == 0 {
			f = 3
		}
		if s == "" {
			f = 0x800
		}
		u.NewProc("AppendMenuW").Call(m, f, uintptr(i+1), uintptr(unsafe.Pointer(wide(s))))
	}
	var pt [2]int32
	u.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	u.NewProc("SetForegroundWindow").Call(w)
	id, _, _ := u.NewProc("TrackPopupMenu").Call(m, 0x102, uintptr(pt[0]), uintptr(pt[1]), 0, w, 0)
	u.NewProc("PostMessageW").Call(w, 0, 0, 0)
	if id == 12 {
		launch("setup")
	}
	if id == 14 {
		u.NewProc("PostQuitMessage").Call(0)
	} else if id > 1 && id < 9 {
		launch([]string{"", "", "desk", "tv", "", "settings", "google", "saveDesk", "saveTV"}[id])
	}
	return id
}
func uintptrBool(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}
func settings(dir string, tv, wizard bool) {
	runtime.LockOSThread()
	o := readOptions(dir)
	var devices []device
	var err error
	if !tv && !wizard {
		devices, err = audio("")
	}
	ids := []string{""}
	names := []string{"Leave unchanged"}
	for _, d := range devices {
		ids = append(ids, d.ID)
		label := d.Name
		for _, other := range devices {
			if other.ID != d.ID && other.Name == d.Name {
				label += "  ·  " + d.ID[max(0, len(d.ID)-7):max(0, len(d.ID)-1)]
				break
			}
		}
		names = append(names, label)
	}
	for _, s := range o.Output {
		if index(ids, s) < 0 {
			ids = append(ids, s)
			names = append(names, "Offline  ·  "+s)
		}
	}
	mod, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := u.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := u.NewProc("LoadIconW").Call(mod, 1)
	wc := struct {
		Style                         uint32
		Proc                          uintptr
		Extra, Window                 int32
		Instance, Icon, Cursor, Brush uintptr
		Menu, Name                    *uint16
	}{Proc: u.NewProc("DefWindowProcW").Addr(), Instance: mod, Icon: icon, Cursor: cursor, Brush: 0, Name: wide("DeskTVSettings")}
	if a, _, err := u.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc))); a == 0 {
		panic(err)
	}
	createWindow := func(c, t string, style, x, y, width, height, parent, id uintptr) uintptr {
		h, _, e := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wide(c))), uintptr(unsafe.Pointer(wide(t))), style, x, y, width, height, parent, id, mod, 0)
		if h == 0 {
			panic(e)
		}
		return h
	}
	// Work in logical pixels and fit the primary work area, including the taskbar.
	if p := u.NewProc("SetThreadDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}

	var area rect
	if ok, _, _ := u.NewProc("SystemParametersInfoW").Call(48, 0, uintptr(unsafe.Pointer(&area)), 0); ok == 0 {
		area = rect{0, 0, 1024, 768}
	}
	dpi := uintptr(96)
	if p := u.NewProc("GetDpiForSystem"); p.Find() == nil {
		dpi, _, _ = p.Call()
	}
	scale := min(float64(dpi)/96, float64(area.B-area.T-60)/588, float64(area.R-area.L-25)/736)
	px := func(n int) uintptr { return uintptr(float64(n)*scale + 0.5) }
	box := rect{0, 0, int32(px(736)), int32(px(588))}
	const style = 0x2ca0000
	u.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&box)), style, 0, 0)
	width, height := box.R-box.L, box.B-box.T
	w := createWindow("DeskTVSettings", "DeskTV   •   Settings", style, uintptr((area.L+area.R-width)/2), uintptr((area.T+area.B-height)/2), uintptr(width), uintptr(height), 0, 0)
	dark := preference("AppsUseLightTheme", 1) == 0
	theme.NewProc("BufferedPaintInit").Call()
	defer theme.NewProc("BufferedPaintUnInit").Call()
	glass := acrylic(w, dark)
	g := syscall.NewLazyDLL("gdi32.dll")
	font := func(face string, size, weight int) uintptr {
		h, _, _ := g.NewProc("CreateFontW").Call(0-px(size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(face))))
		return h
	}
	body, small, heading, title, glyph := font("Segoe UI", 15, 400), font("Segoe UI", 14, 400), font("Segoe UI", 18, 600), font("Segoe UI", 28, 600), font("Segoe MDL2 Assets", 22, 400)
	var white, black, muted, blue, line, faint, base, face, accentText, hover, disabled uintptr
	white, black, muted, blue, line, faint, base, face, accentText, hover, disabled = 0xfdfcfc, 0x211e1a, 0x615754, 0xb45b00, 0xded8d4, 0xf6f4f3, 0xf7f0eb, 0xffffff, 0xffffff, 0xa95200, 0x837e7a
	if dark {
		white, black, muted, blue, line, faint, base, face, accentText, hover, disabled = 0x35302e, 0xfdfbfa, 0xd6cbc6, 0xfcd260, 0x504946, 0x393432, 0x27211f, 0x433d39, 0x241b12, 0xe9ba48, 0xa29892
	}
	brushes := map[uintptr]uintptr{}
	brush := func(color uintptr) uintptr {
		if brushes[color] == 0 {
			brushes[color], _, _ = g.NewProc("CreateSolidBrush").Call(color)
		}
		return brushes[color]
	}
	region := func(x, y, b, h int) rect { return rect{int32(px(x)), int32(px(y)), int32(px(x + b)), int32(px(y + h))} }
	fill := func(dc uintptr, r rect, c uintptr) {
		u.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), brush(c))
	}
	text := func(dc uintptr, r rect, s string, f, c, align uintptr) {
		g.NewProc("SelectObject").Call(dc, f)
		g.NewProc("SetTextColor").Call(dc, c)
		g.NewProc("SetBkMode").Call(dc, 1)
		u.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x8824|align)
	}
	round := func(dc uintptr, r rect, c uintptr, d uintptr) {
		pen, _, _ := g.NewProc("GetStockObject").Call(8)
		prev, _, _ := g.NewProc("SelectObject").Call(dc, pen)
		oldBrush, _, _ := g.NewProc("SelectObject").Call(dc, brush(c))

		g.NewProc("RoundRect").Call(dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), d, d)
		g.NewProc("SelectObject").Call(dc, prev)
		g.NewProc("SelectObject").Call(dc, oldBrush)
	}
	hint := "Missing an HDMI device? Reopen Settings with the TV active."
	if err != nil {
		hint = fmt.Sprint(err)
	}
	hdrNames := []string{"Leave unchanged", "Turn on", "Turn off"}
	pick := [4]int{index(ids, o.Output[0]), index(ids, o.Output[1]), min(2, max(0, o.HDR[0])), min(2, max(0, o.HDR[1]))}
	choices := [4][]string{names, names, hdrNames, hdrNames}
	controls := map[int]uintptr{}
	positions := map[uintptr][4]int{}
	add := func(id int, s string, x, y, b, h int) {
		controls[id] = createWindow("BUTTON", s, 0x5001000b, px(x), px(y), px(b), px(h), w, uintptr(id))
		positions[controls[id]] = [4]int{x, y, b, h}
	}
	t := prefs(dir)
	initialSleep := t.Sleep
	statusText := "Turn on your TV, then find it or enter its Wi-Fi IPv4 address."
	if _, err := creds(dir); err == nil {
		statusText = "Pairing saved. Test connection and HDMI before enabling automation."
	}
	type outcome struct {
		text string
		err  error
		list []string
		ask  bool
	}
	results := make(chan outcome, 3)
	var pin chan string
	busy, asking := false, false
	caption := map[int]string{40: "Find TV", 41: "Pair", 42: "Confirm", 43: "Connection", 44: "Wake", 45: "Standby", 46: "HDMI 1", 47: "Menu keys", 48: "Google TV   ›", 51: "Edit keys   ▾", 49: "Delay", 50: "Method"}
	edits := map[int]uintptr{}
	edit := func(id int, s string, x, y, width int) {
		h := createWindow("EDIT", s, 0x50810080, px(x), px(y), px(width), px(29), w, uintptr(id))
		edits[id] = h
		positions[h] = [4]int{x, y, width, 29}
		u.NewProc("SendMessageW").Call(h, 0x30, body, 1)
		u.NewProc("SendMessageW").Call(h, 0xc5, 256, 0)
	}
	read := func(id int) string {
		var b [260]uint16
		u.NewProc("GetWindowTextW").Call(edits[id], uintptr(unsafe.Pointer(&b[0])), 260)
		return strings.TrimSpace(syscall.UTF16ToString(b[:]))
	}
	write := func(id int, s string) { u.NewProc("SetWindowTextW").Call(edits[id], uintptr(unsafe.Pointer(wide(s)))) }
	refresh := func() {
		caption[49] = fmt.Sprintf("Delay   %d s   ▾", t.Delay)
		caption[50] = "TCL app link   ▾"
		caption[46] = "TCL HDMI 1"
		if t.LegacyKey {
			caption[50] = "HDMI key   ▾"
			caption[46] = "HDMI key"
		}
		if t.Menu {
			caption[50] = "Menu keys   ▾"
		}
		for id, h := range controls {
			if id >= 40 || id == 10 {
				allow := !busy
				if id == 42 {
					allow = asking
				}
				u.NewProc("EnableWindow").Call(h, uintptrBool(allow))
			}
			u.NewProc("InvalidateRect").Call(h, 0, 0)
		}
		u.NewProc("InvalidateRect").Call(w, 0, 0)
	}
	menuAt := func(id int, list []string) int {
		m, _, _ := u.NewProc("CreatePopupMenu").Call()
		defer u.NewProc("DestroyMenu").Call(m)
		for i, s := range list {
			u.NewProc("AppendMenuW").Call(m, 0, uintptr(i+1), uintptr(unsafe.Pointer(wide(strings.ReplaceAll(s, "&", "&&")))))
		}
		var r rect
		u.NewProc("GetWindowRect").Call(controls[id], uintptr(unsafe.Pointer(&r)))
		v, _, _ := u.NewProc("TrackPopupMenu").Call(m, 0x102, uintptr(r.L), uintptr(r.B), 0, w, 0)
		return int(v) - 1
	}
	guide := setupState{}
	if wizard {
		u.NewProc("SetWindowTextW").Call(w, uintptr(unsafe.Pointer(wide("DeskTV   •   Display setup"))))
		guide.refresh()
		for id, txt := range map[int]string{70: "Display settings", 71: "Refresh", 72: "More screens", 73: "Back"} {
			caption[id] = txt
		}
		add(70, caption[70], 30, 444, 165, 38)
		add(71, caption[71], 205, 444, 125, 38)
		add(72, caption[72], 340, 444, 150, 38)
		add(73, caption[73], 328, 531, 111, 36)
	} else if tv {
		edit(60, t.Host, 34, 122, 186)
		add(40, caption[40], 230, 118, 90, 36)
		add(41, caption[41], 330, 118, 85, 36)
		edit(61, "", 445, 122, 110)
		add(42, caption[42], 565, 118, 137, 36)
		add(22, "Wake TV", 34, 240, 97, 38)
		add(23, "Select HDMI", 247, 240, 97, 38)
		add(24, "Standby", 484, 240, 97, 38)
		add(49, caption[49], 34, 288, 140, 34)
		add(50, caption[50], 186, 288, 168, 34)
		edit(62, t.Sequence, 34, 358, 537)
		add(51, caption[51], 581, 354, 121, 36)
		for i, width := range []int{139, 105, 120, 120, 144} {
			add(43+i, caption[43+i], []int{34, 183, 298, 428, 558}[i], 453, width, 36)
		}
	} else {
		add(48, caption[48], 550, 22, 152, 36)
		add(20, "Switch audio output", 605, 96, 97, 38)
		for j, s := range []string{"PC audio", "TV audio", "PC HDR", "TV HDR"} {
			add(30+j, s, 34+j%2*345, 175+j/2*175, 323, 36)
		}
		add(21, "Steam Big Picture", 473, 437, 229, 38)
	}
	add(11, "Cancel", 452, 531, 116, 36)
	add(10, "Save", 582, 531, 120, 36)
	steamChoices := []string{"Off", "Controller only", "Every TV switch"}
	steamIndex := func() int {
		if !o.Steam {
			return 0
		}
		if o.SteamAnySource {
			return 2
		}
		return 1
	}
	nextLabel := "Save"
	update := func() {
		if wizard {
			nextLabel = []string{"Use desk", "Use TV", "Finish"}[guide.step]
			u.NewProc("SetWindowTextW").Call(controls[10], uintptr(unsafe.Pointer(wide(nextLabel))))
			u.NewProc("EnableWindow").Call(controls[73], uintptrBool(guide.step != 0))
			u.NewProc("EnableWindow").Call(controls[72], uintptrBool(len(guide.active.Paths) > 4 || guide.step == 2 && len(guide.desk.Paths) > 4))
			u.NewProc("RedrawWindow").Call(w, 0, 0, 0x85)
			return
		}
		if tv {
			refresh()
			return
		}
		for j := 0; j < 4; j++ {
			h := controls[30+j]
			allow := uintptr(1)
			if j < 2 && !o.Audio {
				allow = 0
			}
			u.NewProc("EnableWindow").Call(h, allow)
			desc := []string{"PC audio", "TV audio", "PC HDR", "TV HDR"}[j] + ", " + choices[j][pick[j]]
			u.NewProc("SetWindowTextW").Call(h, uintptr(unsafe.Pointer(wide(desc))))
		}
		u.NewProc("SetWindowTextW").Call(controls[21], uintptr(unsafe.Pointer(wide("Steam Big Picture, "+steamChoices[steamIndex()]))))
		for i, v := range []bool{o.Audio} {
			u.NewProc("SetWindowTextW").Call(controls[20+i], uintptr(unsafe.Pointer(wide([]string{"Switch audio output", "Steam Big Picture"}[i]+map[bool]string{true: ", on", false: ", off"}[v]))))
		}
		for _, h := range controls {
			u.NewProc("InvalidateRect").Call(h, 0, 0)
		}
	}
	paint := func() {
		var ps struct {
			DC           uintptr
			Erase        int32
			Area         rect
			Restore, Inc int32
			Pad          [32]byte
		}
		dc, _, _ := u.NewProc("BeginPaint").Call(w, uintptr(unsafe.Pointer(&ps)))
		defer u.NewProc("EndPaint").Call(w, uintptr(unsafe.Pointer(&ps)))
		bounds := region(0, 0, 736, 588)
		dc, finish := surface(dc, bounds, glass, base, white)
		defer finish()
		fill(dc, bounds, base)
		if wizard {
			step := guide.step
			text(dc, region(28, 16, 540, 48), []string{"Set up your desk", "Identify your TV", "Check both layouts"}[step], title, black, 0)
			text(dc, region(545, 20, 155, 40), fmt.Sprintf("Step %d of 3", step+1), body, muted, 2)
			for j := 0; j < 3; j++ {
				c := line
				if j <= step {
					c = blue
				}
				round(dc, region(30+j*227, 72, 220, 4), c, px(4))
			}
			var lines [3]string
			switch step {
			case 0:
				lines = [3]string{"Open Display settings and click Identify to match each screen to its number.", "Keep your desk monitors active. Select the TV and choose Disconnect this display.", "Keep the Windows changes, return here and refresh. Check the list below."}
			case 1:
				lines = [3]string{"Turn on the TV and select the PC input. In Display settings, enable the TV.", "Choose Show only on the TV’s number, or make it primary and disconnect each monitor.", "Keep the changes. Set resolution and refresh rate, then return here and refresh."}
			case 2:
				lines = [3]string{"Check the TV and monitor names below. Finish tests the switch back to your desk.", "The two layouts are saved only after Windows confirms the desk is active.", "If the picture goes blank, press Win + P and choose Extend."}
			}
			for i, lineText := range lines {
				text(dc, region(30, 94+i*27, 679, 26), lineText, body, black, 0)
			}
			round(dc, region(20, 190, 696, 236), white, px(24))
			items := guide.active
			header := fmt.Sprintf("Active screens  ·  %d", len(items.Paths))
			if step == 2 {
				items = guide.desk
				header = "TV   /   " + screenLine(guide.television, 0)
			}
			text(dc, region(36, 203, 661, 32), header, heading, blue, 0)
			for i := 0; i < 4; i++ {
				j := guide.page*4 + i
				if j >= len(items.Paths) {
					break
				}
				text(dc, region(37, 241+i*35, 658, 32), itemsPrefix(step)+screenLine(items, j), body, black, 0)
			}
			status := "Confirm that the list includes only your desk monitors."
			if step == 1 {
				status = "Confirm that only your TV appears here."
			}
			if step == 2 {
				status = "Existing profiles will be backed up before replacement."
			}
			if e := guide.problem(); e != nil {
				status = e.Error()
			}
			text(dc, region(36, 384, 660, 30), status, small, muted, 0)
			text(dc, region(30, 524, 294, 48), "Cancel keeps your saved profiles.", small, muted, 0)
			return
		}

		if tv {
			for _, card := range [][2]int{{78, 116}, {204, 199}, {413, 91}, {513, 72}} {
				y, h := card[0], card[1]
				round(dc, region(16, y, 704, h), line, px(26))
				round(dc, region(17, y+1, 702, h-2), white, px(24))
			}
			label := func(x, y, b int, s string, f, c uintptr) { text(dc, region(x, y, b, 24), s, f, c, 0) }
			text(dc, region(30, 15, 520, 48), "Google TV", title, black, 0)
			text(dc, region(480, 21, 222, 36), "DeskTV  4.8.1", small, muted, 2)
			label(34, 88, 375, "TV address", body, black)
			label(445, 88, 260, "Pairing code", body, black)
			label(34, 161, 668, statusText, small, blue)
			label(34, 213, 200, "Wake for TV mode", body, black)
			label(247, 213, 220, "Select HDMI 1", body, black)
			label(484, 213, 220, "Sleep TV on return", body, black)
			label(370, 293, 330, "Delay before changing the input", small, muted)
			label(34, 329, 668, "Menu keys   ·   WAIT pauses for 0.75 seconds", small, muted)
			label(34, 421, 668, "Test the remote without switching displays", body, black)
			label(34, 536, 404, "Pairing is saved immediately.", small, muted)
			return
		}
		for _, card := range [][2]int{{78, 177}, {265, 137}, {412, 91}, {513, 72}} {
			y, h := card[0], card[1]
			round(dc, region(16, y, 704, h), line, px(26))
			round(dc, region(17, y+1, 702, h-2), white, px(24))
		}
		text(dc, region(30, 15, 550, 48), "Display switching", title, black, 0)
		for i, name := range []string{"Audio output", "High dynamic range (HDR)", "Steam Big Picture"} {
			y := []int{94, 276, 429}[i]
			text(dc, region(34, y, 30, 32), []string{"\ue767", "\ue706", "\ue7fc"}[i], glyph, blue, 0)
			text(dc, region(70, y, 475, 32), name, heading, black, 0)
			text(dc, region(70, y+30, 530, 22), []string{"Switch the default playback device with your displays.", "Choose how HDR behaves on supported displays.", "Choose which TV switches launch Steam."}[i], body, muted, 0)
		}
		for i, s := range []string{"PC", "TV"} {
			for _, y := range []int{148, 324} {
				text(dc, region(34+345*i, y, 310, 25), s, body, black, 0)
			}
		}
		text(dc, region(34, 218, 670, 30), hint, small, muted, 0)
		text(dc, region(34, 530, 405, 36), "Changes take effect on your next switch.", small, muted, 0)
	}
	arrow := font("Segoe MDL2 Assets", 13, 400)
	copyItem := syscall.NewLazyDLL("kernel32.dll").NewProc("RtlMoveMemory")
	draw := func(data uintptr) {
		var d struct {
			Kind, ID, Item, Action, State uint32
			Window, DC                    uintptr
			Area                          rect
			Info                          uintptr
		}
		copyItem.Call(uintptr(unsafe.Pointer(&d)), data, unsafe.Sizeof(d))
		if d.Kind != 4 {
			return
		}
		var finish func()
		d.DC, finish = surface(d.DC, d.Area, glass, base, white)
		defer finish()
		saved, _, _ := g.NewProc("SaveDC").Call(d.DC)
		defer g.NewProc("RestoreDC").Call(d.DC, saved)
		dc, id, r := d.DC, int(d.ID), d.Area
		inset := func(r rect, n int) rect { a := int32(px(n)); return rect{r.L + a, r.T + a, r.R - a, r.B - a} }
		pressed := d.State&1 != 0
		focused := d.State&16 != 0 && d.State&512 == 0
		fill(dc, r, white)
		switch id {
		case 20, 22, 23, 24:
			v := map[int]bool{20: o.Audio, 22: t.Wake, 23: t.Input, 24: t.Sleep}[id]

			label, bg, knob := "Off", muted, black
			if v {
				label, bg, knob = "On", blue, accentText
			}
			if pressed || d.State&64 != 0 {
				if v {
					bg = hover
				} else {
					bg = black
				}
			}
			text(dc, region(2, 0, 38, 38), label, body, black, 1)
			th := int(px(22))
			tw := th * 2
			pix := togglePixels(tw, th, v, rgb(white), rgb(bg), rgb(knob))
			info := [10]uint32{40, uint32(tw), uint32(-th), 32<<16 | 1}
			g.NewProc("SetDIBitsToDevice").Call(dc, px(46), uintptr((int(r.B)-th)/2), uintptr(tw), uintptr(th), 0, 0, 0, uintptr(th), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&info[0])), 0)
		case 30, 31, 32, 33:
			j := id - 30
			border, fg, bg := line, black, face
			if focused || pressed || d.State&64 != 0 {
				border = blue
			}
			if j < 2 && !o.Audio {
				border, fg, bg = line, disabled, faint
			}
			round(dc, r, border, px(14))
			round(dc, inset(r, 1), bg, px(12))
			text(dc, region(11, 0, 275, 36), choices[j][pick[j]], body, fg, 0)
			text(dc, region(284, 0, 35, 36), "\ue70d", arrow, fg, 1)
		default:
			bg, fg, label := face, black, "Cancel"
			if id == 21 {
				label = steamChoices[steamIndex()] + "   ▾"
			}
			if id >= 40 {
				label = caption[id]
			}
			if id == 10 {
				bg, fg, label = blue, accentText, nextLabel
			}
			if pressed || d.State&64 != 0 {
				if id == 10 {
					bg = hover
				} else {
					bg = faint
				}
			}
			if d.State&4 != 0 {
				bg = faint
				fg = disabled
			}
			if id != 10 {
				round(dc, r, line, px(14))
				round(dc, inset(r, 1), bg, px(12))
			} else {
				round(dc, r, bg, px(14))
			}
			text(dc, r, label, body, fg, 1)
		}
		if focused {
			fr := inset(r, 3)
			u.NewProc("DrawFocusRect").Call(dc, uintptr(unsafe.Pointer(&fr)))
		}
	}
	choose := func(j int) {
		m, _, _ := u.NewProc("CreatePopupMenu").Call()
		defer u.NewProc("DestroyMenu").Call(m)
		for i, s := range choices[j] {
			var f uintptr
			if pick[j] == i {
				f = 8
			}
			u.NewProc("AppendMenuW").Call(m, f, uintptr(i+1), uintptr(unsafe.Pointer(wide(strings.ReplaceAll(s, "&", "&&")))))
		}
		var r rect
		u.NewProc("GetWindowRect").Call(controls[30+j], uintptr(unsafe.Pointer(&r)))
		id, _, _ := u.NewProc("TrackPopupMenu").Call(m, 0x102, uintptr(r.L), uintptr(r.B), 0, w, 0)
		if id > 0 && id <= uintptr(len(choices[j])) {
			pick[j] = int(id) - 1
			update()
		}
	}
	report := func(r outcome) { results <- r; u.NewProc("PostMessageW").Call(w, 0x8020, 0, 0) }
	perform := func(id int) {
		if id == 48 {
			launch("google")
			return
		}
		if id == 42 && asking {
			code := read(61)
			if len(code) != 6 {
				msg("Enter all six characters shown by the TV.", 48)
				return
			}
			asking = false
			pin <- code
			write(61, "")
			statusText = "Verifying pairing code..."
			refresh()
			return
		}
		if busy {
			return
		}
		t.Host = read(60)
		t.Sequence = read(62)
		switch id {
		case 22:
			t.Wake = !t.Wake
		case 23:
			t.Input = !t.Input
		case 24:
			t.Sleep = !t.Sleep
		case 51:
			opts := []string{"Append LEFT", "Append RIGHT", "Append UP", "Append DOWN", "Append OK", "Append WAIT", "Remove last key", "Restore TCL preset"}
			if j := menuAt(id, opts); j >= 0 {
				keys := strings.Fields(strings.ReplaceAll(t.Sequence, ",", " "))
				switch j {
				case 6:
					if len(keys) > 0 {
						keys = keys[:len(keys)-1]
					}
				case 7:
					keys = strings.Fields(defaultSequence)
				default:
					keys = append(keys, strings.TrimPrefix(opts[j], "Append "))
				}
				val := strings.Join(keys, " ")
				if len(keys) > 32 || len(val) > 256 {
					msg("Up to 32 keys are supported.", 48)
				} else {
					t.Sequence = val
					write(62, val)
					u.NewProc("SetFocus").Call(edits[62])
					u.NewProc("SendMessageW").Call(edits[62], 0xb1, uintptr(len(val)), uintptr(len(val)))
					u.NewProc("SendMessageW").Call(edits[62], 0xb7, 0, 0)
					t.Menu = true
					t.LegacyKey = false
				}
			}
		case 49:
			delays := []int{0, 1, 2, 3, 5, 8, 10, 15, 20, 30}
			var items []string
			for _, d := range delays {
				items = append(items, fmt.Sprintf("%d seconds", d))
			}
			if j := menuAt(id, items); j >= 0 {
				t.Delay = delays[j]
			}
		case 50:
			if j := menuAt(id, []string{"TCL app link (HDMI 1)", "Menu keys", "HDMI key (legacy)"}); j >= 0 {
				t.Menu = j == 1
				t.LegacyKey = j == 2
			}
		case 10:
			if t.Wake || t.Input || t.Sleep {
				if !valid(t.Host) {
					msg("Choose a local TV first.", 48)
					return
				}
				if _, err := creds(dir); err != nil {
					msg(err.Error(), 48)
					return
				}
			}
			if t.Menu && t.Input {
				if _, err := sequence(t.Sequence); err != nil {
					msg(err.Error(), 48)
					return
				}
			}
			if t.Sleep == initialSleep {
				t.Sleep = prefs(dir).Sleep
			}
			if err := storeTV(dir, "television.json", t); err != nil {
				msg(err.Error(), 16)
				return
			}
			u.NewProc("PostQuitMessage").Call(0)
			return
		case 40, 41, 43, 44, 45, 46, 47:
			if id != 40 && !valid(t.Host) {
				msg("Choose a TV or enter a private IPv4 address.", 48)
				return
			}
			if id == 45 && msg("Put the paired TV in standby now?", 36) != 6 {
				return
			}
			if id == 41 {
				if _, err := creds(dir); err == nil && msg("Replace your saved pairing after the new TV accepts the code?", 36) != 6 {
					return
				}
			}
			busy = true
			statusText = "Working…   " + caption[id]
			if id == 44 {
				statusText = "Waiting for the TV to confirm wake… Allow up to a minute."
			}
			pin = make(chan string, 1)
			go func(o TVPrefs, c chan string) {
				defer func() {
					if x := recover(); x != nil {
						report(outcome{err: fmt.Errorf("%v", x)})
					}
				}()
				if id == 40 {
					ls := discover()
					report(outcome{text: "No TV found. Enter the TV's local IP manually.", list: ls})
					return
				}
				if id == 41 {
					ident, e := pairing(o.Host+":6467", func() string {
						report(outcome{ask: true})
						select {
						case code := <-c:
							return code
						case <-time.After(90 * time.Second):
							return ""
						}
					})
					if e == nil {
						e = storeTV(dir, "pair.bin", ident)
					}
					if e == nil {
						e = storeTV(dir, "television.json", TVPrefs{Host: o.Host, Sequence: o.Sequence, Delay: o.Delay, DelayConfigured: true, LegacyKey: o.LegacyKey, Menu: o.Menu})
					}
					report(outcome{text: "Paired. Test the HDMI buttons while a different input is showing.", err: e})
					return
				}
				text, e := command(dir, o, []string{"check", "wake", "sleep", "direct", "menu"}[id-43])
				report(outcome{text: text, err: e})
			}(t, pin)
		}
		refresh()
	}
	var old uintptr
	cb := syscall.NewCallback(func(h, m, a, b uintptr) uintptr {
		switch m {
		case 0x8020:
			res := <-results
			if res.ask {
				asking = true
				statusText = "Enter the six characters on the TV, then click Confirm."
				u.NewProc("SetFocus").Call(edits[61])
			} else {
				busy = false
				asking = false
				statusText = res.text
				if res.err != nil {
					statusText = "Command failed. See the error details."
					msg(res.err.Error(), 48)
				} else if len(res.list) > 0 {
					idx := 0
					if len(res.list) > 1 {
						idx = menuAt(40, res.list)
					}
					if idx >= 0 {
						write(60, strings.Fields(res.list[idx])[0])
						statusText = "Found " + res.list[idx] + ". Click Pair."
					}
				}
			}
			refresh()
			return 0
		case 0x0f:
			paint()
			return 0
		case 0x2e0:
			var next rect
			copyItem.Call(uintptr(unsafe.Pointer(&next)), b, unsafe.Sizeof(next))
			scale = float64(a&65535) / 96
			monitor, _, _ := u.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&next)), 2)
			var mi struct {
				Size         uint32
				Screen, Work rect
				Flags        uint32
			}
			mi.Size = uint32(unsafe.Sizeof(mi))
			if ok, _, _ := u.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&mi))); ok != 0 {
				scale = min(scale, float64(mi.Work.B-mi.Work.T-60)/588, float64(mi.Work.R-mi.Work.L-25)/736)
			}
			oldFonts := []uintptr{body, small, heading, title, glyph, arrow}
			body, small, heading, title, glyph, arrow = font("Segoe UI", 15, 400), font("Segoe UI", 14, 400), font("Segoe UI", 18, 600), font("Segoe UI", 28, 600), font("Segoe MDL2 Assets", 22, 400), font("Segoe MDL2 Assets", 13, 400)
			box = region(0, 0, 736, 588)
			if adj := u.NewProc("AdjustWindowRectExForDpi"); adj.Find() == nil {
				adj.Call(uintptr(unsafe.Pointer(&box)), style, 0, 0, a&65535)
			} else {
				u.NewProc("AdjustWindowRect").Call(uintptr(unsafe.Pointer(&box)), style, 0, 0)
			}
			u.NewProc("SetWindowPos").Call(w, 0, uintptr(next.L), uintptr(next.T), uintptr(box.R-box.L), uintptr(box.B-box.T), 4)
			for ctrl, pos := range positions {
				u.NewProc("MoveWindow").Call(ctrl, px(pos[0]), px(pos[1]), px(pos[2]), px(pos[3]), 1)
			}
			for _, ctrl := range edits {
				u.NewProc("SendMessageW").Call(ctrl, 0x30, body, 1)
			}
			for _, f := range oldFonts {
				g.NewProc("DeleteObject").Call(f)
			}
			update()
			u.NewProc("InvalidateRect").Call(w, 0, 0)
			return 0
		case 0x14:
			return 1
		case 0x2b:
			if a == 0 || b == 0 {
				return 0
			}
			draw(b)
			return 1
		case 0x111:
			if wizard {
				switch a {
				case 2, 11:
					u.NewProc("PostQuitMessage").Call(0)
					return 0
				case 70:
					openDisplaySettings()
					return 0
				case 71:
					guide.page = 0
					guide.refresh()
					if guide.step == 2 && !matchesPreview(guide.active, guide.television) {
						guide.step = 1
					}
				case 72:
					n := len(guide.active.Paths)
					if guide.step == 2 {
						n = len(guide.desk.Paths)
					}
					if n > 0 {
						guide.page = (guide.page + 1) % ((n + 3) / 4)
					}
				case 73:
					if guide.step > 0 {
						guide.step--
						guide.refresh()
						guide.page = 0
					}
				case 10:
					if guide.step == 2 && msg("Return to your desk and save both profiles?", 36) != 6 {
						return 0
					}
					if er := guide.advance(dir); er != nil {
						msg(er.Error(), 48)
					}
					if guide.step == 3 {
						guide.step = 2
						u.NewProc("ShowWindow").Call(w, 0)
						launch("tray")
						msg("Both layouts saved. Click the tray icon to switch displays. Right-click it for shortcuts, TV pairing and audio settings.", 64)
						u.NewProc("PostQuitMessage").Call(0)
						return 0
					}
				default:
					return 0
				}
				update()
				return 0
			}
			if a == 48 || tv && (a == 10 || a >= 22 && a <= 24 || a >= 40 && a <= 51) {
				perform(int(a))
				return 0
			}
			switch a {
			case 20:
				o.Audio = !o.Audio
				update()
				return 0
			case 21:
				if j := menuAt(21, steamChoices); j >= 0 {
					o.Steam = j != 0
					o.SteamAnySource = j == 2
				}
				update()
				return 0
			case 30, 31, 32, 33:
				choose(int(a) - 30)
				return 0
			case 2, 11:
				u.NewProc("PostQuitMessage").Call(0)
				return 0
			default:
				return 0
			case 10:
				for i := 0; i < 2; i++ {
					o.Output[i] = ids[pick[i]]
					o.HDR[i] = pick[i+2]
				}
				path := filepath.Join(dir, "settings.json")
				data, _ := json.MarshalIndent(o, "", "  ")
				e := os.WriteFile(path+".tmp", data, 0600)
				if e == nil {
					e = os.Rename(path+".tmp", path)
				}
				if e != nil {
					msg(e.Error(), 16)
					return 0
				}
			}
			u.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		if m == 0x10 {
			u.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		r, _, _ := u.NewProc("CallWindowProcW").Call(old, h, m, a, b)
		return r
	})
	var e error
	old, _, e = u.NewProc("SetWindowLongPtrW").Call(w, ^uintptr(3), cb)
	if old == 0 {
		panic(e)
	}
	update()
	u.NewProc("ShowWindow").Call(w, 5)
	u.NewProc("SetForegroundWindow").Call(w)
	var ev [6]uintptr
	for {
		r, _, _ := u.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&ev)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if r, _, _ := u.NewProc("IsDialogMessageW").Call(w, uintptr(unsafe.Pointer(&ev))); r == 0 {
			u.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&ev)))
			u.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&ev)))
		}
	}
}
func index(a []string, s string) int {
	for i, t := range a {
		if s == t {
			return i
		}
	}
	return -1
}
