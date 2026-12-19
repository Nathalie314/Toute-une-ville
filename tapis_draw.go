package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// drawTapis : le tapis roulant des ateliers (teinturerie, parfumerie) : une boucle grise à rayures qui défilent,
// et ce qui roule dessus.
func (g *game) drawTapis(dst *ebiten.Image, p *sim.Place, col uint32) {
	t := p.Tap
	if t == nil {
		return
	}
	y0, y1 := sim.TapisY, sim.TapisY2
	r := (y1 - y0) / 2
	// le bâti, puis la bande (deux brins séparés par une arête)
	roundRect(dst, t.X0-r-18, y0-18, t.X1-t.X0+2*r+36, y1-y0+36, r+18, rgb(col))
	roundRect(dst, t.X0-r-13, y0-13, t.X1-t.X0+2*r+26, y1-y0+26, r+13, rgb(0x55555c))
	rect(dst, t.X0, y0+r-4, t.X1-t.X0, 8, rgb(col))
	circle(dst, t.X0, y0+r, 6, rgb(col))
	circle(dst, t.X1, y0+r, 6, rgb(col))
	// les rayures défilent (vers la droite en haut, vers la gauche en bas)
	off := math.Mod(g.t*p.TapisSpeed(), 30)
	for x := t.X0 + off; x < t.X1; x += 30 {
		line(dst, x, y0-11, x, y0+11, 2, rgba(0x76767e, 0.9))
	}
	for x := t.X1 - off; x > t.X0; x -= 30 {
		line(dst, x, y1-11, x, y1+11, 2, rgba(0x76767e, 0.9))
	}
	for _, o := range t.Items {
		q := t.Pos(o.S)
		drawItem(dst, o.It, q.X, q.Y, 12)
	}
}
