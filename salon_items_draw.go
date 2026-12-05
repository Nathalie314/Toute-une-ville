package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// drawItemSalon : les objets du salon de coiffure (étagères, mains des coiffeurs, cases).
func drawItemSalon(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	dark := rgba(0x000000, 0.25)
	bottle := func(body, cap uint32) {
		roundRect(dst, x-r*0.42, y-r*0.45, r*0.84, r*1.4, r*0.25, rgb(body))
		rect(dst, x-r*0.18, y-r*0.75, r*0.36, r*0.32, rgb(cap))
		roundRect(dst, x-r*0.28, y-r*0.1, r*0.56, r*0.5, r*0.08, rgba(0xffffff, 0.75))
		rect(dst, x-r*0.32, y-r*0.38, r*0.1, r*1.1, rgba(0xffffff, 0.3))
	}
	switch it {
	case sim.Shampoing:
		bottle(0x2e86de, 0xf2f2f2)
	case sim.ApresShampoing:
		bottle(0xe86fa0, 0xf2f2f2)
	case sim.SerumBrillance:
		// un petit flacon doré à pipette
		roundRect(dst, x-r*0.35, y-r*0.2, r*0.7, r*1.05, r*0.2, rgb(0xe0a82e))
		rect(dst, x-r*0.14, y-r*0.5, r*0.28, r*0.32, rgb(0x2b2b33))
		ellipse(dst, x, y-r*0.75, r*0.2, r*0.28, rgb(0x2b2b33))
		circle(dst, x-r*0.12, y+r*0.1, r*0.1, rgba(0xffffff, 0.7))
	case sim.Tondeuse:
		roundRect(dst, x-r*0.38, y-r*0.6, r*0.76, r*1.55, r*0.32, rgb(0x2b2b33))
		rect(dst, x-r*0.42, y-r*0.85, r*0.84, r*0.3, rgb(0xc9ccd1))
		for k := -3; k <= 3; k++ {
			line(dst, x+float64(k)*r*0.11, y-r*0.95, x+float64(k)*r*0.11, y-r*0.8, r*0.05, rgb(0x8a8d93))
		}
		circle(dst, x, y+r*0.1, r*0.12, rgb(0x3cb371))
	case sim.Ciseaux:
		drawScissors(dst, x+r*0.2, y, r*0.7, rgb(0x6d7179))
	case sim.Rasoir:
		// un coupe-chou : le manche, la lame ouverte
		line(dst, x-r*0.8, y+r*0.6, x, y, r*0.22, rgb(0x5a3a22))
		polygon(dst, []V{{X: x - r*0.05, Y: y + r*0.05}, {X: x + r*0.85, Y: y - r*0.55}, {X: x + r*0.95, Y: y - r*0.3}, {X: x + r*0.05, Y: y + r*0.25}}, rgb(0xd5d8dd))
		line(dst, x, y+r*0.2, x+r*0.9, y-r*0.4, r*0.04, rgb(0x8a8d93))
	case sim.MousseRaser:
		roundRect(dst, x-r*0.4, y-r*0.4, r*0.8, r*1.35, r*0.12, rgb(0x1f6fb5))
		rect(dst, x-r*0.4, y+r*0.05, r*0.8, r*0.2, rgb(0xffffff))
		rect(dst, x-r*0.12, y-r*0.62, r*0.24, r*0.24, rgb(0x2b2b33))
		circle(dst, x+r*0.15, y-r*0.75, r*0.22, rgb(0xffffff))
		circle(dst, x+r*0.38, y-r*0.68, r*0.15, rgb(0xffffff))
	case sim.Cire:
		ellipse(dst, x, y+r*0.35, r*0.85, r*0.35, rgb(0x8a5a2b))
		rect(dst, x-r*0.85, y-r*0.15, r*1.7, r*0.5, rgb(0xa0522d))
		ellipse(dst, x, y-r*0.15, r*0.85, r*0.35, rgb(0xd9a55a))
		ellipse(dst, x, y-r*0.15, r*0.5, r*0.18, rgba(0xffffff, 0.35))
	case sim.Peigne:
		roundRect(dst, x-r*0.9, y-r*0.5, r*1.8, r*0.35, r*0.1, rgb(0x2b2b33))
		for k := 0; k < 12; k++ {
			xx := x - r*0.82 + float64(k)*r*0.15
			line(dst, xx, y-r*0.2, xx, y+r*0.5, r*0.07, rgb(0x2b2b33))
		}
	case sim.Coloration:
		// le bol de couleur et son pinceau
		ellipse(dst, x, y+r*0.2, r*0.8, r*0.55, rgb(0x2b2b33))
		ellipse(dst, x, y, r*0.75, r*0.3, rgb(0x8e44ad))
		line(dst, x+r*0.1, y, x+r*0.9, y-r*0.8, r*0.12, rgb(0xf2f2f2))
		rect(dst, x-r*0.05, y-r*0.12, r*0.3, r*0.18, rgb(0x6c3483))
	case sim.BrosseRonde:
		line(dst, x-r*0.9, y+r*0.7, x-r*0.2, y+r*0.05, r*0.2, rgb(0x2b2b33))
		line(dst, x-r*0.25, y+r*0.1, x+r*0.65, y-r*0.75, r*0.5, rgb(0x8a5a2b))
		for k := 0; k < 6; k++ {
			t := float64(k) / 5
			cx, cy := x-r*0.2+t*r*0.8, y+r*0.05-t*r*0.75
			line(dst, cx-r*0.3, cy-r*0.3, cx+r*0.3, cy+r*0.3, r*0.05, rgb(0xe8e0cc))
		}
	case sim.FerLisser:
		roundRect(dst, x-r*0.9, y-r*0.35, r*1.6, r*0.28, r*0.1, rgb(0x2b2b33))
		roundRect(dst, x-r*0.9, y+r*0.08, r*1.6, r*0.28, r*0.1, rgb(0x2b2b33))
		rect(dst, x-r*0.35, y-r*0.3, r*0.95, r*0.08, rgb(0xd35400))
		rect(dst, x-r*0.35, y+r*0.2, r*0.95, r*0.08, rgb(0xd35400))
		line(dst, x+r*0.7, y-r*0.2, x+r*0.95, y+r*0.6, r*0.06, rgb(0x2b2b33))
	case sim.FerBoucler:
		line(dst, x-r*0.9, y+r*0.5, x-r*0.3, y+r*0.1, r*0.25, rgb(0x2b2b33))
		line(dst, x-r*0.3, y+r*0.1, x+r*0.85, y-r*0.65, r*0.22, rgb(0xc9ccd1))
		line(dst, x-r*0.25, y-r*0.05, x+r*0.6, y-r*0.6, r*0.08, rgb(0x2b2b33))
		circle(dst, x+r*0.85, y-r*0.65, r*0.12, rgb(0x2b2b33))
	case sim.Laque:
		roundRect(dst, x-r*0.35, y-r*0.5, r*0.7, r*1.45, r*0.15, rgb(0xd4af37))
		rect(dst, x-r*0.35, y-r*0.1, r*0.7, r*0.35, rgb(0x2b2b33))
		rect(dst, x-r*0.18, y-r*0.75, r*0.36, r*0.25, rgb(0xf2f2f2))
		for k := 0; k < 3; k++ {
			circle(dst, x+r*0.4+float64(k)*r*0.18, y-r*0.75-float64(k%2)*r*0.12, r*0.06, rgba(0xbfe3ff, 0.9))
		}
	case sim.Epingles:
		for k := -1; k <= 1; k++ {
			xx := x + float64(k)*r*0.4
			line(dst, xx-r*0.08, y-r*0.8, xx-r*0.08, y+r*0.8, r*0.07, rgb(0x2b2b33))
			line(dst, xx+r*0.08, y-r*0.8, xx+r*0.12, y+r*0.8, r*0.07, rgb(0x2b2b33))
			circle(dst, xx, y-r*0.82, r*0.1, rgb(0x2b2b33))
		}
	case sim.PapierAlu:
		roundRect(dst, x-r*0.85, y-r*0.15, r*1.7, r*0.5, r*0.2, rgb(0xb0b5bc))
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.15}, {X: x + r*0.7, Y: y - r*0.15}, {X: x + r*0.5, Y: y - r*0.85}, {X: x - r*0.4, Y: y - r*0.7}}, rgb(0xdfe3e8))
		line(dst, x-r*0.3, y-r*0.6, x+r*0.3, y-r*0.4, r*0.04, rgba(0xffffff, 0.9))
	case sim.Bigoudis:
		for k, c := range []uint32{0xe74c3c, 0x3498db, 0xf1c40f} {
			cx := x + float64(k-1)*r*0.55
			roundRect(dst, cx-r*0.22, y-r*0.65, r*0.44, r*1.3, r*0.2, rgb(c))
			for j := 0; j < 4; j++ {
				line(dst, cx-r*0.22, y-r*0.45+float64(j)*r*0.3, cx+r*0.22, y-r*0.45+float64(j)*r*0.3, r*0.04, dark)
			}
		}
	case sim.Gel:
		// un tube
		polygon(dst, []V{{X: x - r*0.45, Y: y - r*0.75}, {X: x + r*0.45, Y: y - r*0.75}, {X: x + r*0.3, Y: y + r*0.55}, {X: x - r*0.3, Y: y + r*0.55}}, rgb(0x27ae60))
		rect(dst, x-r*0.48, y-r*0.85, r*0.96, r*0.14, rgb(0x1e8449))
		rect(dst, x-r*0.16, y+r*0.55, r*0.32, r*0.3, rgb(0xf2f2f2))
		rect(dst, x-r*0.25, y-r*0.35, r*0.5, r*0.3, rgba(0xffffff, 0.7))
	case sim.Craie:
		for k, c := range []uint32{0xff6fb5, 0x4fc3f7, 0xb5e655, 0xffd54f} {
			xx := x + float64(k)*r*0.4 - r*0.6
			roundRect(dst, xx-r*0.14, y-r*0.6, r*0.28, r*1.2, r*0.12, rgb(c))
		}
	case sim.Elastiques:
		for k, c := range []uint32{0xe74c3c, 0x8e44ad, 0x16a085} {
			ring(dst, x+float64(k-1)*r*0.45, y+float64(k%2)*r*0.2-r*0.1, r*0.38, r*0.12, rgb(c))
		}
	case sim.Barrettes:
		for k, c := range []uint32{0xff6fb5, 0xf1c40f} {
			yy := y + float64(k)*r*0.6 - r*0.3
			roundRect(dst, x-r*0.85, yy-r*0.14, r*1.7, r*0.28, r*0.14, rgb(c))
			circle(dst, x+r*0.55, yy, r*0.2, rgb(0xffffff))
		}
	case sim.Perles:
		for k := 0; k < 7; k++ {
			a := float64(k) / 7 * 2 * math.Pi
			c := []uint32{0xffffff, 0xff6fb5, 0x4fc3f7, 0xf1c40f}[k%4]
			circle(dst, x+math.Cos(a)*r*0.55, y+math.Sin(a)*r*0.55, r*0.22, rgb(c))
		}
	case sim.Paillettes:
		roundRect(dst, x-r*0.35, y-r*0.2, r*0.7, r*1.0, r*0.15, rgba(0xffffff, 0.6))
		for k, c := range []uint32{0xff6fb5, 0xf1c40f, 0x4fc3f7, 0xb388ff} {
			a := float64(k) * 1.7
			star(dst, x+math.Cos(a)*r*0.6, y-r*0.35+math.Sin(a)*r*0.4, r*0.22, rgb(c))
		}
		rect(dst, x-r*0.35, y+r*0.3, r*0.7, r*0.5, rgb(0xb388ff))
	default:
		return false
	}
	return true
}
