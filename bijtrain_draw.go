package main

import (
	"math"

	"ville/sim"

	"github.com/hajimehoshi/ebiten/v2"
)

// Le train des bijoux (sim/bijtrain.go) : la seconde voie de la mine, les drones de l'entrepôt, le train ;
// à la bijouterie, la voie de derrière et les trappes des réserves.

// drawBijTrain : la locomotive (bordeaux, filets d'or ; devant, à droite) et ses wagons blindés, ouverts sur le
// dessus, où l'on voit les lingots et les pierres.
func drawBijTrain(dst *ebiten.Image, x, y float64, cars int, items []sim.Item, moving bool, t float64) {
	drawTrainStyle(dst, x, y, cars, items, moving, t, trainStyle{0x7a1f3a, 0x5a1528, 0x3e0e1b, 0xd4af37, 0x3d4652, "Bijoux"})
}

// trainStyle : les couleurs d'un train (24/12 : celui du bricolage est vert et jaune) et le nom sur sa chaudière.
type trainStyle struct {
	body, cab, roof, trim, wagon uint32
	label                        string
}

func drawTrainStyle(dst *ebiten.Image, x, y float64, cars int, items []sim.Item, moving bool, t float64, st trainStyle) {
	a := 0.0
	if moving {
		a = x / 16
	}
	roundRect(dst, x-296, y-80, 340, 112, 16, rgba(0x000000, 0.22))
	// la chaudière, la cabine, la cheminée
	roundRect(dst, x-300, y-90, 300, 110, 18, rgb(st.body))
	rect(dst, x-300, y-14, 300, 10, rgb(st.trim))
	rect(dst, x-300, y-60, 300, 4, rgb(st.trim))
	roundRect(dst, x-300, y-140, 120, 70, 10, rgb(st.cab))
	rect(dst, x-304, y-148, 128, 14, rgb(st.roof))
	rect(dst, x-286, y-128, 40, 34, rgb(0xfff1c4))
	rect(dst, x-238, y-128, 40, 34, rgb(0xfff1c4))
	circle(dst, x-110, y-92, 18, rgb(st.trim)) // (le dôme)
	rect(dst, x-62, y-130, 30, 44, rgb(0x2a2a2e))
	rect(dst, x-68, y-138, 42, 12, rgb(st.trim))
	circle(dst, x-6, y-52, 14, rgb(0xfff3b0))
	ring(dst, x-6, y-52, 14, 3, rgb(st.trim))
	polygon(dst, []V{{X: x, Y: y - 10}, {X: x + 44, Y: y + 26}, {X: x, Y: y + 26}}, rgb(0x2a2a2e))
	if moving {
		for k := 0; k < 4; k++ {
			ph := math.Mod(t*1.2+float64(k)/4, 1)
			circle(dst, x-47-ph*120, y-150-ph*50, 14+ph*24, rgba(0xe6e6e6, 0.65*(1-ph)))
		}
	}
	for k := 0; k < 4; k++ {
		wx := x - 260 + float64(k)*70
		circle(dst, wx, y+22, 18, rgb(0x2a2a2e))
		circle(dst, wx, y+22, 7, rgb(st.trim))
		line(dst, wx, y+22, wx+12*math.Cos(a), y+22+12*math.Sin(a), 3, rgb(0xc8ced4))
	}
	line(dst, x-260+12*math.Cos(a), y+22+12*math.Sin(a), x-50+12*math.Cos(a), y+22+12*math.Sin(a), 5, rgb(0xc8ced4))
	say(dst, st.label, x-150, y-36, 22, true, 0, rgb(0xffe7a0))
	// les wagons : chacun montre sa part du chargement
	per := 0
	if cars > 0 {
		per = (len(items) + cars - 1) / cars
	}
	for c := 0; c < cars; c++ {
		x0 := x - 300 - 10 - float64(c+1)*230
		line(dst, x0+220, y-20, x0+240, y-20, 6, rgb(0x333333))
		roundRect(dst, x0+6, y-70, 220, 96, 10, rgba(0x000000, 0.2))
		roundRect(dst, x0, y-80, 220, 96, 10, rgb(st.wagon))
		for k := 1; k < 5; k++ { // (les rivets du blindage)
			circle(dst, x0+float64(k)*44, y-4, 3, rgb(0x8a929a))
		}
		rect(dst, x0, y-30, 220, 4, rgb(st.trim))
		rect(dst, x0+10, y-72, 200, 36, rgb(0x232830))
		var mine []sim.Item
		if per > 0 && c*per < len(items) {
			mine = items[c*per : min(len(items), (c+1)*per)]
		}
		show := min(len(mine), 14)
		for k := 0; k < show; k++ {
			it := mine[k*len(mine)/max(1, show)]
			drawItem(dst, it, x0+24+float64(k%7)*29, y-46-float64(k/7)*14, 13)
		}
		for _, wx := range []float64{x0 + 40, x0 + 180} {
			circle(dst, wx, y+20, 15, rgb(0x2a2a2e))
			line(dst, wx, y+20, wx+9*math.Cos(a), y+20+9*math.Sin(a), 3, rgb(0x8a929a))
		}
	}
}

// bijTrack : une voie droite, sur son lit de gravier, à la hauteur y.
func bijTrack(dst *ebiten.Image, x0, x1, y float64) {
	rect(dst, x0, y-46, x1-x0, 92, rgb(0x938a7c))
	rect(dst, x0, y-40, x1-x0, 80, rgb(0xa8a094))
	mineRails(dst, []V{{X: x0, Y: y}, {X: x1, Y: y}}, 0xc7ced6)
}

// ---------------------------------------------------------------- à la mine

// mineBijGround : la seconde voie (à la place de la route), son panneau, les bases des drones.
func (g *game) mineBijGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	y := sim.MineTrain2Y
	bijTrack(dst, tl.X-40, br.X+40, y)
	// le quai du train des bijoux : une bordure jaune, un panneau
	sx := sim.MineBijStop() - 900
	rect(dst, sx-500, y-62, 1300, 12, rgb(0xf2d34a))
	roundRect(dst, sx-170, y-150, 340, 60, 12, rgb(0x7a1f3a))
	roundRect(dst, sx-164, y-144, 328, 48, 10, rgb(0xfff1c4))
	say(dst, "Train des bijoux", sx, y-120, 22, true, 0, rgb(0x7a1f3a))
	// les bases des drones, sous les cases de l'entrepôt
	for i := range sim.MineOres {
		if !sim.MineHasDrone(i) || !p.MineDroneOn(i) {
			continue
		}
		b := sim.MineDronePad(i)
		roundRect(dst, b.X, b.Y, b.W, b.H, 14, rgb(0x55595f))
		ring(dst, b.C().X, b.C().Y, 34, 4, rgb(0xf2d34a))
		say(dst, "H", b.C().X, b.C().Y, 26, true, 0, rgb(0xf2d34a))
	}
}

// mineBijDrawables : les drones et le train des bijoux, à la mine.
func (g *game) mineBijDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	if tr, b := p.MineBijTrain(); tr != nil {
		x := tr.X
		moving := tr.State != 2
		cars := b.BijTrainCars()
		items := b.BijTrainItems()
		ds = append(ds, drawable{x: x, y: sim.MineTrain2Y + 40, fn: func() { drawBijTrain(dst, x, sim.MineTrain2Y, cars, items, moving, t) }})
	}
	for _, d := range p.MineDrones() {
		d := d
		it := sim.MineOres[d.Ore].Out
		ds = append(ds, drawable{x: d.Pos.X, y: d.Pos.Y + 3000, fn: func() { // (au-dessus de tout : il vole)
			k := 1.6
			if d.Phase != 0 {
				ellipse(dst, d.Pos.X, d.Pos.Y+60, 26, 8, rgba(0x000000, 0.18))
			}
			if d.N > 0 {
				drawItem(dst, it, d.Pos.X, d.Pos.Y+26, 16)
			}
			drawDroneShape(dst, d.Pos.X, d.Pos.Y, k, t)
		}})
	}
	return ds
}

// ---------------------------------------------------------------- à la bijouterie

// bijTrainGround : la voie derrière la bijouterie et, pour chaque zone ouverte, la goulotte de sa trappe
// jusqu'à la réserve.
func (g *game) bijTrainGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	bijTrack(dst, tl.X-40, br.X+40, sim.BijTrainY)
	for z := range sim.BijZones {
		if !p.BijZoneOpen(z) {
			continue
		}
		hx := sim.BijHatchX(z)
		y0, y1 := sim.BijTrainY+50, sim.BijTop-30
		rect(dst, hx-34, y0, 68, y1-y0, rgb(0x3a3d42))
		rect(dst, hx-26, y0, 52, y1-y0, rgb(0x55595f))
		on := p.BijTrainUnloading(z)
		ph := 0.0
		if on {
			ph = math.Mod(t*120, 26)
		}
		for yy := y0 + ph; yy < y1; yy += 26 {
			line(dst, hx-26, yy, hx+26, yy, 2, rgba(0x222428, 0.8))
		}
		if on {
			for yy := y0 + math.Mod(t*120, 52); yy < y1-10; yy += 52 {
				bijIngotC(dst, hx, yy, 26, sim.BijZones[z].Metal)
			}
		}
		roundRect(dst, hx-60, y1-14, 120, 28, 8, rgb(0x2b2140)) // (la trappe, dans le mur)
		rect(dst, hx-50, y1-6, 100, 12, rgb(0xd4af37))
	}
}

// bijTrainDrawables : le train des bijoux, derrière la bijouterie.
func (g *game) bijTrainDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	tr := &p.Bij.Train
	if tr.State < 5 || tr.State > 7 { // (19/12 : 8 à 11, vers la Maison de la Mode)
		return ds
	}
	x := tr.X
	moving := tr.State != 6
	cars := p.BijTrainCars()
	items := p.BijTrainItems()
	t := g.t
	return append(ds, drawable{x: x, y: sim.BijTrainY + 40, fn: func() { drawBijTrain(dst, x, sim.BijTrainY, cars, items, moving, t) }})
}
