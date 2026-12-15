package main

import (
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

type padControl struct {
	feedback     string
	previewHolds [4]padHold
	lastHit      time.Time
	lastTrigger  time.Time
	changes      chan padConfig
	dir          string
	proc         *windows.LazyProc
	saved, draft padConfig
	capture      bool
	record       padRecord
	samples      [4]padSample
	holds        [4]padHold
	check        [4]time.Time
}

func newPad(dir string) *padControl {
	p := &padControl{dir: dir, saved: padConfig{HoldMS: 1500}}
	for _, dll := range []string{"xinput1_4.dll", "xinput9_1_0.dll"} {
		proc := windows.NewLazySystemDLL(dll).NewProc("XInputGetState")
		if proc.Find() == nil {
			p.proc = proc
			break
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "controller.json")); err == nil {
		var c padConfig
		if json.Unmarshal(data, &c) == nil && c.valid() {
			p.saved = c
		}
	}
	return p
}
func (p *padControl) connected() bool {
	for _, s := range p.samples {
		if s.connected {
			return true
		}
	}
	return false
}
func (p *padControl) poll(now time.Time) {
	if p.proc == nil {
		return
	}
	for i := range p.samples {
		if !p.samples[i].connected && now.Before(p.check[i]) {
			continue
		}
		var state struct {
			Packet uint32
			Keys   uint16
			L, R   byte
			Axis   [4]int16
		}
		r, _, _ := p.proc.Call(uintptr(i), uintptr(unsafe.Pointer(&state)))
		p.samples[i] = padSample{r == 0, padMask(state.Keys, state.L, state.R)}
		p.check[i] = now.Add(900 * time.Millisecond)
	}
}
func (p *padControl) monitor(w uintptr) {
	p.changes = make(chan padConfig, 1)
	worker := &padControl{proc: p.proc, saved: p.saved}
	ch := p.changes
	go func() {
		var ticker *time.Ticker
		var ticks <-chan time.Time
		set := func(c padConfig) {
			if ticker != nil {
				ticker.Stop()
				ticker = nil
				ticks = nil
			}
			worker.saved = c
			worker.holds = [4]padHold{}
			worker.check = [4]time.Time{}
			if c.Buttons != 0 && worker.proc != nil {
				ticker = time.NewTicker(35 * time.Millisecond)
				ticks = ticker.C
			}
		}
		set(worker.saved)
		for {
			select {
			case c := <-ch:
				set(c)
			case <-ticks:
				worker.poll(time.Now())
				now := time.Now()
				for i, s := range worker.samples {
					if worker.holds[i].step(now, s.connected, s.mask, worker.saved) {
						worker.holds = [4]padHold{}
						u.NewProc("PostMessageW").Call(w, 0x8012, uintptr(worker.saved.Buttons), uintptr(worker.saved.HoldMS))
						break
					}
				}
			}
		}
	}()
}
func (p *padControl) syncWorker(c padConfig) {
	select {
	case <-p.changes:
	default:
	}
	p.changes <- c
}
func (p *padControl) tick(e *keyEditor) {
	now := time.Now()
	connected := p.connected()
	p.poll(now)
	{
		p.holds = [4]padHold{}
		changed := connected != p.connected()
		if p.capture {
			prev := p.record.peak
			value, finished := p.record.read(p.samples)
			if prev != value {
				changed = true
			}
			if finished {
				p.capture = false
				changed = true
				candidate := padConfig{value, p.draft.HoldMS}
				if candidate.valid() {
					p.draft = candidate
				} else {
					msg("Choose up to four buttons.", 48)
				}
			}
		}
		line := preview(p.samples, &p.previewHolds, p.draft, now)
		if !p.lastTrigger.IsZero() && strings.HasPrefix(line, "Press buttons") {
			line = "Last shortcut detected at " + p.lastTrigger.Format("15:04:05") + ". Press buttons to test."
		}
		if p.capture {
			line = "Recording… Press your combination and release all buttons."
		} else if strings.Contains(line, "Matched!") {
			p.lastHit = now
		} else if now.Sub(p.lastHit) < 1800*time.Millisecond {
			line = p.feedback
		}
		if line != p.feedback {
			p.feedback = line
			changed = true
		}
		if changed {
			e.redraw()
		}
		return
	}
}
func (e *keyEditor) padRedraw() {
	p := e.pad
	s := padLabel(p.draft.Buttons)
	if p.capture {
		s = "Press and release…"
		if p.record.peak != 0 {
			s = padLabel(p.record.peak)
		}
	}
	for id, t := range map[int]string{10: s, 11: p.draft.duration()} {
		u.NewProc("SetWindowTextW").Call(e.controls[id], uintptr(unsafe.Pointer(wide(t))))
	}
	u.NewProc("RedrawWindow").Call(e.w, 0, 0, 0x85)
}
func (e *keyEditor) padAction(id uintptr) {
	p := e.pad
	switch id {
	case 10:
		if p.proc == nil {
			msg("XInput is unavailable on this PC.", 48)
			return
		}
		p.capture = !p.capture
		p.record = padRecord{}
		if p.capture {
			p.record.read(p.samples)
		}
	case 11:
		p.capture = false
		m, _, _ := u.NewProc("CreatePopupMenu").Call()
		defer u.NewProc("DestroyMenu").Call(m)
		for _, v := range []int{250, 500, 1000, 1500, 2000, 2500, 3000, 4000} {
			t := padConfig{HoldMS: v}
			flag := uintptr(0)
			if v == p.draft.HoldMS {
				flag = 8
			}
			u.NewProc("AppendMenuW").Call(m, flag, uintptr(v), uintptr(unsafe.Pointer(wide(t.duration()))))
		}
		var r rect
		u.NewProc("GetWindowRect").Call(e.controls[11], uintptr(unsafe.Pointer(&r)))
		v, _, _ := u.NewProc("TrackPopupMenu").Call(m, 0x102, uintptr(r.L), uintptr(r.B), 0, e.w, 0)
		if v != 0 {
			p.draft.HoldMS = int(v)
		}
	case 20:
		p.capture = false
		p.draft.Buttons = 0
	case 31:
		p.capture = false
		p.draft = padConfig{Buttons: menuX, HoldMS: 500}
	case 30:
		p.capture = false
		p.draft = padConfig{Buttons: 0x30, HoldMS: 1500}
	case 1:
		if p.capture {
			msg("Release your chosen buttons or click the recording field to cancel.", 48)
			return
		}
		if err := storeTV(p.dir, "controller.json", p.draft); err != nil {
			msg(err.Error(), 16)
			return
		}
		p.saved = p.draft
		p.holds = [4]padHold{}
		u.NewProc("DestroyWindow").Call(e.w)
		return
	case 2:
		u.NewProc("DestroyWindow").Call(e.w)
		return
	default:
		return
	}
	p.previewHolds = [4]padHold{}
	p.lastHit = time.Time{}
	e.padRedraw()
}
func toggleStandby(dir string) {
	t := prefs(dir)
	if !t.Sleep {
		if !valid(t.Host) {
			msg("Pair your TV in Google TV settings first.", 48)
			return
		}
		if _, err := creds(dir); err != nil {
			msg(err.Error(), 48)
			return
		}
	}
	t.Sleep = !t.Sleep
	if err := storeTV(dir, "television.json", t); err != nil {
		msg(err.Error(), 16)
	}
}
