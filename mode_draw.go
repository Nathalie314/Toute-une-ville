package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La Maison de la Mode (19/12) : en haut, la voie du train des bijoux, les arrivages et l'atelier du cuir
// (tanneries, mégisserie, semellerie) ; au milieu, les ateliers des quatre maisons, de part et d'autre du tapis
// roulant ; en bas, les quatre boutiques, chacune avec sa porte, ses cabines (ses bancs) et son miroir ; le podium
// des défilés à la haute couture. Et les icônes : peaux, cuir, latex, semelles, et les 71 articles.

const modeColor = 0x2a2a3a

// modeTheme : les couleurs d'une maison (le sol de l'atelier, celui de la boutique, l'enseigne).
var modeTheme = []struct{ floor, shop, accent uint32 }{
	{0xe8dcec, 0xfbf4fa, 0xb0406a}, // les vêtements : rose
	{0xe6dccc, 0xfaf4ea, 0x8a5a2a}, // les chaussures : cuir
	{0xdcd0c0, 0xf6efe4, 0x6a3a1a}, // la maroquinerie : brun
	{0xdcdce8, 0xfbfbff, 0x2a2a3a}, // la haute couture : noir et or
}

// modeGround : le haut (la voie, les arrivages, l'atelier du cuir), les ateliers, le tapis, les boutiques.
func (g *game) modeGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	W := p.W
	// le haut : la voie, puis une dalle de béton
	bijTrack(dst, tl.X-40, br.X+40, sim.ModeTrain)
	roundRect(dst, 60, sim.ModeSupY-90, W-120, 420, 26, rgb(0x8a8a90))
	roundRect(dst, 70, sim.ModeSupY-80, W-140, 400, 22, rgb(0xc8c8cc))
	for x := 70.0; x < W-70; x += 160 {
		line(dst, x, sim.ModeSupY-80, x, sim.ModeSupY+320, 2, rgba(0x8a8a90, 0.4))
	}
	roundRect(dst, 120, sim.ModeSupY-74, 420, 34, 10, rgb(modeColor))
	say(dst, "LES ARRIVAGES ET L'ATELIER DU CUIR", 330, sim.ModeSupY-57, 16, true, 0, rgb(0xf0d890))
	// les goulottes du train : du cuivre et de l'argent jusqu'à leur palette
	for _, it := range sim.ModeTrainItems {
		st := p.Pallet(it)
		if st == nil || !st.Built {
			continue
		}
		hx := sim.ModePalletX(it)
		y0, y1 := sim.ModeTrain+50, st.Body.Y-10
		rect(dst, hx-30, y0, 60, y1-y0, rgb(0x3a3d42))
		rect(dst, hx-22, y0, 44, y1-y0, rgb(0x55595f))
		if g.sim.ModeTrainUnloading(it) {
			for yy := y0 + math.Mod(t*120, 40); yy < y1-10; yy += 40 {
				drawItem(dst, it, hx, yy, 14)
			}
		}
	}
	// les ateliers et les boutiques des quatre maisons
	for m, md := range sim.ModeMaisons {
		th := modeTheme[m]
		h, x1 := sim.ModeHallX(m), sim.ModeEndX(m)
		x0 := sim.ModeColsX(m)
		// l'atelier : un parquet, ses lattes
		roundRect(dst, x0-40, -50, x1-x0+60, 970, 28, shade(th.accent, 0.75))
		roundRect(dst, x0-30, -40, x1-x0+40, 950, 24, rgb(th.floor))
		for y := -40.0; y < 910; y += 46 {
			line(dst, x0-30, y, x1+10, y, 2, rgba(th.accent, 0.12))
		}
		roundRect(dst, x0-10, -32, 330, 34, 10, rgb(th.accent))
		say(dst, strings.ToUpper(md.Name), x0+155, -15, 17, true, 0, rgb(0xffffff))
		// le hall (la caisse, l'embauche) et la boutique
		roundRect(dst, h+20, 1020, x1-h, 450, 30, shade(th.accent, 0.8))
		roundRect(dst, h+30, 1030, x1-h-20, 430, 26, rgb(th.shop))
		for x := h + 30; x < x1+10; x += 60 {
			line(dst, x, 1030, x, 1460, 1, rgba(th.accent, 0.08))
		}
		// la porte, sur la rue
		dx := sim.ModeDoorX(m)
		rect(dst, dx-90, 1452, 180, 16, rgb(0xd8d8d8))
		roundRect(dst, dx-150, 1474, 300, 46, 12, rgb(th.accent))
		say(dst, md.Name, dx, 1497, 22, true, 0, rgb(0xffffff))
		// les cabines (les bancs) et les miroirs
		for _, q := range sim.ModeTryAt(m) {
			drawModeTry(dst, md.Try, q.X, q.Y, th.accent)
			drawModeMirror(dst, q.X+120, q.Y, th.accent, t)
		}
		if m == 3 {
			drawModePodium(dst, p, sim.ModeHallX(m)+400, t)
		}
	}
	g.drawTapis(dst, p, modeColor)
}

// drawModeTry : une cabine d'essayage (un rideau), ou un banc (les chaussures) ; rien à la maroquinerie.
func drawModeTry(dst *ebiten.Image, kind int, x, y float64, accent uint32) {
	switch kind {
	case 1: // une cabine : trois parois, une tringle, un rideau à demi tiré
		roundRect(dst, x-46, y-110, 92, 120, 8, rgb(0xf0ece4))
		rect(dst, x-50, y-114, 100, 8, rgb(0x8a8a90))
		for k := 0; k < 4; k++ {
			rect(dst, x-46+float64(k)*12, y-106, 11, 110, rgb(accent))
			line(dst, x-46+float64(k)*12+11, y-106, x-46+float64(k)*12+11, y+4, 1.5, shade(accent, 0.7))
		}
	case 2: // un banc capitonné et un chausse-pied
		roundRect(dst, x-60, y-24, 120, 34, 10, rgb(0x6a3a1a))
		roundRect(dst, x-56, y-30, 112, 22, 10, rgb(accent))
		rect(dst, x-52, y+8, 8, 16, rgb(0x3a2a1a))
		rect(dst, x+44, y+8, 8, 16, rgb(0x3a2a1a))
		ellipse(dst, x+80, y+10, 30, 10, rgba(0xa86a3a, 0.6)) // (le tapis d'essayage)
	}
}

// drawModeMirror : un grand miroir sur pied (un reflet qui passe).
func drawModeMirror(dst *ebiten.Image, x, y float64, accent uint32, t float64) {
	roundRect(dst, x-26, y-120, 52, 124, 24, rgb(0xd4af37))
	roundRect(dst, x-20, y-114, 40, 112, 20, rgb(0xbfe0f0))
	k := math.Mod(t*0.4, 1.6) - 0.3
	if k > 0 && k < 1 {
		line(dst, x-16+k*30, y-110, x-20+k*30, y-10, 4, rgba(0xffffff, 0.6))
	}
	rect(dst, x-3, y+4, 6, 10, rgb(0x8a6a2a))
	ellipse(dst, x, y+14, 22, 6, rgb(accent))
}

// drawModePodium : le podium des défilés (allumé pendant un défilé : des mannequins défilent, les projecteurs).
func drawModePodium(dst *ebiten.Image, p *sim.Place, x, t float64) {
	y := 1060.0
	roundRect(dst, x-40, y, 80, 330, 10, rgb(0x1a1a24))
	rect(dst, x-36, y+4, 72, 322, rgb(0x2a2a3a))
	for yy := y + 20; yy < y+320; yy += 40 {
		circle(dst, x-30, yy, 3, rgb(0xf0d890))
		circle(dst, x+30, yy, 3, rgb(0xf0d890))
	}
	if !p.ModeDefileOn() {
		return
	}
	for k := 0; k < 3; k++ { // les projecteurs
		a := 0.4 * math.Sin(t*1.3+float64(k)*2)
		polygon(dst, []V{{X: x - 150 + float64(k)*150, Y: y - 40}, {X: x - 60 + math.Sin(a)*80, Y: y + 330}, {X: x + 60 + math.Sin(a)*80, Y: y + 330}}, rgba(0xfff4c0, 0.12))
	}
	for k := 0; k < 2; k++ { // deux mannequins qui vont et viennent
		ph := math.Mod(t*0.25+float64(k)*0.5, 1)
		yy := y + 30 + 270*(1-math.Abs(2*ph-1))
		c := []uint32{0xc8284a, 0x2a2a3a}[k]
		polygon(dst, []V{{X: x - 6, Y: yy - 14}, {X: x + 6, Y: yy - 14}, {X: x + 16, Y: yy + 26}, {X: x - 16, Y: yy + 26}}, rgb(c))
		circle(dst, x, yy-22, 9, rgb(0xf2c9a0))
	}
	say(dst, "DÉFILÉ !", x, y-26, 22, true, 0, rgb(0xd4af37))
}

// modeDrawables : le train des bijoux, quand il passe derrière la Mode.
func (g *game) modeDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	tr, b := g.sim.ModeTrainAt()
	if tr == nil {
		return ds
	}
	x := tr.X
	moving := tr.State != 10
	cars := b.BijTrainCars()
	items := b.BijTrainItems()
	t := g.t
	return append(ds, drawable{x: x, y: sim.ModeTrain + 40, fn: func() { drawBijTrain(dst, x, sim.ModeTrain, cars, items, moving, t) }})
}

// drawModeMachine : une machine de la Mode : l'atelier du cuir (les foulons de la tannerie, la cuve de la
// mégisserie, la presse de la semellerie) ; une table de couture (vêtements, haute couture), l'établi du cordonnier
// (chaussures) ou du maroquinier ; l'article dessus.
func drawModeMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	c := b.C()
	switch s.ID {
	case "tannerie", "tannerie_veau", "megisserie": // un foulon : un grand tonneau qui tourne
		roundRect(dst, b.X, b.Y+b.H-40, b.W, 40, 8, rgb(0x5a4a3a))
		a := 0.0
		if s.Working {
			a = t * 1.5
		}
		col := uint32(0x9a6a3a)
		if s.ID == "megisserie" {
			col = 0x7a8aa0
		}
		circle(dst, c.X, c.Y-10, b.H*0.42, rgb(shade32(col, 0.7)))
		circle(dst, c.X, c.Y-10, b.H*0.38, rgb(col))
		for k := 0; k < 6; k++ {
			aa := a + float64(k)*math.Pi/3
			line(dst, c.X, c.Y-10, c.X+math.Cos(aa)*b.H*0.38, c.Y-10+math.Sin(aa)*b.H*0.38, 3, rgba(0x000000, 0.25))
		}
		circle(dst, c.X, c.Y-10, 12, rgb(0x3a3a3a))
		drawItem(dst, s.Item, b.X+b.W-30, b.Y+20, 16)
	case "semellerie": // une presse : deux plateaux, le latex devient une semelle
		roundRect(dst, b.X+20, b.Y+10, b.W-40, b.H-10, 10, rgb(0x5a5a62))
		dy := 0.0
		if s.Working {
			dy = 14 * (1 + math.Sin(t*4))
		}
		rect(dst, b.X+40, b.Y+30+dy, b.W-80, 22, rgb(0x8a8a92))
		rect(dst, b.X+40, b.Y+b.H-50, b.W-80, 22, rgb(0x8a8a92))
		drawItem(dst, sim.Semelle, c.X, b.Y+b.H-60, 18)
	default:
		m := sim.ModeMaisonOf(s.Item)
		th := modeTheme[max(0, m)]
		// la table
		roundRect(dst, b.X+4, b.Y+b.H-30, b.W-8, 30, 8, rgba(0x000000, 0.15))
		roundRect(dst, b.X, b.Y+20, b.W, b.H-40, 12, rgb(0x8a6a4a))
		roundRect(dst, b.X+6, b.Y+26, b.W-12, b.H-52, 10, rgb(0xc8a878))
		rect(dst, b.X+10, b.Y+b.H-22, 10, 22, rgb(0x5a4a3a))
		rect(dst, b.X+b.W-20, b.Y+b.H-22, 10, 22, rgb(0x5a4a3a))
		switch m {
		case 0, 3: // une machine à coudre (l'aiguille monte et descend)
			mx := b.X + 60
			roundRect(dst, mx-34, b.Y+40, 68, 20, 6, rgb(th.accent))
			roundRect(dst, mx-34, b.Y+40, 18, 60, 6, rgb(th.accent))
			roundRect(dst, mx+16, b.Y+40, 18, 34, 6, rgb(th.accent))
			ny := 0.0
			if s.Working {
				ny = 6 * math.Abs(math.Sin(t*14))
			}
			line(dst, mx+25, b.Y+74, mx+25, b.Y+84+ny, 2, rgb(0xd8d8d8))
			rect(dst, mx-40, b.Y+96, 80, 6, rgb(0x4a4a4a))
			if m == 3 { // le mannequin de couture
				mx2 := b.X + b.W - 50
				polygon(dst, []V{{X: mx2 - 14, Y: b.Y - 10}, {X: mx2 + 14, Y: b.Y - 10}, {X: mx2 + 20, Y: b.Y + 50}, {X: mx2 - 20, Y: b.Y + 50}}, rgb(0xe8dcc8))
				rect(dst, mx2-2, b.Y+50, 4, 40, rgb(0x5a4a3a))
				circle(dst, mx2, b.Y-14, 8, rgb(0x5a4a3a))
			}
		case 1: // l'établi du cordonnier : la forme de pied, le marteau
			ellipse(dst, b.X+60, b.Y+70, 28, 14, rgb(0x9a7a5a))
			rect(dst, b.X+56, b.Y+70, 8, 30, rgb(0x6a5a4a))
			a := 0.0
			if s.Working {
				a = 0.6 * math.Sin(t*10)
			}
			line(dst, b.X+100, b.Y+80, b.X+100+math.Cos(-1.2+a)*40, b.Y+80+math.Sin(-1.2+a)*40, 5, rgb(0x6a4a2a))
		case 2: // l'établi du maroquinier : un cuir étalé, le couteau à pied
			roundRect(dst, b.X+24, b.Y+44, 90, 56, 12, rgb(0x8a4a2a))
			k := 0.0
			if s.Working {
				k = 10 * math.Sin(t*5)
			}
			line(dst, b.X+60+k, b.Y+50, b.X+70+k, b.Y+92, 3, rgb(0xd8d8d8))
		}
		drawItem(dst, s.Item, b.X+b.W-60, c.Y+4, 22)
	}
}

// modeKindCol : la couleur d'un article selon sa déclinaison (homme, femme, garçon, fille, enfant).
func modeKindCol(id string) uint32 {
	switch {
	case strings.HasSuffix(id, "_fi"):
		return 0xf0a0c0
	case strings.HasSuffix(id, "_h"):
		return 0x3a5a9a
	case strings.HasSuffix(id, "_f"):
		return 0xc8406a
	case strings.HasSuffix(id, "_g"):
		return 0x3a9a6a
	case strings.HasSuffix(id, "_e"):
		return 0xf0b030
	}
	return 0x8a4a2a
}

// drawItemMode : les icônes de la Mode.
func drawItemMode(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	switch it {
	case sim.Perle: // (19/12) trois perles nacrées sur une coquille
		ellipse(dst, x, y+r*0.25, r*0.85, r*0.5, rgb(0x9aa3ad))
		ellipse(dst, x, y+r*0.2, r*0.72, r*0.38, rgb(0xe9e3ea))
		drawPearl(dst, x-r*0.32, y+r*0.05, r*0.26)
		drawPearl(dst, x+r*0.32, y+r*0.05, r*0.26)
		drawPearl(dst, x, y-r*0.25, r*0.3)
		return true
	case sim.PeauVache, sim.PeauVeau, sim.PeauMouton: // une peau étalée
		c := map[sim.Item]uint32{sim.PeauVache: 0xf2ece0, sim.PeauVeau: 0xc89a6a, sim.PeauMouton: 0xf6f0e0}[it]
		polygon(dst, []V{{X: x - r*0.8, Y: y - r*0.5}, {X: x - r*0.3, Y: y - r*0.75}, {X: x + r*0.3, Y: y - r*0.75}, {X: x + r*0.8, Y: y - r*0.5}, {X: x + r*0.6, Y: y + r*0.6}, {X: x + r*0.2, Y: y + r*0.8}, {X: x - r*0.2, Y: y + r*0.8}, {X: x - r*0.6, Y: y + r*0.6}}, rgb(c))
		if it == sim.PeauVache {
			circle(dst, x-r*0.2, y-r*0.15, r*0.22, rgb(0x2a2a2a))
			circle(dst, x+r*0.3, y+r*0.3, r*0.16, rgb(0x2a2a2a))
		}
		if it == sim.PeauMouton {
			for k := 0; k < 5; k++ {
				circle(dst, x-r*0.45+float64(k)*r*0.22, y-r*0.1+float64(k%2)*r*0.2, r*0.16, rgb(0xfaf8f0))
			}
		}
		return true
	case sim.Latex: // un seau de latex blanc
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.5}, {X: x + r*0.6, Y: y - r*0.5}, {X: x + r*0.45, Y: y + r*0.75}, {X: x - r*0.45, Y: y + r*0.75}}, rgb(0x7a8a6a))
		ellipse(dst, x, y-r*0.5, r*0.6, r*0.18, rgb(0xfaf8ee))
		return true
	case sim.Cuir, sim.CuirVeau, sim.PeauLainee: // un rouleau de cuir
		c := map[sim.Item]uint32{sim.Cuir: 0x8a4a2a, sim.CuirVeau: 0xb0703a, sim.PeauLainee: 0xa07040}[it]
		roundRect(dst, x-r*0.8, y-r*0.35, r*1.6, r*0.7, r*0.3, rgb(c))
		circle(dst, x+r*0.75, y, r*0.35, rgb(shade32(c, 0.7)))
		ring(dst, x+r*0.75, y, r*0.2, r*0.06, rgb(shade32(c, 0.5)))
		if it == sim.PeauLainee {
			for k := 0; k < 4; k++ {
				circle(dst, x-r*0.6+float64(k)*r*0.35, y-r*0.35, r*0.14, rgb(0xf6f0e0))
			}
		}
		return true
	case sim.Semelle: // une paire de semelles noires
		ellipse(dst, x-r*0.3, y, r*0.25, r*0.7, rgb(0x2a2a2a))
		ellipse(dst, x+r*0.3, y, r*0.25, r*0.7, rgb(0x2a2a2a))
		return true
	}
	pr := sim.ModeProdOf(it)
	if pr == nil {
		return false
	}
	id := pr.ID
	c := modeKindCol(id)
	dk := shade32(c, 0.7)
	tshirt := func(c uint32, long bool) { // un haut : le corps, les manches
		sl := r * 0.35
		if long {
			sl = r * 0.7
		}
		polygon(dst, []V{{X: x - r*0.35, Y: y - r*0.7}, {X: x + r*0.35, Y: y - r*0.7}, {X: x + r*0.8, Y: y - r*0.45}, {X: x + r*0.55, Y: y - r*0.45 + sl}, {X: x + r*0.45, Y: y - r*0.35}, {X: x + r*0.45, Y: y + r*0.75}, {X: x - r*0.45, Y: y + r*0.75}, {X: x - r*0.45, Y: y - r*0.35}, {X: x - r*0.55, Y: y - r*0.45 + sl}, {X: x - r*0.8, Y: y - r*0.45}}, rgb(c))
		ellipse(dst, x, y-r*0.68, r*0.18, r*0.08, rgb(shade32(c, 0.6)))
	}
	pants := func(c uint32, short bool) {
		l := r * 0.75
		if short {
			l = r * 0.15
		}
		polygon(dst, []V{{X: x - r*0.5, Y: y - r*0.7}, {X: x + r*0.5, Y: y - r*0.7}, {X: x + r*0.55, Y: y + l}, {X: x + r*0.1, Y: y + l}, {X: x, Y: y - r*0.2}, {X: x - r*0.1, Y: y + l}, {X: x - r*0.55, Y: y + l}}, rgb(c))
		rect(dst, x-r*0.5, y-r*0.7, r, r*0.14, rgb(shade32(c, 0.7)))
	}
	dress := func(c uint32, long bool) {
		l := r * 0.6
		if long {
			l = r * 0.85
		}
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.75}, {X: x + r*0.25, Y: y - r*0.75}, {X: x + r*0.3, Y: y - r*0.2}, {X: x + r*0.7, Y: y + l}, {X: x - r*0.7, Y: y + l}, {X: x - r*0.3, Y: y - r*0.2}}, rgb(c))
		rect(dst, x-r*0.3, y-r*0.25, r*0.6, r*0.1, rgb(shade32(c, 0.7)))
	}
	shoe := func(c uint32, high float64, sole uint32) { // une chaussure de profil (high : la tige)
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.2 - high}, {X: x - r*0.15, Y: y - r*0.2 - high}, {X: x - r*0.1, Y: y - r*0.15}, {X: x + r*0.6, Y: y + r*0.05}, {X: x + r*0.75, Y: y + r*0.35}, {X: x - r*0.65, Y: y + r*0.35}}, rgb(c))
		rect(dst, x-r*0.68, y+r*0.35, r*1.45, r*0.14, rgb(sole))
	}
	switch {
	case strings.HasPrefix(id, "tshirt_"):
		tshirt(c, false)
	case strings.HasPrefix(id, "short_"):
		pants(c, true)
	case strings.HasPrefix(id, "pyjama_"):
		tshirt(0xd8e8f8, true)
		for k := 0; k < 4; k++ {
			rect(dst, x-r*0.45, y-r*0.4+float64(k)*r*0.3, r*0.9, r*0.08, rgb(c))
		}
	case strings.HasPrefix(id, "pantalon_cuir"):
		pants(0x3a2a22, false)
		circle(dst, x, y-r*0.6, r*0.07, rgb(0xd88a4a))
	case strings.HasPrefix(id, "pantalon_"):
		pants(c, false)
		circle(dst, x, y-r*0.6, r*0.07, rgb(0xd88a4a)) // (le bouton de cuivre)
	case strings.HasPrefix(id, "chemise_"):
		tshirt(0xf4f6fa, true)
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.72}, {X: x, Y: y - r*0.45}, {X: x + r*0.25, Y: y - r*0.72}}, rgb(c))
		for k := 0; k < 4; k++ {
			circle(dst, x, y-r*0.3+float64(k)*r*0.25, r*0.05, rgb(0xd88a4a))
		}
	case id == "robe_soiree":
		dress(0x8a1a3a, true)
		for k := 0; k < 4; k++ {
			circle(dst, x-r*0.3+float64(k)*r*0.2, y+r*0.3+float64(k%2)*r*0.2, r*0.05, rgb(0xe8e8f0))
		}
	case id == "robe_mariee":
		dress(0xfaf8f4, true)
		polygon(dst, []V{{X: x, Y: y - r*0.95}, {X: x + r*0.45, Y: y - r*0.2}, {X: x + r*0.2, Y: y - r*0.2}}, rgba(0xffffff, 0.8))
		circle(dst, x, y-r*0.2, r*0.08, rgb(0xe8e8f0))
	case strings.HasPrefix(id, "robe_"):
		dress(c, false)
	case strings.HasPrefix(id, "pull_cachemire"):
		tshirt(0xd8c0a0, true)
		rect(dst, x-r*0.45, y+r*0.6, r*0.9, r*0.14, rgb(0xb89a78))
	case strings.HasPrefix(id, "pull_"):
		tshirt(c, true)
		rect(dst, x-r*0.45, y+r*0.6, r*0.9, r*0.14, rgb(dk))
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.3, y-r*0.2+float64(k)*r*0.25, x+r*0.3, y-r*0.2+float64(k)*r*0.25, r*0.05, rgba(0xffffff, 0.5))
		}
	case id == "bonnet":
		polygon(dst, []V{{X: x - r*0.6, Y: y + r*0.5}, {X: x - r*0.5, Y: y - r*0.2}, {X: x, Y: y - r*0.55}, {X: x + r*0.5, Y: y - r*0.2}, {X: x + r*0.6, Y: y + r*0.5}}, rgb(0x2a4aa8))
		rect(dst, x-r*0.65, y+r*0.3, r*1.3, r*0.25, rgb(0x1a3a88))
		circle(dst, x, y-r*0.65, r*0.18, rgb(0xfaf8f0))
	case id == "echarpe":
		for k := 0; k < 5; k++ {
			cc := []uint32{0xc8323a, 0xf0c82a}[k%2]
			rect(dst, x-r*0.25, y-r*0.8+float64(k)*r*0.3, r*0.5, r*0.3, rgb(cc))
		}
		for k := 0; k < 4; k++ {
			line(dst, x-r*0.2+float64(k)*r*0.13, y+r*0.7, x-r*0.2+float64(k)*r*0.13, y+r*0.9, r*0.05, rgb(0xc8323a))
		}
	case strings.HasPrefix(id, "gants"): // une paire de gants
		gc := map[string]uint32{"gants_angora": 0xfaf0f4, "gants_jardin": 0x8aa85a, "gants_forgeron": 0x8a5a2a, "gants_jolis": 0x1a1a24}[id]
		for _, s := range []float64{-1, 1} {
			roundRect(dst, x+s*r*0.35-r*0.25, y-r*0.3, r*0.5, r*0.85, r*0.2, rgb(gc))
			roundRect(dst, x+s*r*0.35-r*0.25, y-r*0.65, r*0.13, r*0.45, r*0.06, rgb(gc))
			roundRect(dst, x+s*r*0.35+r*0.12, y-r*0.65, r*0.13, r*0.45, r*0.06, rgb(gc))
			rect(dst, x+s*r*0.35-r*0.25, y+r*0.45, r*0.5, r*0.12, rgb(shade32(gc, 0.75)))
		}
	case strings.HasPrefix(id, "veste_cuir"):
		tshirt(0x4a2a1a, true)
		line(dst, x, y-r*0.6, x, y+r*0.75, r*0.06, rgb(0xd88a4a))
		polygon(dst, []V{{X: x - r*0.35, Y: y - r*0.7}, {X: x, Y: y - r*0.3}, {X: x + r*0.35, Y: y - r*0.7}}, rgb(0xf6f0e0)) // (le col fourré)
	case strings.HasPrefix(id, "sandalettes"):
		rect(dst, x-r*0.7, y+r*0.25, r*1.4, r*0.15, rgb(0x2a2a2a))
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.5+float64(k)*r*0.4, y+r*0.25, x-r*0.3+float64(k)*r*0.4, y-r*0.15, r*0.1, rgb(c))
		}
	case strings.HasPrefix(id, "bottines"):
		shoe(c, r*0.35, 0x2a2a2a)
		for k := 0; k < 3; k++ {
			circle(dst, x-r*0.2, y-r*0.4+float64(k)*r*0.15, r*0.04, rgb(0xd88a4a))
		}
	case strings.HasPrefix(id, "bottes"):
		shoe(c, r*0.7, 0x2a2a2a)
		rect(dst, x-r*0.62, y-r*0.9, r*0.5, r*0.12, rgb(0xf6f0e0))
	case strings.HasPrefix(id, "ville_"):
		shoe(0x1a1a1a, 0, 0x6a3a1a)
		circle(dst, x+r*0.1, y-r*0.02, r*0.05, rgb(map[bool]uint32{true: 0xd8d8e0, false: 0xd88a4a}[id == "ville_f"]))
	case strings.HasPrefix(id, "mocassins"):
		shoe(0xa0602a, 0, 0x6a3a1a)
		line(dst, x-r*0.05, y-r*0.05, x+r*0.4, y+r*0.05, r*0.06, rgb(0xfaf0d0))
	case id == "porte_cles":
		ring(dst, x-r*0.3, y-r*0.4, r*0.25, r*0.08, rgb(0xd88a4a))
		roundRect(dst, x-r*0.2, y-r*0.2, r*0.5, r*0.8, r*0.12, rgb(0x8a4a2a))
	case id == "porte_monnaie":
		roundRect(dst, x-r*0.6, y-r*0.3, r*1.2, r*0.8, r*0.2, rgb(0x8a4a2a))
		rect(dst, x-r*0.6, y-r*0.4, r*1.2, r*0.12, rgb(0xd88a4a))
	case id == "porte_cartes", id == "portefeuille":
		cc := map[bool]uint32{true: 0xb0703a, false: 0x5a2a1a}[id == "porte_cartes"]
		roundRect(dst, x-r*0.7, y-r*0.45, r*1.4, r*0.9, r*0.12, rgb(cc))
		line(dst, x, y-r*0.45, x, y+r*0.45, r*0.05, rgb(shade32(cc, 0.6)))
		rect(dst, x+r*0.1, y-r*0.3, r*0.5, r*0.12, rgb(0xf0e0c0))
	case strings.HasPrefix(id, "trousse"):
		cc := map[bool]uint32{true: 0x3a6a3a, false: 0x8a4a2a}[id == "trousse_ecolier"]
		roundRect(dst, x-r*0.8, y-r*0.3, r*1.6, r*0.65, r*0.3, rgb(cc))
		line(dst, x-r*0.6, y-r*0.25, x+r*0.6, y-r*0.25, r*0.06, rgb(0xd88a4a))
	case id == "ceinture":
		roundRect(dst, x-r*0.85, y-r*0.15, r*1.7, r*0.3, r*0.1, rgb(0x5a2a1a))
		ring(dst, x-r*0.3, y, r*0.22, r*0.07, rgb(0xd88a4a))
	case id == "laisse":
		line(dst, x-r*0.7, y+r*0.6, x+r*0.4, y-r*0.6, r*0.12, rgb(0x8a4a2a))
		ring(dst, x+r*0.5, y-r*0.65, r*0.2, r*0.08, rgb(0x8a4a2a))
	case id == "collier_chien":
		ring(dst, x, y, r*0.6, r*0.18, rgb(0xc8323a))
		circle(dst, x, y+r*0.65, r*0.15, rgb(0xd88a4a))
	case id == "museliere":
		for k := 0; k < 3; k++ {
			ring(dst, x, y, r*(0.3+0.2*float64(k)), r*0.06, rgb(0x5a2a1a))
		}
	case id == "tablier_forgeron":
		polygon(dst, []V{{X: x - r*0.3, Y: y - r*0.8}, {X: x + r*0.3, Y: y - r*0.8}, {X: x + r*0.35, Y: y - r*0.3}, {X: x + r*0.55, Y: y + r*0.8}, {X: x - r*0.55, Y: y + r*0.8}, {X: x - r*0.35, Y: y - r*0.3}}, rgb(0x6a3a1a))
		line(dst, x-r*0.35, y-r*0.3, x-r*0.8, y-r*0.2, r*0.06, rgb(0xc8a86a))
		line(dst, x+r*0.35, y-r*0.3, x+r*0.8, y-r*0.2, r*0.06, rgb(0xc8a86a))
	case id == "cravache":
		line(dst, x-r*0.7, y+r*0.7, x+r*0.6, y-r*0.6, r*0.08, rgb(0x2a1a12))
		roundRect(dst, x+r*0.5, y-r*0.8, r*0.3, r*0.2, r*0.05, rgb(0x5a2a1a))
		line(dst, x-r*0.7, y+r*0.7, x-r*0.55, y+r*0.55, r*0.16, rgb(0xd88a4a))
	case id == "bracelet_cuir":
		ring(dst, x, y, r*0.55, r*0.2, rgb(0x6a3a1a))
		roundRect(dst, x-r*0.18, y-r*0.72, r*0.36, r*0.3, r*0.06, rgb(0xd8d8e0))
	case id == "harnais":
		ring(dst, x, y, r*0.6, r*0.1, rgb(0x5a2a1a))
		line(dst, x-r*0.6, y, x+r*0.6, y, r*0.1, rgb(0x5a2a1a))
		circle(dst, x-r*0.6, y, r*0.12, rgb(0xd8d8e0))
		circle(dst, x+r*0.6, y, r*0.12, rgb(0xd8d8e0))
	case id == "sac_main":
		ring(dst, x, y-r*0.35, r*0.35, r*0.08, rgb(0x5a2a1a))
		roundRect(dst, x-r*0.7, y-r*0.2, r*1.4, r*0.95, r*0.2, rgb(0xb0703a))
		rect(dst, x-r*0.15, y-r*0.1, r*0.3, r*0.15, rgb(0xd8d8e0))
	case id == "selle":
		polygon(dst, []V{{X: x - r*0.8, Y: y - r*0.4}, {X: x - r*0.4, Y: y - r*0.1}, {X: x + r*0.3, Y: y - r*0.1}, {X: x + r*0.8, Y: y - r*0.5}, {X: x + r*0.6, Y: y + r*0.3}, {X: x - r*0.6, Y: y + r*0.3}}, rgb(0x6a3a1a))
		line(dst, x, y+r*0.3, x, y+r*0.7, r*0.08, rgb(0x5a2a1a))
		ring(dst, x, y+r*0.75, r*0.12, r*0.05, rgb(0xd8d8e0))
	case id == "foulard":
		polygon(dst, []V{{X: x - r*0.8, Y: y - r*0.5}, {X: x + r*0.8, Y: y - r*0.5}, {X: x, Y: y + r*0.8}}, rgb(0xc8284a))
		polygon(dst, []V{{X: x - r*0.4, Y: y - r*0.5}, {X: x + r*0.4, Y: y - r*0.5}, {X: x, Y: y + r*0.2}}, rgb(0xf0c82a))
	case id == "cravate":
		polygon(dst, []V{{X: x - r*0.15, Y: y - r*0.8}, {X: x + r*0.15, Y: y - r*0.8}, {X: x + r*0.1, Y: y - r*0.55}, {X: x + r*0.3, Y: y + r*0.6}, {X: x, Y: y + r*0.85}, {X: x - r*0.3, Y: y + r*0.6}, {X: x - r*0.1, Y: y - r*0.55}}, rgb(0x2a3a8a))
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.2, y-r*0.2+float64(k)*r*0.3, x+r*0.2, y-r*0.35+float64(k)*r*0.3, r*0.05, rgb(0xd4af37))
		}
	case strings.HasPrefix(id, "manteau"):
		cc := map[bool]uint32{true: 0x5a4a3a, false: 0x8a2a3a}[id == "manteau_h"]
		tshirt(cc, true)
		rect(dst, x-r*0.45, y+r*0.7, r*0.9, r*0.2, rgb(cc))
		for k := 0; k < 3; k++ {
			circle(dst, x-r*0.12, y-r*0.3+float64(k)*r*0.3, r*0.05, rgb(0xd4af37))
		}
	case id == "costume":
		tshirt(0x2a2a3a, true)
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.7}, {X: x, Y: y - r*0.1}, {X: x + r*0.25, Y: y - r*0.7}}, rgb(0xffffff))
		polygon(dst, []V{{X: x - r*0.06, Y: y - r*0.55}, {X: x + r*0.06, Y: y - r*0.55}, {X: x, Y: y - r*0.15}}, rgb(0xc8284a))
	default:
		return false
	}
	return true
}

func init() { cropCol[sim.Latex] = 0xfaf8ee }

// drawModePlant : (la ferme exotique) un jeune hévéa : un tronc lisse entaillé en spirale, une tasse où coule le
// latex, un bouquet de feuilles luisantes.
func drawModePlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it != sim.Latex {
		return false
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	h := 14 + 44*gr
	rect(dst, x-3, y-h, 6, h, rgb(0x9a8a6a))
	for k := 0; k < 3; k++ {
		a := math.Pi/2 + float64(k)*1.2
		ellipse(dst, x+math.Cos(a)*10*gr, y-h-4+math.Sin(a)*4, 8+6*gr, 5+3*gr, rgb(0x2a6a2a))
	}
	ellipse(dst, x, y-h-6, 8+6*gr, 6+3*gr, rgb(0x3a8a3a))
	if gr >= 0.6 { // l'entaille et la tasse
		line(dst, x-3, y-h*0.55, x+3, y-h*0.45, 1.5, rgb(0xfaf8ee))
		rect(dst, x+3, y-h*0.42, 6, 5, rgb(0x6a6a5a))
		if gr >= 1 && math.Mod(t+x*0.01, 2) < 1 {
			circle(dst, x+6, y-h*0.44, 1.5, rgb(0xfaf8ee))
		}
	}
	return true
}
