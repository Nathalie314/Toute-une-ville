package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La pharmacie (15/12) : les laboratoires en arrière-boutique (deux rangées de cinq paillasses), le mur des
// armoires (remplies par derrière, depuis les laboratoires), la boutique et ses deux comptoirs, le camp des
// explorateurs à gauche, la route des livraisons au nord.

const (
	pharGreen = 0x2f9a6a
	pharDark  = 0x1f5a44
)

// pharMedCol : la couleur de chaque médicament (et de sa paillasse).
var pharMedCol = []uint32{0x9b8ad8, 0x7ab8d8, 0xb8c0c8, 0xd04a2a, 0x6ad0e8, 0xe890c0, 0xf5c518, 0xd08a2a, 0x2a7ad8, 0xd8b8e0}

// pharmaLook : les laborantins (blouse blanche, charlotte) ; staffLook.
func pharmaLook(n int) look {
	lk := lookFrom(n*7919 + 13)
	lk.shirt, lk.pants = 0xfbfbfb, 0x3a4a5a
	lk.hat = 6
	return lk
}

// pharmaGround : la route du nord, les laboratoires, le mur, la boutique, le camp, la route.
func (g *game) pharmaGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	// la route du nord (les camions de l'herboristerie)
	ry := sim.PharTop
	rect(dst, tl.X-10, ry, br.X-tl.X+20, 130, rgb(0x6f6f6f))
	for x := math.Floor(tl.X/120) * 120; x < br.X; x += 120 {
		rect(dst, x, ry+62, 60, 6, rgb(0xf2f2f2))
	}
	// le sentier des explorateurs, du camp vers la forêt (il traverse la route)
	a, _ := sim.PharTrailEnds()
	roundRect(dst, a.X-34, ry-60, 68, a.Y-ry+120, 30, rgb(0xc9a878))
	for y := ry + 10; y < ry+120; y += 30 {
		rect(dst, a.X-30, y, 60, 14, rgba(0xf2f2e6, 0.85)) // (un passage piéton)
	}
	// le camp : une clairière de terre battue
	c := sim.PharCamp()
	roundRect(dst, c.X, c.Y, c.W, c.H, 60, rgb(0xcdb48a))
	roundRect(dst, c.X+16, c.Y+16, c.W-32, c.H-32, 50, rgb(0xd9c39a))
	// le feu de camp
	fx, fy := c.X+c.W/2+60, c.Y+330.0
	for k := 0; k < 8; k++ {
		an := float64(k) * math.Pi / 4
		circle(dst, fx+math.Cos(an)*30, fy+math.Sin(an)*20, 9, rgb(0x8a8a82))
	}
	line(dst, fx-20, fy-8, fx+20, fy+8, 6, rgb(0x6e4322))
	line(dst, fx-20, fy+8, fx+20, fy-8, 6, rgb(0x6e4322))
	f := math.Abs(math.Sin(g.t * 7))
	ellipse(dst, fx, fy-6, 14, 12+6*f, rgb(0xf08a24))
	ellipse(dst, fx, fy-4, 7, 7+3*f, rgb(0xf5d24a))
	// le bâtiment : les laboratoires et la boutique
	x0, x1 := 960.0, p.W-60
	shop0 := 800.0
	slab(dst, x0-20, -660, x1-x0+40, sim.PharWallY+680, 10, 12, 0xb9c4c0)
	slab(dst, shop0-20, sim.PharWallY-20, x1-shop0+40, sim.PharDoorY-sim.PharWallY+40, 10, 12, 0xb9c4c0)
	// le sol des laboratoires : un lino clair, quadrillé
	rect(dst, x0, -640, x1-x0, sim.PharWallY+640, rgb(0xe6eef0))
	for x := x0; x < x1; x += 80 {
		line(dst, x, -640, x, sim.PharWallY, 1, rgba(0xa8b8c0, 0.5))
	}
	for y := -640.0; y < sim.PharWallY; y += 80 {
		line(dst, x0, y, x1, y, 1, rgba(0xa8b8c0, 0.5))
	}
	{ // (30/12) la porte des explorateurs, dans le mur de gauche, et son chemin de terre jusqu'au camp
		d := sim.PharExplDoor()
		cp := sim.PharCamp()
		roundRect(dst, cp.X+cp.W-30, d.Y-30, d.X-(cp.X+cp.W)+20, 60, 24, rgb(0xcdb48a))
		rect(dst, x0-24, d.Y-55, 30, 110, rgb(0xe6eef0))
		rect(dst, x0-30, d.Y-55, 6, 110, rgb(0x8a9a98))
		rect(dst, x0+4, d.Y-55, 6, 110, rgb(0x8a9a98))
	}
	// chaque paillasse : son coin, son nom
	for k := 0; k < sim.PharN; k++ {
		m := sim.PharMachBody(k)
		al := 0.55
		if !p.PharHas(k) {
			al = 0.2
		}
		roundRect(dst, m.X-60, m.Y-270, m.W+120, m.H+400, 24, rgba(pharMedCol[k], al*0.35))
	}
	// la boutique : un carrelage blanc et vert d'eau
	rect(dst, shop0, sim.PharWallY, x1-shop0, sim.PharDoorY-sim.PharWallY, rgb(0xf4f6f2))
	for x := shop0; x < x1; x += 70 {
		for y := sim.PharWallY; y < sim.PharDoorY; y += 70 {
			if int((x+y)/70)%2 == 0 {
				rect(dst, x+2, y+2, 66, 66, rgba(0xbfe0d0, 0.45))
			}
		}
	}
	// le mur des armoires (les armoires sont dedans) ; un passage à gauche, un autre à droite
	rect(dst, x0, sim.PharWallY-14, x1-x0-140, 28, rgb(0x8a9a98))
	rect(dst, x0, sim.PharWallY-14, x1-x0-140, 8, rgb(0xb0bcba))
	// la façade et la porte
	rect(dst, shop0-20, sim.PharDoorY-14, sim.PharDoorX-110-shop0+20, 28, rgb(0x8a9a98))
	rect(dst, sim.PharDoorX+110, sim.PharDoorY-14, x1+20-sim.PharDoorX-110, 28, rgb(0x8a9a98))
	roundRect(dst, sim.PharDoorX-110, sim.PharDoorY-10, 220, 20, 6, rgba(0x9ad8ff, 0.6))
	// le tapis de la porte, le chemin jusqu'à la route
	rect(dst, sim.PharDoorX-80, sim.PharDoorY+14, 160, sim.RoadY-sim.PharDoorY-30, rgb(0xd9d4c8))
	// les places derrière les comptoirs, tant que personne n'y est formé : c'est la tienne
	for i := 0; i < 2; i++ {
		if p.PharServerHired(i) {
			continue
		}
		z := sim.PharPlayerZone(i)
		roundRect(dst, z.X, z.Y, z.W, z.H, 12, rgba(0x7ed957, 0.35))
		strokeRect(dst, z.X, z.Y, z.W, z.H, 3, rgba(0x3a8a2a, 0.7))
	}
	road(dst, tl, br, sim.RoadY)
	// l'enseigne, sur le trottoir devant la porte
	gx := sim.PharDoorX
	roundRect(dst, gx-170, sim.PharDoorY+40, 340, 50, 10, rgb(pharGreen))
	drawPharCross(dst, gx-140, sim.PharDoorY+65, 16, g.t)
	drawPharCross(dst, gx+140, sim.PharDoorY+65, 16, g.t)
	say(dst, "PHARMACIE", gx, sim.PharDoorY+65, 26, true, 0, rgb(0xffffff))
}

// drawPharCross : la croix verte qui clignote doucement.
func drawPharCross(dst *ebiten.Image, x, y, r, t float64) {
	a := 0.75 + 0.25*math.Sin(t*3)
	rect(dst, x-r*0.35, y-r, r*0.7, r*2, rgba(0x7dff9a, a))
	rect(dst, x-r, y-r*0.35, r*2, r*0.7, rgba(0x7dff9a, a))
}

// pharOwnStation : ce que la pharmacie dessine elle-même.
func (g *game) drawPharmaStation(dst *ebiten.Image, p *sim.Place, s *sim.Station) bool {
	switch {
	case s.Kind == sim.Machine:
		drawPharBench(dst, s, g.t)
		return true
	case strings.HasPrefix(s.ID, "armoire_"):
		g.drawPharArmoire(dst, p, s)
		return true
	case strings.HasPrefix(s.ID, "comptoir_"):
		drawPharCounter(dst, s.Body, g.t)
		return true
	}
	return false
}

// drawPharBench : une paillasse de laboratoire : le plan carrelé blanc, les placards, la verrerie (un ballon
// sur son bec, des fioles de la couleur du remède), le mortier ; un microscope pour les plantes rares.
func drawPharBench(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	k := sim.PharMedK(s.Item)
	col := pharMedCol[k]
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.18))
	// les placards
	roundRect(dst, b.X, b.Y+50, b.W, b.H-50, 6, rgb(0xdfe6ea))
	for i := 0; i < 3; i++ {
		x := b.X + 8 + float64(i)*(b.W-16)/3
		strokeRect(dst, x, b.Y+62, (b.W-16)/3-6, b.H-72, 2, rgb(0xaab6bc))
		rect(dst, x+(b.W-16)/6-12, b.Y+72, 18, 4, rgb(0x7a8a90))
	}
	// le nom du remède, sur une plaque émaillée de sa couleur
	roundRect(dst, b.C().X-70, b.Y+b.H-36, 140, 28, 7, rgb(col))
	say(dst, tr.T(sim.Items[s.Item].Name), b.C().X, b.Y+b.H-22, 18, true, 0, rgb(0xffffff))
	// le plan de travail
	roundRect(dst, b.X-6, b.Y+30, b.W+12, 26, 5, rgb(0xfafcfc))
	rect(dst, b.X-6, b.Y+50, b.W+12, 6, rgb(0xb8c4c8))
	// le ballon sur son bec Bunsen
	bx, by := b.X+50, b.Y+30.0
	rect(dst, bx-4, by-22, 8, 22, rgb(0x5a6a70))
	if s.Working {
		f := math.Abs(math.Sin(t * 9))
		ellipse(dst, bx, by-26, 5, 6+3*f, rgb(0x4a8aff))
	}
	circle(dst, bx, by-48, 18, rgba(0xdff4ff, 0.8))
	ellipse(dst, bx, by-42, 15, 10, rgb(col))
	rect(dst, bx-5, by-82, 10, 20, rgba(0xdff4ff, 0.85))
	if s.Working {
		for q := 0; q < 3; q++ {
			ph := math.Mod(t*0.9+float64(q)/3, 1)
			circle(dst, bx+math.Sin(ph*7)*5, by-86-ph*40, 4+ph*6, rgba(0xffffff, 0.55*(1-ph)))
		}
	}
	// les fioles
	for i := 0; i < 4; i++ {
		x := b.X + 96 + float64(i)*18
		roundRect(dst, x-6, b.Y+4, 12, 28, 4, rgba(0xdff4ff, 0.85))
		h := 8 + float64((i*7)%4)*4
		roundRect(dst, x-5, b.Y+30-h, 10, h, 3, rgb(col))
	}
	// le mortier, la plante posée à côté
	ellipse(dst, b.X+b.W-70, b.Y+26, 18, 10, rgb(0xd8d2c8))
	ellipse(dst, b.X+b.W-70, b.Y+22, 13, 5, rgb(0x9a948a))
	pil := 0.0
	if s.Working {
		pil = math.Sin(t*8) * 4
	}
	line(dst, b.X+b.W-66, b.Y+20, b.X+b.W-52+pil, b.Y-4, 6, rgb(0xb8b2a8))
	if len(s.Inputs) > 0 && s.Buf[s.Inputs[0]] > 0 {
		drawItem(dst, s.Inputs[0], b.X+b.W-30, b.Y+18, 13)
	}
	if k > 0 { // le microscope
		mx := b.X + b.W - 120
		rect(dst, mx-12, b.Y+24, 24, 8, rgb(0x2b2b33))
		line(dst, mx, b.Y+24, mx+4, b.Y-10, 6, rgb(0x2b2b33))
		line(dst, mx+4, b.Y-10, mx-6, b.Y-26, 7, rgb(0x4a4a55))
	}
	// les boîtes prêtes, sur le plan
	for i := 0; i < min(s.Pile, 4); i++ {
		drawItem(dst, s.Item, b.X+b.W-24-float64(i)*12, b.Y+38-float64(i%2)*6, 9)
	}
}

// drawPharArmoire : une armoire vitrée dans le mur : ses étagères, ses boîtes, son prix.
func (g *game) drawPharArmoire(dst *ebiten.Image, p *sim.Place, s *sim.Station) {
	b := s.Body
	k := sim.PharMedK(s.Item)
	top := b.Y - 90
	h := b.Y + b.H - top
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, top, b.W, h, 8, rgb(0x6e8a80))
	roundRect(dst, b.X+8, top+8, b.W-16, h-16, 6, rgb(0xeef6f4))
	// trois étagères, les boîtes rangées (la part de l'armoire occupée)
	cols := 6
	slots := cols * 3
	n := 0
	if s.StockMax > 0 {
		n = int(math.Ceil(float64(s.Stock) / float64(s.StockMax) * float64(slots)))
	}
	for l := 0; l < 3; l++ {
		y := top + 46 + float64(l)*44
		rect(dst, b.X+10, y, b.W-20, 4, rgb(0xa0b4ae))
		for c := 0; c < cols; c++ {
			if l*cols+c < n {
				drawItem(dst, s.Item, b.X+30+float64(c)*36, y-15, 13)
			}
		}
	}
	// les portes vitrées : un reflet, la poignée
	line(dst, b.C().X, top+8, b.C().X, top+h-8, 3, rgb(0x6e8a80))
	polygon(dst, []V{{X: b.X + 20, Y: top + 10}, {X: b.X + 50, Y: top + 10}, {X: b.X + 20, Y: top + 60}}, rgba(0xffffff, 0.4))
	circle(dst, b.C().X-8, top+h/2, 3, rgb(0xd4af37))
	circle(dst, b.C().X+8, top+h/2, 3, rgb(0xd4af37))
	// l'étiquette : la couleur du remède, le prix
	roundRect(dst, b.X+20, top-24, b.W-40, 26, 6, rgb(pharMedCol[k]))
	say(dst, tr.T(sim.Items[s.Item].Name), b.C().X, top-11, 16, true, 0, rgb(0xffffff))
	price := money(sim.Items[s.Item].Price * g.sim.PriceMultOf(p))
	roundRect(dst, b.C().X-44, b.Y+b.H-30, 88, 24, 6, rgb(0xfff8e6))
	say(dst, price, b.C().X, b.Y+b.H-18, 15, true, 0, rgb(0x4a3a20))
	roundRect(dst, b.X+b.W-44, top+12, 40, 22, 7, rgba(0x2b2140, 0.85))
	say(dst, itoa(s.Stock), b.X+b.W-24, top+23, 15, true, 0, rgb(0xffffff))
	if s.Stock == 0 && math.Mod(g.t, 1) < 0.6 {
		roundRect(dst, b.C().X-34, top+h/2-13, 68, 26, 6, rgb(0xe74c3c))
		say(dst, tr.T("VIDE"), b.C().X, top+h/2, 17, true, 0, rgb(0xffffff))
	}
}

// drawPharCounter : un comptoir de pharmacie : le plateau blanc, la caisse, la croix verte sur la façade.
func drawPharCounter(dst *ebiten.Image, b sim.Rect, t float64) {
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x2f8a5e))
	roundRect(dst, b.X-6, b.Y-8, b.W+12, 22, 6, rgb(0xf6f8f6))
	drawPharCross(dst, b.C().X, b.Y+b.H/2+6, 14, t)
	// la caisse, sur le côté
	rx := b.X + b.W - 70
	roundRect(dst, rx, b.Y-40, 52, 36, 6, rgb(0x3a3a44))
	rect(dst, rx+6, b.Y-34, 40, 12, rgb(0x9ad8a0))
	// un présentoir de petits flacons
	for i := 0; i < 4; i++ {
		roundRect(dst, b.X+30+float64(i)*16, b.Y-26, 10, 20, 3, rgb(pharMedCol[i*3%10]))
	}
}

// pharmaDrawables : les pharmaciens, les patients, les explorateurs, les tentes, le panneau du camp.
func (g *game) pharmaDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	ph := p.Pha
	c := sim.PharCamp()
	// deux tentes et le panneau du camp
	for i, at := range []V{{X: c.X + 130, Y: c.Y + 200}, {X: c.X + c.W - 140, Y: c.Y + 200}} {
		at, i := at, i
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { upright(at.X, at.Y, func() { drawPharTent(dst, at, i) }) }})
	}
	sp := V{X: c.X + 120, Y: c.Y + c.H - 40}
	ds = append(ds, drawable{x: sp.X, y: sp.Y, fn: func() {
		upright(sp.X, sp.Y, func() {
			rect(dst, sp.X-4, sp.Y-70, 8, 70, rgb(0x6e4322))
			sign(dst, sp.X+60, sp.Y-80, tr.T("Camp des explorateurs"))
		})
	}})
	if ph == nil {
		return ds
	}
	if n := len(ph.Expl); n > 0 { // (30/12, demande : le tableau des voyages, à gauche du feu de camp)
		bx, by := c.X+25, c.Y+290
		ds = append(ds, drawable{x: bx, y: by - 400, fn: func() {
			h := 40 + 21*float64(n)
			roundRect(dst, bx+4, by+6, 250, h, 12, rgba(0x000000, 0.2))
			roundRect(dst, bx, by, 250, h, 12, rgb(0x6e4f2c))
			roundRect(dst, bx+5, by+5, 240, h-10, 9, rgb(0xf3e6c8))
			say(dst, "Voyages", bx+125, by+21, 18, true, 0, rgb(0x6e4322))
			for i := 0; i < n; i++ {
				txt := tr.F("{n} : au camp", "n", itoa(i+1))
				d, _, _ := p.PharExplWalking(i)
				switch left := p.PharExplLeft(i); {
				case d == 1:
					txt = tr.F("{n} : range sa plante", "n", itoa(i+1))
				case d == 2:
					txt = tr.F("{n} : revient au camp", "n", itoa(i+1))
				case left > 0:
					txt = tr.F("{n} : retour dans {t}", "n", itoa(i+1), "t", durShort(left))
				}
				sayFit(dst, txt, bx+18, by+44+21*float64(i), 16, true, -1, 220, rgb(0x4a3a28))
			}
		}})
	}
	for i, s := range ph.Servers {
		if s == nil {
			continue
		}
		s, i := s, i
		a := s.A
		ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() {
			lk := lookFrom(a.Look)
			lk.shirt, lk.pants, lk.badge = 0xffffff, 0x2f6a4a, true
			lk.woman, lk.long = i == 1, i == 1
			lk.skirt = 0
			if i == 1 {
				lk.skirt = 0x2f6a4a
			}
			if theftPlace == p.ID { // (des voleurs : ils lèvent les bras)
				lk.armsUp = true
				drawPerson(dst, a.Pos, a.Face, 0, false, lk, nil)
				return
			}
			drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving, lk, a.Carry)
		}})
	}
	for _, c := range ph.Patients {
		c := c
		if !c.Visible() {
			continue
		}
		ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y, fn: func() {
			lk := lookFrom(c.Look)
			lk.woman = c.Woman
			if !c.Woman {
				lk.skirt = 0
			}
			drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, c.Got)
		}})
		ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y + 2000, fn: func() { drawPharWants(dst, p, c) }})
	}
	for i := range ph.Expl {
		pos, vis, back := p.PharExplorerAt(i)
		if !vis {
			continue
		}
		i := i
		ds = append(ds, drawable{x: pos.X, y: pos.Y, fn: func() {
			lk := lookFrom(53011 + i*997)
			lk.shirt, lk.pants, lk.hat, lk.hatC, lk.boots = 0xb8a070, 0x6e6440, 1, 0xc9b27a, 0x4a3a28
			_ = back
			var carry []sim.Item
			if it := p.PharExplCarry(i); it >= 0 {
				carry = []sim.Item{it} // (30/12 : la plante qu'il va déposer, celle qui manque le plus)
			}
			face := V{Y: 1}
			if d, _, f := p.PharExplWalking(i); d > 0 && f.Len() > 0 {
				face = f
			}
			drawPerson(dst, pos, face, t, pos != sim.PharCampAt(i), lk, carry)
			// le sac à dos
			roundRect(dst, pos.X-18, pos.Y-112, 14, 34, 5, rgb(0x6a5a3a))
			if txt := p.PharExplSays(i); txt != "" { // (30/12, demande : « J'ai ramené… »)
				speechBubble(dst, pos.X+10, pos.Y-150, txt, 0x5a4a2a)
			}
		}})
	}
	// (30/12, demande) ce qu'il pense, quand il attend au camp : au-dessus du premier qui attend, une bulle de pensée
	for i := range ph.Expl {
		why := p.PharExplWhy(i)
		if why == 0 {
			continue
		}
		pos := sim.PharCampAt(i)
		txt := []string{"", "J'attends qu'une paillasse ait besoin d'une plante rare…", "Les réserves de plantes sont pleines…"}[why]
		ds = append(ds, drawable{x: pos.X, y: pos.Y + 3000, fn: func() { thoughtBubble(dst, pos.X+10, pos.Y-150, txt, 0x5a4a2a) }})
		break
	}
	return ds
}

// drawPharTent : une tente canadienne.
func drawPharTent(dst *ebiten.Image, at V, i int) {
	col := []uint32{0xc0623a, 0x4a7a5a}[i%2]
	ellipse(dst, at.X, at.Y+4, 110, 16, rgba(0x000000, 0.2))
	polygon(dst, []V{{X: at.X - 100, Y: at.Y}, {X: at.X, Y: at.Y - 120}, {X: at.X + 100, Y: at.Y}}, rgb(col))
	polygon(dst, []V{{X: at.X - 28, Y: at.Y}, {X: at.X, Y: at.Y - 80}, {X: at.X + 28, Y: at.Y}}, rgb(0x2b2b22))
	line(dst, at.X, at.Y-120, at.X, at.Y-140, 4, rgb(0x6e4322))
}

// drawPharWants : au-dessus d'un patient, ce dont il a besoin (une coche : on le lui a donné ; une croix :
// l'armoire était vide) et sa patience ; fâché, un nuage rouge.
func drawPharWants(dst *ebiten.Image, p *sim.Place, c *sim.PhaPatient) {
	x, y := c.Pos.X, c.Pos.Y-170
	if c.Angry {
		roundRect(dst, x-22, y-10, 44, 30, 10, rgb(0xe74c3c))
		say(dst, "!", x, y+5, 22, true, 0, rgb(0xffffff))
		return
	}
	n := len(c.Wants)
	if n == 0 { // (il s'enfuit devant les voleurs)
		return
	}
	w := float64(n)*34 + 12
	roundRect(dst, x-w/2, y-34, w, 40, 12, rgba(0xffffff, 0.93))
	j := 0
	for i, it := range c.Wants {
		ix := x - w/2 + 23 + float64(i)*34
		drawItem(dst, it, ix, y-14, 13)
		if i < c.Done {
			if j < len(c.Got) && c.Got[j] == it {
				j++
				circle(dst, ix+10, y-4, 7, rgb(0x3aa84a))
				line(dst, ix+6, y-4, ix+9, y, 2, rgb(0xffffff))
				line(dst, ix+9, y, ix+14, y-8, 2, rgb(0xffffff))
			} else {
				circle(dst, ix+10, y-4, 7, rgb(0xe74c3c))
				line(dst, ix+6, y-8, ix+14, y, 2, rgb(0xffffff))
				line(dst, ix+14, y-8, ix+6, y, 2, rgb(0xffffff))
			}
		}
	}
	y += 10
	pt := c.Patience(p)
	pc := uint32(0x7ed957)
	if pt < 0.5 {
		pc = 0xf5a623
	}
	if pt < 0.25 {
		pc = 0xff5a4a
	}
	roundRect(dst, x-40, y, 80, 8, 4, rgba(0x000000, 0.25))
	roundRect(dst, x-40, y, 80*pt, 8, 4, rgb(pc))
}

// pharmaHint : servir au comptoir ; sinon les conseils des ateliers (les plantes, les armoires).
func (g *game) pharmaHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	for i := 0; i < 2; i++ {
		if p.PharServerHired(i) || !p.PharWaiting(i) {
			continue
		}
		z := sim.PharPlayerZone(i)
		if z.Has(pl.Pos) {
			return "Reste derrière le comptoir : tu sers le patient.", V{}, false
		}
		return "Un patient attend au comptoir : passe derrière pour le servir, ou forme un pharmacien.", z.C(), true
	}
	if len(pl.Carry) > 0 {
		return g.workshopHint(p)
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Machine && s.Built && s.Pile > 0 && g.sim.Levels[p.ID+".ouvriers_"+s.Team] == 0 {
			return "Des boîtes sont prêtes : ramasse-les à la sortie de la paillasse, puis range-les dans leur armoire (par derrière).", s.OutZone.C(), true
		}
	}
	for _, s := range p.Stations { // (une paillasse sans laborantin : à toi de lui porter ses plantes)
		if s.Kind != sim.Machine || !s.Built || g.sim.Levels[p.ID+".ouvriers_"+s.Team] > 0 {
			continue
		}
		for _, in := range s.Inputs {
			if pal := p.Station("palette_" + itoa(int(in))); s.Buf[in] < 3 && pal != nil && pal.Pile > 0 {
				return "Va chercher des plantes à la réserve, au-dessus de la paillasse.", pal.Zone.C(), true
			}
		}
	}
	if pal := p.Station("palette_" + itoa(int(sim.Passiflore))); pal != nil && pal.Pile == 0 {
		return "La passiflore et la verveine arrivent de l'herboristerie : remplis son quai « → pharmacie ».", V{}, false
	}
	return "", V{}, false
}

// drawItemPharma : les neuf plantes rares et les dix remèdes.
func drawItemPharma(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.OrchideeBrumes || it > sim.Nacrelle {
		return false
	}
	leaf := rgb(0x4a8f3a)
	switch it {
	case sim.OrchideeBrumes: // une orchidée mauve dans la brume
		ellipse(dst, x, y+r*0.4, r*0.8, r*0.3, rgba(0xe0e8f0, 0.8))
		for k := 0; k < 5; k++ {
			a := float64(k)*2*math.Pi/5 - math.Pi/2
			ellipse(dst, x+math.Cos(a)*r*0.4, y-r*0.1+math.Sin(a)*r*0.4, r*0.32, r*0.22, rgb(0xc8a0e8))
		}
		circle(dst, x, y-r*0.1, r*0.2, rgb(0xf5e070))
	case sim.MousseArgent: // une touffe de mousse argentée
		for k := 0; k < 6; k++ {
			circle(dst, x-r*0.5+float64(k%3)*r*0.5, y-float64(k/3)*r*0.4+r*0.2, r*0.32, rgb([]uint32{0xb8c4c8, 0xd8e0e4}[k%2]))
		}
	case sim.RacineDragon: // une racine rouge tordue
		line(dst, x-r*0.6, y-r*0.6, x, y, r*0.3, rgb(0xb03a2a))
		line(dst, x, y, x-r*0.2, y+r*0.7, r*0.22, rgb(0xb03a2a))
		line(dst, x, y, x+r*0.6, y+r*0.4, r*0.18, rgb(0xd04a2a))
		ellipse(dst, x-r*0.6, y-r*0.75, r*0.3, r*0.15, leaf)
	case sim.FleurGivre: // une fleur en étoile, bleu glacier
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			line(dst, x, y, x+math.Cos(a)*r*0.85, y+math.Sin(a)*r*0.85, r*0.22, rgb(0x8ae0f8))
		}
		circle(dst, x, y, r*0.25, rgb(0xffffff))
	case sim.LysCimes: // un lys blanc
		line(dst, x, y+r*0.9, x, y, r*0.12, leaf)
		for _, dx := range []float64{-0.45, 0, 0.45} {
			polygon(dst, []V{{X: x, Y: y}, {X: x + dx*r - r*0.2, Y: y - r*0.8}, {X: x + dx*r + r*0.2, Y: y - r*0.8}}, rgb(0xfaf6f0))
		}
		circle(dst, x, y-r*0.1, r*0.12, rgb(0xf0a030))
	case sim.FougereSolaire: // une crosse de fougère dorée
		line(dst, x-r*0.2, y+r*0.9, x, y-r*0.8, r*0.12, rgb(0xb88a1a))
		for k := 0; k < 5; k++ {
			yy := y + r*0.6 - float64(k)*r*0.32
			ellipse(dst, x-r*0.35, yy, r*0.3, r*0.1, rgb(0xf5c518))
			ellipse(dst, x+r*0.3, yy-r*0.05, r*0.3, r*0.1, rgb(0xf5c518))
		}
	case sim.ChampAmbre: // un champignon couleur d'ambre
		rect(dst, x-r*0.18, y-r*0.1, r*0.36, r*0.8, rgb(0xf4ead8))
		ellipse(dst, x, y-r*0.2, r*0.8, r*0.5, rgb(0xd08a2a))
		circle(dst, x-r*0.3, y-r*0.35, r*0.1, rgb(0xf5d080))
		circle(dst, x+r*0.25, y-r*0.4, r*0.08, rgb(0xf5d080))
	case sim.LotusAzur: // un lotus bleu sur sa feuille
		ellipse(dst, x, y+r*0.5, r*0.9, r*0.3, rgb(0x3a8a4a))
		for _, dx := range []float64{-0.45, -0.15, 0.15, 0.45} {
			ellipse(dst, x+dx*r, y, r*0.22, r*0.5, rgb(0x2a7ad8))
		}
		ellipse(dst, x, y-r*0.1, r*0.2, r*0.5, rgb(0x6aa8f0))
	case sim.BaieNacre: // une grappe de baies nacrées
		line(dst, x, y-r*0.9, x, y-r*0.3, r*0.08, leaf)
		for k := 0; k < 5; k++ {
			cx := x + float64(k%3-1)*r*0.38
			cy := y - r*0.1 + float64(k/3)*r*0.45
			circle(dst, cx, cy, r*0.28, rgb(0xeee4f0))
			circle(dst, cx-r*0.08, cy-r*0.08, r*0.08, rgb(0xffffff))
		}
	default: // un remède
		k := sim.PharMedK(it)
		col := rgb(pharMedCol[k])
		switch k {
		case 1, 3: // un flacon de sirop
			roundRect(dst, x-r*0.5, y-r*0.5, r, r*1.3, r*0.2, rgb(0x8a4a1a))
			rect(dst, x-r*0.2, y-r*0.85, r*0.4, r*0.4, rgb(0x2b2b33))
			roundRect(dst, x-r*0.4, y-r*0.2, r*0.8, r*0.6, r*0.1, col)
		case 2: // un tube de pommade
			polygon(dst, []V{{X: x - r*0.8, Y: y - r*0.4}, {X: x + r*0.5, Y: y - r*0.4}, {X: x + r*0.5, Y: y + r*0.4}, {X: x - r*0.8, Y: y + r*0.4}}, rgb(0xeef0f2))
			rect(dst, x+r*0.5, y-r*0.2, r*0.35, r*0.4, col)
			rect(dst, x-r*0.5, y-r*0.15, r*0.7, r*0.3, col)
		case 8: // un flacon de collyre
			roundRect(dst, x-r*0.4, y-r*0.3, r*0.8, r*1.1, r*0.2, rgb(0xf4f6f8))
			polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.3}, {X: x, Y: y - r}, {X: x + r*0.25, Y: y - r*0.3}}, col)
			rect(dst, x-r*0.3, y, r*0.6, r*0.3, col)
		case 6: // un pot de vitamines
			roundRect(dst, x-r*0.6, y-r*0.5, r*1.2, r*1.2, r*0.2, rgb(0xfff4c0))
			rect(dst, x-r*0.65, y-r*0.7, r*1.3, r*0.3, col)
			circle(dst, x, y+r*0.1, r*0.3, col)
		default: // une boîte de comprimés
			roundRect(dst, x-r*0.75, y-r*0.55, r*1.5, r*1.1, r*0.12, rgb(0xfafafa))
			rect(dst, x-r*0.75, y-r*0.55, r*1.5, r*0.35, col)
			rect(dst, x-r*0.12, y-r*0.02, r*0.24, r*0.5, rgb(pharGreen))
			rect(dst, x-r*0.32, y+r*0.12, r*0.64, r*0.22, rgb(pharGreen))
		}
	}
	return true
}
