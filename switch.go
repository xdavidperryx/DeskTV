package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")

func msg(s string, flags uintptr) uintptr {
	a, _ := syscall.UTF16PtrFromString(s)
	b, _ := syscall.UTF16PtrFromString("Desk + TV")
	r, _, _ := u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), flags|0x10000)
	return r
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}

var report *os.File

func trace(format string, args ...any) {
	if report != nil {
		fmt.Fprintln(report, time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	}
}
func winErr(stage string, r uintptr) error {
	return fmt.Errorf("%s (Windows %d): %w", stage, r, syscall.Errno(r))
}
func inspect(flags uintptr) (l Layout, err error) {
	defer func() {
		if v := recover(); v != nil {
			if e, ok := v.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", v)
			}
		}
	}()
	return scan(flags), nil
}
func readCurrent() (l Layout, e error) {
	for i := 0; i < 5; i++ {
		l, e = inspect(2)
		if e == nil {
			return
		}
		trace("Current displays: %v", e)
		time.Sleep(200 * time.Millisecond)
	}
	return
}
func query() Layout        { return scan(2) }
func safeRead() (l Layout) { defer func() { recover() }(); return query() }
func scan(flags uintptr) Layout {
	for i := 0; i < 5; i++ {
		var n, m uint32
		r, _, _ := u.NewProc("GetDisplayConfigBufferSizes").Call(flags, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&m)))
		if r != 0 {
			panic(winErr("GetDisplayConfigBufferSizes", r))
		}
		if n*m == 0 {
			panic("No active display found.")
		}
		l := Layout{Paths: make([]Path, n), Modes: make([]Mode, m)}
		r, _, _ = u.NewProc("QueryDisplayConfig").Call(flags, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&l.Paths[0][0])), uintptr(unsafe.Pointer(&m)), uintptr(unsafe.Pointer(&l.Modes[0][0])), 0)
		if r == 122 {
			continue
		}
		if r != 0 {
			panic(winErr("QueryDisplayConfig", r))
		}
		l.Paths = l.Paths[:n]
		l.Modes = l.Modes[:m]
		for _, p := range l.Paths {
			if flags == 1 && p[15] == 0 {
				l.Names = append(l.Names, "")
				continue
			}
			var d [105]uint32
			d[0] = 2
			d[1] = 420
			copy(d[2:5], p[5:8])
			r, _, _ = u.NewProc("DisplayConfigGetDeviceInfo").Call(uintptr(unsafe.Pointer(&d[0])))
			if r != 0 {
				if flags == 1 {
					l.Names = append(l.Names, "")
					continue
				}
				panic(winErr("DisplayConfigGetDeviceInfo", r))
			}
			name := syscall.UTF16ToString((*[128]uint16)(unsafe.Pointer(&d[41]))[:])
			if flags == 2 && name == "" {
				panic("Windows could not identify a display.")
			}
			l.Names = append(l.Names, name)
			if flags == 2 {
				l.Labels = append(l.Labels, syscall.UTF16ToString((*[64]uint16)(unsafe.Pointer(&d[9]))[:]))
			}
		}
		return l
	}
	panic("Displays are changing. Try again in a few seconds.")
}
func apply(l Layout) error { return tryLayout(l, setLayout, safeRead, time.Sleep, trace) }
func setLayout(l Layout) error {
	for _, flag := range []uintptr{0x60, 0x2a0} {
		r, _, _ := u.NewProc("SetDisplayConfig").Call(uintptr(len(l.Paths)), uintptr(unsafe.Pointer(&l.Paths[0][0])), uintptr(len(l.Modes)), uintptr(unsafe.Pointer(&l.Modes[0][0])), flag)
		runtime.KeepAlive(l)
		if r != 0 {
			op := "Validate display layout"
			if flag == 0x2a0 {
				op = "Apply display layout"
			}
			err := winErr(op, r)
			trace("%v", err)
			return err
		}
	}
	return nil
}
func main() {
	defer func() {
		if e := recover(); e != nil {
			trace("Stopped: %v", e)
			msg(fmt.Sprint(e)+"\n\nFor display recovery, press Win+P and choose Extend.", 16)
		}
	}()
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "DeskPlusTV")
	check(os.MkdirAll(dir, 0700))
	exe, _ := os.Executable()
	action := map[string]string{"pc.exe": "desk", "tv.exe": "tv", "live.exe": "tray"}[strings.ToLower(filepath.Base(exe))]
	if len(os.Args) > 1 {
		action = os.Args[1]
	}
	if action == "" {
		action = "toggle"
	}
	controller := action == "controller"
	if controller {
		action = "toggle"
	}
	switch action {
	case "tray":
		tray(dir)
		return
	case "settings", "google":
		settings(dir, action == "google", false)
		return
	case "setup", "toggle", "desk", "tv", "saveDesk", "saveTV":
	default:
		return
	}
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\DeskTVSwitch3"))))
	if e == syscall.Errno(183) {
		if action == "setup" {
			msg("Another setup or switch is in progress.", 48)
		}
		return
	}
	if h == 0 {
		panic(e)
	}
	defer func() {
		if h != 0 {
			syscall.CloseHandle(syscall.Handle(h))
		}
	}()
	if action == "setup" {
		settings(dir, false, true)
		return
	}
	report, _ = os.Create(filepath.Join(dir, "LastSwitch.txt"))
	trace("DeskTV 4.8.1   %s", action)
	cur, readErr := readCurrent()
	if len(cur.Paths) == 0 && action != "desk" {
		panic(fmt.Errorf("Reading displays: %w", readErr))
	}
	file := func(s string) string { return filepath.Join(dir, s+".json") }
	if action == "saveDesk" || action == "saveTV" {
		name := "Desk"
		if action == "saveTV" {
			name = "TV"
		}
		check(validCapture(cur))
		if name == "TV" && len(cur.Paths) != 1 {
			panic("Enable only the TV before saving it.")
		}
		other := "Desk"
		if name == "Desk" {
			other = "TV"
		}
		var prev Layout
		if b, e := os.ReadFile(file(other)); e == nil && json.Unmarshal(b, &prev) == nil {
			if name == "TV" {
				check(validPair(prev, cur))
			} else {
				check(validPair(cur, prev))
			}
		}
		if msg("Save the current layout as "+name+"?", 36) != 6 {
			return
		}
		b, e := json.Marshal(cur)
		check(e)
		check(os.WriteFile(file(name)+".tmp", b, 0600))
		check(os.Rename(file(name)+".tmp", file(name)))
		msg(name+" saved.", 64)
		return
	}
	load := func(s string) Layout {
		b, e := os.ReadFile(file(s))
		if e != nil {
			panic("Run Save " + s + " first.")
		}
		var l Layout
		check(json.Unmarshal(b, &l))
		if len(l.Paths) == 0 || len(l.Paths) != len(l.Names) || len(l.Modes) == 0 {
			panic("Invalid saved layout.")
		}
		return l
	}
	k := 0
	if action == "tv" || action == "toggle" && same(cur, load("Desk")) {
		k = 1
	}
	target := load([]string{"Desk", "TV"}[k])
	trace("Active screens: %d. Requested: %s", len(cur.Paths), []string{"PC", "TV"}[k])
	t := prefs(dir)
	switched := !same(cur, target)
	if switched {
		if k == 1 {
			trace("TV preparation: wake=%v, input=%v, menu=%v", t.Wake, t.Input, t.Menu)
			if err := prepareTV(dir, t, &target); err != nil {
				trace("TV preparation: %v", err)
				panic(err)
			}
			trace("TV ready")
		} else {
			check(refreshRoutes(&target, 5))
		}

		if len(cur.Paths) == 0 {
			check(apply(target))
			if !stable(target, safeRead, time.Sleep) {
				panic("Could not verify the restored desk.")
			}
		} else {
			trace("Starting Windows layout change")
			check(change(cur, target, apply, safeRead, time.Sleep))
			trace("Display change verified")
		}
	}
	if switched && k == 0 && t.Sleep && len(cur.Names) == 1 {
		b, _ := os.ReadFile(file("TV"))
		var previous Layout
		if json.Unmarshal(b, &previous) == nil && same(cur, previous) {
			if _, err := command(dir, t, "sleep"); err != nil {
				msg("Monitors restored. TV standby failed: "+err.Error(), 48)
			}
		}
	}
	syscall.CloseHandle(syscall.Handle(h))
	h = 0
	extras(dir, k, target, controller)
	trace("Finished")
}
