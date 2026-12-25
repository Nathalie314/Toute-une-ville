package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La Saucière (25/12) : les icônes des graines, du vinaigre et des sauces, les plants de moutarde, les marmites.

const (
	sauceGold  = 0xd4a017 // (la moutarde)
	sauceCream = 0xfff3c4 // (la mayonnaise)
)

// sauceColor : la couleur d'une sauce (son contenu, dans le pot ou la casserole).
func sauceColor(it sim.Item) uint32 {
	switch it {
	case sim.Vinaigre:
		return 0xf0e2a0
	case sim.Moutarde:
		return sauceGold
	case sim.MoutardeMiel:
		return 0xe8b33a
	case sim.Mayonnaise:
		return sauceCream
	case sim.Vinaigrette:
		return 0xe9d27a
	case sim.Ketchup:
		return 0xc8202a
	case sim.SauceTomate:
		return 0xd8432e
	case sim.Pesto:
		return 0x5a9a2a
	case sim.SaucePoivre:
		return 0xc9a882
	case sim.Hollandaise:
		return 0xf6d65a
	case sim.Bearnaise:
		return 0xf0cf5a
	case sim.SauceTartare:
		return 0xf3eccc
	case sim.SauceBarbecue:
		return 0x6a2a18
	case sim.SauceCocktail:
		return 0xf29a7a
	}
	return 0xffffff
}

// drawItemSauce : faux si ce n'est pas un produit de la Saucière.
func drawItemSauce(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.GrainesMoutarde || it > sim.SauceCocktail {
		return false
	}
	c := rgb(sauceColor(it))
	switch it {
	case sim.GrainesMoutarde:
		// un petit tas de graines jaunes et brunes
		for k := 0; k < 14; k++ {
			a := float64(k) * 2.4
			d := r * 0.12 * float64(k%5)
			col := uint32(0xd9b23a)
			if k%3 == 0 {
				col = 0x8a5a2a
			}
			circle(dst, x+d*math.Cos(a), y+r*0.2+d*0.6*math.Sin(a)-float64(4-k%5)*r*0.04, r*0.14, rgb(col))
		}
	case sim.Vinaigre, sim.Vinaigrette:
		// une bouteille au long goulot, son bouchon ; la vinaigrette : de l'huile au-dessus, des herbes
		roundRect(dst, x-r*0.38, y-r*0.35, r*0.76, r*1.2, r*0.18, rgba(0xffffff, 0.75))
		rect(dst, x-r*0.13, y-r*0.9, r*0.26, r*0.6, rgba(0xffffff, 0.8))
		rect(dst, x-r*0.16, y-r*1.02, r*0.32, r*0.16, rgb(0x8a5a2a))
		roundRect(dst, x-r*0.32, y-r*0.15, r*0.64, r*0.95, r*0.14, c)
		if it == sim.Vinaigrette {
			rect(dst, x-r*0.32, y-r*0.15, r*0.64, r*0.3, rgb(0xf3d34a))
			for k := 0; k < 4; k++ {
				circle(dst, x-r*0.2+float64(k)*r*0.13, y+r*0.35+float64(k%2)*r*0.2, r*0.05, rgb(0x3f8a2a))
			}
		}
		roundRect(dst, x-r*0.3, y+r*0.2, r*0.6, r*0.3, r*0.06, rgb(0xffffff))
	case sim.Moutarde, sim.MoutardeMiel, sim.Pesto, sim.SauceTomate:
		// un bocal à couvercle et son étiquette
		roundRect(dst, x-r*0.55, y-r*0.5, r*1.1, r*1.25, r*0.2, rgba(0xffffff, 0.8))
		roundRect(dst, x-r*0.5, y-r*0.38, r*1.0, r*1.08, r*0.18, c)
		lid := uint32(0x2a6a3a)
		switch it {
		case sim.MoutardeMiel:
			lid = 0xc98a1a
		case sim.SauceTomate:
			lid = 0xc8302a
		case sim.Pesto:
			lid = 0x2a5a8a
		}
		roundRect(dst, x-r*0.6, y-r*0.72, r*1.2, r*0.28, r*0.08, rgb(lid))
		roundRect(dst, x-r*0.42, y-r*0.08, r*0.84, r*0.42, r*0.08, rgb(0xfffaf0))
		if it == sim.MoutardeMiel {
			// une petite abeille sur l'étiquette
			ellipse(dst, x, y+r*0.13, r*0.14, r*0.1, rgb(0xf2c230))
			line(dst, x-r*0.03, y+r*0.04, x-r*0.03, y+r*0.22, r*0.04, rgb(0x2a2a2a))
		} else if it == sim.Pesto || it == sim.SauceTomate {
			ellipse(dst, x-r*0.1, y+r*0.13, r*0.14, r*0.07, rgb(0x3f9b35))
			ellipse(dst, x+r*0.12, y+r*0.12, r*0.12, r*0.06, rgb(0x52b246))
		} else {
			circle(dst, x, y+r*0.13, r*0.1, rgb(sauceGold))
		}
	case sim.Mayonnaise, sim.Ketchup, sim.SauceBarbecue:
		// un flacon souple, son embout pointu
		roundRect(dst, x-r*0.45, y-r*0.5, r*0.9, r*1.3, r*0.3, c)
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.5}, {X: x + r*0.25, Y: y - r*0.5}, {X: x + r*0.08, Y: y - r*0.85}, {X: x - r*0.08, Y: y - r*0.85}}, rgb(0xf4f4f4))
		rect(dst, x-r*0.04, y-r*1.02, r*0.08, r*0.2, rgb(0xf4f4f4))
		roundRect(dst, x-r*0.36, y-r*0.05, r*0.72, r*0.45, r*0.08, rgb(0xffffff))
		dot := uint32(0xc8202a)
		if it != sim.Mayonnaise {
			dot = 0x3f8a2a
		}
		if it == sim.SauceBarbecue {
			dot = 0x2a2a2a
		}
		circle(dst, x, y+r*0.17, r*0.12, rgb(dot))
	default:
		// une saucière (le pot à bec et son anse), la sauce qui brille
		ellipse(dst, x, y+r*0.55, r*0.75, r*0.18, rgb(0xe8e8ee))
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.15}, {X: x + r*0.55, Y: y - r*0.15}, {X: x + r*0.4, Y: y + r*0.5}, {X: x - r*0.45, Y: y + r*0.5}}, rgb(0xf7f7fa))
		polygon(dst, []V{{X: x + r*0.5, Y: y - r*0.15}, {X: x + r*0.95, Y: y - r*0.38}, {X: x + r*0.62, Y: y + r*0.05}}, rgb(0xf7f7fa))
		ellipse(dst, x-r*0.03, y-r*0.15, r*0.57, r*0.17, c)
		line(dst, x-r*0.6, y-r*0.05, x-r*0.85, y+r*0.12, r*0.1, rgb(0xd8d8e0))
		line(dst, x-r*0.85, y+r*0.12, x-r*0.5, y+r*0.35, r*0.1, rgb(0xd8d8e0))
		circle(dst, x-r*0.2, y-r*0.2, r*0.06, rgba(0xffffff, 0.7))
		switch it {
		case sim.SaucePoivre:
			for k := 0; k < 5; k++ {
				circle(dst, x-r*0.35+float64(k)*r*0.16, y-r*0.14+float64(k%2)*r*0.05, r*0.04, rgb(0x2a2a2a))
			}
		case sim.Bearnaise, sim.SauceTartare:
			for k := 0; k < 4; k++ {
				ellipse(dst, x-r*0.3+float64(k)*r*0.2, y-r*0.15, r*0.06, r*0.03, rgb(0x3f8a2a))
			}
		case sim.Hollandaise:
			ellipse(dst, x+r*0.25, y-r*0.18, r*0.12, r*0.05, rgb(0xfff07a))
		}
	}
	return true
}

// drawSaucePlant : la moutarde (tiges vertes, grappes de petites fleurs jaunes).
func drawSaucePlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it != sim.GrainesMoutarde {
		return false
	}
	sway := 0.0
	if gr >= 1 {
		sway = math.Sin(t*2) * 3
	}
	h := 10 + 46*gr
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	ellipse(dst, x-8, y-4, 9, 4, rgb(0x4f9a34))
	ellipse(dst, x+8, y-5, 9, 4, rgb(0x5aa83a))
	for k := -1; k <= 1; k++ {
		tx := x + float64(k)*9 + sway
		line(dst, x+float64(k)*2, y, tx, y-h+float64(k*k)*6, 2.5, rgb(0x5a9a34))
		if gr > 0.4 {
			fc := lerpCol(0xb8d65a, 0xf5d020, math.Min(1, (gr-0.4)/0.6))
			for j := 0; j < 4; j++ {
				circle(dst, tx+float64(j%2*2-1)*4, y-h+float64(k*k)*6-float64(j)*4+6, 3.5+2*gr, fc)
			}
		}
	}
	return true
}

// drawSauceMachine : des marmites de cuivre sous une hotte ; le contenu a la couleur de la sauce. La vinaigrerie :
// un tonneau couché ; le moulin à moutarde : deux meules.
func drawSauceMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	if cam.iso {
		upright(b.C().X, b.Y+b.H, func() { drawSauceMachineFlat(dst, s, t) })
		return
	}
	drawSauceMachineFlat(dst, s, t)
}

func drawSauceMachineFlat(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	ellipse(dst, b.C().X+8, b.Y+b.H+2, b.W*0.55, 12, rgba(0x000000, 0.16))
	turn := 0.0
	if s.Working {
		turn = t * 2.5
	}
	building(dst, b, 0xfff8e6, sauceGold)
	switch s.Item {
	case sim.Vinaigre:
		// le tonneau couché, cerclé de fer, son robinet
		cx, cy := b.X+90, b.Y+b.H-62
		ellipse(dst, cx, cy, 62, 40, rgb(0x9a6a3a))
		for k := -1; k <= 1; k++ {
			line(dst, cx+float64(k)*30, cy-38, cx+float64(k)*30, cy+38, 4, rgb(0x5a5a5a))
		}
		circle(dst, cx+64, cy, 10, rgb(0x7a4a26))
		rect(dst, cx+70, cy+4, 8, 18, rgb(0xb0b0b0))
		if s.Working && math.Mod(t, 1) < 0.5 {
			circle(dst, cx+74, cy+28, 3, rgb(sauceColor(sim.Vinaigre)))
		}
	case sim.Moutarde:
		// deux meules de pierre qui tournent, les graines qui tombent
		for k := 0; k < 2; k++ {
			cx, cy := b.X+60+float64(k)*80, b.Y+b.H-60
			circle(dst, cx, cy, 34, rgb(0x9a948a))
			circle(dst, cx, cy, 27, rgb(0xb8b2a6))
			a := turn
			if k == 1 {
				a = -turn
			}
			for j := 0; j < 4; j++ {
				aa := a + float64(j)*math.Pi/2
				line(dst, cx+math.Cos(aa)*6, cy+math.Sin(aa)*6, cx+math.Cos(aa)*25, cy+math.Sin(aa)*25, 2, rgb(0x7a746a))
			}
		}
		drawItem(dst, sim.GrainesMoutarde, b.X+100, b.Y+b.H-118, 14)
	default:
		// la hotte, les marmites de cuivre, la cuillère qui tourne
		rect(dst, b.X+18, b.Y+20, b.W-36, 14, rgb(0xb8bcc4))
		n := int((b.W - 120) / 70)
		n = max(1, min(n, 3))
		for k := 0; k < n; k++ {
			cx, cy := b.X+60+float64(k)*72, b.Y+b.H-58
			ellipse(dst, cx, cy+22, 30, 8, rgba(0x000000, 0.2))
			roundRect(dst, cx-30, cy-16, 60, 40, 10, rgb(0xc07a3a))
			ellipse(dst, cx, cy-16, 30, 9, rgb(0xa0602a))
			ellipse(dst, cx, cy-16, 25, 7, rgb(sauceColor(s.Item)))
			a := turn + float64(k)
			line(dst, cx, cy-16, cx+math.Cos(a)*16, cy-46+math.Sin(a)*4, 3, rgb(0x8a5a2a))
			if s.Working {
				circle(dst, cx-8+math.Mod(t*9+float64(k)*5, 16), cy-30-math.Mod(t*20+float64(k)*7, 18), 3, rgba(0xffffff, 0.6))
			}
		}
	}
	drawItem(dst, s.Item, b.X+b.W-62, b.Y+b.H-50, 22)
}

// sauceBackPath : le chemin de terre du champ de moutarde jusqu'à la porte de derrière (par-dessus la route).
func sauceBackPath(dst *ebiten.Image, p *sim.Place) {
	f := p.Station("champ_moutarde")
	if f == nil {
		return
	}
	x := f.Body.C().X
	y0, y1 := f.Body.Y+f.Body.H+40, 130-p.Lift
	rect(dst, x-30, y0, 60, y1-y0, rgba(0xa47447, 0.55))
	rect(dst, x-40, y1-4, 80, 22, rgb(0x6f6a62)) // (la porte de derrière, dans le mur de la réserve)
	rect(dst, x-32, y1, 64, 18, rgb(0x8a5a2a))
}
