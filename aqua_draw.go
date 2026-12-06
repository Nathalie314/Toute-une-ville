package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le dessin du centre aquatique : le bâtiment (carrelage, murs, portes), les bassins, les
// toboggans, le sauna, le hammam, les jacuzzis, le salon de massage, le hall (accueil,
// vestiaires, casiers), le dehors au soleil (grand toboggan, bassin extérieur, transats) ; les
// baigneurs (des maillots couvrants, des dessins sobres), les maîtres nageurs, les masseurs,
// les moniteurs de plongée.

// les couleurs de l'eau
const (
	aqWaterShallow = 0x86d6f0
	aqWater        = 0x4fb6e3
	aqWaterDeep    = 0x2a86c8
	aqWaterAbyss   = 0x15589a
	aqCoping       = 0xf3f5f4
)

func aqVis(r sim.Rect, tl, br V) bool {
	return r.X < br.X && r.X+r.W > tl.X && r.Y < br.Y && r.Y+r.H > tl.Y
}

// aqTiles : un carrelage (des joints tous les step), seulement dans la partie visible.
func aqTiles(dst *ebiten.Image, r sim.Rect, step float64, col, joint uint32, tl, br V) {
	if !aqVis(r, tl, br) {
		return
	}
	rect(dst, r.X, r.Y, r.W, r.H, rgb(col))
	x0, x1 := math.Max(r.X, tl.X), math.Min(r.X+r.W, br.X)
	y0, y1 := math.Max(r.Y, tl.Y), math.Min(r.Y+r.H, br.Y)
	j := rgba(joint, 0.8)
	for x := r.X + math.Ceil((x0-r.X)/step)*step; x < x1; x += step {
		rect(dst, x, y0, 2, y1-y0, j)
	}
	for y := r.Y + math.Ceil((y0-r.Y)/step)*step; y < y1; y += step {
		rect(dst, x0, y, x1-x0, 2, j)
	}
}

// aqWall : un mur (vu de dessus), avec son arête claire.
func aqWall(dst *ebiten.Image, x, y, w, h float64) {
	rect(dst, x, y, w, h, rgb(0x7d93a1))
	rect(dst, x+4, y+4, math.Max(0, w-8), math.Max(0, h-8), rgb(0x9fb3bf))
}

// aqHWall : un mur horizontal de x0 à x1, avec des portes (centres des ouvertures, largeur dw).
func aqHWall(dst *ebiten.Image, x0, x1, y float64, doors []float64, dw float64) {
	x := x0
	for _, d := range doors {
		if d-dw/2 > x {
			aqWall(dst, x, y-18, d-dw/2-x, 36)
		}
		x = d + dw/2
	}
	if x < x1 {
		aqWall(dst, x, y-18, x1-x, 36)
	}
}

// aqVWall : un mur vertical de y0 à y1, avec des portes.
func aqVWall(dst *ebiten.Image, x, y0, y1 float64, doors []float64, dw float64) {
	y := y0
	for _, d := range doors {
		if d-dw/2 > y {
			aqWall(dst, x-18, y, 36, d-dw/2-y)
		}
		y = d + dw/2
	}
	if y < y1 {
		aqWall(dst, x-18, y, 36, y1-y)
	}
}

func (g *game) aquaGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	// dehors : l'allée de pierre (dans le prolongement du couloir), l'allée qui descend vers le
	// bassin extérieur et les transats ; la place devant l'entrée
	sandBand(dst, sim.AqBX1, sim.AqCorY0, sim.AquaW-sim.AqBX1-200, sim.AqCorY1-sim.AqCorY0, 71)
	sandBand(dst, sim.AqLinkX-110, sim.AqCorY1-20, 220, 1480, 72)
	pv := sim.AqBY1 - 20
	roundRect(dst, sim.AqDoorX-1300, pv, 2600, sim.RoadY-14-pv, 30, rgb(0xcfc6b4))
	roundRect(dst, sim.AqDoorX-1290, pv+8, 2580, sim.RoadY-30-pv, 26, rgb(0xe9e1cf))
	drawBigParking(dst, p, tl, br, sim.ParcBusBay)
	// le bâtiment : le sol (carrelage clair), le couloir, le hall, chaque zone
	b := sim.Rect{X: sim.AqBX0, Y: sim.AqBY0, W: sim.AqBX1 - sim.AqBX0, H: sim.AqBY1 - sim.AqBY0}
	if aqVis(b.Grow(60), tl, br) {
		aqTiles(dst, b, 100, 0xe3ecef, 0xcad8de, tl, br)
		aqTiles(dst, sim.Rect{X: sim.AqBX0, Y: sim.AqCorY0, W: b.W, H: sim.AqCorY1 - sim.AqCorY0}, 80, 0xf1e8d8, 0xdccdb3, tl, br)
		aqTiles(dst, sim.Rect{X: sim.AqHallX0, Y: 150, W: sim.AqHallX1 - sim.AqHallX0, H: sim.AqBY1 - 150}, 90, 0xeee2cc, 0xd9c7a6, tl, br)
		g.aqHall(dst, p, tl, br)
		g.aqWorkshop(dst, p, tl, br)
	}
	for z := 0; z < sim.AqN; z++ {
		k := &sim.AqKinds[z]
		if !aqVis(k.R.Grow(200), tl, br) {
			continue
		}
		if !p.AqZoneBuilt(z) {
			aqUnbuilt(dst, k.R, z)
			continue
		}
		g.aqZoneGround(dst, p, z, tl, br)
	}
	// les murs du bâtiment (avec leurs portes)
	if aqVis(b.Grow(60), tl, br) {
		var topDoors, botDoors []float64
		for z := 0; z < sim.AqN; z++ {
			switch sim.AqKinds[z].Row {
			case 0:
				topDoors = append(topDoors, sim.AqZoneDoor(z).X)
			case 1:
				botDoors = append(botDoors, sim.AqZoneDoor(z).X)
			}
		}
		aqHWall(dst, sim.AqBX0, sim.AqBX1, sim.AqBY0, nil, 0)
		aqHWall(dst, sim.AqBX0, sim.AqBX1, sim.AqBY1, []float64{sim.AqDoorX}, 300)
		aqVWall(dst, sim.AqBX0, sim.AqBY0, sim.AqBY1, []float64{sim.AqCorY0 + 200}, 340)
		aqVWall(dst, sim.AqBX1, sim.AqBY0, sim.AqBY1, []float64{sim.AqCorY0 + 200}, 340)
		// le haut et le bas du couloir
		aqHWall(dst, sim.AqBX0, sim.AqBX1, sim.AqCorY0-150, sortFloats(topDoors), 260)
		bd := append(sortFloats(botDoors), sim.AqDoorX, sim.AqShopDoor().X)
		aqHWall(dst, sim.AqBX0, sim.AqBX1, 150, sortFloats(bd), 260)
		// entre les zones du haut
		for z := 0; z < sim.AqN; z++ {
			k := &sim.AqKinds[z]
			if k.Row == 0 {
				aqVWall(dst, k.R.X-150, sim.AqBY0, sim.AqCorY0-150, nil, 0)
				aqVWall(dst, k.R.X+k.R.W+150, sim.AqBY0, sim.AqCorY0-150, nil, 0)
			}
			if k.Row == 1 {
				aqVWall(dst, k.R.X-150, 150, sim.AqBY1, nil, 0)
				aqVWall(dst, k.R.X+k.R.W+150, 150, sim.AqBY1, nil, 0)
			}
		}
		aqVWall(dst, sim.AqHallX0, 150, sim.AqBY1, nil, 0)
		aqVWall(dst, sim.AqHallX1, 150, sim.AqBY1, nil, 0)
		// l'enseigne au-dessus de l'entrée
		roundRect(dst, sim.AqDoorX-420, sim.AqBY1+30, 840, 90, 20, rgb(0x1f7fc0))
		say(dst, "Centre aquatique", sim.AqDoorX, sim.AqBY1+75, 40, true, 0, rgb(0xffffff))
	}
	// le nom de chaque zone achetée, sur une plaque à côté de son entrée
	for z := 0; z < sim.AqN; z++ {
		if p.AqZoneBuilt(z) && aqVis(sim.AqKinds[z].R.Grow(400), tl, br) {
			aqNamePlate(dst, z)
		}
	}
}

// aqNamePlate : la plaque au nom d'une zone (sur le mur du couloir, à droite de sa porte ;
// dehors, à côté de l'entrée).
func aqNamePlate(dst *ebiten.Image, z int) {
	k := &sim.AqKinds[z]
	d := sim.AqZoneDoor(z)
	const size = 46
	w := textWidth(k.Name, size, true) + 60
	var c V
	switch {
	case z == sim.AqExt || z == sim.AqTransat:
		c = V{X: k.R.X + 40, Y: d.Y - 150}
	case k.Row == 1:
		c = V{X: d.X + w/2 + 160, Y: 150}
	case k.Row == 0:
		c = V{X: d.X + w/2 + 160, Y: sim.AqCorY0 - 150}
	default: // (le toboggan extérieur : en bas, à droite de son entrée)
		c = V{X: d.X + w/2 + 160, Y: k.R.Y + k.R.H - 20}
	}
	if z == sim.AqExt || z == sim.AqTransat {
		c.X += w / 2
	}
	roundRect(dst, c.X-w/2-5, c.Y-41, w+10, 82, 16, rgb(0x1f7fc0))
	roundRect(dst, c.X-w/2, c.Y-36, w, 72, 13, rgb(0xffffff))
	say(dst, k.Name, c.X, c.Y, size, true, 0, rgb(0x1f5f90))
}

func sortFloats(a []float64) []float64 {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
	return a
}

// aqUnbuilt : une zone pas encore achetée : un chantier bordé de pointillés, son nom.
func aqUnbuilt(dst *ebiten.Image, r sim.Rect, z int) {
	rect(dst, r.X, r.Y, r.W, r.H, rgba(0x000000, 0.05))
	dashedRect(dst, r.X+10, r.Y+10, r.W-20, r.H-20, 6, 40, 0, rgba(0x7d93a1, 0.7))
	say(dst, sim.AqKinds[z].Name, r.C().X, r.Y+r.H/2-120, 40, true, 0, rgba(0x5a6b75, 0.6))
}

// aqClosed : un panneau « Fermé » (zone achetée mais pas encore ouverte : il manque quelque chose).
func aqClosed(dst *ebiten.Image, p *sim.Place, z int) {
	if p.AqOpen(z) {
		return
	}
	r := sim.AqKinds[z].R
	c := sim.V{X: r.C().X, Y: r.Y + 70}
	if sim.AqKinds[z].Row == 1 {
		c.Y = r.Y + r.H - 230
	}
	if p.AqBroken(z) { // en panne : panneau orange, l'avancement de la réparation
		roundRect(dst, c.X-150, c.Y-34, 300, 92, 12, rgb(0xe67e22))
		say(dst, "En panne", c.X, c.Y-6, 28, true, 0, rgb(0xffffff))
		rect(dst, c.X-120, c.Y+24, 240, 14, rgba(0x000000, 0.25))
		rect(dst, c.X-120, c.Y+24, 240*p.AqFixF(z), 14, rgb(0xffffff))
		return
	}
	roundRect(dst, c.X-110, c.Y-30, 220, 60, 12, rgb(0xc0392b))
	say(dst, "Fermé", c.X, c.Y, 28, true, 0, rgb(0xffffff))
}

// aqZoneGround : le sol d'une zone achetée (bassins, cabines, toboggans).
func (g *game) aqZoneGround(dst *ebiten.Image, p *sim.Place, z int, tl, br V) {
	r := sim.AqKinds[z].R
	seed := 300 + z*17
	switch z {
	case sim.AqGrand:
		pl := sim.AqGrandPool()
		// une piscine olympique (son image) : carrelage blanc, fond carrelé, lignes sombres en T
		aqPool(dst, aqShapeRect(pl, 14), aqWater, seed, aqLook{aqCopeTile, aqFloorGrid})
		aqLadder(dst, V{X: pl.X + 260, Y: pl.Y + pl.H}, V{Y: -1})
		aqLadder(dst, V{X: pl.X + pl.W - 260, Y: pl.Y + pl.H}, V{Y: -1})
		n := p.AqLanes(z)
		for l := 0; l < 5; l++ {
			y := sim.AqGrandLaneY(l)
			if l >= n { // (voie pas encore achetée : une bâche)
				rect(dst, pl.X+10, y-128, pl.W-20, 256, rgba(0x1b4f7a, 0.35))
			}
			lc := rgba(0x123a6b, 0.45) // la ligne au fond, et son T à chaque bout
			x0, x1 := pl.X+170, pl.X+pl.W-170
			rect(dst, x0, y-11, x1-x0, 22, lc)
			rect(dst, x0-11, y-55, 22, 110, lc)
			rect(dst, x1-11, y-55, 22, 110, lc)
			if l > 0 { // les lignes d'eau : rouges près des bouts, bleu et blanc au milieu
				ly := y - 135
				line(dst, pl.X+8, ly+6, pl.X+pl.W-8, ly+6, 16, rgba(0x000000, 0.10))
				k := 0
				for x := pl.X + 8; x < pl.X+pl.W-8; x += 42 {
					c := uint32(0x2f6fd6)
					switch {
					case x < pl.X+260 || x > pl.X+pl.W-300:
						c = 0xe03a3a
					case k%2 == 1:
						c = 0xf5f5f5
					}
					line(dst, x+2, ly, math.Min(x+40, pl.X+pl.W-8), ly, 14, rgb(c))
					k++
				}
			}
			// les plots de départ, rouges et numérotés
			roundRect(dst, pl.X-66, y-34, 54, 68, 8, rgb(0xa61e1e))
			roundRect(dst, pl.X-62, y-30, 46, 60, 6, rgb(0xe03131))
			say(dst, itoa(l+1), pl.X-39, y, 26, true, 0, rgb(0xffffff))
		}
		aqBenches(dst, sim.Rect{X: r.X + 900, Y: r.Y + r.H - 330, W: r.W - 1000, H: 70})
	case sim.AqPlongeoir:
		pl := sim.AqPlongPool()
		aqPool(dst, aqShapeArch(pl), aqWaterDeep, seed, aqLook{aqCopeSlab, aqFloorGrid})
		aqLadder(dst, V{X: pl.X + pl.W, Y: pl.Y + pl.H - 160}, V{X: -1})
		lv := min(4, p.AqLaneCap(z)-1)
		for i := 0; i <= lv; i++ { // le fond, de plus en plus profond
			k := float64(i+1) / 5
			ring(dst, pl.C().X, pl.C().Y+50, 120+60*float64(i), 6, rgba(0x0d3a6a, 0.12+0.05*k))
		}
		// la tour et les plongeoirs (de plus en plus hauts)
		t, tip := sim.AqPlongTower(), sim.AqPlongTip()
		roundRect(dst, t.X-90, t.Y-40, 180, 150, 12, rgb(0xd4dadc))
		for i := 0; i <= lv; i++ {
			w := 70.0 - float64(i)*6
			y0 := t.Y - 60 - float64(i)*12
			rect(dst, t.X-w/2+float64(i)*8, tip.Y-float64(i)*14, w, y0-tip.Y+float64(i)*14, rgba(0x3b5f7a, 0.18)) // (l'ombre du plongeoir)
			roundRect(dst, t.X-w/2, tip.Y-float64(i)*14-8, w, y0-tip.Y+float64(i)*14, 8, rgb(0x2f86c4+uint32(i)*0x050000))
		}
		roundRect(dst, tip.X-36, tip.Y-34-float64(lv)*14, 72, 30, 6, rgb(0xe8eef0))
		say(dst, []string{"1 m", "3 m", "5 m", "7,5 m", "10 m"}[lv], t.X, t.Y+30, 26, true, 0, rgb(0x1f5f9a))
		// l'escalier où l'on attend
		for k := 1; k <= 4; k++ {
			rect(dst, t.X+90+float64(k)*62-26, t.Y+90, 52, 60, rgba(0x9fb3bf, 0.6))
		}
	case sim.AqPlongee:
		c := sim.AqFosseC()
		circle(dst, c.X, c.Y, sim.AqFosseR+34, rgb(0xc9d3d6))
		circle(dst, c.X, c.Y, sim.AqFosseR+30, rgb(aqCoping))
		aqCopingJoints(dst, aqShape{aqDisc(c, sim.AqFosseR)})
		circle(dst, c.X, c.Y, sim.AqFosseR, rgb(aqWater))
		circle(dst, c.X, c.Y, sim.AqFosseR*0.78, rgb(aqWaterDeep))
		circle(dst, c.X, c.Y, sim.AqFosseR*0.5, rgb(aqWaterAbyss))
		circle(dst, c.X, c.Y, sim.AqFosseR*0.24, rgb(0x0c3a6e))
		for i := 0; i < 8; i++ { // les paliers
			a := float64(i) * math.Pi / 4
			ring(dst, c.X+math.Cos(a)*20, c.Y+math.Sin(a)*20, sim.AqFosseR*0.62, 2, rgba(0xffffff, 0.05))
		}
		aqCaustics(dst, aqShape{aqDisc(c, sim.AqFosseR)}, seed)
		say(dst, "20 m", c.X, c.Y, 30, true, 0, rgba(0xffffff, 0.5))
		for i := 0; i < 5; i++ { // les bancs où l'on s'équipe, les bouteilles accrochées
			bp := sim.AqDiveBench(i)
			roundRect(dst, bp.X-90, bp.Y+40, 180, 46, 10, rgb(0xa77b4f))
			if i < p.AqLanes(z) {
				for k := 0; k < 3; k++ {
					roundRect(dst, bp.X-70+float64(k)*50, bp.Y+100, 30, 60, 12, rgb(0xf2c230))
				}
			}
		}
	case sim.AqToboIn:
		pl := sim.AqToboInPool()
		aqPool(dst, aqShapeRect(pl, 40), aqWater, seed, aqLook{aqCopeStone, aqFloorMosaic})
		aqLadder(dst, V{X: pl.X + pl.W, Y: pl.Y + pl.H - 90}, V{X: -1})
		size := min(4, p.AqLaneCap(z)/2)
		lv := []int{0, 1, 2, 3, 4}[min(4, size)]
		_ = lv
		lvl := 0
		switch p.AqLaneCap(z) {
		case 3:
			lvl = 1
		case 5:
			lvl = 2
		case 7:
			lvl = 3
		case 10:
			lvl = 4
		}
		// la charpente (sa photo) : des pieds bleus qui partent d'un pilier, au centre de la spirale
		hub := sim.AqToboInHub()
		for k := 0; k < 6; k++ {
			a := float64(k)*math.Pi/3 + 0.3
			q := hub.Add(V{X: math.Cos(a) * 300, Y: math.Sin(a) * 225})
			line(dst, hub.X+14, hub.Y+20, q.X+14, q.Y+20, 16, rgba(0x000000, 0.10))
			line(dst, hub.X, hub.Y, q.X, q.Y, 12, rgb(0x1e3a8a))
			circle(dst, q.X, q.Y, 12, rgb(0x16306f))
		}
		circle(dst, hub.X, hub.Y, 30, rgb(0x16306f))
		circle(dst, hub.X, hub.Y, 18, rgb(0xdfe6e9))
		// le tube : une ombre, puis le tube rouge, ses anneaux de jonction
		var pts []V
		for i := 0; i <= 140; i++ {
			pts = append(pts, sim.AqToboInPath(float64(i)/140, lvl))
		}
		for i := 1; i < len(pts); i++ {
			line(dst, pts[i-1].X+18, pts[i-1].Y+26, pts[i].X+18, pts[i].Y+26, 66, rgba(0x000000, 0.12))
		}
		for _, st := range []struct {
			w   float64
			col uint32
		}{{72, 0xa61e1e}, {62, 0xe03131}, {30, 0xf26b6b}} {
			for i := 1; i < len(pts); i++ {
				line(dst, pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, st.w, rgb(st.col))
			}
		}
		for i := 1; i < len(pts); i++ { // un reflet clair, sur un côté
			a, b := pts[i-1], pts[i]
			n := b.Sub(a).Norm()
			o := V{X: -n.Y, Y: n.X}.Mul(-16)
			line(dst, a.X+o.X, a.Y+o.Y, b.X+o.X, b.Y+o.Y, 8, rgba(0xffffff, 0.35))
		}
		for i := 7; i < len(pts)-1; i += 7 { // les anneaux entre deux morceaux de tube
			d := pts[i+1].Sub(pts[i-1]).Norm()
			o := V{X: -d.Y, Y: d.X}.Mul(36)
			line(dst, pts[i].X-o.X, pts[i].Y-o.Y, pts[i].X+o.X, pts[i].Y+o.Y, 5, rgb(0x8f1717))
		}
		// la tour en acier bleu (une plateforme et sa croix de renfort), son escalier
		t := sim.AqToboTower()
		for k := p.AqLaneCap(z) - 1; k >= 1; k-- {
			s := sim.AqToboStair(k)
			roundRect(dst, s.X-36, s.Y-22, 72, 44, 4, rgb(0x1e3a8a))
			roundRect(dst, s.X-30, s.Y-16, 60, 32, 3, rgb(0xdfe6e9))
			line(dst, s.X-30, s.Y+4, s.X+30, s.Y+4, 3, rgb(0xb2bec3))
		}
		r := 110 + float64(lvl)*8
		roundRect(dst, t.X-r+14, t.Y-r+20, 2*r, 2*r, 10, rgba(0x000000, 0.12))
		roundRect(dst, t.X-r, t.Y-r, 2*r, 2*r, 10, rgb(0x1e3a8a))
		roundRect(dst, t.X-r+12, t.Y-r+12, 2*r-24, 2*r-24, 6, rgb(0xeef2f4))
		line(dst, t.X-r+12, t.Y-r+12, t.X+r-12, t.Y+r-12, 7, rgb(0x2f4fb0))
		line(dst, t.X+r-12, t.Y-r+12, t.X-r+12, t.Y+r-12, 7, rgb(0x2f4fb0))
		circle(dst, t.X, t.Y, 22, rgb(0x16306f))
		roundRect(dst, t.X-50, t.Y+r-62, 100, 40, 8, rgba(0xffffff, 0.9))
		say(dst, itoa([]int{4, 6, 8, 10, 12}[lvl])+" m", t.X, t.Y+r-32, 24, true, 0, rgb(0x1e3a8a))
	case sim.AqGonfl:
		pl := sim.AqGonflPool()
		aqPool(dst, aqShapeRect(pl, 18), aqWater, seed, aqLook{aqCopeTile, aqFloorMosaic})
		aqLadder(dst, V{X: pl.X + 120, Y: pl.Y + pl.H}, V{Y: -1})
		aqLadder(dst, V{X: pl.X + pl.W - 120, Y: pl.Y + pl.H}, V{Y: -1})
		cols := []uint32{0xe74c3c, 0xf1c40f, 0x2ecc71, 0x9b59b6, 0xe67e22}
		for i := 0; i < p.AqLanes(z); i++ {
			cx := sim.AqGonflX(i)
			y0, y1 := pl.Y+200, pl.Y+pl.H-170
			c := cols[i]
			roundRect(dst, cx-110+10, y0+14, 220, y1-y0, 40, rgba(0x000000, 0.12))
			roundRect(dst, cx-110, y0, 220, y1-y0, 40, rgb(c))
			roundRect(dst, cx-90, y0+20, 180, y1-y0-40, 30, shade(c, 1.15))
			switch i { // chaque élément sa forme : bosses, obstacles, arche…
			case 0:
				for y := y0 + 80; y < y1-40; y += 120 {
					ellipse(dst, cx, y, 80, 30, shade(c, 0.85))
				}
			case 1:
				for y := y0 + 90; y < y1-40; y += 160 {
					circle(dst, cx-40, y, 26, shade(c, 0.8))
					circle(dst, cx+40, y+70, 26, shade(c, 0.8))
				}
			case 2:
				for y := y0 + 60; y < y1-40; y += 90 {
					rect(dst, cx-80, y, 160, 14, shade(c, 0.85))
				}
			case 3:
				ellipse(dst, cx, (y0+y1)/2, 70, 140, shade(c, 0.8))
				ellipse(dst, cx, (y0+y1)/2, 40, 100, shade(c, 1.2))
			default:
				for y := y0 + 70; y < y1-40; y += 110 {
					polygon(dst, []V{{X: cx - 60, Y: y + 40}, {X: cx, Y: y}, {X: cx + 60, Y: y + 40}}, shade(c, 0.8))
				}
			}
		}
	case sim.AqPetit:
		aqPool(dst, aqShapeEight(), aqWaterShallow, seed, aqLook{aqCopeStone, aqFloorMosaic})
		for i := 0; i < p.AqLanes(z); i++ {
			aqToy(dst, i, sim.AqPetitToy(i))
		}
	case sim.AqSauna, sim.AqHammam:
		for u := 0; u < 2; u++ {
			c := sim.AqSaunaCab(z, u)
			if u >= p.AqLanes(z) {
				dashedRect(dst, c.X, c.Y, c.W, c.H, 5, 30, 0, rgba(0x7d93a1, 0.6))
				continue
			}
			if z == sim.AqSauna {
				aqSaunaRoom(dst, c)
				continue
			} else {
				aqTiles(dst, c, 34, 0x8fc3bb, 0x6aa79d, tl, br)
				for i := 0; i < 5; i++ { // la vapeur
					x := c.X + 80 + float64(i)*90
					y := c.Y + c.H*0.5 + 60*math.Sin(gameT*0.6+float64(i))
					circle(dst, x, y, 70, rgba(0xffffff, 0.22))
				}
			}
			// les bancs (le fond, la gauche)
			bc := uint32(0xe0b27a)
			if z == sim.AqHammam {
				bc = 0xd8e8e4
			}
			rect(dst, c.X+40, c.Y+60, c.W-80, 100, rgb(bc))
			rect(dst, c.X+40, c.Y+160, 110, c.H-260, rgb(bc))
			// le poêle et ses pierres (sauna) ; la fontaine (hammam)
			if z == sim.AqSauna {
				roundRect(dst, c.X+c.W-150, c.Y+c.H-170, 110, 110, 10, rgb(0x5a5a5a))
				for k := 0; k < 6; k++ {
					circle(dst, c.X+c.W-120+float64(k%3)*26, c.Y+c.H-140+float64(k/3)*26, 11, rgb(0x8a8a8a))
				}
			} else {
				circle(dst, c.X+c.W-100, c.Y+c.H-110, 50, rgb(0xd8e8e4))
				circle(dst, c.X+c.W-100, c.Y+c.H-110, 34, rgb(aqWater))
			}
			// la porte vitrée
			strokeRect(dst, c.X, c.Y, c.W, c.H, 10, rgb(0x6e4a2a))
			rect(dst, c.C().X-60, c.Y+c.H-6, 120, 12, rgb(0xbfe3ef))
		}
	case sim.AqJacuzzi:
		for u := 0; u < 2; u++ {
			c := sim.AqJacuzziC(u)
			if u >= p.AqLanes(z) {
				dashedRect(dst, c.X-310, c.Y-310, 620, 620, 5, 30, 0, rgba(0x7d93a1, 0.6))
				continue
			}
			aqSpa(dst, c, u)
		}
	case sim.AqMassage:
		aqTiles(dst, r, 120, 0xeadfcc, 0xd8c8ac, tl, br)
		for i := 0; i < 10; i++ {
			c := sim.AqMassageCab(i)
			if i >= p.AqCabins() {
				dashedRect(dst, c.X, c.Y, c.W, c.H, 5, 30, 0, rgba(0x7d93a1, 0.5))
				continue
			}
			rect(dst, c.X, c.Y, c.W, c.H, rgb(0xf3ece0))
			strokeRect(dst, c.X, c.Y, c.W, c.H, 8, rgb(0xb59a76))
			// le rideau (en bas), la plante, la table
			for x := c.X + 20; x < c.X+c.W-20; x += 28 {
				rect(dst, x, c.Y+c.H-14, 18, 14, rgb(0xc89fb0))
			}
			circle(dst, c.X+60, c.Y+60, 34, rgb(0x3c8d4f))
			circle(dst, c.X+60, c.Y+60, 20, rgb(0x56a868))
			tc := c.C().Add(V{X: 0, Y: 40})
			roundRect(dst, tc.X-170, tc.Y-55, 340, 110, 26, rgb(0x6b4f3a))
			roundRect(dst, tc.X-162, tc.Y-47, 324, 94, 22, rgb(0xfdfaf3))
			circle(dst, tc.X-190, tc.Y, 22, rgb(0x6b4f3a)) // (le trou pour le visage)
		}
	case sim.AqToboOut:
		pl := sim.AqToboOutPool()
		aqTiles(dst, pl.Grow(150), 80, 0xefe5d2, 0xdccfb6, tl, br) // un dallage beige autour (sa dernière image)
		aqPool(dst, aqShapeRect(pl, 60), aqWater, seed, aqLook{aqCopeTile, aqFloorMosaic})
		aqFloaty(dst, V{X: pl.X + 250, Y: pl.C().Y}, 3)
		aqFloaty(dst, V{X: pl.X + pl.W - 250, Y: pl.C().Y}, 5)
		// la tour (en haut), sa plateforme
		roundRect(dst, r.X+200, r.Y+120, r.W-400, 260, 24, rgb(0xd4dadc))
		cols := []uint32{0xf7a1c4, 0xffd56b, 0x8fe3c8, 0xc5a3ff, 0xffb38a} // (des couleurs pastel)
		for i := 0; i < 5; i++ {
			x := sim.AqToboOutX(i)
			if i >= p.AqLanes(z) {
				dashedRect(dst, x-60, r.Y+380, 120, pl.Y-r.Y-380, 5, 30, 0, rgba(0x7d93a1, 0.5))
				continue
			}
			var prev V
			for k := 0; k <= 60; k++ {
				q := sim.AqToboOutPath(i, float64(k)/60)
				if k > 0 {
					line(dst, prev.X+14, prev.Y+20, q.X+14, q.Y+20, 100, rgba(0x000000, 0.12))
				}
				prev = q
			}
			for k := 0; k <= 60; k++ {
				q := sim.AqToboOutPath(i, float64(k)/60)
				if k > 0 {
					line(dst, prev.X, prev.Y, q.X, q.Y, 104, shade(cols[i], 0.85))
					line(dst, prev.X, prev.Y, q.X, q.Y, 88, rgb(cols[i]))
					if k%4 < 2 { // (les bandes claires du tube, comme sur ses images)
						line(dst, prev.X, prev.Y, q.X, q.Y, 40, shade(cols[i], 1.12))
					}
				}
				prev = q
			}
			// l'escalier de la glissade (à droite)
			for y := r.Y + 400; y < pl.Y-40; y += 50 {
				rect(dst, x+225, y, 70, 30, rgba(0x8a9aa4, 0.7))
			}
		}
	case sim.AqExt:
		pl := p.AqExtPool()
		lag := aqShapeLagoon(pl)
		lag.draw(dst, 130, 0xcbbd9f, 1) // le dallage autour, aux bords courbes
		lag.draw(dst, 124, 0xe6dbc3, 1)
		aqLagoonDecor(dst, pl)
		aqPool(dst, lag, aqWaterShallow, seed, aqLook{aqCopePebble, aqFloorNone})
		aqLadder(dst, V{X: pl.X, Y: pl.C().Y}, V{X: 1})
		for i, f := range []float64{0.22, 0.5, 0.78} { // des bouées et un ballon qui flottent
			aqFloaty(dst, V{X: pl.X + f*pl.W, Y: pl.C().Y + 60*float64(i%2*2-1)}, i)
		}
	case sim.AqTransat:
		aqDeck(dst, r)
		for i := 0; i < 10; i++ {
			q := sim.AqTransatPos(i)
			if i >= p.AqLanes(z) {
				dashedRect(dst, q.X-50, q.Y-110, 100, 220, 4, 20, 0, rgba(0x5a6b45, 0.5))
				continue
			}
			roundRect(dst, q.X-50, q.Y-112, 100, 224, 18, rgb(0xffffff))
			for y := q.Y - 100.0; y < q.Y+100; y += 24 {
				rect(dst, q.X-44, y, 88, 12, rgb([]uint32{0x3498db, 0x1abc9c, 0xe67e22}[i%3]))
			}
			roundRect(dst, q.X-46, q.Y-112, 92, 60, 18, rgb(0xf8f8f8)) // le dossier relevé
		}
	}
	aqClosed(dst, p, z)
}

// aqSpa : un spa (jacuzzi) d'après sa photo : carré aux coins arrondis, un rebord gris clair, un
// appuie-tête gris dans chaque coin (et un au milieu à gauche), des sièges moulés autour d'un
// puits octogonal plus profond, l'écume blanche qui bouillonne, le panneau de commande à droite.
func aqSpa(dst *ebiten.Image, c V, u int) {
	const h = 310.0 // la demi-largeur
	roundRect(dst, c.X-h+14, c.Y-h+18, 2*h, 2*h, 80, rgba(0x000000, 0.12))
	roundRect(dst, c.X-h, c.Y-h, 2*h, 2*h, 80, rgb(0xcfd6d9))
	roundRect(dst, c.X-h+5, c.Y-h+5, 2*h-10, 2*h-10, 76, rgb(0xeef2f3))
	w := h - 42.0 // l'eau
	roundRect(dst, c.X-w, c.Y-w, 2*w, 2*w, 46, rgb(0x5fc4cf))
	roundRect(dst, c.X-w+8, c.Y-w+8, 2*w-16, 2*w-16, 40, rgb(0x93dde2))
	// les sièges moulés : des cloisons qui vont du puits vers les coins et les côtés
	oct := aqPolyPts(c, 125, 8)
	for i, q := range oct {
		a := math.Pi/8 + float64(i)*math.Pi/4
		e := c.Add(V{X: math.Cos(a), Y: math.Sin(a)}.Mul(w / math.Cos(math.Mod(a+math.Pi/4, math.Pi/2)-math.Pi/4)))
		line(dst, q.X, q.Y, e.X, e.Y, 5, rgba(0x3a9fab, 0.5))
	}
	polygon(dst, aqPolyPts(c, 135, 8), rgb(0x52b9c6))
	polygon(dst, oct, rgb(0x2fa6b6))
	aqCaustics(dst, aqShape{aqRR(sim.Rect{X: c.X - w, Y: c.Y - w, W: 2 * w, H: 2 * w}, 46)}, 900+u)
	// l'écume : des traînées blanches qui partent des buses et tourbillonnent
	for i := 0; i < 34; i++ {
		a := hash2(u, i, 7)*2*math.Pi + gameT*0.35*(1+hash2(u, i, 4))
		d := 40 + hash2(u, i, 8)*(w-70)
		p := c.Add(V{X: math.Cos(a) * d, Y: math.Sin(a) * d})
		l := 18 + 30*hash2(u, i, 5)
		t := V{X: -math.Sin(a), Y: math.Cos(a)}.Mul(l)
		line(dst, p.X-t.X, p.Y-t.Y, p.X+t.X, p.Y+t.Y, 7+5*math.Abs(math.Sin(gameT*2+float64(i))), rgba(0xffffff, 0.6))
	}
	for i := 0; i < 20; i++ { // les bulles
		a := hash2(u, i, 17)*2*math.Pi - gameT*0.5
		d := hash2(u, i, 18) * (w - 30)
		r := 4 + 5*math.Abs(math.Sin(gameT*3+float64(i)))
		circle(dst, c.X+math.Cos(a)*d, c.Y+math.Sin(a)*d, r, rgba(0xffffff, 0.75))
	}
	// les appuie-tête (gris), sur le rebord derrière chaque place
	for k := 0; k < 5; k++ {
		q := sim.AqJacuzziSeat(k)
		n := q.Norm()
		hp := c.Add(n.Mul(h - 30))
		if k == 4 {
			hp = c.Add(V{X: -h + 26})
		}
		t := V{X: -n.Y, Y: n.X}
		pts := []V{hp.Add(t.Mul(52)).Add(n.Mul(-22)), hp.Add(t.Mul(52)).Add(n.Mul(18)), hp.Add(t.Mul(-52)).Add(n.Mul(18)), hp.Add(t.Mul(-52)).Add(n.Mul(-22))}
		polygon(dst, pts, rgb(0xa9b2b7))
		line(dst, pts[0].X, pts[0].Y, pts[3].X, pts[3].Y, 6, rgb(0xc5cdd1))
	}
	// le panneau de commande, à droite
	circle(dst, c.X+h-24, c.Y, 30, rgb(0xb2bec3))
	circle(dst, c.X+h-24, c.Y, 22, rgb(0x5a6770))
	circle(dst, c.X+h-24, c.Y, 8, rgb(0xdfe6e9))
}

// aqSaunaRoom : une cabine de sauna, d'après sa photo : plancher clair, murs en rondins, un banc
// court en haut (le seau et sa louche, une serviette pliée), deux gradins à lattes à droite, le
// poêle et ses pierres en bas à gauche, la porte vitrée en bas.
func aqSaunaRoom(dst *ebiten.Image, c sim.Rect) {
	// le plancher (des lames claires)
	rect(dst, c.X, c.Y, c.W, c.H, rgb(0xdcb27c))
	for x := c.X; x < c.X+c.W; x += 46 {
		rect(dst, x, c.Y, 3, c.H, rgb(0xc89a62))
	}
	for k := 0; k < 14; k++ { // (les joints des bouts de lames, en quinconce)
		x := c.X + 46*float64(k%11) + 20
		y := c.Y + 60 + hash2(9, k, 1)*(c.H-120)
		rect(dst, x, y, 26, 3, rgb(0xc89a62))
	}
	// le banc du haut
	tb := sim.Rect{X: c.X + 24, Y: c.Y + 24, W: 260, H: 120}
	rect(dst, tb.X+8, tb.Y+10, tb.W, tb.H, rgba(0x000000, 0.12))
	rect(dst, tb.X, tb.Y, tb.W, tb.H, rgb(0xb97a45))
	for x := tb.X + 6; x < tb.X+tb.W-6; x += 36 {
		rect(dst, x, tb.Y+6, 28, tb.H-12, rgb(0xd29a5e))
	}
	// le seau et sa louche, la serviette pliée
	circle(dst, tb.X+tb.W-30, tb.Y+60, 26, rgb(0x8a5a32))
	circle(dst, tb.X+tb.W-30, tb.Y+60, 19, rgb(0x6a9fb5))
	line(dst, tb.X+tb.W-30, tb.Y+60, tb.X+tb.W+6, tb.Y+32, 6, rgb(0x6b4a2a))
	roundRect(dst, tb.X+8, tb.Y+28, 44, 64, 6, rgb(0xf4f1ea))
	rect(dst, tb.X+8, tb.Y+50, 44, 4, rgb(0xd8d2c4))
	// les deux gradins de droite (le plus haut contre le mur), à lattes en travers
	for g := 0; g < 2; g++ {
		w := 118.0
		b := sim.Rect{X: c.X + c.W - 24 - w*float64(2-g), Y: c.Y + 24, W: w, H: c.H - 190}
		rect(dst, b.X+8, b.Y+10, b.W, b.H, rgba(0x000000, 0.10+0.05*float64(g)))
		rect(dst, b.X, b.Y, b.W, b.H, rgb([]uint32{0xb07040, 0xa86a3c}[g]))
		for y := b.Y + 6; y < b.Y+b.H-6; y += 30 {
			rect(dst, b.X+6, y, b.W-12, 22, rgb([]uint32{0xd9a066, 0xcf955a}[g]))
		}
	}
	// le poêle et ses pierres
	st := sim.Rect{X: c.X + 30, Y: c.Y + c.H - 170, W: 130, H: 130}
	rect(dst, st.X+8, st.Y+10, st.W, st.H, rgba(0x000000, 0.15))
	roundRect(dst, st.X, st.Y, st.W, st.H, 10, rgb(0x4a4a4a))
	rect(dst, st.X+12, st.Y+12, st.W-24, st.H-24, rgb(0x2e2e2e))
	for k := 0; k < 9; k++ {
		circle(dst, st.X+32+float64(k%3)*33, st.Y+32+float64(k/3)*33, 14, rgb([]uint32{0x8a8a8a, 0x6e6e6e, 0x9a9a9a}[k%3]))
	}
	// les murs en rondins, la porte vitrée
	strokeRect(dst, c.X, c.Y, c.W, c.H, 24, rgb(0xb98552))
	strokeRect(dst, c.X+6, c.Y+6, c.W-12, c.H-12, 6, rgb(0xd7a46a))
	rect(dst, c.C().X-60, c.Y+c.H-14, 120, 20, rgb(0xbfe3ef))
}

// aqBenches : un banc le long d'une zone.
func aqBenches(dst *ebiten.Image, r sim.Rect) {
	roundRect(dst, r.X, r.Y, r.W, r.H, 14, rgb(0xb98a5a))
	for x := r.X + 10; x < r.X+r.W-10; x += 60 {
		rect(dst, x, r.Y+6, 4, r.H-12, rgb(0x9a6d40))
	}
}

// aqToy : un jeu d'eau du petit bassin.
func aqToy(dst *ebiten.Image, i int, c V) {
	switch i % 5 {
	case 0: // un champignon qui fait la pluie
		circle(dst, c.X, c.Y, 70, rgba(0xffffff, 0.35))
		circle(dst, c.X, c.Y, 55, rgb(0xe74c3c))
		for k := 0; k < 5; k++ {
			a := float64(k) * 1.26
			circle(dst, c.X+math.Cos(a)*30, c.Y+math.Sin(a)*30, 9, rgb(0xffffff))
		}
	case 1: // un canard géant
		ellipse(dst, c.X, c.Y+10, 60, 40, rgb(0xf7d23a))
		circle(dst, c.X+40, c.Y-20, 26, rgb(0xf7d23a))
		polygon(dst, []V{{X: c.X + 60, Y: c.Y - 24}, {X: c.X + 82, Y: c.Y - 18}, {X: c.X + 60, Y: c.Y - 12}}, rgb(0xe67e22))
		circle(dst, c.X+46, c.Y-26, 4, rgb(0x222222))
	case 2: // un jet d'eau
		circle(dst, c.X, c.Y, 22, rgb(0x2f86c4))
		for k := 0; k < 8; k++ {
			a := float64(k)*0.785 + gameT
			d := 30 + 14*math.Sin(gameT*4+float64(k))
			circle(dst, c.X+math.Cos(a)*d, c.Y+math.Sin(a)*d, 7, rgba(0xffffff, 0.7))
		}
	case 3: // une bouée
		ring(dst, c.X, c.Y, 42, 22, rgb(0xff6f61))
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			circle(dst, c.X+math.Cos(a)*42, c.Y+math.Sin(a)*42, 11, rgb(0xffffff))
		}
	default: // un petit toboggan
		roundRect(dst, c.X-30, c.Y-80, 60, 130, 20, rgb(0x2ecc71))
		roundRect(dst, c.X-20, c.Y-70, 40, 110, 14, rgb(0x7ee2a8))
	}
}

// aqHall : le hall : l'accueil, les cabines du vestiaire, les casiers.
func (g *game) aqHall(dst *ebiten.Image, p *sim.Place, tl, br V) {
	// le tapis de l'entrée
	roundRect(dst, sim.AqDoorX-140, sim.AqBY1-120, 280, 100, 10, rgb(0x5a6b75))
	// les cabines du vestiaire (les autres : des emplacements)
	for i := 0; i < sim.AqVestN; i++ {
		c := sim.AqCab(i)
		if i >= p.AqVests() {
			dashedRect(dst, c.X, c.Y, c.W, c.H, 4, 20, 0, rgba(0x7d93a1, 0.6))
			continue
		}
	}
	// le marquage au sol de la file du vestiaire
	say(dst, "Vestiaires", 7900, 560, 30, true, 0, rgba(0x8a7a5a, 0.6))
}

// aqWorkshop : le local du personnel (à gauche du sauna).
func (g *game) aqWorkshop(dst *ebiten.Image, p *sim.Place, tl, br V) {
	r := sim.AqShop()
	aqTiles(dst, r, 100, 0xcfd5d8, 0xb5bec3, tl, br)
	say(dst, "Réservé au personnel", r.C().X, r.Y+80, 26, true, 0, rgba(0x5a6b75, 0.7))
	// l'établi et le panneau d'outils, contre le mur de gauche
	rect(dst, r.X+20, r.Y+260, 120, 560, rgb(0x8d6e4c))
	rect(dst, r.X+28, r.Y+268, 104, 544, rgb(0xa98463))
	for i := 0; i < 5; i++ {
		y := r.Y + 320 + float64(i)*100
		line(dst, r.X+50, y, r.X+110, y+30, 8, rgb(0x7f8c8d))
		circle(dst, r.X+110, y+30, 10, rgb(0x7f8c8d))
	}
	// les casiers du personnel, en bas
	for i := 0; i < 5; i++ {
		x := r.X + 330 + float64(i)*110
		rect(dst, x, r.Y+r.H-140, 96, 120, rgb(0x5d7b8a))
		rect(dst, x+70, r.Y+r.H-100, 6, 20, rgb(0xeeeeee))
	}
}

// ---------------------------------------------------------------- ce qui a une hauteur

func (g *game) aquaDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, tl, br V) []drawable {
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	t := g.t
	// l'accueil et l'hôtesse
	d := sim.AqDesk()
	add(d.C().X, d.Y+d.H, func() {
		roundRect(dst, d.X, d.Y, d.W, d.H, 14, rgb(0x1f7fc0))
		roundRect(dst, d.X+8, d.Y+8, d.W-16, 30, 8, rgb(0xeaf6fb))
		say(dst, "Accueil", d.C().X, d.Y+62, 22, true, 0, rgb(0xffffff))
	})
	if h := p.Aq.Hostess; h != nil {
		add(h.Pos.X, h.Pos.Y, func() {
			lk := lookFrom(4242)
			lk.shirt, lk.badge, lk.woman, lk.long, lk.skirt = 0x1f9fc0, true, true, true, 0
			drawPerson(dst, h.Pos, sim.V{Y: 1}, 0, false, lk, nil)
		})
	}
	// les cabines du vestiaire (portes fermées quand quelqu'un se change)
	for i := 0; i < p.AqVests(); i++ {
		c := sim.AqCab(i)
		used := p.AqCabUsed(i)
		add(c.C().X, c.Y+c.H, func() {
			rect(dst, c.X, c.Y-30, c.W, c.H+30, rgb(0x2f9ab0))
			rect(dst, c.X+10, c.Y-20, c.W-20, c.H+10, rgb(0x5cc0d4))
			if used {
				rect(dst, c.X+10, c.Y+c.H-60, c.W-20, 50, rgb(0x2a7f92))
				circle(dst, c.X+c.W-36, c.Y+c.H-34, 8, rgb(0xe74c3c)) // (occupé)
			} else {
				circle(dst, c.X+c.W-36, c.Y+c.H-34, 8, rgb(0x2ecc71))
			}
			say(dst, itoa(i+1), c.C().X, c.Y+40, 26, true, 0, rgb(0xffffff))
		})
	}
	// les casiers
	for k, lr := range sim.AqLockers() {
		lr := lr
		k := k
		add(lr.C().X, lr.Y+lr.H, func() {
			rect(dst, lr.X, lr.Y-60, lr.W, lr.H+60, rgb(0x8a9aa4))
			for x := lr.X + 6; x < lr.X+lr.W-40; x += 48 {
				c := uint32(0xd35400)
				if int((x-lr.X)/48+float64(k))%3 == 1 {
					c = 0x2980b9
				}
				rect(dst, x, lr.Y-54, 42, lr.H+48, rgb(c))
				rect(dst, x+30, lr.Y+10, 6, 18, rgb(0xeeeeee))
			}
		})
	}
	// les maîtres nageurs (sur leur chaise haute)
	for _, z := range []int{sim.AqGrand, sim.AqGonfl, sim.AqPetit, sim.AqExt, sim.AqPlongeoir} {
		if !p.AqZoneBuilt(z) || !p.AqHasGuard(z) {
			continue
		}
		pos := aqGuardPos(p, z)
		z := z
		add(pos.X, pos.Y, func() { drawLifeguard(dst, pos, z, t) })
	}
	// les réparateurs (combinaison bleue, casquette, caisse à outils)
	for _, f := range p.Aq.Fixers {
		f := f
		helped := p.AqFixerHelped(f)
		add(f.Pos.X, f.Pos.Y, func() { drawFixer(dst, f, helped, t) })
	}
	// les masseurs, les moniteurs de plongée
	for i := 0; i < p.AqLanes(sim.AqMassage); i++ {
		c := sim.AqMassageCab(i)
		busy := p.AqLaneBusy(sim.AqMassage, i)
		pos := c.C().Add(V{X: 0, Y: -60})
		add(pos.X, pos.Y, func() { drawMasseur(dst, pos, i, busy, t) })
	}
	z := p.AqZoneOf(sim.AqPlongee)
	for i := 0; i < p.AqLanes(sim.AqPlongee); i++ {
		var occ *sim.Bather
		if l := z.Lanes[i]; len(l.Occ) > 0 {
			occ = l.Occ[0]
		}
		ph := 0.0
		if occ != nil {
			ph = occ.Phase
		}
		_, depth, ok, _, mon := sim.AqDive(i, ph)
		if occ == nil {
			mon = sim.AqDiveBench(i).Add(V{X: -45})
			depth, ok = 0, false
		}
		i := i
		add(mon.X, mon.Y, func() { drawDiver(dst, mon, depth, ok, 1, lookFrom(7700+i*31), true, t) })
	}
	// les parasols des transats
	if p.AqZoneBuilt(sim.AqTransat) {
		for i := 0; i < p.AqLanes(sim.AqTransat); i += 2 {
			q := sim.AqTransatPos(i).Add(V{X: 185, Y: -80})
			i := i
			add(q.X, q.Y+120, func() { aqParasol(dst, q, i) })
		}
	}
	// des élèves venus en car : leurs professeurs sont dans l'eau avec eux
	if p.AqSchoolSwim() {
		pool := sim.AqGrandPool()
		for k, q := range []V{{X: pool.X + 140, Y: sim.AqGrandLaneY(1)}, {X: pool.X + pool.W - 140, Y: sim.AqGrandLaneY(3)}} {
			q, k := q, k
			add(q.X, q.Y, func() {
				lk := lookFrom(8800 + k*37)
				drawInWater(dst, q, lk, 0x1f3f6a, 1, false, false, t+float64(k))
			})
		}
	}
	// les palmiers du dehors
	for i, q := range aqPalms {
		q, i := q, i
		if pointSeen(q, 300) {
			add(q.X, q.Y+60, func() { aqPalm(dst, q, i) })
		}
	}
	// les baigneurs
	for _, b := range p.Aq.Bathers {
		b := b
		if b.InCar() || b.Pose == sim.PoseHidden || !pointSeen(b.Pos, 200) {
			continue
		}
		add(b.Pos.X, b.Pos.Y, func() { drawBather(dst, b, t) })
	}
	return ds
}

// aqPalms : les palmiers, entre le toboggan extérieur et l'allée, et le long du bord droit.
var aqPalms = []V{{X: 15100, Y: -600}, {X: 16500, Y: -600}, {X: 17700, Y: -600},
	{X: 18150, Y: -2300}, {X: 18150, Y: -1300}, {X: 18150, Y: 550}, {X: 18150, Y: 1300}}

// aqGuardPos : la chaise haute du maître nageur d'une zone.
func aqGuardPos(p *sim.Place, z int) V {
	switch z {
	case sim.AqGrand:
		pl := sim.AqGrandPool()
		return V{X: pl.X + pl.W + 110, Y: pl.Y + pl.H/2}
	case sim.AqGonfl:
		pl := sim.AqGonflPool()
		return V{X: pl.X + pl.W + 90, Y: pl.Y + pl.H/2}
	case sim.AqPetit:
		pl := sim.AqPetitPool()
		return V{X: pl.X - 90, Y: pl.Y + pl.H/2}
	case sim.AqExt:
		pl := p.AqExtPool()
		return V{X: pl.X - 40, Y: pl.Y + pl.H + 80}
	}
	pl := sim.AqPlongPool()
	return V{X: pl.X - 90, Y: pl.Y + pl.H/2}
}

// drawLifeguard : un maître nageur sur sa chaise haute (polo rouge, sifflet, casquette).
func drawLifeguard(dst *ebiten.Image, pos V, z int, t float64) {
	line(dst, pos.X-30, pos.Y, pos.X-20, pos.Y-50, 6, rgb(0xffffff))
	line(dst, pos.X+30, pos.Y, pos.X+20, pos.Y-50, 6, rgb(0xffffff))
	rect(dst, pos.X-34, pos.Y-56, 68, 10, rgb(0xffffff))
	lk := lookFrom(5100 + z*97)
	lk.shirt, lk.pants, lk.whistle, lk.hat, lk.hatC, lk.skirt = 0xd62d20, 0xf2c230, true, 2, 0xd62d20, 0
	lk.sit, lk.stool = true, true
	drawPerson(dst, V{X: pos.X, Y: pos.Y - 40}, sim.V{Y: 1}, 0, false, lk, nil)
	if z == sim.AqExt { // (dehors : un parasol)
		ellipse(dst, pos.X, pos.Y-150, 90, 40, rgba(0xffffff, 0.9))
		ellipse(dst, pos.X, pos.Y-150, 70, 30, rgba(0xd62d20, 0.9))
	}
}

// drawFixer : un réparateur ; au travail, il manie sa clé à côté de sa caisse à outils.
func drawFixer(dst *ebiten.Image, f *sim.AqFixer, helped bool, t float64) {
	lk := lookFrom(7300 + f.I*61)
	lk.shirt, lk.pants, lk.hat, lk.hatC, lk.skirt, lk.vest = 0x2c5f9e, 0x2c5f9e, 2, 0xf39c12, 0, 0x2c5f9e
	if f.Working {
		rect(dst, f.Pos.X+30, f.Pos.Y-24, 54, 30, rgb(0xc0392b))
		rect(dst, f.Pos.X+48, f.Pos.Y-32, 18, 8, rgb(0x7f1d14))
	}
	drawPerson(dst, f.Pos, f.Face, f.WalkT, f.Moving, lk, nil)
	if f.Working {
		a := 0.5 * math.Sin(t*6+float64(f.I))
		hx, hy := f.Pos.X-18, f.Pos.Y-50
		line(dst, hx, hy, hx-30*math.Cos(a), hy-30*math.Sin(a)-10, 6, rgb(0x95a5a6))
		if helped { // (le joueur l'aide : des étincelles de bonne humeur)
			for k := 0; k < 3; k++ {
				ph := t*3 + float64(k)*2.1
				circle(dst, hx-40+20*math.Cos(ph), hy-50+14*math.Sin(ph), 5, rgb(0xf1c40f))
			}
		}
	}
}

// drawMasseur : un masseur ou une masseuse (tunique blanche), les mains qui bougent quand il masse.
func drawMasseur(dst *ebiten.Image, pos V, i int, busy bool, t float64) {
	lk := lookFrom(6100 + i*53)
	lk.shirt, lk.pants, lk.skirt = 0xffffff, 0x8fbfb0, 0
	drawPerson(dst, pos, sim.V{Y: 1}, 0, false, lk, nil)
	if busy {
		dx := 14 * math.Sin(t*5+float64(i))
		circle(dst, pos.X-16+dx, pos.Y-28, 6, rgb(lk.skin))
		circle(dst, pos.X+16-dx, pos.Y-28, 6, rgb(lk.skin))
	}
}

// drawParasol : un parasol entre deux transats.
func aqParasol(dst *ebiten.Image, q V, i int) {
	circle(dst, q.X+40, q.Y+50, 100, rgba(0x000000, 0.12)) // l'ombre
	rot := float64(i%2) * math.Pi / 8
	for k := 0; k < 8; k++ { // huit pans rouges et blancs (son image)
		a0 := rot + float64(k)*math.Pi/4
		a1 := a0 + math.Pi/4
		c := uint32(0xe8463a)
		if k%2 == 1 {
			c = 0xf7f7f7
		}
		polygon(dst, []V{q, {X: q.X + math.Cos(a0)*100, Y: q.Y + math.Sin(a0)*100}, {X: q.X + math.Cos(a1)*100, Y: q.Y + math.Sin(a1)*100}}, rgb(c))
	}
	for k := 0; k < 8; k++ { // les baleines, un peu plus foncées
		a := rot + float64(k)*math.Pi/4
		line(dst, q.X, q.Y, q.X+math.Cos(a)*100, q.Y+math.Sin(a)*100, 2, rgba(0x000000, 0.12))
	}
	circle(dst, q.X, q.Y, 9, rgb(0xd0d0d0))
}

// aqDeck : la terrasse en bois sous les transats (ses images).
func aqDeck(dst *ebiten.Image, r sim.Rect) {
	x0 := sim.AqTransatPos(0).X - 200
	x1 := sim.AqTransatPos(9).X + 200
	y0, y1 := r.Y+120, r.Y+r.H-20
	rect(dst, x0+12, y0+16, x1-x0, y1-y0, rgba(0x000000, 0.10))
	rect(dst, x0, y0, x1-x0, y1-y0, rgb(0xb98a5c))
	k := 0
	for y := y0; y < y1-4; y += 42 { // les lames, et leurs joints décalés
		rect(dst, x0, y+38, x1-x0, 4, rgb(0x8f6640))
		for x := x0 + float64(k%3)*130; x < x1; x += 390 {
			rect(dst, x, y, 4, 38, rgb(0x9a7048))
		}
		k++
	}
	strokeRect(dst, x0, y0, x1-x0, y1-y0, 6, rgb(0x8f6640))
}

// aqLagoonDecor : autour du lagon, des plantes tropicales et des rochers (sa photo).
func aqLagoonDecor(dst *ebiten.Image, pl sim.Rect) {
	for i, c := range []V{{X: pl.X - 20, Y: pl.Y - 10}, {X: pl.X + pl.W + 20, Y: pl.Y - 10}, {X: pl.X + pl.W + 20, Y: pl.Y + pl.H + 10}} {
		aqTropical(dst, c, i)
		for k := 0; k < 3; k++ { // des rochers à leur pied
			a := float64(k)*2.1 + float64(i)
			q := c.Add(V{X: math.Cos(a) * 130, Y: math.Sin(a) * 90})
			ellipse(dst, q.X+5, q.Y+7, 34, 24, rgba(0x000000, 0.12))
			ellipse(dst, q.X, q.Y, 34, 24, rgb([]uint32{0x9c968c, 0xb9b2a6, 0x8a847a}[k]))
			ellipse(dst, q.X-8, q.Y-7, 14, 9, rgba(0xffffff, 0.25))
		}
	}
	rk := V{X: pl.X - 30, Y: pl.Y + pl.H + 10} // (en bas à gauche : la chaise du maître nageur)
	ellipse(dst, rk.X+50, rk.Y-40, 30, 20, rgb(0xa8a196))
}

// aqTropical : une touffe de grandes feuilles tropicales, et quelques fleurs.
func aqTropical(dst *ebiten.Image, c V, i int) {
	ellipse(dst, c.X+30, c.Y+30, 140, 100, rgba(0x000000, 0.12))
	for k := 0; k < 9; k++ {
		a := float64(k)*2*math.Pi/9 + float64(i)
		d := V{X: math.Cos(a), Y: math.Sin(a)}
		n := V{X: -d.Y, Y: d.X}
		l := 110 + 25*hash2(i, k, 51)
		tip, mid := c.Add(d.Mul(l)), c.Add(d.Mul(l*0.55))
		col := []uint32{0x1f7a45, 0x2f9a58, 0x3fb36a}[k%3]
		polygon(dst, []V{c, mid.Add(n.Mul(42)), tip, mid.Add(n.Mul(-42))}, rgb(col))
		line(dst, c.X, c.Y, tip.X, tip.Y, 3, rgba(0x0f4a28, 0.6))
	}
	for k := 0; k < 4; k++ { // les fleurs
		a := float64(k)*1.7 + float64(i)*0.9
		q := c.Add(V{X: math.Cos(a) * 55, Y: math.Sin(a) * 45})
		circle(dst, q.X, q.Y, 14, rgb([]uint32{0xff6b81, 0xffa94d, 0xf783ac}[(k+i)%3]))
		circle(dst, q.X, q.Y, 5, rgb(0xffe066))
	}
}

// ---------------------------------------------------------------- les baigneurs

// bathLook : son allure (peau, cheveux), son maillot de bain.
func bathLook(b *sim.Bather) (look, uint32) {
	lk := lookFrom(b.Look)
	suit := []uint32{0x1f5fa8, 0xe74c3c, 0x16a085, 0x8e44ad, 0xf39c12, 0x2c3e50, 0xe84393, 0x27ae60}[(b.Look/11)%8]
	switch b.Bus { // venus en car : leur tenue (avant de se changer)
	case sim.AqBusFire:
		lk.shirt, lk.pants, lk.skirt = 0x1d2a4a, 0x1d2a4a, 0
	case sim.AqBusPolice:
		lk.shirt, lk.pants, lk.skirt = 0x7fa7d6, 0x1f2f5a, 0
	case sim.AqBusGuards:
		lk.shirt, lk.pants, lk.skirt = 0x5b6770, 0x2e3a42, 0
	}
	return lk, suit
}

func bathScale(b *sim.Bather) float64 {
	switch b.Age {
	case sim.AqKid:
		return 0.62
	case sim.AqTeen:
		return 0.84
	}
	return 1
}

func drawBather(dst *ebiten.Image, b *sim.Bather, t float64) {
	lk, suit := bathLook(b)
	k := bathScale(b)
	switch b.Pose {
	case sim.PoseSwim:
		drawSwimmer(dst, b.Pos, b.Face, lk, suit, k, t+float64(b.Look%97))
	case sim.PoseBath, sim.PosePlay:
		drawInWater(dst, b.Pos, lk, suit, k, b.Age == sim.AqKid, b.Pose == sim.PosePlay, t+float64(b.Look%53))
	case sim.PoseSit:
		tl := lk
		tl.shirt = lk.skin
		if tl.woman {
			tl.shirt = suit
		}
		tl.skirt = 0
		ellipse(dst, b.Pos.X+b.Face.X*30, b.Pos.Y+b.Face.Y*30, 30, 22, rgba(0xffffff, 0.9)) // (la serviette sur les genoux)
		drawSeatedTop(dst, b.Pos, b.Face, tl)
	case sim.PoseLie:
		aqLying(dst, b.Pos, lk, suit, k, b.Z == sim.AqMassage)
	case sim.PoseSlide:
		drawSliding(dst, b.Pos, lk, suit, k, t)
	case sim.PoseJump:
		drawJumping(dst, b.Pos, lk, suit, k, b.Phase)
	case sim.PoseDive:
		drawDiver(dst, b.Pos, b.Depth, b.OK, b.Suit, lk, false, t)
	default:
		sw := 0.0
		if b.Moving {
			sw = math.Sin(b.WalkT * 12)
		}
		if b.Pose == sim.PoseClimb {
			sw = math.Sin(t * 9)
		}
		drawBody(dst, b.Pos, b.Face, lk, suit, k, b.Swim, sw, b.Age == sim.AqKid)
	}
}

// drawBody : un baigneur debout (vu de face, comme les autres personnages), en maillot ou habillé.
// Les femmes et les filles portent un maillot une pièce ; les hommes un short de bain.
func drawBody(dst *ebiten.Image, pos, face V, lk look, suit uint32, k float64, swim bool, sw float64, kid bool) {
	x, y := pos.X, pos.Y
	S := func(v float64) float64 { return v * k }
	ellipse(dst, x, y, S(22), S(8), rgba(0x000000, 0.22))
	legs, top, arms := lk.pants, lk.shirt, lk.shirt
	if swim {
		legs, top, arms = lk.skin, lk.skin, lk.skin
	}
	bob := math.Abs(sw) * 2 * k
	rect(dst, x-S(11), y-S(24), S(9), S(22)+sw*3*k, rgb(legs))
	rect(dst, x+S(2), y-S(24), S(9), S(22)-sw*3*k, rgb(legs))
	foot := uint32(0x3a2a1a)
	if swim {
		foot = 0x2c8fb0 // (des sandales de piscine)
	}
	roundRect(dst, x-S(13), y-S(5)+sw*3*k, S(12), S(7), 3, rgb(foot))
	roundRect(dst, x+S(1), y-S(5)-sw*3*k, S(12), S(7), 3, rgb(foot))
	// le corps
	roundRect(dst, x-S(17), y-S(58)-bob, S(34), S(38), S(12), rgb(top))
	if swim {
		if lk.woman {
			roundRect(dst, x-S(16), y-S(54)-bob, S(32), S(34), S(10), rgb(suit)) // une pièce
			rect(dst, x-S(11), y-S(60)-bob, S(5), S(8), rgb(suit))               // les bretelles
			rect(dst, x+S(6), y-S(60)-bob, S(5), S(8), rgb(suit))
		} else {
			roundRect(dst, x-S(17), y-S(30)-bob, S(34), S(14), S(5), rgb(suit)) // le short de bain
			rect(dst, x-S(2), y-S(28)-bob, S(4), S(10), shade(suit, 0.75))
		}
	} else if lk.skirt != 0 {
		polygon(dst, []V{{X: x - S(15), Y: y - S(30) - bob}, {X: x + S(15), Y: y - S(30) - bob}, {X: x + S(21), Y: y - S(7)}, {X: x - S(21), Y: y - S(7)}}, rgb(lk.skirt))
	}
	// les bras
	rect(dst, x-S(23), y-S(54)-bob-sw*2*k, S(8), S(24), rgb(arms))
	rect(dst, x+S(15), y-S(54)-bob+sw*2*k, S(8), S(24), rgb(arms))
	circle(dst, x-S(19), y-S(29)-bob-sw*2*k, S(5), rgb(lk.skin))
	circle(dst, x+S(19), y-S(29)-bob+sw*2*k, S(5), rgb(lk.skin))
	if kid && swim { // les brassards
		roundRect(dst, x-S(26), y-S(52)-bob-sw*2*k, S(14), S(12), S(5), rgb(0xff8a3d))
		roundRect(dst, x+S(12), y-S(52)-bob+sw*2*k, S(14), S(12), S(5), rgb(0xff8a3d))
	}
	// la tête
	hy := y - S(74) - bob
	if lk.woman {
		roundRect(dst, x-S(19), hy-S(10), S(38), S(26), S(13), rgb(lk.hair))
		if face.Y >= -0.5 {
			roundRect(dst, x-S(19), hy, S(10), S(26), S(5), rgb(lk.hair))
			roundRect(dst, x+S(9), hy, S(10), S(26), S(5), rgb(lk.hair))
		}
	}
	circle(dst, x, hy, S(16), rgb(lk.skin))
	if face.Y < -0.5 {
		circle(dst, x, hy, S(16), rgb(lk.hair))
		return
	}
	polygon(dst, []V{{X: x - S(16), Y: hy - S(2)}, {X: x - S(14), Y: hy - S(12)}, {X: x, Y: hy - S(18)}, {X: x + S(14), Y: hy - S(12)}, {X: x + S(16), Y: hy - S(2)}, {X: x + S(8), Y: hy - S(8)}, {X: x - S(8), Y: hy - S(8)}}, rgb(lk.hair))
	ex := face.X * 5 * k
	circle(dst, x-S(6)+ex, hy+S(2), S(2.4), rgb(0x2a2a2a))
	circle(dst, x+S(6)+ex, hy+S(2), S(2.4), rgb(0x2a2a2a))
}

// drawInWater : quelqu'un dans l'eau jusqu'aux épaules (un petit qui joue lève les bras).
func drawInWater(dst *ebiten.Image, pos V, lk look, suit uint32, k float64, kid, play bool, t float64) {
	x, y := pos.X, pos.Y
	bob := 3 * math.Sin(t*2.2)
	ring(dst, x, y+4, 30*k, 3, rgba(0xffffff, 0.5))
	ellipse(dst, x, y+bob, 26*k, 12*k, rgb(lk.skin)) // les épaules
	if lk.woman {
		rect(dst, x-14*k, y-10*k+bob, 5*k, 10*k, rgb(suit))
		rect(dst, x+9*k, y-10*k+bob, 5*k, 10*k, rgb(suit))
	}
	if play {
		ay := 26*k + 8*math.Sin(t*6)
		line(dst, x-20*k, y+bob, x-28*k, y-ay+bob, 7*k, rgb(lk.skin))
		line(dst, x+20*k, y+bob, x+28*k, y-ay+bob, 7*k, rgb(lk.skin))
	}
	if kid {
		roundRect(dst, x-32*k, y-6*k+bob, 14*k, 12*k, 5*k, rgb(0xff8a3d))
		roundRect(dst, x+18*k, y-6*k+bob, 14*k, 12*k, 5*k, rgb(0xff8a3d))
	}
	hy := y - 18*k + bob
	if lk.woman {
		circle(dst, x, hy-2*k, 17*k, rgb(lk.hair))
	}
	circle(dst, x, hy, 15*k, rgb(lk.skin))
	polygon(dst, []V{{X: x - 15*k, Y: hy - 2*k}, {X: x - 13*k, Y: hy - 11*k}, {X: x, Y: hy - 17*k}, {X: x + 13*k, Y: hy - 11*k}, {X: x + 15*k, Y: hy - 2*k}, {X: x + 7*k, Y: hy - 7*k}, {X: x - 7*k, Y: hy - 7*k}}, rgb(lk.hair))
	circle(dst, x-5*k, hy+2*k, 2.2*k, rgb(0x2a2a2a))
	circle(dst, x+5*k, hy+2*k, 2.2*k, rgb(0x2a2a2a))
	rect(dst, x-30*k, y+8*k, 60*k, 4, rgba(0xffffff, 0.35)) // (la surface de l'eau)
}

// drawSwimmer : un nageur vu de dessus (le corps sous l'eau, la tête et les bras qui sortent).
func drawSwimmer(dst *ebiten.Image, pos, face V, lk look, suit uint32, k float64, t float64) {
	d := face
	if d.Len() < 0.1 {
		d = V{X: 1}
	}
	d = d.Norm()
	n := V{X: -d.Y, Y: d.X}
	body := pos.Sub(d.Mul(40 * k))
	// le corps, sous l'eau (plus pâle)
	polygon(dst, []V{body.Add(n.Mul(16 * k)).Add(d.Mul(30 * k)), body.Add(n.Mul(-16 * k)).Add(d.Mul(30 * k)), body.Add(n.Mul(-11 * k)).Add(d.Mul(-30 * k)), body.Add(n.Mul(11 * k)).Add(d.Mul(-30 * k))}, rgba(lk.skin, 0.55))
	sb := body.Add(d.Mul(-4 * k))
	if lk.woman {
		sb = body.Add(d.Mul(8 * k))
	}
	circle(dst, sb.X, sb.Y, 14*k, rgba(suit, 0.7))
	// les jambes qui battent
	for _, s := range []float64{-1, 1} {
		f := body.Add(d.Mul(-55 * k)).Add(n.Mul(s * (8 + 4*math.Sin(t*10+s)) * k))
		line(dst, body.X-d.X*30*k+n.X*s*7*k, body.Y-d.Y*30*k+n.Y*s*7*k, f.X, f.Y, 8*k, rgba(lk.skin, 0.5))
	}
	// le sillage
	for i := 1; i <= 3; i++ {
		w := body.Add(d.Mul(-float64(i) * 30 * k))
		ellipse(dst, w.X, w.Y, (10+float64(i)*6)*k, (6+float64(i)*3)*k, rgba(0xffffff, 0.25/float64(i)))
	}
	// les bras (crawl)
	a := t * 4
	for i, s := range []float64{-1, 1} {
		ph := a + float64(i)*math.Pi
		reach := 24 + 22*math.Sin(ph)
		sh := pos.Add(d.Mul(-10 * k)).Add(n.Mul(s * 16 * k))
		h := sh.Add(d.Mul(reach * k)).Add(n.Mul(s * 8 * k))
		line(dst, sh.X, sh.Y, h.X, h.Y, 8*k, rgb(lk.skin))
		if math.Sin(ph) > 0.7 {
			circle(dst, h.X, h.Y, 9*k, rgba(0xffffff, 0.6)) // (une éclaboussure)
		}
	}
	// la tête (bonnet de bain pour les cheveux longs)
	cap := lk.hair
	if lk.woman {
		cap = suit
	}
	circle(dst, pos.X, pos.Y, 14*k, rgb(lk.skin))
	hc := pos.Sub(d.Mul(4 * k))
	circle(dst, hc.X, hc.Y, 13*k, rgb(cap))
}

// drawLying : quelqu'un allongé, vu de dessus : sur le ventre, une serviette sur le dos (massage) ;
// sur le dos, des lunettes de soleil (transat).
func aqLying(dst *ebiten.Image, pos V, lk look, suit uint32, k float64, massage bool) {
	x, y := pos.X, pos.Y
	if massage { // la tête à gauche, une serviette du bas du dos aux genoux
		roundRect(dst, x-120*k, y-22*k, 210*k, 44*k, 20*k, rgb(lk.skin))
		circle(dst, x-150*k, y, 18*k, rgb(lk.hair))
		roundRect(dst, x-30*k, y-28*k, 120*k, 56*k, 12*k, rgb(0xffffff))
		line(dst, x-110*k, y-20*k, x-80*k, y-30*k, 9*k, rgb(lk.skin))
		line(dst, x-110*k, y+20*k, x-80*k, y+30*k, 9*k, rgb(lk.skin))
		return
	}
	// sur le transat : la tête en haut, le maillot, les jambes
	roundRect(dst, x-22*k, y-60*k, 44*k, 80*k, 18*k, rgb(lk.skin))
	if lk.woman {
		roundRect(dst, x-20*k, y-50*k, 40*k, 64*k, 14*k, rgb(suit))
	} else {
		roundRect(dst, x-22*k, y+4*k, 44*k, 22*k, 8*k, rgb(suit))
	}
	rect(dst, x-18*k, y+20*k, 15*k, 70*k, rgb(lk.skin))
	rect(dst, x+3*k, y+20*k, 15*k, 70*k, rgb(lk.skin))
	line(dst, x-24*k, y-50*k, x-30*k, y+10*k, 9*k, rgb(lk.skin))
	line(dst, x+24*k, y-50*k, x+30*k, y+10*k, 9*k, rgb(lk.skin))
	hy := y - 80*k
	if lk.woman {
		circle(dst, x, hy-6*k, 19*k, rgb(lk.hair))
	}
	circle(dst, x, hy, 16*k, rgb(lk.skin))
	rect(dst, x-12*k, hy-2*k, 24*k, 6*k, rgb(0x222222)) // les lunettes de soleil
}

// drawSliding : quelqu'un qui glisse (assis, les bras en l'air).
func drawSliding(dst *ebiten.Image, pos V, lk look, suit uint32, k float64, t float64) {
	x, y := pos.X, pos.Y
	ellipse(dst, x, y, 28*k, 20*k, rgba(0xffffff, 0.5))
	roundRect(dst, x-16*k, y-30*k, 32*k, 36*k, 12*k, rgb(lk.skin))
	if lk.woman {
		roundRect(dst, x-15*k, y-28*k, 30*k, 30*k, 10*k, rgb(suit))
	} else {
		roundRect(dst, x-16*k, y-8*k, 32*k, 12*k, 5*k, rgb(suit))
	}
	line(dst, x-14*k, y-26*k, x-26*k, y-62*k, 8*k, rgb(lk.skin))
	line(dst, x+14*k, y-26*k, x+26*k, y-62*k, 8*k, rgb(lk.skin))
	hy := y - 44*k
	if lk.woman {
		circle(dst, x, hy-2*k, 17*k, rgb(lk.hair))
	}
	circle(dst, x, hy, 15*k, rgb(lk.skin))
	circle(dst, x, hy-5*k, 12*k, rgb(lk.hair))
	ellipse(dst, x, hy+6*k, 5*k, 4*k, rgb(0x6b1f1f)) // (il crie de joie)
}

// drawJumping : un saut (du plongeoir, d'un gonflable) : il grossit en montant, rapetisse en
// tombant, puis une gerbe d'eau.
func drawJumping(dst *ebiten.Image, pos V, lk look, suit uint32, k float64, f float64) {
	if f > 0.85 { // l'éclaboussure
		r := 30 + 60*(f-0.85)/0.15
		ring(dst, pos.X, pos.Y, r, 8, rgba(0xffffff, 0.8))
		circle(dst, pos.X, pos.Y, r*0.5, rgba(0xffffff, 0.6))
		return
	}
	s := k * (1 + 0.35*math.Sin(f*math.Pi))
	drawBody(dst, pos, V{Y: 1}, lk, suit, s, true, 0, false)
	line(dst, pos.X-18*s, pos.Y-54*s, pos.X-24*s, pos.Y-96*s, 8*s, rgb(lk.skin))
	line(dst, pos.X+18*s, pos.Y-54*s, pos.X+24*s, pos.Y-96*s, 8*s, rgb(lk.skin))
}

// drawDiver : un plongeur (combinaison noire, bouteille jaune, masque) vu de dessus ; plus il est
// profond, plus il est petit et bleu ; des bulles montent. ok : le signe « ok » (le pouce et
// l'index en rond). suit : la tenue (en train de l'enfiler ou de l'enlever).
func drawDiver(dst *ebiten.Image, pos V, depth float64, ok bool, suit float64, lk look, monitor bool, t float64) {
	if suit < 0.5 && !monitor { // pas encore équipé : debout, en maillot, la combinaison dans les mains
		drawBody(dst, pos, V{Y: 1}, lk, 0x222222, 1, true, 0, false)
		roundRect(dst, pos.X-30, pos.Y-50, 60, 24, 8, rgb(0x222222))
		return
	}
	k := 1 - 0.4*depth
	if depth == 0 { // au bord : debout, équipé
		wet := lk
		wet.shirt, wet.pants, wet.skirt = 0x1e1e1e, 0x1e1e1e, 0
		if monitor {
			wet.shirt = 0x1e1e1e
		}
		drawPerson(dst, pos, V{Y: 1}, 0, false, wet, nil)
		roundRect(dst, pos.X-12, pos.Y-62, 24, 34, 8, rgb(0xf2c230)) // la bouteille
		rect(dst, pos.X-13, pos.Y-80, 26, 8, rgb(0x5dade2))          // le masque
		if monitor {
			rect(dst, pos.X-17, pos.Y-46, 34, 5, rgb(0xd62d20)) // (le moniteur : une bande rouge)
		}
		return
	}
	alpha := 1 - 0.45*depth
	// le corps à l'horizontale, la bouteille, les palmes
	roundRect(dst, pos.X-16*k, pos.Y-40*k, 32*k, 80*k, 14*k, rgba(0x1e1e1e, alpha))
	roundRect(dst, pos.X-9*k, pos.Y-30*k, 18*k, 44*k, 7*k, rgba(0xf2c230, alpha))
	sw := 10 * math.Sin(t*5)
	polygon(dst, []V{{X: pos.X - 14*k, Y: pos.Y + 40*k}, {X: pos.X - 24*k + sw*k, Y: pos.Y + 80*k}, {X: pos.X - 4*k, Y: pos.Y + 74*k}}, rgba(0x1a73c7, alpha))
	polygon(dst, []V{{X: pos.X + 14*k, Y: pos.Y + 40*k}, {X: pos.X + 24*k - sw*k, Y: pos.Y + 80*k}, {X: pos.X + 4*k, Y: pos.Y + 74*k}}, rgba(0x1a73c7, alpha))
	circle(dst, pos.X, pos.Y-48*k, 14*k, rgba(0x1e1e1e, alpha))
	rect(dst, pos.X-11*k, pos.Y-56*k, 22*k, 8*k, rgba(0x5dade2, alpha))
	if monitor {
		rect(dst, pos.X-16*k, pos.Y-6*k, 32*k, 5*k, rgba(0xd62d20, alpha))
	}
	// l'eau par-dessus (la profondeur)
	circle(dst, pos.X, pos.Y, 60*k, rgba(0x0c3a6e, 0.35*depth))
	// les bulles
	for i := 0; i < 4; i++ {
		f := math.Mod(t*0.8+float64(i)*0.25, 1)
		circle(dst, pos.X+8*math.Sin(t*3+float64(i)), pos.Y-60*k-f*60, 4+5*f, rgba(0xffffff, 0.7*(1-f)))
	}
	if ok { // le signe « ok »
		ring(dst, pos.X+30*k, pos.Y-40*k, 8, 3, rgb(0xffffff))
		roundRect(dst, pos.X+38*k, pos.Y-86*k, 56, 32, 10, rgba(0xffffff, 0.9))
		say(dst, "OK", pos.X+38*k+28, pos.Y-70*k, 18, true, 0, rgb(0x1f5f9a))
	}
}

// aquaHint : le conseil du bas de l'écran, au centre aquatique.
func (g *game) aquaHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	here := func(r sim.Rect) bool { return r.Has(pl.Pos) }
	if p.AqVests() == 0 {
		if sp := p.Spot("vestiaires"); sp != nil {
			if here(sp.Zone) {
				return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
			}
			return "Achète une cabine de vestiaire (dans le hall) : sans elle, personne n'entre.", sp.Zone.C(), true
		}
	}
	if p.AqOpenN() == 0 {
		// une zone achetée mais fermée : ce qui lui manque
		for z := range sim.AqKinds {
			if !p.AqZoneBuilt(z) {
				continue
			}
			for _, sp := range p.Spots {
				if p.SpotVisible(sp) && sim.AqKinds[z].R.Has(sp.Zone.C()) {
					if u := p.SpotUpgrade(sp); u != nil && g.sim.Levels[u.Key] == 0 {
						if here(sp.Zone) {
							return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
						}
						return tr.F("La zone « {zone} » est encore fermée : achète ce qui lui manque.", "zone", tr.T(sim.AqKinds[z].Name)), sp.Zone.C(), true
					}
				}
			}
		}
		var best *sim.Unlock
		for _, u := range p.Unlocks {
			if !u.Done && !u.Secret && (u.Requires == nil || u.Requires()) && (best == nil || u.Cost < best.Cost) {
				best = u
			}
		}
		if best != nil {
			if here(best.Zone) {
				return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
			}
			return "Achète ta première zone : toutes sont ouvertes dès le départ.", best.Zone.C(), true
		}
	}
	// les pannes
	for _, f := range p.Aq.Fixers {
		if f.Working && f.Z >= 0 && f.Pos.Dist(pl.Pos) < sim.HelpDist {
			return "Reste là : tu aides le réparateur (deux fois plus vite).", V{}, false
		}
	}
	for z := range sim.AqKinds {
		if !p.AqBroken(z) {
			continue
		}
		if p.AqFixers() == 0 {
			if sp := p.Spot("reparateurs"); sp != nil {
				if here(sp.Zone) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return tr.F("« {zone} » est en panne : embauche un réparateur dans le local du personnel.", "zone", tr.T(sim.AqKinds[z].Name)), sp.Zone.C(), true
			}
		}
		if zn := p.AqZoneOf(z); zn.Fixer != nil && zn.Fixer.Working {
			return tr.F("« {zone} » est en panne : tiens-toi à côté du réparateur, il ira deux fois plus vite.", "zone", tr.T(sim.AqKinds[z].Name)), zn.Fixer.Pos, true
		}
	}
	if !p.AqDeskManned() && len(p.Aq.DeskQ) > 0 {
		return "Des visiteurs attendent à l'accueil : embauche une hôtesse, ou mets-toi derrière le comptoir.", sim.AqDeskZone().C(), true
	}
	if p.AqDeskManned() && p.Aq.Hostess == nil && here(sim.AqDeskZone()) {
		return "Reste là : tu encaisses les entrées.", V{}, false
	}
	return "", V{}, false
}
