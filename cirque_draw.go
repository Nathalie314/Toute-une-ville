package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le cirque (sim/cirque.go), vu de dessus : en haut, la route du camion et les huit roulottes des familles
// d'artistes (leurs costumes, maquillage et accessoires devant la porte, le tableau de leurs figures dessous) ; au
// milieu, le chapiteau rayé rouge et blanc, sa piste et ses gradins ; en bas, la billetterie, les stands de
// friandises, puis le parking.

const (
	cirqRed  = 0xc8302a
	cirqGold = 0xf2c14e
	cirqBlue = 0x2a4a8a
)

// les couleurs des roulottes (et des costumes) de chaque famille
var cirqFamCols = []uint32{0xe8503a, 0x8a4ac0, 0x2a9ad0, 0x3aa05a, 0xd04a8a, 0x2a2a5a, 0xe0802a, 0x4a8ab0}

// cirqOwnStation : les roulottes et les stands sont dessinés ici (cirqGround, cirqDrawables).
func cirqOwnStation(s *sim.Station) bool {
	return (strings.HasPrefix(s.ID, "loge_") && s.Kind == sim.Trash) || strings.HasPrefix(s.ID, "stand_")
}

// cirqOvalPts : un ovale (rayon vertical r) en points.
func cirqOvalPts(r float64, n int) []V {
	pts := make([]V, 0, n)
	for k := 0; k < n; k++ {
		pts = append(pts, sim.CirqOval(r, 360*float64(k)/float64(n)))
	}
	return pts
}

// cirqGround : la route du camion, le sol, les roulottes, le chapiteau, la piste, les gradins, la billetterie.
func (g *game) cirqGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	// la route du camion, tout en haut
	rect(dst, tl.X-10, sim.CirqTop+10, br.X-tl.X+20, 100, rgb(0x6b6f74))
	for x := math.Floor(tl.X/120) * 120; x < br.X; x += 120 {
		rect(dst, x, sim.CirqTop+58, 60, 4, rgba(0xffffff, 0.6))
	}
	road(dst, tl, br, sim.RoadY)
	// le terrain : une pelouse, une allée de sable devant les roulottes
	rect(dst, 20, sim.CirqTop+120, p.W-40, sim.RoadY-sim.CirqTop-150, rgb(0x8cbf5a))
	rect(dst, 200, sim.CirqWalkY-30, p.W-400, 60, rgb(0xe6d3a3))
	rect(dst, sim.CirqDoorX-60, sim.CirqCY, 120, sim.RoadY-sim.CirqCY, rgb(0xe6d3a3))
	rect(dst, 200, sim.CirqQueueY-90, p.W-400, 160, rgb(0xe6d3a3))
	// des guirlandes d'ampoules entre les mâts du terrain
	for x := 300.0; x < p.W-300; x += 600 {
		for k := 0; k < 10; k++ {
			bx := x + float64(k)*60
			by := sim.CirqQueueY - 110 + 14*math.Sin(float64(k)/9*math.Pi)
			c := []uint32{0xffd23f, 0xff5a5a, 0x5ad0ff}[k%3]
			on := math.Mod(g.t*2+float64(k), 3) < 2
			if on {
				circle(dst, bx, by, 6, rgb(c))
			} else {
				circle(dst, bx, by, 6, rgba(c, 0.4))
			}
		}
	}
	// les roulottes
	for f, fm := range sim.CirqFams {
		g.cirqLoge(dst, p, f, fm)
	}
	// le chapiteau : son mur de toile, rayé rouge et blanc
	R := p.CirqTentR()
	polygon(dst, cirqOvalPts(R+18, 72), rgb(0x8a1f1a))
	for k := 0; k < 36; k++ {
		a0, a1 := float64(k)*10, float64(k+1)*10
		c := uint32(cirqRed)
		if k%2 == 1 {
			c = 0xfaf3e6
		}
		polygon(dst, []V{sim.CirqOval(R+16, a0), sim.CirqOval(R+16, a1), sim.CirqOval(R, a1), sim.CirqOval(R, a0)}, rgb(c))
	}
	polygon(dst, cirqOvalPts(R, 72), rgb(0x5a3a32)) // le sol sous le chapiteau
	// les gradins
	for b := 0; b < sim.CirqBlocks; b++ {
		if b >= 6 && !p.CirqBig() {
			continue
		}
		built := p.CirqBlockBuilt(b)
		for s := 0; s < sim.CirqBlockSeat; s++ {
			at := sim.CirqSeat(b, s)
			if built {
				roundRect(dst, at.X-14, at.Y-12, 28, 24, 6, rgb(0x8a2a2a))
				roundRect(dst, at.X-11, at.Y-9, 22, 18, 5, rgb(0xd84a3a))
			} else {
				roundRect(dst, at.X-14, at.Y-12, 28, 24, 6, rgba(0xffffff, 0.12))
			}
		}
	}
	// la piste : de la sciure, un bord rouge et or
	polygon(dst, cirqOvalPts(sim.CirqPisteR+16, 64), rgb(cirqRed))
	polygon(dst, cirqOvalPts(sim.CirqPisteR+8, 64), rgb(cirqGold))
	polygon(dst, cirqOvalPts(sim.CirqPisteR, 64), rgb(0xe8cf9a))
	for k := 0; k < 30; k++ {
		a := float64(k) * 137.5
		r := sim.CirqPisteR * 0.9 * math.Sqrt(float64(k)/30)
		q := sim.CirqOval(r, a)
		circle(dst, q.X, q.Y, 3, rgba(0xc8a86a, 0.7))
	}
	// les deux entrées (celle des artistes en haut, celle du public en bas) : fermées pendant le spectacle
	shut := p.Cirq.Phase == 1
	for _, y := range []float64{sim.CirqCY - R - 8, sim.CirqCY + R + 8} {
		if shut {
			rect(dst, sim.CirqCX-60, y-12, 120, 24, rgb(cirqRed))
			rect(dst, sim.CirqCX-2, y-12, 4, 24, rgb(cirqGold))
		} else {
			rect(dst, sim.CirqCX-60, y-12, 120, 24, rgb(0x5a3a32))
			rect(dst, sim.CirqCX-70, y-12, 14, 24, rgb(cirqRed))
			rect(dst, sim.CirqCX+56, y-12, 14, 24, rgb(cirqRed))
		}
	}
	// les quatre mâts
	for _, a := range []float64{45, 135, 225, 315} {
		q := sim.CirqOval(cirqMastR, a)
		circle(dst, q.X, q.Y, 12, rgb(0x5a5a6a))
		circle(dst, q.X, q.Y, 7, rgb(cirqGold))
	}
	// l'enseigne
	tw := math.Max(300, textWidth(tr.T("LE CIRQUE"), 28, true)+60)
	sy := sim.CirqCY + R + 70
	roundRect(dst, sim.CirqCX-tw/2, sy-24, tw, 48, 12, rgb(cirqRed))
	roundRect(dst, sim.CirqCX-tw/2+5, sy-19, tw-10, 38, 9, rgb(0x9a1f1a))
	say(dst, "LE CIRQUE", sim.CirqCX, sy, 28, true, 0, rgb(cirqGold))
	// la billetterie
	for i := 0; i < 2; i++ {
		d := sim.CirqDesk(i)
		if i == 1 && !p.CirqDesk2() {
			continue
		}
		roundRect(dst, d.X-14, d.Y-110, d.W+28, 40, 10, rgb(cirqRed))
		for k := 0; k < 6; k++ {
			if k%2 == 0 {
				rect(dst, d.X-14+float64(k)*(d.W+28)/6, d.Y-104, (d.W+28)/6, 28, rgba(0xffffff, 0.85))
			}
		}
	}
	d0 := sim.CirqDesk(0)
	say(dst, "BILLETTERIE", d0.X-60, d0.Y-140, 20, true, 0, rgba(0x5a2a1a, 0.8))
	// le tableau de la séance
	g.cirqBoard(dst, p)
}

// cirqMastR : le cercle des mâts du chapiteau (au bord de la piste).
const cirqMastR = 236.0

// cirqLoge : une roulotte (pâle et en pointillés tant que la famille n'est pas recrutée).
func (g *game) cirqLoge(dst *ebiten.Image, p *sim.Place, f int, fm sim.CirqFam) {
	x, y := sim.CirqLogeX(f), sim.CirqLogeY
	w, h := sim.CirqLogeW, sim.CirqLogeH
	if !p.CirqRecruited(f) {
		roundRect(dst, x, y, w, h-30, 14, rgba(0xffffff, 0.3))
		for xx := x; xx < x+w; xx += 24 {
			rect(dst, xx, y, 12, 3, rgba(0x5a6a4a, 0.6))
			rect(dst, xx, y+h-33, 12, 3, rgba(0x5a6a4a, 0.6))
		}
		say(dst, fm.Name, x+w/2, y-22, 18, true, 0, rgba(0x2a3a1a, 0.7))
		return
	}
	col := cirqFamCols[f]
	ellipse(dst, x+w/2, y+h-24, w*0.52, 14, rgba(0x000000, 0.2))
	// les roues, le timon
	for _, wx := range []float64{x + 70, x + w - 70} {
		circle(dst, wx, y+h-30, 26, rgb(0x5a3a1a))
		circle(dst, wx, y+h-30, 16, rgb(cirqGold))
		circle(dst, wx, y+h-30, 5, rgb(0x5a3a1a))
	}
	rect(dst, x-40, y+h-60, 46, 8, rgb(0x5a3a1a))
	// la caisse, le toit arrondi, les fenêtres, la porte
	roundRect(dst, x, y+20, w, h-60, 16, rgb(col))
	roundRect(dst, x-8, y, w+16, 34, 16, rgb(shade32(col, 0.7)))
	for k := 0; k < 8; k++ {
		circle(dst, x+20+float64(k)*(w-40)/7, y+40, 5, rgb(cirqGold))
	}
	for _, wx := range []float64{x + 40, x + w - 130} {
		roundRect(dst, wx, y+60, 90, 50, 10, rgb(0xfff3c0))
		rect(dst, wx+43, y+60, 4, 50, rgb(shade32(col, 0.6)))
	}
	roundRect(dst, x+w/2-35, y+55, 70, h-90, 8, rgb(shade32(col, 0.55)))
	circle(dst, x+w/2+20, y+55+(h-90)/2, 5, rgb(cirqGold))
	// son nom, sur une banderole
	tw := math.Max(200, textWidth(tr.T(fm.Name), 18, true)+30)
	roundRect(dst, x+w/2-tw/2, y-34, tw, 30, 8, rgb(0xfaf3e6))
	say(dst, fm.Name, x+w/2, y-19, 18, true, 0, rgb(shade32(col, 0.6)))
	// le numéro de base, puis les figures apprises (au-dessus des cases de formation)
	say(dst, tr.F("Numéro : {n}", "n", tr.T(fm.Base)), x+w/2, sim.CirqFigY-18, 15, true, 0, rgba(0x2a2a1a, 0.85))
	for j := range fm.Figs {
		if p.CirqLearned(f, j) {
			r := sim.CirqFigSlot(f, j)
			roundRect(dst, r.X+4, r.Y+4, r.W-8, r.H-8, 10, rgba(cirqGold, 0.85))
			sayWrap(dst, tr.T(fm.Figs[j]), r.C().X, r.Y+30, r.W-14, 13, rgb(0x4a2a0a))
			star(dst, r.C().X, r.Y+r.H-22, 10, rgb(cirqRed))
		}
	}
}

// cirqBoard : le tableau devant l'entrée : la prochaine séance, ou le numéro en piste.
func (g *game) cirqBoard(dst *ebiten.Image, p *sim.Place) {
	c := p.Cirq
	x, y := sim.CirqCX-1550, sim.CirqDeskY-60.0
	roundRect(dst, x-170, y-50, 340, 100, 12, rgb(0x2a1a3a))
	roundRect(dst, x-164, y-44, 328, 88, 9, rgb(0x3a2a5a))
	var l1, l2 string
	switch {
	case !p.Owned:
		return
	case !p.CirqOpen():
		l1 = tr.T("Pas encore de séance")
		l2 = tr.T("Il faut un gradin et une famille d'artistes.")
	case c.Phase == 0:
		l1 = tr.T("Portes ouvertes")
		left := int(math.Max(0, sim.CirqOpenT-c.T))
		l2 = tr.F("La séance commence dans {s} s", "s", itoa(left))
	case c.Phase == 1 && c.Act >= 0:
		fm := sim.CirqFams[c.Act]
		l1 = tr.T(fm.Name)
		if k := p.CirqActFig(); k > 0 {
			l2 = tr.T(fm.Figs[k-1])
		} else {
			l2 = tr.T(fm.Base)
		}
	case c.Phase == 1:
		l1 = tr.T("Spectacle en cours")
		l2 = tr.T("Place au numéro suivant !")
	default:
		l1 = tr.T("Fin de la séance")
		l2 = tr.T("Bravo les artistes !")
	}
	sayFit(dst, l1, x, y-16, 20, true, 0, 310, rgb(cirqGold))
	sayFit(dst, l2, x, y+16, 17, false, 0, 310, rgb(0xffffff))
}

// cirqArtistLook : la tenue d'un artiste (la couleur de sa famille).
func cirqArtistLook(f, i int) look {
	lk := lookFrom(f*31 + i*7 + 3)
	col := cirqFamCols[f]
	lk.shirt, lk.pants = col, shade32(col, 0.6)
	lk.woman = i%2 == 1
	lk.long = lk.woman
	lk.skirt = 0
	switch sim.CirqFams[f].ID {
	case "clowns":
		lk.shirt, lk.pants = []uint32{0xf2c14e, 0x3aa0e0}[i%2], []uint32{0xe8503a, 0x3aa05a}[i%2]
		lk.hat, lk.hatC = 1, 0x3a3a3a
		lk.hair = 0xe8503a
	case "magie":
		if i == 0 {
			lk.shirt, lk.pants, lk.hat, lk.hatC = 0x1a1a2a, 0x1a1a2a, 2, 0x1a1a2a
		} else {
			lk.shirt, lk.skirt = 0xe84393, 0xe84393
		}
	case "trapeze", "aeriens":
		lk.vest = 0xffffff
	}
	return lk
}

// cirqDrawables : les artistes (et leur numéro), les spectateurs, les stands, le camion.
func (g *game) cirqDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	c := p.Cirq
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// les stands de friandises
	for k := range sim.CirqTreats {
		st := p.Station("stand_" + itoa(k+1))
		if st == nil || !st.Built {
			continue
		}
		k, st := k, st
		b := st.Body
		add(b.C().X, b.Y+b.H, func() {
			ellipse(dst, b.C().X, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.2))
			roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(0xfaf3e6))
			n := min(st.Stock, 8)
			for j := 0; j < n; j++ {
				drawItem(dst, st.Item, b.X+30+float64(j)*28, b.Y+b.H*0.55, 13)
			}
			// l'auvent rayé
			for j := 0; j < 6; j++ {
				col := uint32(cirqRed)
				if j%2 == 1 {
					col = 0xffffff
				}
				polygon(dst, []V{{X: b.X - 10 + float64(j)*(b.W+20)/6, Y: b.Y - 60}, {X: b.X - 10 + float64(j+1)*(b.W+20)/6, Y: b.Y - 60},
					{X: b.X - 10 + float64(j+1)*(b.W+20)/6, Y: b.Y - 20}, {X: b.X - 10 + float64(j)*(b.W+20)/6, Y: b.Y - 20}}, rgb(col))
			}
			sign(dst, b.C().X, b.Y-76, st.Name)
			if p.CirqStandHired(k) {
				at := V{X: b.C().X, Y: b.Y - 40}
				lk := staffLook("cirque", sim.AgentKind(0), k)
				lk.armsUp = theftPlace == p.ID
				drawPerson(dst, at, V{Y: 1}, 0, false, lk, nil)
			} else {
				roundRect(dst, b.C().X-60, b.Y-50, 120, 26, 8, rgba(0x2b2140, 0.55))
				say(dst, "Sans vendeur", b.C().X, b.Y-37, 14, true, 0, rgb(0xffffff))
			}
		})
	}
	// les réserves vides d'une famille : un petit panneau
	for f, fm := range sim.CirqFams {
		if !p.CirqRecruited(f) {
			continue
		}
		if c.Phase == 1 && c.Half[f] || c.Phase != 1 && !cirqReadyDraw(p, f) {
			x := sim.CirqLogeX(f) + sim.CirqLogeW + 30
			y := sim.CirqSupY + 30
			fm := fm
			add(x, y, func() {
				roundRect(dst, x-44, y-30, 88, 60, 10, rgba(0xc0392b, 0.85))
				say(dst, "½", x, y-6, 26, true, 0, rgb(0xffffff))
				say(dst, tr.T("Il manque"), x, y+18, 11, true, 0, rgb(0xffffff))
				_ = fm
			})
		}
	}
	// les artistes
	for _, a := range c.Artists {
		if !p.CirqRecruited(a.Fam) {
			continue
		}
		a := a
		pos := a.Pos
		acting := c.Phase == 1 && c.Act == a.Fam && a.OnPiste
		fig := 0
		if acting {
			fig = p.CirqActFig()
		}
		add(pos.X, pos.Y, func() {
			g.cirqArtist(dst, p, a, acting, fig, t)
		})
	}
	// les spectateurs
	for _, s := range c.Specs {
		if !s.Visible() {
			continue
		}
		s := s
		add(s.Pos.X, s.Pos.Y, func() {
			lk := lookFrom(s.Look)
			seated := s.Seated()
			lk.stool = seated
			if seated && c.Phase == 1 && c.Act >= 0 {
				lk.armsUp = math.Mod(t*1.3+float64(s.Look%17)*0.3, 6) < 0.6 // (ils applaudissent)
			}
			if theftPlace == p.ID {
				lk.armsUp = true
			}
			drawPerson(dst, s.Pos, s.Face, s.WalkT, s.Moving, lk, nil)
			if s.Treat >= 0 {
				drawItem(dst, s.Treat, s.Pos.X+20, s.Pos.Y-34, 9)
			}
		})
	}
	// le camion du cirque, sur la route du haut
	if c.Truck > 0 {
		x := sim.CirqW - 700
		add(x, sim.CirqTop+61, func() {
			truckFrom, truckTo = "cirque", ""
			drawTruck(dst, x, sim.CirqTop+60, true)
		})
	}
	return ds
}

// cirqReadyDraw : (dessin) la famille a-t-elle de quoi jouer sa prochaine séance ?
func cirqReadyDraw(p *sim.Place, f int) bool {
	fm := sim.CirqFams[f]
	ok := func(it sim.Item, j int, worn int) bool {
		if it < 0 {
			return true
		}
		if worn > 0 {
			return true
		}
		s := p.Station("loge_" + fm.ID + "_" + itoa(j))
		return s != nil && s.Pile > 0
	}
	w := p.Cirq.Wear[f]
	return ok(fm.Fard, 1, 0) && ok(fm.Cost, 0, w[0]) && ok(fm.Acc, 2, w[1])
}

// cirqArtist : un artiste ; en piste, son numéro (selon sa famille et la figure en cours).
func (g *game) cirqArtist(dst *ebiten.Image, p *sim.Place, a *sim.CirqArtist, acting bool, fig int, t float64) {
	lk := cirqArtistLook(a.Fam, a.I)
	pos := a.Pos
	if !acting {
		drawPerson(dst, pos, a.Face, a.WalkT, a.Moving, lk, nil)
		return
	}
	ph := t*2 + float64(a.I)
	id := sim.CirqFams[a.Fam].ID
	up := 0.0
	switch id {
	case "acrobates":
		up = math.Abs(math.Sin(ph*1.5)) * 50
		if fig == 1 && a.I == 2 { // la pyramide humaine : le troisième sur les épaules des deux autres
			pos = V{X: sim.CirqCX, Y: pos.Y}
			up = 70
		}
	case "trapeze", "aeriens":
		up = 140 + 30*math.Sin(ph)
	case "equilibre":
		up = 40
	}
	// l'ombre au sol
	ellipse(dst, pos.X, pos.Y+4, 22, 7, rgba(0x000000, 0.25))
	switch id {
	case "trapeze": // la barre, ses cordes, qui balance
		sw := 60 * math.Sin(ph*0.8)
		bx, by := pos.X+sw, pos.Y-up-64
		line(dst, bx-30, by, pos.X-30, pos.Y-320, 2, rgb(0xd8d0c0))
		line(dst, bx+30, by, pos.X+30, pos.Y-320, 2, rgb(0xd8d0c0))
		line(dst, bx-32, by, bx+32, by, 5, rgb(cirqGold))
		pos = V{X: pos.X + sw, Y: pos.Y}
		lk.armsUp = true
	case "aeriens": // le tissu (ou le cerceau) qui pend du haut du chapiteau
		line(dst, pos.X, pos.Y-up-60, pos.X, pos.Y-340, 6, rgb([]uint32{0xd04a8a, 0x4a8ab0}[a.I%2]))
		if fig == 1 {
			strokeOval(dst, pos.X, pos.Y-up-30, 40, 40, 4, rgb(0xc0c0c8))
		}
		lk.armsUp = true
	case "equilibre": // le monocycle, la boule ou le fil
		switch fig {
		case 1:
			circle(dst, pos.X, pos.Y-18, 22, rgb(0xd04a3a))
			circle(dst, pos.X-6, pos.Y-24, 6, rgba(0xffffff, 0.6))
		case 4:
			line(dst, pos.X-160, pos.Y-40, pos.X+160, pos.Y-40, 2, rgb(0x5a5a5a))
		default:
			circle(dst, pos.X, pos.Y-14, 18, rgb(0x3a3a3a))
			circle(dst, pos.X, pos.Y-14, 12, rgb(0xb0b0b8))
		}
		pos = V{X: pos.X + 20*math.Sin(ph*0.7), Y: pos.Y}
	}
	feet := V{X: pos.X, Y: pos.Y - up}
	drawPerson(dst, feet, V{Y: 1}, 0, false, lk, nil)
	hx, hy := feet.X, feet.Y-80 // (au-dessus de la tête)
	switch id {
	case "clowns":
		circle(dst, feet.X, feet.Y-52, 5, rgb(0xff2a2a)) // le nez rouge
		switch fig {
		case 1: // la tarte à la crème
			if a.I == 0 {
				k := math.Mod(ph, 2) / 2
				circle(dst, feet.X+90*k, hy+20-30*math.Sin(k*math.Pi), 12, rgb(0xfff6e0))
			}
		case 3: // le seau de confettis
			for k := 0; k < 10; k++ {
				ca := float64(k)*0.7 + t*3
				circle(dst, hx+40*math.Cos(ca), hy+20+30*math.Sin(ca*1.3), 4, rgb([]uint32{0xff5a5a, 0xffd23f, 0x5ad0ff, 0x6ad06a}[k%4]))
			}
		case 4: // la petite voiture
			roundRect(dst, feet.X-40, feet.Y-30, 80, 34, 10, rgb(0xffd23f))
			circle(dst, feet.X-26, feet.Y+4, 9, rgb(0x2a2a2a))
			circle(dst, feet.X+26, feet.Y+4, 9, rgb(0x2a2a2a))
		}
	case "jongleurs":
		n := 3 + fig
		for k := 0; k < n; k++ {
			ka := ph*2.2 + float64(k)*2*math.Pi/float64(n)
			bx, by := hx+28*math.Cos(ka), hy-10-26*math.Abs(math.Sin(ka))
			switch {
			case fig == 1: // les massues
				drawItem(dst, sim.Massues, bx, by, 9)
			case fig == 2: // les anneaux
				strokeOval(dst, bx, by, 9, 9, 3, rgb(0xffd23f))
			default:
				circle(dst, bx, by, 6, rgb([]uint32{0xff5a5a, 0xffd23f, 0x5ad0ff, 0x6ad06a, 0xd04a8a, 0xffffff, 0xe0802a}[k%7]))
			}
		}
	case "magie":
		if a.I == 0 {
			switch fig {
			case 0: // les foulards
				for k := 0; k < 3; k++ {
					fx := hx + 20 + float64(k)*12
					polygon(dst, []V{{X: fx, Y: hy + 20}, {X: fx + 10, Y: hy + 10 - 6*math.Sin(ph+float64(k))}, {X: fx + 4, Y: hy + 30}}, rgb([]uint32{0xff5a5a, 0x5ad0ff, 0xffd23f}[k]))
				}
			default: // la boîte magique et des étoiles
				drawItem(dst, sim.BoiteMagique, feet.X+60, feet.Y-24, 22)
				for k := 0; k < 4; k++ {
					sa := t*2 + float64(k)*1.6
					star(dst, feet.X+60+30*math.Cos(sa), feet.Y-60+16*math.Sin(sa), 7, rgb(cirqGold))
				}
			}
		} else if fig == 2 { // la lévitation : l'assistante flotte
			roundRect(dst, feet.X-40, feet.Y-10, 80, 6, 3, rgba(0xffffff, 0.3))
		}
	case "feu":
		flame := func(x, y, s float64) {
			fl := 1 + 0.25*math.Sin(t*14+x)
			polygon(dst, []V{{X: x - s*0.5, Y: y}, {X: x, Y: y - s*1.6*fl}, {X: x + s*0.5, Y: y}}, rgb(0xff7a1a))
			polygon(dst, []V{{X: x - s*0.25, Y: y}, {X: x, Y: y - s*0.9*fl}, {X: x + s*0.25, Y: y}}, rgb(0xffe04a))
		}
		switch fig {
		case 1: // le souffle de feu
			for k := 0; k < 5; k++ {
				circle(dst, feet.X+30+float64(k)*22, feet.Y-60-float64(k)*3, 8+float64(k)*3, rgba(0xff7a1a, 0.8-float64(k)*0.12))
			}
		case 4: // le cerceau de feu
			strokeOval(dst, feet.X+90, feet.Y-50, 45, 50, 5, rgb(0xff7a1a))
			for k := 0; k < 8; k++ {
				ca := float64(k) * math.Pi / 4
				flame(feet.X+90+45*math.Cos(ca), feet.Y-50+50*math.Sin(ca), 8)
			}
		default: // les torches
			n := 2 + min(fig, 2)
			for k := 0; k < n; k++ {
				ka := ph*2 + float64(k)*2*math.Pi/float64(n)
				bx, by := hx+26*math.Cos(ka), hy-10-24*math.Abs(math.Sin(ka))
				line(dst, bx, by, bx, by+14, 3, rgb(0x6a4a2a))
				flame(bx, by, 7)
			}
		}
	}
}

// strokeOval : le contour d'un ovale.
func strokeOval(dst *ebiten.Image, x, y, rx, ry, w float64, c interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) {
	n := 24
	for k := 0; k < n; k++ {
		a0, a1 := 2*math.Pi*float64(k)/float64(n), 2*math.Pi*float64(k+1)/float64(n)
		line(dst, x+rx*math.Cos(a0), y+ry*math.Sin(a0), x+rx*math.Cos(a1), y+ry*math.Sin(a1), w, c)
	}
}

// drawItemCirque : les costumes, les fards et les accessoires du cirque.
func drawItemCirque(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	// (28/12, sa testeuse : « les sauces n'ont pas de logo sur les comptoirs de la saucerie ou du supermarché » :
	// ce test allait jusqu'au bout de la liste des produits, et s'appropriait les sauces, ajoutées après)
	if it < sim.CostClown || it >= sim.SauceFirst {
		return false
	}
	costume := func(body, trim uint32, dots bool) {
		// un costume sur son cintre
		line(dst, x, y-r*0.95, x, y-r*0.7, 2, rgb(0x8a8a8a))
		polygon(dst, []V{{X: x - r*0.75, Y: y - r*0.55}, {X: x - r*0.25, Y: y - r*0.7}, {X: x + r*0.25, Y: y - r*0.7}, {X: x + r*0.75, Y: y - r*0.55},
			{X: x + r*0.55, Y: y - r*0.25}, {X: x + r*0.4, Y: y + r*0.85}, {X: x - r*0.4, Y: y + r*0.85}, {X: x - r*0.55, Y: y - r*0.25}}, rgb(body))
		rect(dst, x-r*0.4, y+r*0.1, r*0.8, r*0.12, rgb(trim))
		if dots {
			for k := 0; k < 3; k++ {
				circle(dst, x, y-r*0.35+float64(k)*r*0.3, r*0.08, rgb(trim))
			}
		}
	}
	pot := func(c uint32) {
		ellipse(dst, x, y+r*0.25, r*0.75, r*0.3, rgb(0xe8e0d0))
		rect(dst, x-r*0.75, y-r*0.1, r*1.5, r*0.35, rgb(0xe8e0d0))
		ellipse(dst, x, y-r*0.1, r*0.75, r*0.3, rgb(0xc8c0b0))
		ellipse(dst, x, y-r*0.1, r*0.6, r*0.22, rgb(c))
	}
	switch it {
	case sim.CostClown:
		costume(0xf2c14e, 0xe8503a, true)
		circle(dst, x+r*0.25, y-r*0.2, r*0.1, rgb(0x3aa0e0))
	case sim.CostArlequin:
		costume(0x8a4ac0, 0xf2c14e, false)
		polygon(dst, []V{{X: x - r*0.3, Y: y - r*0.3}, {X: x, Y: y - r*0.05}, {X: x - r*0.3, Y: y + r*0.2}, {X: x - r*0.55, Y: y - r*0.05}}, rgb(0x3aa05a))
		polygon(dst, []V{{X: x + r*0.3, Y: y - r*0.3}, {X: x + r*0.55, Y: y - r*0.05}, {X: x + r*0.3, Y: y + r*0.2}, {X: x, Y: y - r*0.05}}, rgb(0xe8503a))
	case sim.Justaucorps:
		costume(0x2a9ad0, 0xffffff, false)
	case sim.JustauPaillettes:
		costume(0xd04a8a, 0xf2c14e, false)
		for k := 0; k < 6; k++ {
			circle(dst, x-r*0.3+float64(k%3)*r*0.3, y-r*0.35+float64(k/3)*r*0.5, r*0.07, rgb(0xfff6c0))
		}
	case sim.HabitMagicien:
		costume(0x1a1a2a, 0xc8302a, true)
		polygon(dst, []V{{X: x - r*0.15, Y: y - r*0.7}, {X: x, Y: y - r*0.3}, {X: x + r*0.15, Y: y - r*0.7}}, rgb(0xffffff))
	case sim.TenueFeu:
		costume(0x8a4a2a, 0xff7a1a, false)
		polygon(dst, []V{{X: x - r*0.2, Y: y + r*0.6}, {X: x, Y: y + r*0.2}, {X: x + r*0.2, Y: y + r*0.6}}, rgb(0xffd23f))
	case sim.FardBlanc:
		pot(0xffffff)
	case sim.FardRouge:
		pot(0xe8303a)
	case sim.FardPaillete:
		pot(0xd8a0e0)
		for k := 0; k < 4; k++ {
			circle(dst, x-r*0.35+float64(k)*r*0.23, y-r*0.12+float64(k%2)*r*0.08, r*0.06, rgb(0xfff6c0))
		}
	case sim.FondTeint:
		pot(0xe8b890)
	case sim.Massues:
		for k := -1; k <= 1; k += 2 {
			dx := float64(k) * r * 0.3
			ellipse(dst, x+dx, y+r*0.1, r*0.25, r*0.55, rgb(0xffffff))
			rect(dst, x+dx-r*0.07, y-r*0.85, r*0.14, r*0.5, rgb(0xf2c14e))
			rect(dst, x+dx-r*0.25, y+r*0.05, r*0.5, r*0.12, rgb(0xe8503a))
		}
	case sim.Monocycle:
		circle(dst, x, y+r*0.3, r*0.55, rgb(0x2a2a2a))
		circle(dst, x, y+r*0.3, r*0.38, rgb(0xc0c0c8))
		line(dst, x, y+r*0.3, x, y-r*0.6, r*0.12, rgb(0x9a9aa4))
		roundRect(dst, x-r*0.3, y-r*0.8, r*0.6, r*0.2, r*0.1, rgb(0xe8503a))
	case sim.BarreTrapeze:
		line(dst, x-r*0.6, y-r*0.9, x-r*0.6, y+r*0.4, r*0.06, rgb(0xd8d0c0))
		line(dst, x+r*0.6, y-r*0.9, x+r*0.6, y+r*0.4, r*0.06, rgb(0xd8d0c0))
		roundRect(dst, x-r*0.75, y+r*0.35, r*1.5, r*0.2, r*0.1, rgb(0xf2c14e))
	case sim.BoiteMagique:
		rect(dst, x-r*0.7, y-r*0.4, r*1.4, r*1.1, rgb(0x2a2a5a))
		rect(dst, x-r*0.8, y-r*0.55, r*1.6, r*0.2, rgb(0x1a1a3a))
		star(dst, x, y+r*0.15, r*0.3, rgb(cirqGold))
	case sim.Torches:
		for k := -1; k <= 1; k += 2 {
			dx := float64(k) * r * 0.3
			line(dst, x+dx, y+r*0.85, x+dx*1.3, y-r*0.2, r*0.14, rgb(0x6a4a2a))
			polygon(dst, []V{{X: x + dx*1.3 - r*0.2, Y: y - r*0.2}, {X: x + dx*1.3, Y: y - r*0.9}, {X: x + dx*1.3 + r*0.2, Y: y - r*0.2}}, rgb(0xff7a1a))
		}
	}
	return true
}

// cirqHint : les conseils du cirque.
func (g *game) cirqHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	for i, u := range p.Unlocks {
		if i > 1 {
			break
		}
		if !u.Done { // (au début : le premier gradin, puis les clowns)
			if u.Zone.Has(pl.Pos) {
				return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
			}
			return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
		}
	}
	if r := p.Station("caisse"); r != nil && r.Cashier == nil && g.sim.Levels["cirque.caissiere"] == 0 {
		for _, sp := range p.Spots {
			if sp.ID == "caissiere" {
				return "Personne ne vend les billets : embauche une caissière, ou tiens-toi derrière le guichet.", sp.Zone.C(), true
			}
		}
	}
	for f := range sim.CirqFams {
		if p.CirqRecruited(f) && p.CirqFigs(f) == 0 {
			r := sim.CirqFigSlot(f, 0)
			return tr.F("{fam} peuvent apprendre une nouvelle figure, en points d'école : arrête-toi sur la case sous leur roulotte.", "fam", tr.T(sim.CirqFams[f].Name)), r.C(), true
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Pallet && s.Built && s.Pile == 0 {
			return tr.F("Réserve vide : le camion du cirque achète « {p} » en ville toutes les 20 secondes, si un de tes lieux en fabrique. Sans elle, le numéro rapporte moitié moins.", "p", tr.T(sim.Items[s.Item].Name)), s.Body.C(), true
		}
	}
	return "", V{}, false
}
