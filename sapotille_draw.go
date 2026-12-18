package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le sapotillier (17/12) : l'arbre de la ferme exotique, son tonneau de sève, et les icônes de tout
// ce qui en sort (sapotilles, sève, chiclé, chewing-gums du palais, milk-shakes de la crèmerie,
// tarte et glace à la sapotille).

func init() {
	cropCol[sim.Sapotille] = 0x9a6a3e
}

// sapoTaste : la couleur du parfum (chewing-gums, milk-shakes).
var sapoTaste = map[sim.Item]uint32{
	sim.CGNature: 0xf4ece0, sim.CGMenthe: 0x8fe0b8, sim.CGFraise: 0xff8fb0, sim.CGCitron: 0xf5e04a,
	sim.CGCerise: 0xd8405e, sim.CGPomme: 0xa8dc5a, sim.CGEucalyptus: 0x7cc4c0, sim.CGCannelle: 0xc9824a,
	sim.CGOrange: 0xf5961e, sim.CGMielCitron: 0xf2c14a, sim.CGMangue: 0xf7a830, sim.CGAnanas: 0xf2d04a,
	sim.CGCafe: 0x9a6a48, sim.CGTutti: 0xff9ad0,
	sim.MSFraise: 0xffb3c7, sim.MSCerise: 0xe8789a, sim.MSMiel: 0xf6d98a, sim.MSVanille: 0xfbf3d6,
	sim.MSChocolat: 0x8a5a3a, sim.MSBanane: 0xf8eb9a, sim.MSCafe: 0xc49a72, sim.MSMangue: 0xf9bd5a,
	sim.MSCoco: 0xfbfaf4, sim.MSSapotille: 0xd8b088, sim.MSCaramel: 0xd9a05a, sim.MSNoisette: 0xc8a07a,
	sim.MSMure: 0xb06a9e, // (18/12 : le mûrier)
}

// sapFlowing : la réserve de sève est construite (les sapotilliers ont leurs godets).
var sapFlowing bool

// drawSapoTree : un sapotillier (tronc droit, feuillage vert sombre et luisant en pyramide,
// des sapotilles brunes rondes qui pendent). sap : des godets cloués au tronc (la sève).
func drawSapoTree(dst *ebiten.Image, x, y, size, fr float64, ripe, sap bool) {
	th := 46 * size
	ellipse(dst, x, y+2, 28*size, 8, rgba(0x000000, 0.2))
	rect(dst, x-4*size-1, y-th, 8*size+2, th, rgb(0x5e4530))
	// entailles en chevrons sur le tronc (on récolte la sève comme le caoutchouc)
	if sap {
		for k := 0; k < 3; k++ {
			yy := y - th*0.25 - float64(k)*7*size
			line(dst, x-4*size, yy-3*size, x, yy, 1.2, rgb(0xe8d8b0))
			line(dst, x+4*size, yy-3*size, x, yy, 1.2, rgb(0xe8d8b0))
		}
		roundRect(dst, x-4*size, y-th*0.18, 8*size, 6*size, 2, rgb(0xf4ead2)) // le godet
		rect(dst, x-3*size, y-th*0.18, 6*size, 2*size, rgb(0xfffaf0))
	}
	cr := 28 * size
	circle(dst, x, y-th-cr*0.35, cr, rgb(0x357a3a))
	circle(dst, x-cr*0.55, y-th-cr*0.05, cr*0.6, rgb(0x2c6a32))
	circle(dst, x+cr*0.55, y-th-cr*0.05, cr*0.6, rgb(0x3f8a44))
	circle(dst, x, y-th-cr*1.05, cr*0.55, rgb(0x44904a))
	circle(dst, x-cr*0.3, y-th-cr*0.7, cr*0.25, rgba(0xffffff, 0.12)) // (des feuilles luisantes)
	if fr > 0 {
		fc := rgb(0x9a6a3e)
		if !ripe {
			fc = rgb(0x8fa24a)
		}
		for k := 0; k < 5; k++ {
			fx := x - cr*0.7 + float64(k)*cr*0.35
			fy := y - th - float64(k%2)*cr*0.35
			circle(dst, fx, fy, fr*0.95, fc)
			circle(dst, fx-fr*0.25, fy-fr*0.25, fr*0.22, rgba(0xffffff, 0.2))
		}
	}
}

// drawSeveBarrel : le tonneau de sève au pied des sapotilliers, une rigole qui y coule.
func drawSeveBarrel(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.6, 9, rgba(0x000000, 0.22))
	roundRect(dst, b.X, b.Y+14, b.W, b.H-14, 12, rgb(0x8a5a30))
	for _, f := range []float64{0.28, 0.72} {
		rect(dst, b.X-2, b.Y+14+(b.H-14)*f, b.W+4, 5, rgb(0x4a4a4a))
	}
	for k := 1; k < 4; k++ {
		line(dst, b.X+b.W*float64(k)/4, b.Y+18, b.X+b.W*float64(k)/4, b.Y+b.H-4, 1.2, rgba(0x5a3a1e, 0.6))
	}
	ellipse(dst, cx, b.Y+14, b.W*0.5, 9, rgb(0x6a4422))
	// la sève dedans, blanc crème, selon ce qu'il y a
	f := float64(s.Pile) / float64(max(1, s.PileMax))
	if f > 0 {
		ellipse(dst, cx, b.Y+14, b.W*0.42*math.Min(1, 0.5+f), 6, rgb(0xf2e6c4))
	}
	// la rigole en bambou qui descend de l'arbre, une goutte qui tombe
	line(dst, cx-30, b.Y-40, cx, b.Y+6, 5, rgb(0xb5a24a))
	if s.Working {
		dy := math.Mod(t*30, 16)
		circle(dst, cx, b.Y+4+dy, 3, rgb(0xf8f0d8))
	}
}

// drawItemSapo : les icônes (faux si ce n'est pas un objet du sapotillier).
func drawItemSapo(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Sapotille || it > sim.GlaceSapotille {
		return false
	}
	switch {
	case it == sim.Sapotille:
		// un fruit rond à peau brune, coupé : la chair orangée et les pépins noirs
		circle(dst, x-r*0.25, y+r*0.05, r*0.65, rgb(0x9a6a3e))
		circle(dst, x-r*0.45, y-r*0.15, r*0.15, rgba(0xffffff, 0.2))
		circle(dst, x+r*0.4, y+r*0.2, r*0.55, rgb(0x8a5a32))
		circle(dst, x+r*0.4, y+r*0.2, r*0.46, rgb(0xd99a5e))
		for k := 0; k < 3; k++ {
			a := float64(k) * 2.1
			ellipse(dst, x+r*0.4+math.Cos(a)*r*0.2, y+r*0.2+math.Sin(a)*r*0.2, r*0.07, r*0.11, rgb(0x2a1a10))
		}
		line(dst, x-r*0.25, y-r*0.6, x-r*0.15, y-r*0.85, r*0.08, rgb(0x5a4a20))
	case it == sim.SeveSapo:
		// un seau en bois de sève laiteuse
		polygon(dst, []V{{X: x - r*0.65, Y: y - r*0.4}, {X: x + r*0.65, Y: y - r*0.4}, {X: x + r*0.5, Y: y + r*0.75}, {X: x - r*0.5, Y: y + r*0.75}}, rgb(0x9a6a3a))
		rect(dst, x-r*0.62, y-r*0.15, r*1.24, r*0.1, rgb(0x4a4a4a))
		rect(dst, x-r*0.55, y+r*0.45, r*1.1, r*0.1, rgb(0x4a4a4a))
		ellipse(dst, x, y-r*0.4, r*0.65, r*0.2, rgb(0xf4ead2))
		ellipse(dst, x+r*0.2, y-r*0.45, r*0.18, r*0.06, rgba(0xffffff, 0.7))
		circle(dst, x+r*0.55, y-r*0.65, r*0.1, rgb(0xf4ead2))
	case it == sim.Chicle:
		// des blocs de chiclé cuit, beige rosé
		for k := 0; k < 3; k++ {
			dx := float64(k-1) * r * 0.5
			dy := float64(k%2) * r * 0.25
			roundRect(dst, x+dx-r*0.32, y-r*0.3+dy, r*0.64, r*0.5, r*0.12, rgb(0xd8b48a))
			rect(dst, x+dx-r*0.32, y-r*0.3+dy, r*0.64, r*0.12, rgb(0xe8cca8))
		}
	case it >= sim.CGNature && it <= sim.CGTutti:
		// une boîte en carton, des dragées de chewing-gum devant
		col := sapoTaste[it]
		roundRect(dst, x-r*0.75, y-r*0.55, r*1.5, r*0.9, r*0.15, rgb(0xffffff))
		rect(dst, x-r*0.75, y-r*0.25, r*1.5, r*0.35, rgb(col))
		line(dst, x-r*0.6, y-r*0.42, x+r*0.2, y-r*0.42, r*0.08, rgba(0x2b2140, 0.5))
		for k := 0; k < 3; k++ {
			c := col
			if it == sim.CGTutti {
				c = []uint32{0xff8fb0, 0xf5e04a, 0xf5961e}[k]
			}
			ellipse(dst, x-r*0.45+float64(k)*r*0.45, y+r*0.6, r*0.22, r*0.16, rgb(c))
			ellipse(dst, x-r*0.5+float64(k)*r*0.45, y+r*0.55, r*0.08, r*0.05, rgba(0xffffff, 0.6))
		}
	case it >= sim.MSFraise && it <= sim.MSNoisette:
		drawMilkShake(dst, it, x, y, r)
	case it == sim.TarteSapotille:
		// une tarte ronde, des quartiers de sapotille en rosace, un filet de caramel
		ellipse(dst, x, y+r*0.2, r*0.95, r*0.55, rgb(0xc98a3d))
		ellipse(dst, x, y+r*0.1, r*0.8, r*0.42, rgb(0xe8c08a))
		for k := 0; k < 7; k++ {
			a := float64(k) * 0.9
			ellipse(dst, x+r*0.5*math.Cos(a), y+r*0.1+r*0.25*math.Sin(a), r*0.2, r*0.12, rgb(0xd99a5e))
		}
		circle(dst, x, y+r*0.1, r*0.15, rgb(0x9a6a3e))
	case it == sim.GlaceSapotille:
		polygon(dst, []V{{X: x - r*0.45, Y: y}, {X: x + r*0.45, Y: y}, {X: x, Y: y + r}}, rgb(0xd9a55a))
		line(dst, x-r*0.25, y+r*0.1, x+r*0.15, y+r*0.6, r*0.05, rgb(0xb07d3a))
		circle(dst, x, y-r*0.15, r*0.48, rgb(0xd8a878))
		circle(dst, x, y-r*0.6, r*0.4, rgb(0xe8c49a))
		circle(dst, x+r*0.12, y-r*0.98, r*0.14, rgb(0x9a6a3e))
	}
	return true
}

// drawMilkShake : un grand verre évasé, la chantilly et une paille (la couleur du parfum).
func drawMilkShake(dst *ebiten.Image, it sim.Item, x, y, r float64) {
	col := sapoTaste[it]
	polygon(dst, []V{{X: x - r*0.55, Y: y - r*0.45}, {X: x + r*0.55, Y: y - r*0.45}, {X: x + r*0.35, Y: y + r*0.9}, {X: x - r*0.35, Y: y + r*0.9}}, rgba(0xe8f4f8, 0.9))
	polygon(dst, []V{{X: x - r*0.5, Y: y - r*0.35}, {X: x + r*0.5, Y: y - r*0.35}, {X: x + r*0.32, Y: y + r*0.84}, {X: x - r*0.32, Y: y + r*0.84}}, rgb(col))
	circle(dst, x-r*0.25, y-r*0.5, r*0.25, rgb(0xfffdf6))
	circle(dst, x+r*0.2, y-r*0.52, r*0.27, rgb(0xfffdf6))
	circle(dst, x, y-r*0.72, r*0.22, rgb(0xfffdf6))
	line(dst, x+r*0.15, y-r*0.6, x+r*0.45, y-r*1.05, r*0.1, rgb(0xe0304a))
	if it == sim.MSCerise {
		circle(dst, x-r*0.05, y-r*0.95, r*0.13, rgb(0x9e1530))
	}
	if it == sim.MSMure {
		for k := 0; k < 3; k++ {
			circle(dst, x-r*0.12+float64(k%2)*r*0.14, y-r*0.98+float64(k/2)*r*0.12, r*0.08, rgb(0x3a1440))
		}
	}
}
