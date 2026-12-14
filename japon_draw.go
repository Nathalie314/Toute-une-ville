package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le restaurant japonais (sim/japon.go) : en haut, la cuisine (la réserve, le cuiseur à riz, les plans de
// travail des chefs, le distilleur) ; le tapis roulant en fait le tour et plonge dans la salle en cinq
// comptoirs bordés de tabourets ; en bas, la caisse et la porte.

const (
	japRed   = 0xb8322a
	japWood  = 0xc89b6a
	japDark  = 0x3a2a22
	japIndig = 0x2b3a67
)

// japOwnStation : les meubles que le restaurant dessine lui-même (japonDrawables).
func japOwnStation(s *sim.Station) bool {
	for _, pre := range []string{"mur_", "reserve_", "plan_", "cuiseur", "distillerie", "theiere", "caisse"} {
		if strings.HasPrefix(s.ID, pre) {
			return true
		}
	}
	return false
}

// japonLook : les chefs (veste blanche, tablier indigo, bandeau) et la caissière (kimono rouge).
func japonLook(n int) look {
	lk := lookFrom(n)
	lk.shirt, lk.apron, lk.pants = 0xf4f1ea, japIndig, 0x2b2b33
	lk.hat, lk.hatC = 3, 0xffffff
	return lk
}

// japonGround : la route, le parking, le bâtiment, les sols, le tapis roulant et ce qu'il porte.
func (g *game) japonGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	road(dst, tl, br, sim.RoadY)
	// (13/12) la route du nord : les camions des livraisons, au-dessus de la cuisine
	ry := sim.JapRoadY
	rect(dst, tl.X-10, ry, br.X-tl.X+20, 130, rgb(0x6f6f6f))
	for x := math.Floor(tl.X/120) * 120; x < br.X; x += 120 {
		rect(dst, x, ry+62, 60, 6, rgb(0xf2f2f2))
	}
	japParking(dst, p, tl, br)
	x0, x1 := sim.JapX0-30, sim.JapW-sim.JapX0+30
	rect(dst, x0-200, sim.JapBot+26, x1-x0+400, sim.RoadY-sim.JapBot-26, rgb(0xd5cfc4))
	for x := x0 - 200; x < x1+200; x += 90 {
		line(dst, x, sim.JapBot+26, x, sim.RoadY, 1.2, rgba(0x9a948a, 0.5))
	}
	slab(dst, x0, sim.JapTop-30, x1-x0, sim.JapBot-sim.JapTop+56, 10, 12, 0xb9b2a6)
	// la cuisine : un carrelage blanc
	rect(dst, sim.JapX0, sim.JapTop, sim.JapW-2*sim.JapX0, sim.JapMid-sim.JapTop, rgb(0xeceae4))
	for x := sim.JapX0; x < sim.JapW-sim.JapX0; x += 60 {
		line(dst, x, sim.JapTop, x, sim.JapMid, 1, rgba(0xb8b4aa, 0.6))
	}
	for y := sim.JapTop; y < sim.JapMid; y += 60 {
		line(dst, sim.JapX0, y, sim.JapW-sim.JapX0, y, 1, rgba(0xb8b4aa, 0.6))
	}
	// la salle : un parquet clair, des tatamis dans les allées
	rect(dst, sim.JapX0, sim.JapMid, sim.JapW-2*sim.JapX0, sim.JapBot-sim.JapMid, rgb(0xe3c9a0))
	for y := sim.JapMid; y < sim.JapBot; y += 36 {
		line(dst, sim.JapX0, y, sim.JapW-sim.JapX0, y, 1, rgba(0xa8875a, 0.35))
	}
	for i := 0; i <= sim.JapFinger; i++ { // (les allées entre les comptoirs)
		ax := sim.JapFingerX(0) - 275 + float64(i)*550
		roundRect(dst, ax-70, sim.JapMid+60, 140, 500, 6, rgb(0xcfc28a))
		strokeRect(dst, ax-70, sim.JapMid+60, 140, 500, 3, rgb(0x5b4a2a))
	}
	for _, s := range p.Stations {
		if strings.HasPrefix(s.ID, "mur_") {
			b := s.Body
			rect(dst, b.X, b.Y, b.W, b.H, rgb(0xf4efe8))
			rect(dst, b.X, b.Y+b.H-6, b.W, 6, rgb(0xcfc7ba))
		}
	}
	// les comptoirs (du bois, autour du tapis), puis le tapis et ce qu'il porte
	for i := 0; i < sim.JapFinger; i++ {
		cx := sim.JapFingerX(i)
		roundRect(dst, cx-78, sim.JapMid-10, 156, sim.JapFingY-sim.JapMid+60, 18, rgb(0x8a5a33))
		roundRect(dst, cx-72, sim.JapMid-6, 144, sim.JapFingY-sim.JapMid+50, 16, rgb(japWood))
	}
	pts := sim.JapLoop()
	for i := 1; i < len(pts); i++ {
		line(dst, pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, 52, rgb(0x55585c))
	}
	for i := 1; i < len(pts); i++ {
		line(dst, pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, 40, rgb(0x7a7e84))
	}
	for _, q := range pts {
		circle(dst, q.X, q.Y, 26, rgb(0x55585c))
		circle(dst, q.X, q.Y, 20, rgb(0x7a7e84))
	}
	// les lattes du tapis, qui avancent avec lui
	L := sim.JapBeltLen()
	off := 0.0
	if j := p.Jap; j != nil {
		off = j.Off
	}
	for s := math.Mod(off, 40); s < L; s += 40 {
		a, b := sim.JapBeltAt(s-1), sim.JapBeltAt(s+1)
		d := b.Sub(a)
		if d.Len() == 0 {
			continue
		}
		n := V{X: -d.Y, Y: d.X}.Norm().Mul(18)
		c := sim.JapBeltAt(s)
		line(dst, c.X-n.X, c.Y-n.Y, c.X+n.X, c.Y+n.Y, 1.5, rgba(0x3a3d42, 0.55))
	}
	if j := p.Jap; j != nil {
		for i, pl := range j.Belt {
			if !pl.Has {
				continue
			}
			c := p.JapPlateAt(i)
			if c.X < tl.X-40 || c.X > br.X+40 || c.Y < tl.Y-40 || c.Y > br.Y+40 {
				continue
			}
			japPlate(dst, c, pl.It)
		}
	}
	// l'enseigne, au-dessus de la porte, et ses lanternes
	cx := sim.JapDoorX
	tw := textWidth(tr.T("RESTAURANT JAPONAIS"), 30, true) + 80
	roundRect(dst, cx-tw/2, sim.JapBot+40, tw, 54, 10, rgb(japDark))
	say(dst, "RESTAURANT JAPONAIS", cx, sim.JapBot+67, 30, true, 0, rgb(0xf7e7c4))
	for _, lx := range []float64{cx - tw/2 - 46, cx + tw/2 + 46} {
		japLantern(dst, lx, sim.JapBot+67)
	}
	// le rideau de la porte (noren)
	for k := 0; k < 4; k++ {
		rect(dst, cx-104+float64(k)*52, sim.JapBot-4, 48, 34, rgb(japIndig))
	}
	g.backTruck(dst, p)
}

// japParking : le parking sous la route (un passage piéton en face de la porte).
func japParking(dst *ebiten.Image, p *sim.Place, tl, br V) {
	const roadY = sim.RoadY
	rect(dst, tl.X-10, roadY+162, br.X-tl.X+20, sim.ParkTop-roadY-162, rgb(0xc9c3b8))
	x0, x1, _ := p.ParkX()
	roundRect(dst, x0-12, sim.ParkTop-12, x1-x0+24, sim.ParkBot-sim.ParkTop+24, 18, rgb(0x9a9a92))
	roundRect(dst, x0, sim.ParkTop, x1-x0, sim.ParkBot-sim.ParkTop, 12, rgb(0x5f6368))
	for _, ex := range []float64{p.ParkEntry(), p.ParkExit()} {
		rect(dst, ex-50, roadY+150, 100, sim.ParkTop-roadY-150+2, rgb(0x5f6368))
	}
	dx := sim.JapDoorX
	rect(dst, dx-76, roadY+4, 152, 142, rgb(0x6b6f74))
	for y := roadY + 12.0; y < roadY+140; y += 26 {
		rect(dst, dx-70, y, 140, 14, rgb(0xf2f2e6))
	}
	for y := sim.ParkTop + 8; y < sim.ParkBot-8; y += 30 {
		rect(dst, dx-34, y, 68, 16, rgba(0xf2f2e6, 0.9))
	}
	for _, s := range p.Parks {
		top := s.Pos.Y - 55
		line(dst, s.Pos.X-40, top, s.Pos.X-40, top+110, 3, rgba(0xffffff, 0.8))
		line(dst, s.Pos.X+40, top, s.Pos.X+40, top+110, 3, rgba(0xffffff, 0.8))
	}
}

// japLantern : une lanterne ronde en papier rouge (13/12, d'après ses images : nervures, chapeaux noirs,
// nœud au-dessus, pompon noir dessous) ; (x, y) : son centre, r : son rayon.
func japLantern(dst *ebiten.Image, x, y float64) { japLanternR(dst, x, y, 22) }

func japLanternR(dst *ebiten.Image, x, y, r float64) {
	line(dst, x, y-r-24, x, y-r*0.9, 2, rgb(japDark))
	circle(dst, x, y-r-16, 3.5, rgb(japDark)) // (le nœud)
	ellipse(dst, x, y, r, r*0.9, rgb(0xd8322a))
	for k := -2.0; k <= 2; k++ { // les nervures
		h := r * 0.86 * math.Sqrt(1-k*k*0.12)
		ellipse(dst, x+k*r*0.34, y, 1.1, h, rgba(0xff8a6a, 0.75))
	}
	line(dst, x-r*0.75, y-r*0.55, x+r*0.75, y-r*0.55, 1.2, rgba(0xf2c230, 0.8))
	line(dst, x-r*0.75, y+r*0.55, x+r*0.75, y+r*0.55, 1.2, rgba(0xf2c230, 0.8))
	rect(dst, x-r*0.55, y-r*0.9-6, r*1.1, 8, rgb(0x1e1a1a))
	rect(dst, x-r*0.55, y+r*0.9-2, r*1.1, 8, rgb(0x1e1a1a))
	for k := -2.0; k <= 2; k++ { // le pompon
		line(dst, x+k*r*0.1, y+r*0.9+6, x+k*r*0.14, y+r*0.9+6+r*0.9, 2, rgb(0x1e1a1a))
	}
}

// drawJapTorii : le portique rouge devant la porte (les clients passent dessous) ; (cx, gy) : le sol au milieu.
func drawJapTorii(dst *ebiten.Image, cx, gy float64) {
	const red, dk = 0xd8402e, 0x1e1a1a
	for _, d := range []float64{-1, 1} {
		ellipse(dst, cx+d*125+6, gy+2, 24, 6, rgba(0x000000, 0.2))
		rect(dst, cx+d*125-11, gy-180, 22, 180, rgb(red))
		rect(dst, cx+d*125-11, gy-180, 6, 180, rgba(0xffffff, 0.15))
		rect(dst, cx+d*125-14, gy-16, 28, 16, rgb(dk))
	}
	rect(dst, cx-152, gy-140, 304, 13, rgb(red)) // (le nuki)
	rect(dst, cx-10, gy-170, 20, 30, rgb(dk))    // (la plaque)
	rect(dst, cx-162, gy-182, 324, 13, rgb(red))
	polygon(dst, []V{{X: cx - 182, Y: gy - 200}, {X: cx + 182, Y: gy - 200}, {X: cx + 166, Y: gy - 182}, {X: cx - 166, Y: gy - 182}}, rgb(dk))
}

// drawJapSakura : un cerisier en fleurs, ses pétales qui tombent et une lanterne à une branche.
func drawJapSakura(dst *ebiten.Image, x, gy, t float64) {
	ellipse(dst, x+10, gy+2, 90, 16, rgba(0x000000, 0.18))
	brown := rgb(0x4a3328)
	line(dst, x, gy, x-6, gy-110, 18, brown)
	line(dst, x-6, gy-105, x-55, gy-150, 9, brown)
	line(dst, x-4, gy-108, x+60, gy-140, 9, brown)
	line(dst, x+40, gy-130, x+78, gy-118, 5, brown)
	cols := []uint32{0xf7b6c8, 0xf9cdd9, 0xe98aa6, 0xfbe0e8}
	for k := 0; k < 26; k++ {
		a := float64(k) * 2.399
		d := 20 + float64((k*37)%70)
		circle(dst, x+math.Cos(a)*d*1.15, gy-170+math.Sin(a)*d*0.7, 24+float64(k%3)*5, rgba(cols[k%4], 0.95))
	}
	for k := 0; k < 8; k++ { // les pétales
		f := float64(k)
		py := math.Mod(t*22+f*31, 150)
		px := x - 100 + math.Mod(f*47, 200) + math.Sin(t*1.5+f)*12 + py*0.2
		ellipse(dst, px, gy-130+py, 4, 2.6, rgba(0xf7b6c8, 0.9*(1-py/150)))
	}
	japLanternR(dst, x+78, gy-80, 18)
}

// drawJapFan : un grand éventail (soleil rouge) sur son pied, dans la salle.
func drawJapFan(dst *ebiten.Image, x, gy float64) {
	ellipse(dst, x+6, gy+2, 60, 10, rgba(0x000000, 0.18))
	line(dst, x-40, gy, x, gy-50, 5, rgb(0x1e1a1a))
	line(dst, x+40, gy, x, gy-50, 5, rgb(0x1e1a1a))
	c := V{X: x, Y: gy - 50}
	var pts []V
	pts = append(pts, c)
	for k := 0; k <= 16; k++ {
		a := math.Pi*1.12 + float64(k)/16*math.Pi*0.76
		pts = append(pts, V{X: c.X + math.Cos(a)*100, Y: c.Y + math.Sin(a)*100})
	}
	polygon(dst, pts, rgb(0xf6f0e2))
	circle(dst, c.X, c.Y-62, 22, rgb(0xd8322a))
	for k := 0; k <= 16; k += 2 {
		a := math.Pi*1.12 + float64(k)/16*math.Pi*0.76
		line(dst, c.X+math.Cos(a)*30, c.Y+math.Sin(a)*30, c.X+math.Cos(a)*100, c.Y+math.Sin(a)*100, 1, rgba(0x6a5a4a, 0.5))
	}
	ellipse(dst, c.X, c.Y-2, 26, 10, rgb(0x1e1a1a)) // (les branches noires du bas)
	circle(dst, c.X, c.Y, 4, rgb(0xf2c230))
}

// drawJapDaruma : deux darumas rouges sur une petite étagère de bois.
func drawJapDaruma(dst *ebiten.Image, x, gy float64) {
	ellipse(dst, x+6, gy+2, 70, 10, rgba(0x000000, 0.18))
	roundRect(dst, x-70, gy-26, 140, 26, 4, rgb(0x7a5236))
	rect(dst, x-70, gy-26, 140, 6, rgb(0x9a6c48))
	for i, d := range []float64{-30, 32} {
		r := 30.0 - float64(i)*6
		cx, cy := x+d, gy-26-r
		ellipse(dst, cx, cy, r, r*1.05, rgb(0xd8322a))
		ellipse(dst, cx, cy-r*0.12, r*0.62, r*0.5, rgb(0xfdf6ea))
		circle(dst, cx-r*0.24, cy-r*0.15, r*0.12, rgb(0x1e1a1a))
		circle(dst, cx+r*0.24, cy-r*0.15, r*0.12, rgb(0x1e1a1a))
		line(dst, cx-r*0.4, cy-r*0.42, cx-r*0.1, cy-r*0.36, 2, rgb(0x1e1a1a))
		line(dst, cx+r*0.4, cy-r*0.42, cx+r*0.1, cy-r*0.36, 2, rgb(0x1e1a1a))
		for _, e := range []float64{-1, 1} {
			line(dst, cx+e*r*0.3, cy+r*0.5, cx+e*r*0.5, cy+r*0.85, 2.4, rgb(0xf2c230))
		}
	}
}

// japPlate : une assiette sur le tapis (sa couleur dit son prix, comme dans les vrais bars à sushis).
func japPlate(dst *ebiten.Image, c V, it sim.Item) {
	col := uint32(0xf4f1ea)
	if k := sim.JapDishK(it); k >= 0 {
		col = []uint32{0xf4f1ea, 0x7fb3d5, 0xf1c40f, 0xe07a5f, 0x3a3a3a}[min(4, k/3)]
	}
	ellipse(dst, c.X+2, c.Y+4, 22, 10, rgba(0x000000, 0.25))
	circle(dst, c.X, c.Y, 21, rgb(col))
	circle(dst, c.X, c.Y, 16, rgb(0xfdfbf6))
	drawItem(dst, it, c.X, c.Y-2, 13)
}

// japonDrawables : la réserve, les machines, les plans de travail, les chefs, les tabourets, les clients.
func (g *game) japonDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	j := p.Jap
	for _, s := range p.Stations {
		s := s
		b := s.Body
		switch {
		case strings.HasPrefix(s.ID, "reserve_"):
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapPallet(dst, s) }})
		case s.ID == "cuiseur" && s.Built:
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapCooker(dst, s, t) }})
		case s.ID == "distillerie" && s.Built:
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapDistiller(dst, s, t) }})
		case s.ID == "theiere" && s.Built:
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapTeapot(dst, s, t) }})
		case strings.HasPrefix(s.ID, "plan_") && s.Built:
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapBench(dst, b, s.Item) }})
		case s.ID == "caisse":
			ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawJapRegister(dst, b, p.JapCashierHired(), t) }})
		}
	}
	// des bambous en pot dans la salle (contre les murs) et devant la porte
	for i, at := range []V{{X: sim.JapX0 + 70, Y: 700}, {X: sim.JapW - sim.JapX0 - 70, Y: 700}, {X: sim.JapX0 + 70, Y: sim.JapBot - 40},
		{X: sim.JapW - sim.JapX0 - 70, Y: sim.JapBot - 40}, {X: sim.JapDoorX - 260, Y: sim.JapBot + 120}, {X: sim.JapDoorX + 260, Y: sim.JapBot + 120}} {
		at, i := at, i
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { upright(at.X, at.Y, func() { drawJapBamboo(dst, at, i) }) }})
	}
	// la décoration (13/12, d'après ses images) : le torii devant la porte, le cerisier en fleurs en face du
	// maneki-neko, un grand éventail et des darumas dans la salle (à gauche : la file de la caisse est à droite)
	deco := []struct {
		at V
		fn func(V)
	}{
		{V{X: sim.JapDoorX, Y: sim.JapBot + 300}, func(a V) { drawJapTorii(dst, a.X, a.Y) }},
		{V{X: sim.JapDoorX - 430, Y: sim.JapBot + 235}, func(a V) { drawJapSakura(dst, a.X, a.Y, t) }},
		{V{X: 800, Y: sim.JapBot - 120}, func(a V) { drawJapFan(dst, a.X, a.Y) }},
		{V{X: 450, Y: sim.JapBot - 120}, func(a V) { drawJapDaruma(dst, a.X, a.Y) }},
		// (la salle, remplie : « le restaurant reste trop vide » — à gauche et à droite des comptoirs, et en bas)
		{V{X: 3450, Y: 1300}, func(a V) { drawJapScreen(dst, a.X, a.Y) }},
		{V{X: 3500, Y: 1000}, func(a V) { drawJapBarrels(dst, a.X, a.Y) }},
		{V{X: 3250, Y: 760}, func(a V) { drawJapBonsai(dst, a.X, a.Y) }},
		{V{X: 560, Y: 980}, func(a V) { drawJapBonsai(dst, a.X, a.Y) }},
		{V{X: 2400, Y: 860}, func(a V) { drawJapBonsai(dst, a.X, a.Y) }},
		{V{X: 1050, Y: 860}, func(a V) { drawJapBonsai(dst, a.X, a.Y) }},
	}
	flat := []struct {
		at V
		fn func(V)
	}{
		{V{X: 275, Y: 300}, func(a V) { drawJapKoiPond(dst, a.X, a.Y, 125, 180, t) }},
		{V{X: 290, Y: 780}, func(a V) { drawJapLowTable(dst, a.X, a.Y, japIndig) }},
		{V{X: 2650, Y: 1010}, func(a V) { drawJapLowTable(dst, a.X, a.Y, japIndig) }},
		{V{X: 3530, Y: 250}, func(a V) { drawJapLowTable(dst, a.X, a.Y, japRed) }},
	}
	for _, d := range flat {
		d := d
		ds = append(ds, drawable{x: d.at.X, y: d.at.Y - 150, fn: func() { d.fn(d.at) }})
	}
	ds = append(ds, drawable{x: 1000, y: sim.JapBot - 60, fn: func() { // la guirlande, le long du mur du bas (pas devant la porte)
		upright(1000, sim.JapBot-60, func() {
			drawJapGarland(dst, sim.JapX0+140, sim.JapDoorX-170, sim.JapBot-90)
			drawJapGarland(dst, sim.JapDoorX+170, sim.JapW-sim.JapX0-140, sim.JapBot-90)
		})
	}})
	for _, d := range deco {
		d := d
		ds = append(ds, drawable{x: d.at.X, y: d.at.Y, fn: func() { upright(d.at.X, d.at.Y, func() { d.fn(d.at) }) }})
	}
	// le grand maneki-neko de la devanture, sur son socle, à droite de la porte (13/12)
	mx, my := sim.JapDoorX+430, sim.JapBot+235
	ds = append(ds, drawable{x: mx, y: my, fn: func() {
		upright(mx, my, func() {
			ellipse(dst, mx+6, my+4, 62, 12, rgba(0x000000, 0.2))
			roundRect(dst, mx-55, my-34, 110, 38, 6, rgb(0x8c8478))
			roundRect(dst, mx-50, my-34, 100, 12, 4, rgb(0xa79f92))
			drawManekiNeko(dst, mx, my-30, 0.9, t)
		})
	}})
	if j == nil {
		return ds
	}
	if p.JapCashierHired() { // la caissière, en kimono
		at := V{X: 2030, Y: sim.JapRegY - 30}
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() {
			lk := lookFrom(4242)
			lk.woman, lk.skirt, lk.shirt = true, japRed, japRed
			drawPerson(dst, at, V{Y: 1}, 0, false, lk, nil)
		}})
	}
	// les tabourets achetés
	n := p.JapStoolsNow()
	for i := 0; i < n; i++ {
		at := sim.JapStool(i)
		ds = append(ds, drawable{x: at.X, y: at.Y - 4, fn: func() {
			ellipse(dst, at.X+3, at.Y+6, 22, 8, rgba(0x000000, 0.2))
			rect(dst, at.X-3, at.Y-6, 6, 14, rgb(0x5a5a5a))
			ellipse(dst, at.X, at.Y-8, 20, 10, rgb(japRed))
			ellipse(dst, at.X, at.Y-10, 15, 6, rgb(0xd9483e))
		}})
	}
	for _, c := range j.Chefs {
		c := c
		if !p.JapHas(c.K) {
			continue
		}
		a := c.A
		ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() { drawAgent(dst, p.ID, a, t) }})
		if c.Cooking() {
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y + 2000, fn: func() {
				drawBijProgress(dst, a.Pos.X, a.Pos.Y-150, c.Prog(p), sim.JapDish(c.K), japRed)
			}})
		}
	}
	for _, c := range j.Clients {
		c := c
		if !c.Visible() {
			continue
		}
		ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y, fn: func() { drawJapClient(dst, c) }})
		if c.Seated() || c.InQueue() { // (au comptoir : ce qu'il attend ; dans la file : sa patience)
			ds = append(ds, drawable{x: c.Pos.X, y: c.Pos.Y + 2000, fn: func() { drawJapWants(dst, p, c) }})
		}
	}
	return ds
}

// drawJapBamboo : un bambou dans un pot de céramique noire.
func drawJapBamboo(dst *ebiten.Image, at V, seed int) {
	ellipse(dst, at.X+4, at.Y+4, 34, 10, rgba(0x000000, 0.2))
	roundRect(dst, at.X-26, at.Y-40, 52, 42, 8, rgb(0x2b2b33))
	rect(dst, at.X-26, at.Y-40, 52, 6, rgb(0x4a4a55))
	for k := 0; k < 3; k++ {
		x := at.X - 12 + float64(k)*12
		h := 150 + float64((seed*37+k*53)%60)
		line(dst, x, at.Y-40, x+float64(k-1)*6, at.Y-40-h, 5, rgb(0x6a9a3a))
		for y := 30.0; y < h; y += 34 {
			yy := at.Y - 40 - y
			line(dst, x-3, yy, x+3, yy, 2, rgb(0x4a7a2a))
			ellipse(dst, x+float64(2*(k%2)-1)*16, yy-6, 14, 5, rgb(0x7fb54a))
		}
	}
}

// drawJapClient : un client (assis au comptoir, ou en marche).
func drawJapClient(dst *ebiten.Image, c *sim.JapClient) {
	lk := lookFrom(c.Look)
	lk.woman = c.Woman
	if !c.Woman {
		lk.skirt = 0
	}
	lk.sit = c.Seated()
	lk.stool = c.Seated()
	var carry []sim.Item
	if c.Eating != 0 {
		carry = []sim.Item{c.Eating}
	}
	drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, carry)
}

// drawJapWants : au-dessus d'un client assis, les plats qu'il attend, sa jauge de bonheur, sa patience.
func drawJapWants(dst *ebiten.Image, p *sim.Place, c *sim.JapClient) {
	x, y := c.Pos.X, c.Pos.Y-160
	ws := c.Wants()
	if c.Seated() && c.EatT <= 0 && len(ws) > 0 {
		n := min(len(ws), 5)
		w := float64(n)*34 + 12
		roundRect(dst, x-w/2, y-34, w, 40, 12, rgba(0xffffff, 0.93))
		for i := 0; i < n; i++ {
			drawItem(dst, ws[i], x-w/2+23+float64(i)*34, y-14, 13)
		}
		y += 10
	}
	pt := c.Patience(p)
	pc := uint32(0x7ed957)
	if pt < 0.5 {
		pc = 0xf5a623
	}
	if pt < 0.25 {
		pc = 0xff5a4a
	}
	roundRect(dst, x-40, y, 80, 8, 4, rgba(0x000000, 0.25))
	roundRect(dst, x-40, y, 80*pt, 8, 4, rgb(pc))
	// la jauge de bonheur : un petit visage
	hc := uint32(0xf5c542)
	if c.Happy < 0.4 {
		hc = 0xe0a060
	}
	circle(dst, x+54, y+4, 10, rgb(hc))
	circle(dst, x+50, y+1, 1.6, rgb(japDark))
	circle(dst, x+58, y+1, 1.6, rgb(japDark))
	if c.Happy >= 0.5 {
		line(dst, x+49, y+7, x+54, y+10, 1.6, rgb(japDark))
		line(dst, x+54, y+10, x+59, y+7, 1.6, rgb(japDark))
	} else {
		line(dst, x+49, y+10, x+54, y+7, 1.6, rgb(japDark))
		line(dst, x+54, y+7, x+59, y+10, 1.6, rgb(japDark))
	}
}

// drawJapPallet : une palette de la réserve (des caisses, l'icône du produit, le stock).
func drawJapPallet(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0xa77d4f))
	for y := b.Y + 12; y < b.Y+b.H; y += 30 {
		rect(dst, b.X+6, y, b.W-12, 8, rgb(0x8a6238))
	}
	n := min(6, (s.Pile+7)/8)
	for i := 0; i < n; i++ {
		cx := b.X + 28 + float64(i%3)*46
		cy := b.Y + b.H - 30 - float64(i/3)*36
		roundRect(dst, cx-20, cy-16, 40, 32, 4, rgb(0xd9b98a))
		strokeRect(dst, cx-20, cy-16, 40, 32, 2, rgb(0x8a6238))
	}
	drawItem(dst, s.Item, b.X+24, b.Y+20, 15)
	roundRect(dst, b.X+b.W-58, b.Y+6, 52, 26, 8, rgba(0x2b2140, 0.85))
	say(dst, itoa(s.Pile), b.X+b.W-32, b.Y+19, 16, true, 0, rgb(0xffffff))
}

// drawJapCooker : le cuiseur à riz (une grosse cuve inox, sa vapeur, le tuyau vers la palette de riz).
func drawJapCooker(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	line(dst, b.X+b.W, b.Y+40, b.X+b.W+40, b.Y+40, 8, rgb(0x8a8f96)) // (branché sur la palette de riz)
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 14, rgb(0xb8bec6))
	ellipse(dst, b.C().X, b.Y+26, b.W*0.42, 18, rgb(0xdfe3e8))
	ellipse(dst, b.C().X, b.Y+26, b.W*0.32, 12, rgb(0xf4f6f8))
	for k := 0; k < 3; k++ {
		ph := math.Mod(t*0.7+float64(k)*0.33, 1)
		circle(dst, b.C().X-30+float64(k)*30, b.Y+10-ph*40, 8+ph*6, rgba(0xffffff, 0.6*(1-ph)))
	}
	rect(dst, b.X+20, b.Y+b.H-36, b.W-40, 26, rgb(0x6a6f76))
	say(dst, itoa(s.Stock), b.C().X, b.Y+b.H-23, 16, true, 0, rgb(0xffffff))
	drawItem(dst, sim.RizCuit, b.X+b.W-26, b.Y+b.H-23, 11)
	sign(dst, b.C().X, b.Y-18, "Cuiseur à riz")
}

// drawJapTeapot : la théière (14/12) : une grande bouilloire de fonte sur son meuble, sa vapeur, les tasses
// qui attendent ; le tuyau de sortie vers le tapis, à gauche.
func drawJapTeapot(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y+40, b.W, b.H-40, 10, rgb(0x6a4a2a))
	cx, cy := b.X+120, b.Y+58
	ellipse(dst, cx, cy, 52, 40, rgb(0x2e3a34))
	ellipse(dst, cx-16, cy-14, 14, 9, rgba(0xffffff, 0.18))
	line(dst, cx-48, cy-4, cx-78, cy-24, 8, rgb(0x2e3a34)) // (le bec)
	ellipse(dst, cx, cy-40, 18, 7, rgb(0x3e4a44))
	circle(dst, cx, cy-48, 5, rgb(0x3e4a44))
	line(dst, b.X, b.Y+95, b.X-40, b.Y+95, 6, rgb(0x8a8f96)) // (la sortie, sur le tapis)
	for k := 0; k < 3; k++ {
		ph := math.Mod(t*0.6+float64(k)*0.33, 1)
		circle(dst, cx-78-float64(k)*4, cy-30-ph*40, 5+ph*5, rgba(0xffffff, 0.55*(1-ph)))
	}
	for k := 0; k < min(s.Stock, 4); k++ {
		drawItem(dst, sim.TheVert, b.X+30+float64(k)*40, b.Y+b.H-18, 12)
	}
	sign(dst, b.C().X, b.Y-18, "Théière")
}

// drawJapDistiller : le distilleur à saké (un alambic de cuivre, des bouteilles qui attendent).
func drawJapDistiller(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y+40, b.W, b.H-40, 10, rgb(0x8a5a33))
	circle(dst, b.X+70, b.Y+60, 46, rgb(0xc8753a))
	circle(dst, b.X+58, b.Y+48, 14, rgba(0xffffff, 0.35))
	line(dst, b.X+70, b.Y+14, b.X+150, b.Y+30, 7, rgb(0xb06a32))
	line(dst, b.X+150, b.Y+30, b.X+150, b.Y+100, 7, rgb(0xb06a32))
	line(dst, b.X+b.W, b.Y+95, b.X+b.W+40, b.Y+95, 6, rgb(0x8a8f96)) // (la sortie, sur le tapis)
	for k := 0; k < s.Stock; k++ {
		drawItem(dst, sim.Sake, b.X+30+float64(k)*40, b.Y+b.H-18, 12)
	}
	if math.Mod(t, 1) < 0.5 {
		circle(dst, b.X+150, b.Y+108, 4, rgba(0xdfe7ee, 0.9))
	}
	sign(dst, b.C().X, b.Y-18, "Distilleur à saké")
}

// drawJapBench : le plan de travail d'un chef (planche à découper, couteau ; son plat dessus).
func drawJapBench(dst *ebiten.Image, b sim.Rect, it sim.Item) {
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0xa8adb4))
	roundRect(dst, b.X+4, b.Y+4, b.W-8, b.H-14, 4, rgb(0xdfe3e8))
	roundRect(dst, b.X+18, b.Y+10, 70, 30, 4, rgb(0xd9b98a))
	line(dst, b.X+100, b.Y+20, b.X+140, b.Y+30, 3, rgb(0x6a6f76))
	drawItem(dst, it, b.X+53, b.Y+24, 12)
	say(dst, sim.Items[it].Name, b.C().X, b.Y+b.H+16, 14, true, 0, rgb(japDark))
}

// drawJapRegister : la caisse (un comptoir de bois sombre, la caisse enregistreuse, un chat porte-bonheur).
func drawJapRegister(dst *ebiten.Image, b sim.Rect, hired bool, t float64) {
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(japDark))
	roundRect(dst, b.X+4, b.Y+4, b.W-8, b.H-20, 6, rgb(0x6a4a3a))
	roundRect(dst, b.X+90, b.Y-14, 80, 40, 6, rgb(0x2b2b33))
	rect(dst, b.X+100, b.Y-8, 60, 14, rgb(0x7ed957))
	// le maneki-neko, qui fait signe
	drawManekiNeko(dst, b.X+b.W-40, b.Y+24, 0.3, t)
	if !hired {
		say(dst, "Caisse", b.C().X, b.Y+b.H+16, 15, true, 0, rgb(japDark))
	}
}

// japonHint : les premiers conseils (le premier chef, la caisse, les ingrédients).
func (g *game) japonHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if !p.JapHas(0) {
		for _, u := range p.Unlocks {
			if u.ID == sim.JapChefID(0) {
				if u.Zone.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
			}
		}
	}
	if !p.JapCashierHired() && len(p.Jap.Queue) > 0 {
		z := sim.JapRegZone()
		if z.Has(pl.Pos) {
			return "Reste derrière la caisse : tu encaisses les clients.", V{}, false
		}
		return "Des clients attendent à la caisse : encaisse-les, ou embauche une caissière.", z.C(), true
	}
	return "", V{}, false
}

// drawItemJapon : le riz cuit, le saké et les quinze plats.
func drawItemJapon(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	rice := func(cx, cy, w, h float64) {
		roundRect(dst, cx-w/2, cy-h/2, w, h, h*0.35, rgb(0xfbfaf4))
		for k := 0; k < 3; k++ {
			circle(dst, cx-w*0.25+float64(k)*w*0.25, cy-h*0.1, r*0.05, rgba(0xd8d4c4, 0.9))
		}
	}
	fish := func(cx, cy, w, h float64, c uint32) {
		roundRect(dst, cx-w/2, cy-h/2, w, h, h*0.4, rgb(c))
		for k := 1; k < 4; k++ {
			lx := cx - w/2 + float64(k)*w/4
			line(dst, lx, cy-h/2+1, lx-w*0.08, cy+h/2-1, r*0.05, rgba(0xffffff, 0.6))
		}
	}
	salmon, tuna, prawn := uint32(0xf28a5b), uint32(0xc0392b), uint32(0xf5a07a)
	maki := func(c, veg uint32) {
		for k := -1; k <= 1; k += 2 {
			cx := x + float64(k)*r*0.45
			circle(dst, cx, y, r*0.48, rgb(0x1e3a2a))
			circle(dst, cx, y, r*0.38, rgb(0xfbfaf4))
			circle(dst, cx-r*0.08, y, r*0.13, rgb(c))
			circle(dst, cx+r*0.12, y+r*0.06, r*0.09, rgb(veg))
		}
	}
	nem := func(c uint32) {
		for k := -1; k <= 1; k += 2 {
			cy := y + float64(k)*r*0.28
			roundRect(dst, x-r*0.85, cy-r*0.2, r*1.7, r*0.4, r*0.2, rgb(0xd9963a))
			line(dst, x-r*0.5, cy-r*0.15, x-r*0.5, cy+r*0.15, r*0.06, rgba(0x8a5a1a, 0.6))
			line(dst, x+r*0.3, cy-r*0.15, x+r*0.3, cy+r*0.15, r*0.06, rgba(0x8a5a1a, 0.6))
		}
		circle(dst, x+r*0.75, y-r*0.65, r*0.2, rgb(c))
		ellipse(dst, x-r*0.6, y-r*0.65, r*0.3, r*0.15, rgb(0x6abf4b))
	}
	skewer := func(c uint32, cheese bool) {
		line(dst, x-r, y+r*0.5, x+r, y-r*0.5, r*0.08, rgb(0xd9b98a))
		for k := -1; k <= 1; k++ {
			cx, cy := x+float64(k)*r*0.55, y-float64(k)*r*0.28
			roundRect(dst, cx-r*0.24, cy-r*0.24, r*0.48, r*0.48, r*0.12, rgb(c))
			if cheese {
				rect(dst, cx-r*0.2, cy-r*0.3, r*0.4, r*0.12, rgb(0xf7d774))
			}
		}
	}
	switch it {
	case sim.RizCuit:
		ellipse(dst, x, y+r*0.35, r*0.85, r*0.4, rgb(0x8a3a2a))
		circle(dst, x, y, r*0.7, rgb(0xfbfaf4))
		circle(dst, x-r*0.2, y-r*0.2, r*0.12, rgba(0xd8d4c4, 0.9))
		rect(dst, x-r*0.85, y+r*0.25, r*1.7, r*0.5, rgb(0x8a3a2a))
		return true
	case sim.TheVert: // une tasse de céramique, du thé vert
		ellipse(dst, x, y+r*0.55, r*0.75, r*0.22, rgba(0x000000, 0.15))
		roundRect(dst, x-r*0.6, y-r*0.35, r*1.2, r*0.95, r*0.35, rgb(0xe8e2d4))
		ellipse(dst, x, y-r*0.35, r*0.6, r*0.2, rgb(0x8ab04a))
		rect(dst, x-r*0.6, y+r*0.05, r*1.2, r*0.12, rgb(japIndig))
		return true
	case sim.Sake:
		roundRect(dst, x-r*0.35, y-r*0.5, r*0.7, r*1.3, r*0.25, rgb(0xf4f1ea))
		rect(dst, x-r*0.15, y-r*0.95, r*0.3, r*0.5, rgb(0xf4f1ea))
		rect(dst, x-r*0.35, y-r*0.05, r*0.7, r*0.4, rgb(japIndig))
		roundRect(dst, x+r*0.45, y+r*0.3, r*0.45, r*0.45, r*0.1, rgb(0xf4f1ea))
		return true
	}
	k := sim.JapDishK(it)
	if k < 0 {
		return false
	}
	switch k {
	case 0, 1: // sashimis : trois tranches de poisson, un peu de wasabi
		c := salmon
		if k == 1 {
			c = tuna
		}
		for i := -1; i <= 1; i++ {
			fish(x+float64(i)*r*0.25, y+float64(i)*r*0.22, r*1.1, r*0.38, c)
		}
		circle(dst, x+r*0.75, y+r*0.55, r*0.18, rgb(0x8bc34a))
	case 2:
		skewer(0xd9a066, false)
	case 3, 4, 5: // sushis : du poisson sur une boulette de riz
		c := []uint32{salmon, tuna, prawn}[k-3]
		for i := -1; i <= 1; i += 2 {
			cx := x + float64(i)*r*0.45
			rice(cx, y+r*0.15, r*0.8, r*0.45)
			fish(cx, y-r*0.1, r*0.85, r*0.32, c)
		}
	case 6:
		skewer(0x8a3a2a, true)
	case 7: // canard laqué : un magret en tranches, laqué de miel
		ellipse(dst, x, y, r*0.95, r*0.55, rgb(0x8a3a1a))
		ellipse(dst, x, y-r*0.1, r*0.8, r*0.38, rgb(0xc8622a))
		for i := -1; i <= 1; i++ {
			line(dst, x+float64(i)*r*0.35, y-r*0.45, x+float64(i)*r*0.35+r*0.1, y+r*0.4, r*0.06, rgba(0x5a1a0a, 0.7))
		}
		circle(dst, x+r*0.4, y-r*0.3, r*0.12, rgba(0xffe08a, 0.8))
	case 8:
		maki(salmon, 0x8bc34a)
	case 9:
		maki(salmon, 0xb7e08a)
	case 10:
		maki(tuna, 0x8bc34a)
	case 11:
		maki(tuna, 0xb7e08a)
	case 12:
		nem(0xe8a0a0)
	case 13:
		nem(prawn)
	case 14:
		nem(0xd9a066)
	}
	return true
}

// drawManekiNeko : le chat porte-bonheur (calico : blanc taché de roux et de gris, collier rouge et grelot d'or,
// une pièce d'or dans la patte gauche, la droite levée qui fait signe), assis ; (x, y) : le sol sous lui.
func drawManekiNeko(dst *ebiten.Image, x, y, s, t float64) {
	const (
		ink    = 0x3a2c2c
		white  = 0xfdfbf6
		orange = 0xe39a3a
		grey   = 0x6c6f7d
		pink   = 0xf4a7a7
		red    = 0xd63a2f
		gold   = 0xf2c230
		goldDk = 0xb9852a
	)
	o := 2.5 * s // l'épaisseur du trait
	ellipse(dst, x+6*s, y, 48*s, 10*s, rgba(0x000000, 0.2))
	// la patte levée (elle se balance autour de l'épaule)
	a := 0.25 + math.Sin(t*3)*0.3
	sh := V{X: x + 26*s, Y: y - 70*s}
	pw := V{X: sh.X + math.Sin(a)*48*s, Y: sh.Y - math.Cos(a)*48*s}
	line(dst, sh.X, sh.Y, pw.X, pw.Y, 26*s+2*o, rgb(ink))
	circle(dst, pw.X, pw.Y, 15*s+o, rgb(ink))
	// le corps, la tête et les oreilles : d'abord le trait, puis le blanc
	ellipse(dst, x, y-42*s, 44*s+o, 42*s+o, rgb(ink))
	circle(dst, x, y-100*s, 38*s+o, rgb(ink))
	ear := func(d float64, in uint32) {
		polygon(dst, []V{{X: x + d*36*s, Y: y - 108*s}, {X: x + d*34*s, Y: y - 148*s}, {X: x + d*8*s, Y: y - 130*s}}, rgb(ink))
		polygon(dst, []V{{X: x + d*32*s, Y: y - 112*s}, {X: x + d*31*s, Y: y - 141*s}, {X: x + d*12*s, Y: y - 128*s}}, rgb(in))
		polygon(dst, []V{{X: x + d*29*s, Y: y - 117*s}, {X: x + d*28*s, Y: y - 134*s}, {X: x + d*17*s, Y: y - 126*s}}, rgb(pink))
	}
	ear(-1, white)
	ear(1, grey)
	ellipse(dst, x, y-42*s, 44*s, 42*s, rgb(white))
	line(dst, sh.X, sh.Y, pw.X, pw.Y, 26*s, rgb(white))
	circle(dst, pw.X, pw.Y, 15*s, rgb(white))
	circle(dst, pw.X, pw.Y+2*s, 5*s, rgb(pink))
	circle(dst, x, y-100*s, 38*s, rgb(white))
	// les taches (roux sur la tête et le flanc, gris sur l'oreille et le dos)
	ellipse(dst, x-20*s, y-114*s, 14*s, 12*s, rgb(orange))
	ellipse(dst, x+22*s, y-118*s, 11*s, 9*s, rgb(grey))
	ellipse(dst, x+26*s, y-30*s, 14*s, 18*s, rgb(orange))
	ellipse(dst, x-32*s, y-18*s, 8*s, 11*s, rgb(grey))
	// le visage : les yeux fermés (deux accents), les joues, la bouche ouverte
	for _, d := range []float64{-1, 1} {
		ex := x + d*15*s
		line(dst, ex-7*s, y-100*s, ex, y-106*s, 2.4*s, rgb(ink))
		line(dst, ex, y-106*s, ex+7*s, y-100*s, 2.4*s, rgb(ink))
		ellipse(dst, x+d*24*s, y-90*s, 6*s, 4*s, rgba(pink, 0.7))
		line(dst, x+d*26*s, y-94*s, x+d*44*s, y-97*s, 1.2*s, rgb(ink)) // les moustaches
		line(dst, x+d*26*s, y-90*s, x+d*44*s, y-88*s, 1.2*s, rgb(ink))
	}
	circle(dst, x, y-94*s, 2.5*s, rgb(pink))
	ellipse(dst, x, y-86*s, 5*s, 4*s, rgb(0xc0392b))
	// le collier rouge et son grelot d'or
	ellipse(dst, x, y-70*s, 30*s, 6*s, rgb(red))
	circle(dst, x, y-62*s, 7*s+o*0.6, rgb(goldDk))
	circle(dst, x, y-62*s, 7*s, rgb(gold))
	rect(dst, x-4*s, y-61*s, 8*s, 1.6*s, rgb(goldDk))
	// la pièce d'or (le koban) et la patte qui la tient
	ellipse(dst, x-6*s, y-30*s, 17*s+o, 24*s+o, rgb(goldDk))
	ellipse(dst, x-6*s, y-30*s, 17*s, 24*s, rgb(gold))
	for k := 0.0; k < 3; k++ { // (des traits pour l'inscription)
		rect(dst, x-14*s, y-40*s+k*8*s, 16*s, 2.6*s, rgb(goldDk))
	}
	circle(dst, x-18*s, y-50*s, 9*s+o, rgb(ink))
	circle(dst, x-18*s, y-50*s, 9*s, rgb(white))
	// les pattes de devant, au sol
	for _, d := range []float64{-1, 1} {
		ellipse(dst, x+d*16*s, y-3*s, 11*s+o, 6*s+o, rgb(ink))
		ellipse(dst, x+d*16*s, y-3*s, 11*s, 6*s, rgb(white))
	}
}

// ---------------------------------------------------------------- la décoration de la salle (13/12)

// drawJapKoiPond : un bassin de carpes koï (à plat), bordé de pierres, avec des nénuphars.
func drawJapKoiPond(dst *ebiten.Image, x, y, rx, ry, t float64) {
	ellipse(dst, x, y, rx+16, ry+14, rgb(0x8f8a80))
	for k := 0; k < 22; k++ { // les pierres du bord
		a := float64(k) / 22 * 2 * math.Pi
		circle(dst, x+math.Cos(a)*(rx+8), y+math.Sin(a)*(ry+7), 13+float64(k%3)*3, rgb([]uint32{0xa39d92, 0xb7b1a6, 0x8c867b}[k%3]))
	}
	ellipse(dst, x, y, rx, ry, rgb(0x2f7f86))
	ellipse(dst, x-rx*0.1, y-ry*0.1, rx*0.8, ry*0.72, rgb(0x3b97a0))
	for _, n := range [][3]float64{{-0.55, 0.35, 18}, {0.5, -0.4, 15}, {0.62, 0.42, 12}} { // les nénuphars
		cx, cy := x+n[0]*rx, y+n[1]*ry
		circle(dst, cx, cy, n[2], rgb(0x4c9a4a))
		circle(dst, cx+4, cy-3, n[2]*0.35, rgb(0xf4a7c4))
	}
	for k := 0; k < 4; k++ { // les carpes tournent dans le bassin
		f := float64(k)
		a := t*(0.25+0.07*f) + f*1.7
		if k%2 == 1 {
			a = -a
		}
		r := 0.45 + 0.12*float64(k%3)
		px, py := x+math.Cos(a)*rx*r, y+math.Sin(a)*ry*r
		d := 1.0
		if k%2 == 1 {
			d = -1
		}
		hx, hy := -math.Sin(a)*d, math.Cos(a)*d*ry/rx // (le sens de la nage)
		n := math.Hypot(hx, hy)
		hx, hy = hx/n, hy/n
		col := []uint32{0xf28a2e, 0xfdfbf6, 0xe0452f, 0xf6c445}[k]
		line(dst, px-hx*14, py-hy*14, px-hx*24+hy*6*math.Sin(t*6+f), py-hy*24-hx*6*math.Sin(t*6+f), 7, rgb(col))
		ellipse(dst, px, py, 12, 12, rgb(col))
		circle(dst, px+hx*10, py+hy*10, 7, rgb(col))
		if k == 1 {
			circle(dst, px, py, 5, rgb(0xe0452f))
		}
	}
}

// drawJapLowTable : une table basse et ses quatre coussins (à plat), un service à thé dessus.
func drawJapLowTable(dst *ebiten.Image, x, y float64, cush uint32) {
	for _, d := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		cx, cy := x+d[0]*120, y+d[1]*85
		roundRect(dst, cx-30, cy-30, 60, 60, 10, rgb(cush))
		roundRect(dst, cx-24, cy-24, 48, 48, 8, rgba(0xffffff, 0.12))
	}
	roundRect(dst, x-82, y-50+8, 164, 100, 10, rgba(0x000000, 0.18))
	roundRect(dst, x-82, y-50, 164, 100, 10, rgb(0x5a3a2a))
	roundRect(dst, x-74, y-42, 148, 84, 8, rgb(0x6e4a34))
	ellipse(dst, x, y, 18, 15, rgb(0x3e5c4a)) // la théière
	circle(dst, x, y-2, 5, rgb(0x2b4033))
	for _, d := range []float64{-50, 50} {
		circle(dst, x+d, y+14, 8, rgb(0xefe6d6))
		circle(dst, x+d, y+14, 5, rgb(0x9bb36a))
	}
}

// drawJapBonsai : un bonsaï dans sa coupe, sur un petit meuble (debout).
func drawJapBonsai(dst *ebiten.Image, x, gy float64) {
	ellipse(dst, x+5, gy+2, 50, 9, rgba(0x000000, 0.18))
	roundRect(dst, x-45, gy-50, 90, 50, 5, rgb(0x4a2f22))
	rect(dst, x-45, gy-50, 90, 8, rgb(0x6a4532))
	roundRect(dst, x-34, gy-72, 68, 22, 6, rgb(0x2f4c6e))
	line(dst, x-4, gy-72, x-10, gy-110, 8, rgb(0x5a4030))
	line(dst, x-8, gy-100, x+22, gy-122, 6, rgb(0x5a4030))
	for _, c := range [][3]float64{{-22, -116, 22}, {6, -132, 24}, {30, -124, 18}, {-6, -112, 16}} {
		circle(dst, x+c[0], gy+c[1], c[2], rgb(0x3f7d3a))
		circle(dst, x+c[0]-4, gy+c[1]-5, c[2]*0.6, rgb(0x56994b))
	}
}

// drawJapBarrels : des tonneaux de saké empilés (debout).
func drawJapBarrels(dst *ebiten.Image, x, gy float64) {
	ellipse(dst, x+6, gy+2, 100, 12, rgba(0x000000, 0.2))
	barrel := func(cx, by float64, mark uint32) {
		roundRect(dst, cx-42, by-78, 84, 78, 10, rgb(0xf3ecdc))
		rect(dst, cx-42, by-70, 84, 7, rgb(0x2b2b33))
		rect(dst, cx-42, by-14, 84, 7, rgb(0x2b2b33))
		circle(dst, cx, by-40, 18, rgb(mark))
		line(dst, cx-8, by-48, cx+8, by-32, 3, rgb(0xf3ecdc))
		line(dst, cx+8, by-48, cx-8, by-32, 3, rgb(0xf3ecdc))
	}
	barrel(x-45, gy, 0xc0392b)
	barrel(x+45, gy, 0x2f4c6e)
	barrel(x, gy-78, 0xc0392b)
}

// drawJapScreen : un paravent à quatre panneaux, le mont Fuji et le soleil rouge (debout).
func drawJapScreen(dst *ebiten.Image, x, gy float64) {
	ellipse(dst, x+6, gy+2, 130, 12, rgba(0x000000, 0.2))
	w, h := 60.0, 150.0
	x0 := x - 2*w
	for k := 0; k < 4; k++ {
		px := x0 + float64(k)*w
		rect(dst, px, gy-h, w, h, rgb(0x2b2020))
		rect(dst, px+4, gy-h+4, w-8, h-8, rgb(0xf2e6c4))
	}
	circle(dst, x+50, gy-h+44, 18, rgb(0xd8322a))
	polygon(dst, []V{{X: x0 + 14, Y: gy - 14}, {X: x - 22, Y: gy - h + 52}, {X: x + 22, Y: gy - h + 52}, {X: x0 + 4*w - 14, Y: gy - 14}}, rgb(0x3b5f9a))
	polygon(dst, []V{{X: x - 40, Y: gy - h + 80}, {X: x - 22, Y: gy - h + 52}, {X: x + 22, Y: gy - h + 52}, {X: x + 40, Y: gy - h + 80}, {X: x + 14, Y: gy - h + 72}, {X: x, Y: gy - h + 84}, {X: x - 14, Y: gy - h + 72}}, rgb(0xfdfbf6))
	for k := 1; k < 4; k++ { // (les charnières par-dessus la peinture)
		rect(dst, x0+float64(k)*w-2, gy-h, 4, h, rgb(0x2b2020))
	}
}

// drawJapGarland : une guirlande de lanternes (rouges et crème, un trait d'encre) le long du mur.
func drawJapGarland(dst *ebiten.Image, x0, x1, y float64) {
	n := int((x1 - x0) / 110)
	if n < 1 {
		return
	}
	step := (x1 - x0) / float64(n)
	for k := 0; k <= n; k++ {
		x := x0 + float64(k)*step
		if k < n {
			for j := 0; j < 6; j++ { // la corde, qui pend un peu
				a, b := float64(j)/6, float64(j+1)/6
				line(dst, x+a*step, y+math.Sin(a*math.Pi)*14, x+b*step, y+math.Sin(b*math.Pi)*14, 2, rgb(0x3a2c2c))
			}
		}
		col, ink := uint32(0xd8322a), uint32(0x2b2020)
		if k%2 == 1 {
			col, ink = 0xf3ead2, 0xb3261e
		}
		ly := y + 30
		line(dst, x, y, x, ly-18, 1.5, rgb(0x3a2c2c))
		rect(dst, x-11, ly-20, 22, 5, rgb(0x1e1a1a))
		roundRect(dst, x-15, ly-16, 30, 34, 10, rgb(col))
		rect(dst, x-11, ly+17, 22, 5, rgb(0x1e1a1a))
		line(dst, x-6, ly-8, x+6, ly-8, 2, rgb(ink)) // (un caractère, à grands traits)
		line(dst, x, ly-10, x, ly+10, 2, rgb(ink))
		line(dst, x-6, ly+4, x+6, ly+8, 2, rgb(ink))
	}
}
