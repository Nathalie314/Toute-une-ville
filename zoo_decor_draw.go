package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le décor du zoo (8/12, d'après son image d'inspiration) : clôtures blanches à lisse rose, allées
// pavées, panneaux de direction aux croisements, pupitres d'information devant les enclos, grand
// plan du zoo à l'entrée et lampadaires le long de l'avenue.

const (
	zooPink  = 0xf08aa8
	zooPinkL = 0xffc4d6
	zooWhite = 0xfbf8f2
	zooGrey  = 0xb9b2a6
)

// zooFence : la clôture d'un enclos. En haut et en bas, on la voit de face (poteaux, deux lisses
// blanches, la lisse du haut rose) ; sur les côtés, de dessus (une lisse rose et ses poteaux).
func zooFence(dst *ebiten.Image, r sim.Rect) {
	const step = 70.0
	front := func(y float64) {
		rect(dst, r.X, y+3, r.W, 8, rgba(0x000000, 0.12)) // l'ombre au sol
		rect(dst, r.X, y-14, r.W, 6, rgb(zooGrey))
		rect(dst, r.X, y-13, r.W, 4, rgb(zooWhite))
		for x := r.X; x <= r.X+r.W+1; x += step {
			rect(dst, x-6, y-36, 12, 40, rgb(zooGrey))
			rect(dst, x-5, y-35, 10, 38, rgb(zooWhite))
		}
		rect(dst, r.X-4, y-34, r.W+8, 9, rgb(0xc8657f))
		rect(dst, r.X-4, y-34, r.W+8, 6, rgb(zooPink))
		rect(dst, r.X-4, y-34, r.W+8, 2, rgb(zooPinkL))
	}
	side := func(x float64) {
		rect(dst, x+4, r.Y, 5, r.H, rgba(0x000000, 0.10))
		rect(dst, x-4, r.Y, 8, r.H, rgb(0xc8657f))
		rect(dst, x-4, r.Y, 6, r.H, rgb(zooPink))
		for y := r.Y; y <= r.Y+r.H+1; y += step {
			rect(dst, x-8, y-8, 16, 16, rgb(zooGrey))
			rect(dst, x-7, y-7, 14, 14, rgb(zooWhite))
		}
	}
	side(r.X)
	side(r.X + r.W)
	front(r.Y)
	front(r.Y + r.H)
}

// zooPaving : des dalles claires sur une allée (seulement la partie visible).
func zooPaving(dst *ebiten.Image, b sim.Rect, tl, br V, seed int) {
	const cw, ch = 110.0, 64.0
	x0 := math.Max(b.X+30, math.Floor(tl.X/cw)*cw)
	x1 := math.Min(b.X+b.W-30, br.X+cw)
	y0 := math.Max(b.Y+24, math.Floor(tl.Y/ch)*ch)
	y1 := math.Min(b.Y+b.H-24, br.Y+ch)
	for y := math.Floor((y0-b.Y)/ch)*ch + b.Y + 24; y < y1-ch*0.5; y += ch {
		row := int(math.Round((y - b.Y) / ch))
		off := 0.0
		if row%2 == 1 {
			off = cw / 2
		}
		for x := math.Floor((x0-b.X)/cw)*cw + b.X + 30 - off; x < x1-cw*0.6; x += cw {
			if x < b.X+20 {
				continue
			}
			k := hash2(int(x), int(y), seed)
			c := rgba(0xfff4dc, 0.55)
			if k < 0.18 {
				c = rgba(0xd9c193, 0.45)
			}
			roundRect(dst, x+5, y+5, cw-10, ch-10, 12, c)
		}
	}
}

// ---------------------------------------------------------------- les panneaux

type zooDest struct {
	at   V
	name string
}

// zooDests : les endroits qu'indiquent les panneaux (enclos ouverts, zones de restauration, sortie).
func zooDests(p *sim.Place) []zooDest {
	var ds []zooDest
	for _, e := range p.Zoo.Encs {
		if p.ZooEncOpen(e) {
			ds = append(ds, zooDest{e.K.R.C(), e.K.Name})
		}
	}
	for side := 0; side < 2; side++ {
		ds = append(ds, zooDest{sim.ZooCourtRect(side).C(), "Restauration"})
	}
	ds = append(ds, zooDest{V{X: sim.ZooAvX, Y: sim.ZooRegY}, "Sortie"})
	return ds
}

// zooJunction : un croisement d'allées, le coin où l'on plante son panneau et les directions.
type zooJunction struct {
	c, off V
	dirs   []V
}

func zooJunctions() []zooJunction {
	pw := sim.ZooPathW
	topC, botC, passC := sim.ZooPathT+pw/2, sim.ZooPathB+pw/2, sim.ZooPassY+pw/2
	lC, rC := sim.ZooRingL+pw/2, sim.ZooRingR+pw/2
	L, R, U, D := V{X: -1}, V{X: 1}, V{Y: -1}, V{Y: 1}
	o := pw/2 + 70
	return []zooJunction{
		{V{X: lC, Y: topC}, V{X: o, Y: o}, []V{L, R, D}},
		{V{X: sim.ZooAvX, Y: topC}, V{X: o, Y: o}, []V{L, R, D}},
		{V{X: rC, Y: topC}, V{X: -o, Y: o}, []V{L, R, D}},
		{V{X: lC, Y: passC}, V{X: o, Y: -o}, []V{U, R, D}},
		{V{X: sim.ZooAvX, Y: passC}, V{X: o, Y: -o}, []V{L, R, U, D}},
		{V{X: rC, Y: passC}, V{X: -o, Y: -o}, []V{U, L, D}},
		{V{X: lC, Y: botC}, V{X: o, Y: -o}, []V{L, R, U}},
		{V{X: sim.ZooAvX, Y: botC}, V{X: o, Y: o}, []V{L, R, U, D}},
		{V{X: rC, Y: botC}, V{X: -o, Y: -o}, []V{L, R, U}},
	}
}

// zooPick : la destination la mieux placée dans une direction (droit devant, pas trop de côté).
func zooPick(ds []zooDest, from, d V, used map[string]bool) string {
	best, bs := "", math.Inf(1)
	for _, q := range ds {
		v := q.at.Sub(from)
		along := v.X*d.X + v.Y*d.Y
		if along < 300 || used[q.name] {
			continue
		}
		perp := math.Abs(v.X*d.Y - v.Y*d.X)
		if perp > along*1.6+600 {
			continue
		}
		if s := along + 1.4*perp; s < bs {
			best, bs = q.name, s
		}
	}
	return best
}

var zooPlankCols = []uint32{0x3f8f4a, 0xe08a2e, 0x3a7cc0, 0x9a5a33}

// drawZooSignpost : un poteau de bois et ses planches en flèche.
func drawZooSignpost(dst *ebiten.Image, at V, planks []string, dirs []V) {
	x, y := at.X, at.Y
	ellipse(dst, x+6, y, 26, 9, rgba(0x000000, 0.18))
	top := y - 70 - 40*float64(len(planks))
	rect(dst, x-6, top, 12, y-top, rgb(0x5e3b1e))
	rect(dst, x-4, top, 6, y-top, rgb(0x8a5a33))
	circle(dst, x, top, 8, rgb(0x5e3b1e))
	for i, s := range planks {
		py := top + 26 + float64(i)*40
		w := math.Max(90, textWidth(s, 17, true)+34)
		c := zooPlankCols[i%len(zooPlankCols)]
		d := dirs[i]
		x0 := x - w/2
		switch {
		case d.X > 0:
			x0 = x - 20
		case d.X < 0:
			x0 = x + 20 - w
		}
		rect(dst, x0+4, py-12, w, 30, rgba(0x000000, 0.15))
		rect(dst, x0, py-16, w, 30, rgb(c))
		rect(dst, x0, py-16, w, 4, rgba(0xffffff, 0.25))
		tx := x0 + w/2
		switch {
		case d.X > 0: // la pointe à droite
			polygon(dst, []V{{X: x0 + w, Y: py - 16}, {X: x0 + w + 18, Y: py - 1}, {X: x0 + w, Y: py + 14}}, rgb(c))
		case d.X < 0:
			polygon(dst, []V{{X: x0, Y: py - 16}, {X: x0 - 18, Y: py - 1}, {X: x0, Y: py + 14}}, rgb(c))
		default: // vers le haut ou le bas : un petit triangle sur la planche
			ax := x0 + 16
			tx += 8
			if d.Y < 0 {
				polygon(dst, []V{{X: ax - 7, Y: py + 5}, {X: ax + 7, Y: py + 5}, {X: ax, Y: py - 8}}, rgb(0xffffff))
			} else {
				polygon(dst, []V{{X: ax - 7, Y: py - 8}, {X: ax + 7, Y: py - 8}, {X: ax, Y: py + 5}}, rgb(0xffffff))
			}
		}
		say(dst, s, tx, py-1, 17, true, 0, rgb(0xffffff))
	}
}

// zooLecternAt : le pupitre d'un enclos, devant la clôture côté allée (à côté de son panneau).
func zooLecternAt(ek *sim.ZooEncKind) V {
	r := ek.R
	switch ek.Front {
	case 0:
		return V{X: r.X + r.W - 520, Y: r.Y - 50}
	case 1:
		return V{X: r.X + r.W + 70, Y: r.Y + r.H - 320}
	case 2:
		return V{X: r.X + r.W - 520, Y: r.Y + r.H + 110}
	}
	return V{X: r.X - 70, Y: r.Y + r.H - 320}
}

// drawZooLectern : un petit pupitre incliné (une image de l'animal, quelques lignes à lire).
func drawZooLectern(dst *ebiten.Image, at V, biome string, seed int) {
	x, y := at.X, at.Y
	ellipse(dst, x+4, y, 34, 10, rgba(0x000000, 0.16))
	rect(dst, x-5, y-46, 10, 46, rgb(0x6e4a2a))
	polygon(dst, []V{{X: x - 56, Y: y - 50}, {X: x + 56, Y: y - 50}, {X: x + 50, Y: y - 98}, {X: x - 50, Y: y - 98}}, rgb(0x3f6b3a))
	polygon(dst, []V{{X: x - 50, Y: y - 54}, {X: x + 50, Y: y - 54}, {X: x + 45, Y: y - 94}, {X: x - 45, Y: y - 94}}, rgb(0xf6efdc))
	c := zooBiomeCol[biome]
	roundRect(dst, x-42, y-90, 36, 32, 6, rgb(c[0]))
	// une empreinte de patte
	ellipse(dst, x-24, y-70, 7, 5, rgb(0x5e3b1e))
	for i := 0; i < 3; i++ {
		circle(dst, x-31+float64(i)*7, y-80, 2.6, rgb(0x5e3b1e))
	}
	for i := 0; i < 4; i++ {
		w := 30 + 12*hash2(seed, i, 3)
		rect(dst, x+2, y-88+float64(i)*8, w, 3, rgba(0x6e6656, 0.7))
	}
}

// ---------------------------------------------------------------- le plan

// zooMapAt : le grand plan du zoo, à gauche de l'avenue, juste sous l'allée du bas.
func zooMapAt() V {
	return V{X: sim.ZooAvX - sim.ZooPathW/2 - 420, Y: sim.ZooPathB + sim.ZooPathW + 330}
}

// drawZooMap : le grand panneau du plan (les allées, les enclos ouverts de la couleur de leur
// paysage, les bâtiments uniques, et un point rouge : « vous êtes ici »).
func drawZooMap(dst *ebiten.Image, p *sim.Place, at V, t float64) {
	const bw, bh = 640.0, 330.0
	x, y := at.X, at.Y
	ellipse(dst, x+10, y, bw*0.5, 22, rgba(0x000000, 0.16))
	for _, lx := range []float64{x - bw*0.38, x + bw*0.38} {
		rect(dst, lx-8, y-90, 16, 90, rgb(0x5e3b1e))
		rect(dst, lx-5, y-90, 8, 90, rgb(0x8a5a33))
	}
	bx, by := x-bw/2, y-80-bh
	roundRect(dst, bx-6, by-6, bw+12, bh+12, 16, rgb(0x5e3b1e))
	roundRect(dst, bx, by, bw, bh, 12, rgb(0x8a5a33))
	rect(dst, bx+14, by+10, bw-28, 42, rgb(0x3f8f4a))
	say(dst, "Plan du zoo", x, by+31, 24, true, 0, rgb(0xffffff))
	mx, my, mw, mh := bx+16, by+60, bw-32, bh-74
	rect(dst, mx, my, mw, mh, rgb(0x9cc97a))
	top, bot := sim.ZooTop, sim.ZooPlazaY+600
	s := math.Min(mw/sim.ZooW, mh/(bot-top))
	ox := mx + (mw-sim.ZooW*s)/2
	m := func(r sim.Rect) (float64, float64, float64, float64) {
		return ox + r.X*s, my + (r.Y-top)*s, r.W * s, r.H * s
	}
	pw := sim.ZooPathW
	for _, b := range []sim.Rect{
		{X: 200, Y: sim.ZooPathT, W: sim.ZooW - 400, H: pw},
		{X: 200, Y: sim.ZooPathB, W: sim.ZooW - 400, H: pw},
		{X: sim.ZooRingL, Y: sim.ZooPathT, W: pw, H: sim.ZooPathB - sim.ZooPathT + pw},
		{X: sim.ZooRingR, Y: sim.ZooPathT, W: pw, H: sim.ZooPathB - sim.ZooPathT + pw},
		{X: sim.ZooRingL, Y: sim.ZooPassY, W: sim.ZooRingR - sim.ZooRingL, H: pw},
		{X: sim.ZooAvX - pw/2, Y: sim.ZooPathT, W: pw, H: sim.ZooPlazaY + 40 - sim.ZooPathT},
		{X: sim.ZooAvX - 1500, Y: sim.ZooPlazaY, W: 3000, H: 500},
	} {
		a, b2, c, d := m(b)
		rect(dst, a, b2, math.Max(c, 3), math.Max(d, 3), rgb(0xf3e3bd))
	}
	for side := 0; side < 2; side++ {
		a, b2, c, d := m(sim.ZooCourtRect(side))
		rect(dst, a, b2, c, d, rgb(0xeadfc4))
	}
	for _, e := range p.Zoo.Encs {
		a, b2, c, d := m(e.K.R)
		if !p.ZooEncOpen(e) {
			rect(dst, a, b2, c, d, rgba(0xffffff, 0.25))
			continue
		}
		rect(dst, a, b2, c, d, rgb(zooBiomeCol[e.K.Biome][0]))
		strokeRect(dst, a, b2, c, d, 1.5, rgb(zooPink))
	}
	for i := range sim.ZooBuilds {
		if p.ZooBuildBuilt(i) {
			a, b2, c, d := m(sim.ZooBuildRect(i))
			rect(dst, a, b2, c, d, rgb(0xc0504d))
		}
	}
	// vous êtes ici
	hx, hy := ox+at.X*s, my+(at.Y-top)*s
	pulse := 7 + 2*math.Sin(t*4)
	circle(dst, hx, hy, pulse, rgba(0xe03c3c, 0.35))
	circle(dst, hx, hy, 5, rgb(0xffffff))
	circle(dst, hx, hy, 3.5, rgb(0xe03c3c))
}

// drawZooLamp : un lampadaire (poteau vert, globe blanc).
func drawZooLamp(dst *ebiten.Image, at V) {
	x, y := at.X, at.Y
	ellipse(dst, x+4, y, 16, 6, rgba(0x000000, 0.16))
	rect(dst, x-4, y-150, 8, 150, rgb(0x2f5a3a))
	rect(dst, x-9, y-10, 18, 10, rgb(0x2f5a3a))
	circle(dst, x, y-160, 15, rgb(0x2f5a3a))
	circle(dst, x, y-162, 12, rgb(0xfff8de))
	circle(dst, x-4, y-166, 4, rgb(0xffffff))
}

// drawZooPlanter : un bac de fleurs.
func drawZooPlanter(dst *ebiten.Image, at V, seed int) {
	x, y := at.X, at.Y
	ellipse(dst, x+4, y, 40, 10, rgba(0x000000, 0.14))
	roundRect(dst, x-36, y-34, 72, 34, 6, rgb(0xb07a4f))
	rect(dst, x-36, y-34, 72, 6, rgb(0xc99568))
	for i := 0; i < 7; i++ {
		fx := x - 28 + float64(i)*9.3
		fy := y - 40 - 8*hash2(seed, i, 1)
		circle(dst, fx, fy, 9, rgb(0x5f9e4a))
	}
	cols := []uint32{zooPink, 0xffe066, 0xffffff, 0xe0607e}
	for i := 0; i < 6; i++ {
		fx := x - 26 + 52*hash2(seed, i, 2)
		fy := y - 50 + 14*hash2(seed, i, 3)
		circle(dst, fx, fy, 5, rgb(cols[(seed+i)%len(cols)]))
	}
}

// zooDecorDrawables : les panneaux, pupitres, le plan, les lampadaires et les bacs de fleurs.
func (g *game) zooDecorDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, in func(V, float64) bool) []drawable {
	t := g.t
	var dests []zooDest
	for _, j := range zooJunctions() {
		at := j.c.Add(j.off)
		if !in(at, 400) {
			continue
		}
		if dests == nil {
			dests = zooDests(p)
		}
		used := map[string]bool{}
		var planks []string
		var dirs []V
		for _, d := range j.dirs {
			if s := zooPick(dests, j.c, d, used); s != "" {
				used[s] = true
				planks = append(planks, s)
				dirs = append(dirs, d)
			}
		}
		if len(planks) > 0 {
			ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawZooSignpost(dst, at, planks, dirs) }})
		}
	}
	for _, e := range p.Zoo.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		at := zooLecternAt(e.K)
		if in(at, 150) {
			b, k := e.K.Biome, e.Idx
			ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawZooLectern(dst, at, b, k) }})
		}
	}
	for i := range sim.ZooBuilds { // les jardins des bâtiments uniques
		z := sim.ZooBuildZone(i)
		if !p.ZooBuildBuilt(i) || !in(z.C(), math.Max(z.W, z.H)/2+300) {
			continue
		}
		for _, pr := range zooGardenProps(dst, i, t) {
			ds = append(ds, drawable{x: pr.at.X, y: pr.at.Y, fn: pr.fn})
		}
	}
	if at := zooMapAt(); in(at, 500) {
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawZooMap(dst, p, at, t) }})
	}
	// le long de l'avenue : des lampadaires, et des bacs de fleurs entre eux
	pw := sim.ZooPathW
	for i, y := 0, sim.ZooPathT+pw+450; y < sim.ZooPathB-150; i, y = i+1, y+600 {
		if y > sim.ZooPassY-450 && y < sim.ZooPassY+pw+200 {
			continue
		}
		for k, x := range []float64{sim.ZooAvX - pw/2 - 50, sim.ZooAvX + pw/2 + 50} {
			at := V{X: x, Y: y}
			if !in(at, 300) {
				continue
			}
			if i%2 == 0 {
				ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawZooLamp(dst, at) }})
			} else {
				seed := i*7 + k
				ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawZooPlanter(dst, at, seed) }})
			}
		}
	}
	return ds
}
