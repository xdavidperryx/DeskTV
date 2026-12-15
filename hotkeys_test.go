package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestShortcuts(t *testing.T) {
	ks := shortcuts()
	if ks[0].combo() != "Ctrl+Alt+T" || ks[1].combo() != "Ctrl+Alt+D" {
		t.Fatal(ks)
	}
	var calls int
	registerKeys(ks, func(id, m, k uintptr) error {
		calls++
		if m != 0x4003 {
			t.Fatal(m)
		}
		return errors.New("busy")
	})
	if calls != 2 || ks[0].active {
		t.Fatal("unexpected fallback")
	}
	if (binding{'T', 0}).valid() || (binding{123, 3}).valid() || !(binding{119, 0}).valid() {
		t.Fatal("validation")
	}
	used := map[uintptr]uintptr{}
	release := func(ks []shortcut) {
		for _, k := range ks {
			if k.active {
				delete(used, k.id)
			}
		}
	}
	bind := func(ks []shortcut) {
		registerKeys(ks, func(id, m, k uintptr) error {
			if k == 'X' {
				return errors.New("taken")
			}
			used[id] = k
			return nil
		})
	}
	bind(ks)
	d := shortcuts()
	d[0].binding = d[1].binding
	if commitKeys(ks, d, release, bind, nil) == nil || used[301] != 'T' {
		t.Fatal("duplicate accepted")
	}
	d[0].binding = binding{'X', 2}
	if commitKeys(ks, d, release, bind, nil) == nil || used[301] != 'T' || used[302] != 'D' {
		t.Fatal("rollback")
	}
	d[0].binding = binding{119, 0}
	d[1].binding = binding{}
	if commitKeys(ks, d, release, bind, func([]shortcut) error { return errors.New("disk") }) == nil || used[301] != 'T' {
		t.Fatal("write failure")
	}
	dir := t.TempDir()
	e := commitKeys(ks, d, release, bind, func(v []shortcut) error {
		data, _ := json.Marshal(preferences(v))
		return os.WriteFile(filepath.Join(dir, "shortcuts.json"), data, 0600)
	})
	if e != nil || len(used) != 1 || used[301] != 119 {
		t.Fatal(used, e)
	}
	saved := readKeys(dir)
	if saved[0].combo() != "F8" || saved[1].combo() != "Disabled" {
		t.Fatal(saved)
	}
}
