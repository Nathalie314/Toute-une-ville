package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La prison : deux quartiers de cellules (à gauche et à droite), au centre la direction, la psy et
// l'assistant social ; sous le grand couloir, la cantine, la salle de bain, les salles des
// familles, la salle de sport et la salle de travail. Sous la route : la zone du joueur et le
// garage des fourgons.

const prisOrange = 0xf28c28

// prisonerLook : la combinaison orange des détenus.
func prisonerLook(n int) look {
	lk := lookFrom(n)
	lk.shirt, lk.pants, lk.skirt = prisOrange, prisOrange, 0
	lk.hat = 0
	lk.woman = n%2 == 1 // (7/12 : avant, lookFrom donnait toujours une femme aux numéros sous 1013 : tous les détenus)
	lk.long = lk.woman
	return lk
}

// guardLook : les surveillants (chemise bleu gris, casquette).
func guardLook(n int) look {
	lk := lookFrom(800 + n*13)
	lk.shirt, lk.pants, lk.hat, lk.hatC, lk.badge = 0x5f6f86, 0x2b3240, 2, 0x2b3240, true
	lk.skirt = 0
	lk.woman = n%2 == 0 // (des surveillants et des surveillantes : même raison)
	lk.long = lk.woman
	return lk
}

func (g *game) prisonGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	gs := g.sim
	lv := func(k string) int { return gs.Levels["prison."+k] }
	road(dst, tl, br, sim.RoadY)
	door := V{X: p.Gate.X, Y: sim.PrisBldY + sim.PrisBldH}
	rect(dst, door.X-90, door.Y, 180, sim.RoadY-16-door.Y, rgb(0xd6d2c8))
	// le garage des fourgons, sous la route
	b1, bn := sim.PrisBay(1), sim.PrisBay(sim.PrisVanN)
	gx0, gx1 := b1.X-sim.PrisGarageM, bn.X+bn.W+sim.PrisGarageM
	rect(dst, (gx0+gx1)/2-110, sim.RoadY+150, 220, sim.PrisParkY-sim.RoadY-150, rgb(0x55595e))
	slab(dst, gx0, sim.PrisParkY, gx1-gx0, sim.PrisGarageH, 14, 6, 0x5d6166)
	for k := 1; k <= sim.PrisVanN; k++ {
		b := sim.PrisBay(k)
		rect(dst, b.X-4, b.Y, 8, b.H, rgb(0xf2f2e6))
		rect(dst, b.X+b.W-4, b.Y, 8, b.H, rgb(0xf2f2e6))
		say(dst, "FOURGON", b.C().X, b.Y+b.H-22, 18, true, 0, rgba(0xf2f2e6, 0.8))
		if v := g.prisVan(p, k); v != nil && v.T > 0 {
			say(dst, "En route", b.C().X, b.C().Y, 20, true, 0, rgba(0xffffff, 0.85))
		}
	}
	// le bâtiment, entouré de son mur
	bx, by, bw, bh := sim.PrisBldX, sim.PrisBldY, sim.PrisBldW, sim.PrisBldH
	slab(dst, bx-30, by-30, bw+60, bh+60, 10, 18, 0x8a8478) // (le mur d'enceinte)
	slab(dst, bx, by, bw, bh, 8, 12, 0x9a9a92)
	// les cours, entre les quartiers et la direction : un arbre au milieu, des bancs, des plantes
	for z := 0; z < 2; z++ {
		drawPrisYard(dst, sim.PrisYard(z), z)
	}
	// le grand couloir, les couloirs des quartiers, leurs passages
	floor := rgb(0xd9d6ce)
	rect(dst, bx+40, sim.PrisMainY(), bw-80, sim.PrisMainH, floor)
	for z := 0; z < 2; z++ {
		c := sim.PrisZoneCor(z)
		rect(dst, c.X-10, c.Y+10, c.W+20, c.H-20, floor)
		ps := sim.PrisPass(z)
		rect(dst, ps.X, ps.Y+10, ps.W, ps.H, floor)
		x0, x1 := math.Min(c.X+c.W, ps.X), math.Max(c.X, ps.X+ps.W)
		rect(dst, math.Min(x0, x1)-10, c.Y+10, math.Abs(x1-x0)+20, c.H-20, floor)
		lbl := "QUARTIER A"
		if z == 1 {
			lbl = "QUARTIER B"
		}
		say(dst, lbl, c.C().X, c.C().Y-60, 20, true, 0, rgba(0x4a4a4a, 0.5))
	}
	// les cellules
	for n := 1; n <= sim.PrisCellN; n++ {
		r := sim.PrisCell(n)
		c := rgb(0xc4c0b4)
		if lv("cellule_"+itoa(n)) == 0 {
			c = rgba(0xc4c0b4, 0.35)
		}
		rect(dst, r.X, r.Y, r.W, r.H, c)
	}
	// la colonne du centre
	d, psy, as := sim.PrisDirector(), sim.PrisPsy(), sim.PrisAS()
	rect(dst, d.X, d.Y, d.W, d.H, rgb(0xc9a477))
	for y := d.Y; y < d.Y+d.H; y += 36 {
		rect(dst, d.X, y, d.W, 2, rgba(0x8a6a44, 0.35))
	}
	say(dst, "DIRECTION", d.C().X, d.Y+24, 20, true, 0, rgba(0x4a3a22, 0.75))
	for i, r := range []sim.Rect{psy, as} {
		c := rgb(0xb7c9b0)
		if (i == 0 && lv("psy") == 0) || (i == 1 && lv("as") == 0) {
			c = rgba(0xb7c9b0, 0.45)
		}
		rect(dst, r.X, r.Y, r.W, r.H, c)
		say(dst, []string{"PSY", "ASSISTANT SOCIAL"}[i], r.C().X, r.Y+24, 18, true, 0, rgba(0x2b4a2b, 0.7))
	}
	// la salle de pause du personnel (7/12, offerte), au bout de la rangée du bas
	breakFloor(dst, sim.PrisPause())
	if gs.HasWarden() { // le distributeur du garage, pour les chauffeurs des fourgons
		m := prisMachine()
		vendingMachine(dst, m.X, m.Y, g.t)
	}
	// les pièces du bas
	names := []string{"CANTINE", "SALLE DE BAIN", "FAMILLES", "SALLE DE SPORT", "SALLE DE TRAVAIL"}
	keys := []string{"cantine", "bains", "", "sport", "travail"}
	cols := []uint32{0xe8d9b5, 0xcfe3ef, 0xe9d3c7, 0xc9d8c0, 0xd8d0c0}
	for i := range names {
		r := sim.PrisRoom(i)
		c := rgb(cols[i])
		if keys[i] != "" && lv(keys[i]) == 0 {
			c = rgba(cols[i], 0.35)
		}
		if i == 2 { // les salles des familles : chacune la sienne
			for k := 1; k <= sim.PrisFamilleN; k++ {
				f := sim.PrisFamily(k)
				fc := rgb(cols[i])
				if lv("famille_"+itoa(k)) == 0 {
					fc = rgba(cols[i], 0.35)
				}
				rect(dst, f.X, f.Y, f.W, f.H, fc)
			}
		} else {
			rect(dst, r.X, r.Y, r.W, r.H, c)
		}
		say(dst, names[i], r.C().X, r.Y+r.H-22, 18, true, 0, rgba(0x3a3a3a, 0.6))
	}
	// la case des améliorations (au milieu du grand couloir)
	if gs.HasWarden() {
		r := sim.PrisUpZone()
		in := gs.Cur == p && r.Has(gs.Player.Pos)
		zoneBox(dst, r, in, g.t, 0x9fd3ff)
		say(dst, "AMÉLIORATIONS", r.C().X, r.C().Y-14, 18, true, 0, rgb(0x2b3a5a))
		say(dst, "Reste ici", r.C().X, r.C().Y+18, 15, false, 0, rgba(0x2b3a5a, 0.85))
	}
	// l'enseigne
	tw := textWidth("PRISON", 26, true) + 60
	roundRect(dst, door.X-tw/2, door.Y+36, tw, 42, 10, rgb(0x5d6d7e))
	say(dst, "PRISON", door.X, door.Y+57, 26, true, 0, rgb(0xffffff))
}

func (g *game) prisVan(p *sim.Place, k int) *sim.Van {
	if p.Pris == nil || k < 1 || k > sim.PrisVanN {
		return nil
	}
	return &p.Pris.Vans[k-1]
}

// prisonDrawables : le mobilier, le personnel, les détenus, les fourgons.
func (g *game) prisonDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	gs := g.sim
	t := g.t
	lv := func(k string) int { return gs.Levels["prison."+k] }
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// la direction, la psy, l'assistant social : des bureaux vus de dessus (office_draw.go)
	d := sim.PrisDirector()
	dx, dy := d.C().X-60, d.Y+130
	boss := g.wardenLife()
	if gs.HasWarden() && boss.act != actHome { // (le directeur en pause café)
		add(boss.pos.X, boss.pos.Y, func() { drawLifer(dst, boss, wardenLook(), t, 92, false) })
	}
	add(dx, dy+200, func() {
		o := officeDesk{kind: offDirecteur, cx: dx, top: dy, guests: 2, t: t}
		o.w, o.h = officeSize(o.kind)
		if gs.HasWarden() && boss.act == actHome {
			lk := wardenLook()
			o.sitter = &lk
		}
		drawOffice(dst, o)
	})
	for i, r := range []sim.Rect{sim.PrisPsy(), sim.PrisAS()} {
		i := i
		x, y := prisCounsel(r)
		add(x, y+180, func() {
			o := officeDesk{kind: []officeKind{offPsy, offAS}[i], cx: x, top: y, guests: 1, t: t}
			o.w, o.h = officeSize(o.kind)
			if st, away := g.counselAway(p, i); ((i == 0 && lv("psy") > 0) || (i == 1 && lv("as") > 0)) && (!away || st.act == actHome) {
				lk := counselLook(i)
				o.sitter = &lk
			}
			drawOffice(dst, o)
		})
	}
	// les cellules : barreaux côté couloir ; le mobilier selon le niveau
	for n := 1; n <= sim.PrisCellN; n++ {
		r := sim.PrisCell(n)
		if lv("cellule_"+itoa(n)) == 0 {
			continue
		}
		top := ((n-1)%10)%2 == 0 // (la cellule du haut de sa colonne : barreaux en bas)
		l := lv("niv_cellule_" + itoa(n))
		add(r.C().X, r.Y+10, func() { drawCellFurniture(dst, r, top, l) })
		add(r.C().X, r.Y+r.H, func() { // les barreaux
			y := r.Y + r.H - 8
			if !top {
				y = r.Y
			}
			rect(dst, r.X, y, r.W, 8, rgb(0x3a3f47))
			for x := r.X + 8; x < r.X+r.W; x += 20 {
				rect(dst, x, y-46+map[bool]float64{true: 0, false: 54}[!top], 4, 46, rgb(0x3a3f47))
			}
		})
	}
	// les surveillants, chacun devant ses deux cellules (ils sifflotent, bavardent avec leur voisin,
	// prennent un café dans la salle de pause) ; les chauffeurs des fourgons
	breakFurniture(dst, sim.PrisPause(), t, add)
	guards, staff, drivers := g.prisonLife(p)
	for k, st := range guards {
		k, st := k, st
		add(st.pos.X, st.pos.Y, func() { drawLifer(dst, st, guardLook(k), t, k, true) })
	}
	for k, st := range drivers {
		k, st := k, st
		add(st.pos.X, st.pos.Y, func() { drawLifer(dst, st, driverLook(k), t, 20+k, true) })
	}
	for i, st := range staff {
		if st.act != actHome {
			i, st := i, st
			add(st.pos.X, st.pos.Y, func() { drawLifer(dst, st, counselLook(i), t, 40+i, false) })
		}
	}
	// la cantine
	for k := 1; k <= sim.PrisTableN; k++ {
		if lv("table_"+itoa(k)) > 0 {
			r := sim.PrisTable(k)
			k := k
			add(r.C().X, r.Y+r.H, func() { drawPrisTable(dst, k, r) })
		}
	}
	// la salle de bain : les cabines
	for k := 1; k <= sim.PrisCabineN; k++ {
		if lv("cabine_"+itoa(k)) > 0 {
			r := sim.PrisCabin(k)
			add(r.C().X, r.Y+1, func() { drawPrisCabin(dst, r) })
		}
	}
	// la salle de sport
	for k := 1; k <= sim.PrisAgresN; k++ {
		if lv("agres_"+itoa(k)) > 0 {
			r := sim.PrisAgresAt(k)
			k := k
			add(r.C().X, r.Y+70, func() { drawAgres(dst, k, r) })
		}
	}
	// les salles des familles : une table, des chaises
	for k := 1; k <= sim.PrisFamilleN; k++ {
		if lv("famille_"+itoa(k)) > 0 {
			r := sim.PrisFamily(k)
			add(r.C().X, r.Y+200, func() { drawPrisFamilyTable(dst, r) })
		}
	}
	// la salle de travail : des établis
	for k := 1; k <= sim.PrisPosteN; k++ {
		if lv("poste_"+itoa(k)) > 0 {
			r := sim.PrisPoste(k)
			k := k
			add(r.C().X, r.Y+70, func() { drawPrisBench(dst, k, r) })
		}
	}
	// les détenus (et la famille qui leur rend visite)
	if p.Pris != nil {
		for i, pr := range p.Pris.Pris {
			pr, i := pr, i
			busy := pr.State == 2 && !pr.Moving
			// à la cantine : ceux du bas de la table sont vus de dos ; une assiette devant chacun
			if busy && pr.Need == sim.NeedRepas {
				if tb, ok := prisTableAt(pr.Pos); ok { // assis, vu de dessus, son assiette devant lui
					st, d := V{X: pr.Pos.X, Y: tb.Y + prisSeatTop}, V{Y: 1}
					if pr.Pos.Y > tb.C().Y {
						st, d = V{X: pr.Pos.X, Y: tb.Y + prisSeatBot}, V{Y: -1}
					}
					add(pr.Pos.X, tb.Y+tb.H+1, func() {
						pl := st.Add(d.Mul(48))
						drawPlate(dst, pl.X, pl.Y, pr.Look)
						drawSeatedTop(dst, st, d, prisonerLook(pr.Look))
					})
					continue
				}
			}
			// au parloir : assis à la table, sa famille en face
			if busy && pr.Need == sim.NeedFamille {
				if fr, ok := prisFamilyAt(pr.Pos); ok {
					cx := fr.C().X
					add(cx, fr.Y+201, func() {
						drawSeatedTop(dst, V{X: cx, Y: fr.Y + 124}, V{Y: 1}, prisonerLook(pr.Look))
						for j := 0; j < 2; j++ {
							drawSeatedTop(dst, V{X: cx + float64(j*2-1)*34, Y: fr.Y + 226}, V{Y: -1}, lookFrom(7000+i*11+j))
						}
					})
					continue
				}
			}
			// à la douche : sous le pommeau, l'eau qui coule
			if busy && pr.Need == sim.NeedBain {
				if r, ok := prisCabinAt(pr.Pos); ok {
					add(r.C().X, r.Y+2, func() {
						s := V{X: r.C().X, Y: r.Y + 56}
						w := math.Sin(t*4 + float64(pr.Look))
						lk := prisonerLook(pr.Look)
						lk.shirt = lk.skin
						drawTopFigure(dst, s, V{Y: -1}, lk, [2]V{{X: s.X - 14, Y: s.Y - 30 + 6*w}, {X: s.X + 14, Y: s.Y - 30 - 6*w}}, nil)
						for k := 0; k < 12; k++ { // les gouttes
							ph := math.Mod(t*2.5+float64(k)*0.37, 1)
							a := float64(k) * 2.4
							dx, dy := math.Cos(a)*(8+40*ph), math.Sin(a)*(6+34*ph)
							circle(dst, s.X+dx, r.Y+40+dy, 2.4, rgba(0x9fd4f0, 0.9-0.6*ph))
						}
					})
					continue
				}
			}
			// chez la psy ou l'assistant social : assis en face d'eux
			if busy && (pr.Need == sim.NeedPsy || pr.Need == sim.NeedAS) {
				r := sim.PrisPsy()
				if pr.Need == sim.NeedAS {
					r = sim.PrisAS()
				}
				x, y := prisCounsel(r)
				_, h := officeSize(offPsy)
				gp := officeGuest(x, y, h, 0, 1)
				add(x, y+181, func() {
					drawTopFigure(dst, gp, V{Y: -1}, prisonerLook(pr.Look), [2]V{{X: gp.X - 22, Y: gp.Y - 30}, {X: gp.X + 22, Y: gp.Y - 30}}, nil)
				})
				continue
			}
			// à la salle de travail : à son établi, vu de dessus, les mains sur l'ouvrage
			if busy && pr.Need == sim.NeedTravail {
				if r, ok := prisPosteAt(pr.Pos); ok {
					add(r.C().X, r.Y+71, func() {
						c, w := r.C().X, math.Sin(t*5+float64(pr.Look))
						s := V{X: c, Y: r.Y + 104}
						drawTopFigure(dst, s, V{Y: -1}, prisonerLook(pr.Look), [2]V{{X: c - 26, Y: r.Y + 66}, {X: c + 22, Y: r.Y + 64 - 6*math.Max(0, w)}}, nil)
					})
					continue
				}
			}
			// dans sa cellule, l'heure de dormir : couché dans son lit, sous la couverture, des « Z »
			if busy && pr.Need == sim.NeedDormir {
				n := pr.Cell
				r := sim.PrisCell(n)
				top := ((n-1)%10)%2 == 0
				l := lv("niv_cellule_" + itoa(n))
				add(r.C().X, r.Y+11, func() { drawSleeper(dst, r, top, l, prisonerLook(pr.Look), t+float64(i)) })
				continue
			}
			// à la salle de sport : il s'entraîne
			if busy && pr.Need == sim.NeedSport {
				k := prisAgresAt(pr.Pos)
				add(pr.Pos.X, pr.Pos.Y, func() { drawSportsman(dst, pr, k, t) })
				continue
			}
			add(pr.Pos.X, pr.Pos.Y, func() {
				drawPerson(dst, pr.Pos, pr.Face, pr.WalkT, pr.Moving, prisonerLook(pr.Look), nil)
			})
			if pr.Need == sim.NeedFamille && pr.State == 2 {
				for j := 0; j < 2; j++ {
					v := pr.Pos.Add(V{X: float64(j*2-1) * 40, Y: 100})
					add(v.X, v.Y, func() { drawPerson(dst, v, V{Y: -1}, 0, false, lookFrom(7000+i*11+j), nil) })
				}
			}
		}
		// les fourgons : au garage ; partis, on les voit quitter le garage puis revenir
		for k := 1; k <= sim.PrisVanN; k++ {
			if lv("fourgon_"+itoa(k)) == 0 {
				continue
			}
			v := p.Pris.Vans[k-1]
			b := sim.PrisBay(k)
			if v.T <= 0 {
				c := b.C()
				add(c.X, c.Y+90, func() { drawPrisonVanTop(dst, c.X, c.Y) })
				continue
			}
			el := sim.PrisVanTrip - v.T
			const show = 12.0
			var x float64
			switch {
			case el < show: // il part vers la gauche, sur la route
				x = b.C().X - el*450
			case v.T < show: // il revient
				x = b.C().X - v.T*450
			default:
				continue
			}
			y := sim.RoadY + 60
			add(x, y+20, func() { drawPrisonVanSide(dst, x, y, -1) })
		}
	}
	_ = t
	return ds
}

// drawCellFurniture : le mobilier d'une cellule (2/12, demande : des objets qu'on reconnaisse).
// Le lit contre le mur du fond (confortable au 1er niveau), puis, niveau après niveau (CellItems) :
// lavabo, toilettes, armoire, miroir, tapis, table, chaise, télé, console. Cellule du haut : le fond est en haut ; du bas : en bas.
func drawCellFurniture(dst *ebiten.Image, r sim.Rect, top bool, l int) {
	// fy : une hauteur mesurée depuis le mur du fond (h : la hauteur de l'objet)
	fy := func(y, h float64) float64 {
		if top {
			return r.Y + y
		}
		return r.Y + r.H - y - h
	}
	x0 := r.X
	// le lit : cadre de métal, matelas, oreiller contre le mur, couverture (bleue dès le 1er niveau)
	bx, by := x0+14, fy(12, 150)
	rect(dst, bx, by, 76, 150, rgb(0x5a5f66))
	roundRect(dst, bx+4, by+4, 68, 142, 6, rgb(0xe9e4d8))
	py := fy(18, 30)
	roundRect(dst, bx+10, py, 56, 30, 10, rgb(0xffffff))
	strokeRect(dst, bx+10, py, 56, 30, 2, rgb(0xc9c3b8))
	cov := uint32(0x8a8f96)
	if l >= 1 {
		cov = 0x3f6fb8
	}
	cy := fy(56, 90)
	roundRect(dst, bx+4, cy, 68, 90, 6, rgb(cov))
	fold := fy(56, 12)
	rect(dst, bx+4, fold, 68, 12, rgb(shade32(cov, 1.25)))
	if l >= 2 { // lavabo : vasque blanche, robinet ; le miroir au-dessus dès le 4e niveau
		sx, sy := x0+112, fy(10, 30)
		roundRect(dst, sx, sy, 46, 30, 10, rgb(0xf4f6f8))
		ellipse(dst, sx+23, sy+15, 15, 9, rgb(0xb8d4e6))
		rect(dst, sx+20, fy(8, 8), 6, 8, rgb(0x9aa3ad))
		if l >= 5 {
			mx := sx + 7
			roundRect(dst, mx, fy(2, 8), 32, 8, 3, rgb(0x8a6a44))
			rect(dst, mx+3, fy(3, 6), 26, 6, rgb(0xcfe8f7))
		}
	}
	if l >= 3 { // toilettes : réservoir contre le mur, cuvette
		tx := x0 + r.W - 46
		rect(dst, tx+4, fy(8, 16), 30, 16, rgb(0xf4f6f8))
		ellipse(dst, tx+19, fy(26, 28)+14, 15, 14, rgb(0xf4f6f8))
		ellipse(dst, tx+19, fy(26, 28)+14, 9, 8, rgb(0xb8d4e6))
	}
	if l >= 4 { // armoire, contre le mur de droite : deux portes, deux poignées
		ax, ay := x0+r.W-40, fy(70, 80)
		rect(dst, ax, ay, 32, 80, rgb(0x8a5a33))
		line(dst, ax+16, ay+4, ax+16, ay+76, 2, rgb(0x5e3a1e))
		circle(dst, ax+12, ay+40, 2.5, rgb(0xf2c14e))
		circle(dst, ax+20, ay+40, 2.5, rgb(0xf2c14e))
	}
	if l >= 6 { // tapis rouge à bordure
		tx, ty := x0+96, fy(178, 50)
		ellipse(dst, tx+44, ty+25, 46, 25, rgb(0xa8322a))
		ellipse(dst, tx+44, ty+25, 36, 18, rgb(0xd9534f))
		ellipse(dst, tx+44, ty+25, 14, 7, rgb(0xf2c14e))
	}
	if l >= 7 { // table de bois
		tx, ty := x0+104, fy(100, 44)
		rect(dst, tx, ty, 60, 44, rgb(0xa47447))
		strokeRect(dst, tx, ty, 60, 44, 2, rgb(0x7a5230))
	}
	if l >= 8 { // chaise (dossier côté couloir)
		cx, cy := x0+122, fy(150, 24)
		rect(dst, cx, cy, 24, 24, rgb(0x6e4322))
		rect(dst, cx, fy(170, 6), 24, 6, rgb(0x4a2c14))
	}
	if l >= 9 { // télé, sur la table
		tx, ty := x0+110, fy(102, 26)
		rect(dst, tx, ty, 40, 26, rgb(0x222222))
		rect(dst, tx+3, ty+3, 34, 18, rgb(0x5b9bd5))
		rect(dst, tx+3, ty+3, 34, 6, rgb(0x8cc4f0))
	}
	if l >= 10 { // console et sa manette
		rect(dst, x0+154, fy(108, 12), 8, 12, rgb(0x2b2b2b))
		mx, my := x0+130, fy(196, 12)
		roundRect(dst, mx, my, 28, 12, 6, rgb(0x2b2b2b))
		circle(dst, mx+7, my+6, 2, rgb(0xd9534f))
		circle(dst, mx+21, my+6, 2, rgb(0x4a90d9))
	}
}

// prisTableAt : la table de la cantine près de laquelle on est assis.
func prisTableAt(at V) (sim.Rect, bool) {
	for k := 1; k <= sim.PrisTableN; k++ {
		r := sim.PrisTable(k)
		if at.X >= r.X-10 && at.X <= r.X+r.W+10 && at.Y >= r.Y-60 && at.Y <= r.Y+r.H+80 {
			return r, true
		}
	}
	return sim.Rect{}, false
}

// prisAgresAt : l'équipement de la salle de sport où l'on est (0 : aucun).
func prisAgresAt(at V) int {
	for k := 1; k <= sim.PrisAgresN; k++ {
		r := sim.PrisAgresAt(k)
		if at.X >= r.X-20 && at.X <= r.X+r.W+20 && at.Y >= r.Y-40 && at.Y <= r.Y+r.H+60 {
			return k
		}
	}
	return 0
}

// drawPlate : une assiette garnie (2/12, demande : qu'on voie ce qu'il mange), un verre.
func drawPlate(dst *ebiten.Image, x, y float64, look int) {
	ellipse(dst, x, y, 22, 14, rgb(0xf4f6f8))
	ellipse(dst, x, y, 16, 10, rgb(0xe2e6ea))
	switch look % 3 {
	case 0: // steak, purée, haricots
		ellipse(dst, x-5, y, 8, 6, rgb(0x7a3b22))
		circle(dst, x+7, y-2, 5, rgb(0xf4e3a8))
		line(dst, x-2, y+5, x+8, y+5, 2.5, rgb(0x4a9a3a))
	case 1: // pâtes à la sauce tomate
		circle(dst, x, y, 9, rgb(0xf2d48a))
		circle(dst, x+1, y-1, 5, rgb(0xc0392b))
	default: // poisson, riz, carottes
		ellipse(dst, x-4, y, 9, 5, rgb(0xd9c7a8))
		circle(dst, x+7, y+1, 5, rgb(0xfaf6ee))
		circle(dst, x+3, y-6, 2.5, rgb(0xe67e22))
	}
	roundRect(dst, x+24, y-10, 10, 16, 3, rgba(0xbfe3f5, 0.9)) // le verre d'eau
}

// drawSportsman : un détenu à son agrès (2/12, demande : des animations).
func drawSportsman(dst *ebiten.Image, pr *sim.Prisoner, k int, t float64) {
	lk := prisonerLook(pr.Look)
	ph := t + float64(pr.Look%7)
	r := sim.PrisAgresAt(max(1, k))
	cx, y0 := r.C().X, r.Y
	up := V{Y: -1}
	left := pr.Pos.X < cx                        // (basket, ping-pong : sa place, à gauche ou à droite)
	sides := func(s, d V, fl, fr float64) [2]V { // les mains de chaque côté, avancées de fl et fr
		n := V{X: -d.Y, Y: d.X}
		sh := s.Sub(d.Mul(4))
		return [2]V{sh.Sub(n.Mul(22)).Add(d.Mul(fl)), sh.Add(n.Mul(22)).Add(d.Mul(fr))}
	}
	stride := func(s, d V, st float64) []V { // les pieds, l'un devant l'autre
		n := V{X: -d.Y, Y: d.X}
		return []V{s.Sub(n.Mul(9)).Add(d.Mul(st * 14)), s.Add(n.Mul(9)).Sub(d.Mul(st * 14))}
	}
	switch k {
	case 1: // tapis de course : le tapis défile, il court
		for i := 0; i < 6; i++ {
			yy := y0 + 42 + math.Mod(float64(i)*17+ph*90, 96)
			rect(dst, cx-28, yy, 56, 2, rgba(0xffffff, 0.12))
		}
		s, st := V{X: cx, Y: y0 + 96}, math.Sin(ph*9)
		drawTopFigure(dst, s, up, lk, sides(s, up, 4-st*12, 4+st*12), stride(s, up, st))
	case 2: // vélo : il pédale, les mains sur le guidon
		a := ph * 6
		for i, kx := range []float64{-1, 1} {
			p := V{X: cx + kx*22, Y: y0 + 78 + kx*11*math.Sin(a)}
			line(dst, cx+kx*10, y0+100, p.X, p.Y, 11, rgb(lk.pants))
			ellipse(dst, p.X, p.Y, 7, 8, rgb(0x3a2a1a))
			_ = i
		}
		drawTopFigure(dst, V{X: cx, Y: y0 + 102}, up, lk, [2]V{{X: cx - 30, Y: y0 + 56}, {X: cx + 30, Y: y0 + 56}}, nil)
	case 3: // développé couché : allongé sur le banc, les coudes qui plient
		bend := 0.5 + 0.5*math.Sin(ph*3)
		for _, kx := range []float64{-1, 1} { // les jambes, les pieds par terre de chaque côté du banc
			line(dst, cx+kx*8, y0+96, cx+kx*10, y0+120, 12, rgb(lk.pants))
			line(dst, cx+kx*10, y0+120, cx+kx*30, y0+134, 11, rgb(lk.pants))
			ellipse(dst, cx+kx*32, y0+138, 7, 8, rgb(0x3a2a1a))
		}
		roundRect(dst, cx-17, y0+58, 34, 42, 12, rgb(lk.shirt))
		for _, kx := range []float64{-1, 1} { // les bras : épaule, coude (vers l'extérieur), la barre
			sh, el, h := V{X: cx + kx*15, Y: y0 + 64}, V{X: cx + kx*(26+14*bend), Y: y0 + 52}, V{X: cx + kx*28, Y: y0 + 34}
			line(dst, sh.X, sh.Y, el.X, el.Y, 9, shade(lk.shirt, 0.85))
			line(dst, el.X, el.Y, h.X, h.Y, 8, rgb(lk.skin))
			circle(dst, h.X, h.Y, 6, rgb(lk.skin))
		}
		circle(dst, cx, y0+50, 13, rgb(lk.hair)) // la tête, le visage vers le plafond
		circle(dst, cx, y0+53, 11, rgb(lk.skin))
		circle(dst, cx-4, y0+52, 1.8, rgb(0x2a2a2a))
		circle(dst, cx+4, y0+52, 1.8, rgb(0x2a2a2a))
		line(dst, cx-3, y0+58, cx+3, y0+58, 1.6, rgb(0x6b1f1f)) // (il serre les dents)
	case 4: // haltères : il les monte et les descend, un bras puis l'autre
		s, c := V{X: cx, Y: y0 + 98}, math.Sin(ph*3.5)
		hs := sides(s, up, 4+14*math.Max(0, c), 4+14*math.Max(0, -c))
		drawTopFigure(dst, s, up, lk, hs, stride(s, up, 0))
		for _, h := range hs {
			rect(dst, h.X-11, h.Y-1.5, 22, 3, rgb(0x9aa3ad))
			roundRect(dst, h.X-14, h.Y-6, 6, 12, 2, rgb(0x23262b))
			roundRect(dst, h.X+8, h.Y-6, 6, 12, 2, rgb(0x23262b))
		}
	case 5: // sac de frappe : un poing puis l'autre
		s, p := V{X: cx, Y: y0 + 116}, math.Sin(ph*7)
		hs := sides(s, up, 12+24*math.Max(0, p), 12+24*math.Max(0, -p))
		hs[0].X, hs[1].X = hs[0].X+6, hs[1].X-6
		drawTopFigure(dst, s, up, lk, hs, stride(s, up, 0.4))
		for _, h := range hs {
			circle(dst, h.X, h.Y, 8, rgb(0xc0392b)) // les gants
		}
		if math.Abs(p) > 0.85 { // (l'impact)
			for i := -1.0; i <= 1; i++ {
				line(dst, cx+i*14, y0+80, cx+i*20, y0+72, 2, rgba(0xffffff, 0.8))
			}
		}
	case 6: // basket : il dribble et saute pour tirer
		s := V{X: cx - 34, Y: y0 + 118}
		if !left {
			s = V{X: cx + 34, Y: y0 + 106}
		}
		j := math.Max(0, math.Sin(ph*2.2))
		ellipse(dst, s.X, s.Y+6, 22*(1-0.3*j), 10*(1-0.3*j), rgba(0x000000, 0.18))
		s = s.Add(V{Y: -14 * j})
		b := 0.5 + 0.5*math.Abs(math.Sin(ph*8))
		hs := sides(s, up, 8, 8+10*b)
		if j > 0.6 { // (il tire : les bras tendus vers le panier)
			hs = sides(s, up, 26, 26)
		}
		drawTopFigure(dst, s, up, lk, hs, stride(s, up, 0))
		bp := hs[1].Add(V{X: 8, Y: -4})
		if j > 0.6 {
			bp = s.Add(V{Y: -40})
		}
		circle(dst, bp.X, bp.Y, 9+3*b, rgb(0xe67e22))
		line(dst, bp.X-8, bp.Y, bp.X+8, bp.Y, 1.2, rgb(0x6b3a10))
	case 7: // ping-pong : chacun à un bout de la table, la balle de l'un à l'autre
		s, d := V{X: cx - 78, Y: y0 + 76}, V{X: 1}
		if !left {
			s, d = V{X: cx + 78, Y: y0 + 76}, V{X: -1}
		}
		s.Y += 12 * math.Sin(t*2.3+map[bool]float64{true: 0, false: 1}[left])
		hs := sides(s, d, 6, 20)
		drawTopFigure(dst, s, d, lk, hs, stride(s, d, 0))
		pd := hs[1].Add(d.Mul(8))
		circle(dst, pd.X, pd.Y, 9, rgb(0xc0392b)) // la raquette
		bx := cx + 58*math.Sin(t*4)
		if (bx < cx) == left { // (chacun dessine la balle de son côté)
			circle(dst, bx, y0+75+14*math.Sin(t*2.3), 4, rgb(0xffffff))
		}
	case 8: // corde à sauter : vu de face (vue de dessus, la corde ne se comprenait pas), il saute,
		// la corde passe au-dessus de sa tête puis sous ses pieds
		a := ph * 6
		h := math.Abs(math.Sin(a))
		s := V{X: cx, Y: y0 + 112}
		ellipse(dst, s.X, s.Y, 22*(1-0.3*h), 7*(1-0.3*h), rgba(0x000000, 0.22))
		cr := math.Cos(a) // (la corde : devant lui quand cr > 0, derrière sinon)
		rope := func(front bool) {
			if (cr > 0) != front {
				return
			}
			top := s.Y - 14*h - 124
			bot := s.Y + 4
			ry := (bot - top) / 2
			cy := (top + bot) / 2
			var pts []V
			for k := 0; k <= 28; k++ {
				t := float64(k) / 28 * 2 * math.Pi
				pts = append(pts, V{X: s.X + (30+8*math.Abs(cr))*math.Sin(t), Y: cy - ry*math.Cos(t)})
			}
			for k := 1; k < len(pts); k++ {
				line(dst, pts[k-1].X, pts[k-1].Y, pts[k].X, pts[k].Y, 2.6, rgb(0xe67e22))
			}
		}
		rope(false)
		drawPerson(dst, s.Add(V{Y: -14 * h}), V{Y: 1}, 0, false, lk, nil)
		for _, kx := range []float64{-1, 1} { // les poignées dans les mains
			roundRect(dst, s.X+kx*27-3, s.Y-14*h-58, 6, 14, 2, rgb(0x2b2b2b))
		}
		rope(true)
	default:
		drawPerson(dst, pr.Pos, pr.Face, ph, true, lk, nil)
	}
}

// drawAgres : un équipement de la salle de sport, vu de dessus (d'après son plan de salle).
func drawAgres(dst *ebiten.Image, k int, r sim.Rect) {
	cx, y0 := r.C().X, r.Y
	dark, steel, black := rgb(0x3d434b), rgb(0x5a626c), rgb(0x23262b)
	shadow := func(x, y, w, h float64) { roundRect(dst, x+5, y+7, w, h, 10, rgba(0x000000, 0.15)) }
	dumbbell := func(x, y float64) {
		rect(dst, x-9, y-1.5, 18, 3, rgb(0x9aa3ad))
		roundRect(dst, x-12, y-5, 5, 10, 2, black)
		roundRect(dst, x+7, y-5, 5, 10, 2, black)
	}
	switch k {
	case 1: // tapis de course : la console en haut, le tapis, les rampes
		shadow(cx-40, y0+30, 80, 116)
		roundRect(dst, cx-40, y0+30, 80, 116, 10, dark)
		roundRect(dst, cx-28, y0+40, 56, 100, 6, black)
		rect(dst, cx-40, y0+34, 8, 108, steel)
		rect(dst, cx+32, y0+34, 8, 108, steel)
		roundRect(dst, cx-48, y0+10, 96, 30, 10, rgb(0x4a525c))
		roundRect(dst, cx-22, y0+16, 44, 16, 4, rgb(0x6fd3e6))
	case 2: // vélo d'appartement : guidon, volant d'inertie, pédalier, selle
		shadow(cx-40, y0+18, 80, 120)
		roundRect(dst, cx-40, y0+18, 80, 10, 4, dark)
		roundRect(dst, cx-40, y0+128, 80, 10, 4, dark)
		roundRect(dst, cx-9, y0+22, 18, 112, 8, steel)
		roundRect(dst, cx-7, y0+26, 14, 30, 6, rgb(0xc0392b))
		line(dst, cx-32, y0+56, cx+32, y0+56, 7, dark)
		circle(dst, cx-32, y0+56, 6, black)
		circle(dst, cx+32, y0+56, 6, black)
		roundRect(dst, cx-11, y0+42, 22, 11, 3, rgb(0x6fd3e6))
		circle(dst, cx, y0+78, 9, dark)
		rect(dst, cx-26, y0+75, 52, 6, steel)
		ellipse(dst, cx, y0+102, 13, 17, black)
	case 3: // banc de développé couché : le banc, les montants, la barre et ses disques
		shadow(cx-20, y0+38, 40, 106)
		roundRect(dst, cx-20, y0+38, 40, 106, 10, dark)
		roundRect(dst, cx-17, y0+42, 34, 98, 10, rgb(0x2b4f8a))
		roundRect(dst, cx-48, y0+24, 12, 20, 3, steel)
		roundRect(dst, cx+36, y0+24, 12, 20, 3, steel)
		line(dst, cx-74, y0+34, cx+74, y0+34, 5, rgb(0x9aa3ad))
		for _, kx := range []float64{-1, 1} {
			roundRect(dst, cx+kx*66-5, y0+17, 10, 34, 3, black)
			roundRect(dst, cx+kx*56-4, y0+20, 8, 28, 3, black)
		}
	case 4: // haltères : le râtelier, et quelques-unes par terre
		shadow(cx-72, y0+8, 144, 40)
		roundRect(dst, cx-72, y0+8, 144, 40, 8, steel)
		roundRect(dst, cx-66, y0+13, 132, 30, 6, dark)
		for i := 0; i < 5; i++ {
			dumbbell(cx-52+float64(i)*26, y0+21)
			dumbbell(cx-52+float64(i)*26, y0+35)
		}
		dumbbell(cx+52, y0+118)
		dumbbell(cx+58, y0+136)
		dumbbell(cx-56, y0+130)
	case 5: // sac de frappe, suspendu
		ellipse(dst, cx+6, y0+66, 28, 22, rgba(0x000000, 0.15))
		circle(dst, cx, y0+58, 26, rgb(0x7a2020))
		circle(dst, cx, y0+58, 23, rgb(0xb03a3a))
		circle(dst, cx-7, y0+51, 8, rgba(0xffffff, 0.18))
		circle(dst, cx, y0+58, 7, dark)
		line(dst, cx, y0+58, cx, y0+28, 2, steel) // (la chaîne vers le plafond)
	case 6: // panier de basket : un bout de terrain
		roundRect(dst, r.X+8, y0+4, r.W-16, r.H-8, 8, rgb(0xc98a52))
		rect(dst, cx-32, y0+12, 64, 62, rgba(0xb03a3a, 0.55))
		ring(dst, cx, y0+74, 22, 2, rgba(0xffffff, 0.9))
		rect(dst, cx-34, y0+8, 68, 6, rgb(0xffffff))
		ring(dst, cx, y0+24, 11, 3, rgb(0xe67e22))
	case 7: // table de ping-pong, le filet au milieu
		shadow(cx-58, y0+40, 116, 72)
		roundRect(dst, cx-58, y0+40, 116, 72, 4, rgb(0x2a7a4a))
		for _, b := range [][4]float64{{cx - 58, y0 + 40, 116, 3}, {cx - 58, y0 + 109, 116, 3}, {cx - 58, y0 + 40, 3, 72}, {cx + 55, y0 + 40, 3, 72}} {
			rect(dst, b[0], b[1], b[2], b[3], rgb(0xffffff))
		}
		rect(dst, cx-58, y0+75, 116, 2, rgba(0xffffff, 0.6))
		rect(dst, cx-2, y0+34, 4, 84, rgb(0xeeeeee))
	default: // corde à sauter : un tapis de sol
		shadow(cx-42, y0+38, 84, 100)
		roundRect(dst, cx-42, y0+38, 84, 100, 10, rgb(0x3a6ea5))
		roundRect(dst, cx-36, y0+44, 72, 88, 8, rgb(0x4a80b8))
	}
}

// drawPrisonVanTop : le fourgon pénitentiaire garé, vu de dessus (l'avant en haut).
func drawPrisonVanTop(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y+10, 72, 118, rgba(0x000000, 0.22))
	roundRect(dst, x-60, y-110, 120, 220, 18, rgb(0xe8eaee))
	roundRect(dst, x-60, y-20, 120, 40, 4, rgb(0x5d6d7e))
	roundRect(dst, x-46, y-100, 92, 30, 8, rgb(0x2b3a4a))
	for i := 0; i < 3; i++ {
		rect(dst, x-40+float64(i)*30, y+40, 18, 50, rgba(0x2b3a4a, 0.5)) // (les grilles des fenêtres)
	}
}

// drawPrisonVanSide : le fourgon sur la route, vu de profil (fx : 1 vers la droite).
func drawPrisonVanSide(dst *ebiten.Image, x, y, fx float64) {
	ellipse(dst, x, y+2, 80, 10, rgba(0x000000, 0.25))
	roundRect(dst, x-78, y-76, 156, 68, 10, rgb(0xe8eaee))
	rect(dst, x-78, y-36, 156, 12, rgb(0x5d6d7e))
	roundRect(dst, x+fx*44-18, y-68, 34, 24, 5, rgb(0xbfe3f5))
	for i := 0; i < 3; i++ {
		rect(dst, x-fx*10-30+float64(i)*20, y-66, 12, 20, rgba(0x2b3a4a, 0.6))
	}
	for _, wx := range []float64{-46, 46} {
		circle(dst, x+wx, y-8, 14, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
	say(dst, "PRISON", x-fx*10, y-18, 14, true, 0, rgb(0x5d6d7e))
}

// prisonHUD : la case des améliorations ouvre le menu.
func (g *game) prisonHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Pris == nil || !g.sim.HasWarden() {
		return
	}
	pl := g.sim.Player
	in := sim.PrisUpZone().Has(pl.Pos)
	if in && !pl.Moving && !g.prisZoneIn && g.panel == panelNone {
		g.prisZoneIn = true
		g.openPanel(panelPrison)
	}
	if !in {
		g.prisZoneIn = false
	}
}

// drawPrisonPanel : les améliorations (points d'école), une par une ; et le bilan de la prison.
func (g *game) drawPrisonPanel(dst *ebiten.Image) {
	gs := g.sim
	w, h := math.Min(1500, scr.VW-60), 960.0
	x, y := g.panelFrame(dst, "La prison", w, h)
	held, reins, recid := gs.PrisonStats()
	sayFit(dst, tr.F("Détenus : {n}. Réinsérés : {r}. Récidivistes : {c}. Voleurs en liberté : {v}.", "n", itoa(held), "r", itoa(reins), "c", itoa(recid), "v", itoa(gs.Thieves())),
		x+w/2, y+30, 20, true, 0, w-60, rgb(0x2b3a5a))
	say(dst, "Chaque niveau retire 1 point de récidive à qui y remplit son besoin (10 niveaux au plus).", x+w/2, y+64, 18, false, 0, rgb(0x5a4a3a))
	imps := gs.PrisImps()
	if len(imps) == 0 {
		say(dst, "Rien à améliorer pour l'instant : achète d'abord des cellules ou des salles.", x+w/2, y+200, 20, false, 0, rgb(0x5a4a3a))
		return
	}
	cols := 5
	bw := (w - 60 - float64(cols-1)*12) / float64(cols)
	bh := 96.0
	for i, im := range imps {
		im := im
		bx := x + 30 + float64(i%cols)*(bw+12)
		by := y + 100 + float64(i/cols)*(bh+10)
		if by+bh > y+h-110 {
			break
		}
		l := gs.Levels["prison."+im.Key]
		name := tr.T(im.Name)
		if im.N > 0 {
			name = tr.F("{nom} n° {n}", "nom", tr.T(im.Name), "n", itoa(im.N))
		}
		roundRect(dst, bx, by, bw, bh, 14, rgb(0xf1e6d2))
		sayFit(dst, name, bx+bw/2, by+20, 17, true, 0, bw-16, rgb(0x2b3a5a))
		for k := 0; k < sim.PrisLvlMax; k++ {
			c := rgba(0x2b3a5a, 0.2)
			if k < l {
				c = rgb(0x5b7fd6)
			}
			roundRect(dst, bx+12+float64(k)*(bw-24)/10, by+36, (bw-24)/10-3, 10, 3, c)
		}
		c := gs.PrisImpCost(im.Key)
		if c == 0 {
			say(dst, "Maximum", bx+bw/2, by+72, 18, true, 0, rgb(0x2fa86b))
			continue
		}
		g.btn(dst, ptsPrice(im.Type, c), bx+10, by+52, bw-20, 38, 0x2fa86b, gs.Points(im.Type) >= c, func() {
			if gs.BuyPrisImp(im) {
				g.snd.play(sBuy)
			}
		})
	}
}

// Les places à la cantine, vues de dessus : le haut des épaules au-dessus et au-dessous de la table.
const (
	prisSeatTop = 4.0
	prisSeatBot = 136.0
)

// prisSeats : les places de la table n° k (mêmes x que la simulation).
func prisSeats(k int, r sim.Rect) []V {
	n := sim.PrisTables[k-1]
	var ss []V
	for s := 0; s < n; s++ {
		x := r.X + 40 + float64(s%(n/2))*(r.W-80)/math.Max(1, float64(n/2-1))
		if n/2 == 1 {
			x = r.C().X
		}
		y := r.Y + prisSeatTop
		if s >= n/2 {
			y = r.Y + prisSeatBot
		}
		ss = append(ss, V{X: x, Y: y})
	}
	return ss
}

// drawPrisStool : un tabouret rond fixé au sol (relié à la table par sa barre d'acier).
func drawPrisStool(dst *ebiten.Image, s V, toY float64) {
	rect(dst, s.X-3, math.Min(s.Y, toY), 6, math.Abs(toY-s.Y), rgb(0x59626c))
	circle(dst, s.X+3, s.Y+4, 21, rgba(0x000000, 0.15))
	circle(dst, s.X, s.Y, 21, rgb(0x4b535c))
	circle(dst, s.X, s.Y, 17, rgb(0x8b96a1))
	circle(dst, s.X-4, s.Y-4, 7, rgba(0xffffff, 0.22))
}

// drawPrisSteel : un plateau en acier inoxydable vu de dessus.
func drawPrisSteel(dst *ebiten.Image, x, y, w, h float64) {
	roundRect(dst, x+6, y+8, w, h, 10, rgba(0x000000, 0.16))
	roundRect(dst, x-3, y-3, w+6, h+6, 11, rgb(0x4b535c))
	roundRect(dst, x, y, w, h, 9, rgb(0xb9c2cb))
	roundRect(dst, x+8, y+6, w-16, h*0.35, 7, rgba(0xffffff, 0.25)) // le reflet
	for _, bx := range []float64{x + 12, x + w - 12} {              // les rivets
		circle(dst, bx, y+12, 2.5, rgb(0x7d8791))
		circle(dst, bx, y+h-12, 2.5, rgb(0x7d8791))
	}
}

// drawPrisTable : une table de la cantine, en acier, avec ses tabourets fixés.
func drawPrisTable(dst *ebiten.Image, k int, r sim.Rect) {
	ty, th := r.Y+30, r.H-60
	for _, s := range prisSeats(k, r) {
		to := ty
		if s.Y > ty {
			to = ty + th
		}
		drawPrisStool(dst, s, to)
	}
	drawPrisSteel(dst, r.X, ty, r.W, th)
}

// drawPrisFamilyTable : la table du parloir, un tabouret pour le détenu, deux pour sa famille.
func drawPrisFamilyTable(dst *ebiten.Image, r sim.Rect) {
	cx := r.C().X
	drawPrisStool(dst, V{X: cx, Y: r.Y + 124}, r.Y+150)
	drawPrisStool(dst, V{X: cx - 34, Y: r.Y + 226}, r.Y+200)
	drawPrisStool(dst, V{X: cx + 34, Y: r.Y + 226}, r.Y+200)
	drawPrisSteel(dst, cx-50, r.Y+150, 100, 50)
}

// prisFamilyAt : la salle des familles où l'on est.
func prisFamilyAt(at V) (sim.Rect, bool) {
	for k := 1; k <= sim.PrisFamilleN; k++ {
		r := sim.PrisFamily(k)
		if at.X >= r.X && at.X <= r.X+r.W && at.Y >= r.Y && at.Y <= r.Y+r.H {
			return r, true
		}
	}
	return sim.Rect{}, false
}

// prisPosteAt : le poste de travail où l'on est.
func prisPosteAt(at V) (sim.Rect, bool) {
	for k := 1; k <= sim.PrisPosteN; k++ {
		r := sim.PrisPoste(k)
		if at.X >= r.X-10 && at.X <= r.X+r.W+10 && at.Y >= r.Y && at.Y <= r.Y+r.H+20 {
			return r, true
		}
	}
	return sim.Rect{}, false
}

// drawPrisYard : une cour, vue de dessus : le sol de gravier, au milieu un arbre dans son
// massif, quatre bancs tournés vers lui, des plantes en pot et des massifs de fleurs aux coins.
func drawPrisYard(dst *ebiten.Image, y sim.Rect, z int) {
	roundRect(dst, y.X, y.Y, y.W, y.H, 20, rgb(0xd8c99a))
	for i := 0; i < 90; i++ { // (le gravier)
		gx := y.X + 20 + hash2(z, i, 1)*(y.W-40)
		gy := y.Y + 20 + hash2(z, i, 2)*(y.H-40)
		circle(dst, gx, gy, 2+2*hash2(z, i, 3), rgba(0xb8a878, 0.5))
	}
	c := y.C()
	// l'allée de promenade, autour de l'arbre
	var ring []V
	for k := 0; k <= 48; k++ {
		a := float64(k) / 48 * 2 * math.Pi
		ring = append(ring, V{X: c.X + math.Cos(a)*(y.W/2-150), Y: c.Y + math.Sin(a)*(y.H/2-150)})
	}
	for k := 1; k < len(ring); k++ {
		line(dst, ring[k-1].X, ring[k-1].Y, ring[k].X, ring[k].Y, 54, rgba(0xc4b383, 0.7))
	}
	// le massif du milieu et son arbre
	circle(dst, c.X+6, c.Y+8, 96, rgba(0x000000, 0.12))
	circle(dst, c.X, c.Y, 96, rgb(0xa09a8c))
	circle(dst, c.X, c.Y, 86, rgb(0x5aa548))
	for k := 0; k < 14; k++ {
		a := float64(k) * 0.45
		circle(dst, c.X+math.Cos(a)*66, c.Y+math.Sin(a)*66, 7, rgb([]uint32{0xff7aa8, 0xffd84a, 0xffffff}[k%3]))
	}
	drawTree(dst, c.X, c.Y+40, 1.15)
	// quatre bancs, tournés vers l'arbre
	bench := func(at V, vert bool) {
		w, h := 150.0, 44.0
		if vert {
			w, h = h, w
		}
		roundRect(dst, at.X-w/2+5, at.Y-h/2+7, w, h, 6, rgba(0x000000, 0.15))
		for i := 0; i < 3; i++ {
			if vert {
				rect(dst, at.X-w/2+float64(i)*15, at.Y-h/2, 12, h, rgb(0xb07a4c))
				rect(dst, at.X-w/2+float64(i)*15, at.Y-h/2, 3, h, rgb(0xc8935f))
			} else {
				rect(dst, at.X-w/2, at.Y-h/2+float64(i)*15, w, 12, rgb(0xb07a4c))
				rect(dst, at.X-w/2, at.Y-h/2+float64(i)*15, w, 3, rgb(0xc8935f))
			}
		}
		for _, k := range []float64{-1, 1} { // les pieds en fonte
			if vert {
				rect(dst, at.X-w/2-3, at.Y+k*(h/2-14)-4, w+6, 8, rgb(0x3d434b))
			} else {
				rect(dst, at.X+k*(w/2-14)-4, at.Y-h/2-3, 8, h+6, rgb(0x3d434b))
			}
		}
	}
	bench(V{X: c.X, Y: y.Y + 60}, false)
	bench(V{X: c.X, Y: y.Y + y.H - 60}, false)
	bench(V{X: y.X + 56, Y: c.Y}, true)
	bench(V{X: y.X + y.W - 56, Y: c.Y}, true)
	// aux quatre coins : un massif de fleurs, une plante en pot
	for i, q := range []V{{X: y.X + 90, Y: y.Y + 80}, {X: y.X + y.W - 90, Y: y.Y + 80}, {X: y.X + 90, Y: y.Y + y.H - 80}, {X: y.X + y.W - 90, Y: y.Y + y.H - 80}} {
		if (i+z)%2 == 0 {
			drawFlowerBed(dst, q, i+z)
		} else {
			circle(dst, q.X+5, q.Y+7, 34, rgba(0x000000, 0.15))
			circle(dst, q.X, q.Y, 34, rgb(0x9a5a3a))
			circle(dst, q.X, q.Y, 28, rgb(0x6e4a2a))
			drawBush(dst, q.X, q.Y+18, 1, i*3)
		}
	}
	for _, q := range []V{{X: c.X - 200, Y: y.Y + 60}, {X: c.X + 200, Y: y.Y + 60}, {X: c.X - 200, Y: y.Y + y.H - 60}, {X: c.X + 200, Y: y.Y + y.H - 60}} {
		circle(dst, q.X, q.Y, 20, rgb(0x9a5a3a)) // (des petits pots à côté des bancs)
		circle(dst, q.X, q.Y, 15, rgb(0x6e4a2a))
		circle(dst, q.X, q.Y-4, 14, rgb(0x4aa645))
		circle(dst, q.X-4, q.Y-8, 6, rgb(0x6cc75a))
	}
	say(dst, "COUR", c.X, y.Y+16, 20, true, 0, rgba(0x6e5a2a, 0.6))
}

// drawPrisBench : un établi vu de dessus, son panneau à outils au fond, et son outil (un par poste).
func drawPrisBench(dst *ebiten.Image, k int, r sim.Rect) {
	x, y, w := r.X+5, r.Y+8, r.W-10
	roundRect(dst, x+5, y+8, w, 62, 6, rgba(0x000000, 0.15))
	rect(dst, x, y, w, 14, rgb(0xc9a06a)) // le panneau perforé
	for i := 0.0; i < w-8; i += 10 {
		circle(dst, x+6+i, y+7, 1.4, rgb(0x8a6a44))
	}
	roundRect(dst, x, y+12, w, 54, 5, rgb(0x8a6a44))
	roundRect(dst, x+3, y+15, w-6, 48, 4, rgb(0xb88a58))
	for i := 0; i < 3; i++ { // (le fil du bois)
		line(dst, x+10, y+26+float64(i)*14, x+w-10, y+27+float64(i)*14, 1, rgba(0x8a6a44, 0.35))
	}
	cx, cy := r.C().X+20, y+38
	steel, black := rgb(0x9aa3ad), rgb(0x23262b)
	switch (k - 1) % 10 {
	case 0: // marteau
		line(dst, cx-30, cy+8, cx+10, cy-6, 5, rgb(0x7a4e2c))
		roundRect(dst, cx+4, cy-16, 14, 26, 3, black)
	case 1: // scie
		polygon(dst, []V{{X: cx - 36, Y: cy - 10}, {X: cx + 20, Y: cy - 14}, {X: cx + 20, Y: cy + 2}, {X: cx - 36, Y: cy + 4}}, steel)
		roundRect(dst, cx+18, cy-16, 18, 22, 6, rgb(0x2f8fd0))
	case 2: // perceuse
		roundRect(dst, cx-22, cy-10, 36, 18, 6, rgb(0x2f8fd0))
		rect(dst, cx+14, cy-3, 18, 4, steel)
		roundRect(dst, cx-16, cy+6, 14, 18, 3, black)
	case 3: // pince
		line(dst, cx-30, cy-6, cx+6, cy, 5, rgb(0xc0392b))
		line(dst, cx-30, cy+8, cx+6, cy, 5, rgb(0xc0392b))
		line(dst, cx+6, cy, cx+24, cy+1, 5, steel)
	case 4: // tournevis
		roundRect(dst, cx-30, cy-5, 26, 10, 4, rgb(0xf0c419))
		rect(dst, cx-4, cy-2, 34, 4, steel)
	case 5: // clé à molette
		line(dst, cx-30, cy+6, cx+12, cy-4, 6, steel)
		circle(dst, cx+16, cy-5, 9, steel)
		circle(dst, cx+20, cy-7, 4, rgb(0xb88a58))
	case 6: // étau
		roundRect(dst, cx-20, cy-12, 36, 24, 3, rgb(0x2b4f8a))
		line(dst, cx-34, cy, cx-20, cy, 4, steel)
		circle(dst, cx-34, cy, 4, steel)
	case 7: // scie circulaire
		circle(dst, cx, cy, 16, steel)
		circle(dst, cx, cy, 4, black)
		roundRect(dst, cx-4, cy-18, 30, 14, 5, rgb(0x2f8fd0))
	case 8: // mètre ruban
		roundRect(dst, cx-30, cy-10, 22, 20, 5, rgb(0xf0c419))
		rect(dst, cx-8, cy-2, 40, 5, rgb(0xf7dc6f))
	default: // pinceau et pot de peinture
		circle(dst, cx+10, cy, 13, steel)
		circle(dst, cx+10, cy, 10, rgb(0x5dade2))
		line(dst, cx-32, cy+4, cx-8, cy-2, 4, rgb(0x7a4e2c))
		roundRect(dst, cx-10, cy-6, 10, 8, 2, black)
	}
}

// prisCounsel : le bureau de la psy ou de l'assistant social (le centre, le bord du haut).
func prisCounsel(r sim.Rect) (float64, float64) { return r.C().X - 20, r.Y + 110 }

// prisCabinAt : la cabine de douche où l'on est.
func prisCabinAt(at V) (sim.Rect, bool) {
	for k := 1; k <= sim.PrisCabineN; k++ {
		r := sim.PrisCabin(k)
		if at.X >= r.X && at.X <= r.X+r.W && at.Y >= r.Y && at.Y <= r.Y+r.H+10 {
			return r, true
		}
	}
	return sim.Rect{}, false
}

// drawPrisCabin : une cabine de la salle de bain vue de dessus, d'après son image : le sol en
// damier, la douche au fond (petit carrelage, caniveau, pommeau, paroi vitrée), le lavabo et son
// miroir devant.
func drawPrisCabin(dst *ebiten.Image, r sim.Rect) {
	const sq = 22.0
	for yy := r.Y; yy < r.Y+r.H; yy += sq {
		for xx := r.X; xx < r.X+r.W; xx += sq {
			c := rgb(0xe9ecee)
			if (int((xx-r.X)/sq)+int((yy-r.Y)/sq))%2 == 0 {
				c = rgb(0xa7adb3)
			}
			rect(dst, xx, yy, math.Min(sq, r.X+r.W-xx), math.Min(sq, r.Y+r.H-yy), c)
		}
	}
	// la douche : petit carrelage, le caniveau, le pommeau au mur du fond
	sh := 88.0
	rect(dst, r.X, r.Y, r.W, sh, rgb(0xcfc8c4))
	for yy := r.Y; yy < r.Y+sh; yy += 9 {
		line(dst, r.X, yy, r.X+r.W, yy, 1, rgba(0xffffff, 0.55))
	}
	for xx := r.X; xx < r.X+r.W; xx += 9 {
		line(dst, xx, r.Y, xx, r.Y+sh, 1, rgba(0xffffff, 0.55))
	}
	rect(dst, r.C().X-28, r.Y+sh-22, 56, 8, rgb(0x8a9097))
	for xx := r.C().X - 25; xx < r.C().X+25; xx += 5 {
		rect(dst, xx, r.Y+sh-20, 2, 4, rgb(0x5a5f66))
	}
	rect(dst, r.C().X-2, r.Y+2, 4, 16, rgb(0xb0b6bc))
	circle(dst, r.C().X, r.Y+20, 9, rgb(0xc8ced4))
	circle(dst, r.C().X, r.Y+20, 6, rgb(0x9aa3ad))
	// la paroi vitrée (une porte ouverte à droite)
	rect(dst, r.X, r.Y+sh-3, r.W*0.62, 6, rgba(0xb8dcef, 0.8))
	rect(dst, r.X, r.Y+sh-3, r.W*0.62, 2, rgba(0xffffff, 0.8))
	// le lavabo, contre le mur du bas, et son miroir
	ellipse(dst, r.C().X+4, r.Y+r.H-18, 26, 18, rgb(0xffffff))
	ellipse(dst, r.C().X+4, r.Y+r.H-16, 18, 11, rgb(0xdfe6ea))
	circle(dst, r.C().X+4, r.Y+r.H-14, 2.5, rgb(0x9aa3ad))
	rect(dst, r.C().X+1, r.Y+r.H-36, 6, 8, rgb(0xb0b6bc))
	rect(dst, r.C().X-30, r.Y+r.H-4, 68, 4, rgb(0xcfe6f2))
	// les cloisons
	rect(dst, r.X, r.Y, 4, r.H, rgb(0x8a9097))
	rect(dst, r.X+r.W-4, r.Y, 4, r.H, rgb(0x8a9097))
}

// drawSleeper : un détenu qui dort dans son lit (même place que dans drawCellFurniture) : la tête
// sur l'oreiller, la couverture remontée, les bras dessus ; des « Z » qui montent.
func drawSleeper(dst *ebiten.Image, r sim.Rect, top bool, l int, lk look, t float64) {
	fy := func(y, h float64) float64 {
		if top {
			return r.Y + y
		}
		return r.Y + r.H - y - h
	}
	bx := r.X + 14
	cx := bx + 38
	hy := fy(33, 0) // (la tête, sur l'oreiller)
	circle(dst, cx, hy, 15, rgb(lk.skin))
	hd := -1.0 // (les cheveux, du côté du mur)
	if !top {
		hd = 1
	}
	ellipse(dst, cx, hy+hd*7, 15, 9, rgb(lk.hair))
	cov := uint32(0x8a8f96)
	if l >= 1 {
		cov = 0x3f6fb8
	}
	br := 1 + 0.03*math.Sin(t*1.6) // (il respire)
	cy := fy(50, 96)
	roundRect(dst, bx+4, cy, 68, 96, 8, rgb(shade32(cov, 0.85)))
	roundRect(dst, bx+8, cy+4, 60*br, 88, 8, rgb(cov))
	fold := fy(50, 14)
	rect(dst, bx+4, fold, 68, 14, rgb(shade32(cov, 1.25)))
	for _, dx := range []float64{-20, 20} { // les bras, sur la couverture
		a, b := V{X: cx + dx, Y: fold + 7}, V{X: cx + dx*0.8, Y: fy(110, 0)}
		line(dst, a.X, a.Y, b.X, b.Y, 9, rgb(lk.shirt))
		circle(dst, b.X, b.Y, 5, rgb(lk.skin))
	}
	for k := 0; k < 3; k++ { // les « Z », qui montent en grandissant puis s'effacent
		f := math.Mod(t*0.5+float64(k)/3, 1)
		z := 6 + 10*f
		x := cx + 24 + 30*f + 6*math.Sin(t*2+float64(k))
		y := hy - hd*(10+70*f) // (vers le milieu de la cellule, loin du mur)
		c := rgba(0x34495e, 0.9*(1-f))
		line(dst, x-z, y-z, x+z, y-z, 3, c)
		line(dst, x+z, y-z, x-z, y+z, 3, c)
		line(dst, x-z, y+z, x+z, y+z, 3, c)
	}
}

// counselLook : la psy (0), l'assistant social (1).
func counselLook(i int) look {
	lk := lookFrom(5000 + i*77)
	lk.woman = i == 0
	lk.long = lk.woman
	lk.shirt = []uint32{0xb07ab8, 0x5a8a6a}[i]
	return lk
}

// driverLook : un chauffeur de fourgon (blouson gris foncé, casquette).
func driverLook(k int) look {
	lk := guardLook(30 + k)
	lk.shirt, lk.badge = 0x3d4654, false
	return lk
}

// prisMachine : le distributeur de boissons chaudes, au bout du garage des fourgons (à gauche).
func prisMachine() V { return V{X: sim.PrisBay(1).X - sim.PrisGarageM + 75, Y: sim.PrisParkY + 175} }

// counselAway : la psy (0) ou l'assistant social (1) est-il libre (personne avec lui, ni en chemin) ?
// Libre, il suit sa journée (un café de temps en temps).
func (g *game) counselAway(p *sim.Place, i int) (lifeState, bool) {
	_, staff, _ := g.prisonLife(p)
	st, ok := staff[i]
	return st, ok
}

// prisonLife : les surveillants, la psy et l'assistant social, les chauffeurs des fourgons garés.
func (g *game) prisonLife(p *sim.Place) (guards, staff, drivers map[int]lifeState) {
	gs := g.sim
	lv := func(k string) int { return gs.Levels["prison."+k] }
	guards, staff, drivers = map[int]lifeState{}, map[int]lifeState{}, map[int]lifeState{}
	pause := sim.PrisPause()
	seats, faces := breakSeats(pause)
	mainMid := sim.PrisMainY() + sim.PrisMainH/2
	door := []V{{X: pause.X + 60, Y: mainMid}, {X: pause.X + 60, Y: pause.Y + 110}}
	var ps []lifePlan
	var ks []int
	for k := 1; k <= sim.PrisCellN/2; k++ {
		if lv("surveillant_"+itoa(k)) == 0 {
			continue
		}
		h := sim.PrisGuardPos(k)
		z, i := (k-1)/5, (k-1)%5
		pass := sim.PrisPass(z)
		j := (k - 1) % len(seats)
		ps = append(ps, lifePlan{home: h, homeFace: V{Y: 1}, homeT: 30, phase: float64(z*3+i/2) * 41, seated: true, seatFace: faces[j],
			toSeat: append([]V{{X: pass.C().X, Y: h.Y}, {X: pass.C().X, Y: mainMid}}, append(door, seats[j])...)})
		ks = append(ks, k)
	}
	for i := 0; i+1 < len(ps); i++ { // (deux voisins du même quartier : 1 et 2, 3 et 4, 6 et 7, 8 et 9)
		a, b := ks[i], ks[i+1]
		if b == a+1 && (a-1)/5 == (b-1)/5 && (a-1)%5%2 == 0 {
			pairUp(&ps[i], &ps[i+1], 0, false)
			i++
		}
	}
	slot := lifeSlot(ps)
	for i := range ps {
		ps[i].walkSlot = slot
		guards[ks[i]] = ps[i].at(g.t)
	}
	// la psy, l'assistant social (quand personne n'est avec eux : counselAway)
	var cs []lifePlan
	var ci []int
	for i, r := range []sim.Rect{sim.PrisPsy(), sim.PrisAS()} {
		if lv([]string{"psy", "as"}[i]) == 0 || counselBusy(p, i) {
			continue
		}
		h := V{X: r.X + r.W - 50, Y: r.Y + r.H - 60}
		j := (len(seats) - 1 - i) % len(seats)
		cs = append(cs, lifePlan{home: h, homeFace: V{Y: 1}, homeT: 150, phase: float64(i) * 90, seated: true, seatFace: faces[j],
			toSeat: append([]V{{X: h.X, Y: mainMid}}, append(door, seats[j])...)})
		ci = append(ci, i)
	}
	slot = lifeSlot(cs)
	for n := range cs {
		cs[n].walkSlot = slot
		staff[ci[n]] = cs[n].at(g.t)
	}
	// les chauffeurs des fourgons garés : ils lavent leur fourgon, bavardent, vont au distributeur
	var dp []lifePlan
	var dk []int
	m := prisMachine()
	laneY := sim.PrisParkY + 60 + 250 + 45
	for k := 1; k <= sim.PrisVanN; k++ {
		if lv("fourgon_"+itoa(k)) == 0 || p.Pris.Vans[k-1].T > 0 {
			continue
		}
		b := sim.PrisBay(k)
		cc := b.C()
		h := V{X: b.X - 70, Y: cc.Y + 30}
		spot := V{X: m.X - 40 + 40*float64((k-1)%3), Y: m.Y + 70}
		dp = append(dp, lifePlan{home: h, homeFace: V{Y: 1}, phase: float64((k-1)/2) * 59,
			wash:     []V{{X: cc.X - 90, Y: cc.Y - 60}, {X: cc.X - 90, Y: cc.Y + 55}, {X: cc.X, Y: cc.Y - 140}},
			washFace: []V{{X: 1}, {X: 1}, {Y: 1}},
			toSeat:   []V{{X: h.X, Y: laneY}, {X: spot.X, Y: laneY}, spot}, seatFace: V{Y: -1}})
		dk = append(dk, k)
	}
	for i := 0; i+1 < len(dp); i++ {
		if (dk[i]-1)/2 == (dk[i+1]-1)/2 {
			pairUp(&dp[i], &dp[i+1], laneY, true)
			i++
		}
	}
	slot = lifeSlot(dp)
	for i := range dp {
		dp[i].walkSlot = slot
		drivers[dk[i]] = dp[i].at(g.t)
	}
	return
}

// counselBusy : un prisonnier va chez la psy (0) ou l'assistant social (1), ou y est.
func counselBusy(p *sim.Place, i int) bool {
	need := []int{sim.NeedPsy, sim.NeedAS}[i]
	for _, pr := range p.Pris.Pris {
		if pr.Need == need && (pr.State == 1 || pr.State == 2) {
			return true
		}
	}
	return false
}

// wardenLook : le directeur de la prison (costume gris).
func wardenLook() look {
	lk := chiefLook()
	lk.vest, lk.shirt = 0x4a4a4a, 0x6a6a6a
	return lk
}

// wardenLife : le directeur prend aussi son café, de temps en temps : il descend entre la psy et
// l'assistant social, puis suit le grand couloir jusqu'à la salle de pause.
func (g *game) wardenLife() lifeState {
	d := sim.PrisDirector()
	h := V{X: d.C().X + 150, Y: d.Y + d.H - 50}
	if !g.sim.HasWarden() {
		return lifeState{pos: h, act: actHome}
	}
	pause := sim.PrisPause()
	seats, faces := breakSeats(pause)
	j := len(seats) - 2
	gx := sim.PrisPsy().X + sim.PrisPsy().W + 10 // (le passage entre la psy et l'assistant social)
	mainMid := sim.PrisMainY() + sim.PrisMainH/2
	pl := lifePlan{home: h, homeFace: V{Y: 1}, homeT: 260, phase: 200, seated: true, seatFace: faces[j],
		toSeat: []V{{X: gx, Y: d.Y + d.H - 10}, {X: gx, Y: mainMid}, {X: pause.X + 60, Y: mainMid}, {X: pause.X + 60, Y: pause.Y + 110}, seats[j]}}
	pl.walkSlot = lifeSlot([]lifePlan{pl})
	return pl.at(g.t)
}
