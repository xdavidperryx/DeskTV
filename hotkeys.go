package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type binding struct{ Key, Mods uintptr }
type shortcut struct {
	binding
	id            uintptr
	action, label string
	active        bool
	err           error
}

func shortcuts() []shortcut {
	return []shortcut{
		{binding: binding{'T', 3}, id: 301, action: "toggle", label: "Switch displays"},
		{binding: binding{'D', 3}, id: 302, action: "desk", label: "Restore desk"},
	}
}
func keyName(k uintptr) string {
	switch {
	case k >= 'A' && k <= 'Z' || k >= '0' && k <= '9':
		return string(rune(k))
	case k >= 112 && k <= 135 && k != 123:
		return fmt.Sprintf("F%d", k-111)
	case k >= 96 && k <= 105:
		return fmt.Sprintf("Num %d", k-96)
	}
	return map[uintptr]string{32: "Space", 33: "Page Up", 34: "Page Down", 35: "End", 36: "Home", 37: "Left", 38: "Up", 39: "Right", 40: "Down", 45: "Insert", 46: "Delete", 106: "Num *", 107: "Num +", 109: "Num -", 110: "Num .", 111: "Num /", 186: ";", 187: "=", 188: ",", 189: "-", 190: ".", 191: "/", 192: "`", 219: "[", 220: "\\", 221: "]", 222: "'"}[k]
}
func (b binding) combo() string {
	if b.Key == 0 {
		return "Disabled"
	}
	var names []string
	for _, m := range []struct {
		bit  uintptr
		name string
	}{{2, "Ctrl"}, {1, "Alt"}, {4, "Shift"}} {
		if b.Mods&m.bit != 0 {
			names = append(names, m.name)
		}
	}
	return strings.Join(append(names, keyName(b.Key)), "+")
}
func (b binding) valid() bool {
	if b.Key == 0 {
		return b.Mods == 0
	}
	return b.Mods <= 7 && keyName(b.Key) != "" && (b.Mods != 0 || b.Key >= 112 && b.Key <= 135)
}
func validateKeys(ks []shortcut) error {
	seen := map[binding]bool{}
	for _, k := range ks {
		if !k.valid() {
			return fmt.Errorf("Use Ctrl, Alt or Shift with a key, or a function key. F12 is reserved.")
		}
		if k.Key == 0 {
			continue
		}
		if seen[k.binding] {
			return fmt.Errorf("Choose different shortcuts for each action.")
		}
		seen[k.binding] = true
	}
	return nil
}
func registerKeys(ks []shortcut, fn func(uintptr, uintptr, uintptr) error) {
	for i := range ks {
		k := &ks[i]
		k.active = false
		k.err = nil
		if k.Key != 0 {
			k.err = fn(k.id, k.Mods|0x4000, k.Key)
			k.active = k.err == nil
		}
	}
}
func preferences(ks []shortcut) map[string]binding {
	m := map[string]binding{}
	for _, k := range ks {
		m[k.action] = k.binding
	}
	return m
}
func readKeys(dir string) []shortcut {
	ks := shortcuts()
	var saved map[string]binding
	data, e := os.ReadFile(filepath.Join(dir, "shortcuts.json"))
	if e == nil && json.Unmarshal(data, &saved) == nil {
		for i, k := range ks {
			if b, ok := saved[k.action]; ok {
				ks[i].binding = b
			}
		}
		if validateKeys(ks) != nil {
			return shortcuts()
		}
	}
	return ks
}
func commitKeys(current, draft []shortcut, release func([]shortcut), bind func([]shortcut), save func([]shortcut) error) error {
	if e := validateKeys(draft); e != nil {
		return e
	}
	release(current)
	bind(draft)
	var e error
	for _, k := range draft {
		if k.err != nil {
			e = fmt.Errorf("%s unavailable for %s. Choose another combination or clear it.\n\nWindows: %v", k.combo(), k.label, k.err)
			break
		}
	}
	if e == nil {
		e = save(draft)
	}
	if e != nil {
		release(draft)
		bind(current)
		return e
	}
	copy(current, draft)
	return nil
}
