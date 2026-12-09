package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le dessin du zoo : allées, enclos (chacun son paysage), clôtures, auges, entrepôt,
// animaux, soigneurs et leurs voiturettes.

// ---------------------------------------------------------------- le sol

var zooBiomeCol = map[string][2]uint32{ // sol, détails
	"savane":   {0xd9c47e, 0xb99c52},
	"prairie":  {0x8fc46c, 0x74ab55},
	"montagne": {0xa3aa9c, 0x868d80},
	"desert":   {0xebd295, 0xd8b86e},
	"froid":    {0xf1f6fa, 0xd2e6f1},
	"amazonie": {0x4c9a52, 0x37803f},
	"eau":      {0x3d9bd8, 0x72c3ef},
}

func (g *game) zooGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	vis := func(r sim.Rect) bool {
		return r.X < br.X && r.X+r.W > tl.X && r.Y < br.Y && r.Y+r.H > tl.Y
	}
	pw := sim.ZooPathW
	// les allées : le grand tour, les passages, l'avenue (de l'allée du haut à l'entrée), le chemin de l'entrepôt
	bands := []sim.Rect{
		{X: 200, Y: sim.ZooPathT, W: sim.ZooW - 400, H: pw},
		{X: 200, Y: sim.ZooPathB, W: sim.ZooW - 400, H: pw},
		{X: sim.ZooRingL, Y: sim.ZooPathT, W: pw, H: sim.ZooPathB - sim.ZooPathT + pw},
		{X: sim.ZooRingR, Y: sim.ZooPathT, W: pw, H: sim.ZooPathB - sim.ZooPathT + pw},
		{X: sim.ZooRingL, Y: sim.ZooPassY, W: sim.ZooAvX - sim.ZooRingL, H: pw},
		{X: sim.ZooAvX, Y: sim.ZooPassY, W: sim.ZooRingR - sim.ZooAvX + pw, H: pw},
		{X: sim.ZooAvX - pw/2, Y: sim.ZooPathT, W: pw, H: sim.ZooPlazaY + 40 - sim.ZooPathT},
		{X: sim.ZooStoreX + 100, Y: sim.ZooPathB, W: sim.ZooStoreW - 200, H: sim.ZooLoadY + 40 - sim.ZooPathB},
	}
	for i, b := range bands {
		if vis(b.Grow(60)) {
			sandBand(dst, b.X, b.Y, b.W, b.H, 40+i)
		}
	}
	for i, b := range bands { // (les dalles par-dessus, pour qu'aucune bosse ne les recouvre)
		if vis(b.Grow(60)) {
			zooPaving(dst, b, tl, br, 40+i)
		}
	}
	// les jardins des bâtiments uniques
	for i := range sim.ZooBuilds {
		if vis(sim.ZooBuildZone(i).Grow(40)) {
			zooGardenGround(dst, p, i, g.t)
		}
	}
	// les zones de restauration : de grandes places pavées (le passage les traverse)
	for side := 0; side < 2; side++ {
		c := sim.ZooCourtRect(side).Grow(60)
		if vis(c) {
			roundRect(dst, c.X, c.Y, c.W, c.H, 50, rgb(0xc9b48e))
			roundRect(dst, c.X+12, c.Y+12, c.W-24, c.H-24, 44, rgb(0xeadfc4))
			for y := c.Y + 70; y < c.Y+c.H-50; y += 140 {
				for x := c.X + 70; x < c.X+c.W-50; x += 140 {
					rect(dst, x-3, y-3, 6, 6, rgba(0xb8a682, 0.5))
				}
			}
			zooCourtGround(dst, side)
		}
	}
	// la place de l'entrée (les caisses), la grille, la route et le parking
	pv := sim.ZooPlazaY
	roundRect(dst, sim.ZooAvX-1500, pv, 3000, sim.RoadY-14-pv, 40, rgb(0xcfbf9c))
	roundRect(dst, sim.ZooAvX-1490, pv+10, 2980, sim.RoadY-34-pv, 36, rgb(0xe8dcc0))
	fy := sim.RoadY - 26.0
	for x := math.Floor(math.Max(0, tl.X)/40) * 40; x < math.Min(sim.ZooW, br.X+40); x += 40 {
		if math.Abs(x-sim.ZooAvX) < 1000 {
			continue
		}
		line(dst, x, fy-40, x, fy, 3, rgb(0x4a5a3a))
	}
	line(dst, 0, fy-40, sim.ZooAvX-1000, fy-40, 4, rgb(0x4a5a3a))
	line(dst, sim.ZooAvX+1000, fy-40, sim.ZooW, fy-40, 4, rgb(0x4a5a3a))
	drawBigParking(dst, p, tl, br, sim.ZooBusBay)
	roundRect(dst, sim.ZooStoreX-60, sim.ZooLoadY-180, sim.ZooStoreW+120, sim.ZooStoreY+sim.ZooStoreH+40-(sim.ZooLoadY-180), 30, rgb(0xb9b2a2))
	// les enclos
	for _, e := range p.Zoo.Encs {
		r := e.K.R
		if !vis(r.Grow(80)) {
			continue
		}
		if !p.ZooEncOpen(e) { // pas encore acheté : un terrain en friche, bordé de pointillés
			for x := r.X; x < r.X+r.W; x += 60 {
				rect(dst, x, r.Y, 30, 6, rgba(0xffffff, 0.35))
				rect(dst, x, r.Y+r.H-6, 30, 6, rgba(0xffffff, 0.35))
			}
			for y := r.Y; y < r.Y+r.H; y += 60 {
				rect(dst, r.X, y, 6, 30, rgba(0xffffff, 0.35))
				rect(dst, r.X+r.W-6, y, 6, 30, rgba(0xffffff, 0.35))
			}
			continue
		}
		zooBiome(dst, e, tl, br)
	}
}

// zooBiome : le paysage d'un enclos acheté (sol, détails, eau), sa clôture et ses auges.
func zooBiome(dst *ebiten.Image, e *sim.ZooEnc, tl, br V) {
	r := e.K.R
	c := zooBiomeCol[e.K.Biome]
	rect(dst, r.X, r.Y, r.W, r.H, rgb(c[0]))
	seed := e.Idx*131 + 7
	switch e.K.Biome {
	case "eau": // un grand bassin, bordé de pierre ; des reflets
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xd8cfb8))
		roundRect(dst, r.X+40, r.Y+40, r.W-80, r.H-80, 80, rgb(0x2f86c4))
		roundRect(dst, r.X+60, r.Y+60, r.W-120, r.H-120, 70, rgb(c[0]))
		for i := 0; i < 26; i++ {
			x := r.X + 120 + hash2(seed, i, 1)*(r.W-240)
			y := r.Y + 120 + hash2(seed, i, 2)*(r.H-240)
			rect(dst, x, y, 50+40*hash2(seed, i, 3), 5, rgba(0xffffff, 0.35))
		}
	case "froid":
		if e.K.Diet == sim.ZooFish { // la banquise : la moitié du fond est une eau glacée
			roundRect(dst, r.X+60, r.Y+60, r.W-120, r.H*0.45, 60, rgb(0x5aa8d8))
			for i := 0; i < 10; i++ {
				x := r.X + 120 + hash2(seed, i, 1)*(r.W-300)
				y := r.Y + 90 + hash2(seed, i, 2)*(r.H*0.45-80)
				roundRect(dst, x, y, 70+60*hash2(seed, i, 3), 36, 14, rgb(0xeaf4fb))
			}
		}
		for i := 0; i < 40; i++ {
			x := r.X + hash2(seed, i, 4)*r.W
			y := r.Y + hash2(seed, i, 5)*r.H
			if e.K.Diet == sim.ZooFish && y < r.Y+r.H*0.5 {
				continue
			}
			ellipse(dst, x, y, 40+30*hash2(seed, i, 6), 14, rgb(c[1]))
		}
	case "desert":
		for i := 0; i < 14; i++ {
			x := r.X + 100 + hash2(seed, i, 1)*(r.W-200)
			y := r.Y + 100 + hash2(seed, i, 2)*(r.H-200)
			w := 160 + 140*hash2(seed, i, 3)
			ellipse(dst, x, y, w, w*0.28, rgb(c[1]))
			ellipse(dst, x-w*0.15, y-w*0.06, w*0.8, w*0.18, rgb(c[0]))
		}
	case "montagne":
		for i := 0; i < 30; i++ {
			x := r.X + hash2(seed, i, 1)*r.W
			y := r.Y + hash2(seed, i, 2)*r.H
			ellipse(dst, x, y, 30+40*hash2(seed, i, 3), 16+16*hash2(seed, i, 4), rgb(c[1]))
		}
		for i := 0; i < 24; i++ {
			x := r.X + hash2(seed, i, 7)*r.W
			y := r.Y + hash2(seed, i, 8)*r.H
			ellipse(dst, x, y, 50, 22, rgb(0x93ad7a))
		}
	default: // touffes d'herbe, fleurs, feuilles
		for i := 0; i < 70; i++ {
			x := r.X + 20 + hash2(seed, i, 1)*(r.W-40)
			y := r.Y + 20 + hash2(seed, i, 2)*(r.H-40)
			ellipse(dst, x, y, 18+16*hash2(seed, i, 3), 8, rgb(c[1]))
			if e.K.Biome == "prairie" && i%3 == 0 {
				circle(dst, x+10, y-4, 4, rgb([]uint32{0xffffff, 0xffe066, 0xff8fb8}[i%3/1%3]))
			}
		}
		if e.K.Biome == "amazonie" || e.K.Biome == "savane" { // une mare
			mx, my := r.X+r.W*0.7, r.Y+r.H*0.35
			ellipse(dst, mx, my, 160, 70, rgb(0x6e8f5a))
			ellipse(dst, mx, my, 146, 60, rgb(0x4aa0cf))
			ellipse(dst, mx-30, my-14, 60, 14, rgba(0xffffff, 0.3))
		}
	}
	// la clôture : blanche à lisse rose (une vitre autour des bassins)
	if e.K.Biome == "eau" {
		strokeRect(dst, r.X, r.Y, r.W, r.H, 10, rgba(0xbfe6ff, 0.9))
		strokeRect(dst, r.X+3, r.Y+3, r.W-6, r.H-6, 3, rgba(0xffffff, 0.9))
	} else {
		zooFence(dst, r)
	}
}

// ---------------------------------------------------------------- les objets

func (g *game) zooDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, tl, br V) []drawable {
	t := g.t
	in := func(v V, m float64) bool {
		return v.X > tl.X-m && v.X < br.X+m && v.Y > tl.Y-m && v.Y < br.Y+m+80
	}
	for _, e := range p.Zoo.Encs {
		e := e
		if !p.ZooEncOpen(e) {
			continue
		}
		r := e.K.R
		if !(r.X < br.X+200 && r.X+r.W > tl.X-200 && r.Y < br.Y+300 && r.Y+r.H > tl.Y-200) {
			continue
		}
		// le panneau de l'enclos, contre la clôture de l'allée
		sp := zooSignAt(e.K)
		ds = append(ds, drawable{x: sp.X, y: sp.Y, fn: func() { sign(dst, sp.X, sp.Y-40, e.K.Name) }})
		// les auges achetées
		for i, tr := range e.Troughs[:p.ZooTroughs(e)] {
			tr := tr
			_ = i
			ds = append(ds, drawable{x: tr.Pos.X, y: tr.Pos.Y - 8, fn: func() { drawZooTrough(dst, e, tr) }})
		}
		// les décors (arbres, rochers, glaçons…)
		for _, pr := range zooProps(e) {
			pr := pr
			if in(pr.at, 200) {
				ds = append(ds, drawable{x: pr.at.X, y: pr.at.Y, fn: func() { drawZooProp(dst, pr, t) }})
			}
		}
		for _, a := range e.Animals {
			a := a
			if in(a.Pos, 200) {
				ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawZooAnimal(dst, a, t) }})
			}
		}
		for _, kp := range e.Keepers {
			kp := kp
			if !in(kp.Cart, 200) && !in(kp.A.Pos, 200) {
				continue
			}
			if kp.InCart {
				ds = append(ds, drawable{x: kp.Cart.X, y: kp.Cart.Y, fn: func() {
					scaled(kp.Cart.X, kp.Cart.Y, 0.72, func() {
						drawGolfCart(dst, kp.Cart, kp.CartF, 0x3f8f4a, kp.Load, func() { drawAgent(dst, "zoo", kp.A, 0) })
					})
				}})
				continue
			}
			ds = append(ds, drawable{x: kp.Cart.X, y: kp.Cart.Y, fn: func() {
				scaled(kp.Cart.X, kp.Cart.Y, 0.72, func() { drawGolfCart(dst, kp.Cart, kp.CartF, 0x3f8f4a, kp.Load, nil) })
			}})
			ds = append(ds, drawable{x: kp.A.Pos.X, y: kp.A.Pos.Y, fn: func() {
				drawAgent(dst, "zoo", kp.A, t)
				if kp.Hand > 0 {
					drawItem(dst, sim.ZooFood(e.K.Diet), kp.A.Pos.X, kp.A.Pos.Y-104, 16)
				}
			}})
		}
	}
	ds = g.zooDecorDrawables(dst, p, ds, in)
	return g.zooVisitDrawables(dst, p, ds, in)
}

// zooVisitDrawables : les caisses, les zones de restauration (réserves, stands, tables) et les
// visiteurs.
func (g *game) zooVisitDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, in func(V, float64) bool) []drawable {
	t := g.t
	z := p.Zoo
	for _, r := range z.Regs {
		r := r
		if !p.ParcRegOpen(r) || !in(r.Pos, 300) {
			continue
		}
		ds = append(ds, drawable{x: r.Pos.X, y: r.Pos.Y + 30, fn: func() { drawParcBooth(dst, p, r) }})
		if c := r.Cashier; c != nil {
			ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y, fn: func() { drawAgent(dst, p.ID, c, t) }})
		}
	}
	for _, c := range z.Courts {
		c := c
		open := false
		for _, s := range c.Stands {
			open = open || s.Built()
		}
		rv := sim.ZooReserve(c.Side)
		if in(rv.C(), 1200) {
			ds = append(ds, drawable{x: rv.C().X, y: rv.Y + rv.H, fn: func() {
				building(dst, rv, 0xd8c7a2, 0x9a5a3a)
				for i := 0; i < 7; i++ {
					x := rv.X + 40 + float64(i)*265
					rect(dst, x+20, rv.Y+rv.H-110, 150, 100, rgb(0x6e6656))
				}
				sign(dst, rv.C().X, rv.Y+60, "Réserve")
			}})
		}
		for k := 0; k < p.ZooTables(c.Side); k++ {
			at := sim.ZooTableAt(c.Side, k)
			if in(at, 200) {
				ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawPicnicTable(dst, at) }})
			}
		}
		for _, s := range c.Stands {
			if a := s.Staff; a != nil && in(a.Pos, 200) {
				ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, "zoostand", a, t) }})
			}
		}
		_ = open
		ds = g.zooCourtDecor(dst, c.Side, ds, in)
	}
	for _, v := range z.Visitors {
		v := v
		if v.State == sim.VCarState() || v.State == sim.VGoneState() || !in(v.Pos, 150) || (v.Zoo != nil && v.Zoo.Inside) {
			continue // (dans un bâtiment unique : on ne le voit pas)
		}
		if t, ok := v.ZooAtTable(); ok { // assis à une table : vu de dessus, son plat devant lui
			d := V{Y: math.Copysign(1, t.Y-v.Pos.Y)}
			zv := v.Zoo
			ds = append(ds, drawable{x: v.Pos.X, y: math.Max(v.Pos.Y, t.Y+1), fn: func() {
				pl := v.Pos.Add(d.Mul(46))
				ellipse(dst, pl.X, pl.Y, 17, 9, rgb(0xffffff))
				drawItem(dst, zv.It, pl.X, pl.Y-3, 10)
				drawSeatedTop(dst, v.Pos, d, lookFrom(v.Look))
			}})
			continue
		}
		ds = append(ds, drawable{x: v.Pos.X, y: v.Pos.Y, fn: func() {
			drawVisitor(dst, v)
			if zv := v.Zoo; zv != nil && zv.Snack > 0 { // (il mange en marchant : un stand d'un coin)
				drawItem(dst, zv.It, v.Pos.X+18, v.Pos.Y-62, 12)
			}
			if zv := v.Zoo; zv != nil && zv.Eating {
				drawItem(dst, zv.It, v.Pos.X+18, v.Pos.Y-62, 12)
				if zv.Standing { // debout, faute de place : il n'est pas content
					say(dst, "…", v.Pos.X, v.Pos.Y-150, 22, true, 0, rgb(0xc0504d))
				}
			}
		}})
	}
	return ds
}

// drawPicnicTable : une table de pique-nique vue de dessus (son modèle : planches de bois clair,
// un banc de deux planches de chaque côté, les pieds visibles entre le banc et la table).
func drawPicnicTable(dst *ebiten.Image, at V) {
	x, y := at.X, at.Y
	seed := int(x)*7 + int(y)*13
	const W, BW = 230.0, 216.0 // la table, les bancs
	ellipse(dst, x+6, y+10, W*0.55, 92, rgba(0x000000, 0.13))
	// les pieds (entre les bancs et la table)
	for _, lx := range []float64{-W/2 + 40, W/2 - 52} {
		for _, ly := range []float64{y - 46, y + 38} {
			rect(dst, x+lx, ly, 12, 18, rgb(0xc88a5c))
			rect(dst, x+lx+8, ly, 4, 18, rgb(0xa86e44))
		}
	}
	plank := func(px, py, w, h float64, k int) {
		rect(dst, px, py, w, h, rgb(0xdca06f))
		rect(dst, px, py, w, 2, rgb(0xeab88c))     // le bord éclairé
		rect(dst, px, py+h-2, w, 2, rgb(0xb07448)) // l'ombre du joint
		rect(dst, px, py, 3, h, rgb(0xc4875a))     // les bouts
		rect(dst, px+w-3, py, 3, h, rgb(0xc4875a))
		// le fil du bois et un nœud
		for g := 0; g < 3; g++ {
			gx := px + 10 + hash2(seed, k*5+g, 3)*(w-60)
			gy := py + 3 + hash2(seed, k*5+g, 4)*(h-7)
			line(dst, gx, gy, gx+20+hash2(seed, k*5+g, 5)*40, gy+0.6, 1.2, rgba(0xb8784a, 0.55))
		}
		if hash2(seed, k, 6) > 0.4 {
			kx := px + 20 + hash2(seed, k, 7)*(w-40)
			ellipse(dst, kx, py+h/2, 3, 1.6, rgba(0x8a5232, 0.7))
		}
	}
	// banc du haut, la table (5 planches), banc du bas
	plank(x-BW/2, y-80, BW, 16, 0)
	plank(x-BW/2, y-63, BW, 16, 1)
	for k := 0; k < 5; k++ {
		plank(x-W/2, y-30+float64(k)*14, W, 13, 2+k)
	}
	plank(x-BW/2, y+56, BW, 16, 7)
	plank(x-BW/2, y+73, BW, 16, 8)
}

// drawZooStand : un stand de la zone de restauration (son produit, son stock).
func drawZooStand(dst *ebiten.Image, s *sim.Station, sold bool) {
	b := s.Body
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.6, 16, rgba(0x000000, 0.2))
	roundRect(dst, b.X, b.Y+30, b.W, b.H-30, 8, rgb(0xf3ead8)) // le comptoir
	rect(dst, b.X, b.Y+b.H-24, b.W, 24, rgb(0x2f8a4a))         // le bas
	for k := 0.0; k < b.W; k += 40 {                           // l'auvent rayé
		c := rgb(0x2f8a4a)
		if int(k/40)%2 == 1 {
			c = rgb(0xffffff)
		}
		rect(dst, b.X+k, b.Y-10, math.Min(40, b.W-k), 40, c)
	}
	drawItem(dst, s.Item, b.C().X, b.Y+68, 24)
	c := rgb(0x3a3a3a)
	if s.Stock == 0 {
		c = rgb(0xd9534f)
	}
	say(dst, itoa(s.Stock), b.C().X, b.Y+b.H-8, 15, true, 0, rgb(0xffffff))
	_ = c
	if s.Stock == 0 {
		say(dst, "!", b.C().X, b.Y-40, 30, true, 0, rgb(0xd9534f))
	}
	_ = sold
}

// zooSignAt : le panneau d'un enclos (dans le coin, contre la clôture de l'allée).
func zooSignAt(ek *sim.ZooEncKind) V {
	r := ek.R
	switch ek.Front {
	case 0:
		return V{X: r.X + r.W - 220, Y: r.Y + 40}
	case 1:
		return V{X: r.X + r.W - 150, Y: r.Y + r.H - 30}
	case 2:
		return V{X: r.X + r.W - 220, Y: r.Y + r.H - 20}
	}
	return V{X: r.X + 150, Y: r.Y + r.H - 30}
}

// drawZooStation : les clôtures (dessinées avec le sol) et l'entrepôt.
func (g *game) drawZooStation(dst *ebiten.Image, p *sim.Place, s *sim.Station) bool {
	switch {
	case strings.HasPrefix(s.ID, "cl_"):
		return true
	case strings.HasPrefix(s.ID, "zstand_"):
		if s.Built {
			drawZooStand(dst, s, false)
			for _, c := range p.Zoo.Courts { // (fermé : commande du zoo ratée)
				for _, st := range c.Stands {
					if st.St == s && st.Closed > 0 {
						drawClosedSign(dst, s.Body.C().X, s.Body.C().Y+10, st.Closed)
					}
				}
			}
		}
		return true
	case strings.HasPrefix(s.ID, "zcoin_"):
		if s.Built {
			for _, c := range p.Zoo.Corners {
				if c.St == s {
					drawZooCorner(dst, c, g.t)
				}
			}
		}
		return true
	case strings.HasPrefix(s.ID, "zb_"):
		if s.Built {
			for i, b := range sim.ZooBuilds {
				if "zb_"+b.ID == s.ID {
					drawZooBuild(dst, i, g.t)
				}
			}
		}
		return true
	case s.ID == "entrepot_zoo":
		b := s.Body
		building(dst, b, 0xc9b79a, 0x6b7f4a)
		for i := 0; i < 3; i++ { // les portes des quais
			x := b.X + 190 + float64(i)*480
			rect(dst, x, b.Y+b.H-150, 230, 136, rgb(0x6e6656))
			for y := b.Y + b.H - 140; y < b.Y+b.H-20; y += 18 {
				line(dst, x+6, y, x+224, y, 2, rgb(0x857c69))
			}
		}
		sign(dst, b.C().X, b.Y+70, "Entrepôt")
		return true
	}
	return false
}

// drawZooTrough : une auge (foin, viande, poissons), plus ou moins pleine.
func drawZooTrough(dst *ebiten.Image, e *sim.ZooEnc, tr *sim.ZooTrough) {
	x, y := tr.Pos.X, tr.Pos.Y
	vert := e.K.Front == 1 || e.K.Front == 3
	w, h := 58.0, 30.0
	if vert {
		w, h = 34, 54
	}
	ellipse(dst, x+4, y+h/2+4, w*0.6, 8, rgba(0x000000, 0.18))
	roundRect(dst, x-w/2, y-h/2, w, h, 8, rgb(0x7a5230))
	roundRect(dst, x-w/2+5, y-h/2+5, w-10, h-10, 5, rgb(0x4e331c))
	if tr.Food <= 0 {
		return
	}
	k := float64(tr.Food) / sim.ZooTroughCap
	switch e.K.Diet {
	case sim.ZooCarn:
		for i := 0; i < tr.Food && i < 6; i++ {
			ox, oy := (float64(i%3)-1)*w*0.22, (float64(i/3)-0.5)*h*0.3
			ellipse(dst, x+ox, y+oy, 7, 5, rgb(0xb83a3a))
			circle(dst, x+ox+3, y+oy-1, 2, rgb(0xf3e3d3))
		}
	case sim.ZooFish:
		for i := 0; i < tr.Food && i < 6; i++ {
			ox, oy := (float64(i%3)-1)*w*0.22, (float64(i/3)-0.5)*h*0.3
			ellipse(dst, x+ox, y+oy, 8, 3.5, rgb(0x9fb4c4))
		}
	default:
		roundRect(dst, x-w/2+6, y-h/2+6+(h-12)*(1-k), w-12, (h-12)*k, 4, rgb(0xe3c45a))
		for i := 0; i < 4; i++ {
			line(dst, x-w/3+float64(i)*w/5, y-h/2+6+(h-12)*(1-k), x-w/3+float64(i)*w/5+5, y-h/2-2+(h-12)*(1-k), 2, rgb(0xc9a83a))
		}
	}
}

// ---------------------------------------------------------------- décors des enclos

type zooProp struct {
	at   V
	kind string
	k    float64
	v    int // (la forme, pour les rochers)
}

var zooPropCache = map[int][]zooProp{}

// zooProps : quelques décors au fond de l'enclos (loin des auges), selon le paysage.
func zooProps(e *sim.ZooEnc) []zooProp {
	if ps, ok := zooPropCache[e.Idx]; ok {
		return ps
	}
	kinds := map[string][]string{
		"savane": {"acacia", "baobab", "acacia", "rocher"}, "prairie": {"chene", "chene", "buisson"},
		"montagne": {"pic", "pic", "sapin"}, "desert": {"palmier", "arbre_dragon", "rocher_d", "agave", "cactus", "parasol", "piton", "agave", "rocher_d"},
		"froid": {"sapin_neige", "glacon", "glacon"}, "amazonie": {"tropical", "amaz_rond", "palmier_j", "fougere", "paletuvier", "amaz_etage"},
		"eau": {"rocher_eau"},
	}[e.K.Biome]
	n := 7
	if e.K.Biome == "amazonie" { // (une forêt humide : beaucoup d'arbres, partout sauf devant l'allée)
		n = 30
	}
	if e.K.Biome == "eau" {
		n = 3
	}
	if e.K.Biome == "desert" {
		n = 9
	}
	var ps []zooProp
	gapX, gapY := 230.0, 150.0
	if e.K.Biome == "amazonie" {
		gapX, gapY = 170, 110
	}
	for i := 0; i < n; i++ {
		var at V
		for try := 0; try < 12; try++ { // (pas deux décors l'un sur l'autre : on retire au sort)
			at = zooPropAt(e, i, try)
			ok := true
			for _, q := range ps {
				if math.Abs(q.at.X-at.X) < gapX && math.Abs(q.at.Y-at.Y) < gapY {
					ok = false
				}
			}
			if ok {
				break
			}
		}
		ps = append(ps, zooProp{at: at, kind: kinds[i%len(kinds)], k: 0.8 + 0.5*hash2(e.Idx, i, 13), v: int(hash2(e.Idx, i, 14) * 6)})
	}
	zooPropCache[e.Idx] = ps
	return ps
}

// zooPropAt : une place au fond de l'enclos (loin de l'allée) pour le décor i (try : autre tirage).
func zooPropAt(e *sim.ZooEnc, i, try int) V {
	r := e.K.R
	{
		u, v := hash2(e.Idx, i+100*try, 11), hash2(e.Idx, i+100*try, 12)
		var at V
		if e.K.Biome == "amazonie" { // tout l'enclos, moins une bande devant l'allée (les auges)
			x0, y0, x1, y1 := r.X+100, r.Y+130, r.X+r.W-100, r.Y+r.H-60
			switch e.K.Front {
			case 0:
				y0 += 300
			case 1:
				x1 -= 320
			case 2:
				y1 -= 300
			default:
				x0 += 320
			}
			return V{X: x0 + u*(x1-x0), Y: y0 + v*(y1-y0)}
		}
		switch e.K.Front {
		case 0:
			at = V{X: r.X + 120 + u*(r.W-240), Y: r.Y + r.H*0.55 + v*(r.H*0.4)}
		case 1:
			at = V{X: r.X + 120 + u*(r.W*0.5), Y: r.Y + 140 + v*(r.H-220)}
		case 2:
			at = V{X: r.X + 120 + u*(r.W-240), Y: r.Y + 160 + v*(r.H*0.4)}
		default:
			at = V{X: r.X + r.W*0.45 + u*(r.W*0.5), Y: r.Y + 140 + v*(r.H-220)}
		}
		if e.K.Biome == "froid" && e.K.Diet == sim.ZooFish {
			at.Y = r.Y + r.H*0.6 + v*r.H*0.3
		}
		return at
	}
}

func drawZooProp(dst *ebiten.Image, pr zooProp, t float64) {
	x, y, k := pr.at.X, pr.at.Y, pr.k
	shadow := func(rx float64) { ellipse(dst, x+10, y+4, rx, rx*0.3, rgba(0x000000, 0.18)) }
	switch pr.kind {
	case "acacia": // tronc évasé au pied, branches en éventail, large couronne plate en nuage
		shadow(110 * k)
		wood := rgb(0x7a4e2c)
		polygon(dst, []V{{X: x - 14*k, Y: y}, {X: x - 8*k, Y: y - 30*k}, {X: x - 7*k, Y: y - 70*k}, {X: x + 7*k, Y: y - 70*k}, {X: x + 8*k, Y: y - 30*k}, {X: x + 14*k, Y: y}}, wood)
		for _, b := range [][4]float64{{-100, -140, -40, -100}, {-60, -158, -24, -112}, {-20, -168, -6, -120}, {20, -168, 6, -120}, {62, -158, 24, -112}, {104, -140, 40, -100}} {
			line(dst, x, y-66*k, x+b[2]*k, y+b[3]*k, 6*k, wood)
			line(dst, x+b[2]*k, y+b[3]*k, x+b[0]*k, y+b[1]*k, 4*k, wood)
		}
		dark, light := rgb(0x4a7a4a), rgb(0x5e9152)
		for _, c := range [][4]float64{{-128, -142, 34, 14}, {128, -142, 34, 14}, {-84, -154, 52, 22}, {84, -154, 52, 22}, {-36, -170, 56, 26}, {30, -172, 58, 26}, {0, -150, 120, 20}} {
			ellipse(dst, x+c[0]*k, y+c[1]*k, c[2]*k, c[3]*k, dark)
		}
		for _, c := range [][4]float64{{-80, -162, 36, 10}, {-30, -182, 40, 12}, {34, -182, 40, 12}, {84, -162, 34, 10}} {
			ellipse(dst, x+c[0]*k, y+c[1]*k, c[2]*k, c[3]*k, light)
		}
	case "baobab": // tronc en bouteille, branches tordues, couronne plate et touffue
		shadow(100 * k)
		bark, barkL, barkD := rgb(0xa0612e), rgb(0xbe7c40), rgb(0x84502a)
		polygon(dst, []V{{X: x - 34*k, Y: y}, {X: x - 32*k, Y: y - 30*k}, {X: x - 24*k, Y: y - 70*k}, {X: x - 14*k, Y: y - 110*k}, {X: x - 12*k, Y: y - 140*k}, {X: x - 20*k, Y: y - 156*k},
			{X: x + 22*k, Y: y - 156*k}, {X: x + 14*k, Y: y - 140*k}, {X: x + 14*k, Y: y - 110*k}, {X: x + 24*k, Y: y - 70*k}, {X: x + 32*k, Y: y - 30*k}, {X: x + 36*k, Y: y}}, bark)
		polygon(dst, []V{{X: x + 22*k, Y: y}, {X: x + 20*k, Y: y - 40*k}, {X: x + 12*k, Y: y - 80*k}, {X: x + 8*k, Y: y - 140*k}, {X: x + 14*k, Y: y - 140*k},
			{X: x + 14*k, Y: y - 110*k}, {X: x + 24*k, Y: y - 70*k}, {X: x + 32*k, Y: y - 30*k}, {X: x + 36*k, Y: y}}, barkD)
		for i := 0.0; i < 5; i++ { // les rayures claires de l'écorce
			yy := y - (16+26*i)*k
			wd := (26 - 3*i) * k
			line(dst, x-wd, yy, x+wd*0.3, yy-8*k, 3*k, barkL)
		}
		for _, b := range [][4]float64{{-84, -184, -40, -172}, {-44, -206, -20, -184}, {0, -214, 0, -190}, {46, -206, 22, -184}, {88, -184, 44, -172}} {
			line(dst, x, y-152*k, x+b[2]*k, y+b[3]*k, 8*k, bark)
			line(dst, x+b[2]*k, y+b[3]*k, x+b[0]*k, y+b[1]*k, 5*k, bark)
		}
		for _, c := range [][3]float64{{-84, -194, 40}, {-42, -214, 42}, {2, -222, 42}, {46, -212, 42}, {88, -194, 38}} {
			ellipse(dst, x+c[0]*k, y+c[1]*k, c[2]*k, 20*k, rgb(0x6aa52e))
		}
		for _, c := range [][3]float64{{-80, -202, 26}, {-38, -222, 28}, {6, -230, 28}, {50, -220, 28}, {90, -202, 24}} {
			ellipse(dst, x+c[0]*k, y+c[1]*k, c[2]*k, 11*k, rgb(0x9fd24a))
		}
	case "chene", "tropical":
		col, col2 := uint32(0x4f8f3a), uint32(0x6aab4a)
		if pr.kind == "tropical" {
			col, col2 = 0x2c7a38, 0x3f9a48
		}
		shadow(70 * k)
		rect(dst, x-8*k, y-70*k, 16*k, 70*k, rgb(0x6b4a2a))
		circle(dst, x, y-100*k, 60*k, rgb(col))
		circle(dst, x-30*k, y-80*k, 40*k, rgb(col))
		circle(dst, x+28*k, y-84*k, 42*k, rgb(col))
		circle(dst, x-12*k, y-118*k, 34*k, rgb(col2))
	case "buisson", "fougere":
		col := uint32(0x5f9f45)
		if pr.kind == "fougere" {
			col = 0x2f8f45
		}
		shadow(40 * k)
		circle(dst, x-16*k, y-18*k, 24*k, rgb(col))
		circle(dst, x+16*k, y-18*k, 24*k, rgb(col))
		circle(dst, x, y-32*k, 26*k, rgb(shade32(col, 1.15)))
	case "rocher", "rocher_eau", "rocher_d":
		drawZooRock(dst, x, y, k, pr.v, pr.kind != "rocher_eau", pr.kind == "rocher_d")
	case "pic":
		shadow(110 * k)
		polygon(dst, []V{{X: x - 120*k, Y: y}, {X: x, Y: y - 200*k}, {X: x + 120*k, Y: y}}, rgb(0x7d837a))
		polygon(dst, []V{{X: x, Y: y - 200*k}, {X: x + 120*k, Y: y}, {X: x + 30*k, Y: y}}, rgb(0x676d64))
		polygon(dst, []V{{X: x - 40*k, Y: y - 133*k}, {X: x, Y: y - 200*k}, {X: x + 40*k, Y: y - 133*k}, {X: x + 10*k, Y: y - 145*k}}, rgb(0xffffff))
	case "sapin", "sapin_neige":
		shadow(50 * k)
		rect(dst, x-6*k, y-30*k, 12*k, 30*k, rgb(0x5e3b1e))
		for i := 0.0; i < 3; i++ {
			w := (60 - 14*i) * k
			yy := y - (30+40*i)*k
			polygon(dst, []V{{X: x - w, Y: yy}, {X: x, Y: yy - 60*k}, {X: x + w, Y: yy}}, rgb(0x2f6b3a))
			if pr.kind == "sapin_neige" {
				polygon(dst, []V{{X: x - w*0.45, Y: yy - 33*k}, {X: x, Y: yy - 60*k}, {X: x + w*0.45, Y: yy - 33*k}}, rgb(0xffffff))
			}
		}
	case "glacon":
		shadow(50 * k)
		polygon(dst, []V{{X: x - 50*k, Y: y}, {X: x - 30*k, Y: y - 60*k}, {X: x + 20*k, Y: y - 70*k}, {X: x + 50*k, Y: y}}, rgb(0xcfe9f7))
		polygon(dst, []V{{X: x + 20*k, Y: y - 70*k}, {X: x + 50*k, Y: y}, {X: x + 10*k, Y: y}}, rgb(0xa9d4ee))
	case "palmier":
		shadow(60 * k)
		line(dst, x, y, x+14*k, y-130*k, 10*k, rgb(0x8a6a3a))
		for i := 0.0; i < 6; i++ {
			a := i*math.Pi/3 + 0.3
			line(dst, x+14*k, y-130*k, x+14*k+math.Cos(a)*70*k, y-130*k+math.Sin(a)*30*k-10*k, 8*k, rgb(0x4f8f3a))
		}
	case "cactus":
		shadow(30 * k)
		roundRect(dst, x-10*k, y-80*k, 20*k, 80*k, 10*k, rgb(0x4f8f4a))
		roundRect(dst, x-32*k, y-60*k, 14*k, 34*k, 7*k, rgb(0x4f8f4a))
		rect(dst, x-26*k, y-32*k, 20*k, 10*k, rgb(0x4f8f4a))
		roundRect(dst, x+16*k, y-70*k, 14*k, 30*k, 7*k, rgb(0x4f8f4a))
		rect(dst, x+6*k, y-46*k, 16*k, 10*k, rgb(0x4f8f4a))
	case "agave": // touffe de feuilles pointues
		shadow(28 * k)
		for i := -3.0; i <= 3; i++ {
			a := -math.Pi/2 + i*0.32
			c := rgb(0x3f8a3a)
			if int(i)%2 == 0 {
				c = rgb(0x5aa548)
			}
			polygon(dst, []V{{X: x - 5*k, Y: y}, {X: x + math.Cos(a)*46*k, Y: y + math.Sin(a)*46*k}, {X: x + 5*k, Y: y}}, c)
		}
	case "arbre_dragon": // tronc qui se divise en branches, chacune finie par une touffe ronde
		shadow(70 * k)
		wood, pad, padL := rgb(0x7a5230), rgb(0x5f7a2a), rgb(0x7f9a3a)
		polygon(dst, []V{{X: x - 10*k, Y: y}, {X: x - 6*k, Y: y - 100*k}, {X: x + 6*k, Y: y - 100*k}, {X: x + 10*k, Y: y}}, wood)
		for _, b := range [][2]float64{{-60, -150}, {-34, -180}, {0, -196}, {36, -178}, {62, -146}} {
			line(dst, x, y-96*k, x+b[0]*0.5*k, y+(b[1]+20)*k, 6*k, wood)
			line(dst, x+b[0]*0.5*k, y+(b[1]+20)*k, x+b[0]*k, y+b[1]*k, 5*k, wood)
			ellipse(dst, x+b[0]*k, y+(b[1]-8)*k, 16*k, 20*k, pad)
			ellipse(dst, x+(b[0]-4)*k, y+(b[1]-14)*k, 8*k, 10*k, padL)
		}
	case "parasol": // tronc courbé, couronne en champignon festonnée
		shadow(80 * k)
		wood := rgb(0x8a6a3a)
		polygon(dst, []V{{X: x - 14*k, Y: y}, {X: x - 4*k, Y: y - 80*k}, {X: x - 14*k, Y: y - 150*k}, {X: x - 2*k, Y: y - 150*k}, {X: x + 8*k, Y: y - 80*k}, {X: x + 12*k, Y: y}}, wood)
		line(dst, x-2*k, y-110*k, x+40*k, y-130*k, 5*k, wood)
		ellipse(dst, x-8*k, y-170*k, 80*k, 32*k, rgb(0x8a8a2a))
		for i := -3.0; i <= 3; i++ { // le bord festonné
			circle(dst, x-8*k+i*22*k, y-150*k, 13*k, rgb(0x8a8a2a))
		}
		ellipse(dst, x-18*k, y-182*k, 50*k, 14*k, rgb(0xa8a83a))
		ellipse(dst, x+44*k, y-138*k, 26*k, 14*k, rgb(0x8a8a2a))
	case "piton": // aiguille de grès
		shadow(60 * k)
		polygon(dst, []V{{X: x - 50*k, Y: y}, {X: x - 30*k, Y: y - 80*k}, {X: x - 14*k, Y: y - 180*k}, {X: x + 4*k, Y: y - 200*k}, {X: x + 18*k, Y: y - 150*k}, {X: x + 30*k, Y: y - 70*k}, {X: x + 54*k, Y: y}}, rgb(0xc8955a))
		polygon(dst, []V{{X: x + 4*k, Y: y - 200*k}, {X: x + 18*k, Y: y - 150*k}, {X: x + 30*k, Y: y - 70*k}, {X: x + 54*k, Y: y}, {X: x + 10*k, Y: y}, {X: x + 6*k, Y: y - 120*k}}, rgb(0xa8743e))
		polygon(dst, []V{{X: x + 20*k, Y: y}, {X: x + 40*k, Y: y - 70*k}, {X: x + 56*k, Y: y - 90*k}, {X: x + 70*k, Y: y - 40*k}, {X: x + 80*k, Y: y}}, rgb(0xb8844a))
	case "amaz_rond": // tronc tordu, couronne ronde et touffue
		shadow(80 * k)
		wood := rgb(0x6a4a2a)
		polygon(dst, []V{{X: x - 8*k, Y: y}, {X: x - 20*k, Y: y - 60*k}, {X: x - 6*k, Y: y - 120*k}, {X: x + 6*k, Y: y - 120*k}, {X: x - 6*k, Y: y - 60*k}, {X: x + 8*k, Y: y}}, wood)
		line(dst, x-8*k, y-90*k, x-40*k, y-130*k, 5*k, wood)
		line(dst, x, y-110*k, x+34*k, y-140*k, 5*k, wood)
		for _, c := range [][3]float64{{-50, -140, 36}, {50, -144, 36}, {-20, -170, 42}, {26, -172, 40}, {0, -146, 46}} {
			circle(dst, x+c[0]*k, y+c[1]*k, c[2]*k, rgb(0x2f6a34))
		}
		for _, c := range [][3]float64{{-52, -150, 20}, {-20, -184, 22}, {28, -186, 20}, {52, -154, 18}} {
			circle(dst, x+c[0]*k, y+c[1]*k, c[2]*k, rgb(0x4a8a44))
		}
	case "palmier_j": // grand palmier courbé, palmes qui retombent
		shadow(60 * k)
		for i := 0.0; i < 8; i++ { // le stipe annelé, courbé
			t0, t1 := i/8, (i+1)/8
			line(dst, x+30*k*t0*t0, y-180*k*t0, x+30*k*t1*t1, y-180*k*t1, 10*k, rgb(0x8a6a3a))
			line(dst, x+30*k*t1*t1-5*k, y-180*k*t1, x+30*k*t1*t1+5*k, y-180*k*t1, 2*k, rgb(0x6a4a2a))
		}
		hx, hy := x+30*k, y-180*k
		for i := 0.0; i < 7; i++ {
			a := math.Pi + i*math.Pi/6
			mx, my := hx+math.Cos(a)*44*k, hy+math.Sin(a)*30*k-6*k
			line(dst, hx, hy, mx, my, 8*k, rgb(0x2f7a38))
			line(dst, mx, my, mx+math.Cos(a)*30*k, my+26*k, 6*k, rgb(0x2f7a38))
		}
	case "paletuvier": // couronne plate sur des racines en arceaux
		shadow(90 * k)
		wood := rgb(0x4a3a2a)
		for i := -3.0; i <= 3; i++ {
			line(dst, x, y-50*k, x+i*20*k, y, 4*k, wood)
		}
		line(dst, x, y-50*k, x, y-110*k, 8*k, wood)
		line(dst, x, y-90*k, x-30*k, y-120*k, 4*k, wood)
		line(dst, x, y-90*k, x+30*k, y-120*k, 4*k, wood)
		ellipse(dst, x, y-130*k, 90*k, 26*k, rgb(0x4f8a3a))
		ellipse(dst, x+40*k, y-120*k, 50*k, 16*k, rgb(0x4f8a3a))
		ellipse(dst, x-14*k, y-142*k, 60*k, 14*k, rgb(0x7aae4a))
	case "amaz_etage": // couronne en nuages festonnés, tronc en fourche
		shadow(80 * k)
		wood := rgb(0x6a4a2a)
		polygon(dst, []V{{X: x - 12*k, Y: y}, {X: x - 6*k, Y: y - 70*k}, {X: x + 6*k, Y: y - 70*k}, {X: x + 12*k, Y: y}}, wood)
		line(dst, x, y-66*k, x-34*k, y-110*k, 6*k, wood)
		line(dst, x, y-66*k, x+30*k, y-114*k, 6*k, wood)
		line(dst, x, y-66*k, x, y-120*k, 5*k, wood)
		for _, c := range [][4]float64{{-50, -118, 44, 24}, {44, -122, 44, 24}, {0, -142, 52, 28}} {
			ellipse(dst, x+c[0]*k, y+c[1]*k, c[2]*k, c[3]*k, rgb(0x5f8f3a))
			for j := -1.0; j <= 1; j++ { // le bord festonné
				circle(dst, x+(c[0]+j*c[2]*0.6)*k, y+(c[1]+c[3]*0.7)*k, 10*k, rgb(0x5f8f3a))
			}
			ellipse(dst, x+(c[0]-6)*k, y+(c[1]-10)*k, c[2]*0.6*k, c[3]*0.4*k, rgb(0x86b04f))
		}
	}
}

// ---------------------------------------------------------------- les animaux

// beast : la silhouette d'un quadrupède, vu de profil (tête à droite).
type beast struct {
	body, belly, dark uint32
	bw, bh            float64 // demi-largeur, demi-hauteur du corps
	legL, legW        float64
	neck, neckA       float64 // longueur et angle du cou (0 : tête contre le corps)
	headR, snout      float64
	tail              int // 0 fine, 1 touffe, 2 touffue, 3 courte
	stripes, spots    bool
	horns             int // 1 droites annelées (antilope), 2 recourbées (bouquetin), 3 rhinocéros, 4 longues droites (oryx), 5 crochets (chamois), 6 bovin
	mane              int // 1 crinière de lion, 2 courte et droite, 3 bosse de fourrure (bison)
	trunk             bool
	tusks             int // 1 éléphant, 2 mammouth
	humps             int
	antlers           int // 1 cerf, 2 caribou
	shaggy            bool
	ears              int // 0 petites, 1 grandes (éléphant), 2 pointues (chat), 3 rondes
}

var zooBeasts = map[string]beast{
	"zebre":           {body: 0xf5f5f0, belly: 0xffffff, dark: 0x222222, bw: 34, bh: 17, legL: 30, legW: 6, neck: 22, neckA: 0.9, headR: 10, snout: 14, tail: 1, stripes: true, mane: 2},
	"antilope":        {body: 0xc98a4a, belly: 0xf3e3cc, dark: 0x5e3b1e, bw: 28, bh: 14, legL: 30, legW: 4.5, neck: 18, neckA: 1, headR: 8, snout: 10, tail: 3},
	"girafe":          {body: 0xe8b95a, belly: 0xf6dfa8, dark: 0x9a5a22, bw: 32, bh: 18, legL: 46, legW: 6, neck: 70, neckA: 1.25, headR: 10, snout: 12, tail: 1, spots: true, mane: 2},
	"elephant":        {body: 0x9a9a98, belly: 0xa8a8a6, dark: 0x6f6f6d, bw: 36, bh: 26, legL: 22, legW: 12, neck: 0, headR: 18, snout: 6, tail: 0, trunk: true, ears: 1},
	"rhinoceros":      {body: 0x8f8a84, belly: 0x9f9a94, dark: 0x5f5a54, bw: 38, bh: 21, legL: 18, legW: 10, neck: 4, neckA: 0.2, headR: 15, snout: 16, tail: 0, horns: 3},
	"lion":            {body: 0xd9a55a, belly: 0xefd09a, dark: 0x8a5a22, bw: 32, bh: 15, legL: 22, legW: 7, neck: 8, neckA: 0.5, headR: 13, snout: 8, tail: 1, ears: 3},
	"bison":           {body: 0x5a3a22, belly: 0x6a4a2a, dark: 0x2e1e10, bw: 38, bh: 22, legL: 20, legW: 9, neck: 2, neckA: 0, headR: 15, snout: 8, tail: 1, horns: 6, mane: 3, shaggy: true},
	"cerf":            {body: 0xa86a3a, belly: 0xe6c9a3, dark: 0x5e3b1e, bw: 30, bh: 15, legL: 32, legW: 5, neck: 20, neckA: 1, headR: 9, snout: 11, tail: 3},
	"przewalski":      {body: 0xc9a06a, belly: 0xf0dfc0, dark: 0x3a2a1a, bw: 33, bh: 17, legL: 28, legW: 6, neck: 20, neckA: 0.85, headR: 10, snout: 15, tail: 1, mane: 2},
	"loup":            {body: 0x8f8f8f, belly: 0xd9d9d9, dark: 0x4a4a4a, bw: 27, bh: 12, legL: 22, legW: 5, neck: 8, neckA: 0.5, headR: 10, snout: 12, tail: 2, ears: 2},
	"bouquetin":       {body: 0x9a7a5a, belly: 0xd9c7aa, dark: 0x4e3a28, bw: 26, bh: 14, legL: 22, legW: 5, neck: 10, neckA: 0.9, headR: 9, snout: 9, tail: 3, horns: 2},
	"yak":             {body: 0x3a2e28, belly: 0x4a3e38, dark: 0x1a1410, bw: 36, bh: 20, legL: 18, legW: 9, neck: 4, neckA: 0.2, headR: 13, snout: 8, tail: 2, horns: 6, shaggy: true},
	"chamois":         {body: 0x8a5a32, belly: 0xc9a77a, dark: 0x2a1a10, bw: 24, bh: 13, legL: 24, legW: 4.5, neck: 12, neckA: 1, headR: 8, snout: 9, tail: 3, horns: 5},
	"panthere_neiges": {body: 0xe9e6dc, belly: 0xf8f6f0, dark: 0x6a6a6a, bw: 30, bh: 13, legL: 18, legW: 6, neck: 6, neckA: 0.5, headR: 11, snout: 7, tail: 2, spots: true, ears: 3},
	"dromadaire":      {body: 0xc99a5a, belly: 0xdcb47a, dark: 0x8a6a3a, bw: 32, bh: 17, legL: 40, legW: 5.5, neck: 30, neckA: 0.6, headR: 9, snout: 13, tail: 3, humps: 1},
	"chameau":         {body: 0x9a6a3a, belly: 0xb08050, dark: 0x5e3b1e, bw: 34, bh: 18, legL: 38, legW: 6, neck: 30, neckA: 0.6, headR: 9, snout: 13, tail: 3, humps: 2, shaggy: true},
	"oryx":            {body: 0xeae4d8, belly: 0xffffff, dark: 0x9a5a2a, bw: 29, bh: 15, legL: 30, legW: 5, neck: 16, neckA: 0.9, headR: 9, snout: 11, tail: 1, horns: 4},
	"caracal":         {body: 0xc9905a, belly: 0xf0d8b8, dark: 0x3a2a1a, bw: 24, bh: 11, legL: 18, legW: 5, neck: 6, neckA: 0.5, headR: 9, snout: 6, tail: 3, ears: 2},
	"caribou":         {body: 0x8a7a68, belly: 0xe8e2d8, dark: 0x4a3e30, bw: 32, bh: 17, legL: 28, legW: 6, neck: 16, neckA: 0.8, headR: 10, snout: 12, tail: 3, antlers: 2, shaggy: true},
	"boeuf_musque":    {body: 0x3e2e22, belly: 0x5a4a3a, dark: 0x1a120c, bw: 34, bh: 21, legL: 14, legW: 8, neck: 2, neckA: 0, headR: 13, snout: 6, tail: 3, horns: 6, shaggy: true},
	"mammouth":        {body: 0x7a4a2a, belly: 0x8a5a3a, dark: 0x4a2a14, bw: 36, bh: 28, legL: 22, legW: 12, neck: 0, headR: 19, snout: 6, tail: 0, trunk: true, tusks: 2, shaggy: true, humps: 1},
	"tapir":           {body: 0x2e2e32, belly: 0xe8e8e8, dark: 0x1a1a1e, bw: 32, bh: 18, legL: 16, legW: 7, neck: 2, neckA: 0, headR: 12, snout: 16, tail: 3, ears: 3},
	"capybara":        {body: 0x9a6a42, belly: 0xa8784e, dark: 0x5e3b1e, bw: 28, bh: 16, legL: 10, legW: 6, neck: 0, headR: 12, snout: 10, tail: -1, ears: 3},
	"paresseux":       {body: 0x9a8a6a, belly: 0xb8a888, dark: 0x4a3e2a, bw: 24, bh: 15, legL: 16, legW: 6, neck: 2, neckA: 0.3, headR: 10, snout: 3, tail: -1, shaggy: true, ears: 3},
	"panthere_noire":  {body: 0x22222a, belly: 0x2c2c34, dark: 0x0e0e12, bw: 30, bh: 13, legL: 19, legW: 6, neck: 6, neckA: 0.5, headR: 11, snout: 7, tail: 2, ears: 3},
}

// drawZooAnimal : un animal, dans le sens où il va ; les bébés en plus petit.
func drawZooAnimal(dst *ebiten.Image, a *sim.ZooAnimal, t float64) {
	sp := &sim.ZooSpecs[a.Sp]
	s := sp.Size * 1.4 // (les enclos sont grands : des animaux bien visibles)
	if sp.ID == "manchot" {
		s *= 1.3
	}
	if !a.Adult() {
		s *= 0.5 + 0.035*float64(a.Grow)
	}
	f := 1.0
	if a.Face.X < 0 {
		f = -1
	}
	x, y := a.Pos.X, a.Pos.Y
	walk := 0.0
	if a.Moving {
		walk = a.WalkT
	}
	switch sp.ID {
	case "manchot":
		drawPenguin(dst, x, y, f, s, walk, t, a.ID)
	case "dauphin", "orque":
		drawWhale(dst, x, y, f, s, t+float64(a.ID), sp.ID == "orque", a.Male && a.Adult())
	case "zebre":
		drawZebra(dst, x, y, f, s, walk)
	case "girafe":
		drawGiraffe(dst, x, y, f, s, walk, a.ID)
	case "rhinoceros":
		drawRhino(dst, x, y, f, s, walk)
	case "przewalski":
		drawPrzewalski(dst, x, y, f, s, walk, t+float64(a.ID))
	case "lion":
		drawLion(dst, x, y, f, s, walk, t+float64(a.ID), a.Male && a.Adult())
	case "panthere_noire":
		drawPanther(dst, x, y, f, s, walk, t+float64(a.ID))
	case "dromadaire", "chameau":
		drawCamel(dst, x, y, f, s, walk, t+float64(a.ID), sp.ID == "chameau")
	case "panthere_neiges":
		drawSnowLeopard(dst, x, y, f, s, walk, t+float64(a.ID), a.ID)
	case "bison":
		drawBison(dst, x, y, f, s, walk, t+float64(a.ID))
	case "cerf":
		drawDeer(dst, x, y, f, s, walk, a.Male && a.Adult(), !a.Adult())
	case "loup":
		drawWolf(dst, x, y, f, s, walk, t+float64(a.ID))
	case "elephant":
		drawElephant(dst, x, y, f, s, walk, t+float64(a.ID), a.Male && a.Adult())
	default:
		b := zooBeasts[sp.ID]
		// le mâle et la femelle
		switch sp.ID {
		case "lion":
			if a.Male && a.Adult() {
				b.mane = 1
			}
		case "antilope", "cerf":
			if a.Male && a.Adult() {
				if sp.ID == "cerf" {
					b.antlers = 1
				} else {
					b.horns = 1
				}
			}
		case "elephant":
			if a.Male && a.Adult() {
				b.tusks = 1
			}
		case "bouquetin":
			if !a.Male {
				b.horns = 5
			}
		case "caribou":
			if !a.Male {
				b.antlers = 3
			}
		}
		if !a.Adult() {
			b.horns, b.antlers, b.tusks, b.mane = 0, 0, 0, map[bool]int{true: 2, false: 0}[b.mane == 2]
		}
		drawBeast(dst, x, y, f, s, b, walk, t+float64(a.ID))
	}
	// une bulle : il a eu faim devant des auges vides ; des cœurs : un bébé est né
	top := y - (70+40*sp.Size)*s/sp.Size*sp.Size
	if a.Sad > 0 {
		circle(dst, x, top-10, 16, rgb(0xffffff))
		say(dst, "…", x, top-14, 22, true, 0, rgb(0xc0504d))
	}
	if a.Love > 0 {
		k := a.Love / 4
		for i := 0; i < 3; i++ {
			hx := x + float64(i-1)*18
			hy := top - 10 - (1-k)*40 - float64(i%2)*10
			heart(dst, hx, hy, 7, rgba(0xff5a8a, k))
		}
	}
}

func heart(dst *ebiten.Image, x, y, r float64, c interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) {
	circle(dst, x-r*0.5, y, r*0.6, c)
	circle(dst, x+r*0.5, y, r*0.6, c)
	polygon(dst, []V{{X: x - r*1.05, Y: y + r*0.2}, {X: x + r*1.05, Y: y + r*0.2}, {X: x, Y: y + r*1.2}}, c)
}

// drawBeast : un quadrupède de profil ; (x, y) : le sol entre ses pattes ; f : 1 vers la droite, −1 à gauche.
func drawBeast(dst *ebiten.Image, x, y, f, s float64, b beast, walk, t float64) {
	X := func(dx float64) float64 { return x + f*dx*s }
	Y := func(dy float64) float64 { return y + dy*s }
	by := -(b.legL + b.bh*0.75) // le centre du corps
	ellipse(dst, x, y+2, b.bw*s*1.1, 7*s, rgba(0x000000, 0.18))
	// les pattes (celles du fond plus sombres) ; elles balancent quand il marche
	sw := math.Sin(walk*9) * b.legL * 0.28
	legs := []struct {
		dx, ph float64
		far    bool
	}{{-b.bw * 0.62, 1, true}, {b.bw * 0.5, -1, true}, {-b.bw * 0.45, -1, false}, {b.bw * 0.68, 1, false}}
	for _, l := range legs {
		c := rgb(b.body)
		if l.far {
			c = shade(b.body, 0.78)
		}
		top := by + b.bh*0.4
		line(dst, X(l.dx), Y(top), X(l.dx+sw*l.ph/s*0+sw*l.ph), Y(0), b.legW*s, c)
		rect(dst, X(l.dx+sw*l.ph)-b.legW*s/2, Y(-3), b.legW*s, 3*s, rgb(b.dark))
	}
	// la queue
	tx, ty := X(-b.bw*0.95), Y(by-b.bh*0.2)
	switch b.tail {
	case 0:
		line(dst, tx, ty, tx-f*6*s, ty+18*s, 2.5*s, rgb(b.dark))
	case 1:
		line(dst, tx, ty, tx-f*8*s, ty+22*s, 2.5*s, rgb(b.body))
		ellipse(dst, tx-f*9*s, ty+24*s, 4*s, 6*s, rgb(b.dark))
	case 2:
		line(dst, tx, ty, tx-f*20*s, ty+10*s+math.Sin(t*2)*2*s, 9*s, rgb(b.body))
		circle(dst, tx-f*22*s, ty+11*s, 5*s, rgb(b.belly))
	case 3:
		ellipse(dst, tx, ty, 5*s, 4*s, rgb(b.belly))
	}
	// le corps, ses bosses, son ventre, son pelage
	if b.humps >= 1 {
		ellipse(dst, X(-b.bw*0.05), Y(by-b.bh*0.85), b.bw*0.38*s, b.bh*0.75*s, rgb(b.body))
	}
	if b.humps == 2 {
		ellipse(dst, X(-b.bw*0.5), Y(by-b.bh*0.8), b.bw*0.3*s, b.bh*0.65*s, rgb(b.body))
		ellipse(dst, X(b.bw*0.35), Y(by-b.bh*0.8), b.bw*0.3*s, b.bh*0.65*s, rgb(b.body))
	}
	if b.mane == 3 {
		ellipse(dst, X(b.bw*0.35), Y(by-b.bh*0.35), b.bw*0.6*s, b.bh*1.15*s, rgb(shade32(b.body, 0.85)))
	}
	ellipse(dst, X(0), Y(by), b.bw*s, b.bh*s, rgb(b.body))
	ellipse(dst, X(0), Y(by+b.bh*0.45), b.bw*0.8*s, b.bh*0.45*s, rgb(b.belly))
	if b.shaggy { // le poil long qui pend
		for i := -3.0; i <= 3; i++ {
			line(dst, X(i*b.bw*0.25), Y(by+b.bh*0.5), X(i*b.bw*0.25+2), Y(by+b.bh*1.05), 5*s, rgb(shade32(b.body, 0.9)))
		}
	}
	if b.stripes {
		for i := -3.0; i <= 3; i++ {
			xx := i * b.bw * 0.24
			line(dst, X(xx-3), Y(by-b.bh*0.85), X(xx+3), Y(by+b.bh*0.6), 3.2*s, rgb(b.dark))
		}
	}
	if b.spots {
		for i := 0; i < 9; i++ {
			sx := (hash2(i, 3, 5)*2 - 1) * b.bw * 0.75
			sy := (hash2(i, 4, 5)*2 - 1) * b.bh * 0.55
			circle(dst, X(sx), Y(by+sy), 3.6*s, rgb(b.dark))
		}
	}
	// le cou et la tête
	hx, hy := b.bw*0.8, by-b.bh*0.3
	if b.neck > 0 {
		ex, ey := hx+math.Cos(b.neckA)*b.neck, hy-math.Sin(b.neckA)*b.neck
		line(dst, X(hx), Y(hy), X(ex), Y(ey), b.headR*1.3*s, rgb(b.body))
		if b.stripes {
			for k := 0.25; k < 1; k += 0.25 {
				mx, my := hx+(ex-hx)*k, hy+(ey-hy)*k
				line(dst, X(mx-4), Y(my-2), X(mx+4), Y(my+2), 2.6*s, rgb(b.dark))
			}
		}
		if b.spots {
			for k := 0.2; k < 1; k += 0.27 {
				circle(dst, X(hx+(ex-hx)*k), Y(hy+(ey-hy)*k), 3*s, rgb(b.dark))
			}
		}
		if b.mane == 2 {
			line(dst, X(hx-3), Y(hy-b.headR*0.6), X(ex-3), Y(ey-b.headR*0.6), 3.5*s, rgb(b.dark))
		}
		hx, hy = ex, ey
	}
	if b.mane == 1 { // la crinière du lion
		circle(dst, X(hx), Y(hy), b.headR*1.7*s, rgb(0x8a4a1a))
		circle(dst, X(hx-4), Y(hy+4), b.headR*1.5*s, rgb(0xa85a22))
	}
	// les oreilles derrière la tête
	switch b.ears {
	case 1: // grandes oreilles d'éléphant
		ellipse(dst, X(hx-b.headR*0.7), Y(hy+2), b.headR*0.75*s, b.headR*1.05*s, rgb(shade32(b.body, 0.9)))
	case 2:
		polygon(dst, []V{{X: X(hx - b.headR*0.6), Y: Y(hy - b.headR*0.5)}, {X: X(hx - b.headR*0.3), Y: Y(hy - b.headR*1.7)}, {X: X(hx + b.headR*0.1), Y: Y(hy - b.headR*0.6)}}, rgb(b.body))
		if b.body == 0xc9905a { // les pinceaux noirs du caracal
			line(dst, X(hx-b.headR*0.3), Y(hy-b.headR*1.7), X(hx-b.headR*0.3), Y(hy-b.headR*2.2), 2*s, rgb(b.dark))
		}
	case 3:
		circle(dst, X(hx-b.headR*0.4), Y(hy-b.headR*0.8), b.headR*0.38*s, rgb(b.body))
	default:
		ellipse(dst, X(hx-b.headR*0.5), Y(hy-b.headR*0.75), b.headR*0.25*s, b.headR*0.5*s, rgb(b.body))
	}
	circle(dst, X(hx), Y(hy), b.headR*s, rgb(b.body))
	if b.snout > 0 {
		ellipse(dst, X(hx+b.snout*0.6), Y(hy+b.headR*0.3), b.snout*0.65*s, b.headR*0.6*s, rgb(shade32(b.body, 0.92)))
		circle(dst, X(hx+b.snout*1.15), Y(hy+b.headR*0.3), 1.6*s, rgb(b.dark))
	}
	if b.trunk {
		sw := math.Sin(t*1.5) * 4
		line(dst, X(hx+b.headR*0.7), Y(hy+b.headR*0.2), X(hx+b.headR*1.05+sw*0.2), Y(hy+b.headR*1.3), b.headR*0.45*s, rgb(b.body))
		line(dst, X(hx+b.headR*1.05+sw*0.2), Y(hy+b.headR*1.3), X(hx+b.headR*1.1+sw*0.5), Y(hy+b.headR*2.3), b.headR*0.35*s, rgb(b.body))
	}
	switch b.tusks {
	case 1:
		line(dst, X(hx+b.headR*0.5), Y(hy+b.headR*0.7), X(hx+b.headR*1.2), Y(hy+b.headR*1.1), 3*s, rgb(0xfff8e8))
	case 2: // les grandes défenses recourbées du mammouth
		line(dst, X(hx+b.headR*0.5), Y(hy+b.headR*0.7), X(hx+b.headR*1.5), Y(hy+b.headR*1.5), 4*s, rgb(0xfff2d8))
		line(dst, X(hx+b.headR*1.5), Y(hy+b.headR*1.5), X(hx+b.headR*1.9), Y(hy+b.headR*0.7), 4*s, rgb(0xfff2d8))
	}
	switch b.horns {
	case 1:
		line(dst, X(hx-2), Y(hy-b.headR*0.8), X(hx-8), Y(hy-b.headR*2.6), 2.4*s, rgb(0x3a2a1a))
	case 2:
		line(dst, X(hx-2), Y(hy-b.headR*0.8), X(hx-14), Y(hy-b.headR*2.4), 4*s, rgb(0x8a7a5a))
		line(dst, X(hx-14), Y(hy-b.headR*2.4), X(hx-26), Y(hy-b.headR*1.6), 3.5*s, rgb(0x8a7a5a))
	case 3:
		polygon(dst, []V{{X: X(hx + b.snout*0.7), Y: Y(hy - b.headR*0.3)}, {X: X(hx + b.snout*1.1), Y: Y(hy - b.headR*1.6)}, {X: X(hx + b.snout*1.2), Y: Y(hy - b.headR*0.1)}}, rgb(0xd8d0c0))
	case 4:
		line(dst, X(hx-2), Y(hy-b.headR*0.8), X(hx-20), Y(hy-b.headR*3.4), 2.4*s, rgb(0x2a2a2a))
	case 5:
		line(dst, X(hx), Y(hy-b.headR*0.8), X(hx), Y(hy-b.headR*1.7), 2.2*s, rgb(0x1a1a1a))
		line(dst, X(hx), Y(hy-b.headR*1.7), X(hx-3), Y(hy-b.headR*1.5), 2*s, rgb(0x1a1a1a))
	case 6:
		line(dst, X(hx-4), Y(hy-b.headR*0.5), X(hx-b.headR*0.9), Y(hy-b.headR*1.2), 3.5*s, rgb(0xd8d0c0))
		line(dst, X(hx-b.headR*0.9), Y(hy-b.headR*1.2), X(hx-b.headR*0.6), Y(hy-b.headR*1.6), 3*s, rgb(0xd8d0c0))
	}
	switch b.antlers {
	case 1, 2, 3:
		k := 1.0
		if b.antlers == 2 {
			k = 1.25
		}
		if b.antlers == 3 {
			k = 0.6
		}
		bx, bty := hx-2, hy-b.headR*0.8
		line(dst, X(bx), Y(bty), X(bx-10*k), Y(bty-26*k), 2.6*s, rgb(0xd8c8a8))
		line(dst, X(bx-5*k), Y(bty-13*k), X(bx+6*k), Y(bty-22*k), 2.2*s, rgb(0xd8c8a8))
		line(dst, X(bx-10*k), Y(bty-26*k), X(bx-2*k), Y(bty-36*k), 2.2*s, rgb(0xd8c8a8))
		line(dst, X(bx-10*k), Y(bty-26*k), X(bx-20*k), Y(bty-32*k), 2.2*s, rgb(0xd8c8a8))
	}
	// l'œil
	circle(dst, X(hx+b.headR*0.35), Y(hy-b.headR*0.2), 1.9*s, rgb(0x111111))
	if b.body == 0x22222a { // la panthère noire : des yeux jaunes
		circle(dst, X(hx+b.headR*0.35), Y(hy-b.headR*0.2), 2.2*s, rgb(0xf2d040))
	}
}

// drawPenguin : un manchot empereur, debout, qui se dandine.
func drawPenguin(dst *ebiten.Image, x, y, f, s, walk, t float64, id int) {
	w := math.Sin(walk*10) * 0.12
	ellipse(dst, x, y+2, 16*s, 5*s, rgba(0x000000, 0.18))
	cx := x + math.Sin(w)*8*s
	ellipse(dst, cx, y-26*s, 15*s, 26*s, rgb(0x1e2430))
	ellipse(dst, cx+f*3*s, y-22*s, 10*s, 21*s, rgb(0xfdfdfd))
	circle(dst, cx+f*2*s, y-52*s, 10*s, rgb(0x1e2430))
	ellipse(dst, cx+f*6*s, y-46*s, 5*s, 3.5*s, rgb(0xffcc33))
	polygon(dst, []V{{X: cx + f*9*s, Y: y - 54*s}, {X: cx + f*18*s, Y: y - 51*s}, {X: cx + f*9*s, Y: y - 49*s}}, rgb(0x2a2a2a))
	circle(dst, cx+f*6*s, y-55*s, 1.6*s, rgb(0xffffff))
	line(dst, cx-f*12*s, y-36*s, cx-f*17*s, y-14*s, 5*s, rgb(0x1e2430))
	ellipse(dst, cx-6*s, y, 5*s, 2.5*s, rgb(0xe08a2a))
	ellipse(dst, cx+6*s, y, 5*s, 2.5*s, rgb(0xe08a2a))
}

// ---------------------------------------------------------------- la voiturette

// drawGolfCart : une petite voiturette électrique (soigneurs, joueur), vue de trois quarts ;
// rider : le conducteur, dessiné assis dedans.
func drawGolfCart(dst *ebiten.Image, at, face V, col uint32, load int, rider func()) {
	x, y := at.X, at.Y
	if math.Abs(face.Y) > math.Abs(face.X)*1.2 { // elle monte ou descend : vue de face ou de dos
		drawGolfCartV(dst, x, y, face.Y > 0, col, load, rider)
		return
	}
	f := 1.0
	if face.X < 0 {
		f = -1
	}
	ellipse(dst, x, y+6, 62, 14, rgba(0x000000, 0.2))
	// la soute (derrière), le corps
	roundRect(dst, x-f*58-map[bool]float64{true: 0, false: 30}[f > 0], y-44, 30, 30, 4, rgb(0x8a8a8a))
	if load > 0 {
		roundRect(dst, x-f*58-map[bool]float64{true: 0, false: 30}[f > 0]+4, y-50, 22, 12, 4, rgb(0xe3c45a))
	}
	roundRect(dst, x-56, y-34, 112, 30, 10, rgb(col))
	rect(dst, x-56, y-14, 112, 8, shade(col, 0.8))
	for _, dx := range []float64{-36, 36} {
		circle(dst, x+dx, y-4, 12, rgb(0x222222))
		circle(dst, x+dx, y-4, 5, rgb(0xbbbbbb))
	}
	// le conducteur, puis le pare-brise et le toit
	if rider != nil {
		scaled(x, y-28, 0.82, rider)
	}
	line(dst, x+f*30, y-34, x+f*34, y-92, 4, rgb(0x555555))
	line(dst, x-f*40, y-34, x-f*40, y-92, 4, rgb(0x555555))
	roundRect(dst, x-52, y-102, 104, 14, 6, rgb(0xf2f2f2))
	line(dst, x+f*34, y-90, x+f*44, y-40, 3, rgba(0xbfe6ff, 0.8))
	circle(dst, x+f*54, y-24, 5, rgb(0xfff2a8)) // (un phare)
}

// drawGolfCartV : la voiturette vue de face (elle descend, down) ou de dos (elle monte).
func drawGolfCartV(dst *ebiten.Image, x, y float64, down bool, col uint32, load int, rider func()) {
	ellipse(dst, x, y+6, 46, 14, rgba(0x000000, 0.2))
	wheels := func(wy float64) {
		for _, dx := range []float64{-34, 34} {
			roundRect(dst, x+dx-8, wy-12, 16, 24, 6, rgb(0x222222))
		}
	}
	soute := func(sy, h float64) { // la soute (et sa charge)
		roundRect(dst, x-28, sy, 56, h, 4, rgb(0x8a8a8a))
		if load > 0 {
			roundRect(dst, x-22, sy-6, 44, 12, 4, rgb(0xe3c45a))
		}
	}
	posts := func(py float64) {
		for _, dx := range []float64{-34, 34} {
			line(dst, x+dx, py, x+dx, y-108, 4, rgb(0x555555))
		}
	}
	wheels(y - 46) // (les roues du fond)
	if down {
		soute(y-92, 28)
	}
	wheels(y - 4)
	roundRect(dst, x-40, y-60, 80, 56, 10, rgb(col))
	rect(dst, x-40, y-14, 80, 8, shade(col, 0.8))
	posts(y - 56) // (les montants du fond : arrière de face, avant et pare-brise de dos)
	if !down {
		rect(dst, x-32, y-104, 64, 48, rgba(0xbfe6ff, 0.35))
	}
	if rider != nil {
		scaled(x, y-28, 0.82, rider)
	}
	if down {
		roundRect(dst, x-36, y-34, 72, 26, 6, shade(col, 0.85)) // (le tableau de bord, devant les jambes)
		posts(y - 30)
		rect(dst, x-32, y-100, 64, 66, rgba(0xbfe6ff, 0.22)) // (le pare-brise)
		roundRect(dst, x-46, y-120, 92, 16, 6, rgb(0xf2f2f2))
		for _, dx := range []float64{-26, 26} {
			circle(dst, x+dx, y-14, 5, rgb(0xfff2a8)) // (les phares)
		}
		return
	}
	posts(y - 40)
	roundRect(dst, x-46, y-120, 92, 16, 6, rgb(0xf2f2f2))
	soute(y-44, 38) // (elle cache les jambes du conducteur)
	for _, dx := range []float64{-32, 32} {
		circle(dst, x+dx, y-12, 4, rgb(0xd83a3a)) // (les feux arrière)
	}
}

// ---------------------------------------------------------------- l'icône

// drawItemZoo : les morceaux de viande du zoo.
func drawItemZoo(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it != sim.ViandeZoo {
		return false
	}
	ellipse(dst, x, y, r*0.85, r*0.62, rgb(0xb83a3a))
	ellipse(dst, x-r*0.15, y-r*0.12, r*0.55, r*0.35, rgb(0xd65a5a))
	circle(dst, x+r*0.45, y+r*0.1, r*0.22, rgb(0xf3e3d3))
	return true
}

// zooSpotIcon : l'icône des cases du zoo (un animal de l'espèce, une auge, un soigneur).
func zooSpotIcon(dst *ebiten.Image, sp *sim.Spot, x, y float64) bool {
	switch {
	case strings.HasPrefix(sp.ID, "animal_"):
		si := sim.ZooSpecByID(sp.ID[7:])
		s := sim.ZooSpecs[si]
		a := &sim.ZooAnimal{Sp: si, Male: true, Grow: sim.ZooGrowN, Face: V{X: 1}, Pos: V{X: x, Y: y + 18}}
		k := 0.55 / math.Max(0.8, s.Size)
		if s.ID == "girafe" || s.ID == "mammouth" || s.ID == "elephant" {
			k *= 0.8
		}
		scaled(x, y+18, k, func() { drawZooAnimal(dst, a, 0) })
	case strings.HasPrefix(sp.ID, "auges_"):
		roundRect(dst, x-22, y-6, 44, 22, 6, rgb(0x7a5230))
		roundRect(dst, x-18, y-2, 36, 14, 4, rgb(0xe3c45a))
	case strings.HasPrefix(sp.ID, "soigneurs_"):
		lk := staffLook("zoo", sim.WorkerAgent, 0)
		scaled(x, y, 0.42, func() { drawPerson(dst, V{X: x, Y: y + 46}, V{Y: 1}, 0, false, lk, nil) })
	default:
		return false
	}
	return true
}

// ---------------------------------------------------------------- les conseils

// zooHint : le conseil du bas de l'écran, au zoo.
func (g *game) zooHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	pl := gs.Player
	z := p.Zoo
	open := 0
	for _, e := range z.Encs {
		if p.ZooEncOpen(e) {
			open++
		}
	}
	if open == 0 {
		for _, u := range p.Unlocks {
			if u.ID == "enclos_savane" {
				if u.Zone.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return "Achète ton premier enclos : la savane des herbivores, au bord de l'allée de gauche.", u.Zone.C(), true
			}
		}
	}
	// il porte de la nourriture : vers l'auge la plus proche qui en manque
	for _, e := range z.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		f := sim.ZooFood(e.K.Diet)
		if pl.Count(f) == 0 {
			continue
		}
		var best *sim.ZooTrough
		bd := math.Inf(1)
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			if t.Food < sim.ZooTroughCap {
				if d := t.Out.Dist(pl.Pos); d < bd {
					best, bd = t, d
				}
			}
		}
		if best != nil {
			if bd < 70 {
				return "Reste là : tu remplis l'auge.", V{}, false
			}
			return tr.F("Remplis les auges : arrête-toi devant une auge ({enclos}).", "enclos", tr.T(e.K.Name)), best.Out, true
		}
	}
	// l'entrée : une file sans personne pour encaisser
	for _, r := range z.Regs {
		if p.ParcRegOpen(r) && !p.ParcRegManned(r) && len(r.Queue) > 0 {
			if r.Zone().Has(pl.Pos) {
				return "Reste là : tu encaisses les entrées.", V{}, false
			}
			return tr.F("Des visiteurs attendent à la caisse {n} : embauche une caissière, ou mets-toi derrière la cabine.", "n", itoa(r.N)), r.Zone().C(), true
		}
	}
	// il porte un produit d'un stand : vers son stand
	for _, c := range z.Courts {
		for _, st := range c.Stands {
			if st.Built() && pl.Count(st.It) > 0 && st.St.Stock < st.St.StockMax {
				if st.St.Zone.Has(pl.Pos) {
					return "Reste là : tu remplis le stand.", V{}, false
				}
				return tr.F("Remplis le stand « {nom} » : arrête-toi devant lui.", "nom", tr.T(sim.Items[st.It].Name)), st.St.Zone.C(), true
			}
		}
	}
	if z.Refused > 0 && p.ParcParkTotal() < sim.ParcParkMax && p.ParcParkTotal()-p.ParkUsedParc() <= 2 {
		if sp := p.Spot("parking"); sp != nil {
			return "Le parking est plein : des visiteurs repartent ! Agrandis-le (case sur la place de l'entrée, à droite).", sp.Zone.C(), true
		}
	}
	// un stand vide, sans employé
	for _, c := range z.Courts {
		for _, st := range c.Stands {
			if st.Built() && st.St.Stock == 0 && st.Staff == nil && st.Pal.Pile > 0 {
				return tr.F("Le stand « {nom} » est vide : prends-en à la réserve, ou embauche son employé.", "nom", tr.T(sim.Items[st.It].Name)), st.Pal.Zone.C(), true
			}
		}
	}
	// des auges vides
	for _, e := range z.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		food := 0
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			food += t.Food
		}
		if food > 0 || len(e.Animals) == 0 {
			continue
		}
		f := sim.ZooFood(e.K.Diet)
		var pal *sim.Station
		for _, s := range p.Stations {
			if s.Kind == sim.Pallet && s.Item == f {
				pal = s
			}
		}
		if pal != nil && pal.Pile > 0 {
			if len(e.Keepers) > 0 {
				continue // (les soigneurs s'en occupent)
			}
			return tr.F("Les auges sont vides ({enclos}) : prends de quoi les remplir à l'entrepôt, ou embauche un soigneur.", "enclos", tr.T(e.K.Name)), pal.Zone.C(), true
		}
		from := map[int]string{sim.ZooHerb: "la ferme (le grenier à foin)", sim.ZooCarn: "la ferme d'élevage (les carcasses de bœuf)", sim.ZooFish: "le port (les sardines)"}[e.K.Diet]
		return tr.F("Plus rien à l'entrepôt pour « {enclos} » : la nourriture arrive en camion de {lieu}, par son quai « → zoo ».", "enclos", tr.T(e.K.Name), "lieu", tr.T(from)), V{}, false
	}
	return "", V{}, false
}

// drawZooRock : six formes de rochers (pierre taillée, bloc troué, dalle fendue, rocher allongé,
// pierre plate, rochers empilés), avec une face éclairée, un flanc sombre et des herbes au pied.
func drawZooRock(dst *ebiten.Image, x, y, k float64, v int, grass, desert bool) {
	mid, top, side, hole := rgb(0x9a968a), rgb(0xbdb9ad), rgb(0x76726a), rgb(0x5f5c55)
	if desert { // (les grès ocre du désert)
		mid, top, side, hole = rgb(0xa8743e), rgb(0xc48d52), rgb(0x7e5430), rgb(0x6a4426)
	}
	P := func(c color.Color, pts ...float64) {
		vs := make([]V, 0, len(pts)/2)
		for i := 0; i+1 < len(pts); i += 2 {
			vs = append(vs, V{X: x + pts[i]*k, Y: y + pts[i+1]*k})
		}
		polygon(dst, vs, c)
	}
	crack := func(x1, y1, x2, y2 float64) { line(dst, x+x1*k, y+y1*k, x+x2*k, y+y2*k, 2*k, hole) }
	w := 60.0
	switch v {
	case 0: // pierre taillée, penchée
		w = 62
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(mid, -56, 0, -48, -22, 20, -78, 46, -70, 52, -10, 40, 0)
		P(top, -48, -22, 20, -78, 34, -60, -30, -14)
		P(side, 34, -60, 46, -70, 52, -10, 40, 0, 30, -4)
		circle(dst, x+10*k, y-36*k, 3*k, hole)
		circle(dst, x+18*k, y-28*k, 2*k, hole)
	case 1: // gros bloc troué
		w = 54
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(mid, -50, 0, -54, -40, -40, -70, 0, -76, 40, -70, 52, -40, 48, 0)
		P(top, -54, -40, -40, -70, 0, -76, 40, -70, 30, -54, -36, -50)
		P(side, 40, -70, 52, -40, 48, 0, 36, 0, 38, -50)
		for _, h := range [][3]float64{{-26, -40, 5}, {-8, -54, 4}, {12, -34, 5}, {-30, -18, 3}, {22, -56, 3}, {4, -18, 4}} {
			circle(dst, x+h[0]*k, y+h[1]*k, h[2]*k, hole)
		}
		crack(6, -76, 10, -50)
	case 2: // dalle fendue
		w = 58
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(mid, -54, 0, -58, -36, -40, -54, 40, -56, 54, -40, 50, 0)
		P(top, -58, -36, -40, -54, 40, -56, 54, -40, 30, -32, -44, -30)
		P(side, 30, -32, 54, -40, 50, 0, 26, 0)
		crack(-20, -30, -14, -12)
		crack(-14, -12, -22, 0)
		crack(36, -30, 40, -10)
		crack(-30, -46, 0, -42)
	case 3: // rocher allongé
		w = 76
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(mid, -72, 0, -66, -24, -20, -44, 40, -50, 70, -30, 74, 0)
		P(top, -66, -24, -20, -44, 40, -50, 70, -30, 40, -22, -40, -14)
		P(side, -72, 0, -40, -14, 40, -22, 70, -30, 74, 0)
		crack(-30, -30, 10, -36)
		crack(20, -40, 46, -36)
	case 4: // pierre plate et large
		w = 64
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(mid, -62, 0, -64, -20, -50, -40, 30, -44, 60, -30, 58, 0)
		P(top, -64, -20, -50, -40, 30, -44, 60, -30, 20, -24, -40, -22)
		P(side, -62, 0, -64, -20, -40, -22, 20, -24, 60, -30, 58, 0)
		crack(-50, -12, 0, -10)
		crack(-20, -34, 10, -30)
	default: // deux rochers empilés
		w = 56
		ellipse(dst, x+6*k, y+2*k, w*k, 12*k, rgba(0x000000, 0.18))
		P(side, -54, 0, -50, -22, 50, -26, 54, 0)
		P(mid, -50, -22, -40, -32, 46, -36, 50, -26)
		P(mid, -40, -30, -10, -76, 20, -86, 40, -60, 44, -34)
		P(top, -40, -30, -10, -76, 20, -86, 6, -44)
		P(side, 20, -86, 40, -60, 44, -34, 24, -36)
		circle(dst, x+2*k, y-60*k, 4*k, hole)
		circle(dst, x+12*k, y-68*k, 3*k, hole)
	}
	if !grass {
		return
	}
	for _, sx := range []float64{-w - 4, w + 2} { // des herbes au pied
		for j := 0.0; j < 3; j++ {
			line(dst, x+sx*k, y, x+(sx+(j-1)*8)*k, y-(18+6*j)*k, 2.5*k, rgb(0x6f8f3a))
		}
	}
}
