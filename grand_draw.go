package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le Grand Restaurant (29/12) : la salle de la crêperie habillée en grande brasserie chic (un parquet en
// point de Hongrie, un tapis rouge bordé d'or, des murs crème à moulures dorées, des lustres), un jardin à la
// française de l'autre côté du mur de droite, des tables rondes à nappe blanche (sel, poivre, une bougie),
// des postes de cuisine en inox (des fourneaux pour les plats, un plan de travail pour les entrées, un
// marbre de pâtissier pour les desserts), et ses douze plats.

// grandHall : le sol de la salle et sa décoration.
func (g *game) grandHall(dst *ebiten.Image, p *sim.Place, kx, sy, kw float64) {
	h := sim.CrepBotY - sy
	rect(dst, kx, sy, kw, h, rgb(0x9a6236))
	// le parquet en point de Hongrie : des chevrons de deux teintes
	for y := sy; y < sim.CrepBotY; y += 60 {
		for x := kx; x < kx+kw; x += 120 {
			c := rgb(0xae7444)
			if int((y-sy)/60)%2 == 0 {
				c = rgb(0xa0683c)
			}
			polygon(dst, []V{{X: x, Y: y}, {X: x + 60, Y: math.Min(y+60, sim.CrepBotY)}, {X: x + 60, Y: math.Min(y+60, sim.CrepBotY) - 18}, {X: x, Y: y + 18}}, c)
			line(dst, x+60, y, x+60, math.Min(y+60, sim.CrepBotY), 1, rgba(0x5a3a1e, 0.25))
		}
	}
	// le tapis rouge, de la porte jusqu'au fond de la salle, bordé d'or
	cx := sim.CrepDoorX
	rect(dst, cx-130, sy+200, 260, sim.CrepBotY-sy-200, rgb(0x9a1f2a))
	line(dst, cx-118, sy+200, cx-118, sim.CrepBotY, 4, rgb(0xd9b24a))
	line(dst, cx+118, sy+200, cx+118, sim.CrepBotY, 4, rgb(0xd9b24a))
	// de grands tapis sous les tables, bordeaux à frise dorée
	for _, x0 := range []float64{280, 3240} {
		w := 1980.0
		if x0+w > p.RestoBX1()-40 {
			w = p.RestoBX1() - 40 - x0
		}
		if w < 200 {
			continue
		}
		roundRect(dst, x0, sy+250, w, h-330, 24, rgba(0x6a1420, 0.28))
		roundRect(dst, x0+16, sy+266, w-32, h-362, 18, rgba(0xd9b24a, 0.18))
		roundRect(dst, x0+26, sy+276, w-52, h-382, 14, rgba(0x6a1420, 0.22))
	}
	// des lustres (vus de dessus : des bras dorés, des bougies) au-dessus des allées
	for _, x := range []float64{930, 2410, 3890} {
		y := sy + 545
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			line(dst, x, y, x+math.Cos(a)*46, y+math.Sin(a)*30, 3, rgba(0xd9b24a, 0.8))
			circle(dst, x+math.Cos(a)*46, y+math.Sin(a)*30, 6, rgba(0xfff3c0, 0.9))
		}
		circle(dst, x, y, 12, rgb(0xd9b24a))
		circle(dst, x, y, 70, rgba(0xfff3c0, 0.08))
	}
	// de grandes plantes en pots, de part et d'autre de l'entrée
	for _, x := range []float64{cx - 260, cx + 260} {
		y := sim.CrepBotY - 70.0
		circle(dst, x, y, 34, rgb(0x6a4a3a))
		for k := 0; k < 7; k++ {
			a := float64(k) * math.Pi * 2 / 7
			ellipse(dst, x+math.Cos(a)*26, y-10+math.Sin(a)*18, 22, 12, rgb(0x3f7a3a))
		}
		circle(dst, x, y-12, 14, rgb(0x5a9a4a))
	}
}

// grandWalls : les murs crème à moulures dorées, des miroirs dans le mur du bas.
func grandWalls(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	rect(dst, b.X, b.Y, b.W, b.H, rgb(0xf3e9d6))
	if b.W >= b.H {
		line(dst, b.X, b.Y+4, b.X+b.W, b.Y+4, 3, rgb(0xc9a24a))
		line(dst, b.X, b.Y+b.H-4, b.X+b.W, b.Y+b.H-4, 3, rgb(0xc9a24a))
		for x := b.X + 40; x < b.X+b.W-30; x += 160 {
			roundRect(dst, x, b.Y+10, 110, math.Max(4, b.H-20), 4, rgba(0xc9a24a, 0.35))
		}
	} else {
		line(dst, b.X+4, b.Y, b.X+4, b.Y+b.H, 3, rgb(0xc9a24a))
		line(dst, b.X+b.W-4, b.Y, b.X+b.W-4, b.Y+b.H, 3, rgb(0xc9a24a))
	}
}

// grandGarden : le jardin à la française derrière le mur de droite : des allées de gravier, des haies
// taillées, une fontaine.
func (g *game) grandGarden(dst *ebiten.Image, x0, x1 float64) {
	if x1 <= x0 {
		return
	}
	y0, y1 := 300.0, sim.CrepBotY+20
	rect(dst, x0, y0, x1-x0, y1-y0, rgb(0xe3d7b8)) // le gravier
	cx, cy := (x0+x1)/2, (y0+y1)/2
	// quatre parterres de buis autour de la fontaine
	pw, ph := (x1-x0)/2-90, (y1-y0)/2-90
	for _, dx := range []float64{-1, 1} {
		for _, dy := range []float64{-1, 1} {
			px := cx + dx*(pw/2+45) - pw/2
			py := cy + dy*(ph/2+45) - ph/2
			roundRect(dst, px, py, pw, ph, 18, rgb(0x3f7a3a))
			roundRect(dst, px+14, py+14, pw-28, ph-28, 12, rgb(0x6aa25a))
			roundRect(dst, px+34, py+34, pw-68, ph-68, 10, rgb(0x3f7a3a))
			for k := 0; k < 3; k++ { // des fleurs
				circle(dst, px+pw/2-40+float64(k)*40, py+ph/2, 9, rgb([]uint32{0xd9342b, 0xf2f2f2, 0xd9342b}[k]))
			}
		}
	}
	// la fontaine : un bassin rond, le jet d'eau
	circle(dst, cx, cy, 92, rgb(0xd0c8b8))
	circle(dst, cx, cy, 80, rgb(0x5fa8d8))
	circle(dst, cx, cy, 18, rgb(0xd0c8b8))
	for k := 0; k < 8; k++ {
		a := float64(k)*math.Pi/4 + g.t
		r := 30 + 14*math.Sin(g.t*3+float64(k))
		circle(dst, cx+math.Cos(a)*r, cy+math.Sin(a)*r*0.7, 5, rgba(0xffffff, 0.7))
	}
	// des ifs taillés en cône, aux coins
	for _, q := range []V{{X: x0 + 50, Y: y0 + 50}, {X: x1 - 50, Y: y0 + 50}, {X: x0 + 50, Y: y1 - 60}, {X: x1 - 50, Y: y1 - 60}} {
		circle(dst, q.X, q.Y, 32, rgb(0x2f5a2a))
		circle(dst, q.X-6, q.Y-6, 20, rgb(0x4a7a3a))
	}
}

// grandStation : un poste de chef. Les entrées : un plan de travail froid ; les plats : un fourneau, une
// sauteuse (fumante quand ça cuit) ; les desserts : un marbre de pâtissier.
func (g *game) grandStation(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	switch sim.GrandCourse(s.Item) {
	case 0: // le plan froid : une planche à découper, un couteau
		roundRect(dst, b.X+14, b.Y+80, 130, 46, 8, rgb(0xd8b48a))
		line(dst, b.X+30, b.Y+90, b.X+90, b.Y+90, 3, rgba(0x8a6a3a, 0.5))
		line(dst, b.X+100, b.Y+96, b.X+140, b.Y+86, 5, rgb(0x9aa4ac))
		if s.Working || s.Pile > 0 {
			ellipse(dst, b.X+70, b.Y+106, 34, 13, rgb(0xffffff))
			drawItem(dst, s.Item, b.X+70, b.Y+102, 12)
		}
	case 1: // le fourneau : deux feux, une sauteuse
		roundRect(dst, b.X+14, b.Y+78, 130, 50, 8, rgb(0x2b2b2b))
		for k := 0; k < 2; k++ {
			x := b.X + 48 + float64(k)*62
			ring(dst, x, b.Y+103, 16, 4, rgb(0x55595e))
			if s.Working {
				for j := 0; j < 8; j++ {
					a := float64(j) * math.Pi / 4
					circle(dst, x+math.Cos(a)*16, b.Y+103+math.Sin(a)*8, 3, rgb(0x5aa0ff))
				}
			}
		}
		ellipse(dst, b.X+48, b.Y+100, 26, 13, rgb(0x6a6e74))
		line(dst, b.X+22, b.Y+100, b.X+2, b.Y+94, 5, rgb(0x2b2b2b))
		if s.Working || s.Pile > 0 {
			drawItem(dst, s.Item, b.X+48, b.Y+97, 11)
		}
		if s.Working {
			for k := 0; k < 3; k++ {
				yy := b.Y + 70 - math.Mod(g.t*30+float64(k)*14, 40)
				circle(dst, b.X+36+float64(k)*13, yy, 6, rgba(0xffffff, 0.45))
			}
		}
	default: // le marbre du pâtissier : une poche à douille, un fouet
		roundRect(dst, b.X+14, b.Y+80, 130, 46, 8, rgb(0xf0eeea))
		for k := 0; k < 4; k++ {
			line(dst, b.X+20+float64(k)*30, b.Y+84, b.X+40+float64(k)*30, b.Y+122, 1.5, rgba(0x9a9a9a, 0.4))
		}
		polygon(dst, []V{{X: b.X + 110, Y: b.Y + 88}, {X: b.X + 140, Y: b.Y + 100}, {X: b.X + 110, Y: b.Y + 112}}, rgb(0xffffff))
		if s.Working || s.Pile > 0 {
			ellipse(dst, b.X+62, b.Y+106, 34, 13, rgb(0xffffff))
			drawItem(dst, s.Item, b.X+62, b.Y+102, 12)
		}
	}
	drawItem(dst, s.Item, b.X+b.W-46, b.Y+102, 20)
	if s.Pile > 0 {
		say(dst, "Prêt !", b.X+b.W-46, b.Y+50, 16, true, 0, rgb(0x2fa86b))
	}
	sign(dst, b.C().X, b.Y+b.H-4, s.Name)
}

// grandTableTop : la table ronde à nappe blanche, le sel, le poivre et une bougie au milieu.
func grandTableTop(dst *ebiten.Image, tb *sim.CrepTable) {
	b := tb.Body()
	c := b.C()
	rx, ry := b.W/2+4, b.H/2+6
	if tb.Seats == 2 {
		rx = ry
	}
	ellipse(dst, c.X, c.Y, rx+6, ry+6, rgb(0xd9d2c4)) // la nappe tombe
	ellipse(dst, c.X, c.Y, rx, ry, rgb(0xffffff))
	ellipse(dst, c.X, c.Y, rx-10, ry-10, rgb(0xf7f4ee))
	// la bougie, le sel (blanc) et le poivre (noir)
	circle(dst, c.X, c.Y, 7, rgb(0xd9b24a))
	circle(dst, c.X, c.Y-2, 3, rgb(0xfff3a0))
	roundRect(dst, c.X-24, c.Y+8, 10, 16, 3, rgb(0xeef0f2))
	circle(dst, c.X-19, c.Y+8, 4, rgb(0x9aa4ac))
	roundRect(dst, c.X+14, c.Y+8, 10, 16, 3, rgb(0x2b2b2b))
	circle(dst, c.X+19, c.Y+8, 4, rgb(0x9aa4ac))
}

// drawItemGrand : les douze plats du Grand Restaurant.
func drawItemGrand(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.GrandFirst || it >= sim.GrandFirst+sim.GrandN {
		return false
	}
	plate := func(c uint32) {
		ellipse(dst, x, y+r*0.15, r*1.05, r*0.75, rgb(0xb8c4cc))
		ellipse(dst, x, y+r*0.1, r, r*0.7, rgb(c))
	}
	switch it - sim.GrandFirst {
	case 0: // les œufs mimosa : des demi-œufs, le jaune émietté, de la salade, des olives
		plate(0xffffff)
		ellipse(dst, x-r*0.55, y+r*0.2, r*0.3, r*0.18, rgb(0x6cbf4a))
		for k := 0; k < 3; k++ {
			ox := x - r*0.35 + float64(k)*r*0.4
			ellipse(dst, ox, y+r*0.05, r*0.22, r*0.3, rgb(0xfbfaf4))
			circle(dst, ox, y+r*0.05, r*0.13, rgb(0xf6d04a))
		}
		circle(dst, x+r*0.6, y+r*0.35, r*0.08, rgb(0x2b2b2b))
		circle(dst, x-r*0.1, y+r*0.42, r*0.08, rgb(0x2b2b2b))
	case 1: // le steak frites : le steak, un tas de frites
		plate(0xffffff)
		ellipse(dst, x-r*0.3, y+r*0.1, r*0.42, r*0.3, rgb(0x6a2e1e))
		ellipse(dst, x-r*0.35, y+r*0.05, r*0.3, r*0.2, rgb(0x8a3e26))
		for k := 0; k < 6; k++ {
			rect(dst, x+r*0.15+float64(k%3)*r*0.13, y-r*0.3+float64(k/3)*r*0.2, r*0.09, r*0.5, rgb(0xf6cf5a))
		}
	case 2: // la salade de fruits : une coupe, des fruits en dés
		ellipse(dst, x, y+r*0.2, r*0.9, r*0.45, rgb(0xd8e6ee))
		ellipse(dst, x, y, r*0.85, r*0.5, rgb(0xeef6fa))
		cs := []uint32{0xd9342b, 0xf6e04a, 0x7a2a5a, 0x9acd5a, 0xf5a524, 0x3a1a3a}
		for k := 0; k < 9; k++ {
			a := float64(k) * math.Pi * 2 / 9
			circle(dst, x+math.Cos(a)*r*0.45, y+math.Sin(a)*r*0.25, r*0.13, rgb(cs[k%len(cs)]))
		}
		circle(dst, x, y, r*0.14, rgb(0xd9342b))
	case 3: // le carpaccio de Saint-Jacques : des rondelles en rosace, des dés de tomate
		plate(0xffffff)
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			ellipse(dst, x+math.Cos(a)*r*0.5, y+r*0.1+math.Sin(a)*r*0.32, r*0.2, r*0.14, rgb(0xf7ecdc))
		}
		for k := 0; k < 5; k++ {
			rect(dst, x-r*0.2+float64(k%3)*r*0.15, y-r*0.05+float64(k/3)*r*0.15, r*0.1, r*0.1, rgb(0xd9342b))
		}
		circle(dst, x+r*0.15, y+r*0.1, r*0.08, rgb(0xf6e04a))
	case 4: // le cabillaud, son riz et trois huîtres chaudes
		plate(0xffffff)
		roundRect(dst, x-r*0.6, y-r*0.2, r*0.65, r*0.38, r*0.1, rgb(0xfbfaf4))
		line(dst, x-r*0.45, y-r*0.15, x-r*0.35, y+r*0.12, r*0.03, rgba(0xc8b89a, 0.8))
		ellipse(dst, x+r*0.4, y-r*0.1, r*0.32, r*0.22, rgb(0xf2eee2))
		for k := 0; k < 3; k++ {
			hx := x - r*0.4 + float64(k)*r*0.4
			ellipse(dst, hx, y+r*0.4, r*0.18, r*0.11, rgb(0x9a958a))
			ellipse(dst, hx, y+r*0.4, r*0.11, r*0.07, rgb(0xe8c48a))
		}
	case 5: // la poire Conférence au chocolat : une poire debout, nappée de chocolat
		plate(0xffffff)
		ellipse(dst, x, y+r*0.25, r*0.65, r*0.3, rgb(0x5a2e1a))
		ellipse(dst, x, y+r*0.05, r*0.35, r*0.4, rgb(0xe8d89a))
		circle(dst, x, y-r*0.38, r*0.2, rgb(0xe8d89a))
		ellipse(dst, x, y-r*0.38, r*0.22, r*0.1, rgb(0x5a2e1a))
		line(dst, x, y-r*0.58, x+r*0.08, y-r*0.78, r*0.06, rgb(0x6e4322))
	case 6: // le tartare de langoustines : un cylindre, l'avocat, une langoustine entière
		plate(0xffffff)
		rect(dst, x-r*0.35, y-r*0.15, r*0.5, r*0.35, rgb(0xf3b8a0))
		ellipse(dst, x-r*0.1, y-r*0.15, r*0.25, r*0.1, rgb(0x9acd5a))
		ellipse(dst, x-r*0.1, y+r*0.2, r*0.25, r*0.1, rgb(0xe89a80))
		for k := 0; k < 5; k++ {
			circle(dst, x+r*0.3+float64(k)*r*0.1, y+r*0.3-float64(k)*r*0.1, r*0.07, rgb(0xf07a5a))
		}
	case 7: // le homard et ses pommes vapeur
		plate(0xffffff)
		for k := 0; k < 5; k++ {
			ellipse(dst, x-r*0.4+float64(k)*r*0.18, y-r*0.05, r*0.14, r*0.2, rgb(0xd9342b))
		}
		circle(dst, x-r*0.65, y-r*0.25, r*0.14, rgb(0xb02a22))
		circle(dst, x-r*0.65, y+r*0.15, r*0.14, rgb(0xb02a22))
		for k := 0; k < 3; k++ {
			circle(dst, x+r*0.15+float64(k)*r*0.22, y+r*0.38, r*0.12, rgb(0xf2dc8a))
		}
	case 8: // la meringue et son sorbet coco : un dôme blanc, une boule, des copeaux de coco
		plate(0xffffff)
		ellipse(dst, x-r*0.3, y+r*0.05, r*0.4, r*0.32, rgb(0xfbf6ea))
		ellipse(dst, x-r*0.35, y-r*0.05, r*0.22, r*0.14, rgb(0xffffff))
		circle(dst, x+r*0.4, y, r*0.28, rgb(0xf4f4f0))
		for k := 0; k < 4; k++ {
			rect(dst, x+r*0.25+float64(k)*r*0.1, y+r*0.35, r*0.06, r*0.12, rgb(0x8a5a33))
		}
	case 9: // le pressé de foie gras : une tranche marbrée, une figue, une tranche de brioche
		plate(0xffffff)
		roundRect(dst, x-r*0.6, y-r*0.25, r*0.6, r*0.45, r*0.06, rgb(0xf2d6b8))
		line(dst, x-r*0.55, y-r*0.05, x-r*0.05, y-r*0.05, r*0.04, rgba(0xb88a5a, 0.6))
		circle(dst, x+r*0.25, y-r*0.1, r*0.2, rgb(0x6a2a5a))
		circle(dst, x+r*0.25, y-r*0.1, r*0.1, rgb(0xd95a6a))
		roundRect(dst, x+r*0.05, y+r*0.2, r*0.55, r*0.3, r*0.08, rgb(0xe8b04a))
		rect(dst, x+r*0.1, y+r*0.25, r*0.45, r*0.2, rgb(0xfbe8b0))
	case 10: // le filet de bœuf au beurre noisette : le filet rond, des carottes, des pommes de terre
		plate(0xffffff)
		circle(dst, x-r*0.2, y, r*0.38, rgb(0x5a2418))
		circle(dst, x-r*0.2, y, r*0.28, rgb(0xa03a2a))
		ellipse(dst, x-r*0.2, y+r*0.3, r*0.4, r*0.08, rgba(0xc8904a, 0.8))
		for k := 0; k < 3; k++ {
			line(dst, x+r*0.25, y-r*0.35+float64(k)*r*0.2, x+r*0.6, y-r*0.25+float64(k)*r*0.2, r*0.09, rgb(0xf08a24))
		}
		circle(dst, x+r*0.3, y+r*0.4, r*0.12, rgb(0xf2dc8a))
		circle(dst, x+r*0.55, y+r*0.3, r*0.12, rgb(0xf2dc8a))
	case 11: // le mille-feuille : des couches de pâte et de crème, le glaçage à motifs
		plate(0xffffff)
		for k := 0; k < 3; k++ {
			yy := y + r*0.3 - float64(k)*r*0.25
			rect(dst, x-r*0.6, yy, r*1.2, r*0.12, rgb(0xd99a4a))
			rect(dst, x-r*0.6, yy-r*0.13, r*1.2, r*0.13, rgb(0xfbf0d0))
		}
		rect(dst, x-r*0.6, y-r*0.5, r*1.2, r*0.12, rgb(0xffffff))
		for k := 0; k < 4; k++ {
			line(dst, x-r*0.5+float64(k)*r*0.3, y-r*0.5, x-r*0.4+float64(k)*r*0.3, y-r*0.38, r*0.04, rgb(0x5a2e1a))
		}
	}
	return true
}
