package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le sylviculteur (22/12) : la forêt (cinq essences), le parc à grumes, l'atelier et ses machines, la
// boutique du bois de chauffage, et les icônes des bois et des produits.

// sylLeaf : la couleur du feuillage de chaque essence ; sylBark : celle de l'écorce ; sylHeart : celle du
// bois coupé (le cœur des bûches).
var sylLeaf = map[sim.Item]uint32{
	sim.BoisChataignier: 0x5a8a2a, sim.BoisHetre: 0x7aa83a, sim.BoisCharme: 0x6a9a4a, sim.BoisChene: 0x3f6f2a, sim.BoisFrene: 0x8ab84a,
	sim.Peuplier: 0x9ac04a, sim.Epicea: 0x2a5a3a, sim.Tilleul: 0xa8c858, sim.Cedre: 0x4a7a6a, sim.BoisPin: 0x3a7a4a,
	sim.Teck: 0x6a9a3a, sim.Acajou: 0x4a6a2a, sim.Ebene: 0x2a4a2a,
}
var sylBark = map[sim.Item]uint32{
	sim.BoisChataignier: 0x6a4a2a, sim.BoisHetre: 0x9a9a8a, sim.BoisCharme: 0x8a8a7a, sim.BoisChene: 0x5a4030, sim.BoisFrene: 0x8a7a5a,
	sim.Peuplier: 0xb8b8a8, sim.Epicea: 0x7a4a2a, sim.Tilleul: 0x8a7a6a, sim.Cedre: 0x8a5a3a, sim.BoisPin: 0xa0623a,
	sim.Teck: 0x9a8a6a, sim.Acajou: 0x7a3a24, sim.Ebene: 0x3a3230,
}
var sylHeart = map[sim.Item]uint32{
	sim.BoisChataignier: 0xd8a860, sim.BoisHetre: 0xe8c89a, sim.BoisCharme: 0xf0dcb8, sim.BoisChene: 0xc8945a, sim.BoisFrene: 0xf0e0c0,
	sim.Peuplier: 0xf4ecd8, sim.Epicea: 0xf0dca8, sim.Tilleul: 0xf4e8c8, sim.Cedre: 0xd88a5a, sim.BoisPin: 0xe8c88a,
	sim.Teck: 0xc8964a, sim.Acajou: 0xa84a2a, sim.Ebene: 0x2a2220,
}

// isSylTree : un des bois de la forêt (les cinq du chauffage, les quatre de la papeterie, le pin du bricolage).
func isSylTree(it sim.Item) bool {
	return (it >= sim.BoisChataignier && it <= sim.BoisFrene) || (it >= sim.Peuplier && it <= sim.Cedre) || it == sim.BoisPin ||
		(it >= sim.Teck && it <= sim.Ebene) // (25/12 : les bois rares des meubles)
}

func init() {
	for it, c := range sylBark {
		cropCol[it] = c
	}
}

// sylGround : la forêt, le parc à grumes, l'atelier, la boutique, la route.
func (g *game) sylGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xd8c8a0)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// la forêt : un sous-bois moussu
	roundRect(dst, x0-40, sim.SylTop+60, x1-x0+80, -sim.SylTop-70, 34, rgb(0x4a7a3a))
	roundRect(dst, x0-30, sim.SylTop+70, x1-x0+60, -sim.SylTop-90, 30, rgba(0x6a9a4a, 0.9))
	for k := 0; k < 90; k++ { // (des fougères et des champignons, çà et là)
		fx := x0 + math.Mod(float64(k)*331, x1-x0)
		fy := sim.SylTop + 90 + math.Mod(float64(k)*197, -sim.SylTop-140)
		if k%7 == 0 {
			ellipse(dst, fx, fy, 6, 4, rgb(0xc0392b))
			circle(dst, fx-2, fy-1, 1.2, rgb(0xffffff))
			continue
		}
		for j := -2; j <= 2; j++ {
			line(dst, fx, fy, fx+float64(j)*7, fy-12+math.Abs(float64(j))*3, 2, rgba(0x3a6a2a, 0.6))
		}
	}
	roundRect(dst, x0-130, sim.SylTop+80, 270, 34, 10, rgb(0x2f5a2a))
	say(dst, "LA FORÊT", x0+5, sim.SylTop+97, 18, true, 0, rgb(0xfffbe6))
	// le chemin sous la forêt
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	// le parc à grumes : de la terre battue, des copeaux
	cy := sim.SylParcY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a6a4a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xc8a878))
	for k := 0; k < 120; k++ {
		fx := x0 + math.Mod(float64(k)*269, x1-x0)
		fy := cy - 20 + math.Mod(float64(k)*61, 300)
		ellipse(dst, fx, fy, 5, 2, rgba(0xf0d8a8, 0.7))
	}
	roundRect(dst, x0-150, cy-30, 290, 34, 10, rgb(0x6a4a2a))
	say(dst, "PARC À GRUMES", x0-5, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un plancher, de la sciure
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0x9a6a3a))
	roundRect(dst, x0-30, 430, x1-x0+60, 480, 26, rgb(0xe8d0a8))
	for y := 450.0; y < 900; y += 40 {
		line(dst, x0-20, y, x1+20, y, 2, rgba(0xb08a5a, 0.35))
	}
	roundRect(dst, x0-130, 440, 270, 34, 10, rgb(0x6a4a2a))
	say(dst, "L'ATELIER", x0+5, 457, 18, true, 0, rgb(0xfffbe6))
	// la boutique : un parquet de chêne
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0x8a5a33))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xe8c89a))
	for y := 1040.0; y < 1440; y += 36 {
		off := 0.0
		if int((y-1040)/36)%2 == 1 {
			off = 90
		}
		line(dst, 122, y, p.W-132, y, 1.5, rgba(0x9a6a3a, 0.35))
		for x := 120 + off; x < p.W-140; x += 180 {
			line(dst, x, y, x, y+36, 1.2, rgba(0x9a6a3a, 0.3))
		}
	}
	g.sylGround2(dst, p, path)
	g.sylGround3(dst, p, path)
	g.sylGround4(dst, p, path)
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-180, 1470, 360, 46, 8, rgb(0x5a3a1a))
	say(dst, "LE SYLVICULTEUR", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des stères de bûches le long de la boutique
	for x := 100.0; x < p.W-120; x += 150 {
		if math.Abs(x-gx) < 160 {
			continue
		}
		it := sim.Bois[int(x/150)%len(sim.Bois)]
		for r := 0; r < 2; r++ {
			for c := 0; c < 4; c++ {
				drawLogEnd(dst, it, x+float64(c)*22+float64(r%2)*11, 1536-float64(r)*18, 10)
			}
		}
	}
}

// sylGround2 : (23/12) la forêt à papier et la tournerie, à droite ; avant la papeterie, un pré clôturé et un
// panneau.
func (g *game) sylGround2(dst *ebiten.Image, p *sim.Place, path color.RGBA) {
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[2].X0+60, zs[2].X1
	if !g.sim.Owns("papeterie") && !p.ZoneOpen("papier") {
		for x := x0; x < x1; x += 60 {
			rect(dst, x, sim.SylTop+80, 6, 40, rgb(0x8a6a3a))
			rect(dst, x, 900, 6, 40, rgb(0x8a6a3a))
		}
		rect(dst, x0, sim.SylTop+90, x1-x0, 5, rgb(0x8a6a3a))
		rect(dst, x0, 910, x1-x0, 5, rgb(0x8a6a3a))
		cx := (x0 + x1) / 2
		rect(dst, cx-6, 60, 12, 90, rgb(0x6a4a2a))
		roundRect(dst, cx-250, 20, 500, 60, 10, rgb(0x6a4a2a))
		say(dst, "TERRAIN RÉSERVÉ À LA PAPETERIE", cx, 50, 20, true, 0, rgb(0xfffbe6))
		return
	}
	roundRect(dst, x0-40, sim.SylTop+60, x1-x0+80, -sim.SylTop-70, 34, rgb(0x3a6a3a))
	roundRect(dst, x0-30, sim.SylTop+70, x1-x0+60, -sim.SylTop-90, 30, rgba(0x5a8a4a, 0.9))
	for k := 0; k < 60; k++ { // (des aiguilles de pin et des fougères)
		fx := x0 + math.Mod(float64(k)*331, x1-x0)
		fy := sim.SylTop + 90 + math.Mod(float64(k)*197, -sim.SylTop-140)
		for j := -2; j <= 2; j++ {
			line(dst, fx, fy, fx+float64(j)*7, fy-12+math.Abs(float64(j))*3, 2, rgba(0x2a5a2a, 0.6))
		}
	}
	roundRect(dst, x0-130, sim.SylTop+80, 380, 34, 10, rgb(0x2f5a2a))
	say(dst, "PAPIER ET TOURNERIE", x0+60, sim.SylTop+97, 18, true, 0, rgb(0xfffbe6))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	cy := sim.SylParcY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a6a4a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xc8a878))
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0x9a6a3a))
	roundRect(dst, x0-30, 430, x1-x0+60, 480, 26, rgb(0xf0dcb8))
	for y := 450.0; y < 900; y += 40 {
		line(dst, x0-20, y, x1+20, y, 2, rgba(0xb08a5a, 0.35))
	}
	roundRect(dst, x0-130, 440, 330, 34, 10, rgb(0x6a4a2a))
	say(dst, "LA TOURNERIE", x0+35, 457, 18, true, 0, rgb(0xfffbe6))
}

// sylGround3 : (24/12) le bois d'œuvre, encore à droite : la parcelle des pins et son parc à grumes ; avant le
// bricolage, un pré clôturé et un panneau.
func (g *game) sylGround3(dst *ebiten.Image, p *sim.Place, path color.RGBA) {
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[3].X0+60, zs[3].X1
	if !g.sim.Owns("bricolage") && !p.ZoneOpen("oeuvre") {
		for x := x0; x < x1; x += 60 {
			rect(dst, x, sim.SylTop+80, 6, 40, rgb(0x8a6a3a))
			rect(dst, x, 900, 6, 40, rgb(0x8a6a3a))
		}
		rect(dst, x0, sim.SylTop+90, x1-x0, 5, rgb(0x8a6a3a))
		rect(dst, x0, 910, x1-x0, 5, rgb(0x8a6a3a))
		cx := (x0 + x1) / 2
		rect(dst, cx-6, 60, 12, 90, rgb(0x6a4a2a))
		roundRect(dst, cx-280, 20, 560, 60, 10, rgb(0x6a4a2a))
		say(dst, "TERRAIN RÉSERVÉ AU BRICOLAGE", cx, 50, 20, true, 0, rgb(0xfffbe6))
		return
	}
	roundRect(dst, x0-40, sim.SylTop+60, x1-x0+80, -sim.SylTop-70, 34, rgb(0x5a7a3a))
	roundRect(dst, x0-30, sim.SylTop+70, x1-x0+60, -sim.SylTop-90, 30, rgba(0xc8b07a, 0.9))
	for k := 0; k < 70; k++ { // (des aiguilles de pin et des pommes de pin)
		fx := x0 + math.Mod(float64(k)*331, x1-x0)
		fy := sim.SylTop + 90 + math.Mod(float64(k)*197, -sim.SylTop-140)
		if k%5 == 0 {
			ellipse(dst, fx, fy, 5, 7, rgb(0x8a5a2a))
			continue
		}
		line(dst, fx, fy, fx+10, fy-4, 1.5, rgba(0x6a5a2a, 0.6))
	}
	roundRect(dst, x0-130, sim.SylTop+80, 330, 34, 10, rgb(0x2f5a2a))
	say(dst, "BOIS D'ŒUVRE", x0+35, sim.SylTop+97, 18, true, 0, rgb(0xfffbe6))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	cy := sim.SylParcY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a6a4a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xc8a878))
	rx0, rx1 := sim.Syl3ResX(0)-110, sim.Syl3ResX(len(sim.SylBrico)-1)+110 // (le panneau des réserves du bricolage)
	roundRect(dst, rx0, 950, rx1-rx0, 46, 14, rgb(bricoOrange))
	say(dst, "RÉSERVES DU BRICOLAGE", (rx0+rx1)/2, 973, 20, true, 0, rgb(0xffffff))
}

// sylGround4 : (25/12) les bois rares, tout à droite : trois parcelles, leur parc à grumes, les réserves du magasin
// de meubles ; avant lui, un pré clôturé et un panneau.
func (g *game) sylGround4(dst *ebiten.Image, p *sim.Place, path color.RGBA) {
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[4].X0+60, zs[4].X1
	if !g.sim.Owns("meubles") && !p.ZoneOpen("rares") {
		for x := x0; x < x1; x += 60 {
			rect(dst, x, sim.SylTop+80, 6, 40, rgb(0x8a6a3a))
			rect(dst, x, 900, 6, 40, rgb(0x8a6a3a))
		}
		rect(dst, x0, sim.SylTop+90, x1-x0, 5, rgb(0x8a6a3a))
		rect(dst, x0, 910, x1-x0, 5, rgb(0x8a6a3a))
		cx := (x0 + x1) / 2
		rect(dst, cx-6, 60, 12, 90, rgb(0x6a4a2a))
		roundRect(dst, cx-330, 20, 660, 60, 10, rgb(0x6a4a2a))
		say(dst, "TERRAIN RÉSERVÉ AU MAGASIN DE MEUBLES", cx, 50, 20, true, 0, rgb(0xfffbe6))
		return
	}
	roundRect(dst, x0-40, sim.SylTop+60, x1-x0+80, -sim.SylTop-70, 34, rgb(0x2a5a2a))
	roundRect(dst, x0-30, sim.SylTop+70, x1-x0+60, -sim.SylTop-90, 30, rgba(0x4a7a3a, 0.95))
	for k := 0; k < 80; k++ { // (une forêt tropicale : de grandes feuilles, des fleurs)
		fx := x0 + math.Mod(float64(k)*331, x1-x0)
		fy := sim.SylTop + 90 + math.Mod(float64(k)*197, -sim.SylTop-140)
		if k%6 == 0 {
			circle(dst, fx, fy, 5, rgb(0xe84a8a))
			continue
		}
		ellipse(dst, fx, fy, 14, 6, rgba(0x2a6a2a, 0.7))
	}
	roundRect(dst, x0-130, sim.SylTop+80, 330, 34, 10, rgb(0x2a2220))
	say(dst, "BOIS RARES", x0+35, sim.SylTop+97, 18, true, 0, rgb(0xf2d34a))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	cy := sim.SylParcY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a6a4a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xc8a878))
	rx0, rx1 := sim.Syl4ColX(0)-110, sim.Syl4ColX(len(sim.SylMeub)-1)+110 // (le panneau des réserves des meubles)
	roundRect(dst, rx0, 950, rx1-rx0, 46, 14, rgb(meubBrun))
	say(dst, "RÉSERVES DU MAGASIN DE MEUBLES", (rx0+rx1)/2, 973, 20, true, 0, rgb(0xfff1c4))
}

// drawLogEnd : le bout d'une bûche (un rond de bois, ses cernes, l'écorce autour).
func drawLogEnd(dst *ebiten.Image, it sim.Item, x, y, r float64) {
	circle(dst, x, y, r, rgb(sylBark[it]))
	circle(dst, x, y, r*0.8, rgb(sylHeart[it]))
	ring(dst, x, y, r*0.5, math.Max(1, r*0.08), rgba(0x8a5a2a, 0.5))
	circle(dst, x, y, r*0.12, rgba(0x8a5a2a, 0.6))
}

// drawSylPlant : les arbres de la forêt (faux si ce n'en est pas un). Un jeune plant, puis un arbre qui
// grandit ; prêt à abattre, il est au plus haut.
func drawSylPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if !isSylTree(it) {
		return false
	}
	sway := 0.0
	if gr >= 1 {
		sway = math.Sin(t*1.3+x*0.01) * 2
	}
	s := 0.3 + 0.7*math.Min(1, gr)
	ellipse(dst, x, y+4, 40*s, 12*s, rgba(0x000000, 0.2))
	h := 84 * s
	line(dst, x, y, x+sway*0.3, y-h, 8*s+1, rgb(sylBark[it]))
	leaf := rgb(sylLeaf[it])
	dark := shadeC(leaf, 0.8)
	cx, cy := x+sway, y-h
	r := 46 * s
	switch it {
	case sim.BoisPin: // (24/12) un pin : un grand fût roux, nu, et un houppier en parasol tout en haut
		line(dst, x, y-h, x+sway*0.3, y-h-r*0.5, 8*s+1, rgb(sylBark[it]))
		for k := -1; k <= 1; k++ {
			ellipse(dst, cx+float64(k)*r*0.55, cy-r*0.55, r*0.6, r*0.32, dark)
		}
		ellipse(dst, cx, cy-r*0.75, r*0.95, r*0.34, dark)
		ellipse(dst, cx-r*0.1, cy-r*0.82, r*0.8, r*0.24, leaf)
	case sim.Peuplier: // une colonne haute et étroite, qui frémit
		ellipse(dst, cx, cy-r*0.3, r*0.4, r*1.3, dark)
		ellipse(dst, cx-r*0.08, cy-r*0.4, r*0.28, r*1.1, leaf)
	case sim.Epicea, sim.Cedre: // un conifère : des étages de branches (le cèdre, plus large et plus plat)
		n, w, hh := 4, 0.9, 0.55
		if it == sim.Cedre {
			n, w, hh = 3, 1.3, 0.35
		}
		for k := 0; k < n; k++ {
			ww := r * w * (1 - float64(k)*0.2)
			yy := cy + r*0.6 - float64(k)*r*hh
			polygon(dst, []V{{X: cx - ww, Y: yy}, {X: cx + ww, Y: yy}, {X: cx, Y: yy - r*0.75}}, dark)
			polygon(dst, []V{{X: cx - ww*0.75, Y: yy - r*0.08}, {X: cx + ww*0.55, Y: yy - r*0.08}, {X: cx - ww*0.1, Y: yy - r*0.68}}, leaf)
		}
	case sim.Tilleul: // une couronne en cœur, vert tendre ; en fleur, des points jaunes
		circle(dst, cx-r*0.35, cy-r*0.2, r*0.6, dark)
		circle(dst, cx+r*0.35, cy-r*0.2, r*0.6, dark)
		polygon(dst, []V{{X: cx - r*0.9, Y: cy}, {X: cx + r*0.9, Y: cy}, {X: cx, Y: cy + r*0.8}}, dark)
		circle(dst, cx-r*0.25, cy-r*0.25, r*0.45, leaf)
		if gr >= 1 {
			for k := 0; k < 5; k++ {
				circle(dst, cx-r*0.5+float64(k)*r*0.25, cy+float64(k%2)*r*0.3-r*0.1, r*0.07, rgb(0xf0e070))
			}
		}
	case sim.BoisChene: // une couronne large et ronde, en boules
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			circle(dst, cx+math.Cos(a)*r*0.6, cy+math.Sin(a)*r*0.45, r*0.55, dark)
		}
		circle(dst, cx, cy-r*0.1, r*0.7, leaf)
	case sim.BoisHetre: // une couronne en dôme, lisse
		ellipse(dst, cx, cy+r*0.1, r*1.05, r*0.85, dark)
		ellipse(dst, cx-r*0.1, cy-r*0.05, r*0.85, r*0.7, leaf)
	case sim.BoisCharme: // une couronne ovale, haute
		ellipse(dst, cx, cy, r*0.75, r*1.05, dark)
		ellipse(dst, cx-r*0.1, cy-r*0.1, r*0.55, r*0.85, leaf)
	case sim.BoisChataignier: // une couronne en boules, piquée de bogues
		circle(dst, cx-r*0.45, cy+r*0.15, r*0.6, dark)
		circle(dst, cx+r*0.45, cy+r*0.15, r*0.6, dark)
		circle(dst, cx, cy-r*0.3, r*0.65, leaf)
		if gr >= 1 {
			for k := 0; k < 4; k++ {
				circle(dst, cx-r*0.5+float64(k)*r*0.33, cy+r*0.1-float64(k%2)*r*0.35, r*0.1, rgb(0xb8c84a))
			}
		}
	default: // le frêne : un feuillage léger, en grappes
		for k := 0; k < 7; k++ {
			a := float64(k) * 2 * math.Pi / 7
			ellipse(dst, cx+math.Cos(a)*r*0.6, cy+math.Sin(a)*r*0.5, r*0.4, r*0.3, dark)
		}
		circle(dst, cx, cy, r*0.5, leaf)
	}
	return true
}

// drawSylMachine : un tas du parc à grumes (des troncs empilés) ou une machine de l'atelier.
func drawSylMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	if s.IsSylTas() {
		// deux poteaux, des troncs empilés (de plus en plus haut avec le stock)
		rect(dst, b.X+14, b.Y+20, 10, b.H-20, rgb(0x5a3a1a))
		rect(dst, b.X+b.W-24, b.Y+20, 10, b.H-20, rgb(0x5a3a1a))
		n := min(4, (s.Pile+9)/10)
		for r := 0; r < n; r++ {
			y := b.Y + b.H - 22 - float64(r)*30
			for c := 0; c < 6-r%2; c++ {
				x := b.X + 42 + float64(c)*36 + float64(r%2)*18
				drawLogEnd(dst, s.Item, x, y, 15)
			}
		}
		say(dst, itoa(s.Pile), b.X+b.W-30, b.Y+14, 16, true, 0, rgb(0x5a3a1a))
		return
	}
	// l'établi : un plateau de bois massif sur pieds
	rect(dst, b.X+20, b.Y+90, 10, b.H-90, rgb(0x5a3a1a))
	rect(dst, b.X+b.W-30, b.Y+90, 10, b.H-90, rgb(0x5a3a1a))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 6, rgb(0xa8784a))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xc8945a))
	// le bois en attente, posé sur l'établi
	for k, in := range s.Inputs {
		for j := 0; j < min(3, s.Buf[in]); j++ {
			if !isSylTree(in) { // (le charbon de la fabrique de crayons)
				drawItem(dst, in, b.X+36+float64(k)*46+float64(j)*12, b.Y+56-float64(j%2)*8, 12)
				continue
			}
			drawLogEnd(dst, in, b.X+36+float64(k)*46+float64(j)*12, b.Y+60-float64(j%2)*8, 10)
		}
	}
	// la machine elle-même, selon ce qu'elle fait
	mx, my := b.X+b.W-70, b.Y+40
	switch s.ID {
	case "petit_bois": // une scie circulaire
		rect(dst, mx-30, my+10, 60, 16, rgb(0x5a6a7a))
		a := 0.0
		if s.Working {
			a = t * 12
		}
		circle(dst, mx, my, 24, rgb(0xc8d0d8))
		for k := 0; k < 8; k++ {
			aa := a + float64(k)*math.Pi/4
			line(dst, mx+math.Cos(aa)*16, my+math.Sin(aa)*16, mx+math.Cos(aa)*26, my+math.Sin(aa)*26, 3, rgb(0x8a929a))
		}
		circle(dst, mx, my, 5, rgb(0x4a4a4a))
	case "granules": // un broyeur : une trémie, un sac dessous
		polygon(dst, []V{{X: mx - 34, Y: my - 30}, {X: mx + 34, Y: my - 30}, {X: mx + 14, Y: my + 6}, {X: mx - 14, Y: my + 6}}, rgb(0x2f7a3a))
		rect(dst, mx-14, my+6, 28, 18, rgb(0x4a5a4a))
		if s.Working {
			for k := 0; k < 4; k++ {
				circle(dst, mx-6+float64(k)*4, my+28+math.Mod(t*40+float64(k)*7, 14), 2, rgb(0xd8b070))
			}
		}
	case "briquettes": // une presse : un piston qui descend
		rect(dst, mx-30, my-34, 8, 60, rgb(0x7a7a7a))
		rect(dst, mx+22, my-34, 8, 60, rgb(0x7a7a7a))
		rect(dst, mx-30, my-40, 60, 10, rgb(0xc0392b))
		d := 0.0
		if s.Working {
			d = (math.Sin(t*4) + 1) * 8
		}
		rect(dst, mx-18, my-30+d, 36, 12, rgb(0x9a9a9a))
		rect(dst, mx-18, my+12, 36, 14, rgb(0xb8844a))
	case "charbon": // une meule : un dôme de terre qui fume
		ellipse(dst, mx, my+10, 38, 26, rgb(0x5a4a3a))
		ellipse(dst, mx-6, my+2, 26, 16, rgb(0x6a5a4a))
		for k := 0; k < 3; k++ {
			ph := math.Mod(t*0.8+float64(k)*0.33, 1)
			circle(dst, mx+math.Sin(ph*6+float64(k))*6, my-18-ph*40, 6+ph*8, rgba(0x8a8a8a, 0.5*(1-ph)))
		}
		if s.Working {
			circle(dst, mx+20, my+20, 4, rgb(0xf07a2a))
		}
	case "moulin_papier": // une cuve de pâte, une roue qui tourne, une feuille qui sèche
		roundRect(dst, mx-40, my-4, 80, 34, 8, rgb(0x5a7a9a))
		ellipse(dst, mx, my-4, 40, 8, rgb(0xf4ecd8))
		a := 0.0
		if s.Working {
			a = t * 3
		}
		ring(dst, mx+30, my-24, 20, 4, rgb(0x6a4a2a))
		for k := 0; k < 6; k++ {
			aa := a + float64(k)*math.Pi/3
			line(dst, mx+30, my-24, mx+30+math.Cos(aa)*20, my-24+math.Sin(aa)*20, 3, rgb(0x8a6a3a))
		}
		rect(dst, mx-36, my-44, 34, 26, rgb(0xfaf6ea))
	case "tour_bols", "tour_jouets": // un tour à bois : un banc, la pièce qui tourne, des copeaux
		rect(dst, mx-40, my+14, 80, 10, rgb(0x4a5a6a))
		rect(dst, mx-40, my-10, 12, 30, rgb(0x4a5a6a))
		rect(dst, mx+28, my-10, 12, 30, rgb(0x4a5a6a))
		w := 1.0
		if s.Working {
			w = 0.8 + 0.2*math.Abs(math.Sin(t*20))
		}
		if s.ID == "tour_bols" {
			ellipse(dst, mx, my, 22*w, 16, rgb(0xe8c89a))
			ellipse(dst, mx, my-6, 16*w, 6, rgb(0xb8844a))
		} else {
			rect(dst, mx-24*w, my-6, 48*w, 12, rgb(0xf0dcb8))
			circle(dst, mx-12, my+10, 6, rgb(0xc0392b))
			circle(dst, mx+12, my+10, 6, rgb(0x2a6ab0))
		}
		if s.Working {
			for k := 0; k < 3; k++ {
				ph := math.Mod(t*2+float64(k)*0.33, 1)
				ellipse(dst, mx+10+ph*30, my-10-ph*20, 4, 2, rgba(0xf0d8a8, 1-ph))
			}
		}
	case "fab_crayons": // une machine à crayons : des baguettes de cèdre, un crayon qui sort
		roundRect(dst, mx-40, my-30, 60, 56, 8, rgb(0x2a6a4a))
		rect(dst, mx-34, my-24, 48, 12, rgb(0xd88a5a))
		d := 0.0
		if s.Working {
			d = math.Mod(t*30, 30)
		}
		rect(dst, mx+20, my+2, 10+d, 8, rgb(0xf0c040))
		polygon(dst, []V{{X: mx + 30 + d, Y: my + 2}, {X: mx + 40 + d, Y: my + 6}, {X: mx + 30 + d, Y: my + 10}}, rgb(0xf0d8a8))
	case "panier": // un grand panier d'osier
		ellipse(dst, mx, my+14, 34, 14, rgb(0xa87a3a))
		rect(dst, mx-34, my-6, 68, 20, rgb(0xc8944a))
		for k := 0; k < 6; k++ {
			line(dst, mx-30+float64(k)*12, my-6, mx-30+float64(k)*12, my+14, 2, rgba(0x8a5a2a, 0.6))
		}
		drawLogEnd(dst, sim.BoisChene, mx-14, my-12, 9)
		drawLogEnd(dst, sim.BoisHetre, mx+6, my-14, 9)
		drawLogEnd(dst, sim.BoisCharme, mx+20, my-8, 8)
	default: // une fendeuse : un bâti rouge, un coin d'acier, la bûche
		rect(dst, mx-36, my+12, 72, 12, rgb(0xc0392b))
		rect(dst, mx+24, my-36, 10, 60, rgb(0xc0392b))
		d := 0.0
		if s.Working {
			d = (math.Sin(t*3) + 1) * 6
		}
		polygon(dst, []V{{X: mx + 4 - d, Y: my - 20}, {X: mx + 22 - d, Y: my - 28}, {X: mx + 22 - d, Y: my - 4}}, rgb(0xb8c0c8))
		if len(s.Inputs) > 0 {
			drawLogEnd(dst, s.Inputs[0], mx-14, my-12, 16)
		}
	}
	// ce qui est fini, posé devant
	drawItem(dst, s.Item, b.X+46, b.Y+24, 24)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+14, b.Y+12, 15, true, 0, rgb(0x5a3a1a))
	}
}

// drawItemSyl : les icônes du sylviculteur (faux si ce n'en est pas une).
func drawItemSyl(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if (it < sim.BoisChataignier || it > sim.PanierBuches) && (it < sim.Peuplier || it > sim.CrayonPapier) {
		return false
	}
	if isSylTree(it) { // un tronc couché, son bout coupé
		roundRect(dst, x-r*0.9, y-r*0.35, r*1.5, r*0.7, r*0.3, rgb(sylBark[it]))
		line(dst, x-r*0.7, y-r*0.1, x+r*0.3, y-r*0.15, r*0.06, rgba(0x000000, 0.25))
		drawLogEnd(dst, it, x+r*0.6, y, r*0.42)
		return true
	}
	logs := func(w sim.Item) { // trois bûches fendues, empilées
		for k := 0; k < 3; k++ {
			bx := x - r*0.42 + float64(k%2)*r*0.84
			by := y + r*0.3
			if k == 2 {
				bx, by = x, y-r*0.3
			}
			drawLogEnd(dst, w, bx, by, r*0.42)
		}
	}
	switch it {
	case sim.BuchesChataignier:
		logs(sim.BoisChataignier)
	case sim.BuchesHetre:
		logs(sim.BoisHetre)
	case sim.BuchesChene:
		logs(sim.BoisChene)
	case sim.BuchesFrene:
		logs(sim.BoisFrene)
	case sim.PetitBois: // un fagot de baguettes, une ficelle
		for k := -3; k <= 3; k++ {
			line(dst, x-r*0.85, y+float64(k)*r*0.09, x+r*0.85, y-float64(k)*r*0.05, r*0.1, rgb(0xc8a070))
		}
		rect(dst, x-r*0.08, y-r*0.4, r*0.16, r*0.8, rgb(0xc0392b))
	case sim.Granules: // un sac, des granulés devant
		roundRect(dst, x-r*0.6, y-r*0.75, r*1.2, r*1.5, r*0.2, rgb(0x2f7a3a))
		roundRect(dst, x-r*0.4, y-r*0.3, r*0.8, r*0.5, r*0.1, rgb(0xf0e8d0))
		for k := 0; k < 5; k++ {
			roundRect(dst, x-r*0.6+float64(k)*r*0.28, y+r*0.75, r*0.2, r*0.12, r*0.05, rgb(0xc8945a))
		}
	case sim.Briquettes: // des briques de bois pressé, empilées
		for k := 0; k < 3; k++ {
			roundRect(dst, x-r*0.7+float64(k%2)*r*0.2, y+r*0.35-float64(k)*r*0.38, r*1.2, r*0.34, r*0.06, rgb(0xb8844a))
			line(dst, x-r*0.6, y+r*0.5-float64(k)*r*0.38, x+r*0.4, y+r*0.5-float64(k)*r*0.38, r*0.04, rgba(0x6a4a2a, 0.5))
		}
	case sim.CharbonBois: // un sac kraft, des morceaux noirs
		roundRect(dst, x-r*0.6, y-r*0.75, r*1.2, r*1.5, r*0.15, rgb(0xc8a070))
		for k := 0; k < 4; k++ {
			polygon(dst, []V{{X: x - r*0.5 + float64(k)*r*0.3, Y: y - r*0.75}, {X: x - r*0.35 + float64(k)*r*0.3, Y: y - r}, {X: x - r*0.2 + float64(k)*r*0.3, Y: y - r*0.75}}, rgb(0x2a2a2a))
		}
		rect(dst, x-r*0.45, y-r*0.1, r*0.9, r*0.3, rgb(0x2a2a2a))
	case sim.PatePapier: // une balle de pâte blanche, cerclée
		roundRect(dst, x-r*0.75, y-r*0.6, r*1.5, r*1.2, r*0.12, rgb(0xf4ecd8))
		line(dst, x-r*0.75, y-r*0.2, x+r*0.75, y-r*0.2, r*0.08, rgb(0x6a5a4a))
		line(dst, x-r*0.75, y+r*0.25, x+r*0.75, y+r*0.25, r*0.08, rgb(0x6a5a4a))
	case sim.BolBois: // un bol en hêtre, son cerne
		ellipse(dst, x, y+r*0.05, r*0.85, r*0.55, rgb(0xc8945a))
		ellipse(dst, x, y-r*0.15, r*0.85, r*0.3, rgb(0xe8c89a))
		ellipse(dst, x, y-r*0.12, r*0.6, r*0.18, rgb(0xb8844a))
	case sim.JouetBois: // une petite voiture en bois
		roundRect(dst, x-r*0.8, y-r*0.2, r*1.6, r*0.5, r*0.12, rgb(0xf0dcb8))
		roundRect(dst, x-r*0.35, y-r*0.6, r*0.8, r*0.45, r*0.1, rgb(0xe8c89a))
		circle(dst, x-r*0.45, y+r*0.38, r*0.22, rgb(0xc0392b))
		circle(dst, x+r*0.45, y+r*0.38, r*0.22, rgb(0x2a6ab0))
	case sim.CrayonPapier: // deux crayons de cèdre, mine taillée
		for k := 0; k < 2; k++ {
			yy := y - r*0.2 + float64(k)*r*0.4
			rect(dst, x-r*0.8, yy-r*0.12, r*1.2, r*0.24, rgb([]uint32{0xf0c040, 0x2a6a4a}[k]))
			polygon(dst, []V{{X: x + r*0.4, Y: yy - r*0.12}, {X: x + r*0.8, Y: yy}, {X: x + r*0.4, Y: yy + r*0.12}}, rgb(0xd8a878))
			circle(dst, x+r*0.76, yy, r*0.05, rgb(0x2a2a2a))
		}
	case sim.PanierBuches: // un panier d'osier, des bûches mêlées
		drawLogEnd(dst, sim.BoisChene, x-r*0.35, y-r*0.25, r*0.32)
		drawLogEnd(dst, sim.BoisHetre, x+r*0.25, y-r*0.3, r*0.32)
		drawLogEnd(dst, sim.BoisCharme, x, y-r*0.5, r*0.28)
		roundRect(dst, x-r*0.85, y-r*0.15, r*1.7, r*0.9, r*0.25, rgb(0xc8944a))
		for k := 0; k < 6; k++ {
			line(dst, x-r*0.7+float64(k)*r*0.28, y-r*0.1, x-r*0.7+float64(k)*r*0.28, y+r*0.7, r*0.05, rgba(0x8a5a2a, 0.6))
		}
	}
	return true
}
