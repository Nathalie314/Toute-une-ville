package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le magasin de bricolage (24/12) : la voie du train et la réserve, l'atelier (forge, outils, finitions) et la
// scierie, le magasin, la cour des matériaux (ses racks, ses deux voies, la guérite, les voitures), et les icônes.

const bricoOrange = 0xe07a1f

var bricoStyle = trainStyle{0x2f6a3a, 0x24522c, 0x16341b, 0xf2c230, 0x5a5f66, "Bricolage"}

// bricoWood : la couleur du bois de chaque produit de la scierie (et des manches).
var bricoWood = map[sim.Item]uint32{
	sim.BoisPin: 0xe8c88a, sim.PlanchePin: 0xecd09a, sim.Tasseau: 0xe0be82, sim.LameTerrasse: 0xb07a4a,
	sim.PiquetCloture: 0x9a6a3a, sim.Linteau: 0x8a5a2a,
}

// bricoGround : la voie du train, la réserve, l'atelier et la scierie, le magasin, la cour des matériaux.
func (g *game) bricoGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	x0, x1 := sim.BricoX0, sim.BricoX0+float64(len(sim.BricoSold))*sim.BricoTableW
	cx := sim.BricoCourX0()
	// la voie du train, et la goulotte de la trappe jusqu'à la palette du fer
	bijTrack(dst, tl.X-40, br.X+40, sim.BricoTrainY)
	if st := p.Station("pal_fer"); st != nil && st.Built {
		hx := sim.BricoFerX()
		y0, y1 := sim.BricoTrainY+50, sim.BricoResY-34
		rect(dst, hx-34, y0, 68, y1-y0, rgb(0x3a3d42))
		rect(dst, hx-26, y0, 52, y1-y0, rgb(0x55595f))
		on := p.BricoTrainUnloading()
		ph := 0.0
		if on {
			ph = math.Mod(t*120, 26)
		}
		for yy := y0 + ph; yy < y1; yy += 26 {
			line(dst, hx-26, yy, hx+26, yy, 2, rgba(0x222428, 0.8))
		}
		if on {
			for yy := y0 + math.Mod(t*120, 52); yy < y1-10; yy += 52 {
				drawItem(dst, sim.LingotFer, hx, yy, 13)
			}
		}
		roundRect(dst, hx-60, y1-14, 120, 28, 8, rgb(0x2a2a2a))
		rect(dst, hx-50, y1-6, 100, 12, rgb(0xf2c230))
	}
	roundRect(dst, x0-170, sim.BricoTrainY-150, 340, 56, 12, rgb(0x2f6a3a))
	say(dst, "Train du bricolage", x0, sim.BricoTrainY-122, 20, true, 0, rgb(0xfff1c4))
	// la réserve : du béton, des marquages jaunes
	cy := sim.BricoResY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a8a8a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xd0d0c8))
	for x := x0; x < x1; x += 120 {
		rect(dst, x, cy+260, 60, 6, rgba(0xf0c030, 0.7))
	}
	roundRect(dst, x0-150, cy-30, 280, 34, 10, rgb(bricoOrange))
	say(dst, "LA RÉSERVE", x0-10, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier (du béton peint en gris) et la scierie (de la sciure)
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0x6a6a6a))
	roundRect(dst, x0-30, 430, cx-x0+30, 480, 26, rgb(0xbcc0c4))
	roundRect(dst, cx+10, 430, x1-cx+20, 480, 26, rgb(0xe6d2a8))
	for k := 0; k < 90; k++ { // (la sciure)
		x := cx + 30 + hash2(k, 7, 91)*(x1-cx-20)
		y := 450 + hash2(k, 8, 92)*440
		circle(dst, x, y, 3+3*hash2(k, 9, 93), rgba(0xc8a46a, 0.5))
	}
	roundRect(dst, x0-130, 440, 270, 34, 10, rgb(bricoOrange))
	say(dst, "L'ATELIER", x0+5, 457, 18, true, 0, rgb(0xffffff))
	roundRect(dst, cx+40, 440, 250, 34, 10, rgb(0x8a5a2a))
	say(dst, "LA SCIERIE", cx+165, 457, 18, true, 0, rgb(0xfff1c4))
	// le magasin : un carrelage gris, une bande orange
	roundRect(dst, 110, 1030, cx-160, 430, 30, rgb(0x5a5a5a))
	roundRect(dst, 120, 1040, cx-180, 410, 26, rgb(0xe4e4e0))
	for x := 140.0; x < cx-60; x += 80 {
		line(dst, x, 1042, x, 1448, 1, rgba(0x9a9a9a, 0.4))
	}
	rect(dst, 120, 1040, cx-180, 16, rgb(bricoOrange))
	// la cour des matériaux : du gravier, une clôture à gauche, deux voies, la guérite
	yx0, yx1 := cx-20, br.X+40
	rect(dst, yx0, 950, yx1-yx0, 550, rgb(0xb8b0a0))
	for k := 0; k < 160; k++ {
		x := yx0 + hash2(k, 1, 71)*(p.W-yx0)
		y := 960 + hash2(k, 2, 72)*530
		circle(dst, x, y, 2+3*hash2(k, 3, 73), rgba(0x8a8070, 0.5))
	}
	for y := 950.0; y <= 1500; y += 36 { // (la clôture grillagée)
		line(dst, yx0, y, yx0, y+36, 4, rgb(0x6a6e72))
		line(dst, yx0-8, y, yx0+8, y+18, 1, rgba(0x6a6e72, 0.6))
	}
	ux := sim.BricoUTurnX()
	asph, mark := rgb(0x4a4a4e), rgba(0xffffff, 0.8)
	for _, ly := range []float64{sim.BricoLaneUp, sim.BricoLaneDn} {
		rect(dst, ux-60, ly-50, yx1-ux+60, 100, asph)
	}
	rect(dst, ux-60, sim.BricoLaneUp, 120, sim.BricoLaneDn-sim.BricoLaneUp, asph) // (le demi-tour)
	for x := ux + 120; x < yx1; x += 200 {                                        // (les flèches : on charge vers la droite, on arrive vers la gauche)
		polygon(dst, []V{{X: x, Y: sim.BricoLaneUp - 8}, {X: x + 40, Y: sim.BricoLaneUp - 8}, {X: x + 40, Y: sim.BricoLaneUp - 18}, {X: x + 64, Y: sim.BricoLaneUp}, {X: x + 40, Y: sim.BricoLaneUp + 18}, {X: x + 40, Y: sim.BricoLaneUp + 8}, {X: x, Y: sim.BricoLaneUp + 8}}, mark)
		polygon(dst, []V{{X: x + 64, Y: sim.BricoLaneDn - 8}, {X: x + 24, Y: sim.BricoLaneDn - 8}, {X: x + 24, Y: sim.BricoLaneDn - 18}, {X: x, Y: sim.BricoLaneDn}, {X: x + 24, Y: sim.BricoLaneDn + 18}, {X: x + 24, Y: sim.BricoLaneDn + 8}, {X: x + 64, Y: sim.BricoLaneDn + 8}}, mark)
	}
	// la guérite : une cabane, une barrière levée ou baissée
	gb := sim.BricoGuerite()
	roundRect(dst, gb.X, gb.Y, gb.W, gb.H, 12, rgb(bricoOrange))
	rect(dst, gb.X+16, gb.Y+20, gb.W-32, 46, rgb(0xbfe3f5))
	rect(dst, gb.X-8, gb.Y-12, gb.W+16, 20, rgb(0x3a3a3a))
	say(dst, "GUÉRITE", gb.C().X, gb.Y+90, 17, true, 0, rgb(0xffffff))
	bx := sim.BricoGueriteX() + 90
	up := false
	for _, c := range p.Brico.Cars {
		if c.State == 5 && c.Pos.X < bx+200 {
			up = true
		}
	}
	rect(dst, bx-8, sim.BricoLaneUp-70, 16, 40, rgb(0x3a3a3a))
	if up {
		for k := 0; k < 6; k++ {
			c := []uint32{0xe74c3c, 0xffffff}[k%2]
			line(dst, bx, sim.BricoLaneUp-60-float64(k)*18, bx, sim.BricoLaneUp-60-float64(k+1)*18, 8, rgb(c))
		}
	} else {
		for k := 0; k < 6; k++ {
			c := []uint32{0xe74c3c, 0xffffff}[k%2]
			line(dst, bx+float64(k)*18, sim.BricoLaneUp-60, bx+float64(k+1)*18, sim.BricoLaneUp-60, 8, rgb(c))
		}
	}
	roundRect(dst, ux+60, 940, 420, 44, 10, rgb(0x8a5a2a))
	say(dst, "COUR DES MATÉRIAUX", ux+270, 962, 22, true, 0, rgb(0xfff1c4))
	// la route, l'entrée du magasin, l'enseigne
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, rgb(0xd8d0c0))
	roundRect(dst, gx-210, 1470, 420, 46, 8, rgb(bricoOrange))
	say(dst, "BRICOLAGE", gx, 1493, 26, true, 0, rgb(0xffffff))
}

// drawBricoMachine : une machine de l'atelier (forge, établi d'outils, mélangeur de finitions) ou de la scierie.
func drawBricoMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	mx, my := b.X+b.W-80, b.Y+60
	switch s.ID {
	case "clous", "vis", "boulons": // la forge : un foyer rougeoyant, une enclume, un marteau qui frappe
		roundRect(dst, b.X+10, b.Y+80, b.W-20, b.H-80, 10, rgb(0x4a4a4e))
		roundRect(dst, b.X+20, b.Y+40, 110, 70, 10, rgb(0x5a3a2a))
		glow := 0.6
		if s.Working {
			glow = 0.75 + 0.25*math.Sin(t*9)
		}
		ellipse(dst, b.X+75, b.Y+56, 40, 12, rgba(0xff6a1a, glow))
		ellipse(dst, b.X+75, b.Y+54, 22, 6, rgba(0xffd23a, glow))
		polygon(dst, []V{{X: mx - 40, Y: my + 6}, {X: mx + 40, Y: my + 6}, {X: mx + 26, Y: my + 22}, {X: mx - 26, Y: my + 22}}, rgb(0x2a2a2e))
		rect(dst, mx-14, my+22, 28, 30, rgb(0x2a2a2e))
		a := -0.6
		if s.Working {
			a = -0.6 + 0.9*math.Abs(math.Sin(t*6))
		}
		hx, hy := mx+50, my-30
		ex, ey := hx-math.Cos(a)*50, hy+math.Sin(a)*50
		line(dst, hx, hy, ex, ey, 5, rgb(0x8a5a2a))
		rect(dst, ex-10, ey-8, 20, 16, rgb(0x5a5a5e))
	case "lasure", "peinture": // les finitions : un mélangeur, des pots
		roundRect(dst, b.X+10, b.Y+80, b.W-20, b.H-80, 10, rgb(0x6a7a8a))
		col := uint32(0x9a5a2a)
		if s.ID == "peinture" {
			col = 0xf2c230
		}
		roundRect(dst, mx-40, my-20, 80, 60, 10, rgb(0xc8ccd0))
		ellipse(dst, mx, my-20, 40, 10, rgb(col))
		a := 0.0
		if s.Working {
			a = t * 8
		}
		line(dst, mx, my-60, mx, my-20, 4, rgb(0x5a5a5e))
		line(dst, mx-16*math.Cos(a), my-20, mx+16*math.Cos(a), my-20, 4, rgb(0x5a5a5e))
		for k := 0; k < 3; k++ {
			x := b.X + 40 + float64(k)*36
			roundRect(dst, x-14, b.Y+58, 28, 30, 5, rgb(0xd8dce0))
			rect(dst, x-14, b.Y+66, 28, 10, rgb(col))
		}
	case "planches", "tasseaux", "lames", "piquets", "linteaux": // la scierie : une scie circulaire, une grume
		roundRect(dst, b.X+10, b.Y+80, b.W-20, b.H-80, 10, rgb(0x5a6a4a))
		roundRect(dst, b.X, b.Y+70, b.W, 24, 6, rgb(0x8a9a7a))
		a := 0.0
		if s.Working {
			a = t * 20
		}
		circle(dst, mx, my+10, 34, rgb(0xb8bcc0))
		for k := 0; k < 12; k++ {
			aa := a + float64(k)*math.Pi/6
			circle(dst, mx+math.Cos(aa)*34, my+10+math.Sin(aa)*34, 4, rgb(0x8a8e92))
		}
		circle(dst, mx, my+10, 8, rgb(0x5a5a5e))
		wood := rgb(0xc8a070)
		if len(s.Inputs) > 0 {
			if c, ok := map[sim.Item]uint32{sim.BoisPin: 0xe0c08a, sim.BoisChataignier: 0xa87a4a, sim.BoisChene: 0x8a6a3a}[s.Inputs[0]]; ok {
				wood = rgb(c)
			}
		}
		d := 0.0
		if s.Working {
			d = math.Mod(t*30, 60)
		}
		roundRect(dst, b.X+20+d, b.Y+46, 120, 28, 12, wood)
		ellipse(dst, b.X+20+d, b.Y+60, 8, 14, shadeC(wood, 0.8))
	default: // les outils : un établi, un étau, des outils accrochés
		rect(dst, b.X+20, b.Y+90, 10, b.H-90, rgb(0x5a3a2a))
		rect(dst, b.X+b.W-30, b.Y+90, 10, b.H-90, rgb(0x5a3a2a))
		roundRect(dst, b.X, b.Y+66, b.W, 30, 6, rgb(0xa87a4a))
		roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xc89a6a))
		rect(dst, b.X+20, b.Y-10, b.W-40, 60, rgb(0x8a8e92)) // (le panneau à outils)
		for k := 0; k < 6; k++ {
			circle(dst, b.X+36+float64(k)*(b.W-72)/5, b.Y+4, 3, rgb(0x5a5a5e))
		}
		drawItem(dst, s.Item, mx, b.Y+20, 18)
		rect(dst, mx-30, my, 60, 10, rgb(0x4a4a4e))
		d := 0.0
		if s.Working {
			d = math.Sin(t*5) * 4
		}
		rect(dst, mx-24+d, my-14, 10, 16, rgb(0x4a4a4e))
		rect(dst, mx+14-d, my-14, 10, 16, rgb(0x4a4a4e))
	}
	for k, in := range s.Inputs { // ce qui attend sur la machine
		if s.Buf[in] > 0 {
			drawItem(dst, in, b.X+36+float64(k)*40, b.Y+b.H-30, 14)
		}
	}
	drawItem(dst, s.Item, b.X+46, b.Y+24, 22)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+14, b.Y+12, 15, true, 0, rgb(0xffffff))
	}
}

// drawBricoRack : un rack de la cour (de grandes étagères d'acier bleu et orange, les matériaux empilés).
func drawBricoRack(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 12, rgba(0x000000, 0.18))
	for _, x := range []float64{b.X, b.X + b.W/2 - 6, b.X + b.W - 12} {
		rect(dst, x, b.Y-40, 12, b.H+40, rgb(0x2a5a9a))
	}
	for k := 0; k < 3; k++ {
		rect(dst, b.X, b.Y-30+float64(k)*(b.H/2), b.W, 10, rgb(bricoOrange))
	}
	// les matériaux : une pile par étage, selon le stock
	per := max(1, s.StockMax/3)
	for k := 0; k < 3; k++ {
		n := min(per, s.Stock-k*per)
		if n <= 0 {
			break
		}
		y := b.Y + b.H - 18 - float64(k)*(b.H/2)
		for j := 0; j < min(n, 8); j++ {
			drawItem(dst, s.Item, b.X+30+float64(j)*32, y-12, 15)
		}
	}
	roundRect(dst, b.C().X-60, b.Y+b.H+6, 120, 26, 6, rgb(0xfff8e6))
	say(dst, itoa(s.Stock)+" / "+itoa(s.StockMax), b.C().X, b.Y+b.H+19, 16, true, 0, rgb(0x4a3a20))
	if s.Stock == 0 {
		roundRect(dst, b.C().X-34, b.Y-70, 68, 26, 6, rgb(0xe74c3c))
		say(dst, "VIDE", b.C().X, b.Y-57, 17, true, 0, rgb(0xffffff))
	}
}

// drawCourCar : une voiture break de la cour (le coffre ouvert, ce qu'elle a chargé sur la galerie) ; quand on
// charge, le conducteur est dehors, à côté.
func drawCourCar(dst *ebiten.Image, c *sim.CourCar, t float64) {
	x, y := c.Pos.X, c.Pos.Y
	fx := 1.0
	if c.State <= 1 {
		fx = -1
	}
	col := carColors[(c.Look/7)%len(carColors)]
	lk := lookFrom(c.Look)
	bump := 0.0
	if c.Moving {
		bump = math.Abs(math.Sin(t*18)) * 1.2
	}
	ellipse(dst, x, y+2, 76, 11, rgba(0x000000, 0.25))
	roundRect(dst, x-74, y-40-bump, 148, 32, 12, rgb(col))
	roundRect(dst, x-56-fx*8, y-66-bump, 112, 30, 10, rgb(col))
	for k := 0; k < 3; k++ {
		roundRect(dst, x-46-fx*8+float64(k)*32, y-61-bump, 26, 20, 5, rgb(0xbfe3f5))
	}
	// la galerie : ce qui est chargé (planches, piquets…)
	load := c.Load()
	rect(dst, x-56, y-72-bump, 112, 5, rgb(0x2a2a2a))
	for k := 0; k < min(len(load), 10); k++ {
		drawItem(dst, load[k], x-44+float64(k%5)*22, y-82-bump-float64(k/5)*12, 11)
	}
	out := c.State == 3 || c.LoadT > 0
	if !out {
		hx := x + fx*24
		circle(dst, hx, y-52-bump, 8, rgb(lk.skin))
		ellipse(dst, hx, y-58-bump, 8, 4, rgb(lk.hair))
	}
	circle(dst, x+fx*70, y-28-bump, 5, rgb(0xfff3b0))
	circle(dst, x-fx*71, y-28-bump, 4, rgb(0xe74c3c))
	for _, wx := range []float64{-46, 46} {
		circle(dst, x+wx, y-8, 14, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
	if out { // le conducteur charge : il va et vient entre le rack et le coffre
		ph := math.Abs(math.Sin(t * 2.5))
		pos := V{X: x - 30 + 10*ph, Y: y - 60 - 40*ph}
		var carry []sim.Item
		if ph > 0.5 && len(c.Wants) > 0 {
			for _, w := range c.Wants {
				if w.Got < w.N {
					carry = []sim.Item{w.It}
				}
			}
		}
		drawPerson(dst, pos, V{Y: -1}, t, true, lk, carry)
	}
	if c.Mood == 2 {
		say(dst, "!", x, y-110, 26, true, 0, rgb(0xe74c3c))
	}
}

// bricoDrawables : les voitures de la cour, le gardien de la guérite, le train derrière la réserve.
func (g *game) bricoDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	for _, c := range p.Brico.Cars {
		c := c
		ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y + 10, fn: func() { drawCourCar(dst, c, t) }})
	}
	if g.sim.Levels["bricolage.guerite"] > 0 {
		gb := sim.BricoGuerite()
		ds = append(ds, drawable{x: gb.C().X, y: gb.Y + 40, fn: func() {
			lk := lookFrom(4242)
			lk.shirt, lk.pants = bricoOrange, 0x3a3a4a
			drawPerson(dst, V{X: gb.C().X, Y: gb.Y + 46}, V{Y: 1}, 0, false, lk, nil)
		}})
	}
	tr := &p.Brico.Train
	if tr.State >= 5 && tr.State <= 7 {
		x := tr.X
		moving := tr.State != 6
		cars := g.sim.BricoTrainCars()
		items := bricoTrainItems(p)
		ds = append(ds, drawable{x: x, y: sim.BricoTrainY + 40, fn: func() { drawTrainStyle(dst, x, sim.BricoTrainY, cars, items, moving, t, bricoStyle) }})
	}
	return ds
}

// bricoTrainItems : (dessin) ce que porte le train : des lingots de fer (et, pour les meubles, de cuivre et d'or).
func bricoTrainItems(p *sim.Place) []sim.Item {
	var its []sim.Item
	for _, it := range sim.MeubMetals {
		for k := 0; k < p.Brico.Train.Cargo[it] && len(its) < 70; k++ {
			its = append(its, it)
		}
	}
	return its
}

// mineBricoGround : (à la mine) la troisième voie et son quai.
func (g *game) mineBricoGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	if g.sim.Place("bricolage") == nil || !g.sim.Owns("bricolage") {
		return
	}
	y := sim.MineTrain3Y
	bijTrack(dst, tl.X-40, br.X+40, y)
	sx := sim.MineBricoStop() - 900
	rect(dst, sx-500, y-62, 1300, 12, rgb(0xf2d34a))
	roundRect(dst, sx-190, y-150, 380, 60, 12, rgb(0x2f6a3a))
	roundRect(dst, sx-184, y-144, 368, 48, 10, rgb(0xfff1c4))
	say(dst, "Train du bricolage", sx, y-120, 22, true, 0, rgb(0x2f6a3a))
}

// mineBricoDrawables : (à la mine) le train du bricolage à quai.
func (g *game) mineBricoDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	tr, b := p.MineBricoTrain()
	if tr == nil {
		return ds
	}
	x := tr.X
	moving := tr.State != 2
	cars := g.sim.BricoTrainCars()
	items := bricoTrainItems(b)
	t := g.t
	return append(ds, drawable{x: x, y: sim.MineTrain3Y + 40, fn: func() { drawTrainStyle(dst, x, sim.MineTrain3Y, cars, items, moving, t, bricoStyle) }})
}

// drawItemBrico : les icônes du bricolage (faux si ce n'en est pas une).
func drawItemBrico(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.BoisPin || it > sim.PeintureMaison {
		return false
	}
	steel, dark := rgb(0xa8aeb4), rgb(0x5a5f66)
	wood := rgb(0xc89a6a)
	if c, ok := bricoWood[it]; ok {
		wood = rgb(c)
	}
	switch it {
	case sim.BoisPin: // une grume de pin : l'écorce rousse, les cernes clairs
		roundRect(dst, x-r*0.9, y-r*0.4, r*1.8, r*0.8, r*0.4, rgb(0xa0623a))
		ellipse(dst, x+r*0.7, y, r*0.3, r*0.4, wood)
		ring(dst, x+r*0.7, y, r*0.2, r*0.04, rgb(0xb88a5a))
	case sim.PlanchePin, sim.LameTerrasse: // des planches empilées (les lames : rainurées)
		for k := 0; k < 3; k++ {
			yy := y - r*0.45 + float64(k)*r*0.32
			roundRect(dst, x-r*0.95, yy, r*1.9, r*0.28, r*0.06, shadeC(wood, 1-0.08*float64(k)))
			if it == sim.LameTerrasse {
				line(dst, x-r*0.85, yy+r*0.14, x+r*0.85, yy+r*0.14, r*0.03, shadeC(wood, 0.7))
			}
		}
	case sim.Tasseau: // trois tasseaux en botte
		for k := 0; k < 3; k++ {
			rect(dst, x-r*0.9, y-r*0.36+float64(k)*r*0.26, r*1.8, r*0.2, shadeC(wood, 1-0.1*float64(k)))
		}
		rect(dst, x-r*0.2, y-r*0.45, r*0.12, r*0.9, rgb(0xc0392b))
	case sim.PiquetCloture: // un piquet taillé en pointe
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.9}, {X: x + r*0.25, Y: y - r*0.9}, {X: x + r*0.25, Y: y + r*0.5}, {X: x, Y: y + r*0.95}, {X: x - r*0.25, Y: y + r*0.5}}, wood)
		rect(dst, x-r*0.25, y-r*0.9, r*0.5, r*0.12, shadeC(wood, 0.75))
	case sim.Linteau: // une grosse poutre de chêne
		roundRect(dst, x-r*0.95, y-r*0.35, r*1.9, r*0.7, r*0.08, wood)
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.8, y-r*0.18+float64(k)*r*0.18, x+r*0.8, y-r*0.16+float64(k)*r*0.18, r*0.03, shadeC(wood, 0.75))
		}
	case sim.Clous: // des clous en vrac
		for k := 0; k < 3; k++ {
			dx := (float64(k) - 1) * r * 0.45
			line(dst, x+dx, y-r*0.6, x+dx+r*0.1, y+r*0.7, r*0.1, steel)
			ellipse(dst, x+dx, y-r*0.62, r*0.18, r*0.07, dark)
		}
	case sim.Vis: // une vis : la tête cruciforme, le filet
		circle(dst, x, y-r*0.6, r*0.28, steel)
		line(dst, x-r*0.15, y-r*0.6, x+r*0.15, y-r*0.6, r*0.06, dark)
		line(dst, x, y-r*0.75, x, y-r*0.45, r*0.06, dark)
		polygon(dst, []V{{X: x - r*0.12, Y: y - r*0.35}, {X: x + r*0.12, Y: y - r*0.35}, {X: x, Y: y + r*0.85}}, steel)
		for k := 0; k < 4; k++ {
			yy := y - r*0.25 + float64(k)*r*0.25
			line(dst, x-r*0.1, yy, x+r*0.1, yy+r*0.08, r*0.04, dark)
		}
	case sim.Boulons: // un boulon et son écrou hexagonal
		var hex []V
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			hex = append(hex, V{X: x - r*0.3 + math.Cos(a)*r*0.4, Y: y - r*0.3 + math.Sin(a)*r*0.4})
		}
		rect(dst, x-r*0.4, y-r*0.38, r*1.2, r*0.16, steel)
		polygon(dst, hex, dark)
		circle(dst, x-r*0.3, y-r*0.3, r*0.14, steel)
		var hex2 []V
		for k := 0; k < 6; k++ {
			a := float64(k)*math.Pi/3 + 0.5
			hex2 = append(hex2, V{X: x + r*0.45 + math.Cos(a)*r*0.32, Y: y + r*0.45 + math.Sin(a)*r*0.32})
		}
		polygon(dst, hex2, steel)
		circle(dst, x+r*0.45, y+r*0.45, r*0.12, dark)
	case sim.Marteau: // un marteau : manche de frêne, tête d'acier
		line(dst, x-r*0.6, y+r*0.8, x+r*0.2, y-r*0.4, r*0.18, rgb(0xd8b07a))
		polygon(dst, []V{{X: x - r*0.2, Y: y - r*0.8}, {X: x + r*0.6, Y: y - r*0.3}, {X: x + r*0.4, Y: y - r*0.05}, {X: x - r*0.4, Y: y - r*0.55}}, dark)
	case sim.Tournevis: // un tournevis : manche de hêtre, tige d'acier
		line(dst, x-r*0.1, y-r*0.9, x+r*0.05, y+r*0.1, r*0.1, steel)
		roundRect(dst, x-r*0.18, y+r*0.05, r*0.4, r*0.85, r*0.15, rgb(0xd8a86a))
		rect(dst, x-r*0.18, y+r*0.25, r*0.4, r*0.1, rgb(0xc0392b))
	case sim.ScieOutil: // une scie égoïne : la lame dentée, la poignée
		polygon(dst, []V{{X: x - r*0.95, Y: y - r*0.05}, {X: x + r*0.35, Y: y - r*0.45}, {X: x + r*0.35, Y: y + r*0.25}, {X: x - r*0.95, Y: y + r*0.2}}, steel)
		for k := 0; k < 7; k++ {
			xx := x - r*0.9 + float64(k)*r*0.18
			polygon(dst, []V{{X: xx, Y: y + r*0.2}, {X: xx + r*0.09, Y: y + r*0.34}, {X: xx + r*0.18, Y: y + r*0.22}}, dark)
		}
		roundRect(dst, x+r*0.3, y-r*0.55, r*0.6, r*0.9, r*0.2, rgb(0xd8a86a))
		roundRect(dst, x+r*0.45, y-r*0.35, r*0.3, r*0.45, r*0.1, rgb(0x6a4a2a))
	case sim.Pelle: // une pelle : manche, poignée en T, fer arrondi
		line(dst, x, y-r*0.95, x, y+r*0.2, r*0.12, rgb(0xd8b07a))
		line(dst, x-r*0.22, y-r*0.95, x+r*0.22, y-r*0.95, r*0.12, rgb(0xd8b07a))
		polygon(dst, []V{{X: x - r*0.35, Y: y + r*0.15}, {X: x + r*0.35, Y: y + r*0.15}, {X: x + r*0.3, Y: y + r*0.75}, {X: x, Y: y + r*0.95}, {X: x - r*0.3, Y: y + r*0.75}}, dark)
	case sim.Hache: // une hache : manche courbe, fer à tranchant brillant
		line(dst, x-r*0.4, y+r*0.9, x+r*0.1, y-r*0.8, r*0.16, rgb(0xd8b07a))
		polygon(dst, []V{{X: x - r*0.05, Y: y - r*0.75}, {X: x + r*0.65, Y: y - r*0.95}, {X: x + r*0.75, Y: y - r*0.2}, {X: x + r*0.05, Y: y - r*0.4}}, dark)
		line(dst, x+r*0.65, y-r*0.95, x+r*0.75, y-r*0.2, r*0.08, steel)
	case sim.Lasure, sim.PeintureMaison: // un pot : couvercle, anse, l'étiquette colorée
		col := rgb(0x9a5a2a)
		if it == sim.PeintureMaison {
			col = rgb(0xf2c230)
		}
		roundRect(dst, x-r*0.6, y-r*0.55, r*1.2, r*1.3, r*0.12, rgb(0xd0d4d8))
		ellipse(dst, x, y-r*0.55, r*0.6, r*0.16, dark)
		rect(dst, x-r*0.6, y-r*0.2, r*1.2, r*0.55, col)
		line(dst, x-r*0.55, y-r*0.5, x, y-r*0.95, r*0.05, dark)
		line(dst, x, y-r*0.95, x+r*0.55, y-r*0.5, r*0.05, dark)
		if it == sim.PeintureMaison { // (une coulure)
			circle(dst, x+r*0.3, y-r*0.5, r*0.1, col)
		}
	}
	return true
}
