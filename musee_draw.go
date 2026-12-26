package main

import (
	"math"
	"math/rand"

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
	// (26/12) les décorations des familles de fèves complétées : discrètes, de-ci de-là (sa demande : « plus
	// discrètes, de ci, de là, dans un coin, au bout d'une vitrine, contre un mur. Un tableau sur le mur »)
	k := 0
	spots := musDecoSpots()
	for _, e := range sim.FeveEvents {
		for _, fam := range e.Fams {
			n := 0
			if gs.Feves != nil {
				n = gs.Feves.Decos[fam.ID]
			}
			sp := spots[k%len(spots)]
			k++
			if n == 0 {
				continue
			}
			fam, n := fam, n
			add(sp.x, sp.y+4, func() { g.musFeveDeco(dst, fam, n, sp) })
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

// musDecoSpot : la place d'une décoration du musée : au bout d'une vitrine (une figurine sur une colonne) ou au
// mur (un tableau, au mur du fond).
type musDecoSpot struct {
	x, y  float64
	paint bool
}

var musSpots []musDecoSpot

// musDecoSpots : toutes les places, mélangées une fois pour toutes (toujours dans le même ordre : une famille garde
// sa place), pour que les décorations se dispersent dans tout le musée.
func musDecoSpots() []musDecoSpot {
	if musSpots != nil {
		return musSpots
	}
	var out []musDecoSpot
	for k := range sim.MusVitrines {
		r := sim.MusCase(k)
		out = append(out, musDecoSpot{x: r.X - 58, y: r.Y + r.H}) // (à gauche seulement : à droite, c'est la même allée)
	}
	for c := 1; c < sim.MusCols; c++ { // au mur du fond, entre les plaques des vitrines
		out = append(out, musDecoSpot{x: sim.MusX0 + float64(c)*sim.MusCellW, y: sim.MusBldY() + 40, paint: true})
	}
	// mélangées, puis une colonne, un tableau, une colonne… (que les décorations varient)
	var cols, paints []musDecoSpot
	for _, sp := range out {
		if sp.paint {
			paints = append(paints, sp)
		} else {
			cols = append(cols, sp)
		}
	}
	rng := rand.New(rand.NewSource(7))
	rng.Shuffle(len(cols), func(i, j int) { cols[i], cols[j] = cols[j], cols[i] })
	rng.Shuffle(len(paints), func(i, j int) { paints[i], paints[j] = paints[j], paints[i] })
	out = out[:0]
	for i := 0; i < len(cols) || i < len(paints); i++ {
		if i < len(cols) {
			out = append(out, cols[i])
		}
		if i < len(paints) {
			out = append(out, paints[i])
		}
	}
	musSpots = out
	return out
}

var famCols = map[string]uint32{"rois_cour": 0x7a3a8a, "rois_ferme": 0x5a9a3a, "rois_douceurs": 0xe07a9a, "rois_hiver": 0x3a6aa8}

// musFeveDeco : (26/12) la décoration d'une famille de fèves : une figurine sur sa colonne, ou un tableau ; « ×n ».
func (g *game) musFeveDeco(dst *ebiten.Image, fam *sim.FeveFam, n int, sp musDecoSpot) {
	x, y := sp.x, sp.y
	var bx, by float64
	if sp.paint {
		col := famCols[fam.ID]
		roundRect(dst, x-82, y, 164, 132, 6, rgb(0xb8860b))      // le cadre doré
		rect(dst, x-70, y+12, 140, 108, rgb(shade32(col, 0.75))) // la toile
		rect(dst, x-70, y+84, 140, 36, rgb(shade32(col, 0.55)))
		feveIcon(dst, feveDecoIcon(fam), x, y+62, 36)
		bx, by = x+70, y+12
	} else {
		ellipse(dst, x+4, y, 40, 10, rgba(0x000000, 0.2))
		rect(dst, x-24, y-70, 48, 70, rgb(0xe8e0d0)) // la colonne de marbre
		rect(dst, x-24, y-70, 10, 70, rgba(0xffffff, 0.4))
		rect(dst, x-32, y-80, 64, 12, rgb(0xd8cfbf))
		rect(dst, x-30, y-6, 60, 8, rgb(0xd8cfbf))
		feveIcon(dst, feveDecoIcon(fam), x, y-110, 30)
		bx, by = x+30, y-140
	}
	if n > 1 {
		circle(dst, bx, by, 18, rgb(0xd4a017))
		say(dst, "×"+itoa(n), bx, by, 18, true, 0, rgb(0xffffff))
	}
}
