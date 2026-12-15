package main

import (
	"strings"
	"testing"
	"time"
)

func TestHold(t *testing.T) {
	var p padHold
	c := padConfig{0x30, 1500}
	now := time.Now()
	step := func(online bool, b uint32, n int) int {
		hits := 0
		for i := 0; i < n; i++ {
			now = now.Add(50 * time.Millisecond)
			if p.step(now, online, b, c) {
				hits++
			}
		}
		return hits
	}
	if step(true, 48, 40) != 0 {
		t.Fatal("held on connect")
	}
	step(true, 0, 1)
	if step(true, 48, 30) != 0 || step(true, 48, 60) != 1 {
		t.Fatal("duration or repeat")
	}
	if step(true, 16, 1)+step(true, 48, 60) != 0 {
		t.Fatal("partial release")
	}
	step(true, 0, 1)
	step(true, 48, 19)
	step(false, 0, 1)
	if step(true, 48, 40) != 0 {
		t.Fatal("disconnect")
	}
	step(true, 0, 1)
	if step(true, 48, 35) != 1 {
		t.Fatal("rearm")
	}
}
func TestCapture(t *testing.T) {
	var a [4]padSample
	var p padRecord
	a[2] = padSample{true, 0}
	p.read(a)
	for _, k := range []uint32{16, 48, 32} {
		a[2].mask = k
		p.read(a)
	}
	a[2].mask = 0
	mask, ok := p.read(a)
	if !ok || mask != 48 || padLabel(mask) != "Menu + View" {
		t.Fatal(mask)
	}
	if padLabel(padMask(0x300, 200, 150)) != "LB + RB + LT + RT" {
		t.Fatal("triggers")
	}
}

func TestMenuX(t *testing.T) {
	if padLabel(padMask(0x4010, 0, 0)) != "Menu + X" {
		t.Fatal("mapping")
	}
	var h padHold
	now := time.Now()
	c := padConfig{menuX, 500}
	for _, mask := range []uint32{0x10, 0x4000, 0x4020, 0x30} {
		if matches(mask, c.Buttons) {
			t.Fatal(mask)
		}
	}
	h.step(now, true, 0, c)
	hits := 0
	for i := 0; i < 40; i++ {
		now = now.Add(50 * time.Millisecond)
		m := menuX
		if i%2 == 0 {
			m |= 1 << 16
		}
		if h.step(now, true, m, c) {
			hits++
		}
	}
	if hits != 1 {
		t.Fatal(hits)
	}
	var samples [4]padSample
	var holds [4]padHold
	samples[0] = padSample{true, 0}
	samples[1] = padSample{true, 0}
	preview(samples, &holds, c, now)
	samples[0].mask = 16
	samples[1].mask = 0x4000
	for i := 0; i < 15; i++ {
		now = now.Add(50 * time.Millisecond)
		preview(samples, &holds, c, now)
	}
	if !holds[0].since.IsZero() || !holds[1].since.IsZero() {
		t.Fatal("mixed controllers")
	}
	samples[0].mask = menuX
	for i := 0; i < 11; i++ {
		now = now.Add(50 * time.Millisecond)
		label := preview(samples, &holds, c, now)
		if i == 10 && !strings.Contains(label, "Matched") {
			t.Fatal(label)
		}
	}
}
