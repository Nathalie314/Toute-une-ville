package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// L'aéroport (sim/aeroport.go), vu de dessus : en bas l'entrée et la navette, le hall de l'enregistrement (six
// comptoirs, le tapis des bagages), le mur de la sûreté et ses portiques, la salle d'embarquement (six portes,
// leurs sièges, le drugstore à droite) ; derrière le mur du haut, les passerelles, les avions garés, la voie de
// circulation, la piste et la tour de contrôle.

const (
	airNavy  = 0x1f3a68
	airSky   = 0x3a8fd8
	airRed   = 0xd23a3a
	airFloor = 0xe9e6df
)

// les couleurs des compagnies (une par comptoir et par avion)
var airCompany = []uint32{0xd23a3a, 0x2f6fd0, 0x2a8a3a, 0xf0a030, 0x7a4aa0, 0x1fa8a0}

func airOwnStation(s *sim.Station) bool { return s.ID == "caisse" || s.ID == "caisse_drug" }

// aeroportLook : l'enregistrement (veste bleu marine, foulard rouge), la sûreté (chemise bleu clair, gilet jaune),
// l'embarquement (bleu marine, badge), la vendeuse du drugstore (polo vert, tablier blanc).
func aeroportLook(n int) look {
	lk := lookFrom(n)
	switch {
	case n >= 53000:
		lk.shirt, lk.pants, lk.apron = 0x2a8a3a, 0x3a3a44, 0xffffff
	case n >= 52000:
		lk.shirt, lk.pants, lk.badge = airNavy, airNavy, true
		lk.hat, lk.hatC = 2, airNavy
	case n >= 51000:
		lk.shirt, lk.pants, lk.vest, lk.badge = 0x9ac8ee, 0x2b2b33, 0xf5d020, true
	default:
		lk.shirt, lk.pants, lk.vest = airNavy, airNavy, airRed
	}
	return lk
}

// aeroportGround : la route, le parvis, la piste, le tarmac, le terminal et ses sols.
func (g *game) aeroportGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	road(dst, tl, br, sim.RoadY)
	x0, x1 := sim.AirX0, sim.AirX1
	// le parvis
	rect(dst, x0-150, sim.AirY1+26, x1-x0+300, sim.RoadY-sim.AirY1-26, rgb(0xd8d2c6))
	for x := x0 - 150; x < x1+150; x += 90 {
		line(dst, x, sim.AirY1+26, x, sim.RoadY, 1.2, rgba(0x9a948a, 0.5))
	}
	bs := sim.AirBusStop()
	roundRect(dst, bs-260, sim.RoadY-120, 520, 80, 10, rgba(0x2f6fd0, 0.18)) // (l'arrêt de la navette)
	say(dst, "Navette", bs, sim.RoadY-80, 20, true, 0, rgb(airNavy))
	// la piste, la voie de circulation, le tarmac
	ry := sim.AirRwY
	rect(dst, -400, ry-sim.AirRwH/2-60, sim.AirFullW+800, sim.AirRwH+120, rgb(0x8fbf6a))
	rect(dst, -400, ry-sim.AirRwH/2, sim.AirFullW+800, sim.AirRwH, rgb(0x4a4d52))
	for x := -300.0; x < sim.AirFullW+400; x += 220 {
		rect(dst, x, ry-5, 120, 10, rgb(0xf4f4f4))
	}
	for _, xe := range []float64{-200, sim.AirFullW + 160} { // (les seuils)
		for i := 0; i < 8; i++ {
			rect(dst, xe, ry-sim.AirRwH/2+15+float64(i)*29, 70, 16, rgb(0xf4f4f4))
		}
	}
	say(dst, "09", 60, ry, 46, true, 0, rgb(0xf4f4f4))
	say(dst, "27", sim.AirFullW-60, ry, 46, true, 0, rgb(0xf4f4f4))
	rect(dst, -400, ry+sim.AirRwH/2, sim.AirFullW+800, sim.AirTwY-ry-sim.AirRwH/2-90, rgb(0x8fbf6a))
	rect(dst, 150, sim.AirTwY-90, sim.AirW-300, sim.AirY0-sim.AirTwY+90, rgb(0xb8b6b0)) // (le tarmac)
	rect(dst, 150, sim.AirTwY-90, sim.AirW-300, 180, rgb(0x6a6d72))
	for x := 200.0; x < sim.AirW-200; x += 90 {
		rect(dst, x, sim.AirTwY-3, 50, 6, rgb(0xf5d020))
	}
	rect(dst, 220, sim.AirRwY+sim.AirRwH/2, 160, sim.AirTwY-sim.AirRwY-sim.AirRwH/2, rgb(0x6a6d72)) // (la bretelle vers la piste)
	rect(dst, sim.AirW*0.55-80, sim.AirRwY+sim.AirRwH/2, 160, sim.AirTwY-sim.AirRwY-sim.AirRwH/2, rgb(0x6a6d72))
	for k := 0; k < sim.AirGates; k++ { // (les places des avions)
		gx := sim.AirGateX(k)
		line(dst, gx, sim.AirTwY+90, gx, sim.AirY0-20, 4, rgb(0xf5d020))
		if !p.AirHasGate(k) {
			roundRect(dst, gx-200, sim.AirParkY-500, 400, 400, 20, rgba(0xffffff, 0.12))
		}
	}
	g.fretGround(dst, p)
	// la tour de contrôle
	tx, ty := 330.0, sim.AirY0-520
	ellipse(dst, tx+30, ty+70, 110, 40, rgba(0x000000, 0.2))
	circle(dst, tx, ty, 95, rgb(0xd8d4cc))
	circle(dst, tx, ty, 78, rgb(0x2b4a6a))
	circle(dst, tx, ty, 60, rgb(0x6fb4e6))
	circle(dst, tx, ty, 18, rgb(0xd8d4cc))
	line(dst, tx, ty, tx+40*math.Cos(g.t), ty+40*math.Sin(g.t), 5, rgb(0xf4f4f4)) // (le radar)
	// le terminal
	slab(dst, x0-30, sim.AirY0-30, x1-x0+60, sim.AirY1-sim.AirY0+56, 10, 12, 0xb9b2a6)
	// la salle d'embarquement : une moquette bleue
	rect(dst, x0, sim.AirY0, x1-x0, sim.AirSecY-sim.AirY0, rgb(0x5f7fa8))
	for y := sim.AirY0; y < sim.AirSecY; y += 60 {
		line(dst, x0, y, x1, y, 1, rgba(0x2a4060, 0.25))
	}
	// le drugstore : un sol blanc
	rect(dst, sim.AirShopX, sim.AirY0, x1-sim.AirShopX, sim.AirSecY-sim.AirY0, rgb(0xf4f2ee))
	rect(dst, sim.AirShopX-10, sim.AirY0, 20, 560, rgb(0xcfc7ba))
	say(dst, "DRUGSTORE", (sim.AirShopX+x1)/2, sim.AirY0+50, 30, true, 0, rgb(0x2a8a3a))
	// le hall : de grandes dalles claires
	rect(dst, x0, sim.AirSecY, x1-x0, sim.AirY1-sim.AirSecY, rgb(airFloor))
	for y := sim.AirSecY; y < sim.AirY1; y += 120 {
		for x := x0; x < x1; x += 120 {
			if (int((x-x0)/120)+int((y-sim.AirSecY)/120))%2 == 0 {
				rect(dst, x, y, 120, 120, rgb(0xdedad2))
			}
		}
	}
	// le tapis des bagages, derrière chaque rangée de comptoirs
	for _, gr := range [][2]float64{{sim.AirDeskX(0) - 160, sim.AirDeskX(2) + 160}, {sim.AirDeskX(3) - 160, sim.AirDeskX(5) + 160}} {
		rect(dst, gr[0], sim.AirDeskY-120, gr[1]-gr[0], 46, rgb(0x3a3a44))
		for x := gr[0]; x < gr[1]; x += 30 {
			line(dst, x+math.Mod(g.t*60, 30), sim.AirDeskY-118, x+math.Mod(g.t*60, 30), sim.AirDeskY-76, 1, rgba(0x8a8a94, 0.6))
		}
		rect(dst, gr[1]-10, sim.AirDeskY-180, 60, 120, rgb(0x5a5a64)) // (la trappe : les valises partent vers les avions)
	}
	for _, b := range p.Air.Belt {
		gr0, gr1 := sim.AirDeskX(0)-160, sim.AirDeskX(2)+160
		if b.X > sim.AirDeskX(3)-200 {
			gr0, gr1 = sim.AirDeskX(3)-160, sim.AirDeskX(5)+160
		}
		if b.X > gr0 && b.X < gr1-10 {
			airSuitcase(dst, b.X, sim.AirDeskY-97, 0.9, b.C)
		}
	}
	// le mur de la sûreté (ouvert aux portiques et à la sortie des arrivées)
	gaps := []float64{sim.AirExitX}
	for k := 0; k < sim.AirScans; k++ {
		gaps = append(gaps, sim.AirScanX(k))
	}
	wx := x0
	for _, gx := range sortFloats(gaps) {
		rect(dst, wx, sim.AirSecY-14, gx-70-wx, 28, rgb(0xcfc7ba))
		wx = gx + 70
	}
	rect(dst, wx, sim.AirSecY-14, x1-wx, 28, rgb(0xcfc7ba))
	// le tapis de retrait des bagages (30/12) : un anneau qui tourne, des valises dessus
	{
		c := sim.AirClaim()
		rx, ry := sim.AirClaimRX, sim.AirClaimRY
		ellipse(dst, c.X+8, c.Y+12, rx+30, ry+30, rgba(0x000000, 0.15))
		ellipse(dst, c.X, c.Y, rx+28, ry+28, rgb(0x9a9aa4))
		ellipse(dst, c.X, c.Y, rx+18, ry+18, rgb(0x3a3a44))
		ellipse(dst, c.X, c.Y, rx-22, ry-22, rgb(0xb8b4ac))
		ellipse(dst, c.X, c.Y, rx-34, ry-34, rgb(0xd8d4cc))
		for i := 0; i < 9; i++ {
			a := g.t*0.35 + float64(i)*2*math.Pi/9
			if i%3 == 2 { // (des trous : pas une valise partout)
				continue
			}
			airSuitcase(dst, c.X+(rx-2)*math.Cos(a), c.Y+(ry-2)*math.Sin(a), 0.85, []uint32{0xd23a3a, 0x2f6fd0, 0x2a8a3a, 0x7a4aa0, 0xf0a030, 0x3a3a44, 0xe05a9a, 0x1fa8a0}[(i*5)%8])
		}
		airPanel(dst, c.X, c.Y-ry-60, "Bagages", airNavy)
	}
	// l'atelier de maintenance (les réparateurs)
	fr := sim.AirFixRoom()
	rect(dst, fr.X, fr.Y, fr.W, fr.H, rgb(0xb4b0a8))
	for x := fr.X; x < fr.X+fr.W; x += 60 {
		line(dst, x, fr.Y, x, fr.Y+fr.H, 1, rgba(0x7a766e, 0.35))
	}
	rect(dst, fr.X, fr.Y-12, fr.W, 24, rgb(0xcfc7ba))
	rect(dst, fr.X-12, fr.Y-12, 24, sim.AirFixDoor().Y-60-fr.Y+12, rgb(0xcfc7ba))
	rect(dst, fr.X-12, sim.AirFixDoor().Y+60, 24, fr.Y+fr.H-sim.AirFixDoor().Y-60, rgb(0xcfc7ba))
	roundRect(dst, fr.X+fr.W-100, fr.Y+280, 80, 140, 8, rgb(0x6a5a48)) // (l'établi et ses outils)
	for i := 0; i < 2; i++ {
		rect(dst, fr.X+fr.W-88, fr.Y+310+float64(i)*55, 56, 10, rgb(0x9a9aa4))
	}
	airPanel(dst, fr.C().X, fr.Y+40, "Maintenance", 0xd07a1a)
	// les panneaux
	airPanel(dst, (sim.AirDeskX(0)+sim.AirDeskX(2))/2, sim.AirDeskY-230, "Enregistrement", airNavy)
	airPanel(dst, (sim.AirDeskX(3)+sim.AirDeskX(5))/2, sim.AirDeskY-230, "Enregistrement", airNavy)
	airPanel(dst, (sim.AirScanX(1)+sim.AirScanX(2))/2, sim.AirSecY, "Contrôle de sûreté", 0xb07a1a) // (sur le mur, entre deux portiques)
	airPanel(dst, sim.AirExitX, sim.AirSecY+70, "Sortie", 0x2a8a3a)
	airPanel(dst, sim.AirExitX, sim.AirSecY-60, "Arrivées", 0x2a8a3a)
	// les sièges des portes
	for k := 0; k < sim.AirGates; k++ {
		if !p.AirHasGate(k) {
			continue
		}
		for i := 0; i < sim.AirSeats; i++ {
			s := sim.AirSeat(k, i)
			roundRect(dst, s.X-34, s.Y-30, 68, 58, 10, rgb(0x2b3f5f))
			roundRect(dst, s.X-30, s.Y-26, 60, 26, 8, rgb(0x4a6a9a))
		}
		say(dst, tr.F("Porte {n}", "n", itoa(k+1)), sim.AirGateX(k), sim.AirY0+60, 22, true, 0, rgb(0xffffff))
	}
	// l'entrée : les portes vitrées, l'enseigne
	cx := sim.AirDoorX
	rect(dst, cx-130, sim.AirY1-8, 260, 26, rgb(0x9fc6d8))
	strokeRect(dst, cx-130, sim.AirY1-8, 260, 26, 3, rgb(airNavy))
	tw := textWidth(tr.T("AÉROPORT DE CLAIRBOURG"), 32, true) + 80
	roundRect(dst, cx-tw/2, sim.AirY1+36, tw, 56, 10, rgb(airNavy))
	say(dst, "AÉROPORT DE CLAIRBOURG", cx, sim.AirY1+64, 32, true, 0, rgb(0xffffff))
}

// airPanel : un panneau suspendu.
func airPanel(dst *ebiten.Image, x, y float64, s string, c uint32) {
	w := textWidth(tr.T(s), 20, true) + 40
	roundRect(dst, x-w/2, y-20, w, 40, 8, rgb(c))
	say(dst, s, x, y, 20, true, 0, rgb(0xffffff))
}

// airSuitcase : une valise vue de dessus.
func airSuitcase(dst *ebiten.Image, x, y, k float64, c uint32) {
	roundRect(dst, x-16*k, y-11*k, 32*k, 22*k, 5*k, rgb(c))
	rect(dst, x-3*k, y-11*k, 6*k, 22*k, rgba(0x000000, 0.25))
	rect(dst, x-8*k, y-15*k, 16*k, 5*k, rgb(0x2b2b2b))
}

func (g *game) aeroportDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	a := p.Air
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	staff := func(at, face V, n int, busy bool) {
		add(at.X, at.Y, func() {
			lk := aeroportLook(n)
			lk.woman = n%2 == 0
			if lk.woman && n < 53000 {
				lk.skirt = lk.pants
			}
			lk.armsUp = busy && math.Mod(t, 0.8) < 0.3
			drawPerson(dst, at, face, 0, false, lk, nil)
		})
	}
	// les comptoirs
	for k := 0; k < sim.AirDesks; k++ {
		if !p.AirHasDesk(k) {
			continue
		}
		k := k
		b := sim.AirDesk(k)
		add(b.C().X, b.Y+b.H, func() { airDeskDraw(dst, b, k, p.AirDeskStaffed(k)) })
		if p.AirDeskHired(k) {
			staff(sim.AirDeskBack(k), V{Y: 1}, 50000+k*31, a.Desk[k] > 0)
		}
	}
	// les portiques
	for k := 0; k < sim.AirScans; k++ {
		if !p.AirHasScan(k) {
			continue
		}
		k := k
		b := sim.AirScan(k)
		add(b.C().X, b.Y+b.H, func() { airScanDraw(dst, b, p.AirScanStaffed(k), t) })
		if p.AirScanHired(k) {
			staff(sim.AirScanAgent(k), V{X: -1}, 51000+k*37, false)
		}
	}
	// les portes : le comptoir, la passerelle, l'avion
	for k := 0; k < sim.AirGates; k++ {
		if !p.AirHasGate(k) {
			continue
		}
		k := k
		b := sim.AirGateDesk(k)
		pl := a.Planes[k]
		add(b.C().X, b.Y+b.H, func() { airGateDeskDraw(dst, b, k, pl, p.AirGateStaffed(k)) })
		if p.AirGateHired(k) {
			staff(sim.AirGateBack(k), V{Y: 1}, 52000+k*41, false)
		}
		docked := pl.State == 2 || pl.State == 3
		gx := sim.AirGateX(k)
		add(gx, sim.AirY0-1, func() { airBridge(dst, gx, docked) })
		pos, dir, alt := sim.AirPlanePos(k, pl)
		if pos.X > -4000 {
			sc := 0.75 + 0.1*float64(pl.Cap/20-1)
			add(pos.X, pos.Y+300, func() { airPlane(dst, pos, dir, alt, sc, airCompany[k%len(airCompany)]) })
			if pl.State == 3 {
				add(pos.X, pos.Y+400, func() {
					s := itoa(pl.Boarded) + " / " + itoa(pl.Cap)
					roundRect(dst, pos.X-70, pos.Y-40, 140, 40, 10, rgba(0x000000, 0.55))
					say(dst, s, pos.X, pos.Y-20, 22, true, 0, rgb(0xffffff))
				})
			}
		}
	}
	// le drugstore
	for i, it := range sim.AirShop {
		if !p.AirHasShelf(i) {
			continue
		}
		r := sim.AirShelf(i)
		it := it
		add(r.C().X, r.Y+r.H, func() { airShelfDraw(dst, r, it, p.AirStock(it), p.AirStockMax()) })
	}
	if p.AirHasReg() {
		r := sim.AirReg()
		add(r.C().X, r.Y+r.H, func() { airRegDraw(dst, r) })
		if p.AirShopHired() {
			staff(sim.AirRegBack(), V{Y: 1}, 53000+11, false)
		}
	}
	// les passagers
	for _, c := range a.Pax {
		if !c.Visible() {
			continue
		}
		c := c
		ag := c.A
		add(ag.Pos.X, ag.Pos.Y, func() {
			lk := lookFrom(ag.Look)
			lk.woman = c.Woman
			if !c.Woman {
				lk.skirt = 0
			}
			lk.sit = c.Sitting()
			lk.stool = c.Sitting()
			var carry []sim.Item
			if len(c.Got) > 0 {
				carry = c.Got[len(c.Got)-1:]
			}
			if c.Bag != 0 && !lk.sit {
				airSuitcase(dst, ag.Pos.X+26, ag.Pos.Y-6, 0.9, c.Bag)
			}
			drawPerson(dst, ag.Pos, ag.Face, ag.WalkT, ag.Moving, lk, carry)
		})
		if it := c.Shown(); it >= 0 {
			add(ag.Pos.X, ag.Pos.Y+2000, func() { airCaught(dst, ag.Pos, it) })
		}
	}
	// les pannes et les réparateurs
	for _, b := range a.Breaks {
		b := b
		at := sim.AirFixPos(b.Kind, b.K)
		add(at.X, at.Y+1500, func() { airBrokenDraw(dst, at, p.AirFixF(b.Kind, b.K), t) })
	}
	for _, f := range p.AirFixers() {
		f := f
		helped := p.AirFixerHelped(f)
		add(f.Pos.X, f.Pos.Y, func() { drawFixer(dst, f, helped, t) })
	}
	ds = g.fretDrawables(dst, p, ds)
	// la navette, la camionnette
	if a.Bus.State > 0 {
		bx := a.Bus.X
		add(bx, sim.RoadY+40, func() { airBus(dst, bx, sim.RoadY+40, t, a.Bus.State == 2) })
	}
	if a.Van > 0 {
		at := V{X: sim.AirDoorX - 700, Y: sim.RoadY + 40}
		add(at.X, at.Y, func() { airVan(dst, at) })
	}
	return ds
}

// airDeskDraw : un comptoir d'enregistrement (son écran à la couleur de la compagnie, la balance des bagages).
func airDeskDraw(dst *ebiten.Image, b sim.Rect, k int, open bool) {
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0xe8e8ec))
	roundRect(dst, b.X, b.Y, b.W, 18, 6, rgb(airCompany[k%len(airCompany)]))
	rect(dst, b.X+20, b.Y+26, 60, 34, rgb(0x2b2b33)) // (l'écran)
	if open {
		rect(dst, b.X+24, b.Y+30, 52, 26, rgb(0x6fd0ff))
	}
	rect(dst, b.X+b.W-80, b.Y+30, 60, 30, rgb(0x9a9aa4)) // (la balance)
	say(dst, tr.F("Comptoir {n}", "n", itoa(k+1)), b.C().X, b.Y+b.H+18, 15, true, 0, rgb(airNavy))
	if !open && k > 0 {
		roundRect(dst, b.C().X-40, b.Y+20, 80, 26, 6, rgba(0x000000, 0.45))
		say(dst, "Fermé", b.C().X, b.Y+33, 14, true, 0, rgb(0xffffff))
	}
}

// airScanDraw : un portique (l'arche) et le tapis à rayons X à sa gauche ; une lumière verte (ouvert) ou rouge.
func airScanDraw(dst *ebiten.Image, b sim.Rect, open bool, t float64) {
	cx := b.C().X
	rect(dst, cx-170, b.Y+10, 100, 60, rgb(0x5a5a64)) // (le tapis à rayons X)
	rect(dst, cx-150, b.Y+20, 60, 40, rgb(0x2b2b33))
	roundRect(dst, b.X, b.Y, 18, b.H, 6, rgb(0xb8b8c0))
	roundRect(dst, b.X+b.W-18, b.Y, 18, b.H, 6, rgb(0xb8b8c0))
	rect(dst, b.X, b.Y, b.W, 14, rgb(0xb8b8c0))
	c := uint32(0x3aa655)
	if !open {
		c = airRed
	}
	circle(dst, cx, b.Y+7, 6, rgb(c))
}

// airGateDeskDraw : le comptoir d'embarquement et son écran (la porte, l'heure du vol, les places).
func airGateDeskDraw(dst *ebiten.Image, b sim.Rect, k int, pl *sim.AirPlane, open bool) {
	ellipse(dst, b.C().X+5, b.Y+b.H+8, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0xe8e8ec))
	roundRect(dst, b.X, b.Y, b.W, 14, 6, rgb(airCompany[k%len(airCompany)]))
	st := "En vol"
	col := uint32(0x8a8a94)
	switch pl.State {
	case 1:
		st, col = "Atterrissage", 0xf0a030
	case 2:
		st, col = "Débarquement", 0xf0a030
	case 3:
		st, col = "Embarquement", 0x3aa655
	case 4:
		st, col = "Décollage", 0x2f6fd0
	}
	roundRect(dst, b.X-10, b.Y+b.H+6, b.W+20, 30, 8, rgb(col))
	say(dst, st, b.C().X, b.Y+b.H+21, 15, true, 0, rgb(0xffffff))
	if !open && k > 0 {
		roundRect(dst, b.C().X-40, b.Y+18, 80, 26, 6, rgba(0x000000, 0.45))
		say(dst, "Fermé", b.C().X, b.Y+31, 14, true, 0, rgb(0xffffff))
	}
}

// airBridge : la passerelle (tendue jusqu'à la porte de l'avion quand il est garé).
func airBridge(dst *ebiten.Image, gx float64, docked bool) {
	l := 140.0
	if docked {
		l = 260
	}
	rect(dst, gx-45, sim.AirY0-l, 90, l, rgb(0x9a9aa4))
	rect(dst, gx-35, sim.AirY0-l, 70, l, rgb(0xc8c8d0))
	rect(dst, gx-55, sim.AirY0-l-20, 110, 30, rgb(0x7a7a84))
}

// airPlane : un avion vu de dessus (le centre, la direction du nez, l'altitude : son ombre s'éloigne).
func airPlane(dst *ebiten.Image, c, dir V, alt, k float64, livery uint32) {
	f := V{X: dir.X, Y: dir.Y}
	r := V{X: -dir.Y, Y: dir.X}
	at := func(q V, lx, ly float64) V { // (lx : vers la droite, ly : vers le nez)
		return V{X: q.X + r.X*lx*k + f.X*ly*k, Y: q.Y + r.Y*lx*k + f.Y*ly*k}
	}
	k *= 1 + 0.5*alt
	shape := func(q V, col uint32, a float64) {
		cc := rgba(col, a)
		polygon(dst, []V{at(q, -26, 210), at(q, 26, 210), at(q, 26, -210), at(q, -26, -210)}, cc) // le fuselage
		circle(dst, at(q, 0, 210).X, at(q, 0, 210).Y, 26*k, cc)
		polygon(dst, []V{at(q, -24, 40), at(q, -250, -60), at(q, -250, -100), at(q, -24, -40)}, cc) // les ailes
		polygon(dst, []V{at(q, 24, 40), at(q, 250, -60), at(q, 250, -100), at(q, 24, -40)}, cc)
		polygon(dst, []V{at(q, -14, -170), at(q, -95, -225), at(q, -95, -245), at(q, -14, -215)}, cc) // l'empennage
		polygon(dst, []V{at(q, 14, -170), at(q, 95, -225), at(q, 95, -245), at(q, 14, -215)}, cc)
	}
	sh := V{X: c.X + 40 + alt*260, Y: c.Y + 40 + alt*260}
	shape(sh, 0x000000, 0.18*(1-0.6*alt))
	shape(c, 0xf4f6f8, 1)
	// la livrée : une bande, la dérive, les réacteurs, le cockpit
	polygon(dst, []V{at(c, -8, 200), at(c, 8, 200), at(c, 8, -230), at(c, -8, -230)}, rgb(livery))
	for _, lx := range []float64{-110, 110} {
		q := at(c, lx, 10)
		circle(dst, q.X, q.Y, 17*k, rgb(0x8a8a94))
	}
	q := at(c, 0, 222)
	circle(dst, q.X, q.Y, 12*k, rgb(0x2b3f5f))
}

// airShelfDraw : un rayon du drugstore (ses produits, ce qu'il en reste).
func airShelfDraw(dst *ebiten.Image, r sim.Rect, it sim.Item, n, max int) {
	ellipse(dst, r.C().X+4, r.Y+r.H+6, r.W*0.55, 9, rgba(0x000000, 0.18))
	roundRect(dst, r.X, r.Y, r.W, r.H, 8, rgb(0xffffff))
	strokeRect(dst, r.X, r.Y, r.W, r.H, 3, rgb(0x2a8a3a))
	shown := min(5, (n+2)/3)
	for i := 0; i < shown; i++ {
		drawItem(dst, it, r.X+24+float64(i)*38, r.Y+r.H/2, 15)
	}
	if n == 0 {
		say(dst, "Vide", r.C().X, r.Y+r.H/2, 16, true, 0, rgb(airRed))
	}
	roundRect(dst, r.X+r.W-44, r.Y-14, 44, 24, 8, rgba(0x2b2140, 0.85))
	say(dst, itoa(n), r.X+r.W-22, r.Y-2, 15, true, 0, rgb(0xffffff))
}

// airRegDraw : la caisse du drugstore.
func airRegDraw(dst *ebiten.Image, r sim.Rect) {
	ellipse(dst, r.C().X+5, r.Y+r.H+8, r.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, r.X, r.Y, r.W, r.H, 8, rgb(0x2a8a3a))
	roundRect(dst, r.X+r.W-70, r.Y-10, 50, 30, 6, rgb(0x2b2b33))
	say(dst, "Caisse", r.C().X-30, r.Y+r.H/2, 16, true, 0, rgb(0xffffff))
}

// airCaught : une saisie à la sûreté : l'objet, et la phrase.
func airCaught(dst *ebiten.Image, at V, it sim.Item) {
	s := tr.T(sim.AirSmugNames[it])
	w := textWidth(s, 16, true) + 70
	x, y := at.X, at.Y-185
	roundRect(dst, x-w/2, y-24, w, 48, 14, rgba(0xffffff, 0.95))
	strokeRect(dst, x-w/2, y-24, w, 48, 2, rgb(airRed))
	drawItem(dst, it, x-w/2+28, y, 15)
	say(dst, s, x+20, y, 16, true, 0, rgb(airRed))
}

// airBus : la navette (bleue, « NAVETTE »).
func airBus(dst *ebiten.Image, x, y, t float64, stopped bool) {
	bump := 0.0
	if !stopped {
		bump = math.Abs(math.Sin(t*14)) * 1.2
	}
	ellipse(dst, x, y+2, 170, 14, rgba(0x000000, 0.25))
	roundRect(dst, x-170, y-90-bump, 340, 82, 14, rgb(airSky))
	rect(dst, x-170, y-40-bump, 340, 12, rgb(0xffffff))
	for i := 0; i < 6; i++ {
		roundRect(dst, x-150+float64(i)*50, y-80-bump, 40, 30, 5, rgb(0xbfe3f5))
	}
	say(dst, "NAVETTE", x+40, y-22-bump, 18, true, 0, rgb(0xffffff))
	if stopped {
		rect(dst, x-130, y-80, 36, 70, rgb(0x2b3f5f)) // (la porte ouverte)
	}
	for _, wx := range []float64{-110, 110} {
		circle(dst, x+wx, y-8, 16, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 7, rgb(0xb0b0b0))
	}
}

// airVan : la camionnette de l'aéroport (elle rapporte les produits du drugstore).
func airVan(dst *ebiten.Image, at V) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+2, 80, 11, rgba(0x000000, 0.25))
	roundRect(dst, x-80, y-70, 120, 62, 8, rgb(0xffffff))
	roundRect(dst, x+38, y-52, 44, 44, 10, rgb(airNavy))
	roundRect(dst, x+50, y-46, 24, 18, 4, rgb(0xbfe3f5))
	say(dst, "AÉROPORT", x-20, y-40, 14, true, 0, rgb(airNavy))
	for _, wx := range []float64{-50, 50} {
		circle(dst, x+wx, y-8, 13, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
}

// aeroportHint : les premiers conseils.
// airBrokenDraw : une panne : de la fumée, un panneau « En panne », la barre de la réparation.
func airBrokenDraw(dst *ebiten.Image, at V, f, t float64) {
	for i := 0; i < 3; i++ {
		ph := math.Mod(t*0.7+float64(i)/3, 1)
		circle(dst, at.X-40+float64(i)*20, at.Y-60-ph*90, 12+ph*16, rgba(0x6a6a6a, 0.5*(1-ph)))
	}
	s := tr.T("En panne")
	w := textWidth(s, 18, true) + 30
	roundRect(dst, at.X-w/2, at.Y-150, w, 36, 8, rgb(0xd23a3a))
	say(dst, s, at.X, at.Y-132, 18, true, 0, rgb(0xffffff))
	if f > 0 {
		rect(dst, at.X-60, at.Y-106, 120, 12, rgba(0x000000, 0.45))
		rect(dst, at.X-60, at.Y-106, 120*f, 12, rgb(0x3aa655))
	}
}

func (g *game) aeroportHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	for _, b := range p.Air.Breaks {
		name := sim.AirBreakName(b.Kind, b.K)
		if len(p.AirFixers()) == 0 {
			return tr.F("« {zone} » est en panne : embauche un réparateur dans l'atelier de maintenance.", "zone", name), sim.AirFixSpotRect().C(), true
		}
		if b.Fixer != nil && b.Fixer.Working && !p.AirFixerHelped(b.Fixer) {
			return tr.F("« {zone} » est en panne : tiens-toi à côté du réparateur, il ira deux fois plus vite.", "zone", name), b.Fixer.Pos, true
		}
	}
	for _, id := range []string{sim.AirDeskID(0), sim.AirScanID(0), sim.AirGateID(0)} {
		for _, u := range p.Unlocks {
			if u.ID == id && !u.Done {
				if u.Zone.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
			}
		}
	}
	for _, post := range []struct {
		hired bool
		at    V
		stay  string
		goTo  string
	}{
		{p.AirDeskHired(0), sim.AirDeskBack(0), "Reste derrière le comptoir : tu enregistres les passagers.", "Des passagers attendent au comptoir 1 : va derrière, ou embauche un agent d'enregistrement."},
		{p.AirScanHired(0), sim.AirScanAgent(0), "Reste à côté du portique : tu contrôles les passagers.", "Des passagers attendent au portique 1 : va à côté, ou embauche un agent de sûreté."},
		{p.AirGateHired(0), sim.AirGateBack(0), "Reste derrière le comptoir de la porte 1 : tu fais embarquer les passagers.", "L'avion de la porte 1 embarque : va derrière son comptoir, ou embauche un agent d'embarquement."},
	} {
		if post.hired {
			continue
		}
		if pl.Pos.Dist(post.at) < 90 {
			return post.stay, V{}, false
		}
		if len(p.Air.Pax) > 0 {
			return post.goTo, post.at, true
		}
	}
	return "", V{}, false
}
