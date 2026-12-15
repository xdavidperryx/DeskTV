package main

import (
	"fmt"
	"math/bits"
	"strings"
	"time"
)

type padConfig struct {
	Buttons uint32
	HoldMS  int
}

var padNames = []string{"Up", "Down", "Left", "Right", "Menu", "View", "LS", "RS", "LB", "RB", "", "", "A", "B", "X", "Y", "LT", "RT"}

func padLabel(mask uint32) string {
	var names []string
	for i, name := range padNames {
		if mask&(1<<i) != 0 && name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "Record buttons"
	}
	return strings.Join(names, " + ")
}
func padMask(keys uint16, lt, rt byte) uint32 {
	m := uint32(keys) & 0xf3ff
	if lt >= 128 {
		m |= 1 << 16
	}
	if rt >= 128 {
		m |= 1 << 17
	}
	return m
}
func (c padConfig) valid() bool {
	n := bits.OnesCount32(c.Buttons)
	return c.Buttons & ^uint32(0x3f3ff) == 0 && n <= 4 && c.HoldMS >= 250 && c.HoldMS <= 4000
}
func (c padConfig) duration() string {
	if c.HoldMS == 250 {
		return "0.25 seconds"
	}
	return fmt.Sprintf("%.1f seconds", float64(c.HoldMS)/1000)
}

type padHold struct {
	armed bool
	since time.Time
	last  time.Time
}

func (p *padHold) step(now time.Time, online bool, buttons uint32, c padConfig) bool {
	if !online || c.Buttons == 0 {
		*p = padHold{}
		return false
	}
	if buttons == 0 {
		*p = padHold{armed: true}
		return false
	}
	if !p.armed || !matches(buttons, c.Buttons) {
		p.since = time.Time{}
		return false
	}
	if p.since.IsZero() || now.Sub(p.last) > 750*time.Millisecond {
		p.since = now
	}
	p.last = now
	if now.Sub(p.since) < time.Duration(c.HoldMS)*time.Millisecond {
		return false
	}
	*p = padHold{}
	return true
}

type padSample struct {
	connected bool
	mask      uint32
}
type padRecord struct {
	slot  int
	peak  uint32
	ready [4]bool
}

func (p *padRecord) read(states [4]padSample) (uint32, bool) {
	for i, s := range states {
		if p.peak != 0 && p.slot != i {
			continue
		}
		if !s.connected {
			p.ready[i] = false
			if p.peak != 0 {
				p.peak = 0
			}
			continue
		}
		if s.mask == 0 {
			p.ready[i] = true
			if p.peak != 0 {
				return p.peak, true
			}
			continue
		}
		if !p.ready[i] {
			continue
		}
		if bits.OnesCount32(s.mask) > bits.OnesCount32(p.peak) {
			p.slot = i
			p.peak = s.mask
		}
	}
	return p.peak, false
}

const menuX uint32 = 0x4010

func matches(mask, required uint32) bool {
	return required != 0 && (mask == required || bits.OnesCount32(required) >= 2 && mask&required == required)
}
func preview(samples [4]padSample, holds *[4]padHold, c padConfig, now time.Time) string {
	text := "Press buttons to test here. Save and close to switch displays."
	active := false
	for i, s := range samples {
		p := &holds[i]
		hit := p.step(now, s.connected, s.mask, c)
		if !s.connected || s.mask == 0 {
			continue
		}
		label := fmt.Sprintf("Pad %d   •   %s", i+1, padLabel(s.mask))
		if !matches(s.mask, c.Buttons) {
			if !active {
				text = label
			}
			continue
		}
		active = true
		if hit {
			return label + "   •   Matched! Release, save and close to switch."
		}
		if !p.armed {
			text = label + "   •   Release all buttons to rearm"
			continue
		}
		percent := now.Sub(p.since).Milliseconds() * 100 / int64(c.HoldMS)
		text = fmt.Sprintf("%s   •   Hold %d%%", label, (percent/10)*10)
	}
	return text
}
