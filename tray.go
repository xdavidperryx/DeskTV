package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func wide(s string) *uint16 { p, e := syscall.UTF16PtrFromString(s); check(e); return p }

type notification struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	Rest                [680]byte
}

func status(dir string) (result int) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	c := query()
	for i, s := range []string{"Desk", "TV"} {
		b, e := os.ReadFile(filepath.Join(dir, s+".json"))
		var l Layout
		if e == nil && json.Unmarshal(b, &l) == nil && same(c, l) {
			return i + 1
		}
	}
	return 0
}
func tray(dir string) {
	runtime.LockOSThread()
	exe, e := os.Executable()
	check(e)
	base := filepath.Dir(exe)
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\DeskTVLive2"))))
	if e == syscall.Errno(183) {
		return
	}
	if h == 0 {
		panic(e)
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	w, _, e := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80000000, 0, 0, 0, 0, 0, 0, 0, 0)
	if w == 0 {
		panic(e)
	}
	n := notification{Size: 976, Window: w, ID: 1, Flags: 7, Callback: 0x8001}
	if unsafe.Sizeof(n) != 976 {
		panic("Requires x64")
	}
	shell := syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	notify := func(a uintptr) bool { r, _, _ := shell.Call(a, uintptr(unsafe.Pointer(&n))); return r != 0 }
	icons := [3]uintptr{}
	icons[0], _, _ = u.NewProc("LoadIconW").Call(0, 32512)
	mod, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	for i, id := range []uintptr{1, 10} {
		r, _, err := u.NewProc("LoadImageW").Call(mod, id, 1, 32, 32, 0)
		if r == 0 {
			panic(err)
		}
		icons[i+1] = r
	}
	last := -1
	refresh := func() {
		k := status(dir)
		if k == last {
			return
		}
		n.Icon = icons[k]
		copy(n.Tip[:], syscall.StringToUTF16([]string{"Unknown layout", "PC", "TV"}[k]+" | Click to switch, right-click for menu"))
		if (last >= 0 && notify(1)) || notify(0) {
			last = k
		} else {
			last = -1
		}
	}
	restart, _, _ := u.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	var old uintptr
	var clicked time.Time
	keys := readKeys(dir)
	release := func(keys []shortcut) {
		for _, k := range keys {
			if k.active {
				u.NewProc("UnregisterHotKey").Call(w, k.id)
			}
		}
	}
	bind := func(keys []shortcut) {
		registerKeys(keys, func(id, mods, key uintptr) error {
			r, _, err := u.NewProc("RegisterHotKey").Call(w, id, mods, key)
			if r == 0 {
				return err
			}
			return nil
		})
	}
	editor := &keyEditor{current: keys, capture: -1}
	editor.apply = func(draft []shortcut) error {
		return commitKeys(keys, draft, release, bind, func(v []shortcut) error { return storeTV(dir, "shortcuts.json", preferences(v)) })
	}
	run := func(action string) {
		if (action == "toggle" || action == "controller") && time.Since(clicked) < 2*time.Second {
			return
		}
		if action == "toggle" || action == "controller" {
			clicked = time.Now()
		}
		go func() {
			cmd := exec.Command(filepath.Join(base, "DeskTV.exe"), action)
			if err := cmd.Run(); err != nil {
				msg("Starting DeskTV.exe from the tray: "+err.Error(), 16)
			}
		}()
	}
	pad := newPad(dir)
	pad.monitor(w)
	padEditor := &keyEditor{capture: -1, pad: pad}
	proc := syscall.NewCallback(func(hwnd, m, a, b uintptr) uintptr {
		switch m {
		case restart:
			last = -1
			refresh()
			return 0
		case 0x8012:
			if padEditor.w == 0 && a != 0 && a == uintptr(pad.saved.Buttons) && b == uintptr(pad.saved.HoldMS) {
				pad.lastTrigger = time.Now()
				run("controller")
			}
			return 0
		case 0x113, 0x7e:
			if m == 0x113 && a == 2 {
				if padEditor.w == 0 {
					u.NewProc("KillTimer").Call(w, 2)
					return 0
				}
				pad.tick(padEditor)
				return 0
			}
			refresh()
			return 0
		case 0x312:
			for _, k := range keys {
				if k.active && a == k.id && b>>16 == k.Key && b&15 == k.Mods {
					run(k.action)
					break
				}
			}
			return 0
		case 0x8001:
			if b == 0x205 {
				switch menu(w, dir) {
				case 9:
					editor.open()
				case 10:
					padEditor.open()
					if padEditor.w != 0 {
						pad.syncWorker(padConfig{})
					}
					u.NewProc("SetTimer").Call(w, 2, 50, 0)
				case 11:
					toggleStandby(dir)
				}
			}
			if b == 0x202 {
				run("toggle")
			}
			return 0
		}
		r, _, _ := u.NewProc("CallWindowProcW").Call(old, hwnd, m, a, b)
		return r
	})
	old, _, e = u.NewProc("SetWindowLongPtrW").Call(w, ^uintptr(3), proc)
	if old == 0 {
		panic(e)
	}
	refresh()
	defer notify(2)
	bind(keys)
	defer release(keys)
	for _, k := range keys {
		if k.err != nil {
			editor.open()
			break
		}
	}
	u.NewProc("SetTimer").Call(w, 1, 5000, 0)

	var event [6]uintptr
	for {
		r, _, _ := u.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&event)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if padEditor.w != 0 && (event[0] == padEditor.w || isChild(padEditor.w, event[0])) {
			if ok, _, _ := u.NewProc("IsDialogMessageW").Call(padEditor.w, uintptr(unsafe.Pointer(&event))); ok != 0 {
				continue
			}
		}
		if editor.w != 0 {
			if editor.keyboard(event) {
				continue
			}
			if event[0] == editor.w || isChild(editor.w, event[0]) {
				r, _, _ := u.NewProc("IsDialogMessageW").Call(editor.w, uintptr(unsafe.Pointer(&event)))
				if r != 0 {
					continue
				}
			}
		}
		u.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&event)))
		u.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&event)))
	}
}

func isChild(parent, h uintptr) bool { r, _, _ := u.NewProc("IsChild").Call(parent, h); return r != 0 }
