package main

import (
	"errors"
	"testing"
	"time"
	"unsafe"
)

func layout(s string) Layout { return Layout{Names: []string{s}, Paths: []Path{{15: 1}}} }
func TestStructSizes(t *testing.T) {
	if unsafe.Sizeof(Path{}) != 72 || unsafe.Sizeof(Mode{}) != 64 {
		t.Fatal()
	}
}
func TestIdentification(t *testing.T) {
	a := layout("TV")
	b := layout("PC")
	if ready(a, a) != nil || ready(a, b) == nil || same(a, b) || same(Layout{}, Layout{}) {
		t.Fatal()
	}
	b = layout("TV")
	b.Paths[0][15] = 0
	if ready(a, b) == nil {
		t.Fatal()
	}
	if !same(Layout{Names: []string{"a", "b", "c"}}, Layout{Names: []string{"c", "a", "b"}}) {
		t.Fatal()
	}
}
func TestSwitch(t *testing.T) {
	for _, test := range []string{"success", "transient", "rollback", "failed restore", "refused"} {
		t.Run(test, func(t *testing.T) {
			old, next := layout("pc"), layout("tv")
			reads, calls := 0, 0
			apply := func(l Layout) error {
				calls++
				if calls == 2 && !same(l, old) {
					t.Fatal()
				}
				if test == "refused" || test == "failed restore" && calls == 2 {
					return errors.New("driver")
				}
				return nil
			}
			read := func() Layout {
				reads++
				if calls == 2 || test == "refused" {
					return old
				}
				if test == "transient" && reads == 2 || test == "rollback" || test == "failed restore" {
					return Layout{}
				}
				return next
			}
			err := change(old, next, apply, read, func(time.Duration) {})
			if (err == nil) != (test == "success" || test == "transient") {
				t.Fatal(err)
			}
			if test == "transient" && reads != 4 {
				t.Fatal(reads)
			}
			if (calls == 2) != (test == "rollback" || test == "failed restore") {
				t.Fatal(calls)
			}
		})
	}
}

func TestReboot(t *testing.T) {
	old := layout("TV")
	old.Paths[0] = Path{1, 2, 3, 0, 0, 1, 2, 4, 1, 15: 1}
	old.Modes = []Mode{{1, 3, 1, 2, 3840, 2160}, {2, 4, 1, 2}}
	live := Layout{Names: []string{"TV", "TV"}, Paths: []Path{{2: 0, 15: 1}, {9, 10, 3, 0, 0, 9, 10, 6, 15: 1}}}
	n, e := rebind(old, live)
	if e != nil || n.Paths[0][0] != 9 || n.Paths[0][6] != 10 || n.Paths[0][7] != 6 || n.Modes[0][2] != 9 || n.Modes[1][1] != 6 || n.Modes[1][3] != 10 || n.Modes[0][4] != 3840 || old.Paths[0][0] != 1 || old.Modes[1][1] != 4 {
		t.Fatal(n, e)
	}
	live.Paths[0][2] = 3
	if ready(old, live) == nil {
		t.Fatal("ambiguous route accepted")
	}
}
func TestSteamSource(t *testing.T) {
	if launchSteam(0, true, true, true) || launchSteam(1, false, true, true) || launchSteam(1, true, false, false) || !launchSteam(1, true, false, true) || !launchSteam(1, true, true, false) {
		t.Fatal("unexpected launch policy")
	}
}
