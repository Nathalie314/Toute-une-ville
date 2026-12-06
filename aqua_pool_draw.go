package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Les bassins du centre aquatique, d'après ses images : des formes variées (rectangle, arche,
// « 8 », octogone, lagon), une margelle de dalles claires, des échelles chromées, et au fond
// le réseau de reflets blancs qui ondule (les caustiques).

const (
	aqPrimRR   = iota // un rectangle aux coins arrondis
	aqPrimDisc        // un disque
	aqPrimPoly        // un polygone régulier (rad : le rayon du cercle inscrit)
	aqPrimFree        // un contour libre (gen : ses points, agrandi de g)
)

type aqPrim struct {
	kind int
	r    sim.Rect
	c    V
	rad  float64
	n    int
	gen  func(g float64) []V
}

// aqShape : une forme de bassin, réunion de formes simples.
type aqShape []aqPrim

func aqRR(r sim.Rect, rad float64) aqPrim { return aqPrim{kind: aqPrimRR, r: r, rad: rad} }
func aqDisc(c V, rad float64) aqPrim      { return aqPrim{kind: aqPrimDisc, c: c, rad: rad} }
func aqPoly(c V, rad float64, n int) aqPrim {
	return aqPrim{kind: aqPrimPoly, c: c, rad: rad, n: n}
}

// draw : la forme, agrandie de g (négatif : rétrécie).
func (s aqShape) draw(dst *ebiten.Image, g float64, col uint32, a float64) {
	c := rgba(col, a)
	for _, p := range s {
		switch p.kind {
		case aqPrimRR:
			roundRect(dst, p.r.X-g, p.r.Y-g, p.r.W+2*g, p.r.H+2*g, math.Max(2, p.rad+g), c)
		case aqPrimDisc:
			circle(dst, p.c.X, p.c.Y, p.rad+g, c)
		case aqPrimPoly:
			polygon(dst, aqPolyPts(p.c, p.rad+g, p.n), c)
		case aqPrimFree:
			aqFill(dst, p.gen(g), c)
		}
	}
}

func aqPolyPts(c V, inr float64, n int) []V {
	R := inr / math.Cos(math.Pi/float64(n))
	pts := make([]V, n)
	for i := range pts {
		a := math.Pi/float64(n) + float64(i)*2*math.Pi/float64(n)
		pts[i] = V{X: c.X + R*math.Cos(a), Y: c.Y + R*math.Sin(a)}
	}
	return pts
}

// inside : le point est dans la forme, à au moins m du bord.
func (s aqShape) inside(v V, m float64) bool {
	for _, p := range s {
		switch p.kind {
		case aqPrimRR:
			r := p.r
			if v.X < r.X+m || v.X > r.X+r.W-m || v.Y < r.Y+m || v.Y > r.Y+r.H-m {
				continue
			}
			rad := p.rad
			cx := math.Max(r.X+rad, math.Min(r.X+r.W-rad, v.X))
			cy := math.Max(r.Y+rad, math.Min(r.Y+r.H-rad, v.Y))
			if math.Hypot(v.X-cx, v.Y-cy) <= rad-m || rad <= m {
				return true
			}
		case aqPrimDisc, aqPrimPoly:
			if v.Dist(p.c) <= p.rad-m {
				return true
			}
		case aqPrimFree:
			if aqInPoly(v, p.gen(-m)) {
				return true
			}
		}
	}
	return false
}

// aqFill : un polygone quelconque (pas forcément convexe), en éventail depuis son centre :
// juste pour des contours en étoile autour de lui (le lagon).
func aqFill(dst *ebiten.Image, pts []V, c color.Color) {
	var m V
	for _, q := range pts {
		m = m.Add(q)
	}
	m = m.Mul(1 / float64(len(pts)))
	for i := range pts {
		q := pts[(i+1)%len(pts)]
		polygon(dst, []V{m, pts[i], q}, c)
	}
}

func aqInPoly(v V, pts []V) bool {
	in := false
	for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
		a, b := pts[i], pts[j]
		if (a.Y > v.Y) != (b.Y > v.Y) && v.X < (b.X-a.X)*(v.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

func (s aqShape) bounds() sim.Rect {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range s {
		var r sim.Rect
		switch p.kind {
		case aqPrimRR:
			r = p.r
		case aqPrimFree:
			pts := p.gen(0)
			r = sim.Rect{X: pts[0].X, Y: pts[0].Y}
			for _, q := range pts {
				x0, y0 := math.Min(r.X, q.X), math.Min(r.Y, q.Y)
				x1, y1 := math.Max(r.X+r.W, q.X), math.Max(r.Y+r.H, q.Y)
				r = sim.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
			}
		default:
			R := p.rad
			if p.kind == aqPrimPoly {
				R /= math.Cos(math.Pi / float64(p.n))
			}
			r = sim.Rect{X: p.c.X - R, Y: p.c.Y - R, W: 2 * R, H: 2 * R}
		}
		x0, y0 = math.Min(x0, r.X), math.Min(y0, r.Y)
		x1, y1 = math.Max(x1, r.X+r.W), math.Max(y1, r.Y+r.H)
	}
	return sim.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// aqPoolShape : un bassin : la margelle (dalles claires et leurs joints), le bord plus foncé,
// l'eau, ses reflets.
func aqPoolShape(dst *ebiten.Image, s aqShape, water uint32, seed int) {
	s.draw(dst, 34, 0xc9d3d6, 1)
	s.draw(dst, 30, aqCoping, 1)
	aqCopingJoints(dst, s)
	s.draw(dst, 0, shadeHex(water, 0.8), 1)
	s.draw(dst, -8, water, 1)
	aqCaustics(dst, s, seed)
}

// aqCopingJoints : les joints des dalles de la margelle (sur les côtés droits et les arrondis).
func aqCopingJoints(dst *ebiten.Image, s aqShape) {
	jc := rgba(0xc4ced2, 0.9)
	const step = 70.0
	edge := func(a, n V) { // un joint en a, perpendiculaire au bord (n : vers l'extérieur)
		b := a.Add(n.Mul(30))
		line(dst, a.X, a.Y, b.X, b.Y, 3, jc) // (ceux qui tombent dans l'eau sont recouverts par elle)
	}
	for _, p := range s {
		switch p.kind {
		case aqPrimRR:
			r := p.r
			for x := r.X + p.rad + step/2; x < r.X+r.W-p.rad; x += step {
				edge(V{X: x, Y: r.Y}, V{Y: -1})
				edge(V{X: x, Y: r.Y + r.H}, V{Y: 1})
			}
			for y := r.Y + p.rad + step/2; y < r.Y+r.H-p.rad; y += step {
				edge(V{X: r.X, Y: y}, V{X: -1})
				edge(V{X: r.X + r.W, Y: y}, V{X: 1})
			}
		case aqPrimFree: // le long du contour, un joint tous les step
			pts := p.gen(0)
			acc := 0.0
			for i := range pts {
				a, b := pts[i], pts[(i+1)%len(pts)]
				d := b.Sub(a)
				l := d.Len()
				if l == 0 {
					continue
				}
				u := d.Mul(1 / l)
				n := V{X: u.Y, Y: -u.X}
				for t := step - acc; t < l; t += step {
					q := a.Add(u.Mul(t))
					if aqInPoly(q.Add(n.Mul(10)), pts) {
						edge(q, n.Mul(-1))
					} else {
						edge(q, n)
					}
				}
				acc = math.Mod(acc+l, step)
			}
		case aqPrimDisc, aqPrimPoly:
			n := int(2 * math.Pi * p.rad / step)
			for i := 0; i < n; i++ {
				a := float64(i) * 2 * math.Pi / float64(n)
				d := V{X: math.Cos(a), Y: math.Sin(a)}
				edge(p.c.Add(d.Mul(p.rad)), d)
			}
		}
	}
}

// aqCaustics : le réseau de reflets au fond de l'eau, qui ondule lentement.
func aqCaustics(dst *ebiten.Image, s aqShape, seed int) {
	b := s.bounds()
	const step = 115.0
	nx, ny := int(b.W/step)+2, int(b.H/step)+2
	pt := func(i, j int) V {
		jx := (hash2(seed, i*131+j, 11) - 0.5) * 70
		jy := (hash2(seed, i*131+j, 12) - 0.5) * 70
		ph := hash2(seed, i*131+j, 13) * 6.28
		return V{
			X: b.X + float64(i)*step + jx + 12*math.Sin(gameT*0.7+ph),
			Y: b.Y + float64(j)*step + jy + 12*math.Cos(gameT*0.6+ph),
		}
	}
	c := rgba(0xffffff, 0.32)
	seg := func(a, q V) {
		if !s.inside(a, 16) || !s.inside(q, 16) {
			return
		}
		m := a.Add(q).Mul(0.5)
		d := q.Sub(a)
		n := V{X: -d.Y, Y: d.X}.Norm().Mul(14 * math.Sin(gameT*0.9+a.X*0.01))
		m = m.Add(n)
		line(dst, a.X, a.Y, m.X, m.Y, 4, c)
		line(dst, m.X, m.Y, q.X, q.Y, 4, c)
	}
	for i := 0; i < nx; i++ {
		for j := 0; j < ny; j++ {
			a := pt(i, j)
			seg(a, pt(i+1, j))
			seg(a, pt(i, j+1))
		}
	}
}

// aqLadder : une échelle chromée, posée sur le bord (at : le haut de l'échelle, dir : vers l'eau).
func aqLadder(dst *ebiten.Image, at, dir V) {
	n := V{X: -dir.Y, Y: dir.X}
	for _, k := range []float64{-26, 26} {
		a := at.Add(n.Mul(k)).Sub(dir.Mul(30))
		b := at.Add(n.Mul(k)).Add(dir.Mul(70))
		line(dst, a.X+4, a.Y+6, b.X+4, b.Y+6, 9, rgba(0x000000, 0.15))
		line(dst, a.X, a.Y, b.X, b.Y, 9, rgb(0xdfe6e9))
		line(dst, a.X, a.Y, b.X, b.Y, 3, rgb(0xffffff))
		circle(dst, a.X, a.Y, 8, rgb(0xb2bec3))
	}
	for k := 0; k < 3; k++ {
		c := at.Add(dir.Mul(15 + float64(k)*25))
		p, q := c.Add(n.Mul(-26)), c.Add(n.Mul(26))
		line(dst, p.X, p.Y, q.X, q.Y, 5, rgb(0xb2bec3))
	}
}

// les formes de chaque bassin

func aqShapeRect(r sim.Rect, rad float64) aqShape { return aqShape{aqRR(r, rad)} }

// aqShapeArch : un rectangle dont le haut est une arche (le bassin du plongeoir).
func aqShapeArch(r sim.Rect) aqShape {
	h := r.W / 2
	return aqShape{aqDisc(V{X: r.C().X, Y: r.Y + h}, h), aqRR(sim.Rect{X: r.X, Y: r.Y + h, W: r.W, H: r.H - h}, 30)}
}

// aqShapeEight : le « 8 » couché du petit bassin (deux ronds qui se touchent).
func aqShapeEight() aqShape {
	c1, c2, r := sim.AqPetitCircles()
	return aqShape{aqDisc(c1, r), aqDisc(c2, r)}
}

// aqShapeLagoon : un lagon aux bords qui ondulent doucement, dans le rectangle r (le bassin
// extérieur) : deux bouts ronds, et entre eux des bords qui se creusent et se gonflent.
func aqShapeLagoon(r sim.Rect) aqShape {
	H := r.H / 2
	cy := r.C().Y
	x0, x1 := r.X+H, r.X+r.W-H
	half := func(x float64, ph float64) float64 { // la demi-largeur à l'abscisse x (haut ou bas)
		f := (x - x0) / math.Max(1, x1-x0)
		w := math.Sin(math.Pi * f) // (rien aux bouts : ils restent ronds)
		return H * (0.95 - 0.2*w*(0.5+0.5*math.Sin(2*math.Pi*(x-r.X)/820+ph)))
	}
	gen := func(g float64) []V {
		var pts []V
		end := H*0.95 + g
		for k := 0; k <= 16; k++ { // le bout gauche
			a := math.Pi/2 + float64(k)*math.Pi/16
			pts = append(pts, V{X: x0 + end*math.Cos(a), Y: cy + end*math.Sin(a)})
		}
		n := int((x1-x0)/40) + 1
		for k := 1; k < n; k++ { // le haut
			x := x0 + (x1-x0)*float64(k)/float64(n)
			pts = append(pts, V{X: x, Y: cy - half(x, 1) - g})
		}
		for k := 0; k <= 16; k++ { // le bout droit
			a := -math.Pi/2 + float64(k)*math.Pi/16
			pts = append(pts, V{X: x1 + end*math.Cos(a), Y: cy + end*math.Sin(a)})
		}
		for k := n - 1; k >= 1; k-- { // le bas
			x := x0 + (x1-x0)*float64(k)/float64(n)
			pts = append(pts, V{X: x, Y: cy + half(x, 3.5) + g})
		}
		return pts
	}
	return aqShape{{kind: aqPrimFree, gen: gen}}
}

// ---------------------------------------------------------------- le dehors

// aqPalm : un palmier vu de dessus (son ombre, ses palmes).
func aqPalm(dst *ebiten.Image, c V, i int) {
	ellipse(dst, c.X+50, c.Y+40, 150, 70, rgba(0x000000, 0.12))
	rot := hash2(i, 3, 9) * math.Pi
	for k := 0; k < 7; k++ {
		a := rot + float64(k)*2*math.Pi/7
		d := V{X: math.Cos(a), Y: math.Sin(a)}
		n := V{X: -d.Y, Y: d.X}
		tip := c.Add(d.Mul(150))
		mid := c.Add(d.Mul(80))
		polygon(dst, []V{c, mid.Add(n.Mul(34)), tip, mid.Add(n.Mul(-34))}, rgb([]uint32{0x2e8b57, 0x3cab68}[k%2]))
		line(dst, c.X, c.Y, tip.X, tip.Y, 4, rgba(0x1e5e3a, 0.6))
	}
	circle(dst, c.X, c.Y, 22, rgb(0x8b6b3e))
}

// aqFloaty : une bouée (ou un ballon) qui dérive doucement sur l'eau.
func aqFloaty(dst *ebiten.Image, c V, i int) {
	t := gameT*0.25 + float64(i)*1.7
	p := c.Add(V{X: 60 * math.Sin(t), Y: 30 * math.Cos(t*1.3)})
	if i%3 == 2 { // un ballon de plage
		circle(dst, p.X+6, p.Y+8, 30, rgba(0x000000, 0.12))
		cols := []uint32{0xe74c3c, 0xffffff, 0x3498db, 0xffffff, 0xf1c40f, 0xffffff}
		for k := 0; k < 6; k++ {
			a0 := float64(k)*math.Pi/3 + t
			polygon(dst, []V{p, {X: p.X + 30*math.Cos(a0), Y: p.Y + 30*math.Sin(a0)}, {X: p.X + 30*math.Cos(a0+math.Pi/3), Y: p.Y + 30*math.Sin(a0+math.Pi/3)}}, rgb(cols[k]))
		}
		return
	}
	if i%2 == 1 { // un matelas gonflable orange (sa photo), qui tourne lentement
		a := 0.6*math.Sin(t*0.4) + float64(i)
		u := V{X: math.Cos(a), Y: math.Sin(a)} // sa longueur
		n := V{X: -u.Y, Y: u.X}
		corner := func(l, w float64) V { return p.Add(u.Mul(l)).Add(n.Mul(w)) }
		sh := V{X: 8, Y: 10}
		polygon(dst, []V{corner(-95, -36).Add(sh), corner(95, -36).Add(sh), corner(95, 36).Add(sh), corner(-95, 36).Add(sh)}, rgba(0x000000, 0.12))
		polygon(dst, []V{corner(-95, -36), corner(95, -36), corner(95, 36), corner(-95, 36)}, rgb(0xe8590c))
		polygon(dst, []V{corner(-90, -31), corner(90, -31), corner(90, 31), corner(-90, 31)}, rgb(0xff7a1a))
		for _, w := range []float64{-16, 0, 16} { // les boudins, dans la longueur
			a, b := corner(-88, w), corner(52, w)
			line(dst, a.X, a.Y, b.X, b.Y, 3, rgb(0xd9480f))
		}
		a1, b1 := corner(58, -31), corner(58, 31) // l'oreiller, au bout
		line(dst, a1.X, a1.Y, b1.X, b1.Y, 4, rgb(0xd9480f))
		for _, w := range []float64{-20, 20} { // (des reflets)
			a, b := corner(-70, w+5), corner(30, w+5)
			line(dst, a.X, a.Y, b.X, b.Y, 4, rgba(0xffffff, 0.35))
		}
		return
	}
	col := uint32(0xff6b81)
	ring(dst, p.X+6, p.Y+8, 40, 22, rgba(0x000000, 0.10))
	ring(dst, p.X, p.Y, 40, 24, rgb(col))
	for k := 0; k < 4; k++ { // les bandes blanches
		a := float64(k)*math.Pi/2 + t*0.5
		q := p.Add(V{X: 40 * math.Cos(a), Y: 40 * math.Sin(a)})
		circle(dst, q.X, q.Y, 12, rgb(0xffffff))
	}
}
