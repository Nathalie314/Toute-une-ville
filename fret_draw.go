package main

import (
	"math"

	"ville/sim"
	"ville/tr"

	"github.com/hajimehoshi/ebiten/v2"
)

// Le fret de l'aéroport (30/12) : le tarmac du fret à droite du terminal, ses dix places d'avion, l'entrepôt, le
// bureau du fret (la case qui ouvre le menu des clients), les avions et leurs manutentionnaires.

const fretLivery = 0xd07a1a // (les avions de fret : orange)

// fretGround : le sol de la zone du fret.
func (g *game) fretGround(dst *ebiten.Image, p *sim.Place) {
	x0, x1 := sim.FretX0, sim.FretX1
	// la voie de circulation du fret (dans le prolongement de celle du terminal) et le tarmac
	rect(dst, x0-60, sim.AirTwY-90, x1-x0+60, sim.FretWhY-sim.AirTwY+70, rgb(0xb8b6b0))
	rect(dst, x0-60, sim.AirTwY-90, x1-x0+60, 180, rgb(0x6a6d72))
	for x := x0; x < x1-40; x += 90 {
		rect(dst, x, sim.AirTwY-3, 50, 6, rgb(0xf5d020))
	}
	for k := 0; k < sim.FretPlanes; k++ { // (les bretelles vers la piste et les places)
		sx := sim.FretStandX(k)
		rect(dst, sx-70, sim.AirRwY+sim.AirRwH/2, 140, sim.AirTwY-sim.AirRwY-sim.AirRwH/2, rgb(0x6a6d72))
		line(dst, sx, sim.AirTwY+90, sx, sim.FretWhY-30, 4, rgb(0xf5d020))
		if !p.FretHas(k) {
			roundRect(dst, sx-150, sim.FretPark-170, 300, 340, 20, rgba(0xffffff, 0.12))
			say(dst, tr.F("Fret {n}", "n", itoa(k+1)), sx, sim.FretPark, 22, true, 0, rgba(0xffffff, 0.6))
		}
	}
	// l'entrepôt : des rayonnages de palettes
	w := sim.FretWarehouse()
	slab(dst, w.X, w.Y, w.W, w.H, 10, 12, 0xa89a84)
	rect(dst, w.X+10, w.Y+10, w.W-20, w.H-20, rgb(0xd6cdbd))
	for x := w.X + 40; x < w.X+w.W-120; x += 220 {
		for row := 0; row < 2; row++ {
			y := w.Y + 50 + float64(row)*130
			rect(dst, x, y, 180, 70, rgb(0x8a6a44))
			for i := 0; i < 3; i++ {
				roundRect(dst, x+8+float64(i)*58, y+8, 48, 54, 6, rgb([]uint32{0xc8a06a, 0xb08a58, 0xd4b07a}[(i+row)%3]))
			}
		}
	}
	airPanel(dst, w.C().X, w.Y+w.H+30, "Entrepôt du fret", fretLivery)
	// le bureau du fret : un petit bâtiment, sa case
	bx := sim.FretX0 + 240
	slab(dst, bx, 40, 1060, 330, 10, 12, 0xb9b2a6)
	rect(dst, bx+10, 50, 1040, 310, rgb(0xe8e2d6))
	airPanel(dst, bx+530, 20, "Bureau du fret", fretLivery)
	r := sim.FretDeskZone()
	if p.FretOpen() {
		in := g.sim.Cur == p && r.Has(g.sim.Player.Pos)
		zoneBox(dst, r, in, g.t, 0xffc27a)
		say(dst, "CLIENTS DU FRET", r.C().X, r.C().Y-16, 22, true, 0, rgb(0xffffff))
		say(dst, "Reste ici ou clique", r.C().X, r.C().Y+20, 15, false, 0, rgba(0xffffff, 0.85))
	}
	// une allée depuis la route
	rect(dst, bx+430, 370, 200, sim.RoadY-370, rgb(0xd8d2c6))
}

// fretDrawables : les avions de fret, leur chargement, les manutentionnaires.
func (g *game) fretDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	for k := 0; k < sim.FretPlanes; k++ {
		if !p.FretHas(k) {
			continue
		}
		k := k
		pl := p.FretPlaneAt(k)
		pos, dir, alt, ok := sim.FretPlanePos(k, pl)
		if ok {
			add(pos.X, pos.Y+300, func() { airPlane(dst, pos, dir, alt, sim.FretScale, fretLivery) })
		}
		if pl.State == 0 {
			sx := sim.FretStandX(k)
			it, has := p.FretClientOf(k)
			add(sx, sim.FretPark+600, func() {
				y := sim.FretPark + 200
				w := 230.0
				roundRect(dst, sx-w/2, y-26, w, 52, 12, rgba(0x000000, 0.55))
				if !has {
					sayFit(dst, "Aucun client", sx, y, 18, true, 0, w-20, rgb(0xffffff))
					return
				}
				drawItem(dst, it, sx-w/2+30, y, 18)
				say(dst, itoa(pl.Load)+" / "+itoa(pl.Cap), sx+20, y, 22, true, 0, rgb(0xffffff))
			})
		}
		if k < p.FretLoaders() {
			at := sim.FretLoaderAt(k)
			busy := pl.State == 0 && pl.Client > 0 && math.Mod(g.t+float64(k)*0.3, 1.2) < 0.5
			add(at.X, at.Y, func() {
				lk := aeroportLook(54000 + k*43)
				lk.woman = k%3 == 1
				lk.armsUp = busy
				var carry []sim.Item
				if it, has := p.FretClientOf(k); has && busy {
					carry = []sim.Item{it}
				}
				drawPerson(dst, at, V{Y: -1}, 0, false, lk, carry)
			})
		}
	}
	return ds
}

// fretHUD : à l'aéroport, la case du bureau du fret (ou un clic dessus) ouvre le menu des clients.
func (g *game) fretHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Air == nil || !p.FretOpen() {
		return
	}
	pl := g.sim.Player
	r := sim.FretDeskZone()
	in := r.Has(pl.Pos)
	if in && !pl.Moving && !g.fretZoneIn && g.panel == panelNone {
		g.fretZoneIn = true
		g.openPanel(panelFret)
	}
	if !in {
		g.fretZoneIn = false
	}
	x0, y0 := g.worldCam.P(r.X, r.Y)
	x1, y1 := g.worldCam.P(r.X+r.W, r.Y+r.H)
	s := cam.s
	if g.panel == panelNone {
		g.addButton(float64(x0)/s, float64(y0)/s, float64(x1-x0)/s, float64(y1-y0)/s, func() { g.openPanel(panelFret) })
		g.btns[len(g.btns)-1].danger = true
	}
}

// fretStatus : où en est l'avion k (le texte, sa couleur).
func (g *game) fretStatus(p *sim.Place, k int) (string, uint32) {
	pl := p.FretPlaneAt(k)
	switch {
	case pl.State == 1:
		return "Décolle", 0x2a8a4a
	case pl.State == 2:
		return tr.F("En voyage : retour dans {t}", "t", durShort(pl.T)), 0x2a6ab0
	case pl.State == 3:
		return "Atterrit", 0x2a6ab0
	case pl.Client == 0:
		return "Aucun client : choisis-en un à droite", 0x8a7a6a
	case k >= p.FretLoaders():
		return "Pas de manutentionnaire pour le charger", 0xb03a3a
	case p.FretWaiting(k):
		return "Attend : la ville ne fait pas encore cette marchandise", 0xb03a3a
	}
	return tr.F("Charge le surplus : {n} / {c}", "n", itoa(pl.Load), "c", itoa(pl.Cap)), 0x5a4a3a
}

// durShort : une durée courte (« 4 min 12 s »).
func durShort(t float64) string {
	s := int(math.Ceil(t))
	if s >= 60 {
		return tr.F("{m} min {s} s", "m", itoa(s/60), "s", itoa(s%60))
	}
	return tr.F("{s} s", "s", itoa(s))
}

// fretLabel : « Tokyo : saké ».
func fretLabel(c sim.FretClient) string {
	return tr.F("{ville} : {produit}", "ville", tr.T(c.City), "produit", tr.T(sim.Items[c.It].Name))
}

// drawFretPanel : à gauche les avions de fret, à droite les clients (les miens, ou en négocier un nouveau).
func (g *game) drawFretPanel(dst *ebiten.Image) {
	gs := g.sim
	p := gs.Place("aeroport")
	if p == nil {
		g.panel = panelNone
		return
	}
	w, h := math.Min(1600, scr.VW-60), 960.0
	x, y := g.panelFrame(dst, "Bureau du fret", w, h)
	n := p.FretPlanesOwned()
	if g.fretSel < 0 || g.fretSel >= max(1, n) {
		g.fretSel = 0
	}
	say(dst, "Choisis un avion à gauche, puis son client : l'avion emporte le surplus de sa marchandise et la vend au prix normal.", x+w/2, y+30, 19, false, 0, rgb(0x5a4a3a))
	bottom := y + h - 90
	// à gauche : les avions
	const ch, gap = 70.0, 7.0
	lw := 600.0
	lx, ly := x+30, y+70
	for k := 0; k < sim.FretPlanes; k++ {
		k := k
		cy := ly + float64(k)*(ch+gap)
		if k >= n {
			roundRect(dst, lx, cy, lw, ch, 14, rgba(0xf1e6d2, 0.5))
			sayFit(dst, tr.F("Avion de fret {n} : pas encore acheté (case « Avion de fret +1 »)", "n", itoa(k+1)), lx+20, cy+ch/2, 18, false, -1, lw-40, rgb(0x9a8a7a))
			continue
		}
		sel := g.fretSel == k
		bg := uint32(0xf1e6d2)
		if sel {
			bg = 0xd9e6f7
			roundRect(dst, lx-4, cy-4, lw+8, ch+8, 18, rgb(0xd07a1a))
		}
		roundRect(dst, lx, cy, lw, ch, 14, rgb(bg))
		title := tr.F("Avion {n}", "n", itoa(k+1))
		if it, ok := p.FretClientOf(k); ok {
			if c, ok := gs.FretClientFor(it); ok {
				drawItem(dst, it, lx+34, cy+ch/2, 20)
				title = tr.F("Avion {n} → {client}", "n", itoa(k+1), "client", fretLabel(c))
			}
		}
		sayFit(dst, title, lx+64, cy+24, 21, true, -1, lw-80, rgb(0x2b3a5a))
		st, col := g.fretStatus(p, k)
		sayFit(dst, st, lx+64, cy+52, 17, false, -1, lw-80, rgb(col))
		g.addButton(lx, cy, lw, ch, func() { g.fretSel = k })
	}
	// à droite : les clients
	rx := lx + lw + 40
	rw := x + w - 30 - rx
	if n == 0 {
		say(dst, "Achète d'abord un avion de fret (case « Avion de fret +1 », près du bureau).", rx+rw/2, ly+200, 20, false, 0, rgb(0x5a4a3a))
		return
	}
	mine := p.FretClientsOwned()
	for i, lbl := range []string{tr.F("Mes clients ({n})", "n", itoa(len(mine))), "Négocier un client"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.fretTab == i {
			col = 0xd07a1a
		}
		g.btn(dst, lbl, rx+float64(i)*(rw/2+5), ly, rw/2-5, 56, col, true, func() { g.fretTab = i; g.fretScroll = 0 })
	}
	say(dst, tr.F("Points du collège : {n}", "n", itoa(gs.Points("marketing"))), rx+rw/2, ly+82, 18, true, 0, rgb(0x2b3a5a))
	top := ly + 110
	const rh, sw = 66.0, 80.0
	var list []sim.FretClient
	if g.fretTab == 0 {
		list = mine
		if len(list) == 0 {
			say(dst, "Aucun client pour l'instant : négocie-en un (onglet de droite).", rx+rw/2, top+60, 19, false, 0, rgb(0x5a4a3a))
		}
	} else {
		if g.fretPlace == "" { // d'abord le lieu
			say(dst, "De quel lieu vient la marchandise ?", rx+rw/2, top+16, 19, false, 0, rgb(0x5a4a3a))
			var ids []string
			seen := map[string]bool{}
			for _, c := range gs.FretClients() {
				if !seen[c.Place] {
					seen[c.Place] = true
					ids = append(ids, c.Place)
				}
			}
			const cols, bh = 3, 54.0
			bw := (rw - float64(cols-1)*10) / cols
			for i, id := range ids {
				id := id
				bx := rx + float64(i%cols)*(bw+10)
				by := top + 44 + float64(i/cols)*(bh+8)
				col := uint32(0x5b7fd6)
				if q := gs.Place(id); q == nil || !q.Owned {
					col = 0x9a9aa8
				}
				g.btn(dst, mapNames[id], bx, by, bw, bh, col, true, func() { g.fretPlace = id; g.fretScroll = 0 })
			}
			g.fretConfirmDraw(dst, p, x, y, w, h)
			return
		}
		g.btn(dst, "← Lieux", rx, top, 200, 48, 0x8a6a3a, true, func() { g.fretPlace = ""; g.fretScroll = 0 })
		sayFit(dst, mapNames[g.fretPlace], rx+220+(rw-220)/2, top+24, 22, true, 0, rw-240, rgb(0x2b3a5a))
		top += 60
		for _, c := range gs.FretClients() {
			if c.Place == g.fretPlace {
				list = append(list, c)
			}
		}
	}
	bot := bottom - 10
	vis := max(1, int((bot-top)/rh))
	lw2 := rw
	if len(list) > vis {
		lw2 = rw - sw - 10
		scrollCol(g, dst, rx, top, rw, top+float64(vis)*rh-8, rx+rw-sw, sw, &g.fretScroll, len(list)-vis, vis, len(list))
	} else {
		g.fretScroll = 0
	}
	for i := g.fretScroll; i < len(list) && i < g.fretScroll+vis; i++ {
		c := list[i]
		cy := top + float64(i-g.fretScroll)*rh
		roundRect(dst, rx, cy, lw2, rh-8, 12, rgb(0xf6efe2))
		drawItem(dst, c.It, rx+32, cy+(rh-8)/2, 20)
		bw := 250.0
		sayFit(dst, fretLabel(c), rx+62, cy+20, 19, true, -1, lw2-bw-80, rgb(0x2b3a5a))
		sub := mapNames[c.Place]
		if u := p.FretPlaneUsedBy(c.It); u >= 0 {
			sub = tr.F("{lieu} · avion {n}", "lieu", tr.T(mapNames[c.Place]), "n", itoa(u+1))
		}
		sayFit(dst, sub, rx+62, cy+44, 15, false, -1, lw2-bw-80, rgb(0x7a6a5a))
		bx := rx + lw2 - bw - 10
		by := cy + 6
		bh := rh - 20
		if !p.FretClientOwned(c.It) {
			cost := sim.FretClientCost(c.It)
			it := c.It
			g.btn(dst, tr.F("Négocier : {prix}", "prix", ptsPrice("marketing", cost)), bx, by, bw, bh, 0x2fa86b, gs.Points("marketing") >= cost, func() {
				if gs.FretBuyClient(it) {
					g.snd.play(sBuy)
				}
			})
			continue
		}
		it := c.It
		if cur, ok := p.FretClientOf(g.fretSel); ok && cur == it {
			g.btn(dst, "Retirer de l'avion", bx, by, bw, bh, 0x8a7a6a, true, func() { g.fretAsk(p, -1) })
			continue
		}
		g.btn(dst, tr.F("Pour l'avion {n}", "n", itoa(g.fretSel+1)), bx, by, bw, bh, 0xd07a1a, true, func() { g.fretAsk(p, it) })
	}
	g.fretConfirmDraw(dst, p, x, y, w, h)
}

// fretAsk : changer le client de l'avion choisi (−1 : aucun) ; s'il a déjà chargé, on demande d'abord.
func (g *game) fretAsk(p *sim.Place, it sim.Item) {
	if p.FretLost(g.fretSel) > 0 {
		g.fretConfirm, g.fretConfirmIt = true, it
		return
	}
	g.sim.FretSetClient(g.fretSel, it)
}

// fretConfirmDraw : « L'avion contient… : ce chargement sera perdu. »
func (g *game) fretConfirmDraw(dst *ebiten.Image, p *sim.Place, x, y, w, h float64) {
	if !g.fretConfirm {
		return
	}
	g.btns = g.btns[:0] // (seuls les deux boutons de la question répondent)
	rect(dst, x, y, w, h, rgba(0x000000, 0.35))
	bw, bh := 900.0, 300.0
	bx, by := x+(w-bw)/2, y+(h-bh)/2
	roundRect(dst, bx, by, bw, bh, 22, rgb(0xfff6e6))
	strokeRect(dst, bx, by, bw, bh, 3, rgb(0xd07a1a))
	n := p.FretLost(g.fretSel)
	what := ""
	if it, ok := p.FretClientOf(g.fretSel); ok {
		what = tr.T(sim.Items[it].Name)
	}
	sayFit(dst, tr.F("L'avion {n} contient déjà {q} × {p}.", "n", itoa(g.fretSel+1), "q", itoa(n), "p", what), bx+bw/2, by+70, 24, true, 0, bw-60, rgb(0x2b3a5a))
	say(dst, "Ce chargement sera perdu. Changer de client quand même ?", bx+bw/2, by+125, 21, false, 0, rgb(0xb03a3a))
	it := g.fretConfirmIt
	g.btn(dst, "Oui, changer", bx+120, by+190, 300, 70, 0xb03a3a, true, func() {
		g.sim.FretSetClient(g.fretSel, it)
		g.fretConfirm = false
	})
	g.btn(dst, "Annuler", bx+bw-420, by+190, 300, 70, 0x8a9ab8, true, func() { g.fretConfirm = false })
}
