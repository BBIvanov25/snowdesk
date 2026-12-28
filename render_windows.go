package main

import (
	"math"
	"snowdesk/snow"
)

// A top-down 32-bit DIB. UpdateLayeredWindow expects premultiplied BGRA.
type canvas struct {
	w, h   int
	pixels []uint32
}

func blend(dst uint32, r, g, b, a float32) uint32 {
	if a <= 0 {
		return dst
	}
	inv := 1 - a
	channel := func(v float32, shift uint) uint32 {
		return uint32(min(float32(255), v*a*255+float32(dst>>shift&255)*inv+.5)) << shift
	}
	return channel(1, 24) | channel(r, 16) | channel(g, 8) | channel(b, 0)
}

func (c canvas) draw(dots, tris []float32) {
	clear(c.pixels)
	for len(tris) >= 3*snow.VertFloats {
		c.triangle(tris[:18])
		tris = tris[18:]
	}
	for len(dots) >= snow.DotFloats {
		d := dots[:8]
		dots = dots[8:]
		x, y, r := d[0], d[1], d[2]
		for j := max(0, int(y-r)); j < min(c.h, int(y+r)+1); j++ {
			dy := float32(j) + .5 - y
			for i := max(0, int(x-r)); i < min(c.w, int(x+r)+1); i++ {
				dx := float32(i) + .5 - x
				dist := dx*dx + dy*dy
				if dist >= r*r {
					continue
				}
				t := min(float32(1), (1-float32(math.Sqrt(float64(dist)))/r)/max(.001, 1-d[3]))
				k := j*c.w + i
				c.pixels[k] = blend(c.pixels[k], d[4], d[5], d[6], d[7]*t*t*(3-2*t))
			}
		}
	}
}

// Interpolate vertex colors so translucent frost fades towards the center.
func (c canvas) triangle(v []float32) {
	ax, ay, bx, by, cx, cy := v[0], v[1], v[6], v[7], v[12], v[13]
	det := (by-cy)*(ax-cx) + (cx-bx)*(ay-cy)
	if det == 0 {
		return
	}
	for y := max(0, int(min(ay, by, cy))); y < min(c.h, int(max(ay, by, cy))+1); y++ {
		dy := float32(y) + .5 - cy
		for x := max(0, int(min(ax, bx, cx))); x < min(c.w, int(max(ax, bx, cx))+1); x++ {
			dx := float32(x) + .5 - cx
			a := ((by-cy)*dx + (cx-bx)*dy) / det
			b := ((cy-ay)*dx + (ax-cx)*dy) / det
			z := 1 - a - b
			if a < 0 || b < 0 || z < 0 {
				continue
			}
			mix := func(i int) float32 { return a*v[i] + b*v[i+6] + z*v[i+12] }
			k := y*c.w + x
			c.pixels[k] = blend(c.pixels[k], mix(2), mix(3), mix(4), mix(5))
		}
	}
}
