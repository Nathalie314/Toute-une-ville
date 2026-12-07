package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le salon de coiffure : quatre zones côte à côte (hommes, femmes, garçons, filles), chacune
// avec son sol et ses couleurs ; les postes de coiffure (miroir, chaise, sèche-cheveux) contre
// le mur du haut, les bacs à shampoing au milieu, la salle d'attente et la caisse en bas.

// salTheme : les couleurs d'une zone.
type salTheme struct {
	floor, floor2, accent, wall uint32
}

var salThemes = []salTheme{
	{floor: 0xeceae4, floor2: 0x9a9ca3, accent: 0x1f3a5a, wall: 0xd8d2c8}, // hommes : damier noir et blanc, bleu nuit
	{floor: 0xf7e4ea, floor2: 0xefd2dc, accent: 0xd2557f, wall: 0xf3e6ea}, // femmes : marbre rose
	{floor: 0xd4ebfa, floor2: 0xbcdcf2, accent: 0x2e86de, wall: 0xe2f0fa}, // garçons : bleu ciel (ballons, dinosaures)
	{floor: 0xeedcf7, floor2: 0xe0c8ee, accent: 0x9b59b6, wall: 0xf1e6f7}, // filles : lilas (étoiles, cœurs)
}

// salonGround : le trottoir, le parking, les sols, les murs, les enseignes.
func (g *game) salonGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	road(dst, tl, br, sim.RoadY)
	salParking(dst, p, tl, br)
	// le trottoir devant le salon (on y passe pour entrer)
	x0, x1 := sim.SalX0-30, sim.SalZoneX(3)+sim.SalZW+30
	rect(dst, x0-200, sim.SalBot+26, x1-x0+400, sim.RoadY-sim.SalBot-26, rgb(0xd5cfc4))
	for x := x0 - 200; x < x1+200; x += 90 {
		line(dst, x, sim.SalBot+26, x, sim.RoadY, 1.2, rgba(0x9a948a, 0.5))
	}
	// le bâtiment
	slab(dst, x0, sim.SalTop-30, x1-x0, sim.SalBot-sim.SalTop+56, 10, 12, 0xb9b2a6)
	for z := range sim.SalZones {
		g.salZoneFloor(dst, p, z, t)
	}
	// les murs
	for _, s := range p.Stations {
		if strings.HasPrefix(s.ID, "mur_") {
			b := s.Body
			rect(dst, b.X, b.Y, b.W, b.H, rgb(0xf4efe8))
			rect(dst, b.X, b.Y+b.H-6, b.W, 6, rgb(0xcfc7ba))
		}
	}
	// l'enseigne du salon, au-dessus des portes du milieu
	cx := (sim.SalZoneX(1) + sim.SalZoneX(2) + sim.SalZW) / 2
	tw := textWidth("SALON DE COIFFURE", 30, true) + 80
	roundRect(dst, cx-tw/2, sim.SalBot+40, tw, 54, 14, rgb(0x2b2b33))
	say(dst, "SALON DE COIFFURE", cx, sim.SalBot+67, 30, true, 0, rgb(0xffffff))
	drawScissors(dst, cx-tw/2-40, sim.SalBot+67, 26, rgb(0x2b2b33))
	drawScissors(dst, cx+tw/2+40, sim.SalBot+67, 26, rgb(0x2b2b33))
}

// salParking : le parking, en quatre parties (une par zone, chacune en face de sa porte).
func salParking(dst *ebiten.Image, p *sim.Place, tl, br V) {
	const roadY = sim.RoadY
	rect(dst, tl.X-10, roadY+162, br.X-tl.X+20, sim.ParkTop-roadY-162, rgb(0xc9c3b8))
	x0, x1, _ := p.ParkX()
	roundRect(dst, x0-12, sim.ParkTop-12, x1-x0+24, sim.ParkBot-sim.ParkTop+24, 18, rgb(0x9a9a92))
	roundRect(dst, x0, sim.ParkTop, x1-x0, sim.ParkBot-sim.ParkTop, 12, rgb(0x5f6368))
	for _, ex := range []float64{p.ParkEntry(), p.ParkExit()} {
		rect(dst, ex-50, roadY+150, 100, sim.ParkTop-roadY-150+2, rgb(0x5f6368))
	}
	for z, zd := range sim.SalZones {
		dx := sim.SalDoorX(z)
		// le passage piéton, en face de la porte
		rect(dst, dx-76, roadY+4, 152, 142, rgb(0x6b6f74))
		for y := roadY + 12.0; y < roadY+140; y += 26 {
			rect(dst, dx-70, y, 140, 14, rgb(0xf2f2e6))
		}
		for y := sim.ParkTop + 8; y < sim.ParkBot-8; y += 30 {
			rect(dst, dx-34, y, 68, 16, rgba(0xf2f2e6, 0.9))
		}
		// le nom de la partie, peint au sol (à la couleur de la zone)
		zx := sim.SalZoneX(z)
		say(dst, strings.ToUpper(zd.Name), zx+300, sim.ParkAisle, 24, true, 0, rgba(salThemes[z].accent, 0.9))
		say(dst, strings.ToUpper(zd.Name), zx+1150, sim.ParkAisle, 24, true, 0, rgba(salThemes[z].accent, 0.9))
		if z > 0 {
			rect(dst, zx-sim.SalGap/2-3, sim.ParkTop+6, 6, sim.ParkBot-sim.ParkTop-12, rgba(0xffd23f, 0.8))
		}
	}
	for _, s := range p.Parks {
		top := s.Pos.Y - 55
		line(dst, s.Pos.X-40, top, s.Pos.X-40, top+110, 3, rgba(0xffffff, 0.8))
		line(dst, s.Pos.X+40, top, s.Pos.X+40, top+110, 3, rgba(0xffffff, 0.8))
	}
}

// salZoneFloor : le sol d'une zone (grisé tant qu'elle n'est pas achetée), son enseigne, ses repères.
func (g *game) salZoneFloor(dst *ebiten.Image, p *sim.Place, z int, t float64) {
	zx := sim.SalZoneX(z)
	th := salThemes[z]
	top, bot := sim.SalTop, sim.SalBot
	open := p.SalZoneOpen(z)
	if !open {
		rect(dst, zx, top, sim.SalZW, bot-top, rgb(0xcfcac2))
		dashedRect(dst, zx+30, top+30, sim.SalZW-60, bot-top-60, 5, 20, t*20, rgba(0x8a8a8a, 0.8))
	} else {
		rect(dst, zx, top, sim.SalZW, bot-top, rgb(th.floor))
		switch z {
		case 0: // un damier noir et blanc, comme chez le barbier
			for y := top; y < bot; y += 75 {
				for x := zx; x < zx+sim.SalZW; x += 75 {
					if (int((x-zx)/75)+int((y-top)/75))%2 == 0 {
						rect(dst, x, y, math.Min(75, zx+sim.SalZW-x), math.Min(75, bot-y), rgba(th.floor2, 0.55))
					}
				}
			}
		case 1: // du marbre rose (de grandes dalles veinées)
			for y := top; y < bot; y += 150 {
				for x := zx; x < zx+sim.SalZW; x += 150 {
					line(dst, x, y, x, math.Min(y+150, bot), 1.5, rgba(0xffffff, 0.8))
					line(dst, x+20, y+40, x+110, y+95, 1.2, rgba(th.floor2, 0.9))
				}
				line(dst, zx, y, zx+sim.SalZW, y, 1.5, rgba(0xffffff, 0.8))
			}
		case 2: // bleu ciel, des ballons et des traces de dinosaure
			for y := top + 60; y < bot; y += 260 {
				for x := zx + 80; x < zx+sim.SalZW-60; x += 330 {
					k := int(x+y) % 2
					if k == 0 {
						circle(dst, x, y, 16, rgba(0xffffff, 0.7))
						circle(dst, x, y, 6, rgba(0x2b2b33, 0.35))
					} else {
						ellipse(dst, x, y, 12, 16, rgba(0x2e86de, 0.25))
						for f := -1.0; f <= 1; f++ {
							circle(dst, x+f*10, y-20, 5, rgba(0x2e86de, 0.25))
						}
					}
				}
			}
		case 3: // lilas, des étoiles et des cœurs
			for y := top + 70; y < bot; y += 240 {
				for x := zx + 60; x < zx+sim.SalZW-60; x += 300 {
					if int(x/300+y/240)%2 == 0 {
						star(dst, x, y, 13, rgba(0xffffff, 0.75))
					} else {
						circle(dst, x-6, y-4, 7, rgba(0xff8fb8, 0.45))
						circle(dst, x+6, y-4, 7, rgba(0xff8fb8, 0.45))
						polygon(dst, []V{{X: x - 13, Y: y}, {X: x + 13, Y: y}, {X: x, Y: y + 14}}, rgba(0xff8fb8, 0.45))
					}
				}
			}
		}
		// l'allée de service (le long du mur de droite) et la salle d'attente (un tapis)
		ax := sim.SalAisleX(z)
		rect(dst, ax-60, top, 120, bot-top, rgba(0xffffff, 0.18))
		roundRect(dst, zx+40, 960, 520, 400, 24, rgba(th.accent, 0.16))
		say(dst, "SALLE D'ATTENTE", zx+300, 1390, 18, true, 0, rgba(th.accent, 0.8))
		say(dst, "SHAMPOING", zx+60, sim.SalSinkY-40, 18, true, -1, rgba(th.accent, 0.7))
		// le paillasson de la porte des clients, celui de la porte du personnel (en haut à droite)
		roundRect(dst, sim.SalDoorX(z)-90, bot-8, 180, 42, 10, rgb(0x6e4322))
		roundRect(dst, zx+1395, top-34, 90, 40, 8, rgb(0x6e4322))
	}
	// l'enseigne de la zone : son nom et ses étoiles (au-dessus des cases des formations)
	sy := sim.SalSignY
	roundRect(dst, zx+380, sy-46, 740, 92, 20, rgb(th.accent))
	roundRect(dst, zx+386, sy-40, 728, 80, 16, rgba(0xffffff, 0.12))
	name := strings.ToUpper(sim.SalZones[z].Name)
	if open {
		say(dst, name, zx+560, sy, 34, true, 0, rgb(0xffffff))
		stars(dst, zx+720, sy, 22, float64(p.SalStars(z)))
	} else {
		say(dst, name, zx+750, sy, 34, true, 0, rgba(0xffffff, 0.75))
	}
	// les formations : une case par coupe (apprise : une plaque) ; au-dessus, les objets qu'elle demande
	if open {
		for c, cut := range sim.SalZones[z].Cuts {
			r := sim.SalCutSlot(z, c)
			n := len(cut.Obj)
			for k, it := range cut.Obj {
				drawItem(dst, it, r.C().X+(float64(k)-float64(n-1)/2)*34, r.Y-24, 14)
			}
			if !p.SalKnows(z, c) {
				continue
			}
			roundRect(dst, r.X, r.Y, r.W, r.H, 14, rgb(th.accent))
			roundRect(dst, r.X+4, r.Y+4, r.W-8, r.H-8, 11, rgba(0xffffff, 0.14))
			drawScissors(dst, r.C().X+6, r.Y+32, 13, rgb(0xffffff))
			sayWrap(dst, cut.Name, r.C().X, r.Y+76, r.W-14, 15, rgb(0xffffff))
			say(dst, "✓ Apprise", r.C().X, r.Y+r.H-20, 14, true, 0, rgba(0xffffff, 0.85))
		}
	}
	// le nom au-dessus de la porte, côté rue
	dx := sim.SalDoorX(z)
	roundRect(dst, dx-110, bot-74, 220, 44, 10, rgb(th.accent))
	say(dst, name, dx, bot-52, 22, true, 0, rgb(0xffffff))
}

// drawSalonStation : les postes, les bacs et les caisses sont dessinés avec leurs clients.
func (g *game) drawSalonStation(dst *ebiten.Image, p *sim.Place, s *sim.Station) bool {
	for _, pre := range []string{"mur_", "caisse_", "bac_", "poste_", "etagere_"} {
		if strings.HasPrefix(s.ID, pre) {
			return true
		}
	}
	return false // (la zone du joueur : vestiaire, kiosque, commandes)
}

// salonDrawables : les meubles, les clients (et leurs parents), les coiffeurs, les bulles.
func (g *game) salonDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	for z := range sim.SalZones {
		z := z
		if !p.SalZoneOpen(z) {
			continue
		}
		th := salThemes[z]
		// la salle d'attente : les chaises
		for k := 0; k < sim.SalWaitN; k++ {
			at := sim.SalWaitAt(z, k)
			ds = append(ds, drawable{x: at.X, y: at.Y - 2, fn: func() { drawSalChair(dst, at, th.accent) }})
		}
		// la caisse
		rb := sim.SalRegBody(z)
		ds = append(ds, drawable{x: rb.C().X, y: rb.Y + rb.H, fn: func() { drawSalCounter(dst, rb, th.accent) }})
	}
	// les étagères des objets
	for z := range sim.SalZones {
		if !p.SalZoneOpen(z) {
			continue
		}
		for _, sh := range p.Salon.Zones[z].Shelves {
			sh := sh
			if !sh.Built {
				continue
			}
			b := sh.Body
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawSalShelf(dst, sh) }})
		}
	}
	for _, s := range p.SalSeatsAll() {
		s := s
		if !s.Built() {
			continue
		}
		th := salThemes[s.Z]
		if s.Bac {
			b := s.St.Body
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawSalSink(dst, s, th.accent) }})
			seat := s.SeatAt()
			ds = append(ds, drawable{x: seat.X, y: seat.Y - 30, fn: func() { drawSalBacChair(dst, s, th.accent) }})
		} else {
			b := s.St.Body
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawSalMirror(dst, s, th.accent, t) }})
			seat := s.SeatAt()
			ds = append(ds, drawable{x: seat.X, y: seat.Y - 4, fn: func() { drawSalStandChair(dst, s, th.accent, t) }})
		}
	}
	// les robots de nettoyage et leur base
	for z := range sim.SalZones {
		if !p.SalZoneOpen(z) || !p.SalRobot(z) {
			continue
		}
		d := sim.SalRobotDock(z)
		ds = append(ds, drawable{x: d.X, y: d.Y - 30, fn: func() { drawSalDock(dst, d) }})
		r := p.Salon.Zones[z].Robot
		ds = append(ds, drawable{x: r.Pos.X, y: r.Pos.Y + 1, fn: func() { drawSalRobot(dst, r, t) }})
	}
	for z := range sim.SalZones {
		z := z
		for _, c := range p.SalClients(z) {
			c := c
			if !c.Visible() {
				continue
			}
			y := c.Pos.Y
			if c.Lying() {
				y = c.Pos.Y + 2
			}
			ds = append(ds, drawable{x: c.Pos.X, y: y, fn: func() { drawSalClient(dst, c, t) }})
			if pa := c.Parent; pa != nil {
				ds = append(ds, drawable{x: pa.Pos.X, y: pa.Pos.Y, fn: func() {
					drawPerson(dst, pa.Pos, pa.Face, pa.WalkT, pa.Moving, lookFrom(pa.Look), nil)
				}})
			}
			ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y + 2000, fn: func() { g.drawSalBubble(dst, p, c, t) }})
		}
		for _, w := range p.SalWorkers(z) {
			a := w.A
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, p.ID, a, t) }})
		}
	}
	return ds
}

// salonLook : la tenue des coiffeurs (une tunique aux couleurs de leur zone).
func salonLook(n int) look {
	lk := lookFrom(n)
	z := (n - 6000) / 100
	if z < 0 || z > 3 {
		z = 0
	}
	lk.shirt = []uint32{0x2b2b33, 0xd2557f, 0x2e86de, 0x9b59b6}[z]
	lk.pants = 0x2b2b33
	lk.apron = 0x1e1e22
	if z > 0 {
		lk.apron = 0xffffff
	}
	return lk
}

// salClientLook : l'allure d'un client, selon sa zone (et ses cheveux longs ou courts).
func salClientLook(c *sim.SalClient) look {
	lk := lookFrom(c.Look)
	girl := sim.SalZones[c.Z].Girl
	lk.woman, lk.long = girl, c.Long
	if !girl {
		lk.skirt = 0
	} else if lk.skirt == 0 && c.Look%3 == 0 {
		lk.skirt = []uint32{0xc0392b, 0x8e44ad, 0x2e86c1, 0xe84393}[c.Look%4]
	}
	if c.Kid {
		lk.hair = []uint32{0x3a2a1a, 0x6b4423, 0xd9a441, 0x1e1e1e, 0xa0522d}[(c.Look/7)%5] // (pas de cheveux blancs)
	}
	return lk
}

// drawSalClient : le client (un enfant : plus petit), assis, debout ou allongé au bac.
func drawSalClient(dst *ebiten.Image, c *sim.SalClient, t float64) {
	lk := salClientLook(c)
	k := 1.0
	if c.Kid {
		k = 0.68
	}
	if c.Lying() {
		scaled(c.Pos.X, c.Pos.Y, k, func() { drawLying(dst, c.Pos, lk, c.Act != nil && !c.Act.Cut, t) })
		return
	}
	if c.Seated() {
		lk.sit, lk.stool = true, true
	}
	if c.Angry {
		lk.mouth = 1
	}
	scaled(c.Pos.X, c.Pos.Y, k, func() { drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, nil) })
}

// drawLying : un client allongé sur le fauteuil du bac, la tête dans le bac (vers le haut) ;
// pendant le shampoing, de la mousse.
func drawLying(dst *ebiten.Image, at V, lk look, foam bool, t float64) {
	x, y := at.X, at.Y
	// les jambes, le corps, la tête (vue de dessus, la tête en haut)
	roundRect(dst, x-14, y+20, 12, 46, 5, rgb(lk.pants))
	roundRect(dst, x+2, y+20, 12, 46, 5, rgb(lk.pants))
	if lk.skirt != 0 {
		roundRect(dst, x-18, y+14, 36, 30, 8, rgb(lk.skirt))
	}
	roundRect(dst, x-19, y-36, 38, 58, 12, rgb(lk.shirt))
	rect(dst, x-26, y-30, 8, 34, rgb(lk.shirt))
	rect(dst, x+18, y-30, 8, 34, rgb(lk.shirt))
	hy := y - 60
	if lk.long {
		roundRect(dst, x-16, hy-34, 32, 40, 12, rgb(lk.hair)) // (les cheveux longs dans le bac)
	}
	circle(dst, x, hy, 16, rgb(lk.skin))
	ellipse(dst, x, hy-9, 16, 9, rgb(lk.hair))
	line(dst, x-6, hy+2, x-2, hy+2, 2, rgb(0x3a2a1a)) // les yeux fermés : on se détend
	line(dst, x+2, hy+2, x+6, hy+2, 2, rgb(0x3a2a1a))
	if foam {
		for k := 0; k < 7; k++ {
			a := float64(k)*0.9 + t*1.5
			circle(dst, x+math.Cos(a)*14, hy-12+math.Sin(a)*7, 7+2*math.Sin(t*3+float64(k)), rgba(0xffffff, 0.92))
		}
	}
}

// drawSalChair : une chaise de la salle d'attente.
func drawSalChair(dst *ebiten.Image, at V, accent uint32) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+4, 30, 8, rgba(0x000000, 0.15))
	roundRect(dst, x-28, y-36, 56, 36, 8, rgb(accent))
	roundRect(dst, x-28, y-62, 56, 30, 8, shade(accent, 0.8))
	rect(dst, x-26, y-2, 5, 10, rgb(0x5a5a5a))
	rect(dst, x+21, y-2, 5, 10, rgb(0x5a5a5a))
}

// drawSalCounter : le comptoir de la caisse (une caisse enregistreuse, une plante).
func drawSalCounter(dst *ebiten.Image, b sim.Rect, accent uint32) {
	ellipse(dst, b.C().X, b.Y+b.H+8, b.W*0.55, 12, rgba(0x000000, 0.16))
	roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(accent))
	rect(dst, b.X, b.Y, b.W, 14, shade(accent, 1.25))
	roundRect(dst, b.X+110, b.Y-26, 80, 40, 6, rgb(0x2b2b33))
	rect(dst, b.X+120, b.Y-20, 60, 14, rgb(0x7ed957))
	roundRect(dst, b.X+20, b.Y-30, 40, 30, 6, rgb(0xa0522d))
	circle(dst, b.X+40, b.Y-44, 20, rgb(0x3f8f3a))
	say(dst, "CAISSE", b.C().X, b.Y+b.H/2+6, 20, true, 0, rgb(0xffffff))
}

// drawSalSink : le bac à shampoing (une vasque, un mitigeur, une douchette).
func drawSalSink(dst *ebiten.Image, s *sim.SalSeat, accent uint32) {
	b := s.St.Body
	ellipse(dst, b.C().X, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.16))
	roundRect(dst, b.X, b.Y, b.W, b.H, 14, rgb(0xf4f6f8))
	ellipse(dst, b.C().X, b.Y+b.H/2+4, b.W/2-16, b.H/2-12, rgb(0x2b2b33))
	ellipse(dst, b.C().X, b.Y+b.H/2+2, b.W/2-20, b.H/2-16, rgb(0xd0d8e0))
	rect(dst, b.C().X-4, b.Y-16, 8, 20, rgb(0xa8b0b8))
	roundRect(dst, b.C().X-18, b.Y-22, 36, 10, 4, rgb(0xc0c8d0))
	_ = accent
}

// drawSalBacChair : le fauteuil inclinable devant le bac.
func drawSalBacChair(dst *ebiten.Image, s *sim.SalSeat, accent uint32) {
	at := s.SeatAt()
	x, y := at.X, at.Y
	ellipse(dst, x, y+72, 40, 10, rgba(0x000000, 0.15))
	roundRect(dst, x-34, y-50, 68, 120, 18, rgb(0x2b2b33))
	roundRect(dst, x-28, y-44, 56, 108, 14, rgb(accent))
	rect(dst, x-40, y-10, 10, 50, rgb(0x2b2b33))
	rect(dst, x+30, y-10, 10, 50, rgb(0x2b2b33))
}

// drawSalMirror : le poste de coiffure : un miroir au mur, une tablette, un sèche-cheveux ;
// des cheveux par terre après une coupe ; les pourboires.
func drawSalMirror(dst *ebiten.Image, s *sim.SalSeat, accent uint32, t float64) {
	b := s.St.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.14))
	roundRect(dst, cx-70, b.Y-6, 140, 56, 12, rgb(0xd8c39a)) // le cadre doré
	roundRect(dst, cx-62, b.Y, 124, 44, 10, rgb(0xcfe8f5))   // le miroir
	line(dst, cx-40, b.Y+8, cx-20, b.Y+36, 4, rgba(0xffffff, 0.7))
	roundRect(dst, b.X, b.Y+44, b.W, 26, 8, rgb(accent)) // la tablette
	rect(dst, b.X, b.Y+44, b.W, 6, shade(accent, 1.2))
	drawScissors(dst, b.X+30, b.Y+57, 12, rgb(0x5a5a5a))
	roundRect(dst, b.X+b.W-46, b.Y+50, 30, 12, 5, rgb(0x2b2b33)) // un peigne
	// le sèche-cheveux sur son pied, à gauche
	hx, hy := cx-86, b.Y+120
	line(dst, hx, hy, hx, hy+60, 4, rgb(0x8a8a8a))
	ellipse(dst, hx, hy+62, 16, 6, rgb(0x6a6a6a))
	roundRect(dst, hx-20, hy-20, 40, 26, 10, rgb(0x2b2b33))
	circle(dst, hx+18, hy-7, 8, rgb(0x4a4a4a))
	if s.Dirty { // des mèches de cheveux par terre
		at := s.SeatAt()
		for k := 0; k < 9; k++ {
			a := float64(k) * 0.7
			px, py := at.X+math.Cos(a)*(30+float64(k%3)*14), at.Y+40+math.Sin(a)*16
			line(dst, px-8, py, px+8, py+math.Sin(a*3)*4, 3, rgba(0x6b4423, 0.85))
		}
		if p := s.CleanT; p > 0 {
			roundRect(dst, at.X-40, at.Y+80, 80, 10, 5, rgba(0x000000, 0.35))
			roundRect(dst, at.X-38, at.Y+82, 76*math.Min(1, p/20), 6, 3, rgb(0x5aa0e0))
		}
	}
	if s.Tips > 0 {
		drawTipCoins(dst, cx+110, b.Y+130, s.Tips, t)
	}
}

// drawSalStandChair : le fauteuil de coiffure (pied chromé), face au miroir.
func drawSalStandChair(dst *ebiten.Image, s *sim.SalSeat, accent uint32, t float64) {
	at := s.SeatAt()
	x, y := at.X, at.Y
	ellipse(dst, x, y+8, 34, 9, rgba(0x000000, 0.18))
	ellipse(dst, x, y+4, 26, 8, rgb(0xb0b8c0))
	rect(dst, x-4, y-14, 8, 18, rgb(0x9aa2aa))
	roundRect(dst, x-30, y-40, 60, 30, 10, rgb(0x2b2b33))
	roundRect(dst, x-26, y-72, 52, 36, 10, rgb(accent)) // le dossier
	rect(dst, x-34, y-40, 8, 22, rgb(0x2b2b33))
	rect(dst, x+26, y-40, 8, 22, rgb(0x2b2b33))
}

// drawScissors : une paire de ciseaux (enseigne, tablette, bulles).
func drawScissors(dst *ebiten.Image, x, y, r float64, c interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) {
	line(dst, x-r, y-r*0.6, x+r, y+r*0.3, r*0.18, c)
	line(dst, x-r, y+r*0.6, x+r, y-r*0.3, r*0.18, c)
	ring(dst, x-r*1.1, y-r*0.7, r*0.35, r*0.14, c)
	ring(dst, x-r*1.1, y+r*0.7, r*0.35, r*0.14, c)
}

// drawSalBubble : au-dessus du client : la coupe qu'il veut et sa patience ; pendant une action,
// l'étape en cours, l'avancement et la chance de réussite.
func (g *game) drawSalBubble(dst *ebiten.Image, p *sim.Place, c *sim.SalClient, t float64) {
	h := 150.0
	if c.Kid {
		h = 115
	}
	if c.Lying() {
		h = 110
	}
	x, y := c.Pos.X, c.Pos.Y-h
	if a := c.Act; a != nil {
		step := a.StepName()
		w := math.Max(170, textWidth(step, 18, true)+40)
		roundRect(dst, x-w/2, y-58, w, 70, 14, rgba(0xffffff, 0.95))
		say(dst, step, x, y-40, 18, true, 0, rgb(0x2b2b33))
		roundRect(dst, x-w/2+12, y-24, w-24, 10, 5, rgba(0x000000, 0.2))
		roundRect(dst, x-w/2+12, y-24, (w-24)*a.Prog(p.SalStepT(c.Z, a.Cut)), 10, 5, rgb(salThemes[c.Z].accent))
		say(dst, tr.F("Réussite : {n} %", "n", itoa(int(math.Round(a.Chance*100)))), x, y-2, 15, false, 0, rgb(0x4a4a4a))
		return
	}
	if c.Leaving() || c.Done {
		return
	}
	// ce qu'il veut : le nom de la coupe (elle est marquée si la zone ne la sait pas encore)
	cut := sim.SalZones[c.Z].Cuts[c.Want].Name
	known := p.SalKnows(c.Z, c.Want)
	w := math.Max(150, textWidth(cut, 17, true)+44)
	if c.Cmd > 0 { // un client de la commande (photo de classe, mariage) : un cadre doré et le cadeau
		roundRect(dst, x-w/2-5, y-55, w+10, 58, 17, rgb(0xf1c40f))
		drawGift(dst, x+w/2+2, y-50, 9)
	}
	roundRect(dst, x-w/2, y-50, w, 48, 14, rgba(0xffffff, 0.93))
	polygon(dst, []V{{X: x - 10, Y: y - 3}, {X: x + 10, Y: y - 3}, {X: x, Y: y + 10}}, rgba(0xffffff, 0.93))
	col := rgb(0x2b2b33)
	if !known {
		col = rgb(0xb0503a)
	}
	drawScissors(dst, x-w/2+20, y-30, 8, rgb(salThemes[c.Z].accent))
	say(dst, cut, x+8, y-30, 17, true, 0, col)
	if c.Waiting() {
		pt := c.Patience()
		pc := uint32(0x7ed957)
		if pt < 0.5 {
			pc = 0xf5a623
		}
		if pt < 0.25 {
			pc = 0xff5a4a
		}
		roundRect(dst, x-w/2+12, y-14, w-24, 7, 3, rgba(0x000000, 0.2))
		roundRect(dst, x-w/2+12, y-14, (w-24)*pt, 7, 3, rgb(pc))
	}
}

// drawSalShelf : une étagère en bois, ses objets sur deux rayons, son nom dessous.
func drawSalShelf(dst *ebiten.Image, sh *sim.Station) {
	b := sh.Body
	rect(dst, b.X+4, b.Y+b.H-4, b.W, 8, rgba(0x000000, 0.15))
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0x8a5a33))
	rect(dst, b.X+5, b.Y+5, b.W-10, b.H/2-8, rgb(0xf3ead8))
	rect(dst, b.X+5, b.Y+b.H/2+3, b.W-10, b.H/2-8, rgb(0xf3ead8))
	per := (sim.SalShelfMax + 1) / 2
	step := (b.W - 16) / float64(per)
	r := math.Min(11, step*0.45)
	for k := 0; k < sh.Stock; k++ {
		row, col := k/per, k%per
		x := b.X + 8 + step*(float64(col)+0.5)
		y := b.Y + b.H/4 + 1 + float64(row)*(b.H/2)
		drawItem(dst, sh.Item, x, y, r)
	}
	sayWrap(dst, sim.Items[sh.Item].Name, b.C().X, b.Y+b.H+18, b.W+20, 13, rgb(0x4a4a4a))
}

// sayWrap : un texte centré sur plusieurs lignes (au plus 3), centré verticalement en y.
func sayWrap(dst *ebiten.Image, s string, x, y, maxW, size float64, c color.Color) {
	ls := wrap(s, size, maxW, true)
	if len(ls) > 3 {
		ls = ls[:3]
	}
	y0 := y - float64(len(ls)-1)*size*0.55
	for i, l := range ls {
		tr.Seen(l)
		say(dst, l, x, y0+float64(i)*size*1.1, size, true, 0, c)
	}
}

// drawSalDock : la base de recharge du robot.
func drawSalDock(dst *ebiten.Image, d V) {
	roundRect(dst, d.X-34, d.Y-44, 68, 26, 8, rgb(0x4a4d55))
	rect(dst, d.X-22, d.Y-38, 44, 6, rgb(0x2b2b33))
	circle(dst, d.X+20, d.Y-31, 3, rgb(0x7ed957))
	roundRect(dst, d.X-40, d.Y-20, 80, 14, 6, rgba(0x4a4d55, 0.5))
}

// drawSalRobot : le robot rond (ses brosses tournent quand il nettoie).
func drawSalRobot(dst *ebiten.Image, r *sim.SalRobot, t float64) {
	x, y := r.Pos.X, r.Pos.Y
	ellipse(dst, x+3, y+6, 30, 12, rgba(0x000000, 0.2))
	if r.Cleaning {
		for k := 0; k < 3; k++ {
			a := t*14 + float64(k)*2.1
			line(dst, x-20, y+4, x-20+math.Cos(a)*12, y+4+math.Sin(a)*5, 2, rgb(0x8a8d93))
			line(dst, x+20, y+4, x+20+math.Cos(-a)*12, y+4+math.Sin(-a)*5, 2, rgb(0x8a8d93))
		}
	}
	ellipse(dst, x, y, 28, 14, rgb(0x2b2b33))
	ellipse(dst, x, y-4, 26, 12, rgb(0x5a5e66))
	ellipse(dst, x, y-5, 12, 6, rgb(0x3a3d44))
	led := uint32(0x7ed957)
	if r.Cleaning && int(t*4)%2 == 0 {
		led = 0x4fc3f7
	}
	circle(dst, x+r.Face.X*16, y-4+r.Face.Y*6, 3, rgb(led))
}
