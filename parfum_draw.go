package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La parfumerie (19/12) : le jardin des parfums, la rangée des alambics (cuivre, col de cygne, serpentin), l'atelier,
// la boutique (ses testeurs : les clients s'arrêtent pour sentir), et les icônes (fleurs, essences, flacons, savons,
// bougies, coffret).

// parfPlantCol : la fleur, telle qu'on la voit pousser.
var parfPlantCol = map[sim.Item]uint32{
	sim.Violette: 0x7a4ab8, sim.Mimosa: 0xf4d42a, sim.FleurOranger: 0xfaf6ea, sim.Tubereuse: 0xf4ecf0, sim.Ylang: 0xe8d84a,
	sim.Patchouli: 0x4a7a3a, sim.Vetiver: 0x8aa04a,
}

// parfCol : la couleur d'une essence (et des flacons qu'on en fait).
var parfCol = map[sim.Item]uint32{
	sim.EssViolette: 0x9a6ad0, sim.EssMimosa: 0xf2d02a, sim.Neroli: 0xf8e8b0, sim.EssTubereuse: 0xf0d8e4, sim.EssYlang: 0xe8c83a,
	sim.EssPatchouli: 0x7a5a2a, sim.EssVetiver: 0x6a7a3a, sim.EssRose: 0xe8648a, sim.EssJasmin: 0xf4f0d0, sim.EssIris: 0x8a8ad8,
	sim.EssLys: 0xf4e0e8, sim.ExtVanille: 0x6a3a1a,
	sim.EdtViolette: 0xb48ae0, sim.EdtMimosa: 0xf6dc5a, sim.EdtLavande: 0xa08ad8, sim.EdtRose: 0xf090b0, sim.EdtOranger: 0xf8f0c8,
	sim.EdtJasmin: 0xf8f4dc, sim.EauRose: 0xf8c8d8, sim.EauOranger: 0xfaf4e0,
	sim.ParfClairbourg: 0xd84a7a, sim.ParfSoir: 0xe8a0c0, sim.ParfOriental: 0xb8641e, sim.ParfBoise: 0x6a5a2a,
	sim.SavonRose: 0xf4a8c0, sim.SavonLavande: 0xb8a8e8, sim.SavonOranger: 0xf8e8b8, sim.BougieVanille: 0xf4e4c0, sim.BougieMimosa: 0xf8e47a,
}

func init() {
	for it, c := range parfPlantCol {
		cropCol[it] = c
	}
}

// parfGround : le jardin, la rangée des alambics, l'atelier, la boutique, la route.
func (g *game) parfGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xece0c8)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// le jardin : de l'herbe tendre, une bordure de lavande
	roundRect(dst, x0-40, -700, x1-x0+80, 690, 34, rgb(0x8cb86a))
	roundRect(dst, x0-30, -690, x1-x0+60, 670, 30, rgba(0xb0d090, 0.9))
	for x := x0 - 10; x < x1+10; x += 46 {
		ellipse(dst, x, -32, 16, 8, rgba(0x9a7ad0, 0.55))
	}
	roundRect(dst, x0-150, -690, 290, 34, 10, rgb(0x7a4a8a))
	say(dst, "LE JARDIN DES PARFUMS", x0-5, -673, 16, true, 0, rgb(0xfffbe6))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	// les alambics : un carrelage blanc et rose
	cy := sim.ParfAlamY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x9a8a8a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xf4ecec))
	for x := x0 - 20; x < x1+20; x += 60 {
		for y := cy - 20; y < cy+280; y += 60 {
			if int((x+y)/60)%2 == 0 {
				rect(dst, x+2, y+2, 56, 56, rgba(0xf0d0dc, 0.6))
			}
		}
	}
	roundRect(dst, x0-150, cy-30, 300, 34, 10, rgb(0xa8642a))
	say(dst, "LES ALAMBICS", x0, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un parquet blond
	roundRect(dst, x0-40, 462, x1-x0+80, 458, 30, rgb(0xb89068))
	roundRect(dst, x0-30, 472, x1-x0+60, 438, 26, rgb(0xf6ead6))
	for x := x0 - 20.0; x < x1+20; x += 120 {
		line(dst, x, 474, x, 908, 2, rgba(0xb89068, 0.35))
	}
	roundRect(dst, x0-130, 480, 270, 34, 10, rgb(0x7a4a8a))
	say(dst, "L'ATELIER", x0+5, 497, 18, true, 0, rgb(0xfffbe6))
	g.drawTapis(dst, p, 0x7a4a8a)
	// la boutique : un marbre clair, une frise rose et dorée
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0xa88aa0))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xfaf4f4))
	for i, x := 0, 120.0; x < p.W-140; i, x = i+1, x+60 {
		c := uint32(0xf0b8cc)
		if i%2 == 1 {
			c = 0xe8c87a
		}
		rect(dst, x, 1040, 60, 12, rgba(c, 0.7))
		rect(dst, x, 1438, 60, 12, rgba(c, 0.7))
	}
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-170, 1470, 340, 46, 8, rgb(0x7a4a8a))
	say(dst, "LA PARFUMERIE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des rosiers en pot le long de la boutique
	for i, x := 0, 80.0; x < p.W-80; i, x = i+1, x+70 {
		if math.Abs(x-gx) < 120 {
			continue
		}
		rect(dst, x-11, 1522, 22, 20, rgb(0xc8784a))
		circle(dst, x, 1514, 13, rgb(0x5a8a3a))
		c := []uint32{0xe8648a, 0xf4d42a, 0x9a6ad0}[i%3]
		circle(dst, x-5, 1510, 4, rgb(c))
		circle(dst, x+5, 1516, 4, rgb(c))
	}
}

// drawParfPlant : les fleurs du jardin des parfums (faux si ce n'en est pas une).
func drawParfPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it < sim.Violette || it > sim.Vetiver {
		return false
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	leaf := rgb(0x4f8a3a)
	h := 10 + 34*gr
	sway := 0.0
	if gr >= 1 {
		sway = math.Sin(t*2+x*0.01) * 2
	}
	c := rgb(parfPlantCol[it])
	switch it {
	case sim.Mimosa, sim.FleurOranger, sim.Ylang: // un petit arbre (ses pompons, ses fleurs blanches, ses fleurs jaunes)
		line(dst, x, y, x+sway, y-h, 4, rgb(0x7a5a3a))
		ellipse(dst, x+sway, y-h, 10+12*gr, 8+10*gr, rgb(0x4a8a3a))
		if gr >= 0.55 {
			for k := 0; k < 6; k++ {
				a := float64(k) * 1.05
				circle(dst, x+sway+math.Cos(a)*(6+8*gr), y-h+math.Sin(a)*(4+6*gr), 3, c)
			}
		}
		if it == sim.FleurOranger && gr >= 0.8 {
			circle(dst, x+sway+4, y-h+6, 4, rgb(0xf08a1e)) // (une orange)
		}
		return true
	case sim.Patchouli, sim.Vetiver: // un buisson de feuilles ; le vétiver : de hautes herbes
		if it == sim.Vetiver {
			for k := -2; k <= 2; k++ {
				line(dst, x+float64(k)*3, y, x+float64(k)*7+sway, y-h*1.1, 2, c)
			}
			return true
		}
		for k := -1; k <= 1; k++ {
			ellipse(dst, x+float64(k)*9+sway*0.5, y-h*0.45-float64(k*k)*4, 7+4*gr, 5+4*gr, c)
		}
		return true
	case sim.Tubereuse: // une hampe de fleurs blanches
		line(dst, x, y, x+sway, y-h*1.1, 2, leaf)
		ellipse(dst, x-6, y-4, 8, 3, leaf)
		if gr >= 0.5 {
			for j := 0; j < 4; j++ {
				circle(dst, x+sway+float64(j%2)*5-2, y-h*1.1+float64(j)*6, 3, c)
			}
		}
		return true
	}
	// les violettes : des touffes basses de petites fleurs mauves
	for k := -1; k <= 1; k++ {
		ellipse(dst, x+float64(k)*8, y-4, 6, 4, leaf)
		if gr >= 0.45 {
			circle(dst, x+float64(k)*9+sway, y-h*0.4-float64(k*k)*3, 3+2*gr, c)
			circle(dst, x+float64(k)*9+sway, y-h*0.4-float64(k*k)*3, 1.2, rgb(0xf4d42a))
		}
	}
	return true
}

// drawParfMachine : un alambic de cuivre (sa chaudière, son col de cygne, son serpentin, son essencier), la cuve de
// vanille, ou une machine de l'atelier (une table de parfumeur, des flacons, l'orgue à parfums).
func drawParfMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	if b.Y < 400 { // un alambic (ou la cuve de vanille)
		col := rgb(parfCol[s.Item])
		if s.Working {
			for k := 0; k < 3; k++ {
				fx := cx - 60 + float64(k)*24
				fl := 10 + 6*math.Sin(t*9+float64(k))
				polygon(dst, []V{{X: fx - 9, Y: b.Y + b.H - 8}, {X: fx, Y: b.Y + b.H - 8 - fl}, {X: fx + 9, Y: b.Y + b.H - 8}}, rgb(0xf08a1e))
			}
		}
		rect(dst, b.X+14, b.Y+b.H-14, 110, 12, rgb(0x4a4a4a))
		if s.ID == "cuve_vanille" { // une cuve de verre : les gousses qui infusent
			roundRect(dst, b.X+20, b.Y+40, b.W-40, b.H-60, 20, rgba(0xe8f0f4, 0.9))
			rect(dst, b.X+24, b.Y+70, b.W-48, b.H-94, rgba(0xa8743a, 0.8))
			for k := 0; k < 5; k++ {
				line(dst, b.X+40+float64(k)*26, b.Y+80, b.X+48+float64(k)*26, b.Y+b.H-30, 4, rgb(0x3a2210))
			}
			ellipse(dst, cx, b.Y+42, (b.W-40)/2, 10, rgb(0xb8c0c8))
		} else {
			// la chaudière de cuivre, à gauche
			roundRect(dst, b.X+10, b.Y+50, 120, b.H-70, 40, rgb(0xb8743a))
			roundRect(dst, b.X+20, b.Y+62, 14, b.H-100, 6, rgba(0xf0b080, 0.5))
			// le chapiteau et le col de cygne
			ellipse(dst, b.X+70, b.Y+50, 36, 22, rgb(0xc8844a))
			line(dst, b.X+70, b.Y+30, b.X+110, b.Y+22, 7, rgb(0xb8743a))
			line(dst, b.X+110, b.Y+22, b.X+150, b.Y+50, 6, rgb(0xb8743a))
			// le serpentin dans son seau d'eau, à droite
			roundRect(dst, b.X+136, b.Y+50, 54, 80, 8, rgb(0x8a9aa8))
			for k := 0; k < 4; k++ {
				ellipse(dst, b.X+163, b.Y+64+float64(k)*16, 18, 5, rgb(0xc8844a))
			}
			// l'essencier : une goutte d'essence qui tombe
			if s.Working {
				ph := math.Mod(t*1.5, 1)
				circle(dst, b.X+176, b.Y+132+ph*14, 3, col)
			}
		}
		// la vapeur
		if s.Working {
			for k := 0; k < 2; k++ {
				ph := math.Mod(t*0.8+float64(k)/2, 1)
				circle(dst, b.X+60+float64(k)*20+math.Sin(t*2+float64(k))*5, b.Y+20-ph*40, 7+ph*7, rgba(0xffffff, 0.45*(1-ph)))
			}
		}
		// les flacons d'essence (et, devant, les bonbonnes d'eau florale)
		for k := 0; k < min(4, (s.Pile+5)/6); k++ {
			fx := b.X + 20 + float64(k)*22
			roundRect(dst, fx, b.Y+b.H-4, 16, 20, 5, col)
			rect(dst, fx+5, b.Y+b.H-9, 6, 6, rgb(0x6a4a2a))
		}
		if s.Two && s.Pile2 > 0 {
			ec := rgb(parfCol[s.Item2])
			for k := 0; k < min(3, (s.Pile2+7)/8); k++ {
				fx := b.X + b.W - 30 - float64(k)*28
				roundRect(dst, fx, b.Y+b.H-10, 24, 26, 9, rgba(0xe8f0f4, 0.95))
				roundRect(dst, fx+3, b.Y+b.H, 18, 14, 6, ec)
			}
		}
		return
	}
	// une machine de l'atelier : la table du parfumeur, ses flacons, le produit fini
	rect(dst, b.X+20, b.Y+90, 8, b.H-90, rgb(0x7a5034))
	rect(dst, b.X+b.W-28, b.Y+90, 8, b.H-90, rgb(0x7a5034))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 8, rgb(0xd8b088))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xecc8a0))
	for k, in := range s.Inputs {
		if s.Buf[in] <= 0 {
			continue
		}
		fx := b.X + 34 + float64(k)*38
		drawItem(dst, in, fx, b.Y+52, 14)
	}
	if s.Working { // une mouillette qu'on agite
		a := math.Sin(t * 5)
		line(dst, b.X+b.W-60, b.Y+60, b.X+b.W-60+a*8, b.Y+30, 2, rgb(0xfaf6ea))
	}
	drawItem(dst, s.Item, cx, b.Y+24, 24)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+b.W-14, b.Y+12, 15, true, 0, rgb(0x7a4a8a))
	}
}

// drawParfTesters : les testeurs sur les vitrines ; un client arrêté devant une vitrine sent le parfum (un petit
// nuage rose), sans que cela change ce qu'il achète.
func (g *game) drawParfTesters(dst *ebiten.Image, p *sim.Place) {
	if p.ID != "parfumerie" {
		return
	}
	for _, s := range p.Stations {
		if s.Kind != sim.Shelf || !s.Built {
			continue
		}
		x, y := s.Body.X+s.Body.W-26, s.Body.Y-6
		roundRect(dst, x-7, y-14, 14, 18, 4, rgba(parfCol[s.Item], 0.95))
		rect(dst, x-3, y-20, 6, 6, rgb(0xc8a04a))
		for _, c := range p.Customers {
			if c.Moving || math.Abs(c.Pos.X-s.Spot.X) > 130 || math.Abs(c.Pos.Y-s.Spot.Y) > 90 {
				continue
			}
			for k := 0; k < 3; k++ {
				ph := math.Mod(g.t*0.7+float64(k)/3, 1)
				circle(dst, c.Pos.X+math.Sin(g.t*2+float64(k)*2)*8, c.Pos.Y-70-ph*30, 5+ph*6, rgba(0xf4b8d0, 0.5*(1-ph)))
			}
		}
	}
}

// drawItemParf : les icônes de la parfumerie (faux si ce n'en est pas une).
func drawItemParf(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Violette || it > sim.CoffretParfum {
		return false
	}
	switch {
	case it <= sim.Vetiver: // une botte de fleurs (ou de feuilles, de racines)
		for k := -2; k <= 2; k++ {
			line(dst, x, y+r*0.8, x+float64(k)*r*0.2, y-r*0.5, r*0.08, rgb(0x4f8a3a))
			circle(dst, x+float64(k)*r*0.2, y-r*0.55, r*0.2, rgb(parfPlantCol[it]))
		}
		rect(dst, x-r*0.2, y+r*0.3, r*0.4, r*0.12, rgb(0xc8a060))
	case it <= sim.ExtVanille: // une fiole d'essence, bouchée de liège
		c := rgb(parfCol[it])
		ellipse(dst, x, y+r*0.3, r*0.55, r*0.5, rgba(0xe8f0f4, 0.95))
		ellipse(dst, x, y+r*0.4, r*0.45, r*0.35, c)
		rect(dst, x-r*0.15, y-r*0.6, r*0.3, r*0.5, rgba(0xe8f0f4, 0.95))
		rect(dst, x-r*0.18, y-r*0.8, r*0.36, r*0.22, rgb(0xb88a5a))
	case it == sim.EauRose || it == sim.EauOranger: // une bouteille d'eau florale, son étiquette
		roundRect(dst, x-r*0.45, y-r*0.4, r*0.9, r*1.2, r*0.25, rgba(0xeef4f8, 0.95))
		roundRect(dst, x-r*0.38, y-r*0.1, r*0.76, r*0.8, r*0.2, rgb(parfCol[it]))
		rect(dst, x-r*0.15, y-r*0.75, r*0.3, r*0.38, rgba(0xeef4f8, 0.95))
		rect(dst, x-r*0.3, y+r*0.05, r*0.6, r*0.3, rgb(0xffffff))
		c := uint32(0xe8648a)
		if it == sim.EauOranger {
			c = 0xf08a1e
		}
		circle(dst, x, y+r*0.2, r*0.1, rgb(c))
	case it == sim.SavonLavande || it == sim.SavonRose || it == sim.SavonOranger: // un pain de savon
		roundRect(dst, x-r*0.8, y-r*0.35, r*1.6, r*0.8, r*0.3, rgb(parfCol[it]))
		roundRect(dst, x-r*0.6, y-r*0.2, r*1.2, r*0.45, r*0.2, rgba(0xffffff, 0.35))
		circle(dst, x+r*0.65, y-r*0.5, r*0.15, rgba(0xffffff, 0.8)) // (une bulle)
	case it == sim.BougieVanille || it == sim.BougieMimosa: // une bougie dans son pot de verre
		roundRect(dst, x-r*0.6, y-r*0.3, r*1.2, r*1.0, r*0.15, rgba(0xe8f0f4, 0.9))
		rect(dst, x-r*0.5, y-r*0.1, r*1.0, r*0.75, rgb(parfCol[it]))
		line(dst, x, y-r*0.1, x, y-r*0.35, r*0.06, rgb(0x2a2a2a))
		ellipse(dst, x, y-r*0.55, r*0.12, r*0.22, rgb(0xf8b02a))
	case it == sim.CoffretParfum: // un écrin violet : un flacon, un savon, une bougie
		roundRect(dst, x-r, y-r*0.55, r*2, r*1.25, r*0.15, rgb(0x5a2a6a))
		roundRect(dst, x-r*0.9, y-r*0.45, r*1.8, r*1.05, r*0.12, rgb(0xf4e8f0))
		roundRect(dst, x-r*0.75, y-r*0.3, r*0.5, r*0.7, r*0.12, rgb(parfCol[sim.ParfClairbourg]))
		roundRect(dst, x-r*0.15, y, r*0.55, r*0.35, r*0.12, rgb(parfCol[sim.SavonRose]))
		rect(dst, x+r*0.5, y-r*0.15, r*0.35, r*0.5, rgb(parfCol[sim.BougieVanille]))
		rect(dst, x-r*0.2, y-r*0.65, r*0.4, r*0.16, rgb(0xe8c84a))
	default: // un flacon : l'eau de toilette (haut et droit), le parfum (rond, un bouchon doré)
		c := rgb(parfCol[it])
		if it >= sim.ParfClairbourg && it <= sim.ParfBoise {
			ellipse(dst, x, y+r*0.25, r*0.65, r*0.6, rgba(0xeef4f8, 0.95))
			ellipse(dst, x, y+r*0.3, r*0.55, r*0.48, c)
			rect(dst, x-r*0.12, y-r*0.45, r*0.24, r*0.2, rgba(0xeef4f8, 0.95))
			roundRect(dst, x-r*0.3, y-r*0.85, r*0.6, r*0.42, r*0.15, rgb(0xe8c84a))
		} else {
			roundRect(dst, x-r*0.4, y-r*0.4, r*0.8, r*1.2, r*0.1, rgba(0xeef4f8, 0.95))
			roundRect(dst, x-r*0.32, y-r*0.2, r*0.64, r*0.9, r*0.08, c)
			rect(dst, x-r*0.12, y-r*0.65, r*0.24, r*0.25, rgb(0xd0d0d8))
			rect(dst, x-r*0.24, y-r*0.9, r*0.48, r*0.27, rgb(0x2a2a36))
		}
	}
	return true
}
