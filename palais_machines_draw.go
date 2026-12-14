package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le Palais des Douceurs, étape 2 : les dessins pastel (rien ici ne compte pour la simulation).
// Chaque machine a un auvent rayé de la couleur de son espace (son nom est peint dessus) et un
// comptoir carrelé ; dessus, selon l'espace :
//   - Confitures : un grand chaudron en cuivre, la confiture qui bout, une cuillère en bois ;
//   - Bonbons : une machine à boule de verre pleine de bonbons (barbe à papa : la cuve qui
//     tourne ; caramels, nougat, pommes d'amour : un chaudron de caramel) ;
//   - Chocolats : une table en marbre, le bol de chocolat qu'on tempère et une petite fontaine ;
//   - Pâtes de fruits : un chaudron et le cadre où la pâte sèche, découpée en cubes sucrés.
// À droite, sous une cloche de verre, ce que la machine fabrique.

// palaisMachineCol : le sol et l'auvent de chaque espace.
var palaisMachineCol = map[string][2]uint32{"confitures": {0xfff1f5, 0xf49ac1}, "bonbons": {0xf6f0ff, 0xb59cf0},
	"chocolats": {0xfff8ee, 0xc99a74}, "pates": {0xefFbf6, 0x7fd4b0}, "chewinggum": {0xeef8fc, 0x7cc8e8}}

// palaisAwning : un auvent rayé (blanc et la couleur de l'espace), festonné.
func palaisAwning(dst *ebiten.Image, x0, x1, y0, y1 float64, col uint32) {
	roundRect(dst, x0+6, y0+8, x1-x0, y1-y0+8, 6, rgba(0x000000, 0.12))
	rect(dst, x0, y0, x1-x0, y1-y0, rgb(0xfffafc))
	n := math.Max(3, math.Round((x1-x0)/28))
	w := (x1 - x0) / n
	for k := 0.0; k < n; k++ {
		x := x0 + k*w
		if int(k)%2 == 0 {
			rect(dst, x, y0, w, y1-y0, rgb(col))
		}
		c := rgb(0xfffafc)
		if int(k)%2 == 0 {
			c = rgb(col)
		}
		ellipse(dst, x+w/2, y1, w/2, 9, c) // (les festons)
	}
	rect(dst, x0-4, y0-6, x1-x0+8, 8, shade(col, 0.8)) // (la barre)
	rect(dst, x0, y0+2, x1-x0, 3, rgba(0xffffff, 0.35))
}

// palaisCloche : le produit, sous une cloche de verre posée sur un plateau.
func palaisCloche(dst *ebiten.Image, it sim.Item, x, y float64) {
	ellipse(dst, x, y, 36, 9, rgb(0xd9c8d2))
	ellipse(dst, x, y-2, 34, 7, rgb(0xffffff))
	drawItem(dst, it, x, y-24, 17)
	ellipse(dst, x, y-24, 30, 26, rgba(0xffffff, 0.28))
	ellipse(dst, x-12, y-36, 6, 10, rgba(0xffffff, 0.7))
	circle(dst, x, y-52, 5, rgb(0xd9c8d2))
}

// palaisCauldron : un chaudron de cuivre sur son réchaud, rempli de fill ; la cuillère tourne
// et la confiture bout quand la machine travaille.
func palaisCauldron(dst *ebiten.Image, x, yb, rx float64, fill uint32, work bool, t float64) {
	cop := uint32(0xd07a45)
	// le réchaud et ses flammes
	roundRect(dst, x-rx*0.8, yb-16, rx*1.6, 16, 4, rgb(0x7a6a72))
	if work {
		for k := -2; k <= 2; k++ {
			h := 9 + 4*math.Sin(t*14+float64(k)*1.7)
			fx := x + float64(k)*rx*0.3
			polygon(dst, []V{{X: fx - 6, Y: yb - 14}, {X: fx + 6, Y: yb - 14}, {X: fx, Y: yb - 14 - h}}, rgb(0xff9a3c))
			polygon(dst, []V{{X: fx - 3, Y: yb - 14}, {X: fx + 3, Y: yb - 14}, {X: fx, Y: yb - 14 - h*0.6}}, rgb(0xffe066))
		}
	}
	// les anses, la panse, le bord
	ring(dst, x-rx-2, yb-50, 8, 3.5, shade(cop, 0.7))
	ring(dst, x+rx+2, yb-50, 8, 3.5, shade(cop, 0.7))
	ellipse(dst, x, yb-42, rx, 30, rgb(cop))
	rect(dst, x-rx, yb-66, rx*2, 24, rgb(cop))
	line(dst, x-rx+2, yb-50, x+rx-2, yb-50, 3, shade(cop, 0.82))
	ellipse(dst, x-rx*0.55, yb-46, rx*0.16, 16, rgba(0xffd9b8, 0.55))
	ellipse(dst, x, yb-66, rx, 13, shade(cop, 0.72))
	ellipse(dst, x, yb-66, rx-6, 9, rgb(fill))
	ellipse(dst, x-rx*0.3, yb-68, rx*0.3, 3, rgba(0xffffff, 0.3))
	if work { // des bulles
		for k := 0; k < 4; k++ {
			ph := math.Mod(t*1.3+float64(k)*0.27, 1)
			bx := x + (float64(k)-1.5)*rx*0.4
			circle(dst, bx, yb-66, 2+4*ph, shade(fill, 1.15))
			ring(dst, bx, yb-66, 2+4*ph, 1.2, rgba(0xffffff, 0.5*(1-ph)))
		}
		for k := 0; k < 2; k++ { // et la vapeur
			ph := math.Mod(t*0.6+float64(k)/2, 1)
			circle(dst, x+math.Sin(ph*6+float64(k))*8, yb-80-ph*44, 7+ph*9, rgba(0xffffff, 0.55*(1-ph)))
		}
	}
	// la cuillère en bois
	a := -0.9
	if work {
		a += 0.35 * math.Sin(t*3)
	}
	sx, sy := x+rx*0.25, yb-66
	line(dst, sx, sy, sx+math.Cos(a)*rx*0.9, sy+math.Sin(a)*rx*0.9, 5, rgb(0xb98550))
	ellipse(dst, sx, sy+2, 6, 3, rgb(0xa0703f))
}

// palaisGumball : une machine à boule de verre pleine de bonbons, une manivelle qui tourne.
func palaisGumball(dst *ebiten.Image, x, yb, r float64, it sim.Item, col uint32, work bool, t float64) {
	lil := uint32(0x9b7be0)
	roundRect(dst, x-r*0.9, yb-34, r*1.8, 34, 8, rgb(lil))
	rect(dst, x-r*0.9, yb-34, r*1.8, 5, shade(lil, 1.2))
	roundRect(dst, x-10, yb-26, 20, 16, 4, rgb(0x5e4a96)) // (la trappe)
	if work {
		drawItem(dst, it, x, yb-18, 7)
	}
	// la manivelle
	a := 0.0
	if work {
		a = t * 4
	}
	cx, cy := x+r*0.9+6, yb-20
	circle(dst, cx, cy, 6, rgb(0xe0d6f6))
	line(dst, cx, cy, cx+math.Cos(a)*12, cy+math.Sin(a)*12, 4, rgb(0xe0d6f6))
	circle(dst, cx+math.Cos(a)*12, cy+math.Sin(a)*12, 4, rgb(0xff8fb8))
	// la boule de verre et ses bonbons
	gy := yb - 34 - r
	rect(dst, x-r*0.45, yb-40, r*0.9, 8, rgb(0x7d62c8))
	circle(dst, x, gy, r, rgba(0xffffff, 0.45))
	pal := []uint32{col, 0xff8fb8, 0xffe066, 0x8fd9c0, 0xb59cf0, 0xffffff}
	k := 0
	for row := 0.0; row < 4; row++ {
		yy := gy + r*0.7 - row*r*0.3
		half := math.Sqrt(math.Max(0, r*r-(yy-gy)*(yy-gy))) - 6
		for xx := x - half; xx <= x+half; xx += 10 {
			j := 0.0
			if work {
				j = math.Sin(t*9+float64(k)) * 1.5
			}
			circle(dst, xx, yy+j, 4.5, rgb(pal[k%len(pal)]))
			k++
		}
	}
	ring(dst, x, gy, r, 2.5, rgba(0xffffff, 0.8))
	ellipse(dst, x-r*0.4, gy-r*0.4, r*0.18, r*0.3, rgba(0xffffff, 0.7))
	ellipse(dst, x, gy-r, r*0.45, 6, rgb(lil))
	circle(dst, x, gy-r-6, 5, rgb(0xff8fb8))
}

// palaisCottonCandy : la cuve de la barbe à papa ; le nuage rose tourne quand elle travaille.
func palaisCottonCandy(dst *ebiten.Image, x, yb, r float64, work bool, t float64) {
	roundRect(dst, x-r*0.5, yb-30, r, 30, 6, rgb(0x9b7be0))
	ellipse(dst, x, yb-36, r, 14, rgb(0xd7ccf2))
	ellipse(dst, x, yb-38, r-6, 10, rgb(0xf6f0ff))
	n := 7
	for k := 0; k < n; k++ {
		a := float64(k) / float64(n) * 2 * math.Pi
		if work {
			a += t * 3
		}
		circle(dst, x+math.Cos(a)*r*0.45, yb-52+math.Sin(a)*8, r*0.32, rgba(0xffb6dc, 0.85))
	}
	circle(dst, x, yb-58, r*0.4, rgb(0xffc8e4))
	line(dst, x+r*0.2, yb-58, x+r*0.8, yb-100, 4, rgb(0xf6efe0)) // (le bâton qui attend)
	circle(dst, x+r*0.8, yb-104, 12, rgb(0xffb6dc))
	circle(dst, x+r*0.8+7, yb-108, 9, rgb(0xffc8e4))
}

// palaisChocoBowl : le bol en inox où l'on tempère le chocolat.
func palaisChocoBowl(dst *ebiten.Image, x, yb, rx float64, col uint32, work bool, t float64) {
	ellipse(dst, x, yb-20, rx, 22, rgb(0xb9c2cc))
	ellipse(dst, x, yb-34, rx, 12, rgb(0xdfe6ec))
	ellipse(dst, x, yb-34, rx-6, 8, rgb(col))
	a := 0.0
	if work {
		a = t * 2.5
	}
	for k := 0; k < 3; k++ { // le chocolat qui tourne
		b := a + float64(k)*2.1
		ellipse(dst, x+math.Cos(b)*rx*0.4, yb-34+math.Sin(b)*3, rx*0.18, 2, rgba(0xffffff, 0.22))
	}
	ellipse(dst, x-rx*0.5, yb-22, rx*0.15, 10, rgba(0xffffff, 0.5))
	// la spatule
	line(dst, x+rx*0.3, yb-36, x+rx*0.3+math.Cos(a)*4+18, yb-74, 4, rgb(0xff8fb8))
}

// palaisFountain : une petite fontaine à chocolat (trois étages) ; il coule quand elle travaille.
func palaisFountain(dst *ebiten.Image, x, yb float64, work bool, t float64) {
	ch, dark := rgb(0x7a4a2a), rgb(0x5a3220)
	ellipse(dst, x, yb-8, 30, 9, rgb(0xb9c2cc))
	ellipse(dst, x, yb-11, 26, 6, ch)
	rect(dst, x-4, yb-100, 8, 92, rgb(0xdfe6ec))
	for i, w := range []float64{24, 17, 10} {
		y := yb - 40 - float64(i)*24
		ellipse(dst, x, y+3, w+2, 6, rgb(0xb9c2cc))
		ellipse(dst, x, y, w, 5, ch)
		if work { // les rideaux de chocolat
			for k := -1.0; k <= 1; k += 0.5 {
				lx := x + k*w
				ph := math.Mod(t*2+k, 1)
				line(dst, lx, y+3, lx, y+20, 3, rgba(0x6b3a22, 0.9))
				circle(dst, lx, y+6+ph*16, 2.2, dark)
			}
		}
	}
	circle(dst, x, yb-104, 5, ch)
}

// palaisFrame : le cadre de bois où la pâte de fruits sèche, découpée en cubes sucrés.
func palaisFrame(dst *ebiten.Image, x, yb, w float64, col uint32) {
	roundRect(dst, x-w/2, yb-34, w, 30, 4, rgb(0xb98550))
	rect(dst, x-w/2+4, yb-30, w-8, 22, rgb(col))
	for gx := x - w/2 + 4 + 14; gx < x+w/2-4; gx += 14 {
		line(dst, gx, yb-30, gx, yb-8, 1.5, rgba(0xffffff, 0.55))
	}
	line(dst, x-w/2+4, yb-19, x+w/2-4, yb-19, 1.5, rgba(0xffffff, 0.55))
	for k := 0; k < 9; k++ {
		circle(dst, x-w/2+9+math.Mod(float64(k)*17, w-16), yb-27+float64(k%3)*7, 1.6, rgba(0xffffff, 0.9))
	}
}

// drawPalaisMachine : une machine du palais (voir l'en-tête).
func drawPalaisMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	if cam.iso {
		upright(b.C().X, b.Y+b.H, func() { drawPalaisMachineFlat(dst, s, t) })
		return
	}
	drawPalaisMachineFlat(dst, s, t)
}

func drawPalaisMachineFlat(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cs := palaisMachineCol[s.Team]
	floor, col := cs[0], cs[1]
	work := s.Working
	fill, ok := palaisItemCol[s.Item]
	if c, ok2 := sapoTaste[s.Item]; ok2 {
		fill, ok = c, true // (les chewing-gums)
	}
	if !ok {
		fill = col
	}
	// le comptoir carrelé (en marbre chez les chocolatiers)
	ellipse(dst, b.C().X+8, b.Y+b.H+2, b.W*0.55, 12, rgba(0x000000, 0.16))
	top := b.Y + 18.0
	if s.Team == "chocolats" {
		roundRect(dst, b.X, top, b.W, b.H-18, 10, rgb(0xf4f2f0))
		for k := 0; k < 4; k++ { // les veines du marbre
			vx := b.X + 30 + float64(k)*b.W/4
			line(dst, vx, top+10, vx+30, top+50, 1.5, rgba(0x9a9aa8, 0.45))
			line(dst, vx+30, top+50, vx+12, top+90, 1.2, rgba(0x9a9aa8, 0.35))
		}
	} else {
		roundRect(dst, b.X, top, b.W, b.H-18, 10, rgb(floor))
		for x := b.X + 22; x < b.X+b.W-4; x += 22 {
			line(dst, x, top+4, x, b.Y+b.H-16, 1, rgba(col, 0.25))
		}
		for y := top + 22; y < b.Y+b.H-16; y += 22 {
			line(dst, b.X+4, y, b.X+b.W-4, y, 1, rgba(col, 0.25))
		}
	}
	rect(dst, b.X, top+4, 8, b.H-38, rgba(0xffffff, 0.5))
	roundRect(dst, b.X, b.Y+b.H-16, b.W, 16, 6, shade(col, 0.9))
	rect(dst, b.X+6, b.Y+b.H-12, b.W-12, 3, rgba(0xffffff, 0.35))
	yb := b.Y + b.H - 16
	W := b.W
	switch s.Team {
	case "confitures":
		palaisCauldron(dst, b.X+W*0.32, yb, math.Min(72, W*0.22), fill, work, t)
	case "bonbons":
		x := b.X + W*0.32
		switch s.Item {
		case sim.BarbePapa:
			palaisCottonCandy(dst, x, yb, math.Min(56, W*0.2), work, t)
		case sim.CaramelMou, sim.CaramelSale, sim.Nougat, sim.PommeAmour:
			c := uint32(0xc98a3a)
			if s.Item == sim.PommeAmour {
				c = 0xd81b2b
			} else if s.Item == sim.Nougat {
				c = 0xf3ead2
			}
			palaisCauldron(dst, x, yb, math.Min(62, W*0.2), c, work, t)
		default:
			palaisGumball(dst, x, yb, math.Min(40, W*0.15), s.Item, fill, work, t)
		}
	case "chocolats":
		palaisChocoBowl(dst, b.X+W*0.25, yb, math.Min(54, W*0.16), 0x6b3a22, work, t)
		palaisFountain(dst, b.X+W*0.54, yb, work, t)
	case "pates":
		palaisCauldron(dst, b.X+W*0.22, yb, math.Min(50, W*0.17), fill, work, t)
		if s.Item == sim.Pectine { // une cagette de pommes
			roundRect(dst, b.X+W*0.5-32, yb-30, 64, 28, 4, rgb(0xb98550))
			for k := 0; k < 4; k++ {
				drawItem(dst, sim.Pomme, b.X+W*0.5-22+float64(k)*15, yb-32+float64(k%2)*3, 9)
			}
		} else {
			palaisFrame(dst, b.X+W*0.51, yb, math.Min(84, W*0.26), fill)
		}
	case "chewinggum":
		if s.Item == sim.Chicle {
			palaisChicleOven(dst, b.X+W*0.3, yb, work, t)
		} else {
			palaisGumMixer(dst, b.X+W*0.32, yb, math.Min(52, W*0.17), fill, s.Item == sim.CGTutti, work, t)
		}
	}
	palaisCloche(dst, s.Item, b.X+W*0.8, yb-4)
	// l'auvent rayé, avec le nom de la machine (voir drawStation)
	palaisAwning(dst, b.X-10, b.X+b.W+10, b.Y-30, b.Y+12, col)
}

// drawPalaisVitrine : une vitrine du palais (un comptoir vitré sur un socle pastel).
func (g *game) drawPalaisVitrine(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	col := palaisZoneCol[s.Team]
	pale := palaisFloor[s.Team][1]
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 12, rgba(0x000000, 0.18))
	// le socle
	roundRect(dst, b.X, b.Y+34, b.W, b.H-34, 8, rgb(pale))
	roundRect(dst, b.X, b.Y+b.H-10, b.W, 10, 5, rgb(col))
	for x := b.X + 14; x < b.X+b.W-8; x += 18 {
		circle(dst, x, b.Y+38, 3, rgba(0xffffff, 0.8)) // (une frise de perles)
	}
	// la vitre et ses deux étages de douceurs
	roundRect(dst, b.X+2, b.Y-14, b.W-4, 50, 10, shade(pale, 0.96))
	roundRect(dst, b.X+6, b.Y-10, b.W-12, 42, 8, rgba(0xffffff, 0.45))
	line(dst, b.X+6, b.Y+12, b.X+b.W-6, b.Y+12, 2.5, rgba(col, 0.6))
	cols := max(1, int((b.W-20)/24))
	show := min(s.Stock, cols*2)
	if s.StockMax > cols*2 {
		show = int(math.Ceil(float64(s.Stock) / float64(s.StockMax) * float64(cols*2)))
	}
	for i := 0; i < show; i++ {
		c, l := i%cols, i/cols
		drawItem(dst, s.Item, b.X+24+float64(c)*24, b.Y+24-float64(l)*22, 11)
	}
	roundStroke(dst, b.X+2, b.Y-14, b.W-4, 50, 10, 3, rgb(col))
	line(dst, b.X+14, b.Y+30, b.X+34, b.Y-8, 3, rgba(0xffffff, 0.8))
	line(dst, b.X+26, b.Y+30, b.X+40, b.Y+4, 2, rgba(0xffffff, 0.65))
	for x := b.X + 10; x < b.X+b.W-6; x += 16 { // des festons sur le dessus
		circle(dst, x+4, b.Y-15, 5, rgb(col))
	}
	if s.Stock > cols*2 {
		roundRect(dst, b.X+b.W-30, b.Y-40, 40, 22, 7, rgba(0x2b2140, 0.85))
		say(dst, itoa(s.Stock), b.X+b.W-10, b.Y-29, 15, true, 0, rgb(0xffffff))
	}
	// l'étiquette de prix
	mult := g.sim.PriceMult()
	if q := g.sim.Place(s.PlaceID()); q != nil {
		mult = g.sim.PriceMultOf(q)
	}
	roundRect(dst, b.C().X-42, b.Y+42, 84, 22, 8, rgb(0xffffff))
	say(dst, money(sim.Items[s.Item].Price*mult), b.C().X, b.Y+53, 16, true, 0, shade(col, 0.6))
	if s.Stock == 0 && math.Mod(g.t, 1) < 0.6 {
		roundRect(dst, b.C().X-34, b.Y-46, 68, 26, 6, rgb(0xe74c3c))
		say(dst, "VIDE", b.C().X, b.Y-33, 17, true, 0, rgb(0xffffff))
	}
}

// palaisBunting : une guirlande de fanions pastel, accrochée de x0 à x1 (elle pend un peu).
func palaisBunting(dst *ebiten.Image, x0, x1, y float64) {
	pal := []uint32{0xf49ac1, 0xb59cf0, 0xffe066, 0x7fd4b0, 0xffb38a}
	sag := func(x float64) float64 { u := (x - x0) / (x1 - x0); return y + 22*4*u*(1-u) }
	for x := x0; x < x1; x += 20 {
		line(dst, x, sag(x), math.Min(x1, x+20), sag(math.Min(x1, x+20)), 2, rgba(0x8a6a7a, 0.7))
	}
	k := 0
	for x := x0 + 16; x < x1-16; x += 34 {
		yy := sag(x)
		polygon(dst, []V{{X: x - 11, Y: yy}, {X: x + 11, Y: yy}, {X: x, Y: yy + 22}}, rgb(pal[k%len(pal)]))
		k++
	}
}

// palaisDecorSpots : le décor debout du magasin, le long du mur du bas, à gauche des caisses.
func palaisDecorSpots() []V {
	var out []V
	last := sim.PalaisBX1 - 460 - 8*380 // (la dernière caisse, à gauche)
	for x := sim.PalaisBX0 + 260; x < last-120; x += 640 {
		out = append(out, V{X: x, Y: sim.PalaisFloorY1 - 40})
	}
	return out
}

// palaisDrawables : sucettes géantes, distributeurs, cupcakes et sucres d'orge (triés avec les clients).
func (g *game) palaisDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, tl, br V) []drawable {
	t := g.t
	for i, q := range palaisDecorSpots() {
		if q.X < tl.X-300 || q.X > br.X+300 || q.Y < tl.Y-300 || q.Y > br.Y+300 {
			continue
		}
		i, q := i, q
		ds = append(ds, drawable{x: q.X, y: q.Y, fn: func() {
			if cam.iso {
				upright(q.X, q.Y, func() { drawPalaisDecor(dst, i, q, t) })
				return
			}
			drawPalaisDecor(dst, i, q, t)
		}})
	}
	return ds
}

func drawPalaisDecor(dst *ebiten.Image, i int, q V, t float64) {
	x, y := q.X, q.Y
	ellipse(dst, x+6, y+2, 58, 14, rgba(0x000000, 0.14))
	switch i % 4 {
	case 0: // une sucette géante dans un pot
		roundRect(dst, x-30, y-40, 60, 42, 10, rgb(0xb59cf0))
		rect(dst, x-34, y-44, 68, 10, rgb(0x9b7be0))
		line(dst, x, y-44, x, y-150, 7, rgb(0xfdf6ea))
		circle(dst, x, y-170, 40, rgb(0xff8fb8))
		for k := 0; k < 3; k++ { // la spirale
			ring(dst, x, y-170, 32-float64(k)*10, 5, rgb([]uint32{0xffffff, 0xffe066, 0x7fd4b0}[k]))
		}
		ellipse(dst, x-14, y-186, 8, 12, rgba(0xffffff, 0.6))
	case 1: // un grand distributeur de bonbons
		roundRect(dst, x-34, y-60, 68, 62, 10, rgb(0xf49ac1))
		roundRect(dst, x-12, y-38, 24, 18, 4, rgb(0xc45a86))
		rect(dst, x-24, y-70, 48, 12, rgb(0xd97aa3))
		circle(dst, x, y-112, 46, rgba(0xffffff, 0.55))
		pal := []uint32{0xff4d6d, 0xffe066, 0x7fd4b0, 0xb59cf0, 0xffb38a, 0x5aa0e0}
		k := 0
		for yy := y - 80.0; yy > y-140; yy -= 11 {
			half := math.Sqrt(math.Max(0, 46*46-(yy-(y-112))*(yy-(y-112)))) - 8
			for xx := x - half; xx <= x+half; xx += 11 {
				circle(dst, xx, yy, 5, rgb(pal[k%len(pal)]))
				k++
			}
		}
		ring(dst, x, y-112, 46, 3, rgba(0xffffff, 0.85))
		ellipse(dst, x-18, y-130, 8, 14, rgba(0xffffff, 0.7))
		ellipse(dst, x, y-158, 22, 8, rgb(0xf49ac1))
		circle(dst, x, y-166, 7, rgb(0xff4d6d))
	case 2: // un cupcake géant sur son socle
		roundRect(dst, x-40, y-24, 80, 26, 6, rgb(0xfff8ee))
		polygon(dst, []V{{X: x - 34, Y: y - 90}, {X: x + 34, Y: y - 90}, {X: x + 26, Y: y - 24}, {X: x - 26, Y: y - 24}}, rgb(0xf4c7d8))
		for k := -2.0; k <= 2; k++ {
			line(dst, x+k*13, y-88, x+k*10, y-26, 2, rgba(0xd97aa3, 0.6))
		}
		circle(dst, x-22, y-100, 22, rgb(0xfff1f5))
		circle(dst, x+22, y-100, 22, rgb(0xfff1f5))
		circle(dst, x, y-118, 26, rgb(0xffd6e6))
		circle(dst, x, y-140, 16, rgb(0xfff1f5))
		for k := 0; k < 8; k++ { // les vermicelles
			a := float64(k) * 0.8
			cx, cy := x+math.Cos(a)*24, y-116+math.Sin(a)*14
			line(dst, cx-3, cy, cx+3, cy-2, 3, rgb([]uint32{0xff4d6d, 0x7fd4b0, 0xffe066, 0xb59cf0}[k%4]))
		}
		circle(dst, x, y-160, 10, rgb(0xd81b2b)) // (la cerise)
		line(dst, x, y-168, x+8, y-182, 2, rgb(0x5a8a2a))
	default: // deux sucres d'orge en arche
		for _, s := range []float64{-1, 1} {
			bx := x + s*26
			line(dst, bx, y, bx, y-120, 12, rgb(0xffffff))
			for yy := y - 6; yy > y-120; yy -= 20 {
				line(dst, bx-6, yy, bx+6, yy-8, 5, rgb(0xff4d6d))
			}
		}
		for k := 0.0; k <= 10; k++ { // l'arche
			a := math.Pi * k / 10
			cx, cy := x-26*math.Cos(a), y-120-26*math.Sin(a)
			circle(dst, cx, cy, 6, rgb([]uint32{0xffffff, 0xff4d6d}[int(k)%2]))
		}
		polygon(dst, []V{{X: x - 10, Y: y - 150}, {X: x + 10, Y: y - 150}, {X: x, Y: y - 136}}, rgb(0x7fd4b0)) // (un nœud)
		circle(dst, x, y-150, 5, rgb(0x3fae86))
	}
	_ = t
}

// drawPalaisRegister : une caisse du palais (un comptoir rose et blanc, un pot de sucettes).
func drawPalaisRegister(dst *ebiten.Image, b sim.Rect) {
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(0xfbd9e5))
	for x := b.X + 12; x < b.X+b.W-6; x += 24 {
		rect(dst, x, b.Y+22, 12, b.H-30, rgba(0xffffff, 0.6)) // (des rayures)
	}
	roundRect(dst, b.X, b.Y, b.W, 22, 8, rgb(0xf49ac1))
	rect(dst, b.X+6, b.Y+4, b.W-12, 3, rgba(0xffffff, 0.5))
	roundRect(dst, b.X+120, b.Y-28, 64, 42, 6, rgb(0x9b7be0))
	rect(dst, b.X+128, b.Y-22, 48, 14, rgb(0xd8f5e8))
	roundRect(dst, b.X+14, b.Y+32, 92, 26, 8, rgb(0xffffff))
	say(dst, "CAISSE", b.X+60, b.Y+45, 17, true, 0, rgb(0xc45a86))
	// le pot de sucettes, pour les enfants
	roundRect(dst, b.X+b.W-46, b.Y-20, 30, 26, 6, rgba(0xffffff, 0.7))
	for k, c := range []uint32{0xff4d6d, 0xffe066, 0x7fd4b0} {
		x := b.X + b.W - 38 + float64(k)*8
		line(dst, x, b.Y-8, x, b.Y-28, 2, rgb(0xfdf6ea))
		circle(dst, x, b.Y-30, 6, rgb(c))
	}
}

// palaisChicleOven : le four à chiclé (17/12) : un four en briques, sa bouche rougeoyante, une
// plaque de chiclé qui cuit devant.
func palaisChicleOven(dst *ebiten.Image, x, yb float64, work bool, t float64) {
	brick := uint32(0xc9714a)
	roundRect(dst, x-60, yb-96, 120, 96, 14, rgb(brick))
	ellipse(dst, x, yb-96, 60, 26, rgb(brick))
	for k := 0; k < 4; k++ { // les rangées de briques
		y := yb - 20 - float64(k)*20
		line(dst, x-58, y, x+58, y, 1.5, rgba(0x7a3a20, 0.45))
	}
	rect(dst, x+22, yb-140, 18, 40, rgb(0x8a8a90)) // la cheminée
	glow := uint32(0x5a2a1a)
	if work {
		glow = 0xff8a3c
		ph := math.Mod(t*0.7, 1)
		circle(dst, x+31, yb-150-ph*30, 7+ph*8, rgba(0xdddddd, 0.6*(1-ph)))
	}
	ellipse(dst, x, yb-44, 34, 28, rgb(0x3a2418))
	ellipse(dst, x, yb-40, 28, 20, rgb(glow))
	if work {
		ellipse(dst, x, yb-36, 18, 10, rgb(0xffd060))
	}
	// la plaque de chiclé
	roundRect(dst, x+66, yb-24, 70, 20, 4, rgb(0x9a9aa8))
	for k := 0; k < 3; k++ {
		roundRect(dst, x+72+float64(k)*21, yb-32, 18, 12, 3, rgb(0xd8b48a))
	}
}

// palaisGumMixer : un pétrin à chewing-gum : la cuve où le bras malaxe la pâte du parfum,
// puis le ruban de pâte coupé en dragées (multicolores pour le tutti frutti).
func palaisGumMixer(dst *ebiten.Image, x, yb, r float64, col uint32, tutti, work bool, t float64) {
	steel := uint32(0xb8c4cc)
	rect(dst, x-6, yb-r*2-20, 12, r*2, rgb(0x8a96a0)) // le montant
	roundRect(dst, x-r*0.6, yb-r*2-34, r*1.4, 22, 8, rgb(0x7cc8e8))
	ellipse(dst, x, yb-r*0.55, r, r*0.55, rgb(steel))
	rect(dst, x-r, yb-r*1.1, r*2, r*0.55, rgb(steel))
	ellipse(dst, x, yb-r*1.1, r, r*0.3, shade(steel, 0.8))
	ellipse(dst, x, yb-r*1.1, r*0.85, r*0.22, rgb(col))
	a := 0.0
	if work {
		a = t * 4
	}
	// le crochet qui tourne dans la pâte
	hx := x + math.Cos(a)*r*0.35
	line(dst, x, yb-r*2-12, hx, yb-r*1.15, 4, rgb(0x6a7680))
	circle(dst, hx, yb-r*1.12, 5, rgb(0x6a7680))
	// le ruban coupé en dragées
	rx := x + r + 14
	roundRect(dst, rx, yb-22, 70, 18, 6, rgb(0xe8eef2))
	for k := 0; k < 4; k++ {
		c := col
		if tutti {
			c = []uint32{0xff8fb0, 0xf5e04a, 0xf5961e, 0xf2d04a}[k]
		}
		off := 0.0
		if work {
			off = math.Mod(t*20, 16)
		}
		ellipse(dst, rx+10+float64(k)*16+off*0.2, yb-13, 7, 5, rgb(c))
	}
}
