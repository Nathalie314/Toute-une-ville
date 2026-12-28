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
	spots := musDecoSpots()
	for _, e := range sim.FeveEvents {
		for _, fam := range e.Fams {
			n := 0
			if gs.Feves != nil {
				n = gs.Feves.Decos[fam.ID]
			}
			sp := spots[fam.ID]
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

// musDecoSpot : la place d'une décoration du musée (sa demande du 26/12 : « plus discrètes, de ci, de là, dans un
// coin, au bout d'une vitrine, contre un mur » ; puis « tous les objets sont à thème… des masques accrochés au mur ou
// un pirate à l'entrée ») : au bout d'une vitrine (sur une colonne), au mur du fond, ou dans le hall près de l'entrée.
type musDecoSpot struct {
	x, y float64
	kind string // « vitrine », « mur », « entree »
}

var musSpots map[string]musDecoSpot

// musDecoSpots : la place de chaque famille (selon le genre de sa décoration), choisie une fois pour toutes : les
// places de chaque genre sont mélangées, puis données aux familles dans l'ordre des fêtes ; plus de place de ce
// genre : au bout d'une vitrine.
func musDecoSpots() map[string]musDecoSpot {
	if musSpots != nil {
		return musSpots
	}
	pools := map[string][]musDecoSpot{}
	for k := range sim.MusVitrines {
		r := sim.MusCase(k)
		pools["vitrine"] = append(pools["vitrine"], musDecoSpot{r.X - 58, r.Y + r.H, "vitrine"}) // (à gauche : à droite, c'est la même allée)
	}
	for c := 1; c < sim.MusCols; c++ { // au mur du fond, entre les plaques des vitrines
		pools["mur"] = append(pools["mur"], musDecoSpot{sim.MusX0 + float64(c)*sim.MusCellW, sim.MusBldY() + 40, "mur"})
	}
	rng := rand.New(rand.NewSource(7))
	for _, k := range []string{"vitrine", "mur"} {
		p := pools[k]
		rng.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
	}
	h := sim.MusHall()
	for i := 0; i < 12; i++ { // le hall : de part et d'autre de la porte, de plus en plus loin
		dx := 330 + float64(i/2)*300
		if i%2 == 1 {
			dx = -dx
		}
		pools["entree"] = append(pools["entree"], musDecoSpot{sim.MusDoorX() + dx, h.Y + h.H - 70, "entree"})
	}
	musSpots = map[string]musDecoSpot{}
	for _, e := range sim.FeveEvents {
		for _, fam := range e.Fams {
			k := fam.Place
			if len(pools[k]) == 0 {
				k = "vitrine"
			}
			musSpots[fam.ID] = pools[k][0]
			pools[k] = pools[k][1:]
		}
	}
	return musSpots
}

// musFeveDeco : (26/12) la décoration d'une famille complète, à sa place ; « ×n » si refaite.
func (g *game) musFeveDeco(dst *ebiten.Image, fam *sim.FeveFam, n int, sp musDecoSpot) {
	x, y := sp.x, sp.y
	var bx, by float64
	switch sp.kind {
	case "mur":
		musDecoArt(dst, fam.ID, x, y+66, 0.9)
		bx, by = x+64, y+6
	case "entree":
		ellipse(dst, x, y, 56, 14, rgba(0x000000, 0.2))
		musDecoArt(dst, fam.ID, x, y-64, 1.1)
		bx, by = x+56, y-130
	default:
		ellipse(dst, x+4, y, 40, 10, rgba(0x000000, 0.2))
		rect(dst, x-24, y-70, 48, 70, rgb(0xe8e0d0)) // la colonne de marbre
		rect(dst, x-24, y-70, 10, 70, rgba(0xffffff, 0.4))
		rect(dst, x-32, y-80, 64, 12, rgb(0xd8cfbf))
		rect(dst, x-30, y-6, 60, 8, rgb(0xd8cfbf))
		dy := 118.0
		if fam.ID == "mar_pi" { // (la tarte est plate : posée sur la colonne)
			dy = 100
		}
		musDecoArt(dst, fam.ID, x, y-dy, 0.75)
		bx, by = x+40, y-150
	}
	if n > 1 {
		circle(dst, bx, by, 18, rgb(0xd4a017))
		say(dst, "×"+itoa(n), bx, by, 18, true, 0, rgb(0xffffff))
	}
}

// musDecoArt : le dessin de la décoration d'une famille, centré en (x, y), haut d'environ 100 × sc.
func musDecoArt(dst *ebiten.Image, famID string, x, y, sc float64) {
	P := func(dx, dy float64) (float64, float64) { return x + dx*sc, y + dy*sc }
	C := func(dx, dy, r float64, c uint32) { px, py := P(dx, dy); circle(dst, px, py, r*sc, rgb(c)) }
	E := func(dx, dy, rx, ry float64, c uint32) {
		px, py := P(dx, dy)
		ellipse(dst, px, py, rx*sc, ry*sc, rgb(c))
	}
	R := func(dx, dy, w, h float64, c uint32) { px, py := P(dx, dy); rect(dst, px, py, w*sc, h*sc, rgb(c)) }
	RR := func(dx, dy, w, h, r float64, c uint32) {
		px, py := P(dx, dy)
		roundRect(dst, px, py, w*sc, h*sc, r*sc, rgb(c))
	}
	L := func(x1, y1, x2, y2, w float64, c uint32) {
		a, b := P(x1, y1)
		cc, d := P(x2, y2)
		line(dst, a, b, cc, d, w*sc, rgb(c))
	}
	G := func(c uint32, pts ...float64) {
		var vs []V
		for i := 0; i+1 < len(pts); i += 2 {
			px, py := P(pts[i], pts[i+1])
			vs = append(vs, V{X: px, Y: py})
		}
		polygon(dst, vs, rgb(c))
	}
	heart := func(dx, dy, sz float64, c uint32) {
		C(dx-sz*0.5, dy-sz*0.2, sz*0.55, c)
		C(dx+sz*0.5, dy-sz*0.2, sz*0.55, c)
		G(c, dx-sz*1.02, dy, dx+sz*1.02, dy, dx, dy+sz*1.1)
	}
	frame := func(w, h float64) { // un cadre doré
		RR(-w/2-8, -h/2-8, w+16, h+16, 4, 0xb8860b)
		R(-w/2, -h/2, w, h, 0xfff8ea)
	}
	gold, red := uint32(0xe0b020), uint32(0xd9342b)
	switch famID {
	case "rois_cour": // la couronne sur son coussin
		E(0, 28, 46, 16, 0x9a1a2a)
		E(0, 22, 44, 14, 0xc8243a)
		C(-44, 26, 5, gold)
		C(44, 26, 5, gold)
		G(gold, -30, 18, -30, -14, -15, 2, 0, -24, 15, 2, 30, -14, 30, 18)
		R(-30, 10, 60, 10, 0xc89a10)
		C(0, -2, 5, red)
		C(-16, 8, 3.5, 0x2b6cd6)
		C(16, 8, 3.5, 0x2b6cd6)
	case "rois_ferme": // le tableau de la ferme
		frame(130, 90)
		R(-65, -45, 130, 50, 0xbfe0f4)
		R(-65, 5, 130, 40, 0x7ac05a)
		C(40, -28, 9, 0xf6d860)
		R(-50, -16, 36, 30, 0xb8352c)
		G(0x8a2a22, -54, -16, -32, -34, -10, -16)
		R(-36, 0, 10, 14, 0x5a3a2a)
		E(22, 18, 16, 9, 0xffffff)
		E(16, 15, 5, 4, 0x2a2a2a)
		C(38, 12, 6, 0xffffff)
		R(10, 24, 3, 9, 0xffffff)
		R(30, 24, 3, 9, 0xffffff)
	case "rois_douceurs": // la galette sur son présentoir
		R(-4, 10, 8, 30, 0xd8e4ec)
		E(0, 40, 22, 6, 0xd8e4ec)
		E(0, 10, 46, 9, 0xe8f0f6)
		E(0, 2, 40, 14, 0xb8802a)
		E(0, -2, 38, 12, 0xe8b050)
		for i := -2; i <= 2; i++ {
			L(float64(i)*14-6, -10, float64(i)*14+6, 6, 1.5, 0xa8701a)
		}
		G(0xf2c14e, -18, -8, -18, -30, -9, -20, 0, -34, 9, -20, 18, -30, 18, -8)
	case "rois_hiver": // le bonhomme de neige de l'entrée
		C(0, 26, 30, 0xffffff)
		C(0, -18, 22, 0xffffff)
		R(-24, -4, 48, 9, red)
		R(8, -4, 9, 26, red)
		R(-16, -46, 32, 8, 0x2a2a2a)
		R(-11, -64, 22, 20, 0x2a2a2a)
		G(0xf08a20, 0, -18, 16, -16, 0, -13)
		C(-7, -24, 2.5, 0x2a2a2a)
		C(7, -24, 2.5, 0x2a2a2a)
		for i := 0; i < 3; i++ {
			C(0, 14+float64(i)*12, 2.5, 0x2a2a2a)
		}
		L(26, 20, 52, -30, 3, 0x8a5a33)
	case "fev_crepes": // la poêle à crêpes accrochée au mur
		C(0, -44, 4, 0x8a8a8a)
		L(0, -44, 0, -30, 2, 0x8a8a8a)
		RR(-5, -34, 10, 34, 4, 0x6a4a2a)
		C(0, 30, 34, 0x2a2a2a)
		C(0, 30, 28, 0x4a4a4a)
		E(0, 30, 22, 20, 0xf2c878)
		C(-8, 26, 3, 0xd8a050)
		C(7, 36, 3.5, 0xd8a050)
		heart(4, 26, 5, red)
	case "fev_carnaval": // le pirate de l'entrée
		R(-14, 30, 10, 28, 0x3a2a1a)
		R(4, 30, 10, 28, 0x3a2a1a)
		R(-18, 26, 36, 8, 0x6a4a2a)
		RR(-20, -10, 40, 40, 6, 0xffffff)
		for i := 0; i < 4; i++ {
			R(-20, -6+float64(i)*10, 40, 4, red)
		}
		L(20, 0, 44, 28, 4, 0xc8c8d0)
		C(-2, -26, 15, 0xf2c8a0)
		C(4, -28, 4, 0x2a2a2a)
		L(-14, -34, 12, -22, 1.5, 0x2a2a2a)
		E(-2, -14, 10, 5, 0x5a3010)
		G(0x2a2a2a, -26, -36, 22, -36, 14, -50, -18, -50)
		C(-2, -44, 3, 0xffffff)
		C(-24, -4, 6, 0x2a9a4a) // le perroquet sur l'épaule
		G(0xf6c832, -30, -4, -36, -2, -30, 0)
	case "fev_amoureux": // les deux cygnes amoureux (leurs cous dessinent un cœur)
		E(0, 34, 50, 7, 0x8ac8e8)
		E(-22, 22, 22, 12, 0xffffff)
		E(22, 22, 22, 12, 0xffffff)
		var pl, pr []float64
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10 * math.Pi
			pl = append(pl, -4-14*math.Sin(t), 12-34*t/math.Pi)
			pr = append(pr, 4+14*math.Sin(t), 12-34*t/math.Pi)
		}
		for i := 0; i+3 < len(pl); i += 2 {
			L(pl[i], pl[i+1], pl[i+2], pl[i+3], 6, 0xffffff)
			L(pr[i], pr[i+1], pr[i+2], pr[i+3], 6, 0xffffff)
		}
		C(-4, -22, 6, 0xffffff)
		C(4, -22, 6, 0xffffff)
		G(0xf08a20, -2, -22, -1, -18, -6, -19)
		G(0xf08a20, 2, -22, 1, -18, 6, -19)
		heart(0, -42, 7, red)
	case "fev_motsdoux": // le vase de roses
		for _, a := range []float64{-0.5, -0.2, 0.15, 0.45} {
			L(0, 10, math.Sin(a)*40, -20-math.Cos(a)*10, 2.5, 0x3a8a3a)
		}
		for i, a := range []float64{-0.5, -0.2, 0.15, 0.45} {
			px, py := math.Sin(a)*40, -22-math.Cos(a)*10
			C(px, py, 9, []uint32{0xc8243a, 0xe03a50, 0xb81a30, 0xe85a6a}[i])
			C(px-2, py-2, 4, 0x8a1020)
		}
		G(0x5a8ac8, -16, 6, 16, 6, 20, 30, 12, 44, -12, 44, -20, 30)
		E(0, 6, 16, 4, 0x3a6aa8)
		heart(0, 28, 5, 0xffffff)
	case "mar_jardin": // la brouette fleurie
		G(0x5a9a3a, -46, -6, 30, -6, 20, 24, -34, 24)
		L(30, -2, 54, -14, 4, 0x8a5a33)
		L(-34, 24, -40, 44, 4, 0x8a5a33)
		C(16, 32, 13, 0x3a3a3a)
		C(16, 32, 5, 0xa8a8a8)
		for i, c := range []uint32{0xe0305a, 0xf6c832, 0xf07aa8, 0x8e7dbe, 0xe85a2a, 0xffffff} {
			fx := -36 + float64(i)*12
			L(fx, -6, fx+2, -22-float64(i%2)*8, 2, 0x3a8a3a)
			C(fx+2, -24-float64(i%2)*8, 7, c)
		}
	case "mar_bebes": // le nid et ses oisillons
		E(0, 20, 44, 18, 0x8a5a2a)
		for i := 0; i < 9; i++ {
			L(-40+float64(i)*10, 10, -30+float64(i)*10, 30, 2, 0x6a4020)
		}
		E(0, 12, 36, 10, 0x5a3a1a)
		for _, dx := range []float64{-18, 0, 18} {
			C(dx, 0, 11, 0xf6d840)
			G(0xf08a20, dx-4, 0, dx+4, 0, dx, 10)
			G(0xf08a20, dx-4, 2, dx+4, 2, dx, -6)
			C(dx-4, -4, 1.8, 0x2a2a2a)
			C(dx+4, -4, 1.8, 0x2a2a2a)
		}
	case "mar_patrick": // le chaudron d'or sous l'arc-en-ciel (un tableau)
		frame(130, 90)
		R(-65, -45, 130, 90, 0xd8f0ff)
		R(-65, 25, 130, 20, 0x7ac05a)
		for i, c := range []uint32{0xe8403a, 0xf6a020, 0xf6e040, 0x5ab84a, 0x3a8ae0, 0x8e5abe} {
			rr := 52 - float64(i)*5
			var pts []float64
			for j := 0; j <= 16; j++ {
				a := math.Pi * float64(j) / 16
				pts = append(pts, -10+math.Cos(a)*rr, 30-math.Sin(a)*rr)
			}
			for j := 0; j+3 < len(pts); j += 2 {
				L(pts[j], pts[j+1], pts[j+2], pts[j+3], 5, c)
			}
		}
		E(40, 26, 16, 12, 0x2a2a2a)
		C(34, 16, 5, gold)
		C(42, 14, 5, gold)
		C(48, 17, 4, gold)
	case "mar_giboulees": // les bottes et le parapluie
		R(-34, -4, 18, 40, 0xf6c832)
		RR(-38, 28, 28, 14, 4, 0xf6c832)
		R(-8, 0, 18, 36, 0xf6c832)
		RR(-12, 28, 28, 14, 4, 0xf6c832)
		L(30, -40, 30, 40, 3, 0x5a3a2a)
		G(0x2b6cd6, 16, -40, 44, -40, 36, 20, 24, 20)
		G(0x5a8ae0, 24, -40, 36, -40, 32, 16, 28, 16)
		C(26, 42, 4, 0x5a3a2a)
	case "avr_chocolats": // la grande poule en chocolat, dans son nid
		E(0, 26, 44, 12, 0xd8b070)
		for i := 0; i < 9; i++ {
			L(-40+float64(i)*10, 20, -32+float64(i)*10, 34, 2, 0xb8904a)
		}
		E(6, 4, 30, 24, 0x7a4a24)
		C(-20, -20, 15, 0x7a4a24)
		G(0x7a4a24, 30, -4, 46, -22, 40, 10)
		G(0xd9342b, -26, -32, -20, -44, -14, -32)
		G(0xf0a020, -34, -20, -44, -17, -34, -14)
		C(-22, -22, 2.2, 0x2a1a0a)
		E(10, 0, 14, 10, 0x9a6a3a)
		E(-24, -28, 4, 3, 0xb88a5a)
		R(-24, 14, 60, 5, 0xd9342b) // le ruban
		C(36, 16, 6, 0xd9342b)
		for _, p := range [][3]float64{{-34, 22, 0xf07aa8}, {40, 24, 0x5aa0e0}} {
			E(p[0], p[1], 7, 9, uint32(p[2]))
		}
	case "avr_oeufs": // le grand œuf décoré, sur son coquetier
		G(0xc8a050, -20, 44, 20, 44, 12, 30, -12, 30)
		E(0, -6, 30, 40, 0xf6e6c8)
		bands := []uint32{0xe8403a, 0xf6a020, 0x5ab84a, 0x3a8ae0, 0x8e5abe}
		for i, c := range bands { // (ligne à ligne : les bandes suivent la forme de l'œuf)
			for yy := -30 + float64(i)*12; yy < -24+float64(i)*12; yy++ {
				w := 30 * math.Sqrt(math.Max(0, 1-math.Pow((yy+6)/40, 2)))
				L(-w, yy, w, yy, 1.2, c)
			}
		}
		for _, p := range [][2]float64{{-14, -36}, {12, -24}, {-10, 0}, {14, 12}, {-4, 24}} {
			C(p[0], p[1]+4, 2.5, 0xffffff)
		}
		E(-12, -26, 5, 9, 0xffffff)
	case "avr_poissons": // le poisson d'avril, en papier, scotché au mur
		G(0xfaf6ee, -46, 0, -10, -26, 20, -6, 48, -26, 44, 0, 48, 26, 20, 6, -10, 26)
		for _, c := range [][3]float64{{-24, 0, 0xe8403a}, {-6, 4, 0xf6a020}, {12, -2, 0x3a8ae0}} {
			C(c[0], c[1], 5, uint32(c[2]))
		}
		L(-46, 0, -10, -26, 1.5, 0xc8b8a0)
		L(-46, 0, -10, 26, 1.5, 0xc8b8a0)
		C(-32, -6, 3.5, 0x2a2a2a)
		G(0xe8e0c8, -18, -34, -2, -30, -4, -22, -20, -26) // les bouts de scotch
		G(0xe8e0c8, 34, -32, 50, -28, 48, -20, 32, -24)
	case "dec_noel": // le petit sapin décoré, son étoile, ses cadeaux
		R(-6, 30, 12, 14, 0x7a4a24)
		G(0x2a8a4a, -44, 34, 44, 34, 0, -6)
		G(0x2a8a4a, -34, 10, 34, 10, 0, -28)
		G(0x2a8a4a, -24, -14, 24, -14, 0, -46)
		for i, p := range [][2]float64{{-26, 28}, {20, 26}, {-8, 6}, {12, 2}, {-4, -20}, {6, -30}, {-30, 30}, {32, 30}} {
			C(p[0], p[1], 4, []uint32{0xd9342b, 0xf6c832, 0x3a8ae0}[i%3])
		}
		L(-32, 22, 30, 12, 1.6, 0xf6c832) // la guirlande
		L(-20, -2, 20, -8, 1.6, 0xf6c832)
		G(0xf6c832, 0, -60, 4, -50, 12, -50, 6, -44, 8, -36, 0, -41, -8, -36, -6, -44, -12, -50, -4, -50)
		R(-40, 36, 18, 14, 0xd9342b)
		R(-32, 36, 2, 14, 0xf6c832)
		R(24, 38, 16, 12, 0x3a8ae0)
		R(31, 38, 2, 12, 0xfafafa)
	case "dec_nicolas": // l'âne de saint Nicolas et ses paniers
		E(4, 14, 34, 20, 0x8a8a92)
		E(-34, -12, 13, 17, 0x9a9aa2)
		E(-40, 0, 9, 7, 0xc8c8d0)
		E(-30, -36, 4, 14, 0x8a8a92)
		E(-40, -36, 4, 14, 0x8a8a92)
		C(-32, -14, 2.5, 0x2a2a2a)
		for _, xx := range []float64{-20, -8, 14, 26} {
			R(xx, 28, 6, 22, 0x7a7a82)
		}
		L(38, 6, 46, 20, 3, 0x7a7a82)           // la queue
		R(-6, -4, 30, 6, 0xd9342b)              // le tapis de selle
		for _, xx := range []float64{-14, 22} { // les paniers de mandarines et de pain d'épice
			RR(xx-10, 4, 20, 18, 4, 0xb8864a)
			C(xx-4, 3, 4, 0xf68a20)
			C(xx+4, 3, 4, 0xb8703a)
		}
	case "dec_hanoukka": // le grand chandelier, ses neuf flammes
		R(-24, 40, 48, 8, 0xb8860b)
		R(-4, 0, 8, 40, 0xd8a82a)
		for i := 1; i <= 4; i++ {
			rr := 11 * float64(i)
			for k := 0; k < 12; k++ {
				a0, a1 := float64(k)*math.Pi/12, float64(k+1)*math.Pi/12
				L(rr*math.Cos(a0), rr*math.Sin(a0), rr*math.Cos(a1), rr*math.Sin(a1), 3, 0xd8a82a)
			}
		}
		for i := -4; i <= 4; i++ {
			xx := float64(i) * 11
			top := -12.0
			if i == 0 {
				top = -26
			}
			R(xx-3, top, 6, 12, 0xf6f6ff)
			G(0xf6a020, xx-4, top, xx+4, top, xx, top-12)
			G(0xfff0a0, xx-2, top, xx+2, top, xx, top-6)
		}
	case "dec_reveillon": // la grande horloge qui marque minuit
		C(0, 0, 46, 0x4a3a6a)
		C(0, 0, 40, 0xfffaf0)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			C(33*math.Sin(a), -33*math.Cos(a), 3, 0x2a2a2a)
		}
		L(0, 0, 0, -30, 4, 0x2a2a2a)
		L(0, 0, 2, -22, 6, 0x2a2a2a)
		C(0, 0, 4, 0xd8a82a)
		for i, p := range [][2]float64{{-52, -40}, {50, -36}, {-56, 30}, {54, 34}} { // des confettis
			R(p[0], p[1], 5, 5, []uint32{0xd9342b, 0xf6c832, 0x3a8ae0, 0x3aa84a}[i])
		}
	case "nov_thanks": // la corne d'abondance pleine de fruits
		G(0xb8804a, 40, -24, 46, 22, 0, 18, -32, 30, -54, 10, -24, 0)
		for i := 0; i < 5; i++ {
			L(36-float64(i)*14, -20+float64(i)*6, 40-float64(i)*14, 18+float64(i)*2, 2, 0x8a5a2a)
		}
		C(36, -12, 14, 0xd9342b)
		C(50, 6, 12, 0xf6a020)
		C(24, -28, 10, 0xe8c030)
		for _, p := range [][2]float64{{54, -22}, {60, -14}, {48, -30}, {58, -30}} {
			C(p[0], p[1], 6, 0x7a3a9a)
		}
		E(20, -34, 7, 12, 0x3aa84a)
	case "nov_diwali": // le grand rangoli, ses petites lampes
		E(0, 20, 60, 22, 0xe8dcc8)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			c := []uint32{0xe83a8a, 0xf6a020, 0x3a8ae0}[i%3]
			E(math.Cos(a)*36, 20+math.Sin(a)*13, 12, 6, c)
		}
		E(0, 20, 26, 10, 0x3aa84a)
		E(0, 20, 16, 6, 0xf6e060)
		E(0, 20, 6, 2.5, 0xe8403a)
		for _, a := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
			px, py := math.Cos(a)*58, 20+math.Sin(a)*21
			G(0xc8602a, px-7, py, px+7, py, px+4, py+5, px-4, py+5)
			G(0xf6a020, px-2, py, px+2, py, px, py-9)
		}
	case "nov_toussaint": // le grand pot de chrysanthèmes
		G(0xa8643a, -30, 10, 30, 10, 22, 50, -22, 50)
		R(-32, 6, 64, 8, 0x8a4a1a)
		for _, f := range [][3]float64{{-22, -10, 0xd8a8e0}, {0, -22, 0xf6f0f0}, {22, -10, 0xf6c832}, {-10, 2, 0xf6f0f0}, {12, 2, 0xd8a8e0}} {
			for i := 0; i < 14; i++ {
				a := float64(i) * math.Pi / 7
				E(f[0]+math.Cos(a)*11, f[1]+math.Sin(a)*10, 5, 4, uint32(f[2]))
			}
			C(f[0], f[1], 5, shade32(uint32(f[2]), 0.85))
		}
	case "nov_anniv": // la grappe de ballons
		for _, b := range [][3]float64{{-40, -10, 0xe8403a}, {-14, -26, 0x3a8ae0}, {14, -20, 0xf6c832}, {40, -8, 0x3aa84a}, {0, 4, 0xe83a8a}, {-26, 14, 0x8a3ab8}, {28, 16, 0xf6a020}} {
			L(b[0], b[1]+18, 0, 50, 1, 0x8a8a8a)
		}
		for _, b := range [][3]float64{{-40, -10, 0xe8403a}, {-14, -26, 0x3a8ae0}, {14, -20, 0xf6c832}, {40, -8, 0x3aa84a}, {0, 4, 0xe83a8a}, {-26, 14, 0x8a3ab8}, {28, 16, 0xf6a020}} {
			E(b[0], b[1], 13, 16, uint32(b[2]))
			G(uint32(b[2]), b[0]-3, b[1]+15, b[0]+3, b[1]+15, b[0], b[1]+19)
			E(b[0]-5, b[1]-7, 3, 5, 0xffffff)
		}
		G(0xd9342b, -6, 48, 6, 48, 0, 54) // le nœud
	case "oct_citrouille": // la grosse citrouille éclairée
		E(0, 30, 44, 8, 0xe8a030) // (sa lueur sur le socle)
		R(-4, -44, 8, 14, 0x5a7a2a)
		L(2, -40, 14, -48, 2, 0x5a7a2a)
		E(-22, 0, 22, 30, 0xd8701a)
		E(22, 0, 22, 30, 0xd8701a)
		E(0, 0, 24, 32, 0xf08a20)
		for _, xx := range []float64{-12, 12} {
			L(xx, -28, xx, 28, 1.2, 0xc8601a)
		}
		G(0xf6d030, -24, -4, -8, -4, -16, -18)
		G(0xf6d030, 8, -4, 24, -4, 16, -18)
		G(0xf6d030, -4, 2, 4, 2, 0, -6)
		G(0xf6d030, -26, 8, -14, 14, -8, 8, 0, 16, 8, 8, 14, 14, 26, 8, 18, 24, -18, 24)
	case "oct_monstres": // le grand fantôme (son contour gris)
		G(0xc8c4bc, -36, -12, 36, -12, 40, 49, 26, 39, 14, 51, 0, 39, -14, 51, -26, 39, -40, 49)
		C(0, -14, 37, 0xc8c4bc)
		L(-34, 0, -50, -14, 10, 0xc8c4bc)
		L(34, 0, 50, -14, 10, 0xc8c4bc)
		G(0xfaf8f4, -34, -10, 34, -10, 38, 46, 26, 36, 14, 48, 0, 36, -14, 48, -26, 36, -38, 46)
		C(0, -14, 34, 0xfaf8f4)
		E(-12, -16, 6, 9, 0x2a2a2a)
		E(12, -16, 6, 9, 0x2a2a2a)
		E(0, 8, 7, 9, 0x2a2a2a)
		L(-34, 0, -50, -14, 6, 0xfaf8f4)
		L(34, 0, 50, -14, 6, 0xfaf8f4)
		E(-18, -30, 6, 4, 0xffffff)
	case "oct_science": // le microscope
		RR(-36, 40, 72, 10, 4, 0x3a3a4a)
		L(16, 40, 16, -4, 9, 0x5a5a6a)
		L(16, -4, 6, -22, 9, 0x5a5a6a)
		L(-16, -46, 4, 12, 12, 0x3a3a4a)
		R(-28, 10, 44, 5, 0x5a5a6a)
		R(-16, 7, 20, 3, 0x8ad0f0)
		R(-22, -54, 14, 8, 0x2a2a2a)
		C(24, 10, 6, 0x8a8a98)
		C(-12, 34, 5, 0xf6d030) // (la lampe)
	case "oct_biere": // les fanions bleus et blancs
		L(-70, -30, 0, -14, 2, 0x5a4a3a)
		L(0, -14, 70, -30, 2, 0x5a4a3a)
		for i := 0; i < 9; i++ {
			t := float64(i) / 8
			xx := -64 + 128*t
			yy := -30 + 16*(1-math.Abs(2*t-1)) + 1
			c := uint32(0x3a8ae0)
			if i%2 == 1 {
				c = 0xfaf8f4
			}
			if i%2 == 1 { // (le contour des fanions blancs)
				G(0xb8b4ac, xx-8.5, yy-0.5, xx+8.5, yy-0.5, xx, yy+22)
			}
			G(c, xx-7, yy, xx+7, yy, xx, yy+20)
			if i%2 == 1 {
				L(xx-5, yy+2, xx, yy+16, 0.8, 0x8ab8e8)
			}
		}
		for _, p := range [][2]float64{{-30, 10}, {30, 10}} { // deux bretzels pendus dessous
			C(p[0], p[1], 7, 0xb8702a)
			C(p[0], p[1], 4, 0xfaf0dc)
		}
	case "sept_rentree": // le pupitre d'écolier
		R(-40, -10, 80, 8, 0x9a6a3a) // le plateau, un peu penché
		G(0xb8804a, -40, -10, 40, -10, 38, -20, -38, -20)
		R(-14, -18, 28, 3, 0x6a4a1a) // la rainure des crayons
		C(28, -16, 3, 0x3a3a5a)      // l'encrier
		L(-34, -2, -36, 44, 4, 0x3a3a3a)
		L(34, -2, 36, 44, 4, 0x3a3a3a)
		L(-36, 30, 36, 30, 2.5, 0x3a3a3a)
		R(-30, -2, 60, 14, 0x8a5a2a)                    // le casier
		G(0x5a8ad8, -18, -26, 6, -26, 8, -20, -16, -20) // un cahier
	case "sept_vendanges": // le tonneau
		G(0x9a6a3a, -30, -38, 30, -38, 38, 0, 30, 38, -30, 38, -38, 0)
		for i := -3; i <= 3; i++ {
			L(float64(i)*9, -38, float64(i)*10.5, 38, 1.2, 0x7a4a1a)
		}
		for _, yy := range []float64{-26, 26} {
			R(-35, yy-3, 70, 6, 0x5a5a5a)
		}
		E(0, -38, 30, 6, 0xb8804a)
		R(-4, 10, 8, 6, 0x5a3a1a) // le robinet
		for _, p := range [][2]float64{{-8, -48}, {0, -50}, {8, -48}, {-4, -54}, {4, -54}} {
			C(p[0], p[1], 5, 0x7a3a9a)
		}
	case "sept_foret": // le panier de champignons
		px, py := P(0, -6) // l'anse (derrière : le panier en cache le bas)
		ring(dst, px, py-2*sc, 34*sc, 3*sc, rgb(0x8a5a2a))
		E(-18, -10, 14, 9, 0x8a5a2a) // (les champignons, avant le bord du panier)
		E(14, -12, 12, 8, 0xd9342b)
		E(0, -8, 10, 6, 0xf6b030)
		G(0xa8743a, -40, -6, 40, -6, 30, 30, -30, 30)
		for i := 0; i < 4; i++ {
			yy := -2 + float64(i)*8
			L(-38+float64(i)*2.5, yy, 38-float64(i)*2.5, yy, 1.2, 0x7a4a1a)
		}
		C(10, -15, 2, 0xfffaf0) // (les pois de l'amanite)
		C(18, -13, 2, 0xfffaf0)
	case "sept_brocante": // la vieille horloge
		RR(-22, -56, 44, 112, 8, 0x6a3a1a)
		C(0, -30, 18, 0xb8860b)
		C(0, -30, 15, 0xfff8e8)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			C(math.Cos(a)*12, -30+math.Sin(a)*12, 1, 0x5a5a5a)
		}
		L(0, -30, 0, -40, 2, 0x2a2a2a)
		L(0, -30, 8, -27, 2, 0x2a2a2a)
		R(-12, -4, 24, 50, 0x4a2a10)
		L(0, -4, 6, 30, 1.5, 0xb8860b) // le balancier
		C(6, 32, 6, 0xd8a82a)
	case "aout_camping": // la petite tente
		G(0x2a7a3a, -50, 40, 0, -36, 50, 40)
		G(0x3aa84a, -46, 40, 0, -32, 46, 40)
		G(0x1a5a2a, -16, 40, 0, 6, 16, 40)
		L(0, -32, 0, -44, 2.5, 0x5a3a1a)
		G(0xf6c832, 0, -44, 14, -40, 0, -36) // le fanion
		L(-46, 40, -58, 46, 1.5, 0x8a8a8a)
		L(46, 40, 58, 46, 1.5, 0x8a8a8a)
	case "aout_etoiles": // le télescope sur son trépied
		L(0, 0, -24, 46, 3, 0x5a5a5a)
		L(0, 0, 24, 46, 3, 0x5a5a5a)
		L(0, 0, 0, 46, 3, 0x5a5a5a)
		L(-34, 12, 32, -30, 14, 0x2b4ca8)
		L(26, -26, 40, -35, 18, 0x1a3a88)
		L(-34, 12, -42, 17, 7, 0x3a3a3a)
		C(0, 0, 4, 0x3a3a3a)
		for _, p := range [][2]float64{{-40, -36}, {-20, -48}, {44, -56}} {
			C(p[0], p[1], 2.5, 0xf6d030)
		}
	case "aout_voyage": // la pile de valises
		for i, v := range [][3]float64{{0, 30, 0xc8603a}, {-4, 6, 0x3a8ae0}, {4, -14, 0x5ab84a}} {
			w := 52 - float64(i)*10
			RR(v[0]-w, v[1]-10, 2*w, 22, 4, uint32(v[2]))
			R(v[0]-w+10, v[1]-10, 4, 22, shade32(uint32(v[2]), 0.7))
			R(v[0]+w-14, v[1]-10, 4, 22, shade32(uint32(v[2]), 0.7))
		}
		px, py := P(4, -28)
		ring(dst, px, py, 8*sc, 3*sc, rgb(0x5a3a1a))
		R(16, 26, 12, 8, 0xf6efe0) // une étiquette
	case "aout_mer": // le tableau du phare
		frame(130, 90)
		R(-65, -45, 130, 90, 0xb8e0f6)
		R(-65, 15, 130, 30, 0x3a8ae0)
		G(0x8a8a7a, 10, 20, 50, 20, 44, 6, 16, 6)
		G(0xffffff, 22, 8, 38, 8, 35, -30, 25, -30)
		for i := 0; i < 2; i++ {
			yy := 0 - float64(i)*14
			G(0xd9342b, 23, yy, 37, yy, 36.2, yy-6, 23.8, yy-6)
		}
		R(24, -38, 12, 8, 0x3a3a3a)
		R(26, -37, 8, 6, 0xfff0a0)
		G(0xd9342b, 22, -38, 38, -38, 30, -46)
		G(0xfff6c0, 34, -36, 62, -44, 62, -26)
		G(0xffffff, -40, 14, -40, -14, -24, 14) // un voilier
		G(0x8a5a33, -48, 14, -20, 14, -24, 20, -44, 20)
	case "juil_france": // le drapeau français sur son mât
		R(-4, -56, 4, 100, 0xa8a8a8)
		C(-2, -58, 4, 0xd8a82a)
		R(0, -52, 22, 44, 0x2b4ca8)
		R(22, -52, 22, 44, 0xffffff)
		R(44, -52, 22, 44, 0xd9342b)
		L(0, -52, 66, -52, 1, 0xd8d8d8)
		L(0, -8, 66, -8, 1, 0xd8d8d8)
		E(-2, 44, 16, 5, 0x8a8a8a)
	case "juil_usa": // la petite statue de la Liberté
		R(-16, 20, 32, 24, 0x9a9a8a) // le socle
		R(-20, 40, 40, 6, 0x8a8a7a)
		G(0x5aa890, -12, 20, 12, 20, 8, -14, -8, -14) // la robe
		L(-4, 18, 2, -10, 1.5, 0x4a9880)
		C(0, -22, 8, 0x5aa890)
		for i := 0; i < 7; i++ { // la couronne
			a := math.Pi + float64(i)*math.Pi/6
			L(math.Cos(a)*8, -24+math.Sin(a)*8, math.Cos(a)*15, -24+math.Sin(a)*15, 2, 0x5aa890)
		}
		L(8, -14, 14, -46, 4, 0x5aa890) // le bras et la torche
		RR(10, -52, 8, 6, 2, 0x5aa890)
		G(0xf6a020, 10, -52, 18, -52, 14, -64)
		G(0xf6d030, 12, -52, 16, -52, 14, -59)
		RR(-16, -6, 8, 12, 2, 0x4a9880) // la tablette
	case "juil_tour": // le vélo accroché au mur
		px, py := P(0, 0)
		_ = px
		_ = py
		for _, wx := range []float64{-30, 30} {
			wpx, wpy := P(wx, 16)
			ring(dst, wpx, wpy, 22*sc, 3.5*sc, rgb(0x2a2a2a))
			ring(dst, wpx, wpy, 6*sc, 1.2*sc, rgb(0xa8a8a8))
		}
		L(-30, 16, -4, 16, 3.5, 0xf6d030)
		L(-4, 16, 20, -14, 3.5, 0xf6d030)
		L(-30, 16, -12, -14, 3.5, 0xf6d030)
		L(-12, -14, 20, -14, 3.5, 0xf6d030)
		L(20, -14, 30, 16, 3.5, 0xf6d030)
		L(-12, -14, -16, -24, 3, 0xf6d030)
		RR(-26, -28, 20, 6, 3, 0x2a2a2a)
		L(20, -14, 24, -28, 3, 0xf6d030)
		L(24, -28, 36, -24, 3, 0x2a2a2a)
		R(-6, -46, 12, 6, 0x8a8a8a) // le crochet
		L(0, -40, 0, -14, 2, 0x8a8a8a)
	case "juil_plage": // le parasol et sa serviette
		G(0x3a8ae0, -50, 40, 10, 22, 40, 34, -20, 52)
		for _, t := range [][2]float64{{0.2, 0.3}, {0.45, 0.55}, {0.7, 0.8}} { // les rayures, dans le sens de la serviette
			a, b := t[0], t[1]
			G(0xffffff, -50+60*a, 40-18*a, -50+60*b, 40-18*b, -20+60*b, 52-18*b, -20+60*a, 52-18*a)
		}
		L(6, -30, 10, 40, 3, 0xa8a8a8)
		G(0xa82418, -43, -16, -21, -40, 6, -49, 33, -40, 55, -16)
		G(0xd9342b, -40, -18, -20, -38, 6, -46, 32, -38, 52, -18)
		G(0xffffff, -18, -36, -10, -20, 22, -20, 6, -43)
		L(-40, -18, 52, -18, 1.5, 0xa82418)
		C(6, -48, 3, 0xd9342b)
		G(0xe8703a, 36, 30, 40, 22, 44, 30, 52, 30, 46, 35, 48, 43, 40, 38, 32, 43, 34, 35, 28, 30) // une étoile de mer
	case "juin_papas": // le grand mug « Super papa »
		hx, hy := P(22, 2) // l'anse (derrière le mug)
		ring(dst, hx, hy, 13*sc, 5*sc, rgb(0xb8b0a8))
		RR(-28, -30, 50, 64, 8, 0xc8c0b8)
		RR(-26, -28, 46, 60, 7, 0xffffff)
		E(-3, -28, 22, 5, 0x7a4a24)
		heart(-3, -4, 12, red)
		R(-18, 14, 30, 4, 0x2b6cd6)
		R(-14, 22, 22, 3, 0x2b6cd6)
		C(-8, -42, 4, 0xe8e8e8)
		C(2, -48, 5, 0xf0f0f0)
	case "juin_musique": // la guitare sur son support
		L(-16, 44, 0, 14, 3, 0x3a3a3a)
		L(16, 44, 0, 14, 3, 0x3a3a3a)
		L(0, 14, 0, -2, 3, 0x3a3a3a)
		C(0, 18, 22, 0xd88a3a)
		C(0, -8, 16, 0xd88a3a)
		C(0, 6, 7, 0x3a2418)
		R(-3, -52, 6, 46, 0x5a3418)
		RR(-6, -64, 12, 14, 3, 0x3a2418)
		for _, dx := range []float64{-2, 0, 2} {
			L(dx, -50, dx, 32, 0.8, 0xf6efe0)
		}
		R(-10, 28, 20, 4, 0x8a4a1a)
	case "juin_stjean": // la guirlande de lampions
		var pts [][2]float64
		for i := 0; i <= 12; i++ {
			xx := -66 + float64(i)*11
			pts = append(pts, [2]float64{xx, -30 + 14*math.Sin(math.Pi*float64(i)/12)})
		}
		for i := 0; i+1 < len(pts); i++ {
			L(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 1.5, 0x5a5a5a)
		}
		for i, c := range []uint32{0xe8403a, 0xf6a020, 0xf6d030, 0x5ab84a, 0x3a8ae0} {
			p := pts[2+i*2]
			R(p[0]-4, p[1]+2, 8, 3, 0x3a3a3a)
			E(p[0], p[1]+16, 10, 12, c)
			E(p[0]-3, p[1]+12, 2, 5, 0xffffff)
			R(p[0]-4, p[1]+27, 8, 3, 0x3a3a3a)
		}
	case "juin_mariages": // la pièce montée
		E(0, 44, 46, 8, 0xe8e8f0)
		for i, w := range []float64{36, 28, 20, 13, 7} {
			yy := 34 - float64(i)*15
			for j := -w; j <= w; j += 7 {
				C(j, yy, 6, 0xc8904a)
				C(j-1, yy-1, 4.5, 0xe8b870)
			}
		}
		C(0, -44, 5, 0xfffaf0)
		heart(0, -52, 5, 0xf07aa8)
		for _, p := range [][2]float64{{-30, 30}, {28, 18}, {-14, -12}} {
			C(p[0], p[1], 2.5, 0xffffff)
		}
	case "mai_muguet": // le grand pot de muguet
		G(0xc8603a, -26, 6, 26, 6, 20, 44, -20, 44)
		R(-30, 0, 60, 10, 0xd8704a)
		for _, b := range [][2]float64{{-22, 0}, {-4, -10}, {14, -2}} {
			G(0x3a9a4a, b[0]-2, 2, b[0]-14, -26, b[0]-6, -50, b[0]+4, -20)
			L(b[0], 2, b[0]+4, -46, 2.5, 0x3a8a3a)
			L(b[0]+4, -46, b[0]+18, -50, 2.5, 0x3a8a3a)
			for i := 0; i < 5; i++ {
				yy := -40 + float64(i)*8
				C(b[0]+12, yy+4, 5, 0x98a890)
				C(b[0]+12, yy+4, 4, 0xffffff)
			}
		}
		R(-30, 14, 60, 6, 0xd9342b) // le ruban
	case "mai_mamans": // le cadre « Bonne fête maman »
		frame(130, 90)
		heart(0, -6, 26, 0xe8403a)
		heart(0, -6, 19, 0xf6a0b8)
		for _, p := range [][3]float64{{-48, -30, 0xf6c832}, {48, -30, 0x8e5abe}, {-48, 30, 0x3a8ae0}, {48, 30, 0xf07aa8}} {
			C(p[0], p[1], 7, uint32(p[2]))
			C(p[0], p[1], 2.5, 0xf6c832)
		}
	case "mai_abeilles": // la ruche sur son support
		R(-30, 30, 6, 16, 0x8a5a33)
		R(24, 30, 6, 16, 0x8a5a33)
		R(-36, 26, 72, 6, 0x9a6a3a)
		for i, w := range []float64{20, 30, 34, 32} {
			RR(-w, -30+float64(i)*14, 2*w, 15, 7, 0xe8b040)
			L(-w+4, -16+float64(i)*14, w-4, -16+float64(i)*14, 1.5, 0xb8862a)
		}
		E(0, -32, 14, 7, 0xe8b040)
		E(0, 16, 7, 8, 0x5a3a1a)
		for _, p := range [][2]float64{{-44, -30}, {42, -16}, {30, -44}} {
			E(p[0]-2, p[1]-5, 4, 5, 0xe8f4ff)
			E(p[0]+3, p[1]-5, 4, 5, 0xe8f4ff)
			E(p[0], p[1], 7, 5, 0xf6c832)
			R(p[0]-1, p[1]-5, 2.5, 10, 0x2a2a2a)
		}
	case "mai_piquenique": // la nappe à carreaux et son panier
		G(0xb8a8a0, -59, 24, 0, 0.5, 59, 24, 0, 47.5)
		G(0xffffff, -56, 24, 0, 2, 56, 24, 0, 46)
		for i := 0; i < 6; i++ {
			for j := 0; j < 6; j++ {
				if (i+j)%2 == 0 {
					cx, cy := -46+float64(i)*9.3+float64(j)*9.3, 24+float64(j)*3.7-float64(i)*3.7
					G(0xd9342b, cx-4.6, cy, cx, cy-1.85, cx+4.6, cy, cx, cy+1.85)
				}
			}
		}
		px, py := P(0, -4)
		ring(dst, px, py, 20*sc, 3*sc, rgb(0x9a6a3a))
		RR(-26, -4, 52, 30, 6, 0xc8904a)
		L(-24, 6, 24, 6, 1.5, 0x9a6a3a)
		L(-24, 15, 24, 15, 1.5, 0x9a6a3a)
		R(-26, -6, 52, 6, 0xd9342b)
		G(0x3a8a3a, 30, 30, 50, 30, 40, 44) // une part de pastèque
		G(0xe8404a, 32, 30, 48, 30, 40, 41)
	case "mar_pi": // la tarte pi (« pi » se dit comme « pie », la tarte, en anglais)
		E(0, 20, 52, 14, 0xe8f0f6) // l'assiette
		E(0, 10, 44, 20, 0xb8702a)
		E(0, 4, 42, 18, 0xd8903a)
		E(0, 2, 36, 14, 0x9a2a3a) // la confiture
		for i := 0; i < 10; i++ { // le bord tressé
			a := float64(i) * math.Pi / 5
			C(math.Cos(a)*40, 4+math.Sin(a)*16, 5, 0xe0a050)
		}
		RR(-20, -8, 40, 5, 2, 0xf6d8a0) // le symbole pi, en pâte
		R(-12, -4, 5, 16, 0xf6d8a0)
		R(6, -4, 5, 16, 0xf6d8a0)
		E(-26, -2, 6, 2, 0xffffff)
	default:
		C(0, 0, 30, gold)
	}
}
