package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La bibliothèque (27/12) : à gauche le bureau du directeur et le hall du guichet ; au centre la salle
// d'écriture (4 tables, 5 auteurs chacune) ; à droite les quatre étagères, une par genre, qui se
// remplissent des livres écrits.

const bibWood = 0x8a5a34

// bibPtsName : le niveau d'école d'un type de points (pour l'échange).
var bibPtsName = map[string]string{"ouvrier": "Primaire", "marketing": "Collège", "comptable": "Lycée", "formation": "Université"}

// bibDur : une durée en heures et minutes (« 4 h », « 7 min 30 », « 1 h 12 min »).
func bibDur(sec float64) string {
	s := int(math.Ceil(sec))
	h, m := s/3600, (s%3600)/60
	switch {
	case h > 0 && m == 0:
		return tr.F("{h} h", "h", itoa(h))
	case h > 0:
		return tr.F("{h} h {m}", "h", itoa(h), "m", itoa(m))
	case s%60 == 0 || m >= 10:
		return tr.F("{m} min", "m", itoa(max(1, m)))
	}
	sec2 := s % 60
	ss := itoa(sec2)
	if sec2 < 10 {
		ss = "0" + ss
	}
	return tr.F("{m} min {s}", "m", itoa(m), "s", ss)
}

// authorLook : un auteur ou une autrice (des pulls de couleurs douces).
func authorLook(n int) look {
	lk := lookFrom(2100 + n*37)
	lk.shirt = []uint32{0x7a5a9a, 0x5a8a7a, 0xc07a4a, 0x4a6a9a, 0x9a4a5a}[n%5]
	lk.woman = n%2 == 0
	lk.long = lk.woman && n%4 == 0
	return lk
}

func (g *game) biblioGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	gs := g.sim
	road(dst, tl, br, sim.RoadY)
	bx, by, bw, bh := sim.BibBldX, sim.BibBldY, sim.BibBldW, sim.BibBldH
	door := V{X: sim.BibDoorX(), Y: by + bh}
	rect(dst, door.X-90, door.Y, 180, sim.RoadY-16-door.Y, rgb(0xd6d2c8))
	slab(dst, bx, by, bw, bh, 8, 16, 0x9a6a44)
	d, h, rd, sh := sim.BibDir(), sim.BibHall(), sim.BibRead(), sim.BibShelfRoom()
	parquet := func(r sim.Rect, c uint32) {
		rect(dst, r.X, r.Y, r.W, r.H, rgb(c))
		for y := r.Y; y < r.Y+r.H; y += 36 {
			rect(dst, r.X, y, r.W, 2, rgba(0x6a4a2a, 0.25))
		}
	}
	parquet(d, 0xc9a477)
	rect(dst, h.X, h.Y, h.W, h.H, rgb(0xe8e0d0))
	for x := h.X; x < h.X+h.W; x += 80 { // (un carrelage en damier)
		for y := h.Y; y < h.Y+h.H; y += 80 {
			if int((x-h.X)/80+(y-h.Y)/80)%2 == 0 {
				rect(dst, x, y, math.Min(80, h.X+h.W-x), math.Min(80, h.Y+h.H-y), rgba(0xb8a888, 0.35))
			}
		}
	}
	parquet(rd, 0xb98a5a)
	roundRect(dst, rd.X+30, rd.Y+30, rd.W-60, rd.H-60, 30, rgba(0x2e6a4a, 0.55)) // (un grand tapis vert, la salle feutrée)
	parquet(sh, 0xc9a477)
	say(dst, "DIRECTION", d.C().X, d.Y+24, 20, true, 0, rgba(0x4a3a22, 0.75))
	say(dst, "ACCUEIL", h.C().X, h.Y+24, 20, true, 0, rgba(0x4a3a22, 0.75))
	say(dst, "SALLE D'ÉCRITURE", rd.C().X, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	say(dst, "RAYONNAGES", sh.C().X, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	// les murs, avec leurs portes
	wall := rgb(0x5a3a24)
	for _, x := range []float64{rd.X - sim.BibGap/2, sh.X - sim.BibGap/2} {
		mid := rd.C().Y
		rect(dst, x-14, by+40, 28, mid-90-by-40, wall)
		rect(dst, x-14, mid+90, 28, by+bh-40-mid-90, wall)
	}
	rect(dst, d.X, d.Y+d.H+4, d.W/2-70, 12, wall)
	rect(dst, d.X+d.W/2+70, d.Y+d.H+4, d.W/2-70, 12, wall)
	// les tables pas encore achetées : leur place, en pointillé
	for n := 1; n <= sim.BibTableN; n++ {
		if !gs.BibHasTable(n) {
			b := sim.BibDesk(n)
			strokeRect(dst, b.X, b.Y, b.W, b.H, 3, rgba(0xffffff, 0.35))
		}
	}
	for i := range sim.BibGenres {
		if !gs.BibHasShelf(i) {
			s := sim.BibShelf(i)
			strokeRect(dst, s.X, s.Y, s.W, s.H, 3, rgba(0x6a4a2a, 0.4))
		}
	}
	// la case du guichet : le menu
	if gs.HasLibrarian() {
		r := sim.BibMenuZone()
		in := gs.Cur == p && r.Has(gs.Player.Pos)
		zoneBox(dst, r, in, g.t, 0xffd27a)
		say(dst, "GUICHET", r.C().X, r.C().Y-14, 18, true, 0, rgb(0x4a3a22))
		say(dst, "Reste ici", r.C().X, r.C().Y+18, 15, false, 0, rgba(0x4a3a22, 0.85))
	}
	tw := textWidth("BIBLIOTHÈQUE", 24, true) + 60
	roundRect(dst, door.X-tw/2, door.Y+26, tw, 42, 10, rgb(bibWood))
	say(dst, "BIBLIOTHÈQUE", door.X, door.Y+47, 24, true, 0, rgb(0xfff4dc))
}

func (g *game) biblioDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	gs := g.sim
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// le directeur à son bureau
	d := sim.BibDir()
	dx, dy := d.C().X-60, d.Y+110
	add(dx, dy+200, func() {
		o := officeDesk{kind: offDirecteur, cx: dx, top: dy, guests: 2, t: t}
		o.w, o.h = officeSize(o.kind)
		if gs.HasLibrarian() {
			lk := lookFrom(2077)
			lk.shirt, lk.vest = 0x3a4a6a, 0x8a5a34
			o.sitter = &lk
		}
		drawOffice(dst, o)
		// (31/12, demande : « on ne voit toujours pas physiquement le directeur écrire un livre » : une bulle
		// au-dessus de lui, le livre de la couleur de son genre, la plume qui écrit et l'avancement)
		if n := gs.BibDirectorTable(); n > 0 {
			if i := gs.BibGenreAt(n); i >= 0 {
				bibWritingBubble(dst, dx+70, dy-70, sim.BibGenres[i].Col, gs.BibProgress(n), t)
			}
		}
	})
	// le guichet : un comptoir, des tampons, une pile de livres
	h := sim.BibHall()
	cx, cy := h.C().X+90, h.Y+120
	add(cx, cy+60, func() {
		ellipse(dst, cx+6, cy+40, 190, 30, rgba(0x000000, 0.18))
		roundRect(dst, cx-170, cy-30, 340, 70, 12, rgb(bibWood))
		roundRect(dst, cx-162, cy-24, 324, 30, 8, rgb(0xb07a4a))
		for k := 0; k < 4; k++ { // une pile de livres
			roundRect(dst, cx-130+float64(k%2)*4, cy-20-float64(k)*9, 70, 12, 3, rgb(sim.BibGenres[k].Col))
		}
		circle(dst, cx+60, cy-10, 10, rgb(0x3a2a1a)) // le tampon
		rect(dst, cx+55, cy-34, 10, 22, rgb(0x6a4a2a))
		if gs.HasLibrarian() { // (un bibliothécaire derrière, face au hall)
			drawSeatedTop(dst, V{X: cx + 110, Y: cy - 60}, V{Y: 1}, authorLook(99))
		}
	})
	// les tables d'écriture, leurs chaises, leurs auteurs, le livre en cours
	for n := 1; n <= sim.BibTableN; n++ {
		if !gs.BibHasTable(n) {
			continue
		}
		n := n
		b := sim.BibDesk(n)
		na := gs.BibTableAuthors(n)
		for k := 0; k < sim.BibSeats; k++ {
			s, f := sim.BibSeat(n, k)
			k := k
			add(s.X, s.Y+30, func() {
				bk := s.Sub(f.Mul(24)) // (le dossier, à l'opposé de la table)
				roundRect(dst, s.X-23, s.Y-23, 46, 46, 11, rgb(0x4a2a1a))
				roundRect(dst, s.X-20, s.Y-20, 40, 40, 9, rgb(0x6a3a2a))
				if f.X == 0 {
					roundRect(dst, bk.X-27, bk.Y-8, 54, 16, 8, rgb(0x4a2a1a))
				} else {
					roundRect(dst, bk.X-8, bk.Y-27, 16, 54, 8, rgb(0x4a2a1a))
				}
				if k < na {
					drawSeatedTop(dst, s, f, authorLook((n-1)*sim.BibSeats+k))
				}
			})
		}
		add(b.C().X, b.Y+b.H, func() {
			ellipse(dst, b.C().X+6, b.Y+b.H, b.W/2+10, 20, rgba(0x000000, 0.18))
			roundRect(dst, b.X, b.Y, b.W, b.H, 14, rgb(bibWood))
			roundRect(dst, b.X+8, b.Y+8, b.W-16, b.H-16, 10, rgb(0xa8723f))
			// une lampe verte de bibliothèque
			circle(dst, b.X+40, b.Y+30, 16, rgb(0x2e6a4a))
			circle(dst, b.X+40, b.Y+30, 7, rgba(0xfff2b0, 0.9))
			gi := gs.BibGenreAt(n)
			if gi < 0 {
				say(dst, "Choisis un genre au guichet", b.C().X, b.C().Y, 16, true, 0, rgba(0xfff4dc, 0.9))
				return
			}
			ge := sim.BibGenres[gi]
			// le livre ouvert, ses pages qui s'écrivent, la plume
			bx, byy := b.C().X, b.C().Y+4
			roundRect(dst, bx-62, byy-34, 124, 70, 6, rgb(ge.Col))
			rect(dst, bx-56, byy-30, 54, 62, rgb(0xfbf6e8))
			rect(dst, bx+2, byy-30, 54, 62, rgb(0xfbf6e8))
			pr := gs.BibProgress(n)
			lines := int(pr * 16)
			for k := 0; k < lines; k++ {
				x0 := bx - 52 + float64(k/8)*58
				y0 := byy - 24 + float64(k%8)*7
				rect(dst, x0, y0, 44-float64((k*7)%13), 2, rgba(0x2b2b3a, 0.7))
			}
			if !gs.BibWrites(n) { // (29/12 : personne n'écrit à cette table)
				sayOutlined(dst, "Personne n'écrit : il faut un auteur", bx, byy-52, 15, 0, rgb(0xffffff), rgb(0x6a2a1a))
			} else {
				a := t * 3
				qx, qy := bx+30+math.Sin(a)*10, byy+10+math.Cos(a*1.3)*4
				line(dst, qx, qy, qx+22, qy-30, 3, rgb(0xf4f4f4))
				circle(dst, qx+22, qy-30, 5, rgb(0xe8e8e8))
			}
			// la barre d'avancement et le genre
			roundRect(dst, b.X+30, b.Y+b.H-24, b.W-60, 12, 6, rgba(0x2b1a0a, 0.5))
			roundRect(dst, b.X+30, b.Y+b.H-24, (b.W-60)*pr, 12, 6, rgb(0xffd27a))
			roundRect(dst, b.X+b.W-110, b.Y+12, 96, 26, 8, rgb(ge.Col))
			sayFit(dst, ge.Name, b.X+b.W-62, b.Y+25, 15, true, 0, 88, rgb(0xffffff))
		})
	}
	// les étagères : leurs livres (une reliure par livre rangé, jusqu'à ce qu'elle soit pleine)
	for i, ge := range sim.BibGenres {
		if !gs.BibHasShelf(i) {
			continue
		}
		s := sim.BibShelf(i)
		ge := ge
		n := gs.BibStock(i)
		add(s.C().X, s.Y+s.H, func() {
			ellipse(dst, s.C().X+6, s.Y+s.H+6, s.W/2+10, 18, rgba(0x000000, 0.2))
			roundRect(dst, s.X, s.Y, s.W, s.H, 8, rgb(0x5a3a24))
			rect(dst, s.X+10, s.Y+10, s.W-20, s.H-30, rgb(0x3a2414))
			const per = 70.0 // (une rangée de 70 reliures)
			shown := min(n, int(per))
			wb := (s.W - 24) / per
			for k := 0; k < shown; k++ {
				hh := 52 + float64((k*13)%17)
				c := ge.Col
				if k%3 == 1 {
					c = shadeHex(c, 0.8)
				} else if k%5 == 3 {
					c = shadeHex(c, 1.15)
				}
				rect(dst, s.X+12+float64(k)*wb, s.Y+s.H-20-hh, wb-1, hh, rgb(c))
				rect(dst, s.X+12+float64(k)*wb, s.Y+s.H-20-hh+10, wb-1, 3, rgba(0xffd27a, 0.6))
			}
			roundRect(dst, s.X-6, s.Y+s.H-22, s.W+12, 14, 4, rgb(0x6a4a2a))
			lbl := tr.F("{g} : {n} livre(s)", "g", tr.T(ge.Name), "n", itoa(n))
			tr.Seen(lbl)
			tw := textWidthRaw(lbl, 17, true) + 30
			roundRect(dst, s.C().X-tw/2, s.Y+s.H+6, tw, 30, 8, rgb(ge.Col))
			say(dst, lbl, s.C().X, s.Y+s.H+21, 17, true, 0, rgb(0xffffff))
		})
	}
	return ds
}

// biblioHUD : la case du guichet ouvre le menu.
func (g *game) biblioHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Bib == nil || !g.sim.HasLibrarian() {
		return
	}
	pl := g.sim.Player
	in := sim.BibMenuZone().Has(pl.Pos)
	if in && !pl.Moving && !g.bibZoneIn && g.panel == panelNone {
		g.bibZoneIn = true
		g.openPanel(panelBiblio)
	}
	if !in {
		g.bibZoneIn = false
	}
}

// drawBiblioPanel : les tables (le genre de chaque livre, son avancement) et l'échange des livres.
func (g *game) drawBiblioPanel(dst *ebiten.Image) {
	gs := g.sim
	w, h := math.Min(1500, scr.VW-60), 960.0
	x, y := g.panelFrame(dst, "La bibliothèque", w, h)
	txt := tr.F("Livres écrits : {n}. Auteurs : {a} sur {m}.", "n", itoa(gs.BibWritten()), "a", itoa(gs.BibAuthors()), "m", itoa(sim.BibAuthorN))
	tr.Seen(txt)
	sayFit(dst, txt, x+w/2, y+28, 20, true, 0, w-60, rgb(0x4a3a22))
	say(dst, "Le directeur écrit seul au temps de base, à la première table sans auteur ; chaque auteur de la table (5 au plus) le divise par deux.", x+w/2, y+60, 17, false, 0, rgb(0x5a4a3a))
	// les tables
	rw := w - 60
	for n := 1; n <= sim.BibTableN; n++ {
		n := n
		ry := y + 90 + float64(n-1)*104
		roundRect(dst, x+30, ry, rw, 94, 16, rgb(0xf1e6d2))
		say(dst, tr.F("Table n° {n}", "n", itoa(n)), x+56, ry+28, 21, true, -1, rgb(0x4a3a22))
		if !gs.BibHasTable(n) {
			say(dst, "À acheter (case de la salle d'écriture).", x+56, ry+64, 17, false, -1, rgba(0x5a4a3a, 0.8))
			continue
		}
		na := gs.BibTableAuthors(n)
		switch {
		case na > 0:
			say(dst, tr.F("{n} auteur(s)", "n", itoa(na)), x+56, ry+64, 17, false, -1, rgb(0x5a4a3a))
		case gs.BibDirectorTable() == n:
			say(dst, "Le directeur, seul", x+56, ry+64, 17, false, -1, rgb(0x5a4a3a))
		default:
			say(dst, "Personne", x+56, ry+64, 17, false, -1, rgb(0x8a3a2a))
		}
		gi := gs.BibGenreAt(n)
		// l'avancement
		mx := x + 250
		if gi >= 0 {
			ge := sim.BibGenres[gi]
			pr := gs.BibProgress(n)
			roundRect(dst, mx, ry+20, 300, 20, 10, rgba(0x4a3a22, 0.2))
			roundRect(dst, mx, ry+20, 300*pr, 20, 10, rgb(ge.Col))
			if gs.BibWrites(n) {
				l := tr.F("Fini dans {t}", "t", bibDur(gs.BibLeft(n)))
				tr.Seen(l)
				say(dst, l, mx, ry+64, 17, true, -1, rgb(0x2b5a3a))
			} else {
				say(dst, "En attente : il faut un auteur à cette table.", mx, ry+64, 17, true, -1, rgb(0x8a3a2a))
			}
		} else if !gs.BibHasShelf(0) { // (27/12 : les genres grisés, sans étagère, ne disaient pas pourquoi)
			say(dst, "Aucun livre : achète une étagère.", mx, ry+46, 17, true, -1, rgb(0x8a3a2a))
		} else {
			say(dst, "Aucun livre : choisis un genre.", mx, ry+46, 17, true, -1, rgb(0x8a3a2a))
		}
		// les genres
		bw := (x + 30 + rw - 20 - (mx + 330) - 3*10) / 4
		for i, ge := range sim.BibGenres {
			i := i
			col := uint32(0xa08a6a)
			if gi == i {
				col = ge.Col
				roundRect(dst, mx+330+float64(i)*(bw+10)-5, ry+12, bw+10, 70, 14, rgb(0x3b2a10)) // (le genre en cours : encadré)
			}
			lbl := tr.F("{g} ({t})", "g", tr.T(ge.Name), "t", bibDur(sim.BibTime(i, na)))
			tr.Seen(lbl)
			g.btn(dst, lbl, mx+330+float64(i)*(bw+10), ry+17, bw, 60, col, gs.BibHasShelf(i), func() {
				if gs.SetBibGenre(n, i) {
					g.snd.play(sBuy)
				}
			})
		}
	}
	// l'échange
	ey := y + 90 + 4*104 + 20
	say(dst, "Échanger les livres rangés contre des points d'école", x+w/2, ey, 21, true, 0, rgb(0x4a3a22))
	cw := (rw - 3*14) / 4
	for i, ge := range sim.BibGenres {
		i := i
		ge := ge
		cx := x + 30 + float64(i)*(cw+14)
		cy := ey + 26
		roundRect(dst, cx, cy, cw, 250, 16, rgb(0xf1e6d2))
		roundRect(dst, cx, cy, cw, 44, 16, rgb(ge.Col))
		sayFit(dst, ge.Name, cx+cw/2, cy+22, 20, true, 0, cw-20, rgb(0xffffff))
		if !gs.BibHasShelf(i) {
			sayFit(dst, "Étagère à acheter", cx+cw/2, cy+120, 17, false, 0, cw-20, rgba(0x5a4a3a, 0.8))
			continue
		}
		st := tr.F("{n} livre(s) rangé(s)", "n", itoa(gs.BibStock(i)))
		tr.Seen(st)
		sayFit(dst, st, cx+cw/2, cy+70, 18, true, 0, cw-20, rgb(0x4a3a22))
		gain := tr.F("Un livre : {n} points ({niveau})", "n", itoa(ge.Gain), "niveau", tr.T(bibPtsName[ge.Pts]))
		tr.Seen(gain)
		sayFit(dst, gain, cx+cw/2, cy+100, 16, false, 0, cw-20, rgb(0x5a4a3a))
		ok := gs.BibStock(i) > 0
		g.btn(dst, "Échanger 1", cx+14, cy+124, cw-28, 52, 0x2fa86b, ok, func() {
			if gs.BibExchange(i, 1) > 0 {
				g.snd.play(sBuy)
			}
		})
		g.btn(dst, "Tout échanger", cx+14, cy+186, cw-28, 52, 0x2b7a4a, ok, func() {
			if gs.BibExchange(i, -1) > 0 {
				g.snd.play(sBuy)
			}
		})
	}
}

// bibWritingBubble : une bulle de pensée, un livre ouvert de la couleur du genre, une plume qui écrit, et
// l'avancement du livre.
func bibWritingBubble(dst *ebiten.Image, bx, by float64, col uint32, prog, t float64) {
	circle(dst, bx-44, by+56, 7, rgba(0xffffff, 0.97))
	circle(dst, bx-30, by+40, 11, rgba(0xffffff, 0.97))
	roundRect(dst, bx-62, by-50, 124, 92, 30, rgba(0xffffff, 0.97))
	// le livre ouvert : la couverture de la couleur du genre, deux pages
	roundRect(dst, bx-44, by-30, 88, 52, 6, rgb(col))
	roundRect(dst, bx-40, by-34, 39, 50, 4, rgb(0xfffaf0))
	roundRect(dst, bx+1, by-34, 39, 50, 4, rgb(0xfffaf0))
	rect(dst, bx-1, by-34, 2, 52, rgb(col))
	// des lignes déjà écrites (de plus en plus avec l'avancement)
	lines := 1 + int(prog*9.99)
	for k := 0; k < 10 && k < lines; k++ {
		x0 := bx - 35
		if k >= 5 {
			x0 = bx + 6
		}
		rect(dst, x0, by-27+float64(k%5)*8, 28, 2, rgba(0x4a3a2a, 0.75))
	}
	// la plume qui écrit
	px := bx + 18 + 6*math.Sin(t*5)
	py := by - 6 + 2*math.Sin(t*9)
	quill := []V{{px, py}, {px + 6, py - 10}, {px + 22, py - 34}, {px + 14, py - 34}, {px + 2, py - 12}}
	polygon(dst, quill, rgb(0x3a3a4a))
	// l'avancement
	roundRect(dst, bx-44, by+28, 88, 7, 3, rgba(0x000000, 0.18))
	roundRect(dst, bx-44, by+28, 88*math.Max(0.04, math.Min(1, prog)), 7, 3, rgb(col))
}
