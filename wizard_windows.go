package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

func openDisplaySettings() {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(wide("ms-settings:display"))), 0, 0, 1)
	if r <= 32 {
		msg("Open Windows Settings > System > Display.", 48)
	}
}
func (s *setupState) refresh() {
	s.active, s.err = readCurrent()
	if 4*s.page >= len(s.active.Paths) {
		s.page = 0
	}
}
func (s *setupState) advance(dir string) error {
	before := s.active
	s.refresh()
	if e := s.problem(); e != nil {
		return e
	}
	if !matchesPreview(before, s.active) {
		return fmt.Errorf("Windows changed the display list. Review the refreshed screens and try again.")
	}
	if s.step == 0 {
		s.desk = s.active
		s.step = 1
		s.page = 0
		return nil
	}
	if s.step == 1 {
		s.television = s.active
		s.step = 2
		return nil
	}
	if !matchesPreview(s.active, s.television) {
		s.step = 1
		return fmt.Errorf("The TV settings changed. Confirm the TV again.")
	}
	return s.finish(dir)
}
func (s *setupState) finish(dir string) error {
	if e := validPair(s.desk, s.television); e != nil {
		return e
	}
	if err := change(s.television, s.desk, apply, safeRead, time.Sleep); err != nil {
		return fmt.Errorf("Could not restore the desk. %w", err)
	}
	s.step = 0
	s.refresh()
	if err := savePair(dir, s.desk, s.television); err != nil {
		return fmt.Errorf("Your monitors are back. Saving profiles failed: %w", err)
	}
	s.step = 3
	return nil
}

// The setup process holds the switch mutex until both new profiles are installed.
// Keep a backup of each old profile; restore the first file if the second fails.
func savePair(dir string, d, t Layout) error {
	paths := [2]string{filepath.Join(dir, "Desk.json"), filepath.Join(dir, "TV.json")}
	var prior [2][]byte
	for i, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		if e == nil {
			prior[i] = b
			if err := os.WriteFile(path+".bak", b, 0600); err != nil {
				return err
			}
		}
	}
	for i, v := range []Layout{d, t} {
		if e := storeTV(dir, filepath.Base(paths[i]), v); e != nil {
			if i == 1 {
				var re error
				if prior[0] == nil {
					re = os.Remove(paths[0])
				} else {
					re = storeTV(dir, filepath.Base(paths[0]), json.RawMessage(prior[0]))
				}
				if re != nil {
					return fmt.Errorf("%w. Check the .bak files in %s", e, dir)
				}
			}
			return e
		}
	}
	return nil
}
