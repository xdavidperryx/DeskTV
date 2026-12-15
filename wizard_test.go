package main

import (
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	tv := Layout{Names: []string{"tv"}, Labels: []string{"QM7K"}, Paths: []Path{{9: 5, 12: 144, 13: 1}}, Modes: []Mode{{1, 0, 0, 0, 3840, 2160}}}
	d := Layout{Modes: tv.Modes}
	if validPair(d, tv) == nil || validPair(tv, tv) == nil {
		t.Fatal("bad layouts")
	}
	for _, n := range []string{"one", "two", "three", "four", "five"} {
		d.Paths = append(d.Paths, Path{})
		d.Names = append(d.Names, n)
		if e := validPair(d, tv); e != nil {
			t.Fatal(e)
		}
	}
	if validPair(tv, d) == nil {
		t.Fatal("TV must be alone")
	}
	d.Names[4] = "TV"
	if validPair(d, tv) == nil {
		t.Fatal("overlap")
	}
	if !strings.Contains(screenLine(tv, 0), "3840 × 2160   144.00 Hz") {
		t.Fatal(screenLine(tv, 0))
	}
	changed := tv
	changed.Modes = []Mode{{1, 0, 0, 0, 1920, 1080}}
	if matchesPreview(tv, changed) {
		t.Fatal("mode change missed")
	}
}

func TestPreviewIgnoresDriverFlags(t *testing.T) {
	a := Layout{Names: []string{"tv"}, Paths: []Path{{}}, Modes: []Mode{{1, 0, 0, 0, 1920, 1080}}}
	b := a
	b.Paths = []Path{{17: 1}}
	if !matchesPreview(a, b) {
		t.Fatal("driver flags changed preview")
	}
	b.Paths[0][3] = 42
	if matchesPreview(a, b) {
		t.Fatal("invalid mode index accepted")
	}
}
