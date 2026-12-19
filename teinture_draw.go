package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La teinturerie (19/12) : le jardin des teintures, la rangée des cuves (cuivre, couleurs, vapeur), l'atelier, la
// boutique, et les icônes (plantes, pigments, peintures, encres, pastels, aquarelles, boîtes, coffret). Aussi le
// cirier de ma ferme et le bac à brou de l'huilerie.

// teintCol : la couleur de chaque pigment (et de ce qu'on en fait).
var teintCol = map[sim.Item]uint32{
	sim.PigRouge: 0xc0262e, sim.PigBleu: 0x4f86c6, sim.PigJaune: 0xf2c81e, sim.PigRose: 0xf06a8a, sim.PigOrange: 0xe8762a,
	sim.PigVert: 0x3f9a4a, sim.PigIndigo: 0x2a3a8a, sim.PigViolet: 0x7a3a9a, sim.PigBrun: 0x6a4220, sim.PigNoir: 0x22222a,
	sim.PigOr: 0xe8a81e,
}

// teintPlantCol : la plante, telle qu'on la voit pousser.
var teintPlantCol = map[sim.Item]uint32{
	sim.Garance: 0xb8343a, sim.PastelPl: 0xf0d84a, sim.Gaude: 0xe8d23a, sim.Coquelicot: 0xe8302a, sim.Safran: 0x9a6ad8,
	sim.IndigoPl: 0xc88ad0, sim.Sureau: 0x3a2a4a, sim.Gomme: 0xf2c25a,
}

// pigOf : le pigment d'un produit (sa couleur principale).
func pigOf(it sim.Item) sim.Item {
	return map[sim.Item]sim.Item{sim.PeintRouge: sim.PigRouge, sim.PeintBleue: sim.PigBleu, sim.PeintJaune: sim.PigJaune,
		sim.PeintVerte: sim.PigVert, sim.PastelRose: sim.PigRose, sim.PastelOrange: sim.PigOrange, sim.PastelViolet: sim.PigViolet,
		sim.EncreBleue: sim.PigIndigo, sim.EncreBrune: sim.PigBrun, sim.EncreNoire: sim.PigNoir}[it]
}

func init() {
	for it, c := range teintPlantCol {
		cropCol[it] = c
	}
}

// teintGround : le jardin, la rangée des cuves, l'atelier, la boutique, la route.
func (g *game) teintGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xe8dcc0)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// le jardin : une terre brune et des bordures d'herbe
	roundRect(dst, x0-40, -700, x1-x0+80, 690, 34, rgb(0x8cb86a))
	roundRect(dst, x0-30, -690, x1-x0+60, 670, 30, rgba(0xa8c880, 0.9))
	roundRect(dst, x0-150, -690, 300, 34, 10, rgb(0x5a7a2a))
	say(dst, "LE JARDIN DES TEINTURES", x0+5, -673, 16, true, 0, rgb(0xfffbe6))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	// les cuves : un sol de pierre, des taches de couleur
	cy := sim.TeintCuveY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a8078))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xd8d0c4))
	for x := x0 - 20; x < x1+20; x += 60 {
		for y := cy - 20; y < cy+280; y += 60 {
			if int((x+y)/60)%2 == 0 {
				rect(dst, x+2, y+2, 56, 56, rgba(0xc4bab0, 0.6))
			}
		}
	}
	for k := 0; k < 30; k++ { // (des éclaboussures de teinture)
		px := x0 + math.Mod(float64(k)*541, x1-x0)
		py := cy + 230 + math.Mod(float64(k)*37, 50)
		c := sim.TeintPigments[k%len(sim.TeintPigments)]
		ellipse(dst, px, py, 10+math.Mod(float64(k)*7, 8), 5, rgba(teintCol[c], 0.35))
	}
	roundRect(dst, x0-150, cy-30, 290, 34, 10, rgb(0x8a4a2a))
	say(dst, "LES CUVES", x0-5, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un parquet clair
	roundRect(dst, x0-40, 462, x1-x0+80, 458, 30, rgb(0xb89060))
	roundRect(dst, x0-30, 472, x1-x0+60, 438, 26, rgb(0xf2e4c8))
	for x := x0 - 20.0; x < x1+20; x += 120 {
		line(dst, x, 474, x, 908, 2, rgba(0xb89060, 0.4))
	}
	roundRect(dst, x0-130, 480, 270, 34, 10, rgb(0x2a5a8a))
	say(dst, "L'ATELIER", x0+5, 497, 18, true, 0, rgb(0xfffbe6))
	g.drawTapis(dst, p, 0x2a5a8a)
	// la boutique : un plancher clair, des bandes de couleur comme un nuancier
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0x8a8a9a))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xf4f0e8))
	for i, x := 0, 120.0; x < p.W-140; i, x = i+1, x+80 {
		c := sim.TeintPigments[i%len(sim.TeintPigments)]
		rect(dst, x, 1040, 80, 14, rgba(teintCol[c], 0.6))
		rect(dst, x, 1436, 80, 14, rgba(teintCol[c], 0.6))
	}
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-170, 1470, 340, 46, 8, rgb(0x2a5a8a))
	say(dst, "LA TEINTURERIE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des pots de peinture le long de la boutique
	for i, x := 0, 80.0; x < p.W-80; i, x = i+1, x+60 {
		if math.Abs(x-gx) < 120 {
			continue
		}
		c := sim.TeintPigments[i%len(sim.TeintPigments)]
		rect(dst, x-12, 1520, 24, 22, rgb(0xb8b8c0))
		ellipse(dst, x, 1520, 12, 4, rgb(teintCol[c]))
	}
}

// drawTeintPlant : les plantes du jardin des teintures (faux si ce n'en est pas une).
func drawTeintPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it < sim.Garance || it > sim.Gomme {
		return false
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	leaf := rgb(0x4f8a3a)
	h := 10 + 34*gr
	sway := 0.0
	if gr >= 1 {
		sway = math.Sin(t*2+x*0.01) * 2
	}
	c := rgb(teintPlantCol[it])
	switch it {
	case sim.Gomme: // un petit acacia : un tronc, une couronne plate, des gouttes de gomme dorée
		line(dst, x, y, x+sway, y-h, 4, rgb(0x7a5a3a))
		ellipse(dst, x+sway, y-h, 10+14*gr, 6+6*gr, rgb(0x6a9a3a))
		if gr >= 0.6 {
			circle(dst, x+3, y-h*0.5, 3, c)
			circle(dst, x-3, y-h*0.3, 2.5, c)
		}
		return true
	case sim.Sureau: // un buisson, des ombelles de baies noires
		ellipse(dst, x, y-h*0.5, 10+8*gr, 8+10*gr, leaf)
		if gr >= 0.5 {
			for k := -1; k <= 1; k++ {
				for j := 0; j < 4; j++ {
					circle(dst, x+float64(k)*9+float64(j%2)*3+sway, y-h*0.6-float64(j/2)*4, 2.2, c)
				}
			}
		}
		return true
	case sim.PastelPl, sim.Gaude: // de longues hampes à petites fleurs jaunes
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*8 + sway
			line(dst, x+float64(k)*3, y, tx, y-h, 2, leaf)
			if gr >= 0.5 {
				for j := 0; j < 4; j++ {
					circle(dst, tx+float64(j%2)*2-1, y-h+float64(j)*5, 2.2, c)
				}
			}
		}
		return true
	case sim.Garance: // une liane basse, des racines rouges qui pointent
		for k := -1; k <= 1; k++ {
			line(dst, x, y, x+float64(k)*12+sway, y-h*0.6, 2, leaf)
			ellipse(dst, x+float64(k)*10, y-h*0.5, 5, 2.5, leaf)
		}
		if gr >= 0.6 {
			line(dst, x-6, y+2, x-10, y+8, 3, c)
			line(dst, x+5, y+2, x+9, y+9, 3, c)
		}
		return true
	case sim.IndigoPl: // un petit buisson aux feuilles fines, des grappes rose-violet
		ellipse(dst, x, y-h*0.45, 8+8*gr, 6+10*gr, rgb(0x3f7a4a))
		if gr >= 0.5 {
			for k := -1; k <= 1; k++ {
				ellipse(dst, x+float64(k)*8+sway, y-h*0.8, 2.5, 5, c)
			}
		}
		return true
	}
	// coquelicots, safran : des fleurs sur tiges fines
	for k := -1; k <= 1; k++ {
		tx, ty := x+float64(k)*10+sway, y-h+float64(k*k)*6
		line(dst, x+float64(k)*3, y, tx, ty, 1.5, leaf)
		if gr >= 0.45 {
			s := 3 + 4*math.Min(1, (gr-0.45)/0.55)
			if it == sim.Safran { // un crocus mauve, ses pistils orange
				ellipse(dst, tx, ty, s*0.7, s, c)
				line(dst, tx, ty, tx+2, ty-s, 1.5, rgb(0xf08a1e))
			} else {
				circle(dst, tx, ty, s, c)
				circle(dst, tx, ty, s*0.3, rgb(0x2a1a1a))
			}
		}
	}
	return true
}

// drawTeintMachine : une cuve de cuivre (sa teinture, sa vapeur), la réserve de gomme (des bocaux) ou une
// machine de l'atelier (un établi, des pots, des pinceaux, le produit fini).
func drawTeintMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	if s.IsCasier() { // la réserve de gomme : une étagère de bocaux dorés
		roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(0x8a6a44))
		for r := 0; r < 2; r++ {
			rect(dst, b.X+8, b.Y+70+float64(r)*60, b.W-16, 6, rgb(0x6a4a2a))
			for k := 0; k < 4; k++ {
				if r*4+k < (s.Pile+4)/5 {
					bx := b.X + 26 + float64(k)*(b.W-52)/3
					roundRect(dst, bx-14, b.Y+38+float64(r)*60, 28, 32, 6, rgba(0xf2c25a, 0.9))
					rect(dst, bx-14, b.Y+34+float64(r)*60, 28, 6, rgb(0x8a6a44))
				}
			}
		}
		say(dst, itoa(s.Pile), b.X+b.W-20, b.Y+18, 15, true, 0, rgb(0xfff4d8))
		return
	}
	if s.PlaceID() == "teinturerie" && b.Y < 400 { // une cuve
		col := teintCol[s.Item]
		// le feu dessous
		if s.Working {
			for k := 0; k < 3; k++ {
				fx := cx - 30 + float64(k)*30
				fl := 10 + 6*math.Sin(t*9+float64(k))
				polygon(dst, []V{{X: fx - 10, Y: b.Y + b.H - 8}, {X: fx, Y: b.Y + b.H - 8 - fl}, {X: fx + 10, Y: b.Y + b.H - 8}}, rgb(0xf08a1e))
			}
		}
		rect(dst, b.X+20, b.Y+b.H-14, b.W-40, 12, rgb(0x4a4a4a))
		// la cuve de cuivre
		roundRect(dst, b.X+10, b.Y+40, b.W-20, b.H-60, 26, rgb(0xb8743a))
		roundRect(dst, b.X+18, b.Y+48, 14, b.H-80, 6, rgba(0xf0b080, 0.5))
		ellipse(dst, cx, b.Y+44, (b.W-20)/2, 16, rgb(0x8a5428))
		ellipse(dst, cx, b.Y+46, (b.W-34)/2, 11, rgb(col))
		// la vapeur
		if s.Working {
			for k := 0; k < 3; k++ {
				ph := math.Mod(t*0.8+float64(k)/3, 1)
				circle(dst, cx-20+float64(k)*20+math.Sin(t*2+float64(k))*6, b.Y+30-ph*50, 8+ph*8, rgba(0xffffff, 0.45*(1-ph)))
			}
		}
		// le pigment séché, en tas devant
		if s.Pile > 0 {
			n := min(4, (s.Pile+5)/6)
			for k := 0; k < n; k++ {
				ellipse(dst, b.X+30+float64(k)*36, b.Y+b.H+4, 14, 7, rgb(col))
			}
		}
		return
	}
	// une machine de l'atelier : un établi, des pots de pigment, le produit fini posé dessus
	rect(dst, b.X+20, b.Y+90, 8, b.H-90, rgb(0x6a4a2a))
	rect(dst, b.X+b.W-28, b.Y+90, 8, b.H-90, rgb(0x6a4a2a))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 8, rgb(0xc8a070))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xdcb888))
	for k, in := range s.Inputs {
		if s.Buf[in] <= 0 {
			continue
		}
		fx := b.X + 34 + float64(k)*38
		drawItem(dst, in, fx, b.Y+52, 14)
	}
	if s.Working { // le pinceau qui mélange
		a := t * 4
		line(dst, b.X+b.W-60, b.Y+60, b.X+b.W-60+math.Cos(a)*10, b.Y+30, 3, rgb(0x8a5a2a))
	}
	drawItem(dst, s.Item, cx, b.Y+24, 24)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+b.W-14, b.Y+12, 15, true, 0, rgb(0x2a5a8a))
	}
}

// drawCirier : le cirier de ma ferme (un petit fourneau, une bassine de cire fondue, des pains jaunes).
func drawCirier(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 10, rgba(0x000000, 0.2))
	roundRect(dst, b.X+20, b.Y+60, b.W-40, b.H-60, 10, rgb(0x8a5a3a))
	rect(dst, b.X+50, b.Y+100, b.W-100, 30, rgb(0x3a2a22))
	if s.Working {
		circle(dst, cx, b.Y+118, 8+2*math.Sin(t*8), rgb(0xf08a1e))
	}
	ellipse(dst, cx, b.Y+60, (b.W-30)/2, 16, rgb(0x9a9aa0))
	ellipse(dst, cx, b.Y+60, (b.W-46)/2, 10, rgb(0xf2d06a))
	for k := 0; k < min(5, s.Pile); k++ {
		roundRect(dst, b.X+float64(k)*30, b.Y+b.H-18, 26, 14, 4, rgb(0xf0c84a))
	}
}

// drawBrouBac : le bac à brou de l'huilerie (un baquet de bois plein d'écorces vertes qui noircissent).
func drawBrouBac(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.6, 9, rgba(0x000000, 0.22))
	roundRect(dst, b.X, b.Y+20, b.W, b.H-20, 12, rgb(0x8a5a30))
	rect(dst, b.X-2, b.Y+50, b.W+4, 5, rgb(0x4a4a4a))
	ellipse(dst, cx, b.Y+20, b.W*0.5, 10, rgb(0x5a3a1e))
	f := float64(s.Pile) / float64(max(1, s.PileMax))
	for k := 0; k < int(1+f*6); k++ {
		circle(dst, b.X+20+float64(k%3)*30, b.Y+18-float64(k/3)*6, 9, rgb(0x5a6a2a))
	}
}

// drawItemTeint : les icônes de la teinturerie (faux si ce n'en est pas une).
func drawItemTeint(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Garance || it > sim.CoffretArtiste {
		return false
	}
	switch {
	case it <= sim.Gomme: // une plante : une botte liée
		if it == sim.Gomme { // des larmes de gomme arabique
			for k := 0; k < 4; k++ {
				circle(dst, x-r*0.4+float64(k%2)*r*0.7, y-r*0.3+float64(k/2)*r*0.6, r*0.32, rgb(0xf2c25a))
				circle(dst, x-r*0.48+float64(k%2)*r*0.7, y-r*0.38+float64(k/2)*r*0.6, r*0.1, rgba(0xffffff, 0.6))
			}
			return true
		}
		for k := -2; k <= 2; k++ {
			line(dst, x, y+r*0.8, x+float64(k)*r*0.2, y-r*0.5, r*0.08, rgb(0x4f8a3a))
			circle(dst, x+float64(k)*r*0.2, y-r*0.55, r*0.18, rgb(teintPlantCol[it]))
		}
		rect(dst, x-r*0.2, y+r*0.3, r*0.4, r*0.12, rgb(0xc8a060))
	case it == sim.CireAbeille: // deux pains de cire
		roundRect(dst, x-r*0.8, y-r*0.1, r*0.9, r*0.6, r*0.12, rgb(0xf0c84a))
		roundRect(dst, x-r*0.1, y-r*0.5, r*0.9, r*0.6, r*0.12, rgb(0xe8b83a))
		for k := 0; k < 3; k++ {
			line(dst, x+float64(k)*r*0.25, y-r*0.45, x+float64(k)*r*0.25, y+r*0.05, r*0.04, rgba(0xa07820, 0.5))
		}
	case it == sim.BrouNoix: // des écorces vertes de noix
		for k := 0; k < 3; k++ {
			ellipse(dst, x-r*0.4+float64(k)*r*0.4, y+float64(k%2)*r*0.3-r*0.1, r*0.35, r*0.28, rgb(0x5a6a2a))
			ellipse(dst, x-r*0.45+float64(k)*r*0.4, y+float64(k%2)*r*0.3-r*0.15, r*0.12, r*0.08, rgb(0x3a3a1a))
		}
	case it <= sim.PigOr: // un pigment : un petit tas de poudre dans une coupelle
		ellipse(dst, x, y+r*0.35, r*0.85, r*0.35, rgb(0xe8e0d0))
		ellipse(dst, x, y+r*0.25, r*0.75, r*0.25, rgb(0xc8c0b0))
		polygon(dst, []V{{X: x - r*0.6, Y: y + r*0.25}, {X: x - r*0.1, Y: y - r*0.4}, {X: x + r*0.15, Y: y - r*0.45}, {X: x + r*0.6, Y: y + r*0.25}}, rgb(teintCol[it]))
	case it == sim.PeintRouge || it == sim.PeintBleue || it == sim.PeintJaune || it == sim.PeintVerte: // un pot de peinture
		c := rgb(teintCol[pigOf(it)])
		roundRect(dst, x-r*0.6, y-r*0.35, r*1.2, r*1.1, r*0.1, rgb(0xc8c8d0))
		rect(dst, x-r*0.6, y-r*0.05, r*1.2, r*0.45, c)
		ellipse(dst, x, y-r*0.35, r*0.6, r*0.2, c)
		line(dst, x+r*0.3, y-r*0.5, x+r*0.8, y-r*1.0, r*0.1, rgb(0x8a5a2a)) // (le pinceau)
	case it == sim.PastelRose || it == sim.PastelOrange || it == sim.PastelViolet: // trois bâtons de pastel
		c := teintCol[pigOf(it)]
		for k := -1; k <= 1; k++ {
			roundRect(dst, x+float64(k)*r*0.4-r*0.15, y-r*0.6+float64(k*k)*r*0.15, r*0.3, r*1.2, r*0.1, rgb(c))
			rect(dst, x+float64(k)*r*0.4-r*0.15, y-r*0.1+float64(k*k)*r*0.15, r*0.3, r*0.35, rgb(0xf4f0e8))
		}
	case it == sim.EncreBleue || it == sim.EncreBrune || it == sim.EncreNoire: // une bouteille d'encre, une plume
		c := rgb(teintCol[pigOf(it)])
		roundRect(dst, x-r*0.5, y-r*0.2, r*1.0, r*0.9, r*0.2, rgb(0x2a2a30))
		roundRect(dst, x-r*0.42, y-r*0.05, r*0.84, r*0.6, r*0.15, c)
		rect(dst, x-r*0.2, y-r*0.45, r*0.4, r*0.28, rgb(0x2a2a30))
		polygon(dst, []V{{X: x + r*0.1, Y: y - r*0.3}, {X: x + r*0.9, Y: y - r}, {X: x + r*0.55, Y: y - r*0.35}}, rgb(0xf4f0e8))
	case it == sim.AquaPetite || it == sim.AquaGrande: // une boîte de godets
		n := 3
		cols := []sim.Item{sim.PigRouge, sim.PigBleu, sim.PigJaune}
		if it == sim.AquaGrande {
			n = 6
			cols = []sim.Item{sim.PigRouge, sim.PigBleu, sim.PigJaune, sim.PigOr, sim.PigVert, sim.PigViolet}
		}
		roundRect(dst, x-r*0.9, y-r*0.5, r*1.8, r*1.0, r*0.1, rgb(0x2a2a36))
		for k := 0; k < n; k++ {
			gx := x - r*0.6 + float64(k%3)*r*0.6
			gy := y - r*0.2 + float64(k/3)*r*0.45
			if n == 3 {
				gy = y
			}
			roundRect(dst, gx-r*0.22, gy-r*0.16, r*0.44, r*0.32, r*0.06, rgb(0xf4f4f4))
			ellipse(dst, gx, gy, r*0.17, r*0.11, rgb(teintCol[cols[k]]))
		}
	case it == sim.BoitePeinture: // une mallette ouverte, quatre tubes
		roundRect(dst, x-r*0.9, y-r*0.4, r*1.8, r*1.0, r*0.12, rgb(0x8a5a2a))
		for k, c := range []sim.Item{sim.PigRouge, sim.PigBleu, sim.PigJaune, sim.PigVert} {
			tx := x - r*0.62 + float64(k)*r*0.42
			roundRect(dst, tx-r*0.13, y-r*0.25, r*0.26, r*0.7, r*0.06, rgb(0xe8e8ec))
			rect(dst, tx-r*0.13, y-r*0.05, r*0.26, r*0.25, rgb(teintCol[c]))
		}
		rect(dst, x-r*0.2, y-r*0.6, r*0.4, r*0.2, rgb(0x6a4220))
	case it == sim.BoitePastels: // une boîte plate, des bâtons en éventail
		roundRect(dst, x-r*0.9, y-r*0.3, r*1.8, r*0.8, r*0.1, rgb(0xf0e0c0))
		for k, c := range []sim.Item{sim.PigRose, sim.PigOrange, sim.PigViolet, sim.PigRose, sim.PigOrange} {
			roundRect(dst, x-r*0.75+float64(k)*r*0.32, y-r*0.2, r*0.24, r*0.6, r*0.08, rgb(teintCol[c]))
		}
	default: // le coffret de l'artiste : une boîte en bois verni, une palette, un pinceau
		roundRect(dst, x-r, y-r*0.5, r*2, r*1.2, r*0.12, rgb(0x7a4a22))
		roundRect(dst, x-r*0.9, y-r*0.4, r*1.8, r*1.0, r*0.1, rgb(0xa86a32))
		ellipse(dst, x-r*0.15, y+r*0.1, r*0.6, r*0.38, rgb(0xe8d4a8))
		for k, c := range []sim.Item{sim.PigRouge, sim.PigBleu, sim.PigJaune, sim.PigVert, sim.PigViolet} {
			a := float64(k)*0.9 - 1.8
			circle(dst, x-r*0.15+math.Cos(a)*r*0.38, y+r*0.1+math.Sin(a)*r*0.2, r*0.1, rgb(teintCol[c]))
		}
		line(dst, x+r*0.4, y+r*0.4, x+r*0.95, y-r*0.6, r*0.08, rgb(0x2a2a2a))
		rect(dst, x-r*0.15, y-r*0.62, r*0.3, r*0.14, rgb(0xe8c84a))
	}
	return true
}
