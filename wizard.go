package main

import (
	"fmt"

	"strings"
)

type setupState struct {
	step                     int
	active, desk, television Layout
	err                      error
	page                     int
}

func screenLine(l Layout, i int) string {
	if i < 0 || i >= len(l.Paths) {
		return ""
	}
	p := l.Paths[i]
	name := "Display"
	if i < len(l.Labels) && l.Labels[i] != "" {
		name = l.Labels[i]
	}
	if s := []rune(name); len(s) > 29 {
		name = string(s[:28]) + "…"
	}
	port := map[uint32]string{5: "HDMI", 10: "DP", 11: "Internal", 0x80000000: "Internal", 4: "DVI"}[p[9]]
	if port == "" {
		port = "Video"
	}
	var mode string
	if uint64(p[3]) < uint64(len(l.Modes)) {
		m := l.Modes[p[3]]
		if m[0] == 1 {
			mode = fmt.Sprintf("   •   %d × %d", m[4], m[5])
			if p[13] != 0 && p[12] != 0 {
				mode += fmt.Sprintf("   %.2f Hz", float64(p[12])/float64(p[13]))
			}
			if m[7] == 0 && m[8] == 0 {
				mode += "   •   Primary"
			}
		}
	}
	return fmt.Sprintf("%s   •   %s%s", name, port, mode)
}
func validCapture(l Layout) error {
	if len(l.Paths) == 0 || len(l.Paths) != len(l.Names) || len(l.Modes) == 0 {
		return fmt.Errorf("Waiting for Windows to identify your screens. Click Refresh.")
	}
	for _, s := range l.Names {
		if s == "" {
			return fmt.Errorf("A display has no device ID. Check its connection.")
		}
	}
	return nil
}
func validPair(d, t Layout) error {
	if e := validCapture(d); e != nil {
		return e
	}
	if e := validCapture(t); e != nil {
		return e
	}
	if len(t.Paths) != 1 {
		return fmt.Errorf("Leave only the TV enabled, then refresh.")
	}
	for _, s := range d.Names {
		if strings.EqualFold(s, t.Names[0]) {
			return fmt.Errorf("This screen is in your desk layout. Choose the TV or go back.")
		}
	}
	return nil
}
func matchesPreview(a, b Layout) bool {
	// Driver flags and mode indexes can change without changing the preview.
	if validCapture(a) != nil || validCapture(b) != nil || len(a.Paths) != len(b.Paths) {
		return false
	}
	for i, p := range a.Paths {
		q := b.Paths[i]
		if a.Names[i] != b.Names[i] || p[10] != q[10] || p[12] != q[12] || p[13] != q[13] || uint64(p[3]) >= uint64(len(a.Modes)) || uint64(q[3]) >= uint64(len(b.Modes)) {
			return false
		}
		m, n := a.Modes[p[3]], b.Modes[q[3]]
		if m[0] != 1 || n[0] != 1 || m[4] != n[4] || m[5] != n[5] || m[7] != n[7] || m[8] != n[8] {
			return false
		}
	}
	return true
}
func (s *setupState) problem() error {
	if s.err != nil {
		return s.err
	}
	if s.step == 0 {
		return validCapture(s.active)
	}
	return validPair(s.desk, s.active)
}
func itemsPrefix(step int) string {
	if step == 1 {
		return "TV    "
	}
	return "PC    "
}
