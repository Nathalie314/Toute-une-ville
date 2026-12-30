package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le commissariat : le bâtiment (bureau du commissaire, hall, bureaux), le parking des voitures
// de police, les lieutenants qui y errent ; et, dans les lieux protégés, la patrouille qui passe.

const (
	polBlue  = 0x2b4f8a
	polNavy  = 0x1c2a44
	polWhite = 0xf4f6f8
)

// copLook : la tenue des policiers (chemise bleue, pantalon marine, casquette, insigne).
func copLook(n int) look {
	lk := lookFrom(n)
	lk.shirt, lk.pants = 0x4a78c2, polNavy
	lk.hat, lk.hatC = 2, polNavy
	lk.badge = true
	lk.skirt = 0
	return lk
}

// chiefLook : le commissaire (veste marine, pas de casquette).
func chiefLook() look {
	lk := lookFrom(4242)
	lk.shirt, lk.pants, lk.vest = polNavy, polNavy, 0x3a4a6a
	lk.badge = true
	lk.hat = 0
	lk.hair = 0x9a9a9a
	return lk
}

func (g *game) policeGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	gx := p.Gate.X
	road(dst, tl, br, sim.RoadY)
	// l'allée, de la porte à la route ; de l'autre côté, l'entrée du parking
	path := rgb(0xd6d2c8)
	rect(dst, gx-90, sim.PolBldY+sim.PolBldH, 180, sim.RoadY-16-sim.PolBldY-sim.PolBldH, path)
	b1, bn := sim.PolBay(1), sim.PolBay(sim.PolCars())
	px0, px1 := b1.X-sim.PolParkM, bn.X+bn.W+sim.PolParkM
	rect(dst, (px0+px1)/2-110, sim.RoadY+150, 220, sim.PolParkY-sim.RoadY-150, rgb(0x55595e))
	// le parking des voitures de police
	slab(dst, px0, sim.PolParkY, px1-px0, sim.PolParkH, 14, 6, 0x5d6166)
	for k := 1; k <= sim.PolCars(); k++ {
		b := sim.PolBay(k)
		rect(dst, b.X-4, b.Y, 8, b.H, rgb(0xf2f2e6))
		rect(dst, b.X+b.W-4, b.Y, 8, b.H, rgb(0xf2f2e6))
		say(dst, "POLICE", b.C().X, b.Y+b.H-22, 20, true, 0, rgba(0xf2f2e6, 0.8))
		if g.sim.PolOnPatrol(k) { // la voiture est partie : où ?
			where := ""
			for s := 0; s < g.sim.PolSlots(k); s++ {
				if id := g.sim.PolPatrol(k, s); id != "" {
					if where != "" {
						where += ", "
					}
					where += tr.T(g.sim.Place(id).Name)
				}
			}
			tr.Seen(where)
			say(dst, "En patrouille", b.C().X, b.C().Y-18, 20, true, 0, rgba(0xffffff, 0.85))
			sayFit(dst, where, b.C().X, b.C().Y+14, 18, false, 0, b.W-20, rgba(0xffffff, 0.85))
		}
	}
	// la case des patrouilles (le menu des voitures)
	if g.sim.HasChief() {
		r := sim.PolPatrolZone()
		in := g.sim.Cur == p && r.Has(g.sim.Player.Pos)
		zoneBox(dst, r, in, g.t, 0x9fd3ff)
		say(dst, "PATROUILLES", r.C().X, r.C().Y-14, 22, true, 0, rgb(0xffffff))
		say(dst, "Reste ici ou clique", r.C().X, r.C().Y+20, 15, false, 0, rgba(0xffffff, 0.85))
	}
	// le bâtiment, vu de dessus : au centre le bureau du commissaire (au sommet) et le hall ;
	// à gauche les bureaux des capitaines, à droite la garde à vue
	bx, by, bw, bh := sim.PolBldX, sim.PolBldY, sim.PolBldW, sim.PolBldH
	slab(dst, bx, by, bw, bh, 8, 16, 0x7f8794)
	off, hall, wing, cells := sim.PolOffice(), sim.PolHall(), sim.PolWing(), sim.PolCells()
	rect(dst, off.X, off.Y, off.W, off.H, rgb(0xc9a477)) // parquet
	for y := off.Y; y < off.Y+off.H; y += 36 {
		rect(dst, off.X, y, off.W, 2, rgba(0x8a6a44, 0.35))
	}
	rect(dst, hall.X, hall.Y, hall.W, hall.H, rgb(0xe8ecf0)) // carrelage
	for x := hall.X; x < hall.X+hall.W; x += 60 {
		for y := hall.Y; y < hall.Y+hall.H; y += 60 {
			if int((x-hall.X)/60+(y-hall.Y)/60)%2 == 0 {
				rect(dst, x, y, math.Min(60, hall.X+hall.W-x), math.Min(60, hall.Y+hall.H-y), rgb(0xd3dbe4))
			}
		}
	}
	// les couloirs, entre les deux rangées (ils partent des portes de côté du hall)
	cy := sim.PolCorridorY()
	for _, r := range []sim.Rect{{X: wing.X - 10, Y: cy, W: wing.W + sim.PolGap + 10, H: sim.PolCorH}, {X: hall.X + hall.W, Y: cy, W: sim.PolPause().X - hall.X - hall.W + 10, H: sim.PolCorH}} { // (jusqu'à la salle de pause)
		rect(dst, r.X, r.Y+20, r.W, r.H-40, rgb(0xd9d6ce))
		for x := r.X; x < r.X+r.W; x += 80 {
			rect(dst, x, r.Y+r.H/2-2, 40, 4, rgba(0xb8b4aa, 0.8))
		}
	}
	breakFloor(dst, sim.PolPause()) // la salle de pause (7/12, offerte)
	if g.sim.HasChief() {           // le distributeur du parking, pour les lieutenants
		m := polMachine()
		vendingMachine(dst, m.X, m.Y, g.t)
	}
	for n := 1; n <= sim.PolOffices(); n++ { // les bureaux : moquette (grisée tant qu'ils ne sont pas construits)
		r := sim.PolCapOffice(n)
		c := rgb(0x9aa8bd)
		if !g.sim.PolOfficeOwned(n) {
			c = rgba(0x9aa8bd, 0.35)
		}
		rect(dst, r.X, r.Y, r.W, r.H, c)
	}
	for n := 1; n <= sim.PolCellN; n++ { // les cellules : du béton
		r := sim.PolCell(n)
		c := rgb(0xb8b4aa)
		if g.sim.Levels["commissariat.cellule_"+itoa(n)] == 0 {
			c = rgba(0xb8b4aa, 0.35)
		}
		rect(dst, r.X, r.Y, r.W, r.H, c)
	}
	// les murs (avec leurs portes)
	wall := rgb(0x4a505a)
	for _, x := range []float64{off.X - sim.PolGap/2, off.X + off.W + sim.PolGap/2} { // (une porte sur chaque couloir)
		rect(dst, x-14, by+40, 28, cy+20-by-40, wall)
		rect(dst, x-14, cy+sim.PolCorH-20, 28, by+bh-40-(cy+sim.PolCorH-20), wall)
	}
	rect(dst, off.X, off.Y+off.H+6, off.W/2-70, 10, wall)
	rect(dst, off.X+off.W/2+70, off.Y+off.H+6, off.W/2-70, 10, wall)
	say(dst, "BUREAU DU COMMISSAIRE", off.C().X, off.Y+24, 20, true, 0, rgba(0x4a3a22, 0.75))
	say(dst, "HALL", hall.C().X, hall.Y+24, 20, true, 0, rgba(0x2b3a5a, 0.7))
	say(dst, "BUREAUX DES CAPITAINES", wing.C().X, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	say(dst, "GARDE À VUE", cells.C().X, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	// la case de la vidéosurveillance (le menu des capitaines)
	if g.sim.HasChief() {
		r := sim.PolVideoZone()
		in := g.sim.Cur == p && r.Has(g.sim.Player.Pos)
		zoneBox(dst, r, in, g.t, 0x9fd3ff)
		say(dst, "VIDÉOSURVEILLANCE", r.C().X, r.C().Y-14, 18, true, 0, rgb(0x2b3a5a))
		say(dst, "Reste ici", r.C().X, r.C().Y+18, 15, false, 0, rgba(0x2b3a5a, 0.85))
	}
	// la façade : la porte, et l'enseigne bleue
	dx := sim.PolDoor().X
	rect(dst, dx-80, by+bh-6, 160, 22, rgb(0xd6d2c8))
	tw := textWidth("COMMISSARIAT", 26, true) + 60
	roundRect(dst, dx-tw/2, by+bh+26, tw, 42, 10, rgb(polBlue))
	say(dst, "COMMISSARIAT", dx, by+bh+47, 26, true, 0, rgb(0xffffff))
}

// captainLook : un capitaine (chemise bleu marine, casquette, insigne).
func captainLook(n int) look {
	lk := copLook(900 + 37*n)
	lk.shirt = 0x2b4f8a
	lk.vest = 0x1c2a44
	return lk
}

// policeDrawables : le mobilier, le commissaire, les capitaines, la garde à vue, les voitures
// garées, les lieutenants.
func (g *game) policeDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	off, hall := sim.PolOffice(), sim.PolHall()
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	breakFurniture(dst, sim.PolPause(), t, add)
	caps, cops := g.policeLife(p)
	chief := g.chiefLife()
	if g.sim.HasChief() && chief.act != actHome { // (le commissaire en pause café)
		add(chief.pos.X, chief.pos.Y, func() { drawLifer(dst, chief, chiefLook(), t, 90, false) })
	}
	// le bureau du commissaire, au fond de la pièce (sa case est à droite)
	dx, dy := off.C().X-40, off.Y+120
	ds = append(ds, drawable{x: dx, y: dy + 200, fn: func() {
		o := officeDesk{kind: offCommissaire, cx: dx, top: dy, guests: 2, t: t}
		o.w, o.h = officeSize(o.kind)
		if g.sim.HasChief() && chief.act == actHome {
			lk := chiefLook()
			o.sitter = &lk
		}
		drawOffice(dst, o)
	}})
	ds = append(ds, drawable{x: dx, y: dy - 5, fn: func() {
		emergencySign(dst, off.X+off.W-100, off.Y+50, "17", polBlue) // (le numéro de la police)
		fx := off.X + 40                                             // le drapeau
		rect(dst, fx, off.Y+60, 5, 150, rgb(0x9a9a9a))
		rect(dst, fx+5, off.Y+64, 26, 46, rgb(0x2045a8))
		rect(dst, fx+31, off.Y+64, 26, 46, rgb(0xffffff))
		rect(dst, fx+57, off.Y+64, 26, 46, rgb(0xd9342b))
	}})
	// le hall : le comptoir d'accueil, deux plantes vertes
	hx := hall.C().X
	ay := sim.PolCorridorY() + sim.PolCorH - hall.Y + 30 // (sous le passage d'un couloir à l'autre)
	ds = append(ds, drawable{x: hx, y: hall.Y + ay + 70, fn: func() {
		roundRect(dst, hx-200, hall.Y+ay, 400, 70, 10, rgb(0x7a8ca8))
		rect(dst, hx-190, hall.Y+ay+6, 380, 12, rgb(0x9fb0c8))
		say(dst, "ACCUEIL", hx, hall.Y+ay+45, 20, true, 0, rgb(0xffffff))
	}})
	for _, x := range []float64{hall.X + 50, hall.X + hall.W - 50} {
		x := x
		ds = append(ds, drawable{x: x, y: hall.Y + hall.H - 30, fn: func() {
			roundRect(dst, x-20, hall.Y+hall.H-70, 40, 40, 6, rgb(0xa0522d))
			circle(dst, x, hall.Y+hall.H-90, 30, rgb(0x3f8f3a))
			circle(dst, x-12, hall.Y+hall.H-104, 18, rgb(0x52a84a))
		}})
	}
	// les bureaux des capitaines : un bureau, trois écrans ; le capitaine ; ce qu'il surveille
	for n := 1; n <= sim.PolOffices(); n++ {
		n, r := n, sim.PolCapOffice(n)
		if !g.sim.PolOfficeOwned(n) {
			continue
		}
		cx, cy := r.C().X, r.Y+120
		ds = append(ds, drawable{x: cx, y: cy + 130, fn: func() {
			o := officeDesk{kind: offCapitaine, cx: cx, top: cy, t: t, up: (n-1)%2 == 1} // (rangée du bas : face à la porte, en haut)
			if o.up {
				o.top = r.Y + 96
			}
			o.w, o.h = officeSize(o.kind)
			for k := -1; k <= 1; k++ { // les écrans de la vidéosurveillance
				c := uint32(0x3a5a4a)
				if g.sim.PolWatching(n) && g.sim.PolCamera(n) != "" {
					c = 0x5fae8a
					if math.Mod(t*0.7+float64(k+n), 3) < 0.15 {
						c = 0x9fe0c0
					}
				}
				o.screen = append(o.screen, c)
			}
			if g.sim.PolCaptain(n) && caps[n].act == actHome {
				lk := captainLook(n)
				o.sitter = &lk
			}
			drawOffice(dst, o)
		}})
		if st, ok := caps[n]; ok && st.act != actHome { // (en pause café)
			ds = append(ds, drawable{x: st.pos.X, y: st.pos.Y, fn: func() { drawLifer(dst, st, captainLook(n), t, n, false) }})
		}
		ds = append(ds, drawable{x: cx, y: cy - 5, fn: func() {
			lbl := tr.F("Bureau n° {n}", "n", itoa(n))
			if id := g.sim.PolCamera(n); id != "" && g.sim.PolCaptain(n) {
				lbl = tr.F("{lieu} : {p} %", "lieu", tr.T(mapNames[id]), "p", itoa(int(math.Round(100*g.sim.CatchChance(n)))))
			}
			tr.Seen(lbl)
			sayFit(dst, lbl, cx, r.Y+22, 16, true, 0, r.W-20, rgb(0xffffff))
		}})
	}
	// la garde à vue : des barreaux ; dedans, le voleur arrêté (un par cellule)
	for n := 1; n <= sim.PolCellN; n++ {
		n, r := n, sim.PolCell(n)
		if g.sim.Levels["commissariat.cellule_"+itoa(n)] == 0 {
			continue
		}
		if c := g.sim.CustodyIn(n); c != nil {
			// le temps qu'il lui reste ; « interrogé » quand le commissaire l'a vu
			lbl := tr.F("encore {t}", "t", clock(c.Left))
			tr.Seen(lbl)
			ly := r.Y + 20 // (au fond de la cellule, contre le mur, au-dessus du voleur)
			if n > 5 {
				ly = r.Y + 150 // (sous les barreaux)
			}
			asked := c.Asked
			ds = append(ds, drawable{x: r.C().X, y: r.Y + r.H + 1, fn: func() {
				h := 32.0
				if asked {
					h = 58
				}
				rect(dst, r.C().X-75, ly-16, 150, h, rgba(0x1b2230, 0.8))
				sayFit(dst, lbl, r.C().X, ly, 18, true, 0, 140, rgb(0xffd166))
				if asked {
					sayFit(dst, tr.T("interrogé"), r.C().X, ly+26, 16, false, 0, 140, rgb(0x9fe0a0))
				}
			}})
			rb := &sim.Robber{Pos: sim.CustodySpot(n), Face: V{Y: 1}, Look: 31 * n}
			if c.Ask > 0 { // il est chez le commissaire (ou en chemin)
				var talk bool
				rb.Pos, rb.Face, rb.Moving, talk = sim.InterroPos(n, c.Ask)
				rb.WalkT = c.Ask * 6
				if talk {
					tt := c.Ask
					ds = append(ds, drawable{x: rb.Pos.X, y: rb.Pos.Y + 3000, fn: func() { drawInterroBubbles(dst, rb.Pos, tt) }})
				}
			}
			dy := rb.Pos.Y
			if rb.Pos == sim.InterroSeat() {
				dy += 300 // (assis : devant le bureau du commissaire, qui se dessine avec ses fauteuils)
			}
			ds = append(ds, drawable{x: rb.Pos.X, y: dy, fn: func() { drawRobber(dst, rb, t) }})
		}
		top := n <= 5 // (les barreaux du côté du couloir)
		ds = append(ds, drawable{x: r.C().X, y: r.Y + r.H, fn: func() {
			by := r.Y + r.H - 120
			if !top {
				by = r.Y
			}
			for x := r.X + 8; x < r.X+r.W; x += 22 {
				rect(dst, x, by, 5, 120, rgb(0x3a3f47))
			}
			rect(dst, r.X, by-4, r.W, 8, rgb(0x3a3f47))
		}})
	}
	ds = g.escortDrawables(dst, ds)
	// les voitures garées (achetées, pas en patrouille)
	for k := 1; k <= sim.PolCars(); k++ {
		if !g.sim.PolCarOwned(k) || g.sim.PolOnPatrol(k) {
			continue
		}
		b := sim.PolBay(k)
		c := b.C()
		ds = append(ds, drawable{x: c.X, y: c.Y + 90, fn: func() { drawPoliceCarTop(dst, c.X, c.Y, false, t) }})
	}
	// les lieutenants sans patrouille : ils sifflotent, bavardent, lavent leur voiture, prennent un café
	for k, st := range cops {
		k, st := k, st
		lk := copLook(p.Pol.Cops[k-1].Look)
		ds = append(ds, drawable{x: st.pos.X, y: st.pos.Y, fn: func() { drawLifer(dst, st, lk, t, k, true) }})
	}
	return ds
}

// polMachine : le distributeur de boissons chaudes, au bout du parking (à droite ; 30/12 : la case des patrouilles a
// pris sa place à gauche).
func polMachine() V {
	bn := sim.PolBay(sim.PolCars())
	return V{X: bn.X + bn.W + sim.PolParkM - 75, Y: sim.PolParkY + 175}
}

// policeLife : où sont les capitaines (une pause café de temps en temps : la vidéosurveillance tourne
// toute seule) et les lieutenants sans patrouille, et ce qu'ils font.
func (g *game) policeLife(p *sim.Place) (caps, cops map[int]lifeState) {
	caps, cops = map[int]lifeState{}, map[int]lifeState{}
	pause := sim.PolPause()
	seats, faces := breakSeats(pause)
	corMid := sim.PolCorridorY() + sim.PolCorH/2
	var cp []lifePlan
	var cn []int
	for n := 1; n <= sim.PolOffices(); n++ {
		if !g.sim.PolOfficeOwned(n) || !g.sim.PolCaptain(n) {
			continue
		}
		r := sim.PolCapOffice(n)
		h := V{X: r.X + r.W - 50, Y: r.C().Y}
		j := (n - 1) % len(seats)
		cp = append(cp, lifePlan{home: h, homeFace: V{X: -1}, homeT: 200, seated: true, seatFace: faces[j], phase: float64(n) * 61,
			toSeat: []V{{X: h.X, Y: corMid}, {X: pause.X + 70, Y: corMid}, seats[j]}})
		cn = append(cn, n)
	}
	slot := lifeSlot(cp)
	for i := range cp {
		cp[i].walkSlot = slot
		caps[cn[i]] = cp[i].at(g.t)
	}
	var lp []lifePlan
	var ln []int
	m := polMachine()
	laneY := sim.PolParkY + 60 + 250 + 45
	for k := 1; k <= sim.PolCars() && k <= len(p.Pol.Cops); k++ {
		c := p.Pol.Cops[k-1]
		if c == nil || c.InCar {
			continue
		}
		b := sim.PolBay(k)
		cc := b.C()
		h := V{X: b.X - 70, Y: cc.Y + 30}
		spot := V{X: m.X - 40 + 40*float64((k-1)%3), Y: m.Y + 70}
		lp = append(lp, lifePlan{home: h, homeFace: V{Y: 1}, phase: float64((k-1)/2) * 53,
			wash:     []V{{X: cc.X - 88, Y: cc.Y - 55}, {X: cc.X - 88, Y: cc.Y + 50}, {X: cc.X, Y: cc.Y + 128}},
			washFace: []V{{X: 1}, {X: 1}, {Y: -1}},
			toSeat:   []V{{X: h.X, Y: laneY}, {X: spot.X, Y: laneY}, spot}, seatFace: V{Y: -1}})
		ln = append(ln, k)
	}
	for i := 0; i+1 < len(lp); i++ { // (deux voisins : 1 et 2, 3 et 4…)
		if (ln[i]-1)/2 == (ln[i+1]-1)/2 {
			pairUp(&lp[i], &lp[i+1], laneY, true)
			i++
		}
	}
	slot = lifeSlot(lp)
	for i := range lp {
		lp[i].walkSlot = slot
		cops[ln[i]] = lp[i].at(g.t)
	}
	return
}

// drawPoliceCarTop : une voiture de police vue de dessus (garée, l'avant en haut ; down : vers le bas).
func drawPoliceCarTop(dst *ebiten.Image, x, y float64, down bool, t float64) {
	f := -1.0
	if down {
		f = 1
	}
	ellipse(dst, x+6, y+10, 70, 110, rgba(0x000000, 0.22))
	roundRect(dst, x-58, y-100, 116, 200, 26, rgb(polWhite))
	roundRect(dst, x-58, y-28, 116, 56, 6, rgb(polBlue)) // (la bande bleue)
	// le pare-brise (devant) et la lunette (derrière)
	roundRect(dst, x-44, y+f*62-14, 88, 28, 8, rgb(0x2b3a4a))
	roundRect(dst, x-40, y-f*66-10, 80, 20, 8, rgb(0x2b3a4a))
	// la rampe de gyrophares, qui clignote
	on := math.Mod(t*3, 1) < 0.5
	l, r := uint32(0xd9342b), uint32(0x2b6cff)
	if on {
		l, r = r, l
	}
	roundRect(dst, x-36, y-8, 36, 16, 4, rgb(l))
	roundRect(dst, x, y-8, 36, 16, 4, rgb(r))
	// les phares
	circle(dst, x-40, y+f*96, 7, rgb(0xfff3b0))
	circle(dst, x+40, y+f*96, 7, rgb(0xfff3b0))
}

// drawPoliceCarSide : la voiture de police vue de profil, sur la route (fx : 1 vers la droite).
func drawPoliceCarSide(dst *ebiten.Image, x, y, fx, t float64) {
	ellipse(dst, x, y+2, 66, 10, rgba(0x000000, 0.25))
	roundRect(dst, x-64, y-40, 128, 32, 12, rgb(polWhite))
	rect(dst, x-64, y-30, 128, 12, rgb(polBlue))
	roundRect(dst, x-36-fx*6, y-66, 66, 30, 12, rgb(polWhite))
	roundRect(dst, x-30-fx*6, y-61, 26, 20, 5, rgb(0xbfe3f5))
	roundRect(dst, x+0-fx*6, y-61, 26, 20, 5, rgb(0xbfe3f5))
	on := math.Mod(t*3, 1) < 0.5
	l, r := uint32(0xd9342b), uint32(0x2b6cff)
	if on {
		l, r = r, l
	}
	roundRect(dst, x-22-fx*6, y-76, 20, 11, 3, rgb(l))
	roundRect(dst, x-fx*6, y-76, 20, 11, 3, rgb(r))
	circle(dst, x+fx*60, y-26, 5, rgb(0xfff3b0))
	circle(dst, x-fx*61, y-26, 4, rgb(0xe74c3c))
	for _, wx := range []float64{-36, 36} {
		circle(dst, x+wx, y-8, 13, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
}

// patrolAt : captures d'écran (CAPPATROL=0.5) : où en est la voiture de patrouille (−1 : l'heure).
var patrolAt = -1.0

// patrolDrawables : dans un lieu protégé, la voiture de police passe de temps en temps.
func (g *game) patrolDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	if p.Pol != nil || !g.sim.Patrolled(p.ID) {
		return ds
	}
	span := p.MaxX() - p.MinX() + 400
	if p.ID == "port" {
		span = p.H - p.Top + 400
	}
	cross := span / 450    // (elle roule à 450 par seconde)
	period := cross + 20.0 // (et repasse 20 s après)
	h := 0.0
	for _, c := range p.ID {
		h += float64(c) * 1.7
	}
	ph := math.Mod(g.t+h, period)
	if patrolAt >= 0 { // (captures d'écran : la voiture à cet endroit de son passage)
		ph = patrolAt * cross
	}
	if ph > cross {
		return ds
	}
	k := ph / cross
	n := int(math.Floor((g.t + h) / period)) // (un passage sur deux dans l'autre sens)
	t := g.t
	if p.ID == "port" { // la route du port est verticale
		y0, y1 := p.Top-200, p.H+200
		if n%2 == 0 {
			y := y0 + (y1-y0)*k
			ds = append(ds, drawable{x: sim.PortLaneS, y: y + 100, fn: func() { drawPoliceCarTop(dst, sim.PortLaneS, y, true, t) }})
		} else {
			y := y1 - (y1-y0)*k
			ds = append(ds, drawable{x: sim.PortLaneN, y: y + 100, fn: func() { drawPoliceCarTop(dst, sim.PortLaneN, y, false, t) }})
		}
		return ds
	}
	x0, x1 := p.MinX()-200, p.MaxX()+200
	if n%2 == 0 { // vers la droite, sur la voie du bas
		x := x0 + (x1-x0)*k
		ds = append(ds, drawable{x: x, y: sim.RoadY + 130, fn: func() { drawPoliceCarSide(dst, x, sim.RoadY+130, 1, t) }})
	} else {
		x := x1 - (x1-x0)*k
		ds = append(ds, drawable{x: x, y: sim.RoadY + 60, fn: func() { drawPoliceCarSide(dst, x, sim.RoadY+60, -1, t) }})
	}
	return ds
}

// ptsPrice : un prix en points d'école (« 10 pts Université »).
func ptsPrice(t string, n int) string {
	for i, pt := range sim.PointTypes {
		if pt == t {
			return tr.F("{n} pts {niveau}", "n", itoa(n), "niveau", tr.T(sim.LevelName(i)))
		}
	}
	return itoa(n)
}

// drawInterroBubbles : l'interrogatoire. Le voleur parle (« bla bla », au-dessus de sa tête) ;
// de temps en temps, c'est le commissaire qui le questionne.
func drawInterroBubbles(dst *ebiten.Image, seat V, tt float64) {
	off := sim.PolOffice()
	chief := V{X: off.C().X - 40, Y: off.Y + 120 - 6}
	if math.Mod(tt, 7) < 2.2 { // le commissaire : « ? »
		speechBubble(dst, chief.X-100, chief.Y-30, "?", 0x2b3a5a)
		return
	}
	dots := []string{"bla", "bla bla", "bla bla bla"}[int(tt*1.5)%3]
	speechBubble(dst, seat.X+20, seat.Y-120, dots, 0x3a3a3a)
}

// speechBubble : une bulle blanche, sa pointe vers le bas à gauche, un petit texte dedans.
func speechBubble(dst *ebiten.Image, x, y float64, txt string, col uint32) {
	txt = tr.T(txt)
	w := math.Max(54, textWidth(txt, 18, true)+30)
	polygon(dst, []V{{X: x - w/2 + 16, Y: y + 18}, {X: x - w/2 + 34, Y: y + 18}, {X: x - w/2 + 8, Y: y + 36}}, rgb(0xffffff))
	roundRect(dst, x-w/2-2, y-20, w+4, 42, 14, rgba(0x000000, 0.25))
	roundRect(dst, x-w/2, y-18, w, 38, 13, rgb(0xffffff))
	say(dst, txt, x, y+1, 18, true, 0, rgb(col))
}

// thoughtBubble : une bulle de pensée au-dessus de la tête (hx, hy) : un nuage, à droite, et de petites bulles
// qui descendent vers la tête.
func thoughtBubble(dst *ebiten.Image, hx, hy float64, txt string, col uint32) {
	txt = tr.T(txt)
	w := math.Max(60, textWidth(txt, 18, true)+40)
	x, y := hx+w/2-30, hy-75
	for k, r := range []float64{6, 9, 12} {
		circle(dst, hx+float64(k)*8, y+70-float64(k)*16, r, rgb(0xffffff))
	}
	for k := 0.0; k <= 1; k += 1.0 / math.Max(2, math.Round(w/70)) { // (le bord en festons)
		circle(dst, x-w/2+18+k*(w-36), y-18, 18, rgb(0xffffff))
		circle(dst, x-w/2+18+k*(w-36), y+20, 18, rgb(0xffffff))
	}
	roundRect(dst, x-w/2, y-24, w, 50, 22, rgb(0xffffff))
	say(dst, txt, x, y+1, 18, true, 0, rgb(col))
}

// chiefLife : le commissaire prend aussi son café, de temps en temps (jamais pendant un
// interrogatoire : il reste à son bureau).
func (g *game) chiefLife() lifeState {
	off, hall := sim.PolOffice(), sim.PolHall()
	h := V{X: off.C().X + 130, Y: off.Y + off.H - 50}
	if !g.sim.HasChief() || g.sim.Interrogation() != nil {
		return lifeState{pos: h, act: actHome}
	}
	seats, faces := breakSeats(sim.PolPause())
	j := len(seats) - 1
	corMid := sim.PolCorridorY() + sim.PolCorH/2
	pl := lifePlan{home: h, homeFace: V{Y: 1}, homeT: 260, phase: 140, seated: true, seatFace: faces[j],
		toSeat: []V{{X: off.C().X, Y: off.Y + off.H - 20}, {X: off.C().X, Y: hall.Y + 60}, {X: hall.X + hall.W - 30, Y: corMid},
			{X: sim.PolPause().X + 70, Y: corMid}, seats[j]}}
	pl.walkSlot = lifeSlot([]lifePlan{pl})
	return pl.at(g.t)
}

// escortDrawables : le fourgon de la prison vient chercher un voleur interrogé (7/12) : il s'arrête
// devant le commissariat, un surveillant va le chercher dans sa cellule, l'escorte jusqu'au fourgon,
// qui repart. Tout se déduit du temps écoulé depuis le départ du fourgon (rien de sauvegardé en plus).
func (g *game) escortDrawables(dst *ebiten.Image, ds []drawable) []drawable {
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	els, cells := g.sim.Escorts()
	for i, el := range els {
		n := cells[i]
		arrive, atCell, out, inVan, gone := sim.EscortTimes(n)
		if el < sim.EscortDepart || el >= gone {
			continue
		}
		// le fourgon : il arrive par la gauche, s'arrête devant la porte, repart vers la droite
		van := sim.EscortVan()
		x := van.X
		switch {
		case el < arrive:
			f := 1 - (el-sim.EscortDepart)/sim.EscortDrive
			x -= 1800 * f * f
		case el > inVan+1:
			f := (el - inVan - 1) / sim.EscortDrive
			x += 1800 * f * f
		}
		vy := van.Y
		add(x, vy+20, func() { drawPrisonVanSide(dst, x, vy, 1) })
		// le voleur : dans sa cellule jusqu'à ce que le surveillant ouvre
		L := 0.0
		ps := sim.EscortPath(n)
		for k := 1; k < len(ps); k++ {
			L += ps[k].Sub(ps[k-1]).Len()
		}
		rb := &sim.Robber{Pos: sim.CustodySpot(n), Face: V{Y: 1}, Look: 31 * n}
		if el >= out {
			d := math.Min(L, (el-out)*sim.EscortSpeed)
			rb.Pos, rb.Face = sim.EscortAt(n, d)
			rb.Moving, rb.WalkT = d < L, el*6
		}
		if el < inVan {
			r := *rb
			add(r.Pos.X, r.Pos.Y, func() { drawRobber(dst, &r, t) })
		}
		// le surveillant
		if el < arrive || el >= inVan {
			continue
		}
		var pos, face V
		moving := true
		lead := 70.0 // (il marche devant le voleur)
		switch {
		case el < arrive+1: // il descend du fourgon
			pos, face = sim.EscortAt(n, L)
			face, moving = V{Y: -1}, false
		case el < atCell: // vers la cellule
			d := math.Max(lead, L-(el-arrive-1)*sim.EscortSpeed)
			pos, face = sim.EscortAt(n, d)
			face = face.Mul(-1)
		case el < out: // il ouvre la cellule
			pos, _ = sim.EscortAt(n, lead)
			face, moving = sim.CustodySpot(n).Sub(pos), false
			if l := face.Len(); l > 0 {
				face = face.Mul(1 / l)
			}
		default: // vers le fourgon, devant le voleur
			d := math.Min(L, (el-out)*sim.EscortSpeed+lead)
			pos, face = sim.EscortAt(n, d)
			moving = d < L
		}
		lk := guardLook(70 + n)
		add(pos.X, pos.Y, func() { drawPerson(dst, pos, face, el*6, moving, lk, nil) })
	}
	return ds
}
