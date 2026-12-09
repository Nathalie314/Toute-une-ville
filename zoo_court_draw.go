package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le décor des zones de restauration du zoo (9/12, demande : « Les zones de restauration sont
// moches. Rajoute des poubelles, des fleurs, des fontaines, des jeux pour enfants, juste pour
// faire joli ») : rien de tout ça ne compte pour la simulation.
//
// Les tables occupent trois colonnes au milieu (550, 1200, 1850 depuis le bord gauche) ; le décor
// se loge dans les marges (à gauche : une fontaine et des parterres ; à droite : l'aire de jeux),
// le long du passage qui traverse la zone, et entre les tables (les poubelles).

// zooCourtDecor : les éléments debout (triés avec les visiteurs).
func (g *game) zooCourtDecor(dst *ebiten.Image, side int, ds []drawable, in func(V, float64) bool) []drawable {
	t := g.t
	x0 := sim.ZooCourtX(side)
	add := func(q V, r float64, fn func()) {
		if in(q, r) {
			ds = append(ds, drawable{x: q.X, y: q.Y, fn: fn})
		}
	}
	// la fontaine (en bas à gauche) et l'aire de jeux (en bas à droite)
	fo := V{X: x0 + 225, Y: -1100}
	add(fo, 300, func() { drawFancyFountain(dst, side, fo, 0.95, t) })
	pg := V{X: x0 + 2185, Y: -1170}
	add(pg, 400, func() { drawZooPlayground(dst, pg, t) })
	// une petite fontaine en haut de chaque marge
	for i, x := range []float64{x0 + 225, x0 + 2185} {
		q := V{X: x, Y: -2980}
		k := i + side + 1
		add(q, 250, func() { drawFountain(dst, q, 1.1, t+float64(k)) })
	}
	// les poubelles, entre les tables
	for _, row := range []float64{-3000, -2550, -1450, -950} {
		for _, dx := range []float64{875, 1525} {
			q := V{X: x0 + dx, Y: row + 40}
			add(q, 100, func() { drawZooBin(dst, q) })
		}
	}
	// des réverbères le long du passage
	for _, dx := range []float64{420, 1980} {
		for _, y := range []float64{sim.ZooPassY - 30, sim.ZooPassY + sim.ZooPathW + 60} {
			q := V{X: x0 + dx, Y: y}
			add(q, 200, func() { drawZooLamp(dst, q) })
		}
	}
	return ds
}

// zooCourtGround : ce qui est posé à plat (les parterres de fleurs).
func zooCourtGround(dst *ebiten.Image, side int) {
	x0 := sim.ZooCourtX(side)
	beds := []V{
		{X: x0 + 225, Y: -2580}, {X: x0 + 2185, Y: -2580}, // dans les marges
		// de chaque côté du passage, entre les colonnes de tables
		{X: x0 + 875, Y: sim.ZooPassY - 110}, {X: x0 + 1525, Y: sim.ZooPassY - 110},
		{X: x0 + 875, Y: sim.ZooPassY + sim.ZooPathW + 110}, {X: x0 + 1525, Y: sim.ZooPassY + sim.ZooPathW + 110},
	}
	for i, q := range beds {
		drawFlowerBed(dst, q, i+side)
	}
}

// drawZooBin : une poubelle de parc (corbeille verte sur son pied, couvercle bombé).
func drawZooBin(dst *ebiten.Image, q V) {
	x, y := q.X, q.Y
	ellipse(dst, x+6, y+2, 26, 8, rgba(0x000000, 0.18))
	rect(dst, x-4, y-30, 8, 30, rgb(0x4a4f45))
	roundRect(dst, x-22, y-86, 44, 60, 8, rgb(0x2f7a4a))
	for k := 0; k < 4; k++ {
		rect(dst, x-16+float64(k)*10, y-80, 4, 48, rgba(0x1d5a34, 0.8))
	}
	rect(dst, x-22, y-86, 12, 60, rgba(0xffffff, 0.12))
	ellipse(dst, x, y-88, 26, 9, rgb(0x3d8f5b))
	ellipse(dst, x, y-90, 10, 4, rgb(0x1f3d2a))
}

// drawZooPlayground : l'aire de jeux (sol souple, toboggan, balançoires, bac à sable, jeu à ressort).
func drawZooPlayground(dst *ebiten.Image, c V, t float64) {
	x0, y0 := c.X-175, c.Y-320
	// le sol souple et sa petite barrière
	roundRect(dst, x0-6, y0-6, 362, 652, 26, rgb(0xd08b5a))
	roundRect(dst, x0, y0, 350, 640, 22, rgb(0xe9a06a))
	for x := x0 + 30.0; x < x0+340; x += 40 {
		circle(dst, x, y0+4, 4, rgb(0xffffff))
		circle(dst, x, y0+636, 4, rgb(0xffffff))
	}
	// le bac à sable
	roundRect(dst, x0+30, y0+480, 150, 120, 14, rgb(0xb8823e))
	roundRect(dst, x0+40, y0+490, 130, 100, 10, rgb(0xf2dc9a))
	ellipse(dst, x0+90, y0+540, 22, 12, rgb(0xe6c97c))
	rect(dst, x0+125, y0+545, 18, 14, rgb(0xe74c3c)) // un seau
	rect(dst, x0+122, y0+541, 24, 5, rgb(0xc0392b))
	// le jeu à ressort (un petit cheval qui se balance)
	h := V{X: x0 + 270, Y: y0 + 590}
	b := 6 * math.Sin(t*3)
	ellipse(dst, h.X, h.Y, 24, 8, rgba(0x000000, 0.2))
	for k := 0.0; k < 4; k++ {
		ellipse(dst, h.X, h.Y-6-k*8, 10, 4, rgb(0x9aa0a6))
	}
	roundRect(dst, h.X-30+b, h.Y-62, 60, 26, 12, rgb(0x4fc3ff))
	circle(dst, h.X+30+b, h.Y-70, 14, rgb(0x4fc3ff))
	circle(dst, h.X+34+b, h.Y-74, 3, rgb(0x2b2b2b))
	rect(dst, h.X-36+b, h.Y-66, 10, 10, rgb(0xffd23f))
	// les balançoires : portique rouge, deux sièges qui se balancent
	sx, sy := x0+55, y0+200
	line(dst, sx, sy, sx+20, sy-120, 7, rgb(0xc0392b))
	line(dst, sx+40, sy, sx+20, sy-120, 7, rgb(0xc0392b))
	line(dst, sx+200, sy, sx+220, sy-120, 7, rgb(0xc0392b))
	line(dst, sx+240, sy, sx+220, sy-120, 7, rgb(0xc0392b))
	rect(dst, sx+16, sy-126, 208, 10, rgb(0xe74c3c))
	for i, cx := range []float64{sx + 80, sx + 160} {
		a := 0.45 * math.Sin(t*2.2+float64(i)*1.7)
		ex, ey := cx+math.Sin(a)*90, sy-116+math.Cos(a)*90
		line(dst, cx-12, sy-116, ex-12, ey, 2, rgb(0x6a6c67))
		line(dst, cx+12, sy-116, ex+12, ey, 2, rgb(0x6a6c67))
		roundRect(dst, ex-18, ey-4, 36, 10, 4, rgb([]uint32{0xffd23f, 0x2fa86b}[i]))
	}
	// le toboggan : une échelle, une plateforme et sa glissière jaune
	tx, ty := x0+40, y0+270
	rect(dst, tx, ty+20, 6, 110, rgb(0x2b6cd6))
	rect(dst, tx+44, ty+20, 6, 110, rgb(0x2b6cd6))
	for k := 0.0; k < 5; k++ {
		rect(dst, tx, ty+34+k*20, 50, 4, rgb(0x2b6cd6))
	}
	rect(dst, tx-10, ty+4, 70, 20, rgb(0x2fa86b))
	polygon(dst, []V{{X: tx - 10, Y: ty + 4}, {X: tx + 25, Y: ty - 30}, {X: tx + 60, Y: ty + 4}}, rgb(0xe74c3c))
	polygon(dst, []V{{X: tx + 28, Y: ty + 22}, {X: tx + 54, Y: ty + 22}, {X: tx + 250, Y: ty + 150}, {X: tx + 220, Y: ty + 160}}, rgb(0xffd23f))
	line(dst, tx+54, ty+22, tx+250, ty+150, 3, rgb(0xe0a800))
	ellipse(dst, tx+238, ty+168, 26, 8, rgba(0x000000, 0.12))
}
