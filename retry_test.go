package main

import (
	"fmt"
	"syscall"
	"testing"
	"time"
)

func TestWindowsRetry(t *testing.T) {
	l := layout("tv")
	l.Paths[0][3] = 1
	l.Paths[0][12] = 144
	l.Paths[0][13] = 1
	l.Modes = []Mode{{2}, {1, 0, 0, 0, 3840, 2160}}
	for _, s := range []string{"success", "busy", "timing", "late", "fail", "denied"} {
		t.Run(s, func(t *testing.T) {
			calls, waits := 0, 0
			apply := func(c Layout) error {
				calls++
				if s == "success" || s == "busy" && calls == 3 {
					return nil
				}
				if s == "denied" {
					return syscall.Errno(5)
				}
				if s == "timing" && calls == 6 {
					if c.Paths[0][8] != ^uint32(0) || c.Paths[0][3] != 0 || c.Paths[0][12] != 144 || len(c.Modes) != 1 || c.Modes[0][4] != 3840 {
						t.Fatal("lost source or refresh")
					}
					return nil
				}
				return fmt.Errorf("display: %w", syscall.Errno(31))
			}
			err := tryLayout(l, apply, func() Layout {
				if s == "late" {
					return l
				}
				return layout("desk")
			}, func(time.Duration) { waits++ }, func(string, ...any) {})
			if (err != nil) != (s == "fail" || s == "denied") || calls != map[string]int{"success": 1, "busy": 3, "timing": 6, "late": 1, "fail": 7, "denied": 1}[s] || l.Paths[0][8] != 0 || s == "success" && waits != 0 {
				t.Fatal(err, calls, waits)
			}
		})
	}
}
