package main

import "math"

// Sample the whole pill and centered thumb on one grid. Avoid independently
// rounded edges and uneven gaps at fractional display scales.
func togglePixels(w, h int, on bool, surface, track, thumb uint32) []uint32 {
	pix := make([]uint32, w*h)
	radius := float64(h) / 2
	end := float64(w) - radius
	cx := radius
	if on {
		cx = end
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b uint32
			for j := 0; j < 8; j++ {
				for i := 0; i < 8; i++ {
					a := float64(x) + (float64(i)+.5)/8
					dy := float64(y) + (float64(j)+.5)/8 - radius
					dx := a - math.Max(radius, math.Min(end, a))
					d := dx*dx + dy*dy
					c := surface
					if d <= radius*radius && (on || d >= radius*radius*.72) {
						c = track
					}
					if (a-cx)*(a-cx)+dy*dy <= radius*radius*.32 {
						c = thumb
					}
					r += c >> 16 & 255
					g += c >> 8 & 255
					b += c & 255
				}
			}
			pix[y*w+x] = (r+32)/64<<16 | (g+32)/64<<8 | (b+32)/64
		}
	}
	return pix
}
