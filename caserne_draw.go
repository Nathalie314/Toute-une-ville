package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La caserne de pompiers (le commandant en haut au centre, la prévention à gauche, le garage des
// camions à droite) ; et, dans un lieu qui brûle, les flammes, la fumée, les camions qui arrosent.

const fireRed = 0xd62d20

// firemanLook : un pompier (veste rouge, casque jaune).
func firemanLook(n int) look {
	lk := lookFrom(900 + n*31)
	lk.shirt, lk.pants, lk.hat, lk.hatC = fireRed, 0x2b2b33, 2, 0xf5c518
	lk.skirt = 0
	return lk
}

func (g *game) caserneGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	gs := g.sim
	road(dst, tl, br, sim.RoadY)
	bx, by, bw, bh := sim.CasBldX, sim.CasBldY, sim.CasBldW, sim.CasBldH
	door := V{X: sim.CasHall().C().X, Y: by + bh}
	rect(dst, door.X-90, door.Y, 180, sim.RoadY-16-door.Y, rgb(0xd6d2c8))
	gar := sim.CasGarage()
	rect(dst, gar.X, by+bh, gar.W, sim.RoadY-16-by-bh, rgb(0x6a6e73)) // (la sortie des camions, jusqu'à la route)
	slab(dst, bx, by, bw, bh, 8, 16, 0xa0453a)
	c, h := sim.CasChief(), sim.CasHall()
	rect(dst, c.X, c.Y, c.W, c.H, rgb(0xc9a477))
	for y := c.Y; y < c.Y+c.H; y += 36 {
		rect(dst, c.X, y, c.W, 2, rgba(0x8a6a44, 0.35))
	}
	rect(dst, h.X, h.Y, h.W, h.H, rgb(0xe8ecf0))
	say(dst, "COMMANDANT", c.C().X, c.Y+24, 20, true, 0, rgba(0x4a3a22, 0.75))
	say(dst, "HALL", h.C().X, h.Y+24, 20, true, 0, rgba(0x2b3a5a, 0.7))
	// la prévention : un couloir, six bureaux
	cy := sim.CasCorridorY()
	o1 := sim.CasOffice(1)
	left := sim.CasOffice(sim.CasOffN)
	rect(dst, left.X-10, cy+20, o1.X+o1.W-left.X+sim.CasGap+10, sim.CasCorH-40, rgb(0xd9d6ce))
	say(dst, "PRÉVENTION", (left.X+o1.X+o1.W)/2, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	for n := 1; n <= sim.CasOffN; n++ {
		r := sim.CasOffice(n)
		col := rgb(0x9aa8bd)
		if gs.Levels["caserne.bureau_"+itoa(n)] == 0 {
			col = rgba(0x9aa8bd, 0.35)
		}
		rect(dst, r.X, r.Y, r.W, r.H, col)
	}
	// le garage
	rect(dst, gar.X, gar.Y, gar.W, gar.H, rgb(0x8a8e93))
	// la salle de pause (7/12, offerte), à droite du garage ; sa porte donne sur l'allée des pompiers
	pz := sim.CasPause()
	breakFloor(dst, pz)
	rect(dst, gar.X+gar.W, sim.CasLaneY()-70, sim.CasGap, 140, rgb(0xe6d3b3))
	say(dst, "ACTION", gar.C().X, by+28, 20, true, 0, rgba(0xffffff, 0.85))
	for k := 1; k <= sim.CasTruckN; k++ {
		b := sim.CasBay(k)
		rect(dst, b.X-4, b.Y, 6, b.H, rgb(0xf5c518))
		rect(dst, b.X+b.W-2, b.Y, 6, b.H, rgb(0xf5c518))
		rect(dst, b.X, by+bh-14, b.W, 14, rgb(0x5a5e63)) // (la porte du garage)
	}
	// les murs (avec leurs portes, sur le couloir et sur le garage)
	wall := rgb(0x4a505a)
	for _, x := range []float64{c.X - sim.CasGap/2, c.X + c.W + sim.CasGap/2} {
		rect(dst, x-14, by+40, 28, cy+20-by-40, wall)
		rect(dst, x-14, cy+sim.CasCorH-20, 28, by+bh-40-(cy+sim.CasCorH-20), wall)
	}
	rect(dst, c.X, c.Y+c.H+6, c.W/2-70, 10, wall)
	rect(dst, c.X+c.W/2+70, c.Y+c.H+6, c.W/2-70, 10, wall)
	// les cases du hall : la prévention (les PPI), les camions
	if gs.HasCommander() {
		for i, r := range []sim.Rect{sim.CasPrevZone(), sim.CasTruckZone()} {
			in := gs.Cur == p && r.Has(gs.Player.Pos)
			zoneBox(dst, r, in, g.t, 0x9fd3ff)
			say(dst, []string{"PRÉVENTION", "CAMIONS"}[i], r.C().X, r.C().Y-14, 18, true, 0, rgb(0x2b3a5a))
			say(dst, "Reste ici", r.C().X, r.C().Y+18, 15, false, 0, rgba(0x2b3a5a, 0.85))
		}
	}
	tw := textWidth("CASERNE DE POMPIERS", 24, true) + 60
	roundRect(dst, door.X-tw/2, door.Y+26, tw, 42, 10, rgb(fireRed))
	say(dst, "CASERNE DE POMPIERS", door.X, door.Y+47, 24, true, 0, rgb(0xffffff))
}

func (g *game) caserneDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	gs := g.sim
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// le commandant (un café de temps en temps, sauf pendant un incendie)
	boss := g.commanderLife(away0(gs))
	c := sim.CasChief()
	dx, dy := c.C().X-60, c.Y+120
	add(dx, dy+200, func() {
		o := officeDesk{kind: offCommandant, cx: dx, top: dy, guests: 2, t: t}
		o.w, o.h = officeSize(o.kind)
		if gs.HasCommander() && boss.act == actHome {
			lk := commanderLook()
			o.sitter = &lk
		}
		drawOffice(dst, o)
	})
	if gs.HasCommander() && boss.act != actHome { // (le commandant en pause café)
		add(boss.pos.X, boss.pos.Y, func() { drawLifer(dst, boss, commanderLook(), t, 91, false) })
	}
	add(dx+230, c.Y+90, func() { emergencySign(dst, dx+230, c.Y+20, "18", fireRed) }) // (le numéro des pompiers)
	// les bureaux de prévention : un ordinateur, un téléphone, une imprimante ; leur chargé
	for n := 1; n <= sim.CasOffN; n++ {
		r := sim.CasOffice(n)
		if gs.Levels["caserne.bureau_"+itoa(n)] == 0 {
			continue
		}
		x, y := r.C().X, r.Y+120
		n := n
		add(x, y+120, func() {
			o := officeDesk{kind: offPrevention, cx: x, top: y, t: t, up: (n-1)%2 == 1} // (rangée du bas : face à la porte, en haut)
			if o.up {
				o.top = r.Y + 96
			}
			o.w, o.h = officeSize(o.kind)
			if gs.Levels["caserne.charge_"+itoa(n)] > 0 {
				lk := lookFrom(1300 + n*17)
				lk.shirt = 0xe8833a
				o.sitter = &lk
			}
			drawOffice(dst, o)
		})
	}
	// les camions au garage (partis au feu : la place est vide)
	away := gs.Theft != nil && gs.Theft.Fire
	for k := 1; k <= sim.CasTruckN; k++ {
		if gs.Levels["caserne.camion_"+itoa(k)] == 0 {
			continue
		}
		b := sim.CasBay(k)
		cc := b.C()
		if away && gs.TruckReady(k) {
			add(cc.X, cc.Y, func() { say(dst, "Au feu !", cc.X, cc.Y, 22, true, 0, rgb(0xffffff)) })
			continue
		}
		add(cc.X, cc.Y+150, func() { drawFireTruckTop(dst, cc.X, cc.Y, false, t) })
	}
	// la salle de pause ; les pompiers : ils sifflotent, bavardent, lavent leur camion, prennent un café
	breakFurniture(dst, sim.CasPause(), t, add)
	for k, st := range g.casLife(away) {
		k, st := k, st
		add(st.pos.X, st.pos.Y, func() { drawLifer(dst, st, firemanLook(k), t, k, true) })
	}
	return ds
}

// casLife : où sont les pompiers (ceux dont le camion est au garage), et ce qu'ils font.
func (g *game) casLife(away bool) map[int]lifeState {
	gs := g.sim
	out := map[int]lifeState{}
	pause := sim.CasPause()
	seats, faces := breakSeats(pause)
	lane := sim.CasLaneY()
	var ps []lifePlan
	var ks []int
	for k := 1; k <= sim.CasTruckN; k++ {
		if gs.Levels["caserne.camion_"+itoa(k)] == 0 || gs.Levels["caserne.pompier_"+itoa(k)] == 0 || (away && gs.TruckReady(k)) {
			continue
		}
		b := sim.CasBay(k)
		cc := b.C()
		h := V{X: b.X + b.W - 20, Y: lane}
		j := (k - 1) % len(seats)
		ps = append(ps, lifePlan{home: h, homeFace: V{Y: 1}, phase: float64((k-1)/2) * 47, seated: true, seatFace: faces[j],
			wash:     []V{{X: cc.X - 102, Y: cc.Y - 80}, {X: cc.X - 102, Y: cc.Y + 60}, {X: cc.X + 10, Y: cc.Y + 212}},
			washFace: []V{{X: 1}, {X: 1}, {Y: -1}},
			toSeat:   []V{{X: pause.X + 70, Y: lane}, seats[j]}})
		ks = append(ks, k)
	}
	for i := 0; i+1 < len(ps); i++ { // (deux voisins : 1 et 2, 3 et 4)
		if (ks[i]-1)/2 == (ks[i+1]-1)/2 {
			pairUp(&ps[i], &ps[i+1], 0, false)
			i++
		}
	}
	slot := lifeSlot(ps)
	for i := range ps {
		ps[i].walkSlot = slot
		out[ks[i]] = ps[i].at(g.t)
	}
	return out
}

// drawFireTruckTop : un camion de pompiers vu de dessus (l'avant en bas : il sort vers la route).
// (7/12, d'après ses images : la cabine aux vitres bleues, les gyrophares, la grande échelle sur
// sa tourelle, les bandes jaunes, la lance à eau à l'arrière.)
func drawFireTruckTop(dst *ebiten.Image, x, y float64, siren bool, t float64) {
	ellipse(dst, x+6, y+10, 80, 160, rgba(0x000000, 0.22))
	for _, wy := range []float64{-95, 95} { // les roues qui dépassent
		roundRect(dst, x-76, y+wy-20, 10, 40, 3, rgb(0x2b2b2b))
		roundRect(dst, x+66, y+wy-20, 10, 40, 3, rgb(0x2b2b2b))
	}
	roundRect(dst, x-70, y-150, 140, 300, 16, rgb(fireRed))
	rect(dst, x-70, y-130, 9, 250, rgb(0xf5c518)) // les bandes jaunes
	rect(dst, x+61, y-130, 9, 250, rgb(0xf5c518))
	roundRect(dst, x-66, y+58, 132, 88, 12, rgb(0xb8261b)) // la cabine
	roundRect(dst, x-54, y+112, 108, 30, 8, rgb(0x8fd3f0)) // le pare-brise
	line(dst, x-36, y+136, x-14, y+116, 3, rgba(0xffffff, 0.6))
	// les gyrophares sur la cabine
	on := math.Mod(t*3, 1) < 0.5
	l, r := uint32(0x2b6cff), uint32(0xd9342b)
	if siren && on {
		l, r = r, l
	}
	a := 0.75
	if siren {
		a = 1
	}
	roundRect(dst, x-48, y+70, 34, 16, 6, rgba(l, a))
	roundRect(dst, x+14, y+70, 34, 16, 6, rgba(r, a))
	// la tourelle et la grande échelle, couchée vers l'arrière
	circle(dst, x, y+30, 26, rgb(0x7a7f87))
	circle(dst, x, y+30, 16, rgb(0x9aa0a8))
	rect(dst, x-24, y-146, 7, 180, rgb(0xd0d4da))
	rect(dst, x+17, y-146, 7, 180, rgb(0xd0d4da))
	for k := 0; k < 10; k++ {
		rect(dst, x-17, y-140+float64(k)*18, 34, 4, rgb(0xa8aeb6))
	}
	// la lance à eau, à l'arrière ; les feux arrière
	circle(dst, x+44, y-112, 11, rgb(0x5d6166))
	line(dst, x+44, y-112, x+44, y-140, 6, rgb(0x5d6166))
	roundRect(dst, x-62, y-150, 16, 8, 2, rgb(0xff6b5a))
	roundRect(dst, x+46, y-150, 16, 8, 2, rgb(0xff6b5a))
}

// drawFireTruckSide : le camion de profil, sur la route (fx : 1 vers la droite) : la cabine aux
// vitres bleues, le coffre aux volets, les bandes blanche et jaune, l'échelle sur le toit, les
// gyrophares, la lance à eau (spray : elle arrose).
func drawFireTruckSide(dst *ebiten.Image, x, y, fx, t float64, spray bool) {
	X := func(d float64) float64 { return x + fx*d }
	box := func(a, b, top, h float64, c uint32) {
		x0, x1 := X(a), X(b)
		rect(dst, math.Min(x0, x1), top, math.Abs(x1-x0), h, rgb(c))
	}
	ellipse(dst, x, y+2, 126, 13, rgba(0x000000, 0.25))
	box(-118, 110, y-34, 14, 0x2b2b33) // le châssis
	// le coffre (l'arrière) et ses volets
	box(-122, 40, y-114, 86, 0xd8352a)
	for i := 0; i < 3; i++ {
		a := -112 + float64(i)*50
		box(a, a+44, y-106, 40, 0xe8665a)
		box(a, a+44, y-106, 6, 0xf08a7f)
	}
	// la cabine, l'avant arrondi
	polygon(dst, []V{{X: X(40), Y: y - 104}, {X: X(96), Y: y - 104}, {X: X(122), Y: y - 66}, {X: X(122), Y: y - 30}, {X: X(40), Y: y - 30}}, rgb(fireRed))
	polygon(dst, []V{{X: X(88), Y: y - 96}, {X: X(98), Y: y - 96}, {X: X(115), Y: y - 68}, {X: X(88), Y: y - 68}}, rgb(0x8fd3f0)) // le pare-brise
	box(48, 82, y-96, 28, 0x8fd3f0)                                                                                               // la vitre de la portière
	line(dst, X(54), y-72, X(64), y-92, 2.5, rgba(0xffffff, 0.6))
	box(50, 62, y-58, 4, 0x5a1a14) // la poignée
	// les bandes, tout le long
	box(-122, 122, y-56, 9, 0xf4f4f4)
	box(-122, 122, y-45, 6, 0xf5c518)
	// l'avant : le pare-chocs, le phare
	box(108, 128, y-34, 10, 0xc9ced4)
	circle(dst, X(117), y-64, 6, rgb(0xffe066))
	// l'échelle sur le toit (une poutre en treillis)
	box(-128, 84, y-132, 5, 0xd0d4da)
	box(-128, 84, y-120, 5, 0xd0d4da)
	for d := -124.0; d < 80; d += 22 {
		line(dst, X(d), y-118, X(d+11), y-130, 2.5, rgb(0xa8aeb6))
		line(dst, X(d+11), y-130, X(d+22), y-118, 2.5, rgb(0xa8aeb6))
	}
	box(-6, 6, y-120, 8, 0x7a7f87) // son support
	// les gyrophares
	on := math.Mod(t*3, 1) < 0.5
	c1, c2 := uint32(0x2b6cff), uint32(0xd9342b)
	if on {
		c1, c2 = c2, c1
	}
	roundRect(dst, X(70)-12, y-116, 24, 12, 5, rgb(c1))
	roundRect(dst, X(-100)-10, y-124, 20, 10, 4, rgb(c2))
	// la lance à eau, sur la tourelle de l'arrière
	nx, ny := X(-64), y-150
	circle(dst, X(-58), y-118, 9, rgb(0x5d6166))
	line(dst, X(-58), y-118, nx, ny, 9, rgb(0x5d6166))
	circle(dst, nx, ny, 6, rgb(0x9aa0a8))
	if spray { // le jet, qui monte vers le lieu en feu, et ses gouttes
		for j := 0; j < 22; j++ {
			f := math.Mod(t*1.6+float64(j)/22, 1)
			wx := nx + fx*(-30*f) + math.Sin(t*3)*20*f
			wy := ny - f*300 + f*f*60
			circle(dst, wx, wy, 5+f*7, rgba(0x6fb7e6, 0.85-0.55*f))
		}
		for j := 0; j < 8; j++ {
			f := math.Mod(t*1.3+float64(j)*0.37, 1)
			a := float64(j) * 0.8
			circle(dst, nx-fx*24+math.Cos(a)*50*f, ny-240-math.Sin(a)*30*f+f*40, 3, rgba(0xbfe3f5, 0.9-0.8*f))
		}
	}
	// les roues, dans leurs passages
	for _, wx := range []float64{-72, 76} {
		circle(dst, X(wx), y-14, 27, rgb(0x5a1a14))
		circle(dst, X(wx), y-12, 22, rgb(0x2b2b2b))
		circle(dst, X(wx), y-12, 11, rgb(0xc9ced4))
		circle(dst, X(wx), y-12, 4, rgb(0x5d6166))
	}
}

// fireDrawables : un lieu qui brûle : des flammes sur ses machines, de la fumée ; les camions
// des pompiers arrivent et arrosent.
func (g *game) fireDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	th := g.sim.Theft
	if th == nil || !th.Fire || th.Place != p.ID {
		return ds
	}
	t := g.t
	el := th.Total - th.Left
	k := 0
	for _, s := range p.Stations {
		if !s.Built || s.Kind == sim.Field || s.Kind == sim.OrderBox || (p.Yard.W > 0 && p.Yard.Has(s.Body.C())) {
			continue // (la zone du joueur ne brûle pas)
		}
		k++
		c := s.Body.C()
		phase := float64(k) * 1.7
		ds = append(ds, drawable{x: c.X, y: s.Body.Y + s.Body.H + 5, fn: func() { drawFlames(dst, c.X, s.Body.Y+20, 1+0.3*math.Sin(phase), t+phase) }})
	}
	// les camions : ils arrivent au bout de 8 secondes, devant le portail, et arrosent
	n := g.sim.TrucksReady()
	if n > 0 && el > 8 {
		for i := 0; i < n; i++ {
			x := p.Gate.X - float64(n-1)*145 + float64(i)*290
			y := sim.RoadY + 130
			if p.Mine != nil { // (pas de route à la mine : l'aire au bout du chemin de terre des pompiers)
				x = sim.MineFirePad.C().X - float64(n-1)*145 + float64(i)*290
				y = sim.MineFirePad.Y + sim.MineFirePad.H - 20
			}
			ds = append(ds, drawable{x: x, y: y + 20, fn: func() {
				drawFireTruckSide(dst, x, y, 1, t, true) // (il arrose, avec sa lance)
			}})
		}
	}
	return ds
}

// drawFlames : des flammes qui dansent.
func drawFlames(dst *ebiten.Image, x, y, k, t float64) {
	for i := 0; i < 5; i++ {
		f := math.Mod(t*1.8+float64(i)*0.23, 1)
		sx := x + math.Sin(t*5+float64(i)*2)*12*k
		h := (40 + 30*math.Sin(t*7+float64(i))) * k
		ellipse(dst, sx+float64(i-2)*16*k, y-h*0.5, 16*k, h, rgba(0xff8c1a, 0.85))
		ellipse(dst, sx+float64(i-2)*16*k, y-h*0.35, 9*k, h*0.6, rgba(0xffe066, 0.9))
		circle(dst, sx, y-h-f*120, (10+f*24)*k, rgba(0x4a4a4a, 0.45*(1-f))) // la fumée
	}
}

// caserneHUD : les cases du hall ouvrent le menu (la prévention, les camions).
func (g *game) caserneHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Cas == nil || !g.sim.HasCommander() {
		return
	}
	pl := g.sim.Player
	a, b := sim.CasPrevZone().Has(pl.Pos), sim.CasTruckZone().Has(pl.Pos)
	if (a || b) && !pl.Moving && !g.casZoneIn && g.panel == panelNone {
		g.casZoneIn = true
		g.casTab = 0
		if b {
			g.casTab = 1
		}
		g.openPanel(panelCaserne)
	}
	if !a && !b {
		g.casZoneIn = false
	}
}

// pct1 : un risque en pour cent, au dixième près (0,991 → « 99,1 » ; 0,99 → « 99 »).
// (Demande : 9 PPI affichaient 99 %, arrondi, alors qu'il faut 10 PPI pour 1 % : c'est 99,1 %.)
func pct1(v float64) string {
	t := int(math.Round(v * 1000))
	if t%10 == 0 {
		return itoa(t / 10)
	}
	sep := ","
	if tr.English() {
		sep = "."
	}
	return itoa(t/10) + sep + itoa(t%10)
}

// ppiSpeedLines : la vitesse des PPI, et le calcul en toutes lettres (demande : être transparent ;
// ce qu'apporte un chargé de plus, ou des points d'université).
func (g *game) ppiSpeedLines() []string {
	gs := g.sim
	n, b := gs.PrevOfficers(), gs.PPIBonus()
	if n == 0 {
		return []string{
			tr.T("Vitesse actuelle : aucun chargé de prévention, donc aucun PPI."),
			tr.T("Le calcul : chaque chargé de prévention rapporte 1 PPI toutes les 2 heures."),
		}
	}
	out := []string{
		tr.F("Vitesse actuelle : 1 PPI toutes les {t}.", "t", duration(gs.PPIEvery(n, b))),
		tr.F("Le calcul : chaque chargé rapporte 1 PPI toutes les 2 heures ; avec {n} chargé(s), 2 heures ÷ {n}. Les points d'université (Formation, « Chargés de prévention ») ajoutent 1 % de vitesse chacun : {b} point(s), +{b} %.", "n", itoa(n), "b", itoa(b)),
	}
	switch f := gs.PPIGift(); {
	case f > 1:
		out = append(out, tr.F("Cadeau de la caserne en cours : les PPI arrivent {m} fois plus vite.", "m", itoa(int(f))))
	case f < 1:
		out = append(out, tr.T("Commande de la caserne ratée : les PPI arrivent 2 fois moins vite."))
	}
	more := tr.F("Avec 10 points d'université de plus : 1 PPI toutes les {t}.", "t", duration(gs.PPIEvery(n, b+10)))
	if n < sim.CasOffN {
		more = tr.F("Avec un chargé de plus ({n}) : 1 PPI toutes les {t}.", "n", itoa(n+1), "t", duration(gs.PPIEvery(n+1, b))) + " " + more
	}
	out = append(out, more)
	for _, l := range out {
		tr.Seen(l) // (déjà traduites)
	}
	return out
}

// drawCasernePanel : deux onglets : la prévention (répartir les PPI), les camions (améliorations).
func (g *game) drawCasernePanel(dst *ebiten.Image) {
	gs := g.sim
	w, h := math.Min(1400, scr.VW-60), 900.0
	x, y := g.panelFrame(dst, "Caserne de pompiers", w, h)
	y0 := y
	for i, lbl := range []string{"Prévention", "Camions"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.casTab == i {
			col = fireRed
		}
		g.btn(dst, lbl, x+w/2-370+float64(i)*380, y+14, 360, 60, col, true, func() { g.casTab = i })
	}
	y += 90
	if g.casTab == 0 {
		txt := tr.F("PPI à répartir : {n}.", "n", itoa(gs.PPI()))
		if n := gs.PrevOfficers(); n > 0 {
			txt += " " + tr.F("Prochain PPI dans {duree} ({n} chargé(s) de prévention).", "duree", duration(gs.PPINext()), "n", itoa(n))
		}
		tr.Seen(txt)
		sayFit(dst, txt, x+w/2, y, 20, true, 0, w-60, rgb(0x2b3a5a))
		say(dst, "Chaque lieu commence à 100 % de risque : chaque PPI le baisse de 1 % (10 % au moins : 90 PPI).", x+w/2, y+34, 18, false, 0, rgb(0x5a4a3a))
		// la vitesse des PPI et son calcul
		yy := y + 66
		for _, l := range g.ppiSpeedLines() {
			for _, s := range wrap(l, 17, w-100, false) {
				tr.Seen(s)
				say(dst, s, x+w/2, yy, 17, false, 0, rgb(0x2b5a3a))
				yy += 24
			}
		}
		y = yy - 70 // (les lieux en dessous)
		var ids []string
		for _, id := range sim.HotPlaces() {
			if q := gs.Place(id); q != nil && q.Owned {
				ids = append(ids, id)
			}
		}
		// ascenseur : trop de lieux pour la hauteur → on fait défiler (molette, flèches ou boutons)
		top, bot := y+80, y0+h-90-24 // (y0 : sous la barre du titre)
		right := x + w - 30          // (bord droit des lignes)
		vis := max(1, int((bot-top+10)/90))
		if len(ids) > vis {
			maxS := len(ids) - vis
			if g.hover(x+30, top, w-60, bot-top) {
				if wy := g.wheelAcc; wy > 0 {
					g.casScroll--
				} else if wy < 0 {
					g.casScroll++
				}
				g.wheelAcc = 0
			}
			g.casScroll = max(0, min(maxS, g.casScroll))
			cw := 120.0
			right -= cw + 14
			cx := x + w - 30 - cw
			g.btn(dst, "Haut", cx, top, cw, 56, 0x8a6a3a, g.casScroll > 0, func() { g.casScroll-- })
			g.btn(dst, "Bas", cx, bot-56, cw, 56, 0x8a6a3a, g.casScroll < maxS, func() { g.casScroll++ })
			// la glissière et son curseur (sa taille : la part de la liste visible)
			ty, th := top+66, bot-56-10-(top+66)
			roundRect(dst, cx+cw/2-10, ty, 20, th, 10, rgb(0xd8c8aa))
			kh := math.Max(40, th*float64(vis)/float64(len(ids)))
			ky := ty + (th-kh)*float64(g.casScroll)/float64(maxS)
			roundRect(dst, cx+cw/2-10, ky, 20, kh, 10, rgb(0x8a6a3a))
			ids = ids[g.casScroll : g.casScroll+vis]
		} else {
			g.casScroll = 0
		}
		i := 0
		for _, id := range ids {
			id := id
			ry := top + float64(i)*90
			i++
			roundRect(dst, x+30, ry, right-x-30, 80, 16, rgb(0xf1e6d2))
			say(dst, mapNames[id], x+60, ry+26, 22, true, -1, rgb(0x2b3a5a))
			// (demande : le joueur a le droit de savoir, lieu par lieu, ce qu'un incendie détruirait)
			el := tr.F("{n} éléments sur {m} (les camions en sauvent {s})", "n", itoa(gs.FireElems(id)), "m", itoa(gs.FireElemsMax(id)), "s", itoa(min(gs.SaveCapacity(), gs.FireElems(id))))
			tr.Seen(el)
			say(dst, el, x+330, ry+26, 17, true, -1, rgb(0x8a3a2a))
			sub := tr.F("Risque d'incendie : {p} % ({z} zone(s) chaude(s), {n} PPI)", "p", pct1(gs.FireRisk(id)), "z", itoa(gs.HotZones(id)), "n", itoa(gs.PPIOf(id)))
			tr.Seen(sub)
			say(dst, sub, x+60, ry+58, 17, false, -1, rgb(0x5a4a3a))
			for j, n := range []int{1, 10} { // (22/12 : 1 PPI = 1 %)
				n := n
				ok := gs.PPI() > 0 && gs.PPIOf(id) < sim.PPIMax
				g.btn(dst, tr.F("+{n} PPI", "n", itoa(n)), right-float64(2-j)*190, ry+14, 170, 56, 0x2fa86b, ok, func() {
					if gs.SpendPPI(id, n) {
						g.snd.play(sBuy)
					}
				})
			}
		}
		if i == 0 {
			say(dst, "Aucun lieu à risque pour l'instant.", x+w/2, y+160, 20, false, 0, rgb(0x5a4a3a))
		}
		return
	}
	txt := tr.F("Ensemble, les camions sauvent {n} élément(s) d'un lieu en feu (le plus grand en compte {m}).", "n", itoa(gs.SaveCapacity()), "m", itoa(gs.MaxFireElems()))
	tr.Seen(txt)
	sayFit(dst, txt, x+w/2, y, 20, true, 0, w-60, rgb(0x2b3a5a))
	for _, l := range wrap("D'abord la caissière, puis les employés, puis le reste du plus cher au moins cher, améliorations comprises : machines, les drones de chaque étal, la vitrine, l'entrepôt (sauvés, ils gardent tous leurs niveaux).", 17, w-100, false) {
		tr.Seen(l)
		say(dst, l, x+w/2, y+34, 17, false, 0, rgb(0x5a4a3a))
		y += 24
	}
	y -= 24
	// les éléments de chaque lieu à risque (aujourd'hui / tout acheté)
	var parts []string
	for _, id := range sim.HotPlaces() {
		if q := gs.Place(id); q != nil && q.Owned {
			parts = append(parts, tr.F("{lieu} {n}/{m}", "lieu", tr.T(mapNames[id]), "n", itoa(gs.FireElems(id)), "m", itoa(gs.FireElemsMax(id))))
		}
	}
	if len(parts) > 0 {
		el := tr.T("Éléments par lieu (aujourd'hui / tout acheté) :") + " " + strings.Join(parts, " · ")
		tr.Seen(el)
		// (sur plusieurs lignes : avec beaucoup de lieux, elle débordait de la fenêtre)
		for _, l := range wrap(el, 17, w-100, true) {
			tr.Seen(l)
			say(dst, l, x+w/2, y+62, 17, true, 0, rgb(0x8a3a2a))
			y += 24
		}
		y -= 24
	}
	y += 20
	for k := 1; k <= sim.CasTruckN; k++ {
		k := k
		ry := y + 80 + float64(k-1)*110
		roundRect(dst, x+30, ry, w-60, 96, 16, rgb(0xf1e6d2))
		say(dst, tr.F("Camion n° {n}", "n", itoa(k)), x+60, ry+28, 22, true, -1, rgb(0x2b3a5a))
		var sub string
		switch {
		case gs.Levels["caserne.camion_"+itoa(k)] == 0:
			sub = "Pas encore acheté (au garage)"
		case gs.Levels["caserne.pompier_"+itoa(k)] == 0:
			sub = "Il lui faut son pompier (case sous le camion)"
		default:
			sub = tr.F("Il sauve {n} élément(s).", "n", itoa(gs.TruckSaves(k)))
		}
		tr.Seen(sub)
		say(dst, sub, x+60, ry+64, 18, false, -1, rgb(0x5a4a3a))
		if gs.Levels["caserne.camion_"+itoa(k)] == 0 {
			continue
		}
		if gs.Levels["caserne.camion_niv_"+itoa(k)] >= gs.TruckLvlMax() {
			say(dst, "Maximum", x+w-150, ry+48, 20, true, 0, rgb(0x2fa86b))
			continue
		}
		g.btn(dst, tr.F("+1 élément : {prix}", "prix", ptsPrice("ouvrier", sim.TruckUpCost)), x+w-430, ry+18, 380, 60, 0x2fa86b, gs.Points("ouvrier") >= sim.TruckUpCost, func() {
			if gs.BuyTruckUp(k) {
				g.snd.play(sBuy)
			}
		})
	}
}

// emergencySign : un grand panneau avec un numéro d'urgence (18 les pompiers, 17 la police).
func emergencySign(dst *ebiten.Image, x, y float64, num string, col uint32) {
	roundRect(dst, x-46, y+6, 92, 64, 12, rgba(0x000000, 0.2))
	roundRect(dst, x-46, y, 92, 64, 12, rgb(0xffffff))
	roundRect(dst, x-40, y+6, 80, 52, 9, rgb(col))
	say(dst, num, x, y+33, 38, true, 0, rgb(0xffffff))
}

// commanderLook : le commandant (veste bleu marine, gilet rouge, casque).
func commanderLook() look {
	lk := firemanLook(1)
	lk.shirt, lk.vest = 0x1c2a44, fireRed
	return lk
}

// away0 : un incendie est en cours (les pompiers sont partis).
func away0(gs *sim.Game) bool { return gs.Theft != nil && gs.Theft.Fire }

// commanderLife : le commandant prend aussi son café, de temps en temps (jamais pendant un incendie).
// Il passe par le hall, puis le long du mur gauche du garage (les camions sont au milieu), et l'allée.
func (g *game) commanderLife(fire bool) lifeState {
	c, h0, gar := sim.CasChief(), sim.CasHall(), sim.CasGarage()
	h := V{X: c.C().X + 150, Y: c.Y + c.H - 50}
	if !g.sim.HasCommander() || fire {
		return lifeState{pos: h, act: actHome}
	}
	seats, faces := breakSeats(sim.CasPause())
	j := len(seats) - 1
	corMid := sim.CasCorridorY() + sim.CasCorH/2
	lane := sim.CasLaneY()
	pl := lifePlan{home: h, homeFace: V{Y: 1}, homeT: 260, phase: 170, seated: true, seatFace: faces[j],
		toSeat: []V{{X: c.C().X, Y: c.Y + c.H - 20}, {X: c.C().X, Y: h0.Y + 60}, {X: h0.X + h0.W - 30, Y: corMid},
			{X: gar.X + 30, Y: corMid}, {X: gar.X + 30, Y: lane}, {X: sim.CasPause().X + 70, Y: lane}, seats[j]}}
	pl.walkSlot = lifeSlot([]lifePlan{pl})
	return pl.at(g.t)
}
