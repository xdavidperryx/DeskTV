package main

import "testing"

func TestGlass(t *testing.T) {
	for _, pair := range [][2]uint32{{0xebf0f7, 0xfcfcfd}, {0x1f2127, 0x2e3035}} {
		a, b := pair[0], pair[1]
		pixels := []uint32{a, b, 0x191919, 9, a, b, 0x0067c0, 10}
		shade(pixels, 4, 3, a, b)
		for i, c := range pixels {
			if i%4 == 3 {
				if c != uint32(9+i/4) {
					t.Fatal("padding")
				}
				continue
			}
			if c>>24 != []uint32{44, 171, 255}[i%4] {
				t.Fatalf("alpha at %d", i)
			}
			for j := 0; j < 24; j += 8 {
				if (c>>j)&255 > c>>24 {
					t.Fatal("invalid premultiplication")
				}
			}
		}
		if pixels[2] != 0xff191919 || pixels[6] != 0xff0067c0 {
			t.Fatal("text or accent changed")
		}
	}
}
