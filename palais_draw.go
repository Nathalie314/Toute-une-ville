package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le Palais des Douceurs : des couleurs légères et pastel (demande). Chaque espace a son sol :
// rose (confitures), lilas (bonbons), crème (chocolats), vert d'eau (pâtes de fruits) ; le magasin,
// sous les ateliers, en damier blanc et pastel.

var palaisFloor = map[string][2]uint32{
	"confitures": {0xfff1f5, 0xfbd9e5},
	"bonbons":    {0xf6f0ff, 0xe5d9fb},
	"chocolats":  {0xfff8ee, 0xf1e0c8},
	"pates":      {0xefFbf6, 0xd2f0e2},
	"chewinggum": {0xeef8fc, 0xd0ecf6},
}

// palaisZoneCol : la couleur vive d'un espace (titres, bandeaux).
var palaisZoneCol = map[string]uint32{"confitures": 0xe76f9a, "bonbons": 0x9b7be0, "chocolats": 0xa0704a, "pates": 0x3fae86, "chewinggum": 0x3aa6d0}

func (g *game) palaisGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	L := p.Lift
	rect(dst, tl.X-10, 10-L, br.X-tl.X+20, 100, rgb(0x6b6f74)) // la route des camions, derrière
	road(dst, tl, br, sim.RoadY)
	x0, x1 := sim.PalaisBX0, sim.PalaisBX1
	wy, fy := sim.PalaisWallY, sim.PalaisFloorY1
	slab(dst, x0-16, 130-L, x1-x0+16, fy+16-130+L, 6, 16, 0xc9a7b8)
	rect(dst, x0, 146-L, x1-x0, 270, rgb(0xe9dfe6)) // les entrepôts
	tile := func(x0, x1, y0, y1 float64, a, b uint32) {
		rect(dst, x0, y0, x1-x0, y1-y0, rgb(a))
		for x := x0; x < x1; x += 70 {
			for y := y0; y < y1; y += 70 {
				if int(math.Floor(x/70)+math.Floor(y/70))%2 == 0 {
					rect(dst, x, y, math.Min(70, x1-x), math.Min(70, y1-y), rgb(b))
				}
			}
		}
	}
	zones := sim.TeamZones("palais")
	for i, z := range zones {
		c := palaisFloor[z.ID]
		zx0, zx1 := z.X0, z.X1
		if i == 0 {
			zx0 = x0
		}
		if i == len(zones)-1 {
			zx1 = x1
		}
		col := palaisZoneCol[z.ID]
		rect(dst, zx0, 146-L, zx1-zx0, 270, rgba(c[1], 0.45)) // son coin d'entrepôt
		// les ateliers : un sol uni de sa couleur
		rect(dst, zx0, 430-L, zx1-zx0, wy-(430-L), rgb(c[0]))
		for y := 430 - L; y < wy; y += 80 {
			line(dst, zx0, y, zx1, y, 1.5, rgba(c[1], 0.8))
		}
		// le magasin : un damier pastel
		tile(zx0, zx1, wy+14, fy, 0xffffff, c[0])
		rect(dst, zx0, 430-L, zx1-zx0, 10, rgba(col, 0.55))
		say(dst, z.Name, (zx0+zx1)/2, 160-L, 22, true, 0, rgba(col, 0.8))
		palaisBunting(dst, zx0+30, (zx0+zx1)/2-170, wy+18) // (des fanions, de part et d'autre du panneau)
		palaisBunting(dst, (zx0+zx1)/2+170, zx1-30, wy+18)
		// panneau suspendu au-dessus des vitrines
		roundRect(dst, (zx0+zx1)/2-150, wy+22, 300, 40, 10, rgb(col))
		sayFit(dst, z.Name, (zx0+zx1)/2, wy+42, 20, true, 0, 288, rgb(0xffffff))
		if i > 0 { // la séparation entre deux espaces (un ruban pastel)
			rect(dst, zx0-5, 430-L, 10, wy-(430-L), rgba(0xf49ac1, 0.5))
		}
	}
	// le mur des entrepôts (une ouverture par espace)
	wall := rgb(0xb894a6)
	rect(dst, x0, 416-L, x1-x0, 14, wall)
	for _, z := range zones {
		c := (z.X0 + z.X1) / 2
		rect(dst, c-120, 414-L, 240, 18, rgb(0xe9dfe6))
	}
	// la cloison des ateliers : une vitre, avec des portes « Personnel » pour les confiseurs
	rect(dst, x0, wy, x1-x0, 14, rgb(0xd9b8c8))
	rect(dst, x0, wy+3, x1-x0, 4, rgba(0xffffff, 0.6))
	for _, z := range zones {
		for _, f := range []float64{0.22, 0.78} {
			c := z.X0 + (z.X1-z.X0)*f
			rect(dst, c-60, wy-2, 120, 18, rgb(palaisFloor[z.ID][0]))
			roundRect(dst, c-46, wy-26, 92, 20, 5, rgba(0x6a4a5a, 0.75))
			say(dst, "Personnel", c, wy-16, 13, true, 0, rgb(0xffffff))
		}
	}
	// murs : le bas, la gauche, la droite (ouverte sur le sas)
	rect(dst, x0-16, 130-L, 16, fy+16-130+L, wall)
	rect(dst, x1-16, 130-L, 16, 1500-(130-L), wall)
	rect(dst, x1-16, 1500, 16, fy-1500, rgba(0x9fd3ff, 0.9))
	rect(dst, x0-16, fy, x1-x0+16, 16, wall)
	// --- la colonne des caddies et le sas d'entrée
	cx := sim.PalaisCartX
	rect(dst, cx, 130-L, 300, fy+16-130+L, rgb(0xeadfe6))
	roundRect(dst, cx+10, 1050, 280, 300, 12, rgba(0xf49ac1, 0.2))
	drawPalaisCarts(dst, p)
	rect(dst, cx, 1470, 300, 230, rgb(0xfde8f1))
	rect(dst, cx, 1470, 300, 8, wall)
	rect(dst, cx+292, 1470, 8, 230, rgba(0x9fd3ff, 0.9))
	roundRect(dst, cx+20, 1640, 260, 40, 8, rgb(0xf49ac1))
	sayFit(dst, "PALAIS DES DOUCEURS", cx+150, 1660, 18, true, 0, 250, rgb(0xffffff))
	say(dst, "ENTRÉE • SORTIE", cx+150, 1505, 17, true, 0, rgba(0x6a4a5a, 0.8))
	// passage piéton : du sas à la zone du joueur, sous la route
	gx := sim.PalaisGateX()
	rect(dst, gx-90, 1700, 180, sim.RoadY-1700, rgb(0xb0b0a8))
	rect(dst, gx-76, sim.RoadY+4, 152, 142, rgb(0x6b6f74))
	for y := sim.RoadY + 12.0; y < sim.RoadY+140; y += 26 {
		rect(dst, gx-70, y, 140, 14, rgb(0xf2f2e6))
	}
	rect(dst, gx-90, sim.RoadY+150, 180, 60, rgb(0xb0b0a8))
	// --- le parking : route d'accès (à gauche), allées vers la droite, route de sortie (à droite)
	ax, ex, px := sim.PalaisAccessX, sim.PalaisExitX, sim.PalaisParkX
	a0 := sim.PalaisAisles[0]
	rect(dst, ax-70, a0-42, 140, sim.RoadY-a0+42, rgb(0x5f6368))
	rect(dst, ex-80, a0-42, 160, sim.RoadY-a0+42, rgb(0x5f6368))
	arrow := func(x, y, dir float64) {
		polygon(dst, []V{{X: x, Y: y + 26*dir}, {X: x - 16, Y: y + 4*dir}, {X: x + 16, Y: y + 4*dir}}, rgba(0xf2f2e6, 0.85))
		rect(dst, x-5, y-22+math.Max(0, dir)*18, 10, 28, rgba(0xf2f2e6, 0.85))
	}
	for y := a0 + 160; y < sim.RoadY-60; y += 360 {
		arrow(ax, y, -1)
		arrow(ex, y, 1)
	}
	roundRect(dst, ax-62, sim.RoadY-50, 124, 30, 8, rgb(0x2fa86b))
	say(dst, "ENTRÉE", ax, sim.RoadY-35, 16, true, 0, rgb(0xffffff))
	roundRect(dst, ex-62, sim.RoadY-50, 124, 30, 8, rgb(0xd9534f))
	say(dst, "SORTIE", ex, sim.RoadY-35, 16, true, 0, rgb(0xffffff))
	pw := float64(len(p.Parks)/(2*len(sim.PalaisAisles)))*85 + 40
	last := sim.PalaisAisles[len(sim.PalaisAisles)-1]
	roundRect(dst, px-12, a0-172, pw+24, last-a0+344, 18, rgb(0x9a9a92))
	roundRect(dst, px, a0-160, pw, last-a0+320, 12, rgb(0x5f6368))
	n := p.ParksBought()
	used := 0
	for i, s := range p.Parks {
		if s.Used() {
			used++
		}
		top := s.Pos.Y - 50
		if s.Pos.Y < s.Aisle {
			top = s.Pos.Y - 55
		}
		if i < n {
			line(dst, s.Pos.X-42, top, s.Pos.X-42, top+105, 3, rgba(0xffffff, 0.8))
			line(dst, s.Pos.X+42, top, s.Pos.X+42, top+105, 3, rgba(0xffffff, 0.8))
		} else {
			rect(dst, s.Pos.X-40, top, 80, 105, rgba(0x3b3f45, 0.55)) // pas encore achetée
		}
	}
	for _, a := range sim.PalaisAisles {
		for x := px + 30; x < px+pw-30; x += 120 {
			rect(dst, x, a-3, 50, 6, rgba(0xffe066, 0.5))
		}
		rect(dst, ax+60, a-42, px-ax-50, 84, rgb(0x5f6368))
		rect(dst, px+pw-20, a-42, ex-80-(px+pw)+40, 84, rgb(0x5f6368))
		for x := px + 150; x < px+pw-60; x += 420 {
			polygon(dst, []V{{X: x + 26, Y: a}, {X: x + 4, Y: a - 15}, {X: x + 4, Y: a + 15}}, rgba(0xf2f2e6, 0.8))
			rect(dst, x-22, a-5, 28, 10, rgba(0xf2f2e6, 0.8))
		}
	}
	say(dst, "P  "+itoa(used)+" / "+itoa(n), px+pw/2, a0-195, 22, true, 0, rgb(0x2b4a66))
	g.backTruck(dst, p)
}

// drawPalaisCarts : les caddies rangés dans leur colonne, emboîtés par rangées de 12.
func drawPalaisCarts(dst *ebiten.Image, p *sim.Place) {
	s, ok := p.CartSpot()
	if !ok {
		return
	}
	x0 := sim.PalaisCartX + 24
	n := p.CartsFree()
	for i := n - 1; i >= 0; i-- {
		row, col := i/12, i%12
		x := x0 + 24 + float64(col)*19
		y := 1080 + float64(row)*27
		polygon(dst, []V{{X: x - 14, Y: y - 14}, {X: x + 14, Y: y - 14}, {X: x + 11, Y: y + 2}, {X: x - 10, Y: y + 2}}, rgb(0xb8c2cc))
		roundStroke(dst, x-14, y-14, 28, 16, 2, 1.5, rgb(0x6c7a89))
		line(dst, x-14, y-14, x-19, y-17, 2.5, rgb(0xf49ac1))
		circle(dst, x-8, y+7, 2.5, rgb(0x2b2b2b))
		circle(dst, x+9, y+7, 2.5, rgb(0x2b2b2b))
	}
	say(dst, "Caddies pris : "+itoa(p.CartsTotal()-n)+" / "+itoa(p.CartsTotal()), sim.PalaisCartX+150, s.Y+30, 18, true, 0, rgb(0x9a3a6a))
}

// la couleur de chaque douceur (le fruit, le sucre, le chocolat…)
var palaisItemCol = map[sim.Item]uint32{
	sim.Pectine: 0xf2ecc8, sim.MarmCitron: 0xf5d63d, sim.MarmOrange: 0xf39a2b,
	sim.ConfFraise: 0xd8283c, sim.ConfPomme: 0xe8b04a, sim.ConfPoire: 0xd9c25a, sim.ConfBanane: 0xf0d86a, sim.ConfLait: 0xb9773a,
	sim.ConfAbricot: 0xf0942a, sim.ConfFigue: 0x7a2f5a, sim.ConfMangue: 0xf7a830, sim.ConfCerise: 0x9a1530, sim.ConfAnanas: 0xf2cc3a, sim.ConfCoco: 0xf4efe4, sim.ConfMure: 0x4a1a4a,
	sim.SucreOrge: 0xff6fa8, sim.CaramelMou: 0xd9963a, sim.CaramelSale: 0xc4782a, sim.OeufSucre: 0xbfe3ff, sim.BonbonFraise: 0xff4d6d,
	sim.SucetteCerise: 0xc8102e, sim.BonbonMiel: 0xf2b417, sim.PommeAmour: 0xd81b2b, sim.BarbePapa: 0xffb6dc, sim.Nougat: 0xf6f0e0, sim.Pralines: 0xd77a8f,
	sim.PereNoel: 0x6b3a22, sim.OeufPaques: 0x7a4428, sim.RocherCoco: 0x5a3220, sim.BouchPoire: 0x5a3220, sim.BouchWhisky: 0x5a3220,
	sim.BouchRhum: 0x5a3220, sim.BouchVodka: 0x5a3220, sim.TabNoir: 0x4a2a18, sim.TabLait: 0x8a5a35, sim.TabMangue: 0x6b3a22,
	sim.TabOrange: 0x6b3a22, sim.TabSel: 0x4a2a18, sim.TabNoisette: 0x7a4a2a, sim.PateTartiner: 0x6b3a22, sim.Orangettes: 0xf39a2b,
	sim.Truffes: 0x5a3220, sim.Mendiants: 0x5a3220,
	sim.PFFraise: 0xe0304a, sim.PFPomme: 0x9ccf4a, sim.PFPoire: 0xd9cf5a, sim.PFCerise: 0xa8183a, sim.PFAbricot: 0xf2962e, sim.PFFigue: 0x8a3a6a,
	sim.PFAnanas: 0xf5d03a, sim.PFBanane: 0xf3e070, sim.PFCoco: 0xf2ede0, sim.PFMangue: 0xf7a12a, sim.PFCitron: 0xf3e23a, sim.PFOrange: 0xf58a1f,
}

// la touche de couleur d'une tablette ou d'une bouchée (le parfum)
var palaisTouch = map[sim.Item]uint32{sim.TabMangue: 0xf7a830, sim.TabOrange: 0xf39a2b, sim.TabSel: 0xffffff, sim.TabNoisette: 0xc9934a,
	sim.BouchPoire: 0xd9c25a, sim.BouchWhisky: 0xc98a2a, sim.BouchRhum: 0x8a3a1a, sim.BouchVodka: 0xdfeaf2, sim.RocherCoco: 0xffffff, sim.Mendiants: 0xc9934a}

// drawItemPalais : les produits du Palais des Douceurs.
func drawItemPalais(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	col, ok := palaisItemCol[it]
	if !ok {
		return false
	}
	switch {
	case it >= sim.PFFraise && it <= sim.PFOrange: // (dessinées plus bas)
	case it == sim.Pectine: // une poudre dans un bocal
		roundRect(dst, x-r*0.55, y-r*0.6, r*1.1, r*1.3, r*0.2, rgba(0xffffff, 0.8))
		rect(dst, x-r*0.5, y-r*0.05, r, r*0.6, rgb(col))
		rect(dst, x-r*0.6, y-r*0.75, r*1.2, r*0.2, rgb(0x9ccf4a))
	case it >= sim.MarmCitron && it <= sim.ConfLait || it == sim.ConfMure: // un pot de confiture, couvercle à carreaux
		roundRect(dst, x-r*0.6, y-r*0.45, r*1.2, r*1.15, r*0.25, rgb(col))
		roundRect(dst, x-r*0.45, y-r*0.15, r*0.9, r*0.5, r*0.1, rgb(0xfffaf0))
		circle(dst, x, y+r*0.1, r*0.16, rgb(col))
		rect(dst, x-r*0.7, y-r*0.75, r*1.4, r*0.32, rgb(0xffffff))
		for k := 0; k < 4; k++ {
			rect(dst, x-r*0.7+float64(k)*r*0.35, y-r*0.75+float64(k%2)*r*0.16, r*0.18, r*0.16, rgb(0xe0304a))
		}
	case it == sim.SucetteCerise || it == sim.SucreOrge || it == sim.PommeAmour: // sur un bâton
		line(dst, x, y, x, y+r*0.95, r*0.12, rgb(0xf6efe0))
		if it == sim.SucreOrge {
			for k := 0; k < 3; k++ {
				line(dst, x-r*0.2, y-r*0.75+float64(k)*r*0.3, x+r*0.2, y-r*0.6+float64(k)*r*0.3, r*0.12, rgb(col))
			}
			roundRect(dst, x-r*0.2, y-r*0.85, r*0.4, r*0.95, r*0.15, rgba(0xffffff, 0.35))
		} else {
			circle(dst, x, y-r*0.25, r*0.55, rgb(col))
			circle(dst, x-r*0.18, y-r*0.42, r*0.14, rgba(0xffffff, 0.6))
		}
	case it == sim.BarbePapa:
		line(dst, x, y, x, y+r*0.95, r*0.12, rgb(0xf6efe0))
		for k := 0; k < 5; k++ {
			a := float64(k) * 1.3
			circle(dst, x+math.Cos(a)*r*0.3, y-r*0.35+math.Sin(a)*r*0.25, r*0.38, rgb(col))
		}
	case it == sim.Nougat || it == sim.CaramelMou || it == sim.CaramelSale: // des cubes
		for k := 0; k < 3; k++ {
			dx := float64(k-1) * r * 0.55
			roundRect(dst, x+dx-r*0.25, y-r*0.2-float64(k%2)*r*0.2, r*0.5, r*0.5, r*0.08, rgb(col))
			if it == sim.Nougat {
				circle(dst, x+dx, y-float64(k%2)*r*0.2, r*0.08, rgb(0x9a6a3a))
			} else {
				line(dst, x+dx-r*0.25, y-float64(k%2)*r*0.2, x+dx+r*0.25, y-float64(k%2)*r*0.2, r*0.06, rgb(0xffffff))
			}
		}
	case it >= sim.SucreOrge && it <= sim.Pralines: // des bonbons emballés
		for k := 0; k < 3; k++ {
			cx, cy := x+float64(k-1)*r*0.5, y+float64(k%2)*r*0.3-r*0.1
			polygon(dst, []V{{X: cx - r*0.42, Y: cy - r*0.15}, {X: cx - r*0.2, Y: cy}, {X: cx - r*0.42, Y: cy + r*0.15}}, rgba(col, 0.7))
			polygon(dst, []V{{X: cx + r*0.42, Y: cy - r*0.15}, {X: cx + r*0.2, Y: cy}, {X: cx + r*0.42, Y: cy + r*0.15}}, rgba(col, 0.7))
			ellipse(dst, cx, cy, r*0.24, r*0.2, rgb(col))
		}
	case it == sim.PereNoel: // un Père Noël : corps, tête, bonnet
		ellipse(dst, x, y+r*0.3, r*0.5, r*0.55, rgb(col))
		circle(dst, x, y-r*0.4, r*0.32, rgb(col))
		polygon(dst, []V{{X: x - r*0.3, Y: y - r*0.55}, {X: x + r*0.3, Y: y - r*0.55}, {X: x + r*0.1, Y: y - r}}, rgb(0xd8283c))
	case it == sim.OeufPaques:
		ellipse(dst, x, y, r*0.55, r*0.75, rgb(col))
		line(dst, x-r*0.5, y, x+r*0.5, y, r*0.14, rgb(0xff8fb8))
		ellipse(dst, x-r*0.15, y-r*0.35, r*0.12, r*0.18, rgba(0xffffff, 0.35))
	case it >= sim.TabNoir && it <= sim.TabNoisette: // une tablette en partie déballée
		roundRect(dst, x-r*0.75, y-r*0.55, r*1.5, r*1.1, r*0.08, rgb(col))
		for i := 0; i < 3; i++ {
			for j := 0; j < 2; j++ {
				roundRect(dst, x-r*0.68+float64(i)*r*0.47, y-r*0.48+float64(j)*r*0.5, r*0.4, r*0.42, r*0.05, rgba(0xffffff, 0.12))
			}
		}
		rect(dst, x-r*0.75, y+r*0.05, r*1.5, r*0.5, rgb(0xf6e7c8))
		if t, ok := palaisTouch[it]; ok {
			circle(dst, x, y+r*0.3, r*0.18, rgb(t))
		}
	case it == sim.PateTartiner: // un pot, couvercle blanc
		roundRect(dst, x-r*0.55, y-r*0.4, r*1.1, r*1.1, r*0.2, rgb(col))
		rect(dst, x-r*0.6, y-r*0.65, r*1.2, r*0.3, rgb(0xffffff))
		circle(dst, x, y+r*0.15, r*0.22, rgb(0xc9934a))
	default: // des chocolats ronds (bouchées, rochers, truffes, orangettes, mendiants) dans une boîte
		roundRect(dst, x-r*0.8, y-r*0.5, r*1.6, r*1.05, r*0.12, rgb(0xf4c7d8))
		for k := 0; k < 4; k++ {
			cx, cy := x-r*0.38+float64(k%2)*r*0.76, y-r*0.22+float64(k/2)*r*0.5
			if it == sim.Orangettes {
				line(dst, cx-r*0.25, cy+r*0.1, cx+r*0.25, cy-r*0.1, r*0.16, rgb(col))
				line(dst, cx-r*0.25, cy+r*0.1, cx, cy, r*0.17, rgb(0x5a3220))
				continue
			}
			circle(dst, cx, cy, r*0.22, rgb(col))
			if t, ok := palaisTouch[it]; ok {
				circle(dst, cx, cy-r*0.06, r*0.08, rgb(t))
			}
		}
	}
	if it >= sim.PFFraise && it <= sim.PFOrange { // des cubes de pâte de fruits, sucrés
		for k := 0; k < 4; k++ {
			cx, cy := x-r*0.35+float64(k%2)*r*0.7, y-r*0.25+float64(k/2)*r*0.55
			roundRect(dst, cx-r*0.28, cy-r*0.24, r*0.56, r*0.48, r*0.1, rgb(col))
			for d := 0; d < 3; d++ {
				circle(dst, cx-r*0.12+float64(d)*r*0.12, cy-r*0.1+float64(d%2)*r*0.15, r*0.04, rgba(0xffffff, 0.85))
			}
		}
	}
	return true
}
