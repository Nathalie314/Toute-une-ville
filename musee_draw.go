package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le musée (28/12) : en bas, le hall d'entrée (le guichet des badges) ; au-dessus, les vitrines, une par lieu,
// rangées comme sur la carte. Chaque badge gagné y est une médaille sur son socle ; un badge qui manque, un
// socle vide. Une vitrine complète a son cadre doré.

// musTitle : le nom écrit sous la vitrine.
func musTitle(id string) string {
	if id == "ville" {
		return "Clairbourg"
	}
	if id == "mairie" {
		return "La mairie"
	}
	if n, ok := mapNames[id]; ok {
		return n
	}
	return busNames[id]
}

func (g *game) museeGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	road(dst, tl, br, sim.RoadY)
	h := sim.MusHall()
	x0, y0 := sim.MusX0-60, sim.MusBldY()
	w, y1 := float64(sim.MusCols)*sim.MusCellW+120, sim.MusBldY1()
	door := sim.MusDoorX()
	rect(dst, door-110, y1, 220, sim.RoadY-16-y1, rgb(0xd6d2c8)) // (le parvis)
	slab(dst, x0, y0, w, y1-y0, 8, 16, 0xb8ad9a)
	// le sol : un marbre clair, en grandes dalles
	rect(dst, x0+16, y0+16, w-32, y1-y0-32, rgb(0xf1ece2))
	for y := y0 + 16; y < y1-16; y += 160 {
		line(dst, x0+16, y, x0+w-16, y, 1.5, rgba(0xb8ad9a, 0.35))
	}
	for x := x0 + 16; x < x0+w-16; x += 160 {
		line(dst, x, y0+16, x, y1-16, 1.5, rgba(0xb8ad9a, 0.35))
	}
	// le hall : un tapis rouge de la porte au guichet
	rect(dst, h.X, h.Y, h.W, 8, rgb(0xb8ad9a))
	rect(dst, door-90, sim.MusDesk().Y+sim.MusDesk().H, 180, y1-sim.MusDesk().Y-sim.MusDesk().H, rgb(0x9a2a3a))
	rect(dst, door-78, sim.MusDesk().Y+sim.MusDesk().H, 156, y1-sim.MusDesk().Y-sim.MusDesk().H, rgb(0xb83a4a))
	sayOutlined(dst, "MUSÉE DE CLAIRBOURG", door, h.Y+70, 46, 0, rgb(0x6a4a8a), rgb(0xffffff))
	say(dst, "Badges : touche B", door, h.Y+118, 24, true, 0, rgba(0x4a3a5a, 0.8))
	// la case du guichet (la page de tous les badges)
	d := sim.MusDesk()
	dashedRect(dst, d.X, d.Y, d.W, d.H, 4, 14, g.t*20, rgba(0x6a4a8a, 0.8))
	say(dst, "Tous les badges", d.C().X, d.Y+d.H-24, 20, true, 0, rgb(0x6a4a8a))
	// sous chaque vitrine : un tapis où l'on s'arrête pour la regarder
	for k := range sim.MusVitrines {
		z := sim.MusZone(k)
		roundRect(dst, z.X, z.Y, z.W, z.H, 16, rgba(0x6a4a8a, 0.14))
	}
}

func (g *game) museeDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	gs := g.sim
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// le guichet, et la gardienne derrière
	d := sim.MusDesk()
	add(d.C().X, d.Y+10, func() {
		cx, cy := d.C().X, d.Y-40
		ellipse(dst, cx+6, cy+44, 200, 28, rgba(0x000000, 0.18))
		roundRect(dst, cx-180, cy-20, 360, 64, 14, rgb(0x6a4a8a))
		roundRect(dst, cx-170, cy-14, 340, 26, 8, rgb(0x8a6aaa))
		medal(dst, sim.IconStar, cx-110, cy-6, true)
		lk := lookFrom(4242)
		lk.woman, lk.shirt = true, 0x4a3a6a
		drawSeatedTop(dst, V{X: cx + 60, Y: cy - 50}, V{Y: 1}, lk)
	})
	// les vitrines
	for k, id := range sim.MusVitrines {
		k, id := k, id
		r := sim.MusCase(k)
		add(r.C().X, r.Y+r.H, func() { g.musCase(dst, k, id, r) })
	}
	// (26/12) les fèves géantes des familles complètes, dans le hall, de part et d'autre du tapis
	k := 0
	for _, e := range sim.FeveEvents {
		for _, fam := range e.Fams {
			n := 0
			if gs.Feves != nil {
				n = gs.Feves.Decos[fam.ID]
			}
			side := float64(1 - 2*(k%2))
			fx := sim.MusDoorX() - side*(900+float64(k/2)*700)
			fy := sim.MusHall().Y + 470
			k++
			if n == 0 {
				continue
			}
			fam, n := fam, n
			add(fx, fy+60, func() { g.musFeveDeco(dst, fam, n, fx, fy) })
		}
	}
	// les visiteurs
	for _, v := range p.Mus.Vis {
		v := v
		add(v.Pos.X, v.Pos.Y, func() {
			lk := lookFrom(v.Look)
			drawPerson(dst, v.Pos, v.Face, v.WalkT, v.Moving, lk, nil)
		})
	}
	_ = gs
	return ds
}

// musCase : une vitrine : un meuble de bois, le velours de la couleur du lieu, les médailles sous le verre, la
// plaque (le nom, le compte, le bonus).
func (g *game) musCase(dst *ebiten.Image, k int, id string, r sim.Rect) {
	gs := g.sim
	full := gs.MusFull(id)
	col := busCols[id]
	switch id {
	case "ville":
		col = 0x3a8a5a
	case "mairie":
		col = 0x5b7fd6
	}
	ellipse(dst, r.C().X+8, r.Y+r.H+12, r.W*0.55, 22, rgba(0x000000, 0.2))
	frame := uint32(0x6a4a2a)
	if full {
		frame = 0xd4a017
	}
	roundRect(dst, r.X-12, r.Y-12, r.W+24, r.H+24, 14, rgb(frame))
	rect(dst, r.X, r.Y, r.W, r.H, rgb(shade32(col, 0.55)))
	i := 0
	for _, b := range sim.Badges {
		if b.Place != id {
			continue
		}
		c := sim.MusSlotAt(k, i)
		i++
		ellipse(dst, c.X, c.Y+44, 44, 12, rgba(0x000000, 0.25)) // (le socle)
		rect(dst, c.X-30, c.Y+36, 60, 14, rgb(0xe8e0d0))
		if gs.Badges[b.ID] {
			scaled(c.X, c.Y, 0.85, func() { medal(dst, b.Icon, c.X, c.Y-8, true) })
		} else {
			circle(dst, c.X, c.Y, 28, rgba(0xffffff, 0.12))
			say(dst, "?", c.X, c.Y, 32, true, 0, rgba(0xffffff, 0.35))
		}
	}
	// le verre, et un reflet
	rect(dst, r.X, r.Y, r.W, r.H, rgba(0xcfe8f7, 0.16))
	rect(dst, r.X, r.Y, r.W, 6, rgba(0xffffff, 0.3)) // (le reflet du verre)
	if full {                                        // (des étincelles)
		for j := 0; j < 4; j++ {
			a := g.t*1.5 + float64(j)*1.6
			sx := r.X + r.W*(0.1+0.27*float64(j)) + math.Sin(a)*10
			circle(dst, sx, r.Y-24+math.Cos(a)*6, 5, rgba(0xffe680, 0.6+0.4*math.Sin(a*2)))
		}
	}
	// la plaque, au-dessus
	got, tot := gs.MusCount(id)
	info := tr.F("{a}/{b}  ·  +{p} %", "a", itoa(got), "b", itoa(tot), "p", pctStr(gs.MusBonus(id)))
	tw := math.Max(420, math.Max(textWidth(musTitle(id), 30, true), textWidth(info, 24, true))+70)
	py := r.Y - 112
	roundRect(dst, r.C().X-tw/2, py, tw, 88, 12, rgb(frame))
	say(dst, musTitle(id), r.C().X, py+28, 30, true, 0, rgb(0xffffff))
	say(dst, info, r.C().X, py+64, 24, true, 0, rgb(0xfff0c2))
}

// museeHUD : s'arrêter devant une vitrine ouvre la page de ses badges ; au guichet, tous les badges.
func (g *game) museeHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Mus == nil {
		return
	}
	pl := g.sim.Player
	in := 0
	if sim.MusDesk().Has(pl.Pos) {
		in = -1
	}
	for k := range sim.MusVitrines {
		if sim.MusZone(k).Has(pl.Pos) {
			in = k + 1
		}
	}
	if in != 0 && !pl.Moving && g.musZone != in && g.panel == panelNone {
		g.musZone = in
		g.badgeSect = ""
		if in > 0 {
			g.badgeSect = sim.MusVitrines[in-1]
		}
		g.scroll = 0
		g.openPanel(panelBadges)
	}
	if in == 0 {
		g.musZone = 0
	}
}

// musFeveDeco : (26/12) la fève géante d'une famille de fèves complétée : son socle, sa plaque, son « ×n ».
func (g *game) musFeveDeco(dst *ebiten.Image, fam *sim.FeveFam, n int, x, y float64) {
	ellipse(dst, x+8, y+70, 170, 26, rgba(0x000000, 0.2))
	roundRect(dst, x-150, y+20, 300, 50, 10, rgb(0x8a7a6a))
	roundRect(dst, x-140, y+14, 280, 40, 8, rgb(0xb8ad9a))
	feveIcon(dst, feveDecoIcon(fam), x, y-110, 130)
	roundRect(dst, x-170, y+86, 340, 64, 12, rgb(0x6a4a8a))
	sayFit(dst, fam.Deco, x, y+106, 20, true, 0, 320, rgb(0xffffff))
	say(dst, tr.F("+{p} % aux gains de la ville", "p", pctStr(float64(n)*sim.FeveDecoPct)), x, y+132, 17, false, 0, rgb(0xffe6a0))
	if n > 1 {
		circle(dst, x+120, y-210, 40, rgb(0xd4a017))
		say(dst, "×"+itoa(n), x+120, y-210, 34, true, 0, rgb(0xffffff))
	}
}
