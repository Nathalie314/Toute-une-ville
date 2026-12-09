package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le Palais des Douceurs : des couleurs légères et pastel (demande). Chaque espace a son sol :
// rose (confitures), lilas (bonbons), crème (chocolats), vert d'eau (pâtes de fruits) ; le hall
// d'entrée au milieu, en damier blanc et rose.

var palaisFloor = map[string][2]uint32{
	"confitures": {0xfff1f5, 0xfbd9e5},
	"bonbons":    {0xf6f0ff, 0xe5d9fb},
	"chocolats":  {0xfff8ee, 0xf1e0c8},
	"pates":      {0xefFbf6, 0xd2f0e2},
}

// palaisZoneCol : la couleur vive d'un espace (titres, bandeaux).
var palaisZoneCol = map[string]uint32{"confitures": 0xe76f9a, "bonbons": 0x9b7be0, "chocolats": 0xa0704a, "pates": 0x3fae86}

func (g *game) palaisGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	L := p.Lift
	gx := sim.PalaisGateX()
	rect(dst, tl.X-10, 10-L, br.X-tl.X+20, 100, rgb(0x6b6f74)) // la route des camions, derrière
	road(dst, tl, br, sim.RoadY)
	slab(dst, 20, 130-L, p.W-100, 1400+L, 6, 16, 0xc9a7b8)
	rect(dst, 36, 146-L, p.W-132, 270, rgb(0xe9dfe6)) // réserve
	// les sols, espace par espace
	tile := func(x0, x1 float64, a, b uint32) {
		rect(dst, x0, 426-L, x1-x0, 1088+L, rgb(a))
		for x := x0; x < x1; x += 70 {
			for y := 426.0 - L; y < 1514; y += 70 {
				if int(math.Floor(x/70)+math.Floor(y/70))%2 == 0 {
					rect(dst, x, y, math.Min(70, x1-x), math.Min(70, 1514-y), rgb(b))
				}
			}
		}
	}
	for _, z := range sim.TeamZones("palais") {
		c := palaisFloor[z.ID]
		x0, x1 := math.Max(36, z.X0), math.Min(p.W-96, z.X1)
		tile(x0, x1, c[0], c[1])
		// le nom de l'espace, peint en haut, et une frise de sa couleur
		col := palaisZoneCol[z.ID]
		rect(dst, x0, 426-L, x1-x0, 10, rgba(col, 0.55))
		say(dst, z.Name, (x0+x1)/2, 1120, 30, true, 0, rgba(col, 0.28))
	}
	h := sim.PalaisHall
	tile(h[0], h[1], 0xffffff, 0xfde3ec)
	// le mur de la réserve (une ouverture par espace)
	rect(dst, 36, 416-L, p.W-132, 14, rgb(0xb894a6))
	for _, z := range sim.TeamZones("palais") {
		c := (z.X0 + z.X1) / 2
		rect(dst, c-120, 414-L, 240, 18, rgb(0xe9dfe6))
	}
	rect(dst, h[0]+200, 414-L, h[1]-h[0]-400, 18, rgb(0xe9dfe6))
	say(dst, "RÉSERVE", gx, 160-L, 22, true, 0, rgba(0x6a4a5a, 0.7))
	// les cloisons entre les espaces et le hall (des rubans pastel)
	for _, x := range []float64{h[0], h[1]} {
		rect(dst, x-6, 426-L, 12, 640+L, rgba(0xf49ac1, 0.6))
	}
	say(dst, "LE PALAIS DES DOUCEURS", gx, 300, 34, true, 0, rgba(0xd45d92, 0.55))
	// la devanture : la porte au milieu du hall
	rect(dst, 20, 1514, gx-90-20, 16, rgb(0xb894a6))
	rect(dst, gx+90, 1514, p.W-80-gx-90, 16, rgb(0xb894a6))
	title := "PALAIS DES DOUCEURS"
	tw := math.Max(320, textWidth(title, 24, true)+40)
	for _, x := range []float64{gx - 600, gx + 600} {
		roundRect(dst, x-tw/2, 1518, tw, 34, 8, rgb(0xf49ac1))
		say(dst, title, x, 1535, 22, true, 0, rgb(0xffffff))
	}
	// le tapis devant la porte et l'abri des caddies
	roundRect(dst, gx-80, 1530, 160, 60, 8, rgba(0xf49ac1, 0.45))
	drawCartShelter(dst, p)
	g.backTruck(dst, p)
}

// la couleur de chaque douceur (le fruit, le sucre, le chocolat…)
var palaisItemCol = map[sim.Item]uint32{
	sim.Pectine: 0xf2ecc8, sim.MarmCitron: 0xf5d63d, sim.MarmOrange: 0xf39a2b,
	sim.ConfFraise: 0xd8283c, sim.ConfPomme: 0xe8b04a, sim.ConfPoire: 0xd9c25a, sim.ConfBanane: 0xf0d86a, sim.ConfLait: 0xb9773a,
	sim.ConfAbricot: 0xf0942a, sim.ConfFigue: 0x7a2f5a, sim.ConfMangue: 0xf7a830, sim.ConfCerise: 0x9a1530, sim.ConfAnanas: 0xf2cc3a, sim.ConfCoco: 0xf4efe4,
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

// drawItemPalais : les produits du Palais des Douceurs (des icônes simples ; les vrais dessins : étape 2).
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
	case it >= sim.MarmCitron && it <= sim.ConfLait: // un pot de confiture, couvercle à carreaux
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
