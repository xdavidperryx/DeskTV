package main

import (
	"fmt"
	"time"
)

type Path [18]uint32
type Mode [16]uint32
type Layout struct {
	Paths  []Path
	Modes  []Mode
	Names  []string
	Labels []string
}

func same(a, b Layout) bool {
	if len(a.Names) != len(b.Names) || len(a.Names) == 0 {
		return false
	}
	seen := map[string]int{}
	for _, n := range a.Names {
		seen[n]++
	}
	for _, n := range b.Names {
		seen[n]--
		if seen[n] < 0 {
			return false
		}
	}
	return true
}

func launchSteam(mode int, enabled, anySource, controller bool) bool {
	return mode == 1 && enabled && (controller || anySource)
}
func ready(l, avail Layout) error { _, err := rebind(l, avail); return err }

// QDC_ALL_PATHS may offer several sources for one monitor. Preserve the
// saved source number and require an unambiguous target device path.
func rebind(l, avail Layout) (Layout, error) {
	if len(l.Paths) == 0 || len(l.Paths) != len(l.Names) || len(avail.Paths) != len(avail.Names) {
		return Layout{}, fmt.Errorf("Incomplete display list")
	}
	out := l
	out.Paths = append([]Path(nil), l.Paths...)
	out.Modes = append([]Mode(nil), l.Modes...)
	for i, p := range l.Paths {
		var match Path
		found := false
		for j, q := range avail.Paths {
			if q[15] == 0 || l.Names[i] == "" || avail.Names[j] != l.Names[i] || q[2] != p[2] {
				continue
			}
			if found && (q[0] != match[0] || q[1] != match[1] || q[5] != match[5] || q[6] != match[6] || q[7] != match[7]) {
				return Layout{}, fmt.Errorf("Multiple display routes match screen %d. Run Display setup.", i+1)
			}
			match = q
			found = true
		}
		if !found {
			return Layout{}, fmt.Errorf("Saved screen %d unavailable. Check power and input, then retry Display setup if needed.", i+1)
		}
		for _, base := range []int{0, 5} {
			copy(out.Paths[i][base:base+3], match[base:base+3])
			idx := p[base+3]
			if idx == ^uint32(0) || len(out.Modes) == 0 {
				continue
			}
			if uint64(idx) >= uint64(len(out.Modes)) || out.Modes[idx][0] != uint32(base/5+1) {
				return Layout{}, fmt.Errorf("Invalid saved mode. Run Display setup.")
			}
			m := &out.Modes[idx]
			m[1], m[2], m[3] = match[base+2], match[base], match[base+1]
		}
	}
	return out, nil
}
func stable(l Layout, read func() Layout, wait func(time.Duration)) bool {
	hits := 0
	for i := 0; i < 20; i++ {
		wait(400 * time.Millisecond)
		if same(read(), l) {
			hits++
			if hits >= 2 {
				return true
			}
		} else {
			hits = 0
		}
	}
	return false
}
func change(old, next Layout, apply func(Layout) error, read func() Layout, wait func(time.Duration)) error {
	err := apply(next)
	if err == nil && stable(next, read, wait) {
		return nil
	}
	if err == nil {
		err = fmt.Errorf("The requested displays did not stabilize")
	}
	if same(read(), old) && stable(old, read, wait) {
		return fmt.Errorf("%v. Previous displays are active.", err)
	}
	if e := apply(old); e != nil {
		return fmt.Errorf("%v. Recovery failed: %v", err, e)
	}
	if !stable(old, read, wait) {
		return fmt.Errorf("%v. Could not confirm recovery.", err)
	}
	return fmt.Errorf("%v. Previous displays restored.", err)
}
