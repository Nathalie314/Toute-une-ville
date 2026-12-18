package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le mûrier (18/12) : les icônes de ce qui sort des mûres (l'arbre et la mûre elle-même sont dans
// farm_draw.go, avec le verger ; le milk-shake dans sapotille_draw.go, avec les autres).

// drawItemMure : faux si ce n'est pas un produit à la mûre.
func drawItemMure(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	berry := rgb(0x3a1440)
	switch it {
	case sim.MSMure:
		drawMilkShake(dst, it, x, y, r)
	case sim.GlaceMure:
		// un cornet, deux boules violettes, une mûre au sommet
		polygon(dst, []V{{X: x - r*0.45, Y: y}, {X: x + r*0.45, Y: y}, {X: x, Y: y + r}}, rgb(0xd9a55a))
		line(dst, x-r*0.25, y+r*0.1, x+r*0.15, y+r*0.6, r*0.05, rgb(0xb07d3a))
		circle(dst, x, y-r*0.15, r*0.48, rgb(0x9a4a8a))
		circle(dst, x, y-r*0.6, r*0.4, rgb(0xb86aa6))
		for k := 0; k < 4; k++ {
			circle(dst, x+r*0.06+float64(k%2)*r*0.12, y-r*1.02+float64(k/2)*r*0.1, r*0.08, berry)
		}
	case sim.TarteMures:
		// une tarte ronde couverte de mûres
		ellipse(dst, x, y+r*0.2, r*0.95, r*0.55, rgb(0xc98a3d))
		ellipse(dst, x, y+r*0.1, r*0.8, r*0.42, rgb(0x6a2a5a))
		for k := 0; k < 9; k++ {
			a := float64(k) * 0.7
			d := 0.25 + 0.25*float64(k%3)
			circle(dst, x+r*d*math.Cos(a), y+r*0.1+r*d*0.5*math.Sin(a), r*0.12, berry)
			circle(dst, x+r*d*math.Cos(a)-r*0.04, y+r*0.1+r*d*0.5*math.Sin(a)-r*0.04, r*0.04, rgba(0xffffff, 0.4))
		}
	default:
		return false
	}
	return true
}
