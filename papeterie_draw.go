package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La papeterie (23/12) : la réserve (palettes et tannerie), l'atelier (moulins à feuilles, reliure,
// maroquinerie, imprimerie), la boutique « un peu de tout », et les icônes de ses produits.

// papPaper : la couleur du papier de chaque produit (feuilles, cahiers…).
var papPaper = map[sim.Item]uint32{
	sim.RamettePapier: 0xfaf8f2, sim.FeuillesRouges: 0xe8645a, sim.Bristol: 0xfffdf6, sim.CahierEcriture: 0x4a7ac8,
	sim.FeuillesBleues: 0x6a9ae0, sim.PapierDessin: 0xf4ecd8, sim.FeuillesJaunes: 0xf4d44a, sim.CahierDessin: 0xd84a4a,
	sim.TrousseCuir: 0x8a5a2a, sim.LivreRelie: 0x6a3a1a, sim.JeuGratter: 0xf4c43a, sim.Magazine: 0xe85a8a,
}

// papGround : la réserve, l'atelier, la boutique, la route.
func (g *game) papGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xe8dcc8)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// (28/12, sa demande : « l'entrepôt se remplit mais pas de camions de livraison visibles -> rajouter la route
	// avec les camions de livraison ») la route du nord, au-dessus de la réserve ; un chemin y descend
	ry := sim.PapTop + 40
	rect(dst, tl.X-10, ry, br.X-tl.X+20, 130, rgb(0x6f6f6f))
	for x := math.Floor(tl.X/120) * 120; x < br.X; x += 120 {
		rect(dst, x, ry+62, 60, 6, rgb(0xf2f2f2))
	}
	roundRect(dst, x0+180, ry+120, 160, sim.PapResY-ry-130, 20, rgb(0xb8b8b0))
	defer g.backTruck(dst, p)
	// la réserve : un sol de béton, des marquages jaunes
	cy := sim.PapResY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a8a8a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xd8d8d0))
	for x := x0; x < x1; x += 120 {
		rect(dst, x, cy+290-30, 60, 6, rgba(0xf0c030, 0.7))
	}
	roundRect(dst, x0-150, cy-30, 280, 34, 10, rgb(0x2a4a6a))
	say(dst, "LA RÉSERVE", x0-10, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un parquet clair
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0xa88a6a))
	roundRect(dst, x0-30, 430, x1-x0+60, 480, 26, rgb(0xf4ead8))
	for x := x0 - 20.0; x < x1+20; x += 120 {
		line(dst, x, 432, x, 908, 2, rgba(0xa88a6a, 0.3))
	}
	roundRect(dst, x0-130, 440, 270, 34, 10, rgb(0x2a4a6a))
	say(dst, "L'ATELIER", x0+5, 457, 18, true, 0, rgb(0xfffbe6))
	// la boutique : un plancher, un mur de papier peint à rayures, des guirlandes de fanions
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0x6a7a8a))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xf6f0e4))
	for i, x := 0, 120.0; x < p.W-140; i, x = i+1, x+40 {
		c := []uint32{0xe8645a, 0x4a7ac8, 0xf4d44a, 0x5aa86a}[i%4]
		polygon(dst, []V{{X: x, Y: 1042}, {X: x + 30, Y: 1042}, {X: x + 15, Y: 1064}}, rgba(c, 0.8))
	}
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-170, 1470, 340, 46, 8, rgb(0x2a4a6a))
	say(dst, "LA PAPETERIE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des présentoirs à journaux et des cartes postales le long de la boutique
	for i, x := 0, 90.0; x < p.W-90; i, x = i+1, x+110 {
		if math.Abs(x-gx) < 140 {
			continue
		}
		rect(dst, x-22, 1508, 44, 34, rgb(0x3a3a4a))
		for k := 0; k < 3; k++ {
			c := []uint32{0xfaf8f2, 0xe85a8a, 0xf4c43a, 0x6a9ae0}[(i+k)%4]
			rect(dst, x-18+float64(k)*12, 1512, 10, 14, rgb(c))
		}
	}
}

// drawPapMachine : la tannerie (une cuve) ou une machine de l'atelier.
func drawPapMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	if s.ID == "tannerie" { // une cuve de bois cerclée, le jus brun du tan, une peau qui trempe
		roundRect(dst, b.X+30, b.Y+40, b.W-60, b.H-50, 14, rgb(0x8a5a2a))
		for k := 0; k < 3; k++ {
			rect(dst, b.X+30, b.Y+60+float64(k)*30, b.W-60, 5, rgb(0x5a5a5a))
		}
		ellipse(dst, cx, b.Y+44, (b.W-60)/2, 14, rgb(0x6a3a1a))
		d := 0.0
		if s.Working {
			d = math.Sin(t*2) * 4
		}
		ellipse(dst, cx+d, b.Y+44, 40, 8, rgb(0xc8945a))
		drawItem(dst, sim.Cuir, b.X+46, b.Y+20, 22)
		if s.Pile > 0 {
			say(dst, itoa(s.Pile), b.X+14, b.Y+12, 15, true, 0, rgb(0x3a2a1a))
		}
		return
	}
	// l'établi : un plateau gris-bleu sur pieds
	rect(dst, b.X+20, b.Y+90, 10, b.H-90, rgb(0x3a4a5a))
	rect(dst, b.X+b.W-30, b.Y+90, 10, b.H-90, rgb(0x3a4a5a))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 6, rgb(0x6a8aa8))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0x8aaac8))
	for k, in := range s.Inputs { // ce qui attend sur l'établi
		if s.Buf[in] > 0 {
			drawItem(dst, in, b.X+36+float64(k)*40, b.Y+52, 14)
		}
	}
	mx, my := b.X+b.W-70, b.Y+40
	col := rgb(papPaper[s.Item])
	switch {
	case s.ID == "trousse": // une machine à coudre
		roundRect(dst, mx-36, my+4, 72, 20, 6, rgb(0x2a2a3a))
		rect(dst, mx-30, my-30, 14, 36, rgb(0x2a2a3a))
		rect(dst, mx-30, my-30, 56, 12, rgb(0x2a2a3a))
		d := 0.0
		if s.Working {
			d = math.Abs(math.Sin(t*14)) * 6
		}
		rect(dst, mx+18, my-18+d, 3, 16, rgb(0xc0c0c0))
		roundRect(dst, mx-4, my+2, 34, 14, 4, col)
	case s.ID == "livre" || strings2(s.ID, "cahier"): // une presse de reliure : une vis, des cahiers serrés
		rect(dst, mx-34, my-34, 8, 60, rgb(0x6a4a2a))
		rect(dst, mx+26, my-34, 8, 60, rgb(0x6a4a2a))
		rect(dst, mx-34, my-40, 68, 10, rgb(0x6a4a2a))
		d := 0.0
		if s.Working {
			d = (math.Sin(t*3) + 1) * 4
		}
		rect(dst, mx-3, my-30, 6, 14+d, rgb(0x9a9a9a))
		rect(dst, mx-22, my-16+d, 44, 8, rgb(0x8a6a4a))
		for k := 0; k < 3; k++ {
			rect(dst, mx-20, my-6+float64(k)*9, 40, 7, col)
			rect(dst, mx-20, my-6+float64(k)*9, 40, 2, rgb(0xfaf8f2))
		}
	case s.ID == "jeu_gratter" || s.ID == "magazine": // une imprimerie : des rouleaux, une feuille qui sort
		a := 0.0
		if s.Working {
			a = t * 6
		}
		for k, c := range []uint32{0xe8645a, 0x4a7ac8, 0xf4d44a} {
			x := mx - 26 + float64(k)*26
			circle(dst, x, my-10, 12, rgb(0x4a4a5a))
			circle(dst, x, my-10, 8, rgb(c))
			line(dst, x, my-10, x+math.Cos(a)*8, my-10+math.Sin(a)*8, 2, rgb(0x2a2a3a))
		}
		d := 0.0
		if s.Working {
			d = math.Mod(t*20, 24)
		}
		rect(dst, mx-36, my+8, 60+d, 14, col)
	default: // un moulin à feuilles : un tamis, des feuilles qui sèchent sur un fil
		roundRect(dst, mx-38, my, 76, 26, 6, rgb(0x5a7a9a))
		ellipse(dst, mx, my, 38, 7, rgb(0xf4ecd8))
		line(dst, mx-40, my-34, mx+40, my-34, 2, rgb(0x5a4a3a))
		for k := 0; k < 3; k++ {
			sw := 0.0
			if s.Working {
				sw = math.Sin(t*2+float64(k)) * 2
			}
			rect(dst, mx-34+float64(k)*26+sw, my-32, 20, 22, col)
		}
	}
	drawItem(dst, s.Item, b.X+46, b.Y+24, 22)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+14, b.Y+12, 15, true, 0, rgb(0x2a3a4a))
	}
}

// strings2 : s commence par ce préfixe.
func strings2(s, pre string) bool { return len(s) >= len(pre) && s[:len(pre)] == pre }

// drawItemPap : les icônes de la papeterie (faux si ce n'en est pas une).
func drawItemPap(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.RamettePapier || it > sim.Magazine {
		return false
	}
	col := rgb(papPaper[it])
	switch it {
	case sim.RamettePapier, sim.Bristol, sim.PapierDessin: // une pile de feuilles (la ramette : sous emballage)
		for k := 0; k < 3; k++ {
			roundRect(dst, x-r*0.7+float64(k)*r*0.04, y-r*0.5+float64(k)*r*0.12, r*1.4, r*0.9, r*0.06, rgb(0xd8d4cc))
		}
		roundRect(dst, x-r*0.7, y-r*0.55, r*1.4, r*0.9, r*0.06, col)
		switch it {
		case sim.RamettePapier:
			rect(dst, x-r*0.7, y-r*0.2, r*1.4, r*0.25, rgb(0x4a7ac8))
		case sim.PapierDessin: // le grain, un trait de crayon
			for k := 0; k < 6; k++ {
				circle(dst, x-r*0.5+float64(k)*r*0.2, y-r*0.3+float64(k%3)*r*0.2, r*0.03, rgba(0x8a7a6a, 0.6))
			}
			line(dst, x-r*0.4, y+r*0.1, x+r*0.3, y-r*0.3, r*0.05, rgb(0x5a5a5a))
		default: // le bristol : épais, un liseré
			roundRect(dst, x-r*0.7, y+r*0.25, r*1.4, r*0.12, r*0.04, rgb(0xd8d0c0))
		}
	case sim.FeuillesRouges, sim.FeuillesBleues, sim.FeuillesJaunes: // des feuilles de couleur, en éventail
		for k := -1; k <= 1; k++ {
			polygon(dst, []V{{X: x - r*0.5 + float64(k)*r*0.2, Y: y - r*0.6}, {X: x + r*0.4 + float64(k)*r*0.2, Y: y - r*0.5},
				{X: x + r*0.5 + float64(k)*r*0.2, Y: y + r*0.6}, {X: x - r*0.4 + float64(k)*r*0.2, Y: y + r*0.55}}, shadeC(col, 1-0.1*float64(k+1)))
		}
	case sim.CahierEcriture, sim.CahierDessin: // un cahier : couverture, spirale ou piqûre, étiquette
		roundRect(dst, x-r*0.6, y-r*0.75, r*1.2, r*1.5, r*0.08, col)
		roundRect(dst, x-r*0.35, y-r*0.45, r*0.7, r*0.3, r*0.05, rgb(0xfaf8f2))
		for k := 0; k < 5; k++ {
			circle(dst, x-r*0.6, y-r*0.6+float64(k)*r*0.3, r*0.07, rgb(0x9a9aa0))
		}
	case sim.TrousseCuir: // une trousse : du cuir, une fermeture éclair
		roundRect(dst, x-r*0.85, y-r*0.4, r*1.7, r*0.8, r*0.3, col)
		line(dst, x-r*0.7, y-r*0.25, x+r*0.7, y-r*0.25, r*0.07, rgb(0xc8a040))
		circle(dst, x+r*0.55, y-r*0.25, r*0.1, rgb(0xd8b050))
	case sim.LivreRelie: // un livre relié de cuir, sa dorure
		roundRect(dst, x-r*0.65, y-r*0.75, r*1.3, r*1.5, r*0.08, col)
		rect(dst, x-r*0.65, y-r*0.75, r*0.2, r*1.5, shadeC(col, 0.75))
		rect(dst, x+r*0.55, y-r*0.7, r*0.08, r*1.4, rgb(0xf4ecd8))
		ring(dst, x+r*0.05, y, r*0.28, r*0.05, rgb(0xd8b050))
	case sim.JeuGratter: // un ticket, trois cases grises, une étoile
		roundRect(dst, x-r*0.8, y-r*0.5, r*1.6, r*1.0, r*0.1, col)
		for k := 0; k < 3; k++ {
			roundRect(dst, x-r*0.65+float64(k)*r*0.45, y-r*0.1, r*0.38, r*0.45, r*0.06, rgb(0xb0b0b8))
		}
		circle(dst, x, y-r*0.3, r*0.12, rgb(0xc0392b))
	case sim.Magazine: // un magazine : couverture rose, titre, une photo
		roundRect(dst, x-r*0.6, y-r*0.8, r*1.2, r*1.6, r*0.06, col)
		rect(dst, x-r*0.5, y-r*0.7, r*1.0, r*0.22, rgb(0xfaf8f2))
		roundRect(dst, x-r*0.4, y-r*0.3, r*0.8, r*0.8, r*0.1, rgb(0x6a9ae0))
		circle(dst, x, y, r*0.2, rgb(0xf4d44a))
	}
	return true
}
