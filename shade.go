package main

func shade(p []uint32, stride, width int, base, panel uint32) {
	a, b := premul(base, 44), premul(panel, 171)
	for y := 0; y < len(p); y += stride {
		row := p[y : y+width]
		for i, c := range row {
			switch c & 0xffffff {
			case base:
				row[i] = a
			case panel:
				row[i] = b
			default:
				row[i] = c | 0xff000000
			}
		}
	}
}
func premul(c, a uint32) uint32 {
	return a<<24 | ((c>>16&255)*a/255)<<16 | ((c>>8&255)*a/255)<<8 | (c&255)*a/255
}
