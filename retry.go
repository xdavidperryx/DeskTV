package main

import (
	"errors"
	"fmt"
	"syscall"
	"time"
)

func transient(e error) bool {
	for _, v := range []syscall.Errno{31, 21, 122, 170, 1167, 1237, 1610} {
		if errors.Is(e, v) {
			return true
		}
	}
	return false
}

// Keep the desktop dimensions, position and requested refresh, but let Windows
// rebuild output timing. Never modify the saved arrays used for rollback.
func timingRequest(l Layout) (Layout, bool) {
	out := Layout{Paths: append([]Path(nil), l.Paths...), Names: l.Names}
	indices := map[uint32]uint32{}
	for i, p := range l.Paths {
		s := p[3]
		if uint64(s) >= uint64(len(l.Modes)) || l.Modes[s][0] != 1 {
			return Layout{}, false
		}
		if _, ok := indices[s]; !ok {
			indices[s] = uint32(len(out.Modes))
			out.Modes = append(out.Modes, l.Modes[s])
		}
		out.Paths[i][3] = indices[s]
		out.Paths[i][8] = ^uint32(0)
	}
	return out, true
}
func tryLayout(l Layout, set func(Layout) error, read func() Layout, wait func(time.Duration), trace func(string, ...any)) error {
	e := set(l)
	if e == nil || !transient(e) {
		return e
	}
	first := e
	for i, delay := range []int{250, 500, 900, 1300, 1800, 2000} {
		trace("Retry %d after %v", i+1, e)
		wait(time.Duration(delay) * time.Millisecond)
		if same(read(), l) {
			return nil
		}
		candidate := l
		if i >= 4 {
			if fresh, ok := timingRequest(l); ok {
				candidate = fresh
				trace("Requesting current output timings")
			}
		}
		e = set(candidate)
		if e == nil {
			return nil
		}
		if !transient(e) {
			break
		}
	}
	if same(read(), l) {
		return nil
	}
	return fmt.Errorf("Initial failure: %v. Last attempt: %w", first, e)
}
