package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La bijouterie : cinq zones côte à côte (or, jade, émeraude, rubis, diamant). En haut,
// l'arrière-boutique (parquet, établis, réserve) ; en bas, la boutique (vitrines, caisse,
// salle d'attente).

// bijTheme : les couleurs d'une zone (son enseigne, sa pierre, le sol de la boutique).
type bijTheme struct {
	accent, gem, floor uint32
}

var bijThemes = []bijTheme{
	{accent: 0xb8860b, gem: 0xf1c40f, floor: 0xf7f0dc}, // or
	{accent: 0x2e8b57, gem: 0x58c78a, floor: 0xe6f3ea}, // jade
	{accent: 0x0b7a4b, gem: 0x1fc46d, floor: 0xe1f2e8}, // émeraude
	{accent: 0xa3182b, gem: 0xe0344a, floor: 0xf7e4e6}, // rubis
	{accent: 0x2f6c9e, gem: 0xbfe8ff, floor: 0xe8f1f8}, // diamant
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

// bijouLook : la tenue des employés (bijoutiers : blouse grise ; vendeurs : costume sombre).
func bijouLook(n int) look {
	lk := lookFrom(n)
	if n >= 7500 { // un vendeur
		z := (n - 7500) / 100
		lk.shirt, lk.pants, lk.vest = 0x2b2b33, 0x2b2b33, bijThemes[min(4, max(0, z))].accent
		return lk
	}
	lk.shirt, lk.apron, lk.pants = 0xd9d6cf, 0x8e8a82, 0x4a4a52
	return lk
}

// bijouGround : la route, le parking, le bâtiment, les sols, les murs, les enseignes.
func (g *game) bijouGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	road(dst, tl, br, sim.RoadY)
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

// bijParking : le parking, en cinq parties (une par zone, en face de sa porte).
func bijParking(dst *ebiten.Image, p *sim.Place, tl, br V) {
	const roadY = sim.RoadY
	rect(dst, tl.X-10, roadY+162, br.X-tl.X+20, sim.ParkTop-roadY-162, rgb(0xc9c3b8))
	x0, x1, _ := p.ParkX()
	roundRect(dst, x0-12, sim.ParkTop-12, x1-x0+24, sim.ParkBot-sim.ParkTop+24, 18, rgb(0x9a9a92))
	roundRect(dst, x0, sim.ParkTop, x1-x0, sim.ParkBot-sim.ParkTop, 12, rgb(0x5f6368))
	for _, ex := range []float64{p.ParkEntry(), p.ParkExit()} {
		rect(dst, ex-50, roadY+150, 100, sim.ParkTop-roadY-150+2, rgb(0x5f6368))
	}
	for z, zd := range sim.BijZones {
		dx := sim.BijAisleX(z)
		rect(dst, dx-76, roadY+4, 152, 142, rgb(0x6b6f74))
		for y := roadY + 12.0; y < roadY+140; y += 26 {
			rect(dst, dx-70, y, 140, 14, rgb(0xf2f2e6))
		}
		for y := sim.ParkTop + 8; y < sim.ParkBot-8; y += 30 {
			rect(dst, dx-34, y, 68, 16, rgba(0xf2f2e6, 0.9))
		}
		zx := sim.BijZoneX(z)
		say(dst, strings.ToUpper(zd.Name), zx+400, sim.ParkAisle, 24, true, 0, rgba(bijThemes[z].gem, 0.9))
		if z > 0 {
			rect(dst, zx-sim.BijGap/2-3, sim.ParkTop+6, 6, sim.ParkBot-sim.ParkTop-12, rgba(0xffd23f, 0.8))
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
		roundRect(dst, ax-90, bot-8, 180, 42, 10, rgb(0x8e1b2b))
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
	for z := range sim.BijZones {
		z := z
		if !p.BijZoneOpen(z) {
			continue
		}
		th := bijThemes[z]
		// la réserve : la palette d'or, la palette de pierres
		gold, gem := p.BijReserve(z)
		for _, pal := range []*sim.Station{gold, gem} {
			pal := pal
			if pal == nil {
				continue
			}
			b := pal.Body
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawBijPallet(dst, pal) }})
		}
		// les chaises de la salle d'attente, la caisse
		for k := 0; k < sim.BijWaitN; k++ {
			at := sim.BijWaitAt(z, k)
			ds = append(ds, drawable{x: at.X, y: at.Y - 2, fn: func() { drawSalChair(dst, at, th.accent) }})
		}
		rb := sim.BijRegBody(z)
		ds = append(ds, drawable{x: rb.C().X, y: rb.Y + rb.H, fn: func() { drawSalCounter(dst, rb, th.accent) }})
		// les établis et les vitrines des bijoux embauchés
		for k := range sim.BijKinds {
			k := k
			if !p.BijHas(z, k) {
				continue
			}
			db := sim.BijDeskBody(z, k)
			ds = append(ds, drawable{x: db.C().X, y: db.Y + db.H, fn: func() { drawBijDesk(dst, db, k >= 5) }})
			v := p.BijVit(z, k)
			ds = append(ds, drawable{x: v.Body.C().X, y: v.Body.Y + v.Body.H, fn: func() { drawBijVitrine(dst, v, th) }})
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

// drawBijDesk : un établi de bijoutier (une lampe, une loupe, de petits outils).
func drawBijDesk(dst *ebiten.Image, b sim.Rect, low bool) {
	roundRect(dst, b.X+6, b.Y+8, b.W, b.H, 8, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x7a4e2a))
	roundRect(dst, b.X+6, b.Y+6, b.W-12, b.H-12, 6, rgb(0x2f6b45)) // (le tapis vert)
	circle(dst, b.X+30, b.Y+20, 9, rgb(0x3b3b3b))
	line(dst, b.X+30, b.Y+20, b.X+46, b.Y+6, 3, rgb(0x3b3b3b))
	circle(dst, b.X+48, b.Y+6, 7, rgb(0xfff2a8))
	ring(dst, b.X+b.W-40, b.Y+30, 9, 3, rgb(0xb0b0b0))
	line(dst, b.X+b.W-80, b.Y+40, b.X+b.W-60, b.Y+20, 2, rgb(0xc0c0c0))
}

// drawBijVitrine : une vitrine de verre sur un socle, ses bijoux sur du velours, son nom.
func drawBijVitrine(dst *ebiten.Image, v *sim.Station, th bijTheme) {
	b := v.Body
	roundRect(dst, b.X+6, b.Y+10, b.W, b.H, 8, rgba(0x000000, 0.2))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x3a2a33))
	roundRect(dst, b.X+6, b.Y+6, b.W-12, b.H-12, 6, rgb(0x5a1f3a)) // (le velours)
	for i := 0; i < v.Stock; i++ {
		drawItem(dst, v.Item, b.X+26+float64(i)*32, b.C().Y, 13)
	}
	roundRect(dst, b.X+4, b.Y+2, b.W-8, b.H*0.45, 6, rgba(0xffffff, 0.18)) // (le reflet du verre)
	sayFit(dst, v.Name, b.C().X, b.Y+b.H+18, 14, true, 0, b.W+20, rgba(th.accent, 0.95))
}

// drawBijPallet : la palette de la réserve (lingots d'or ou pierres) et son nombre.
func drawBijPallet(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0xa77d4f))
	for y := b.Y + 12; y < b.Y+b.H; y += 30 {
		rect(dst, b.X+6, y, b.W-12, 8, rgb(0x8a6238))
	}
	n := min(s.Pile, 12)
	for i := 0; i < n; i++ {
		drawItem(dst, s.Item, b.X+40+float64(i%4)*50, b.Y+b.H-30-float64(i/4)*22, 15)
	}
	roundRect(dst, b.X+b.W-70, b.Y+6, 64, 28, 8, rgba(0x2b2140, 0.85))
	say(dst, itoa(s.Pile), b.X+b.W-38, b.Y+20, 17, true, 0, rgb(0xffffff))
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
	if sp := p.Spot("ouvriers_or"); sp != nil && p.SpotVisible(sp) && g.sim.Levels["bijouterie.ouvriers_or"] == 0 {
		if sp.Zone.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return "Embauche un vendeur : il montre les bijoux aux clients.", sp.Zone.C(), true
	}
	if gold, _ := p.BijReserve(0); gold.Pile == 0 && p.BijVit(0, 0).Stock == 0 {
		if m := g.sim.Place("mine"); m == nil || !m.Owned || !m.MineSrcOpen(3, 0) {
			return "Il faut de l'or : ouvre la grotte d'or de la mine et sa fonderie.", V{}, false
		}
	}
	return "", V{}, false
}

// drawItemBijou : les 50 bijoux (le dessin du bijou, dans l'or et la pierre de sa zone).
func drawItemBijou(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.BijFirst || it >= sim.BijFirst+50 {
		return false
	}
	n := int(it - sim.BijFirst)
	z, k := n/len(sim.BijKinds), n%len(sim.BijKinds)
	gold := rgb(bijGold)
	dark := rgb(0xb8860b)
	gc := bijThemes[z].gem
	gem := func(gx, gy, gr float64) {
		if z == 0 { // la zone de l'or : une perle d'or
			circle(dst, gx, gy, gr, gold)
			circle(dst, gx-gr*0.3, gy-gr*0.3, gr*0.35, rgba(0xffffff, 0.7))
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
