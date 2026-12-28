package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La bijouterie : six zones côte à côte (argent, or, saphir, émeraude, rubis, diamant). En haut,
// l'arrière-boutique (parquet, établis, réserve) ; en bas, la boutique (vitrines, caisse,
// salle d'attente).

// bijTheme : les couleurs d'une zone (son enseigne, sa pierre, le sol de la boutique).
type bijTheme struct {
	accent, gem, floor uint32
}

var bijThemes = []bijTheme{
	{accent: 0x5f7487, gem: 0xdfe7ee, floor: 0xeef2f5}, // argent
	{accent: 0xb8860b, gem: 0xf1c40f, floor: 0xf7f0dc}, // or
	{accent: 0x6b7a8f, gem: 0xcfeeff, floor: 0xf0f2f6}, // platine (28/12/2026 ; sa pierre : le diamant)
	{accent: 0xb07a10, gem: 0xf5b82e, floor: 0xfbf1d8}, // topaze (13/12)
	{accent: 0x23489a, gem: 0x4a7fe0, floor: 0xe6ecf7}, // saphir (à la place du jade)
	{accent: 0x0b7a4b, gem: 0x1fc46d, floor: 0xe1f2e8}, // émeraude
	{accent: 0xa3182b, gem: 0xe0344a, floor: 0xf7e4e6}, // rubis
	{accent: 0x1c1a22, gem: 0x3a3442, floor: 0xe4e2e8}, // obsidienne (13/12)
	{accent: 0x2f6c9e, gem: 0xbfe8ff, floor: 0xe8f1f8}, // diamant
	{accent: 0x8a6a86, gem: 0xf7f1e8, floor: 0xf6eff3}, // perle (19/12)
}

const bijGold = 0xf1c40f

// bijOwnStation : les meubles que la bijouterie dessine elle-même (bijouDrawables).
func bijOwnStation(s *sim.Station) bool {
	for _, pre := range []string{"mur_", "caisse_", "etabli_", "vitrine_", "reserve_"} {
		if strings.HasPrefix(s.ID, pre) {
			return true
		}
	}
	return false // (la zone du joueur : vestiaire, kiosque)
}

// bijouLook : la tenue des employés (bijoutiers : blouse grise ; vendeurs : costume sombre ; ouvriers : salopette).
func bijouLook(n int) look {
	lk := lookFrom(n)
	if n >= 20000 { // un ouvrier de l'arrière-boutique : salopette bleue
		lk.shirt, lk.pants, lk.apron = 0x5d7fa3, 0x34506e, 0x34506e
		return lk
	}
	if n >= 9000 { // un vendeur
		z := (n - 9000) / 100
		lk.shirt, lk.pants, lk.vest = 0x2b2b33, 0x2b2b33, bijThemes[min(len(bijThemes)-1, max(0, z))].accent
		return lk
	}
	lk.shirt, lk.apron, lk.pants = 0xd9d6cf, 0x8e8a82, 0x4a4a52
	return lk
}

// bijouGround : la route, le parking, le bâtiment, les sols, les murs, les enseignes.
func (g *game) bijouGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	road(dst, tl, br, sim.RoadY)
	g.bijTrainGround(dst, p, tl, br)
	bijParking(dst, p, tl, br)
	x0, x1 := sim.BijX0-30, sim.BijZoneX(len(sim.BijZones)-1)+sim.BijZW+30
	// le trottoir devant la bijouterie
	rect(dst, x0-200, sim.BijBot+26, x1-x0+400, sim.RoadY-sim.BijBot-26, rgb(0xd5cfc4))
	for x := x0 - 200; x < x1+200; x += 90 {
		line(dst, x, sim.BijBot+26, x, sim.RoadY, 1.2, rgba(0x9a948a, 0.5))
	}
	slab(dst, x0, sim.BijTop-30, x1-x0, sim.BijBot-sim.BijTop+56, 10, 12, 0xb9b2a6)
	for z := range sim.BijZones {
		g.bijZoneFloor(dst, p, z, t)
	}
	for _, s := range p.Stations {
		if strings.HasPrefix(s.ID, "mur_") {
			b := s.Body
			rect(dst, b.X, b.Y, b.W, b.H, rgb(0xf4efe8))
			rect(dst, b.X, b.Y+b.H-6, b.W, 6, rgb(0xcfc7ba))
		}
	}
	// l'enseigne, au-dessus des portes du milieu
	cx := (x0 + x1) / 2
	tw := textWidth(tr.T("BIJOUTERIE"), 30, true) + 80
	roundRect(dst, cx-tw/2, sim.BijBot+40, tw, 54, 14, rgb(0x2b2140))
	say(dst, "BIJOUTERIE", cx, sim.BijBot+67, 30, true, 0, rgb(0xf7d774))
	drawItem(dst, sim.BijItem(4, 0), cx-tw/2-40, sim.BijBot+67, 24)
	drawItem(dst, sim.BijItem(4, 0), cx+tw/2+40, sim.BijBot+67, 24)
}

// bijParking : le parking, en parties (une par zone, en face de sa porte), avec sa double voie au centre
// et, pour chaque zone, sa sortie et son entrée (13/12).
func bijParking(dst *ebiten.Image, p *sim.Place, tl, br V) {
	const roadY = sim.RoadY
	top, bot := sim.ParkTop, sim.BijParkBot
	rect(dst, tl.X-10, roadY+162, br.X-tl.X+20, top-roadY-162, rgb(0xc9c3b8))
	x0, x1, _ := p.ParkX()
	roundRect(dst, x0-12, top-12, x1-x0+24, bot-top+24, 18, rgb(0x9a9a92))
	roundRect(dst, x0, top, x1-x0, bot-top, 12, rgb(0x5f6368))
	mid := (sim.BijLaneOut + sim.BijLaneIn) / 2
	arrow := func(x, y, d float64) { // une flèche peinte au sol (d = +1 vers la droite, -1 vers la gauche)
		c := rgba(0xf2f2e6, 0.75)
		rect(dst, math.Min(x, x-d*40), y-5, 40, 10, c)
		polygon(dst, []V{{x + d*28, y}, {x, y - 16}, {x, y + 16}}, c)
	}
	for z, zd := range sim.BijZones {
		zx := sim.BijZoneX(z)
		// la sortie et l'entrée de la zone (deux rampes jusqu'à la route)
		for i, ex := range []float64{sim.BijParkExit(z), sim.BijParkEntry(z)} {
			rect(dst, ex-45, roadY+150, 90, top-roadY-150+2, rgb(0x5f6368))
			d := -1.0 // (on sort vers le haut, on entre vers le bas)
			if i == 1 {
				d = 1
			}
			c := rgba(0xf2f2e6, 0.75)
			rect(dst, ex-5, roadY+168-math.Min(0, d)*8, 10, 14, c)
			polygon(dst, []V{{ex, roadY + 175 + d*18}, {ex - 13, roadY + 175}, {ex + 13, roadY + 175}}, c)
		}
		// la ligne du milieu, pointillée (sauf sous le nom de la zone)
		for x := zx + 640; x < zx+sim.BijZW-40; x += 70 {
			rect(dst, x, mid-3, 38, 6, rgba(0xf7d774, 0.85))
		}
		for x := zx + 700.0; x+250 < zx+sim.BijZW-100; x += 500 {
			arrow(x, sim.BijLaneOut, -1)
			arrow(x+250, sim.BijLaneIn, 1)
		}
		// le passage piéton en face de la porte
		dx := sim.BijAisleX(z)
		rect(dst, dx-76, roadY+4, 152, 142, rgb(0x6b6f74))
		for y := roadY + 12.0; y < roadY+140; y += 26 {
			rect(dst, dx-70, y, 140, 14, rgb(0xf2f2e6))
		}
		for y := top + 8; y < bot-8; y += 30 {
			rect(dst, dx-34, y, 68, 16, rgba(0xf2f2e6, 0.9))
		}
		say(dst, strings.ToUpper(zd.Name), zx+425, mid, 24, true, 0, rgba(bijThemes[z].gem, 0.9))
		if z > 0 {
			rect(dst, zx-sim.BijGap/2-3, top+6, 6, bot-top-12, rgba(0xffd23f, 0.8))
		}
	}
	for _, s := range p.Parks {
		top := s.Pos.Y - 55
		line(dst, s.Pos.X-40, top, s.Pos.X-40, top+110, 3, rgba(0xffffff, 0.8))
		line(dst, s.Pos.X+40, top, s.Pos.X+40, top+110, 3, rgba(0xffffff, 0.8))
	}
}

// bijZoneFloor : le sol d'une zone (grisé tant qu'elle n'est pas achetée), son enseigne.
func (g *game) bijZoneFloor(dst *ebiten.Image, p *sim.Place, z int, t float64) {
	zx := sim.BijZoneX(z)
	th := bijThemes[z]
	top, mid, bot := sim.BijTop, sim.BijMid, sim.BijBot
	open := p.BijZoneOpen(z)
	if !open {
		rect(dst, zx, top, sim.BijZW, bot-top, rgb(0xcfcac2))
		dashedRect(dst, zx+30, top+30, sim.BijZW-60, bot-top-60, 5, 20, t*20, rgba(0x8a8a8a, 0.8))
	} else {
		// l'arrière-boutique : un parquet
		rect(dst, zx, top, sim.BijZW, mid-top, rgb(0xc9a57a))
		for y := top; y < mid; y += 40 {
			line(dst, zx, y, zx+sim.BijZW, y, 1.2, rgba(0x8a6a44, 0.45))
			off := 0.0
			if int((y-top)/40)%2 == 1 {
				off = 120
			}
			for x := zx + off; x < zx+sim.BijZW; x += 240 {
				line(dst, x, y, x, math.Min(y+40, mid), 1.2, rgba(0x8a6a44, 0.45))
			}
		}
		say(dst, "ARRIÈRE-BOUTIQUE", zx+40, top+30, 18, true, -1, rgba(0x5a3a1a, 0.7))
		// la boutique : du marbre clair aux reflets de la pierre
		rect(dst, zx, mid, sim.BijZW, bot-mid, rgb(th.floor))
		for y := mid; y < bot; y += 150 {
			line(dst, zx, y, zx+sim.BijZW, y, 1.5, rgba(0xffffff, 0.8))
			for x := zx; x < zx+sim.BijZW; x += 150 {
				line(dst, x, y, x, math.Min(y+150, bot), 1.5, rgba(0xffffff, 0.8))
				line(dst, x+25, y+30, x+120, y+110, 1.2, rgba(th.gem, 0.25))
			}
		}
		// un tapis sous la salle d'attente, le tapis rouge de la porte
		roundRect(dst, zx+80, sim.BijWaitY-110, 1060, 230, 24, rgba(th.accent, 0.16))
		say(dst, "SALLE D'ATTENTE", zx+610, sim.BijWaitY+95, 18, true, 0, rgba(th.accent, 0.8))
		ax := sim.BijAisleX(z)
		bijShopDecor(dst, z)
		bijVault(dst, z)
		roundRect(dst, ax-90, bot-8, 180, 42, 10, rgb(0x8e1b2b))
		bijFacade(dst, z, th)
	}
	// l'enseigne de la zone : son nom et ses étoiles
	sy := sim.BijTop - 120.0
	roundRect(dst, zx+480, sy-46, 900, 92, 20, rgb(th.accent))
	roundRect(dst, zx+486, sy-40, 888, 80, 16, rgba(0xffffff, 0.12))
	name := strings.ToUpper(sim.BijZones[z].Name)
	if open {
		say(dst, name, zx+690, sy, 34, true, 0, rgb(0xffffff))
		stars(dst, zx+900, sy, 22, float64(p.BijStars(z)))
		drawItem(dst, sim.BijItem(z, 0), zx+540, sy, 22)
	} else {
		say(dst, name, zx+930, sy, 34, true, 0, rgba(0xffffff, 0.75))
	}
	// le nom au-dessus de la porte, côté rue
	dx := sim.BijAisleX(z)
	roundRect(dst, dx-110, bot-74, 220, 44, 10, rgb(th.accent))
	say(dst, name, dx, bot-52, 22, true, 0, rgb(0xffffff))
}

// bijouDrawables : les meubles, les employés, les clients et leurs bulles.
func (g *game) bijouDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	ds = bijStreetDrawables(dst, ds)
	ds = g.bijTrainDrawables(dst, p, ds)
	for z := range sim.BijZones {
		z := z
		if !p.BijZoneOpen(z) {
			continue
		}
		th := bijThemes[z]
		// la réserve : la palette du métal (or ou argent) ; dans les zones de pierres, celle de l'argent et celle de la pierre
		for _, pal := range p.BijReserve(z) {
			pal := pal
			b := pal.Body
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawBijPallet(dst, pal, th) }})
		}
		// les chaises de la salle d'attente, la caisse
		for k := 0; k < sim.BijWaitN; k++ {
			at := sim.BijWaitAt(z, k)
			ds = append(ds, drawable{x: at.X, y: at.Y - 2, fn: func() { drawBijChair(dst, at, th) }})
			if k == 1 || k == 3 { // (un guéridon entre deux fauteuils)
				tb := at.Add(V{X: 85, Y: -6})
				ds = append(ds, drawable{x: tb.X, y: tb.Y, fn: func() { drawBijSideTable(dst, tb, th) }})
			}
		}
		cp := V{X: sim.BijZoneX(z) + 1640, Y: 470}
		ds = append(ds, drawable{x: cp.X, y: cp.Y, fn: func() { upright(cp.X, cp.Y, func() { drawBijCentrepiece(dst, cp, z, th, t) }) }})
		rb := sim.BijRegBody(z)
		ds = append(ds, drawable{x: rb.C().X, y: rb.Y + rb.H, fn: func() { drawBijCounter(dst, rb, th) }})
		// les établis et les vitrines des bijoux embauchés
		var working [10]bool
		for _, s := range p.BijSmiths(z) {
			if s.Working() && s.K >= 0 && s.K < len(working) {
				working[s.K] = true
			}
		}
		for k := range sim.BijKinds {
			k := k
			if !p.BijHas(z, k) {
				continue
			}
			db := sim.BijDeskBody(z, k)
			v := p.BijVit(z, k)
			wk := working[k]
			ds = append(ds, drawable{x: db.C().X, y: db.Y + db.H, fn: func() { drawBijDesk(dst, db, th, z, wk, v.Item, t) }})
			ds = append(ds, drawable{x: v.Body.C().X, y: v.Body.Y + v.Body.H, fn: func() { drawBijVitrine(dst, v, th, t) }})
		}
		for _, s := range p.BijSmiths(z) {
			s := s
			a := s.A
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, p.ID, a, t) }})
			if s.Working() {
				ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y + 2000, fn: func() {
					drawBijProgress(dst, a.Pos.X, a.Pos.Y-150, s.Prog(p), p.BijVit(s.Z, s.K).Item, th.accent)
				}})
			}
		}
		for _, w := range p.BijWorkers(z) { // (les ouvriers de l'arrière-boutique)
			a := w.A
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, p.ID, a, t) }})
		}
		for _, w := range p.BijSellers(z) {
			w := w
			a := w.A
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, p.ID, a, t) }})
			if pr := w.ShowProg(); pr >= 0 {
				it := p.BijVit(z, w.K).Item
				ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y + 2000, fn: func() { drawBijProgress(dst, a.Pos.X, a.Pos.Y-150, pr, it, th.accent) }})
			}
		}
		for _, c := range p.BijClients(z) {
			c := c
			if !c.Visible() {
				continue
			}
			ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y, fn: func() { drawBijClient(dst, c) }})
			if c.Waiting() {
				ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y + 2000, fn: func() { drawBijPatience(dst, c) }})
			}
		}
	}
	return ds
}

// drawBijClient : un client (habillé pour l'occasion) ; ses achats, dans un petit sac.
func drawBijClient(dst *ebiten.Image, c *sim.BijClient) {
	lk := lookFrom(c.Look)
	lk.woman = c.Woman
	if !c.Woman {
		lk.skirt = 0
	}
	lk.sit = c.Seated()
	var carry []sim.Item
	if len(c.Got) > 0 {
		carry = c.Got[:1]
	}
	drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, carry)
}

// drawBijPatience : la patience d'un client qui attend un vendeur.
func drawBijPatience(dst *ebiten.Image, c *sim.BijClient) {
	x, y := c.Pos.X, c.Pos.Y-150
	pt := c.Patience()
	pc := uint32(0x7ed957)
	if pt < 0.5 {
		pc = 0xf5a623
	}
	if pt < 0.25 {
		pc = 0xff5a4a
	}
	roundRect(dst, x-50, y, 100, 12, 5, rgba(0x000000, 0.25))
	roundRect(dst, x-50, y, 100*pt, 12, 5, rgb(pc))
}

// drawBijProgress : une bulle avec le bijou et une barre (fabrication, présentation).
func drawBijProgress(dst *ebiten.Image, x, y, prog float64, it sim.Item, accent uint32) {
	roundRect(dst, x-46, y-46, 92, 66, 14, rgba(0xffffff, 0.93))
	drawItem(dst, it, x, y-18, 18)
	roundRect(dst, x-34, y+4, 68, 8, 4, rgba(0x000000, 0.2))
	roundRect(dst, x-34, y+4, 68*prog, 8, 4, rgb(accent))
}

// drawBijDesk : l'établi d'un bijoutier, vu d'un peu au-dessus : le plateau de bois et son chant, le cuir vert,
// la lampe articulée (allumée quand il travaille), la loupe sur pied, la bigorne, la pince, un plateau avec l'or et
// la pierre ; le bijou en cours sur le cuir, qui scintille.
func drawBijDesk(dst *ebiten.Image, b sim.Rect, th bijTheme, z int, working bool, it sim.Item, t float64) {
	ellipse(dst, b.C().X+6, b.Y+b.H+16, b.W*0.56, 12, rgba(0x000000, 0.18))
	for _, lx := range []float64{b.X + 10, b.X + b.W - 18} { // (les pieds)
		rect(dst, lx, b.Y+b.H, 8, 14, rgb(0x5a3a1e))
	}
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0x9a6a3e))
	rect(dst, b.X, b.Y+b.H-12, b.W, 12, rgb(0x6e4626)) // (le chant)
	rect(dst, b.X+b.W/2-22, b.Y+b.H-10, 44, 8, rgb(0x4e3018))
	circle(dst, b.X+b.W/2, b.Y+b.H-6, 2.5, rgb(0xd4af37)) // (le tiroir et son bouton)
	roundRect(dst, b.X+34, b.Y+6, b.W-74, b.H-22, 5, rgb(0x2f6b45))
	rect(dst, b.X+34, b.Y+6, b.W-74, 3, rgba(0xffffff, 0.15))
	// la lampe articulée (à gauche), son halo
	if working {
		ellipse(dst, b.X+44, b.Y+24, 40, 22, rgba(0xfff1b0, 0.35))
	}
	circle(dst, b.X+16, b.Y+12, 7, rgb(0x3b3b44))
	line(dst, b.X+16, b.Y+12, b.X+26, b.Y-14, 3, rgb(0x3b3b44))
	line(dst, b.X+26, b.Y-14, b.X+44, b.Y-4, 3, rgb(0x3b3b44))
	lc := uint32(0x8a8a92)
	if working {
		lc = 0xfff2a8
	}
	ellipse(dst, b.X+46, b.Y-2, 11, 7, rgb(0x3b3b44))
	ellipse(dst, b.X+46, b.Y+1, 8, 4, rgb(lc))
	// la loupe sur pied (à droite)
	line(dst, b.X+b.W-24, b.Y+30, b.X+b.W-24, b.Y+2, 2.5, rgb(0x6a6a72))
	ring(dst, b.X+b.W-24, b.Y-4, 11, 3, rgb(0xd4af37))
	circle(dst, b.X+b.W-24, b.Y-4, 8, rgba(0xd8f0ff, 0.55))
	circle(dst, b.X+b.W-27, b.Y-7, 2.5, rgba(0xffffff, 0.8))
	// la bigorne, la pince, le plateau des matières
	roundRect(dst, b.X+b.W-62, b.Y+12, 22, 10, 3, rgb(0x55555e))
	rect(dst, b.X+b.W-55, b.Y+22, 8, 8, rgb(0x44444c))
	line(dst, b.X+40, b.Y+30, b.X+58, b.Y+20, 2, rgb(0xb8b8c0))
	line(dst, b.X+40, b.Y+22, b.X+58, b.Y+28, 2, rgb(0xb8b8c0))
	roundRect(dst, b.X+66, b.Y+20, 30, 16, 4, rgb(0xe8e2d4))
	bijIngotC(dst, b.X+75, b.Y+28, 12, sim.BijZones[z].Metal)
	if sim.BijZones[z].Gem >= 0 || sim.BijZones[z].FineAdj != "" && it-sim.BijZones[z].Base >= sim.BijFine {
		circle(dst, b.X+89, b.Y+28, 4, rgb(th.gem))
		circle(dst, b.X+88, b.Y+27, 1.5, rgba(0xffffff, 0.8))
	}
	if working { // le bijou en cours, qui brille
		drawItem(dst, it, b.X+b.W/2+4, b.Y+18, 9)
		tw := 0.5 + 0.5*math.Sin(t*6+b.X*0.01)
		star(dst, b.X+b.W/2+12, b.Y+10, 3+3*tw, rgba(0xffffff, 0.5+0.4*tw))
	}
}

// bijIngot : un petit lingot d'or (un trapèze et son reflet).
func bijIngot(dst *ebiten.Image, x, y, w float64) { bijIngotC(dst, x, y, w, sim.LingotOr) }

// bijIngotC : un petit lingot d'or, ou d'argent.
func bijIngotC(dst *ebiten.Image, x, y, w float64, metal sim.Item) {
	h := w * 0.5
	c1, c2 := uint32(0xd4a017), uint32(0xf7d774)
	switch metal {
	case sim.LingotArgent:
		c1, c2 = 0xa9b3bc, 0xe8eef3
	case sim.LingotPlatine: // (28/12/2026) un gris plus blanc, un peu bleuté
		c1, c2 = 0xc3c9d3, 0xf4f7fb
	}
	polygon(dst, []V{{X: x - w/2, Y: y + h/2}, {X: x + w/2, Y: y + h/2}, {X: x + w/2 - w*0.18, Y: y - h/2}, {X: x - w/2 + w*0.18, Y: y - h/2}}, rgb(c1))
	polygon(dst, []V{{X: x - w/2 + w*0.18, Y: y - h/2}, {X: x + w/2 - w*0.18, Y: y - h/2}, {X: x + w/2 - w*0.26, Y: y - h*0.1}, {X: x - w/2 + w*0.26, Y: y - h*0.1}}, rgb(c2))
}

// drawBijVitrine : une vitrine de verre sur son meuble : le meuble sombre filet d'or, cinq coussins de velours (un
// bijou sur chacun, qui scintille), le verre et ses reflets, le cadre doré ; son nom dessous.
func drawBijVitrine(dst *ebiten.Image, v *sim.Station, th bijTheme, t float64) {
	b := v.Body
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.56, 12, rgba(0x000000, 0.2))
	ellipse(dst, b.C().X, b.Y+b.H/2, b.W*0.62, b.H*0.9, rgba(0xfff6d8, 0.22)) // (l'éclairage de la vitrine)
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x2e2230))
	rect(dst, b.X, b.Y+b.H-20, b.W, 20, rgb(0x3e2c3e)) // (la face du meuble)
	rect(dst, b.X+4, b.Y+b.H-17, b.W-8, 2, rgb(0xd4af37))
	velvet := shadeHex(th.accent, 0.55)
	roundRect(dst, b.X+5, b.Y+5, b.W-10, b.H-28, 5, rgb(velvet))
	n := sim.BijVitMax
	cw := (b.W - 20) / float64(n)
	for i := 0; i < n; i++ {
		cx := b.X + 10 + cw*(float64(i)+0.5)
		roundRect(dst, cx-cw/2+3, b.Y+10, cw-6, b.H-38, 5, rgb(shadeHex(velvet, 1.35)))
		if i < v.Stock {
			drawItem(dst, v.Item, cx, b.Y+b.H/2-9, 11)
			tw := math.Max(0, math.Sin(t*2.2+float64(i)*1.7+b.X*0.013))
			if tw > 0.6 {
				star(dst, cx+7, b.Y+b.H/2-16, 2+4*(tw-0.6)/0.4, rgba(0xffffff, 0.9))
			}
		}
	}
	rect(dst, b.X+5, b.Y+5, b.W-10, b.H-28, rgba(0xdff4ff, 0.12)) // le verre
	quad(dst, float32(b.X+18), float32(b.Y+6), float32(b.X+34), float32(b.Y+6), float32(b.X+20), float32(b.Y+b.H-24), float32(b.X+8), float32(b.Y+b.H-24), rgba(0xffffff, 0.22))
	quad(dst, float32(b.X+44), float32(b.Y+6), float32(b.X+50), float32(b.Y+6), float32(b.X+36), float32(b.Y+b.H-24), float32(b.X+30), float32(b.Y+b.H-24), rgba(0xffffff, 0.16))
	strokeRect(dst, b.X+4, b.Y+4, b.W-8, b.H-26, 2, rgb(0xd4af37))
	sayFit(dst, v.Name, b.C().X, b.Y+b.H+18, 14, true, 0, b.W+20, rgba(th.accent, 0.95))
}

// drawBijPallet : la réserve : l'or en lingots empilés sur une palette ; les pierres dans des plateaux de velours.
func drawBijPallet(dst *ebiten.Image, s *sim.Station, th bijTheme) {
	b := s.Body
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0xa77d4f))
	for y := b.Y + 12; y < b.Y+b.H; y += 30 {
		rect(dst, b.X+6, y, b.W-12, 8, rgb(0x8a6238))
	}
	if s.Item == sim.LingotOr || s.Item == sim.LingotArgent || s.Item == sim.LingotPlatine { // des lingots, en briques, du bas vers le haut
		n := min(s.Pile, 30)
		for i := 0; i < n; i++ {
			row, col := i/6, i%6
			x := b.X + 34 + float64(col)*30 + float64(row%2)*15
			y := b.Y + b.H - 24 - float64(row)*16
			bijIngotC(dst, x, y, 26, s.Item)
		}
	} else { // trois plateaux de velours, garnis selon le stock
		for tIdx := 0; tIdx < 3; tIdx++ {
			tx := b.X + 18 + float64(tIdx)*72
			roundRect(dst, tx, b.Y+24, 62, 98, 6, rgb(0x2b2140))
			roundRect(dst, tx+4, b.Y+28, 54, 90, 4, rgb(0x4a2a5a))
			for k := 0; k < 8; k++ {
				if tIdx*8+k >= s.Pile {
					break
				}
				gx := tx + 17 + float64(k%2)*28
				gy := b.Y + 42 + float64(k/2)*21
				circle(dst, gx, gy, 7, rgb(th.gem))
				circle(dst, gx-2, gy-2, 2.5, rgba(0xffffff, 0.85))
			}
		}
	}
	roundRect(dst, b.X+b.W-70, b.Y+6, 64, 28, 8, rgba(0x2b2140, 0.85))
	say(dst, itoa(s.Pile), b.X+b.W-38, b.Y+20, 17, true, 0, rgb(0xffffff))
}

// drawBijCounter : le comptoir de la caisse : une vitrine basse au plateau de marbre, la caisse enregistreuse, le
// terminal de carte, une pile de paquets-cadeaux, un bouquet.
func drawBijCounter(dst *ebiten.Image, b sim.Rect, th bijTheme) {
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x2e2230))
	rect(dst, b.X, b.Y+b.H-24, b.W, 24, rgb(th.accent))
	rect(dst, b.X+4, b.Y+b.H-21, b.W-8, 2, rgb(0xd4af37))
	say(dst, "CAISSE", b.C().X, b.Y+b.H-10, 15, true, 0, rgb(0xffffff))
	roundRect(dst, b.X+4, b.Y+4, b.W-8, b.H-30, 5, rgb(0xf4f1ec)) // le marbre
	line(dst, b.X+30, b.Y+10, b.X+90, b.Y+30, 1.2, rgba(0xb8b0a8, 0.6))
	line(dst, b.X+170, b.Y+8, b.X+230, b.Y+34, 1.2, rgba(0xb8b0a8, 0.6))
	// la caisse enregistreuse (au milieu), le terminal de carte
	roundRect(dst, b.X+120, b.Y-18, 64, 40, 6, rgb(0x2b2b33))
	rect(dst, b.X+128, b.Y-12, 48, 12, rgb(0x7ed957))
	for i := 0; i < 4; i++ {
		rect(dst, b.X+128+float64(i)*12, b.Y+4, 8, 6, rgb(0xd4af37))
	}
	roundRect(dst, b.X+200, b.Y+2, 20, 28, 4, rgb(0x3b3b44))
	rect(dst, b.X+203, b.Y+6, 14, 8, rgb(0x9fd3ff))
	// les paquets-cadeaux, un bouquet
	for i, c := range []uint32{th.accent, 0xf4f1ec, th.accent} {
		x, y := b.X+236+float64(i%2)*18, b.Y+12-float64(i)*10
		roundRect(dst, x, y, 26, 18, 3, rgb(c))
		rect(dst, x+11, y, 4, 18, rgb(0xd4af37))
	}
	roundRect(dst, b.X+18, b.Y-6, 28, 26, 6, rgb(0xe8e2d4))
	for i := 0; i < 5; i++ {
		circle(dst, b.X+24+float64(i%3)*8, b.Y-14-float64(i/3)*8, 6, rgb([]uint32{0xffffff, 0xf7c6d0, th.gem}[i%3]))
	}
}

// bijShopDecor : le décor d'une boutique, au sol : le tapis rouge de la porte, des halos de lustres, des miroirs
// au mur de droite.
func bijShopDecor(dst *ebiten.Image, z int) {
	zx := sim.BijZoneX(z)
	ax := sim.BijAisleX(z)
	// le tapis rouge, de la porte jusqu'à la caisse
	top := sim.BijRegY + 80
	rect(dst, ax-58, top, 116, sim.BijBot-top, rgb(0x8e1b2b))
	rect(dst, ax-58, top, 8, sim.BijBot-top, rgb(0xd4af37))
	rect(dst, ax+50, top, 8, sim.BijBot-top, rgb(0xd4af37))
	// les lustres : des halos de lumière chaude
	for _, at := range []V{{X: zx + 420, Y: 420}, {X: zx + 900, Y: 420}, {X: zx + 420, Y: 700}, {X: zx + 900, Y: 700}, {X: zx + 1640, Y: 760}} {
		ellipse(dst, at.X, at.Y, 190, 90, rgba(0xfff3c4, 0.1))
		ellipse(dst, at.X, at.Y, 110, 52, rgba(0xfff3c4, 0.08))
	}
	// deux miroirs dorés au mur de droite
	for _, y := range []float64{300, 1120} {
		x := zx + sim.BijZW - 26
		rect(dst, x, y, 20, 150, rgb(0xd4af37))
		rect(dst, x+4, y+6, 12, 138, rgb(0xcfe7f2))
		line(dst, x+6, y+30, x+14, y+16, 2, rgba(0xffffff, 0.7))
	}
}

// bijVault : la réserve, une salle forte : un sol d'acier riveté sous les deux palettes, la porte ronde du coffre au mur.
func bijVault(dst *ebiten.Image, z int) {
	zx := sim.BijZoneX(z)
	x0, y0, w, h := zx+1455, sim.BijTop+8, 290.0, 110-sim.BijTop
	rect(dst, x0, y0, w, h, rgb(0x9aa0a8))
	for y := y0 + 40; y < y0+h; y += 80 {
		line(dst, x0, y, x0+w, y, 1.5, rgba(0x6a7078, 0.6))
	}
	for x := x0 + 12; x < x0+w; x += 46 {
		for y := y0 + 12; y < y0+h; y += 80 {
			circle(dst, x, y, 2.5, rgba(0x5a6068, 0.8))
		}
	}
	strokeRect(dst, x0, y0, w, h, 3, rgb(0x5a6068))
	say(dst, "RÉSERVE", x0+w/2, y0+h-16, 16, true, 0, rgba(0x3a3e44, 0.8))
	// la porte du coffre, dans le mur du haut
	cx, cy := x0+w/2, sim.BijTop-6.0
	circle(dst, cx, cy, 30, rgb(0x6a7078))
	circle(dst, cx, cy, 24, rgb(0xb8bec6))
	ring(dst, cx, cy, 12, 3, rgb(0x5a6068))
	for i := 0; i < 3; i++ {
		a := float64(i) * math.Pi * 2 / 3
		line(dst, cx, cy, cx+16*math.Cos(a), cy+16*math.Sin(a), 3, rgb(0x5a6068))
	}
}

// bijFacade : côté rue, un auvent à la couleur de la zone au-dessus de la porte.
func bijFacade(dst *ebiten.Image, z int, th bijTheme) {
	ax := sim.BijAisleX(z)
	y := sim.BijBot + 26
	palaisAwning(dst, ax-140, ax+140, y, y+44, th.accent)
}

// bijStreetDrawables : côté rue, des jardinières de part et d'autre des portes et des lampadaires entre les zones.
func bijStreetDrawables(dst *ebiten.Image, ds []drawable) []drawable {
	for z := range sim.BijZones {
		z := z
		ax := sim.BijAisleX(z)
		for i, dx := range []float64{-230, 230} {
			at := V{X: ax + dx, Y: sim.BijBot + 110}
			i := i
			ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { upright(at.X, at.Y, func() { drawZooPlanter(dst, at, z*7+i) }) }})
		}
		at := V{X: sim.BijZoneX(z) + 200, Y: sim.RoadY - 20}
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { upright(at.X, at.Y, func() { drawZooLamp(dst, at) }) }})
	}
	return ds
}

// bijouHint : les premiers conseils (le premier bijoutier, le premier vendeur, la mine).
func (g *game) bijouHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if !p.BijHas(0, 0) {
		for _, u := range p.Unlocks {
			if u.ID == sim.BijSmithID(0, 0) {
				if u.Zone.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
			}
		}
	}
	if sp := p.Spot("ouvriers_argent"); sp != nil && p.SpotVisible(sp) && g.sim.Levels["bijouterie.ouvriers_argent"] == 0 {
		if sp.Zone.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return "Embauche un vendeur : il montre les bijoux aux clients.", sp.Zone.C(), true
	}
	if sp := p.Spot(sim.BijWorkerKey(0)); sp != nil && p.SpotVisible(sp) && g.sim.Levels["bijouterie."+sim.BijWorkerKey(0)] == 0 {
		if sp.Zone.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return "Embauche un ouvrier : il apporte l'argent de la réserve au bijoutier.", sp.Zone.C(), true
	}
	if p.BijReserve(0)[0].Pile == 0 && p.BijVit(0, 0).Stock == 0 {
		if m := g.sim.Place("mine"); m == nil || !m.Owned || !m.MineSrcOpen(sim.MineSilver, 0) {
			return "Il faut de l'argent : ouvre la grotte d'argent de la mine et sa fonderie.", V{}, false
		}
	}
	return "", V{}, false
}

// drawItemBijou : les 60 bijoux (le dessin du bijou, dans le métal et la pierre de sa zone).
func drawItemBijou(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	z, k, ok := sim.BijZK(it)
	if !ok {
		return false
	}
	gold := rgb(bijGold)
	dark := rgb(0xb8860b)
	if sim.BijZones[z].Metal == sim.LingotArgent {
		gold, dark = rgb(0xd5dde4), rgb(0x8a96a2)
	}
	fine := sim.BijZones[z].FineAdj != "" && k >= sim.BijFine // (le platine : ses bijoux au diamant)
	if sim.BijZones[z].Metal == sim.LingotPlatine {
		gold, dark = rgb(0xe6eaf0), rgb(0x9aa3b0)
	}
	if sim.BijZones[z].Gem >= 0 && k >= sim.BijFine { // (les beaux bijoux des pierres : l'or, l'argent et la pierre)
		dark = rgb(0xb4bec8)
	}
	gc := bijThemes[z].gem
	gem := func(gx, gy, gr float64) {
		if sim.BijZones[z].Gem < 0 && !fine { // les zones de l'argent et de l'or : une perle de métal
			circle(dst, gx, gy, gr, gold)
			circle(dst, gx-gr*0.3, gy-gr*0.3, gr*0.35, rgba(0xffffff, 0.7))
			return
		}
		if sim.BijZones[z].Gem == sim.Perle { // (19/12) une vraie perle, nacrée
			drawPearl(dst, gx, gy, gr)
			return
		}
		polygon(dst, []V{{X: gx, Y: gy - gr}, {X: gx + gr, Y: gy}, {X: gx, Y: gy + gr}, {X: gx - gr, Y: gy}}, rgb(gc))
		polygon(dst, []V{{X: gx, Y: gy - gr}, {X: gx + gr*0.5, Y: gy - gr*0.2}, {X: gx - gr*0.5, Y: gy - gr*0.2}}, rgba(0xffffff, 0.6))
	}
	switch k {
	case 0: // la bague
		ring(dst, x, y+r*0.2, r*0.55, r*0.18, gold)
		gem(x, y-r*0.45, r*0.32)
	case 1: // les boucles d'oreilles
		for _, s := range []float64{-1, 1} {
			ring(dst, x+s*r*0.45, y-r*0.2, r*0.3, r*0.12, gold)
			gem(x+s*r*0.45, y+r*0.4, r*0.25)
		}
	case 2: // le pendentif
		line(dst, x-r*0.7, y-r*0.7, x, y, r*0.08, dark)
		line(dst, x+r*0.7, y-r*0.7, x, y, r*0.08, dark)
		gem(x, y+r*0.35, r*0.42)
	case 3: // le bracelet
		ellipse(dst, x, y, r*0.85, r*0.55, gold)
		ellipse(dst, x, y, r*0.6, r*0.33, rgb(0x5a1f3a))
		gem(x, y+r*0.45, r*0.22)
	case 4: // la chaîne de cheville
		for i := 0; i < 7; i++ {
			a := math.Pi * (0.1 + 0.8*float64(i)/6)
			circle(dst, x+math.Cos(a)*r*0.75, y-r*0.2+math.Sin(a)*r*0.6, r*0.1, gold)
		}
		gem(x, y+r*0.45, r*0.2)
	case 5: // la broche : une fleur
		for i := 0; i < 5; i++ {
			a := float64(i) * 2 * math.Pi / 5
			circle(dst, x+math.Cos(a)*r*0.45, y+math.Sin(a)*r*0.45, r*0.3, gold)
		}
		gem(x, y, r*0.32)
	case 6: // le collier
		for i := 0; i < 9; i++ {
			a := math.Pi * float64(i) / 8
			circle(dst, x+math.Cos(a)*r*0.8, y-r*0.3+math.Sin(a)*r*0.8, r*0.1, gold)
		}
		gem(x-r*0.4, y+r*0.3, r*0.18)
		gem(x, y+r*0.5, r*0.25)
		gem(x+r*0.4, y+r*0.3, r*0.18)
	case 7: // la montre
		rect(dst, x-r*0.25, y-r*0.95, r*0.5, r*1.9, dark)
		circle(dst, x, y, r*0.5, gold)
		circle(dst, x, y, r*0.38, rgb(0xfdfaf0))
		line(dst, x, y, x, y-r*0.28, r*0.07, rgb(0x333333))
		line(dst, x, y, x+r*0.2, y, r*0.07, rgb(0x333333))
		gem(x, y-r*0.5, r*0.12)
	case 8: // le diadème
		polygon(dst, []V{{X: x - r*0.9, Y: y + r*0.4}, {X: x - r*0.6, Y: y - r*0.3}, {X: x - r*0.3, Y: y + r*0.05}, {X: x, Y: y - r*0.6},
			{X: x + r*0.3, Y: y + r*0.05}, {X: x + r*0.6, Y: y - r*0.3}, {X: x + r*0.9, Y: y + r*0.4}}, gold)
		gem(x, y-r*0.15, r*0.22)
		gem(x-r*0.55, y+r*0.1, r*0.14)
		gem(x+r*0.55, y+r*0.1, r*0.14)
	default: // la parure : un écrin de velours (collier et boucles)
		roundRect(dst, x-r*0.95, y-r*0.75, r*1.9, r*1.5, r*0.25, rgb(0x5a1f3a))
		for i := 0; i < 7; i++ {
			a := math.Pi * float64(i) / 6
			circle(dst, x+math.Cos(a)*r*0.5, y-r*0.35+math.Sin(a)*r*0.55, r*0.08, gold)
		}
		gem(x, y+r*0.25, r*0.22)
		gem(x-r*0.7, y-r*0.45, r*0.12)
		gem(x+r*0.7, y-r*0.45, r*0.12)
	}
	return true
}

// drawBijChair : un fauteuil de velours (dossier capitonné, accoudoirs, pieds dorés).
func drawBijChair(dst *ebiten.Image, at V, th bijTheme) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+6, 38, 9, rgba(0x000000, 0.16))
	rect(dst, x-30, y-2, 5, 10, rgb(0xd4af37))
	rect(dst, x+25, y-2, 5, 10, rgb(0xd4af37))
	roundRect(dst, x-36, y-66, 72, 34, 14, shade(th.accent, 0.75)) // le dossier
	for i := -1; i <= 1; i++ {
		circle(dst, x+float64(i)*18, y-50, 2, rgba(0xffffff, 0.45)) // (le capiton)
	}
	roundRect(dst, x-30, y-38, 60, 38, 8, rgb(th.accent)) // l'assise
	roundRect(dst, x-38, y-44, 12, 42, 6, shade(th.accent, 0.85))
	roundRect(dst, x+26, y-44, 12, 42, 6, shade(th.accent, 0.85))
}

// drawBijSideTable : un guéridon de marbre, un vase de fleurs et deux coupes.
func drawBijSideTable(dst *ebiten.Image, at V, th bijTheme) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+4, 24, 7, rgba(0x000000, 0.15))
	rect(dst, x-3, y-26, 6, 28, rgb(0xd4af37))
	ellipse(dst, x, y-28, 24, 12, rgb(0xf4f1ec))
	ellipse(dst, x, y-30, 20, 9, rgb(0xfbf9f5))
	roundRect(dst, x-12, y-44, 9, 14, 3, rgba(0xdff4ff, 0.8))
	circle(dst, x-8, y-48, 5, rgb(0xf7c6d0))
	circle(dst, x-12, y-52, 4, rgb(th.gem))
	line(dst, x+8, y-30, x+8, y-40, 1.5, rgba(0xffffff, 0.9))
	ellipse(dst, x+8, y-42, 4, 3, rgba(0xfff1b0, 0.9))
}

// drawBijCentrepiece : la pièce maîtresse de la boutique : une colonne, un coussin, le plus beau bijou de la zone sous
// une cloche de verre, qui scintille.
func drawBijCentrepiece(dst *ebiten.Image, at V, z int, th bijTheme, t float64) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+6, 46, 12, rgba(0x000000, 0.18))
	ellipse(dst, x, y-40, 90, 50, rgba(0xfff3c4, 0.18))
	roundRect(dst, x-34, y-70, 68, 76, 6, rgb(0xf4f1ec)) // la colonne
	rect(dst, x-34, y-70, 68, 8, rgb(0xd4af37))
	rect(dst, x-38, y-4, 76, 10, rgb(0xd4af37))
	rect(dst, x-14, y-60, 4, 50, rgba(0xc8c0b6, 0.6))
	rect(dst, x+10, y-60, 4, 50, rgba(0xc8c0b6, 0.6))
	roundRect(dst, x-28, y-86, 56, 18, 8, rgb(th.accent)) // le coussin
	drawItem(dst, sim.BijItem(z, 8), x, y-102, 18)
	roundRect(dst, x-32, y-140, 64, 64, 30, rgba(0xdff4ff, 0.25)) // la cloche
	line(dst, x-18, y-128, x-22, y-96, 3, rgba(0xffffff, 0.55))
	circle(dst, x, y-142, 5, rgb(0xd4af37))
	tw := 0.5 + 0.5*math.Sin(t*2.5+float64(z))
	star(dst, x+12, y-112, 3+5*tw, rgba(0xffffff, 0.4+0.5*tw))
}

// drawPearl : une perle nacrée (19/12).
func drawPearl(dst *ebiten.Image, x, y, r float64) {
	circle(dst, x, y, r, rgb(0xd9cfd6))
	circle(dst, x-r*0.08, y-r*0.08, r*0.85, rgb(0xf7f1e8))
	circle(dst, x+r*0.25, y+r*0.25, r*0.35, rgba(0xe6d3e6, 0.7))
	circle(dst, x-r*0.35, y-r*0.35, r*0.25, rgba(0xffffff, 0.9))
}
