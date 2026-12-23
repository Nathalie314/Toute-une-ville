package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La fabrique de pâtes (30/12) : les icônes de la semoule et des douze pâtes, le moulin à semoule et les presses.

const (
	pastaCol  = 0xf2d27a // (la couleur des pâtes sèches)
	pastaDark = 0xd9b04f
	pastaEgg  = 0xf5c542 // (aux œufs : plus jaunes)
)

// drawItemPates : faux si ce n'est pas un produit de la fabrique de pâtes.
func drawItemPates(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Semoule || it > sim.Tortellinis {
		return false
	}
	pc, dk := rgb(pastaCol), rgb(pastaDark)
	switch it {
	case sim.Semoule:
		// un sac de toile, la semoule dorée qui dépasse, un épi de blé dessiné
		roundRect(dst, x-r*0.7, y-r*0.5, r*1.4, r*1.3, r*0.25, rgb(0xe9dcc0))
		ellipse(dst, x, y-r*0.5, r*0.62, r*0.22, rgb(0xf0c867))
		for k := 0; k < 8; k++ {
			circle(dst, x-r*0.45+float64(k)*r*0.13, y-r*0.52+float64(k%2)*r*0.06, r*0.05, rgb(0xd9a83a))
		}
		line(dst, x, y+r*0.6, x, y-r*0.05, r*0.06, rgb(0xb08a3a))
		for k := 0; k < 3; k++ {
			yy := y + r*0.05 + float64(k)*r*0.17
			ellipse(dst, x-r*0.1, yy, r*0.1, r*0.05, rgb(0xc9a04a))
			ellipse(dst, x+r*0.1, yy, r*0.1, r*0.05, rgb(0xc9a04a))
		}
	case sim.Spaghetti:
		// une botte de longs spaghetti, liée au milieu
		for k := 0; k < 9; k++ {
			dx := (float64(k) - 4) * r * 0.08
			line(dst, x+dx*1.4, y-r*0.9, x+dx*0.6, y+r*0.9, r*0.06, pc)
		}
		rect(dst, x-r*0.32, y-r*0.06, r*0.64, r*0.16, rgb(0x2a7a3a))
		rect(dst, x-r*0.32, y-r*0.06, r*0.21, r*0.16, rgb(0x2a7a3a))
		rect(dst, x-r*0.11, y-r*0.06, r*0.22, r*0.16, rgb(0xffffff))
		rect(dst, x+r*0.11, y-r*0.06, r*0.21, r*0.16, rgb(0xc8302a))
	case sim.Coquillettes:
		// de petits tubes coudés
		for k := 0; k < 7; k++ {
			a := float64(k) * 2.4
			cx, cy := x+r*0.5*math.Cos(a)*float64(k%3)/2, y+r*0.45*math.Sin(a)*float64(k%3)/2
			arcTube(dst, cx, cy, r*0.28, a, pc, dk)
		}
	case sim.Penne:
		// des tubes coupés en biais, striés
		for k := 0; k < 4; k++ {
			cx, cy := x-r*0.45+float64(k%2)*r*0.7, y-r*0.35+float64(k/2)*r*0.6
			polygon(dst, []V{{X: cx - r*0.4, Y: cy + r*0.12}, {X: cx - r*0.2, Y: cy - r*0.18}, {X: cx + r*0.4, Y: cy - r*0.18}, {X: cx + r*0.2, Y: cy + r*0.12}}, pc)
			for j := 0; j < 3; j++ {
				line(dst, cx-r*0.15+float64(j)*r*0.15, cy-r*0.16, cx-r*0.25+float64(j)*r*0.15, cy+r*0.1, r*0.025, dk)
			}
			ellipse(dst, cx-r*0.3, cy-r*0.03, r*0.06, r*0.12, dk)
		}
	case sim.Macaronis:
		// des tubes courts et droits
		for k := 0; k < 6; k++ {
			cx, cy := x-r*0.5+float64(k%3)*r*0.5, y-r*0.3+float64(k/3)*r*0.55
			roundRect(dst, cx-r*0.2, cy-r*0.1, r*0.4, r*0.2, r*0.08, pc)
			ellipse(dst, cx+r*0.2, cy, r*0.05, r*0.09, dk)
		}
	case sim.Fusilli:
		// des tire-bouchons
		for k := 0; k < 3; k++ {
			cx := x - r*0.5 + float64(k)*r*0.5
			for j := 0; j < 5; j++ {
				yy := y - r*0.6 + float64(j)*r*0.28
				line(dst, cx-r*0.15, yy, cx+r*0.15, yy+r*0.14, r*0.1, pc)
				line(dst, cx+r*0.15, yy+r*0.14, cx-r*0.15, yy+r*0.28, r*0.05, dk)
			}
		}
	case sim.Farfalle:
		// des nœuds papillon dentelés
		for k := 0; k < 3; k++ {
			cx, cy := x-r*0.35+float64(k%2)*r*0.7, y-r*0.35+float64(k)*r*0.35
			polygon(dst, []V{{X: cx - r*0.4, Y: cy - r*0.22}, {X: cx, Y: cy}, {X: cx - r*0.4, Y: cy + r*0.22}}, pc)
			polygon(dst, []V{{X: cx + r*0.4, Y: cy - r*0.22}, {X: cx, Y: cy}, {X: cx + r*0.4, Y: cy + r*0.22}}, pc)
			ellipse(dst, cx, cy, r*0.08, r*0.12, dk)
		}
	case sim.Linguine:
		// des pâtes longues et plates, en nid
		for k := 0; k < 5; k++ {
			ring(dst, x, y, r*(0.25+float64(k)*0.13), r*0.07, pc)
		}
		circle(dst, x, y, r*0.15, dk)
	case sim.Rigatoni:
		// de gros tubes striés, debout
		for k := 0; k < 3; k++ {
			cx := x - r*0.5 + float64(k)*r*0.5
			roundRect(dst, cx-r*0.2, y-r*0.5, r*0.4, r*0.95, r*0.08, pc)
			for j := 0; j < 3; j++ {
				line(dst, cx-r*0.1+float64(j)*r*0.1, y-r*0.45, cx-r*0.1+float64(j)*r*0.1, y+r*0.4, r*0.025, dk)
			}
			ellipse(dst, cx, y-r*0.5, r*0.2, r*0.08, dk)
		}
	case sim.Tagliatelles:
		// des nids de rubans aux œufs
		for k := 0; k < 2; k++ {
			cx := x - r*0.38 + float64(k)*r*0.76
			for j := 0; j < 4; j++ {
				ring(dst, cx, y, r*(0.12+float64(j)*0.08), r*0.06, rgb(pastaEgg))
			}
		}
	case sim.Lasagnes:
		// des feuilles ondulées, empilées
		for k := 0; k < 3; k++ {
			yy := y - r*0.4 + float64(k)*r*0.32
			roundRect(dst, x-r*0.8, yy, r*1.6, r*0.26, r*0.05, rgb(pastaEgg))
			for j := 0; j < 8; j++ {
				circle(dst, x-r*0.75+float64(j)*r*0.21, yy+r*0.01, r*0.06, rgb(pastaEgg))
				circle(dst, x-r*0.75+float64(j)*r*0.21, yy+r*0.25, r*0.06, rgb(pastaEgg))
			}
			line(dst, x-r*0.7, yy+r*0.13, x+r*0.7, yy+r*0.13, r*0.025, dk)
		}
	case sim.Raviolis:
		// des carrés farcis, bords dentelés
		for k := 0; k < 4; k++ {
			cx, cy := x-r*0.35+float64(k%2)*r*0.7, y-r*0.35+float64(k/2)*r*0.7
			roundRect(dst, cx-r*0.3, cy-r*0.3, r*0.6, r*0.6, r*0.06, rgb(pastaEgg))
			circle(dst, cx, cy, r*0.18, rgb(0xe8b84a))
			circle(dst, cx-r*0.04, cy-r*0.05, r*0.06, rgb(0xa0522d))
		}
	case sim.Tortellinis:
		// des anneaux farcis, repliés
		for k := 0; k < 3; k++ {
			cx, cy := x-r*0.45+float64(k)*r*0.45, y-r*0.2+float64(k%2)*r*0.4
			circle(dst, cx, cy, r*0.28, rgb(pastaEgg))
			circle(dst, cx, cy+r*0.04, r*0.1, rgb(0xfff4d0))
			ellipse(dst, cx, cy-r*0.22, r*0.18, r*0.07, dk)
		}
	}
	return true
}

// arcTube : une coquillette (un petit tube coudé).
func arcTube(dst *ebiten.Image, cx, cy, r, a float64, c, d color.Color) {
	for k := 0; k <= 6; k++ {
		t := a + float64(k)*0.35
		circle(dst, cx+r*math.Cos(t), cy+r*math.Sin(t), r*0.32, c)
	}
	circle(dst, cx+r*math.Cos(a), cy+r*math.Sin(a), r*0.16, d)
}

// drawPatesMachine : le moulin à semoule (deux meules de pierre) ou une presse à pâtes (une trémie, une vis, une
// filière de bronze d'où sortent les pâtes).
func drawPatesMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	if cam.iso {
		upright(b.C().X, b.Y+b.H, func() { drawPatesMachineFlat(dst, s, t) })
		return
	}
	drawPatesMachineFlat(dst, s, t)
}

func drawPatesMachineFlat(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	ellipse(dst, b.C().X+8, b.Y+b.H+2, b.W*0.55, 12, rgba(0x000000, 0.16))
	turn := 0.0
	if s.Working {
		turn = t * 2.5
	}
	if s.Item == sim.Semoule {
		// le moulin : un bâtiment de pierre, sa roue, ses deux meules
		building(dst, b, 0xe8dcc4, 0x8a6a3a)
		cx, cy := b.C().X+40, b.Y+b.H-62
		circle(dst, cx, cy, 44, rgb(0x9a948a))
		circle(dst, cx, cy, 36, rgb(0xb8b2a6))
		for k := 0; k < 6; k++ {
			a := turn + float64(k)*math.Pi/3
			line(dst, cx+math.Cos(a)*8, cy+math.Sin(a)*8, cx+math.Cos(a)*34, cy+math.Sin(a)*34, 2, rgb(0x7a746a))
		}
		circle(dst, cx, cy, 8, rgb(0x5a544a))
		// la trémie de blé et le sac de semoule
		polygon(dst, []V{{X: b.X + 30, Y: b.Y + b.H - 110}, {X: b.X + 90, Y: b.Y + b.H - 110}, {X: b.X + 70, Y: b.Y + b.H - 80}, {X: b.X + 50, Y: b.Y + b.H - 80}}, rgb(0x8a6a3a))
		drawItem(dst, sim.Ble, b.X+60, b.Y+b.H-118, 14)
		drawItem(dst, sim.Semoule, b.X+60, b.Y+b.H-42, 20)
		return
	}
	// une presse : le bâti vert, blanc et rouge, la trémie de semoule, la vis, la filière
	building(dst, b, 0xfbf6ea, 0x2a7a3a)
	rect(dst, b.X+b.W*0.36, b.Y+6, b.W*0.28, 10, rgb(0xffffff))
	rect(dst, b.X+b.W*0.64, b.Y+6, b.W*0.3, 10, rgb(0xc8302a))
	bx, by := b.X+26, b.Y+b.H-96
	roundRect(dst, bx, by, 110, 44, 10, rgb(0xb8bcc4)) // le cylindre de la vis
	for k := 0; k < 5; k++ {
		xx := bx + 10 + math.Mod(float64(k)*22+turn*20, 100)
		line(dst, xx, by+6, xx+10, by+38, 3, rgb(0x8a8e96))
	}
	polygon(dst, []V{{X: bx + 10, Y: by - 30}, {X: bx + 56, Y: by - 30}, {X: bx + 42, Y: by}, {X: bx + 24, Y: by}}, rgb(0x9aa0a8)) // la trémie
	circle(dst, bx+118, by+22, 16, rgb(0xc08a3a))                                                                                  // la filière de bronze
	circle(dst, bx+118, by+22, 9, rgb(0xa06a2a))
	// les pâtes qui sortent
	drawItem(dst, s.Item, b.X+b.W-62, b.Y+b.H-48, 22)
	if s.Working {
		for k := 0; k < 3; k++ {
			yy := by + 14 + float64(k)*9
			line(dst, bx+132, yy, bx+150+math.Mod(t*30+float64(k)*7, 20), yy, 3, rgb(pastaCol))
		}
	}
}
