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

type Options struct {
	Audio, Steam, SteamAnySource bool
	Output                       [2]string
	HDR                          [2]int
}

func readOptions(dir string) (o Options) {
	b, e := os.ReadFile(filepath.Join(dir, "settings.json"))
	if os.IsNotExist(e) {
		return
	}
	check(e)
	check(json.Unmarshal(b, &o))
	return
}

type device struct{ ID, Name string }

var ole = syscall.NewLazyDLL("ole32.dll")

func hr(r uintptr) {
	if int32(r) < 0 {
		panic(fmt.Sprintf("Windows audio error 0x%08X", uint32(r)))
	}
}
func guid(s string) *[16]byte {
	p := new([16]byte)
	r, _, _ := ole.NewProc("CLSIDFromString").Call(uintptr(unsafe.Pointer(wide("{"+s+"}"))), uintptr(unsafe.Pointer(p)))
	hr(r)
	return p
}

type com struct{ vt *[32]uintptr }

//go:uintptrescapes
func (c *com) call(i int, args ...uintptr) {
	r, _, _ := syscall.SyscallN(c.vt[i], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	if i != 2 {
		hr(r)
	}
}
func create(cl, id string) *com {
	var c *com
	r, _, _ := ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(guid(cl))), 0, 1, uintptr(unsafe.Pointer(guid(id))), uintptr(unsafe.Pointer(&c)))
	hr(r)
	return c
}
func str(p *uint16) string {
	if p == nil {
		return ""
	}
	return syscall.UTF16ToString((*[32768]uint16)(unsafe.Pointer(p))[:])
}
func endpoint(list *com, i uint32) (d device) {
	defer func() { recover() }()
	var dev, store *com
	list.call(4, uintptr(i), uintptr(unsafe.Pointer(&dev)))
	defer dev.call(2)
	var p *uint16
	dev.call(5, uintptr(unsafe.Pointer(&p)))
	d.ID = str(p)
	ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(p)))
	d.Name = d.ID
	dev.call(4, 0, uintptr(unsafe.Pointer(&store)))
	defer store.call(2)
	key := struct {
		ID  [16]byte
		PID uint32
	}{*guid("a45c254e-df1c-4efd-8020-67d146a850e0"), 14}
	var v struct {
		Kind  uint16
		Pad   [6]byte
		Text  *uint16
		Extra uintptr
	}
	store.call(5, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&v)))
	defer ole.NewProc("PropVariantClear").Call(uintptr(unsafe.Pointer(&v)))
	if v.Kind == 31 {
		d.Name = str(v.Text)
	}
	return
}
func audio(id string) (out []device, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	hr(r)
	defer ole.NewProc("CoUninitialize").Call()
	e := create("bcde0395-e52f-467c-8e3d-c4579291692e", "a95664d2-9614-4f35-a746-de8db63617e6")
	defer e.call(2)
	var list *com
	mask := uintptr(9)
	if id != "" {
		mask = 1
	}
	e.call(3, 0, mask, uintptr(unsafe.Pointer(&list)))
	defer list.call(2)
	var n uint32
	list.call(3, uintptr(unsafe.Pointer(&n)))
	for i := uint32(0); i < n; i++ {
		d := endpoint(list, i)
		if d.ID == "" {
			continue
		}
		if id == "" {
			out = append(out, d)
		} else if strings.EqualFold(id, d.ID) {
			policy := create("870af99c-171d-4f9e-af0d-e63df40c2bc9", "f8679f50-850a-41cf-9c72-430f290290c8")
			defer policy.call(2)
			for role := uintptr(0); role < 2; role++ {
				policy.call(13, uintptr(unsafe.Pointer(wide(id))), role)
			}
			return out, nil
		}
	}
	if id != "" {
		err = fmt.Errorf("Selected audio output is unavailable. Check Settings.")
	}
	return
}
func hdr(p Path, on bool) error {
	var d [9]uint32
	copy(d[2:5], p[5:8])
	get := func(kind, size uint32) bool {
		d[0] = kind
		d[1] = size
		r, _, _ := u.NewProc("DisplayConfigGetDeviceInfo").Call(uintptr(unsafe.Pointer(&d[0])))
		return r == 0
	}
	kind := uint32(16)
	if get(15, 36) {
		if d[5]&16 == 0 {
			return nil
		}
	} else {
		kind = 10
		if !get(9, 32) || d[5]&1 == 0 {
			return nil
		}
	}
	d[0] = kind
	d[1] = 24
	d[5] = 0
	if on {
		d[5] = 1
	}
	r, _, _ := u.NewProc("DisplayConfigSetDeviceInfo").Call(uintptr(unsafe.Pointer(&d[0])))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func extras(dir string, k int, l Layout, controller bool) {
	defer func() {
		if x := recover(); x != nil {
			msg(fmt.Sprint("Optional settings error: ", x), 48)
		}
	}()
	o := readOptions(dir)
	var warnings []string
	if o.HDR[k] != 0 {
		for _, p := range l.Paths {
			if err := hdr(p, o.HDR[k] == 1); err != nil {
				warnings = append(warnings, "HDR: "+err.Error())
			}
		}
	}
	if o.Audio && o.Output[k] != "" {
		var err error
		for i := 0; i < 8; i++ {
			if !same(safeRead(), l) {
				time.Sleep(time.Second)
				err = fmt.Errorf("Layout changed while waiting for audio")
				continue
			}
			_, err = audio(o.Output[k])
			if err == nil {
				break
			}
			time.Sleep(time.Second)
		}
		if err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	if launchSteam(k, o.Steam, o.SteamAnySource, controller) && same(safeRead(), l) {
		r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(wide("steam://open/bigpicture"))), 0, 0, 1)
		if r <= 32 {
			warnings = append(warnings, "Could not launch Steam.")
		}
	}
	if len(warnings) > 0 {
		msg(strings.Join(warnings, "\n"), 48)
	}
}
