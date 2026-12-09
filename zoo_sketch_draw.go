package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Les animaux dessinés « au trait », d'après les images de la conceptrice (zèbre, girafe,
// rhinocéros) : des pièces simples (ellipses inclinées, membres effilés, triangles), toutes
// cernées d'un contour sombre. On dessine d'abord le contour de toutes les pièces d'un groupe,
// puis leur couleur : les pièces se fondent sans trait entre elles.

// sketch : un animal vu de profil, tête à droite ; (x, y) : le sol entre ses pattes, f : 1 vers la
// droite, −1 vers la gauche, s : l'échelle. Les coordonnées locales montent vers le haut en négatif.
type sketch struct {
	dst     *ebiten.Image
	x, y    float64
	f, s    float64
	ink     color.Color // le contour
	o       float64     // son épaisseur (unités locales)
	rot     float64     // une rotation (radians, nez vers le haut si < 0) : le saut des dauphins
	pending []skPart
}

type skPart struct {
	pts func(grow float64) []V // le contour local, agrandi de grow
	c   color.Color
}

// P : un point local, à l'écran.
func (k *sketch) P(v V) V {
	if k.rot != 0 {
		c, sn := math.Cos(k.rot), math.Sin(k.rot)
		v = V{X: v.X*c - v.Y*sn, Y: v.X*sn + v.Y*c}
	}
	return V{X: k.x + k.f*v.X*k.s, Y: k.y + v.Y*k.s}
}

func (k *sketch) poly(local []V, c color.Color) {
	pts := make([]V, len(local))
	for i, v := range local {
		pts[i] = k.P(v)
	}
	polygon(k.dst, pts, c)
}

// skEll : ellipse locale de centre c, demi-axes rx, ry, inclinée de a (radians).
func skEll(c V, rx, ry, a, grow float64) []V {
	const n = 28
	pts := make([]V, n)
	ca, sa := math.Cos(a), math.Sin(a)
	for i := 0; i < n; i++ {
		t := float64(i) / n * 2 * math.Pi
		ex, ey := (rx+grow)*math.Cos(t), (ry+grow)*math.Sin(t)
		pts[i] = V{X: c.X + ex*ca - ey*sa, Y: c.Y + ex*sa + ey*ca}
	}
	return pts
}

// skCap : un membre effilé de a (rayon ra) à b (rayon rb) : l'enveloppe des deux cercles.
func skCap(a, b V, ra, rb, grow float64) []V {
	ra, rb = ra+grow, rb+grow
	d := b.Sub(a)
	l := math.Hypot(d.X, d.Y)
	if l <= math.Abs(ra-rb)+1e-6 {
		if ra >= rb {
			return skEll(a, ra, ra, 0, 0)
		}
		return skEll(b, rb, rb, 0, 0)
	}
	phi := math.Atan2(d.Y, d.X)
	al := math.Acos((ra - rb) / l)
	var pts []V
	const n = 10
	for i := 0; i <= n; i++ { // le bout b (devant)
		t := phi - al + 2*al*float64(i)/n
		pts = append(pts, V{X: b.X + rb*math.Cos(t), Y: b.Y + rb*math.Sin(t)})
	}
	for i := 0; i <= n; i++ { // le bout a (derrière)
		t := phi + al + (2*math.Pi-2*al)*float64(i)/n
		pts = append(pts, V{X: a.X + ra*math.Cos(t), Y: a.Y + ra*math.Sin(t)})
	}
	return pts
}

// skPoly : un polygone convexe, agrandi depuis son centre.
func skPoly(pts []V, grow float64) []V {
	if grow == 0 {
		return pts
	}
	c := V{}
	for _, p := range pts {
		c = c.Add(p)
	}
	c = c.Mul(1 / float64(len(pts)))
	out := make([]V, len(pts))
	for i, p := range pts {
		d := p.Sub(c)
		l := math.Hypot(d.X, d.Y)
		if l < 1e-6 {
			out[i] = p
			continue
		}
		out[i] = p.Add(d.Mul(grow / l))
	}
	return out
}

func (k *sketch) ell(c V, rx, ry, a float64, col color.Color) {
	k.pending = append(k.pending, skPart{func(g float64) []V { return skEll(c, rx, ry, a, g) }, col})
}
func (k *sketch) capsule(a, b V, ra, rb float64, col color.Color) {
	k.pending = append(k.pending, skPart{func(g float64) []V { return skCap(a, b, ra, rb, g) }, col})
}
func (k *sketch) tri(pts []V, col color.Color) {
	k.pending = append(k.pending, skPart{func(g float64) []V { return skPoly(pts, g) }, col})
}

// group : dessine les pièces en attente (contour, puis couleur).
func (k *sketch) group() {
	for _, p := range k.pending {
		k.poly(p.pts(k.o), k.ink)
	}
	for _, p := range k.pending {
		k.poly(p.pts(0), p.c)
	}
	k.pending = k.pending[:0]
}

// flat : une pièce sans contour (détail : rayure, tache, œil…).
func (k *sketch) flatEll(c V, rx, ry, a float64, col color.Color) {
	k.poly(skEll(c, rx, ry, a, 0), col)
}
func (k *sketch) flatCap(a, b V, ra, rb float64, col color.Color) {
	k.poly(skCap(a, b, ra, rb, 0), col)
}

// skLeg : une patte (hanche, genou, sabot) ; sw : le balancement au sol.
type skLeg struct {
	hip, knee, foot V
	r0, r1, r2      float64
}

func (l skLeg) swing(sw float64) skLeg {
	l.knee.X += sw * 0.45
	l.foot.X += sw
	return l
}

func (k *sketch) leg(l skLeg, col color.Color) {
	k.capsule(l.hip, l.knee, l.r0, l.r1, col)
	k.capsule(l.knee, l.foot, l.r1, l.r2, col)
}

// hoof : le sabot, sous la patte.
func (k *sketch) hoof(l skLeg, w, h float64, col color.Color) {
	f := l.foot
	k.tri([]V{{X: f.X - w*0.5, Y: f.Y - h}, {X: f.X + w*0.45, Y: f.Y - h}, {X: f.X + w*0.7, Y: f.Y + 4}, {X: f.X - w*0.55, Y: f.Y + 4}}, col)
}

// across : des traits en travers d'un membre (rayures du zèbre), de t0 à t1.
func (k *sketch) across(a, b V, ra, rb, t0, t1, step, w float64, col color.Color) {
	d := b.Sub(a)
	l := math.Hypot(d.X, d.Y)
	if l < 1e-6 {
		return
	}
	n := V{X: -d.Y / l, Y: d.X / l}
	for t := t0; t <= t1+1e-9; t += step {
		c := a.Add(d.Mul(t))
		r := (ra + (rb-ra)*t) * 0.92
		k.flatCap(c.Add(n.Mul(r)), c.Sub(n.Mul(r)), w*0.5, w*0.42, col)
	}
}

// skSpan : le haut et le bas d'une union d'ellipses droites à l'abscisse x (ok : x est dedans).
type skBlob struct {
	c      V
	rx, ry float64
}

func skSpan(bs []skBlob, x float64) (top, bot float64, ok bool) {
	top, bot = math.Inf(1), math.Inf(-1)
	for _, b := range bs {
		u := (x - b.c.X) / b.rx
		if u <= -1 || u >= 1 {
			continue
		}
		h := b.ry * math.Sqrt(1-u*u)
		top, bot, ok = math.Min(top, b.c.Y-h), math.Max(bot, b.c.Y+h), true
	}
	return
}

// skInside : le point est dans l'union d'ellipses, à au moins m du bord.
func skInside(bs []skBlob, p V, m float64) bool {
	for _, b := range bs {
		u, v := (p.X-b.c.X)/(b.rx-m), (p.Y-b.c.Y)/(b.ry-m)
		if b.rx > m && b.ry > m && u*u+v*v < 1 {
			return true
		}
	}
	return false
}

func lerpV(a, b V, t float64) V { return a.Add(b.Sub(a).Mul(t)) }

// ---------------------------------------------------------------- le zèbre

func drawZebra(dst *ebiten.Image, x, y, f, s, walk float64) {
	ink := rgb(0x1c1c1c)
	white, far := rgb(0xf8f8f3), rgb(0xdedbd2)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.3}
	ellipse(dst, x, y+2, 36*s, 6*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*9) * 7
	legs := []skLeg{
		{V{X: -20, Y: -42}, V{X: -25, Y: -19}, V{X: -22, Y: -4}, 6.5, 3.4, 2.8}, // arrière, au fond
		{V{X: 22, Y: -40}, V{X: 23, Y: -18}, V{X: 23, Y: -4}, 6, 3.3, 2.8},      // avant, au fond
		{V{X: -16, Y: -42}, V{X: -21, Y: -19}, V{X: -18, Y: -4}, 7, 3.6, 3},     // arrière
		{V{X: 18, Y: -40}, V{X: 18, Y: -18}, V{X: 18, Y: -4}, 6.5, 3.5, 3},      // avant
	}
	for i := range legs {
		ph := []float64{1, -1, -1, 1}[i]
		legs[i] = legs[i].swing(sw * ph)
	}
	stripeLeg := func(l skLeg) {
		k.across(l.hip, l.knee, l.r0, l.r1, 0.45, 0.95, 0.17, 1.9, ink)
		k.across(l.knee, l.foot, l.r1, l.r2, 0.08, 0.75, 0.16, 1.7, ink)
	}
	for _, l := range legs[:2] { // les pattes du fond
		k.leg(l, far)
		k.hoof(l, 5.5, 2.5, ink)
		k.group()
		stripeLeg(l)
	}
	// la queue, derrière le corps
	k.capsule(V{X: -31, Y: -52}, V{X: -37, Y: -30}, 1.6, 1.1, white)
	k.ell(V{X: -37.5, Y: -26}, 2.6, 5.5, 0.15, ink)
	k.group()
	// le corps, les pattes de devant, le cou, la tête
	body := []skBlob{{V{X: 0, Y: -46}, 27, 14}, {V{X: -19, Y: -48}, 14, 14.5}, {V{X: 18, Y: -45}, 13, 14}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, white)
	}
	for _, l := range legs[2:] {
		k.leg(l, white)
	}
	neckA, neckB := V{X: 22, Y: -52}, V{X: 33, Y: -75}
	headA, headB := V{X: 32, Y: -78}, V{X: 50, Y: -61}
	k.capsule(neckA, neckB, 10, 6.8, white)
	k.capsule(headA, headB, 6.4, 4.4, white)
	k.tri([]V{{X: 29, Y: -81}, {X: 27, Y: -93}, {X: 34, Y: -83}}, white) // l'oreille
	for _, l := range legs[2:] {
		k.hoof(l, 5.8, 2.5, ink)
	}
	k.group()
	// les rayures : sur le corps (de plus en plus couchées vers la croupe), le cou, la tête, les pattes
	for dx := -27.0; dx <= 27; dx += 5.6 {
		top, bot, ok := skSpan(body, dx)
		if !ok {
			continue
		}
		lean := 3.0
		if dx < -14 {
			lean = 7
		}
		k.flatCap(V{X: dx + lean*0.3, Y: top + 1.2}, V{X: dx - lean*0.4, Y: bot - 3 - math.Abs(dx)*0.05}, 2.1, 1, ink)
	}
	k.across(neckA, neckB, 10, 6.8, 0.05, 0.95, 0.17, 2.6, ink)
	k.across(headA, headB, 6.4, 4.4, 0.1, 0.6, 0.12, 1.3, ink)
	for _, l := range legs[2:] {
		stripeLeg(l)
	}
	// la crinière (courte, droite, rayée), le museau noir, l'œil, le creux de l'oreille
	ma, mb := V{X: 17, Y: -57}, V{X: 29, Y: -84}
	k.flatCap(ma, mb, 3.6, 3, ink)
	for t := 0.1; t < 0.95; t += 0.16 {
		c := lerpV(ma, mb, t)
		k.flatCap(c.Add(V{X: 1.8, Y: 0.6}), c.Add(V{X: -1.6, Y: -0.4}), 0.9, 0.6, white)
	}
	k.flatCap(V{X: 48, Y: -63}, V{X: 50.5, Y: -61}, 3.6, 3.4, ink)
	k.flatEll(V{X: 38, Y: -73}, 1.4, 1.2, 0, ink)
	k.flatEll(V{X: 30, Y: -86}, 0.9, 2.6, -0.2, rgb(0xb0aca4))
}

// ---------------------------------------------------------------- la girafe

func drawGiraffe(dst *ebiten.Image, x, y, f, s, walk float64, id int) {
	ink := rgb(0x2a1a10)
	cream, far := rgb(0xfbeccc), rgb(0xe9d6b0)
	spot, spotFar := rgb(0xf0962e), rgb(0xd9862a)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.3}
	ellipse(dst, x, y+2, 34*s, 6*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*7) * 9
	legs := []skLeg{
		{V{X: -14, Y: -64}, V{X: -20, Y: -32}, V{X: -16, Y: -4}, 5.5, 2.9, 2.4},
		{V{X: 20, Y: -66}, V{X: 22, Y: -31}, V{X: 23, Y: -4}, 5.2, 2.9, 2.4},
		{V{X: -10, Y: -64}, V{X: -15, Y: -32}, V{X: -11, Y: -4}, 6, 3, 2.5},
		{V{X: 15, Y: -66}, V{X: 16, Y: -31}, V{X: 16, Y: -4}, 5.6, 3, 2.5},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	legSpots := func(l skLeg, c color.Color) {
		for t := 0.3; t < 0.95; t += 0.22 {
			p := lerpV(l.hip, l.knee, t)
			k.flatEll(p, 2.2-t, 1.8-t*0.8, 0.4, c)
		}
		k.flatEll(lerpV(l.knee, l.foot, 0.2), 1.1, 1, 0, c)
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		k.hoof(l, 5.5, 3.5, rgb(0x8a3a22))
		k.group()
		legSpots(l, spotFar)
	}
	// la queue (longue, mèche noire)
	k.capsule(V{X: -24, Y: -74}, V{X: -31, Y: -42}, 1.4, 1, cream)
	k.ell(V{X: -32, Y: -38}, 1.8, 4.5, 0.2, ink)
	k.group()
	body := []skBlob{{V{X: 1, Y: -73}, 24, 12.5}, {V{X: 14, Y: -80}, 14, 16}, {V{X: -14, Y: -68}, 12, 11.5}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, cream)
	}
	for _, l := range legs[2:] {
		k.leg(l, cream)
	}
	neckA, neckB := V{X: 19, Y: -82}, V{X: 44, Y: -146}
	{ // la crinière, une crête sombre le long du cou (derrière lui)
		d := neckB.Sub(neckA)
		l := math.Hypot(d.X, d.Y)
		n := V{X: -d.Y / l, Y: d.X / l}
		k.capsule(lerpV(neckA, neckB, 0.1).Add(n.Mul(-8.3)), neckB.Add(n.Mul(-4.4)), 1.6, 1.3, rgb(0x5a3a22))
	}
	k.capsule(neckA, neckB, 9.5, 4.6, cream)
	headA, headB := V{X: 44, Y: -148}, V{X: 57, Y: -140}
	k.capsule(headA, headB, 5.2, 3.2, cream)
	k.ell(V{X: 39, Y: -151}, 3.6, 1.6, 0.5, cream) // l'oreille
	for _, dx := range []float64{0, 3} {           // les ossicônes
		k.capsule(V{X: 42 + dx, Y: -152}, V{X: 41 + dx, Y: -159}, 1.2, 1, cream)
		k.ell(V{X: 41 + dx, Y: -160}, 1.7, 1.5, 0, rgb(0x5a3a22))
	}
	for _, l := range legs[2:] {
		k.hoof(l, 5.5, 3.5, rgb(0x8a3a22))
	}
	k.group()
	// les taches : sur une grille un peu bousculée (toujours la même pour un animal)
	for gy := -92.0; gy <= -58; gy += 8.5 {
		for gx := -26.0; gx <= 30; gx += 8.5 {
			j := int(gx*7 + gy*13)
			p := V{X: gx + (hash2(j, id, 1)-0.5)*3 + math.Mod(gy, 17)*0.25, Y: gy + (hash2(j, id, 2)-0.5)*3}
			if !skInside(body, p, 3.5) {
				continue
			}
			k.flatEll(p, 3.3+hash2(j, id, 3)*0.8, 2.8+hash2(j, id, 4)*0.6, hash2(j, id, 5)*2, spot)
		}
	}
	d := neckB.Sub(neckA)
	l := math.Hypot(d.X, d.Y)
	n := V{X: -d.Y / l, Y: d.X / l}
	for i, t := 0, 0.08; t < 0.95; i, t = i+1, t+0.12 {
		c := lerpV(neckA, neckB, t)
		r := 9.5 + (4.6-9.5)*t
		for _, side := range []float64{-0.45, 0.45} {
			p := c.Add(n.Mul(r * side)).Add(d.Mul(0.03 * float64(i%2) / l * 10))
			k.flatEll(p, r*0.42, r*0.36, math.Atan2(d.Y, d.X), spot)
		}
	}
	for _, l := range legs[2:] {
		legSpots(l, spot)
	}
	// le museau, l'œil
	k.flatCap(V{X: 53, Y: -142}, V{X: 57.5, Y: -140}, 2.6, 2.4, rgb(0xe8a04a))
	k.flatEll(V{X: 48, Y: -148}, 1.3, 1, 0, ink)
}

// ---------------------------------------------------------------- le rhinocéros

func drawRhino(dst *ebiten.Image, x, y, f, s, walk float64) {
	ink := rgb(0x3a342c)
	skin, far := rgb(0xb9ad97), rgb(0x9f937e)
	fold := rgb(0x857a66)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.4}
	ellipse(dst, x, y+2, 42*s, 8*s, rgba(0x000000, 0.2))
	sw := math.Sin(walk*7) * 5
	legs := []skLeg{
		{V{X: -20, Y: -28}, V{X: -21, Y: -13}, V{X: -19, Y: -4}, 9, 7, 6.5},
		{V{X: 22, Y: -28}, V{X: 22, Y: -13}, V{X: 22, Y: -4}, 8.5, 7, 6.5},
		{V{X: -15, Y: -28}, V{X: -16, Y: -13}, V{X: -14, Y: -4}, 9.5, 7.5, 7},
		{V{X: 16, Y: -28}, V{X: 16, Y: -13}, V{X: 16, Y: -4}, 9, 7.5, 7},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	feet := func(l skLeg, c color.Color) {
		for _, dx := range []float64{-4, 0, 4} {
			k.flatEll(l.foot.Add(V{X: dx + 1, Y: 1.5}), 2, 1.4, 0, c)
		}
		k.flatCap(l.knee.Add(V{X: -l.r1 * 0.7, Y: 0}), l.knee.Add(V{X: l.r1 * 0.5, Y: 1}), 0.6, 0.5, fold)
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		k.group()
		feet(l, rgb(0xcfc4ae))
	}
	k.capsule(V{X: -36, Y: -40}, V{X: -40, Y: -22}, 1.6, 1.1, skin) // la queue
	k.ell(V{X: -40.5, Y: -19}, 1.8, 3.5, 0.1, ink)
	k.group()
	body := []skBlob{{V{X: -2, Y: -37}, 30, 18}, {V{X: -21, Y: -37}, 15, 17}, {V{X: 15, Y: -39}, 15, 19}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, skin)
	}
	for _, l := range legs[2:] {
		k.leg(l, skin)
	}
	k.capsule(V{X: 26, Y: -38}, V{X: 44, Y: -21}, 12, 8, skin) // la tête, basse
	k.ell(V{X: 26, Y: -51}, 2.6, 5.5, -0.35, skin)             // les oreilles
	k.ell(V{X: 22, Y: -51}, 2.4, 5, -0.6, far)
	k.tri([]V{{X: 38, Y: -26}, {X: 47, Y: -23}, {X: 55, Y: -47}}, rgb(0xd6c9ae)) // la grande corne
	k.tri([]V{{X: 31, Y: -32}, {X: 37, Y: -30}, {X: 38, Y: -41}}, rgb(0xd6c9ae)) // la petite
	k.group()
	// les plis de la peau, les doigts, l'œil, la bouche
	for _, l := range legs[2:] {
		feet(l, rgb(0xd4c9b4))
	}
	k.flatCap(V{X: 25, Y: -46}, V{X: 23, Y: -26}, 0.8, 0.6, fold) // le cou
	k.flatCap(V{X: 21, Y: -48}, V{X: 19, Y: -30}, 0.7, 0.5, fold)
	k.flatCap(V{X: 4, Y: -50}, V{X: 1, Y: -34}, 0.8, 0.5, fold) // l'épaule
	k.flatCap(V{X: 0, Y: -48}, V{X: -2, Y: -38}, 0.6, 0.4, fold)
	k.flatCap(V{X: -14, Y: -40}, V{X: -19, Y: -24}, 0.8, 0.5, fold) // la cuisse
	k.flatCap(V{X: -2, Y: -22}, V{X: 10, Y: -22}, 0.7, 0.5, fold)   // le ventre
	k.flatEll(V{X: 34, Y: -33}, 1.5, 1.2, 0, ink)
	k.flatCap(V{X: 43, Y: -16.5}, V{X: 47, Y: -18}, 0.6, 0.5, ink)
	k.flatEll(V{X: 26, Y: -50}, 1, 3, -0.35, fold)
}

// ---------------------------------------------------------------- l'éléphant

func drawElephant(dst *ebiten.Image, x, y, f, s, walk, t float64, tusks bool) {
	ink := rgb(0x3a3a3a)
	skin, far, ear := rgb(0xa9a9a6), rgb(0x8f8f8c), rgb(0x9c9c99)
	nail := rgb(0xe6e2d6)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.5}
	ellipse(dst, x, y+2, 44*s, 8*s, rgba(0x000000, 0.2))
	sw := math.Sin(walk*6) * 6
	legs := []skLeg{
		{V{X: -20, Y: -36}, V{X: -21, Y: -18}, V{X: -19, Y: -5}, 10, 8.5, 8.5},
		{V{X: 22, Y: -36}, V{X: 23, Y: -18}, V{X: 23, Y: -5}, 10, 8.5, 8.5},
		{V{X: -14, Y: -36}, V{X: -15, Y: -18}, V{X: -13, Y: -5}, 11, 9, 9},
		{V{X: 16, Y: -36}, V{X: 16, Y: -18}, V{X: 16, Y: -5}, 10.5, 9, 9},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	nails := func(l skLeg) {
		for _, dx := range []float64{-4.5, 0.5, 5.5} {
			k.flatEll(l.foot.Add(V{X: dx, Y: 2.6}), 2.2, 1.6, 0, nail)
		}
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		k.group()
		nails(l)
	}
	k.capsule(V{X: -37, Y: -58}, V{X: -42, Y: -32}, 1.8, 1.2, skin) // la queue
	k.ell(V{X: -42.5, Y: -29}, 1.6, 3.2, 0.1, ink)
	k.group()
	body := []skBlob{{V{X: -4, Y: -52}, 31, 22}, {V{X: -23, Y: -50}, 14, 19}, {V{X: 14, Y: -55}, 17, 24}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, skin)
	}
	for _, l := range legs[2:] {
		k.leg(l, skin)
	}
	// la tête et la trompe (elle se balance un peu)
	sway := math.Sin(t*1.3) * 2.5
	k.ell(V{X: 33, Y: -62}, 13, 14, 0, skin)
	t1, t2, t3, t4 := V{X: 42, Y: -54}, V{X: 47, Y: -38}, V{X: 46 + sway*0.5, Y: -22}, V{X: 50 + sway, Y: -15}
	k.capsule(t1, t2, 7, 5, skin)
	k.capsule(t2, t3, 5, 3.8, skin)
	k.capsule(t3, t4, 3.8, 3, skin)
	k.group()
	// la grande oreille, par-dessus la tête, puis la défense (devant la trompe)
	k.ell(V{X: 25, Y: -60}, 9, 13, 0.12, ear)
	k.group()
	if tusks {
		k.capsule(V{X: 40, Y: -46}, V{X: 57, Y: -48}, 2.4, 1, nail)
		k.group()
	}
	for _, l := range legs[2:] {
		nails(l)
	}
	k.flatEll(V{X: 38, Y: -66}, 1.6, 1.2, 0, ink)
	for _, ty := range []float64{-46, -40, -33, -27} { // les plis de la trompe
		k.flatCap(V{X: 43, Y: ty}, V{X: 49, Y: ty + 0.5}, 0.5, 0.5, far)
	}
	k.flatCap(V{X: 20.5, Y: -66}, V{X: 22, Y: -52}, 0.6, 0.5, far) // le pli de l'oreille
}

// ---------------------------------------------------------------- le loup

func drawWolf(dst *ebiten.Image, x, y, f, s, walk, t float64) {
	ink := rgb(0x2e2a26)
	fur, far, leg := rgb(0x9a8f84), rgb(0x857a70), rgb(0xb5aa9c)
	back, light := rgb(0x6c635b), rgb(0xddd3c5)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.1}
	ellipse(dst, x, y+2, 30*s, 5*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*10) * 6
	legs := []skLeg{
		{V{X: -14, Y: -27}, V{X: -19, Y: -13}, V{X: -15, Y: -3}, 4.5, 2.4, 2.1},
		{V{X: 18, Y: -25}, V{X: 19, Y: -12}, V{X: 20, Y: -3}, 3.8, 2.3, 2.1},
		{V{X: -18, Y: -27}, V{X: -23, Y: -13}, V{X: -19, Y: -3}, 4.8, 2.5, 2.2},
		{V{X: 14, Y: -25}, V{X: 15, Y: -12}, V{X: 15, Y: -3}, 4, 2.4, 2.2},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	paw := func(l skLeg, c color.Color) { k.ell(l.foot.Add(V{X: 1.2, Y: 1.2}), 3.2, 1.8, 0, c) }
	for _, l := range legs[:2] {
		k.leg(l, far)
		paw(l, far)
		k.group()
	}
	// la queue touffue, basse, le bout sombre (elle remue un peu)
	wag := math.Sin(t*2.2) * 1.5
	k.capsule(V{X: -24, Y: -34}, V{X: -32 + wag, Y: -17}, 3, 4.6, fur)
	k.ell(V{X: -33 + wag, Y: -13.5}, 3.6, 3.4, 0.3, back)
	k.group()
	body := []skBlob{{V{X: -2, Y: -31}, 21, 9.5}, {V{X: 12, Y: -31}, 11, 11}, {V{X: -16, Y: -32}, 10, 9.5}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, fur)
	}
	for _, l := range legs[2:] {
		k.leg(l, leg)
		paw(l, leg)
	}
	k.capsule(V{X: 17, Y: -33}, V{X: 25, Y: -43}, 8, 6.2, fur)             // le cou, et sa collerette
	k.tri([]V{{X: 22, Y: -47}, {X: 22.5, Y: -57}, {X: 27, Y: -48.5}}, fur) // les oreilles
	k.tri([]V{{X: 26, Y: -48.5}, {X: 29.5, Y: -57}, {X: 31, Y: -47}}, fur)
	k.ell(V{X: 27, Y: -44}, 7, 6.3, 0, fur) // la tête, le museau
	k.capsule(V{X: 30, Y: -42}, V{X: 37.5, Y: -39}, 4, 2.3, fur)
	k.group()
	// le dos plus sombre, le ventre clair, les touffes de poil, la tête
	k.flatEll(V{X: -3, Y: -37.5}, 19, 3.2, 0, back)
	k.flatEll(V{X: 12, Y: -38.5}, 8, 2.8, 0.1, back)
	k.flatEll(V{X: 0, Y: -24.5}, 15, 2.6, 0, light)
	for _, p := range []V{{X: 18, Y: -26}, {X: 21, Y: -29}, {X: 15, Y: -24}} { // la collerette
		k.flatCap(p, p.Add(V{X: -1.5, Y: 3}), 1, 0.3, light)
	}
	for _, p := range []V{{X: -10, Y: -23}, {X: -4, Y: -22.5}, {X: 3, Y: -22.5}} { // le poil du ventre
		k.flatCap(p, p.Add(V{X: 0.5, Y: 2.2}), 0.9, 0.3, fur)
	}
	k.flatEll(V{X: 33, Y: -38.5}, 4, 1.6, 0.25, light) // le bas du museau
	k.flatEll(V{X: 24, Y: -51}, 0.8, 2.4, -0.1, rgb(0xd8c8b8))
	k.flatEll(V{X: 29.3, Y: -51}, 0.8, 2.4, 0.2, rgb(0xd8c8b8))
	k.flatEll(V{X: 37.8, Y: -40}, 1.4, 1.1, 0, ink) // la truffe
	k.flatEll(V{X: 30.5, Y: -45.5}, 1.5, 1, 0.1, rgb(0xd9c46a))
	k.flatEll(V{X: 30.8, Y: -45.5}, 0.6, 0.8, 0, ink)
}

// ---------------------------------------------------------------- le bison

func drawBison(dst *ebiten.Image, x, y, f, s, walk, t float64) {
	ink := rgb(0x24150c)
	hind, far := rgb(0x6e4428), rgb(0x553420)
	wool, dark := rgb(0x4a2c18), rgb(0x2e1a0e)
	hoof := rgb(0x6a6a6a)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.3}
	ellipse(dst, x, y+2, 40*s, 7*s, rgba(0x000000, 0.2))
	sw := math.Sin(walk*8) * 6
	legs := []skLeg{
		{V{X: -16, Y: -30}, V{X: -20, Y: -15}, V{X: -17, Y: -4}, 6, 3.3, 3},
		{V{X: 21, Y: -30}, V{X: 21, Y: -15}, V{X: 22, Y: -4}, 6, 3.4, 3},
		{V{X: -20, Y: -30}, V{X: -24, Y: -15}, V{X: -21, Y: -4}, 6.5, 3.5, 3.1},
		{V{X: 16, Y: -30}, V{X: 16, Y: -15}, V{X: 17, Y: -4}, 6.5, 3.6, 3.1},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	for i, l := range legs[:2] {
		k.leg(l, far)
		if i == 1 {
			k.ell(l.hip.Add(V{X: 0, Y: 8}), 6.5, 9, 0, dark) // la laine des pattes de devant
		}
		k.hoof(l, 5.5, 2.5, hoof)
		k.group()
	}
	k.capsule(V{X: -31, Y: -46}, V{X: -35, Y: -26}, 1.2, 0.9, hind) // la queue
	k.ell(V{X: -35.5, Y: -23}, 1.8, 3.8, 0.1, dark)
	k.group()
	k.ell(V{X: -19, Y: -39}, 13, 14, 0, hind)
	k.ell(V{X: -4, Y: -40}, 24, 15, 0, hind)
	for _, l := range legs[2:] {
		k.leg(l, hind)
		k.hoof(l, 6, 2.5, hoof)
	}
	k.ell(legs[3].hip.Add(V{X: 0.5, Y: 7}), 7, 10, 0, wool)
	k.ell(V{X: 12, Y: -47}, 18, 22, 0, wool)                            // la grosse bosse laineuse
	k.ell(V{X: 31, Y: -36}, 10, 11.5, 0, dark)                          // la tête, basse
	k.tri([]V{{X: 26, Y: -30}, {X: 36, Y: -29}, {X: 30, Y: -16}}, dark) // la barbe
	k.ell(V{X: 39.5, Y: -31}, 4.5, 4.5, 0, rgb(0x3a2214))
	k.group()
	k.capsule(V{X: 29, Y: -45}, V{X: 33.5, Y: -50}, 1.8, 1.2, rgb(0xe8dcc0)) // la corne
	k.capsule(V{X: 33.5, Y: -50}, V{X: 32, Y: -54}, 1.2, 0.6, rgb(0xe8dcc0))
	k.group()
	// le poil : des mèches plus sombres sur la bosse, la limite de la laine, l'œil, le nez
	for i := 0; i < 9; i++ {
		p := V{X: 2 + float64(i%3)*7 + float64(i/3)*1.5, Y: -60 + float64(i/3)*8}
		k.flatCap(p, p.Add(V{X: -1.5, Y: 4}), 0.9, 0.3, dark)
	}
	for _, dy := range []float64{-50, -42, -34} {
		k.flatCap(V{X: -5, Y: dy}, V{X: -3, Y: dy + 7}, 1.4, 0.4, wool)
	}
	k.flatEll(V{X: 36, Y: -39}, 1.3, 1.1, 0, rgb(0x0e0806))
	k.flatEll(V{X: 43, Y: -31}, 1, 0.8, 0, rgb(0x0e0806))
}

// ---------------------------------------------------------------- le cerf

func drawDeer(dst *ebiten.Image, x, y, f, s, walk float64, antlers, fawn bool) {
	ink := rgb(0x2a1608)
	coat, far, leg := rgb(0xc9783a), rgb(0x9a5a2a), rgb(0x8a5a3a)
	cream, wood := rgb(0xf6e8d2), rgb(0x5a3418)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.2}
	ellipse(dst, x, y+2, 30*s, 5.5*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*9) * 7
	legs := []skLeg{
		{V{X: -12, Y: -46}, V{X: -17, Y: -22}, V{X: -13, Y: -4}, 5, 2.4, 2},
		{V{X: 18, Y: -45}, V{X: 19, Y: -22}, V{X: 20, Y: -4}, 4, 2.3, 2},
		{V{X: -16, Y: -46}, V{X: -21, Y: -22}, V{X: -17, Y: -4}, 6, 2.6, 2.1},
		{V{X: 14, Y: -45}, V{X: 14, Y: -22}, V{X: 15, Y: -4}, 4.5, 2.5, 2.1},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		k.hoof(l, 3.8, 2, ink)
		k.group()
	}
	k.ell(V{X: -26, Y: -55}, 2.4, 4, 0.3, cream) // la queue blanche
	k.group()
	k.ell(V{X: 0, Y: -51}, 21, 10.5, 0, coat)
	k.ell(V{X: 13, Y: -51}, 10.5, 11.5, 0, coat)
	k.ell(V{X: -15, Y: -52}, 11, 11.5, 0, coat)
	for _, l := range legs[2:] { // (le haut de la patte de la couleur du corps, le bas plus foncé)
		k.capsule(l.hip, l.knee, l.r0, l.r1, coat)
		k.capsule(l.knee, l.foot, l.r1, l.r2, leg)
		k.hoof(l, 4, 2, ink)
	}
	k.capsule(legs[2].hip, legs[2].knee.Add(V{X: 1, Y: -6}), 6.5, 3, coat) // la cuisse
	neckA, neckB := V{X: 16, Y: -55}, V{X: 25, Y: -77}
	k.capsule(neckA, neckB, 7, 4.6, coat)
	k.capsule(V{X: 25, Y: -80}, V{X: 35, Y: -73}, 5, 2.6, coat) // la tête
	k.ell(V{X: 20, Y: -83}, 2.3, 5.2, -1.0, coat)               // l'oreille
	k.group()
	if antlers { // les bois du mâle : deux perches et leurs andouillers
		for _, side := range []float64{-1, 1} { // (l'un penché vers l'arrière, l'autre vers l'avant : en lyre)
			b := V{X: 24 + side*1.5, Y: -84}
			p1 := b.Add(V{X: side*5 - 1, Y: -11})
			p2 := b.Add(V{X: side*9 - 1, Y: -22})
			p3 := b.Add(V{X: side*8 - 1, Y: -32})
			k.capsule(b, p1, 1.5, 1.2, wood)
			k.capsule(p1, p2, 1.2, 1, wood)
			k.capsule(p2, p3, 1, 0.7, wood)
			k.capsule(b.Add(V{X: side * 1.5, Y: -4}), b.Add(V{X: side*1.5 + 5, Y: -8}), 1, 0.6, wood)
			k.capsule(p1, p1.Add(V{X: -side * 3, Y: -8}), 1, 0.6, wood)
			k.capsule(p2, p2.Add(V{X: -side * 4, Y: -7}), 0.9, 0.5, wood)
		}
		k.group()
	}
	// la gorge et le poitrail clairs, le creux de l'oreille, l'œil, la truffe
	d := neckB.Sub(neckA)
	l := math.Hypot(d.X, d.Y)
	n := V{X: -d.Y / l, Y: d.X / l} // (vers l'avant du cou)
	k.flatCap(neckA.Add(n.Mul(4.5)).Add(V{X: -1, Y: 3}), neckB.Add(n.Mul(2.4)), 2.4, 1.6, cream)
	k.flatEll(V{X: 21.5, Y: -50}, 2.4, 5, 0.3, cream)
	if fawn { // les taches du faon, sur le dos
		for i, p := range []V{{X: -18, Y: -58}, {X: -11, Y: -59}, {X: -4, Y: -59}, {X: 3, Y: -58}, {X: 10, Y: -57}, {X: -15, Y: -53}, {X: -7, Y: -54}, {X: 1, Y: -54}, {X: 7, Y: -53}, {X: -20, Y: -50}} {
			k.flatEll(p, 2+float64(i%2)*0.5, 1.2, 0.1*float64(i%3), cream)
		}
	}
	k.flatEll(V{X: 20, Y: -83}, 1.1, 3.6, -1.0, rgb(0xe8c9a8))
	k.flatEll(V{X: 29.5, Y: -79}, 1.3, 1, 0, ink)
	k.flatEll(V{X: 35.5, Y: -73.5}, 1.3, 1.1, 0, ink)
	k.flatEll(V{X: 31, Y: -73}, 3, 1.4, 0.4, rgb(0xe0a070))
}

// ---------------------------------------------------------------- le cheval de Przewalski

func drawPrzewalski(dst *ebiten.Image, x, y, f, s, walk, t float64) {
	ink := rgb(0x2e2216)
	coat, far := rgb(0xcfa86e), rgb(0xae8a56)
	pale, dark, belly := rgb(0xf0e2c8), rgb(0x3a2a1c), rgb(0xe6d2ae)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.3}
	ellipse(dst, x, y+2, 36*s, 6*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*9) * 7
	legs := []skLeg{
		{V{X: -20, Y: -40}, V{X: -25, Y: -18}, V{X: -22, Y: -4}, 7, 3.6, 3},
		{V{X: 22, Y: -38}, V{X: 23, Y: -17}, V{X: 23, Y: -4}, 6.5, 3.5, 3},
		{V{X: -16, Y: -40}, V{X: -21, Y: -18}, V{X: -18, Y: -4}, 7.5, 3.8, 3.2},
		{V{X: 18, Y: -38}, V{X: 18, Y: -17}, V{X: 18, Y: -4}, 7, 3.7, 3.2},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	twoTone := func(l skLeg, top color.Color) { // (le bas des pattes noir)
		k.capsule(l.hip, l.knee, l.r0, l.r1, top)
		k.capsule(l.knee.Add(V{X: 0, Y: 2}), l.foot, l.r1*0.95, l.r2, dark)
	}
	for _, l := range legs[:2] {
		twoTone(l, far)
		k.hoof(l, 5.5, 2.5, ink)
		k.group()
	}
	// la longue queue sombre (qui bouge un peu)
	sway := math.Sin(t*1.7) * 1.2
	k.capsule(V{X: -31, Y: -50}, V{X: -35, Y: -33}, 2, 2.8, dark)
	k.capsule(V{X: -35, Y: -33}, V{X: -35 + sway, Y: -15}, 2.8, 3.3, dark)
	k.group()
	body := []skBlob{{V{X: 0, Y: -44}, 27, 15}, {V{X: -19, Y: -46}, 14, 15}, {V{X: 18, Y: -43}, 13, 15}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, coat)
	}
	for _, l := range legs[2:] {
		twoTone(l, coat)
		k.hoof(l, 5.8, 2.5, ink)
	}
	neckA, neckB := V{X: 21, Y: -50}, V{X: 31, Y: -70}
	headA, headB := V{X: 31, Y: -72}, V{X: 47, Y: -56}
	k.capsule(neckA, neckB, 11, 7.8, coat)
	k.capsule(headA, headB, 7.6, 5.4, coat)
	k.tri([]V{{X: 28, Y: -76}, {X: 27, Y: -86}, {X: 32.5, Y: -78}}, coat) // l'oreille
	for _, l := range legs[2:] {
		k.hoof(l, 5.8, 2.5, ink)
	}
	k.group()
	// le ventre et le museau clairs, la raie du dos, l'œil, le naseau
	k.flatEll(V{X: -1, Y: -34}, 20, 4, 0, belly)
	k.flatCap(V{X: -26, Y: -57}, V{X: 14, Y: -56}, 0.9, 0.9, rgb(0x8a6a44))
	k.flatCap(V{X: 41, Y: -61}, V{X: 47, Y: -56}, 5, 4.6, pale)
	k.flatEll(V{X: 46, Y: -58}, 1, 0.8, 0, ink)
	k.flatEll(V{X: 36, Y: -69}, 1.5, 0.9, 0.3, ink)
	k.capsule(V{X: 17, Y: -59}, V{X: 28.5, Y: -80}, 3.4, 2.8, dark) // la crinière dressée, sur le haut du cou
	k.group()
	for i := 0.0; i < 6; i++ { // ses mèches
		p := lerpV(V{X: 16, Y: -60}, V{X: 27.5, Y: -81}, i/5)
		k.flatCap(p, p.Add(V{X: -2.2, Y: -1.4}), 0.8, 0.3, rgb(0x6a5236))
	}
}

// ---------------------------------------------------------------- la panthère des neiges

func drawSnowLeopard(dst *ebiten.Image, x, y, f, s, walk, t float64, id int) {
	ink := rgb(0x3a3a3c)
	fur, far := rgb(0xece9e0), rgb(0xcfcbc0)
	spot, inner, light := rgb(0x55555a), rgb(0xd6d1c4), rgb(0xfaf8f2)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.1}
	ellipse(dst, x, y+2, 34*s, 5.5*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*9) * 6
	legs := []skLeg{
		{V{X: -12, Y: -27}, V{X: -17, Y: -13}, V{X: -13, Y: -4}, 5.5, 3.3, 3.1},
		{V{X: 18, Y: -25}, V{X: 19, Y: -12}, V{X: 20, Y: -4}, 4.6, 3.3, 3.1},
		{V{X: -16, Y: -27}, V{X: -21, Y: -13}, V{X: -17, Y: -4}, 6, 3.5, 3.3},
		{V{X: 14, Y: -25}, V{X: 15, Y: -12}, V{X: 16, Y: -4}, 5, 3.5, 3.3},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	paw := func(l skLeg, c color.Color) { k.ell(l.foot.Add(V{X: 1.4, Y: 1.4}), 4.2, 2.4, 0, c) }
	legSpots := func(l skLeg) {
		for _, tt := range []float64{0.35, 0.7} {
			k.flatEll(lerpV(l.hip, l.knee, tt), 1.3, 1.1, 0, spot)
		}
		k.flatEll(lerpV(l.knee, l.foot, 0.4), 1, 0.9, 0, spot)
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		paw(l, far)
		k.group()
		legSpots(l)
	}
	// la très longue queue épaisse, qui traîne puis remonte au bout (et ondule un peu)
	wv := math.Sin(t*1.6) * 1.5
	tail := []V{{X: -24, Y: -34}, {X: -34, Y: -24}, {X: -41, Y: -12}, {X: -47 + wv*0.5, Y: -7}, {X: -51 + wv, Y: -13}}
	for i := 0; i+1 < len(tail); i++ {
		k.capsule(tail[i], tail[i+1], 4.2+float64(i)*0.15, 4.4+float64(i)*0.15, fur)
	}
	k.group()
	for i := 0; i+1 < len(tail); i++ { // ses anneaux
		k.flatEll(lerpV(tail[i], tail[i+1], 0.5), 2, 1.6, 0, spot)
	}
	k.flatEll(tail[len(tail)-1], 2.4, 2.4, 0, spot)
	body := []skBlob{{V{X: -1, Y: -30}, 23, 10}, {V{X: 13, Y: -30}, 10, 11.5}, {V{X: -15, Y: -31}, 10, 11}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, fur)
	}
	for _, l := range legs[2:] {
		k.leg(l, fur)
		paw(l, fur)
	}
	k.capsule(V{X: 16, Y: -33}, V{X: 23, Y: -40}, 8, 7, fur) // le cou
	k.ell(V{X: 22.5, Y: -48.5}, 2.6, 2.6, 0, fur)            // les oreilles rondes
	k.ell(V{X: 27.5, Y: -49.5}, 2.6, 2.6, 0, fur)
	k.ell(V{X: 27, Y: -42}, 7.5, 7, 0, fur) // la tête
	k.ell(V{X: 33, Y: -39}, 3.8, 3.2, 0, light)
	k.group()
	// les rosettes (des anneaux sombres), le ventre clair, les taches de la tête, le visage
	k.flatEll(V{X: 0, Y: -23}, 16, 2.6, 0, light)
	for gy := -38.0; gy <= -24; gy += 6 {
		for gx := -24.0; gx <= 20; gx += 6.5 {
			j := int(gx*5 + gy*11)
			p := V{X: gx + (hash2(j, id, 1)-0.5)*2.5 + math.Mod(-gy, 12)*0.27, Y: gy + (hash2(j, id, 2)-0.5)*2}
			if !skInside(body, p, 3) {
				continue
			}
			rx := 2.4 + hash2(j, id, 3)*0.6
			k.flatEll(p, rx, rx*0.8, 0, spot)
			k.flatEll(p, rx*0.55, rx*0.42, 0, inner)
		}
	}
	for _, l := range legs[2:] {
		legSpots(l)
	}
	for _, p := range []V{{X: 23, Y: -44}, {X: 25, Y: -46}, {X: 24, Y: -40}, {X: 20, Y: -37}, {X: 19, Y: -42}} {
		k.flatEll(p, 0.9, 0.8, 0, spot)
	}
	k.flatEll(V{X: 22.5, Y: -48.5}, 1.2, 1.2, 0, rgb(0xc8beb0))
	k.flatEll(V{X: 27.5, Y: -49.5}, 1.2, 1.2, 0, rgb(0xc8beb0))
	k.flatEll(V{X: 30.5, Y: -44}, 1.4, 1, 0.1, rgb(0x9fb8b0)) // l'œil pâle
	k.flatEll(V{X: 30.8, Y: -44}, 0.5, 0.8, 0, ink)
	k.flatEll(V{X: 36.2, Y: -40.5}, 1.1, 0.8, 0, rgb(0xc98a8a)) // la truffe rose
	k.flatCap(V{X: 34, Y: -37.2}, V{X: 36, Y: -37.6}, 0.35, 0.35, ink)
}

// ---------------------------------------------------------------- le dromadaire et le chameau

// drawCamel : d'après ses images : de longues pattes aux genoux noueux, un long cou qui descend
// puis remonte, la tête en avant ; une bosse (dromadaire, sable clair) ou deux (chameau, orangé,
// le haut des bosses plus foncé, une houppe sur la tête et au bout de la queue).
func drawCamel(dst *ebiten.Image, x, y, f, s, walk, t float64, bactrian bool) {
	ink := rgb(0x2e2216)
	coat, far := rgb(0xe0bf86), rgb(0xc4a46e)
	dark, pad := rgb(0xb08a52), rgb(0x5e4a32)
	if bactrian {
		coat, far = rgb(0xeea24a), rgb(0xcf8a3a)
		dark, pad = rgb(0xc9772c), rgb(0x8a4a22)
	}
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.3}
	ellipse(dst, x, y+2, 36*s, 6*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*7) * 8
	r0 := 6.0
	if bactrian {
		r0 = 7
	}
	legs := []skLeg{
		{V{X: -20, Y: -56}, V{X: -25, Y: -28}, V{X: -21, Y: -4}, r0, 2.8, 2.3},
		{V{X: 20, Y: -54}, V{X: 21, Y: -28}, V{X: 22, Y: -4}, r0 - 0.5, 2.8, 2.3},
		{V{X: -15, Y: -56}, V{X: -19, Y: -28}, V{X: -15, Y: -4}, r0 + 0.5, 3, 2.5},
		{V{X: 15, Y: -54}, V{X: 15, Y: -28}, V{X: 16, Y: -4}, r0, 3, 2.5},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	foot := func(l skLeg, c color.Color) { // (le genou noueux, le pied large et plat)
		k.ell(l.knee, 3.4, 3.6, 0, c)
		k.ell(l.foot.Add(V{X: 1.5, Y: -1}), 5, 2.6, 0, pad)
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		foot(l, far)
		k.group()
	}
	// la queue (et sa touffe)
	sway := math.Sin(t*1.5) * 1.5
	k.capsule(V{X: -30, Y: -66}, V{X: -33 + sway, Y: -44}, 1.5, 1.2, coat)
	tuft := dark
	if bactrian {
		tuft = rgb(0xa0521e)
	}
	k.ell(V{X: -33 + sway, Y: -40}, 2.6, 5, 0.15, tuft)
	k.group()
	body := []skBlob{{V{X: 0, Y: -62}, 27, 13}, {V{X: -16, Y: -63}, 14, 13}, {V{X: 15, Y: -61}, 13, 14}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, coat)
	}
	var humps []skBlob
	if bactrian {
		humps = []skBlob{{V{X: -14, Y: -73}, 10, 13}, {V{X: 10, Y: -73}, 10, 13}}
	} else {
		humps = []skBlob{{V{X: -4, Y: -71}, 23, 14}}
	}
	for _, h := range humps {
		k.ell(h.c, h.rx, h.ry, 0, coat)
	}
	for _, l := range legs[2:] {
		k.leg(l, coat)
		foot(l, coat)
	}
	// le cou : il part en avant, descend un peu, puis remonte vers la tête
	n0, n1, n2 := V{X: 22, Y: -68}, V{X: 38, Y: -58}, V{X: 45, Y: -88}
	k.capsule(n0, n1, 9, 6, coat)
	k.capsule(n1.Add(V{X: -1, Y: 1}), n1.Add(V{X: 2, Y: -6}), 6.2, 6, coat)
	k.capsule(n1.Add(V{X: 2, Y: -6}), n2, 6, 5, coat)
	headA, headB := V{X: 44, Y: -92}, V{X: 59, Y: -89}
	k.capsule(headA, headB, 6, 4.2, coat)
	k.ell(V{X: 41, Y: -97}, 2.2, 3, -0.3, coat) // l'oreille
	k.group()
	if bactrian { // le haut des bosses plus foncé, la houppe sur la tête, la crinière sous le cou
		for _, h := range humps {
			k.flatEll(h.c.Add(V{X: 0, Y: -6.5}), h.rx*0.72, h.ry*0.38, 0, dark)
		}
		k.ell(V{X: 44, Y: -99}, 4, 2.6, -0.4, rgb(0xa0521e))
		k.group()
	}
	k.flatEll(V{X: 0, Y: -52}, 20, 3, 0, dark) // l'ombre du ventre
	k.flatEll(V{X: 44, Y: -96}, 1.6, 1.5, 0, ink)
	k.flatEll(V{X: 44.5, Y: -96.5}, 0.5, 0.5, 0, rgb(0xffffff))
	k.flatEll(V{X: 54, Y: -93}, 1, 0.7, 0.3, ink)                    // le naseau
	k.flatCap(V{X: 50, Y: -88.5}, V{X: 55, Y: -89.5}, 0.5, 0.5, ink) // la bouche (un sourire)
}

// ---------------------------------------------------------------- la panthère noire

// drawPanther : d'après son image : un grand félin gris très sombre, haut sur pattes, la tête
// petite et levée, les yeux ambrés, la longue queue fine qui descend puis remonte en crosse ; les
// pattes du côté lointain plus sombres, quelques traits pour les muscles.
func drawPanther(dst *ebiten.Image, x, y, f, s, walk, t float64) {
	ink := rgb(0x18181c)
	fur, far := rgb(0x4a4a52), rgb(0x34343b)
	line := rgb(0x2a2a30)
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.2}
	ellipse(dst, x, y+2, 36*s, 5.5*s, rgba(0x000000, 0.2))
	sw := math.Sin(walk*9) * 7
	legs := []skLeg{
		{V{X: -17, Y: -36}, V{X: -23, Y: -17}, V{X: -18, Y: -4}, 6, 3.4, 3},
		{V{X: 19, Y: -34}, V{X: 21, Y: -17}, V{X: 22, Y: -4}, 5, 3.4, 3},
		{V{X: -21, Y: -36}, V{X: -27, Y: -17}, V{X: -22, Y: -4}, 6.5, 3.6, 3.2},
		{V{X: 15, Y: -34}, V{X: 16, Y: -17}, V{X: 16, Y: -4}, 5.5, 3.6, 3.2},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	paw := func(l skLeg, c color.Color) { k.ell(l.foot.Add(V{X: 1.6, Y: 1.2}), 4.4, 2.5, 0, c) }
	toes := func(l skLeg) {
		for _, dx := range []float64{0.8, 2.6} {
			k.flatCap(l.foot.Add(V{X: dx, Y: 0.2}), l.foot.Add(V{X: dx, Y: 3}), 0.3, 0.3, ink)
		}
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		paw(l, far)
		k.group()
		toes(l)
	}
	// la longue queue fine : elle descend, s'allonge, puis remonte en crosse (et bouge un peu)
	wv := math.Sin(t*1.4) * 1.5
	tail := []V{{X: -28, Y: -42}, {X: -36, Y: -32}, {X: -44, Y: -26}, {X: -54, Y: -24 + wv*0.5}, {X: -62, Y: -25 + wv}, {X: -65, Y: -30 + wv}}
	for i := 0; i+1 < len(tail); i++ {
		k.capsule(tail[i], tail[i+1], 3-float64(i)*0.2, 2.8-float64(i)*0.2, fur)
	}
	k.group()
	body := []skBlob{{V{X: -2, Y: -41}, 26, 11}, {V{X: 14, Y: -42}, 11, 13}, {V{X: -19, Y: -41}, 11, 11.5}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, fur)
	}
	for _, l := range legs[2:] {
		k.leg(l, fur)
		paw(l, fur)
	}
	k.capsule(V{X: 16, Y: -46}, V{X: 26, Y: -56}, 9, 7, fur)   // le cou, levé
	k.ell(V{X: 26, Y: -65}, 2.4, 2.8, -0.2, fur)               // l'oreille
	k.ell(V{X: 30, Y: -59}, 7, 6.3, 0, fur)                    // la tête
	k.capsule(V{X: 33, Y: -57}, V{X: 38, Y: -55}, 4, 3.4, fur) // le museau
	k.group()
	for _, l := range legs[2:] {
		toes(l)
	}
	// les muscles (quelques traits), l'œil ambré, la truffe, la bouche, les moustaches
	for _, m := range [][2]V{{{X: 8, Y: -48}, {X: 10, Y: -38}}, {{X: 14, Y: -44}, {X: 13, Y: -36}}, {{X: -12, Y: -46}, {X: -8, Y: -36}}, {{X: 20, Y: -52}, {X: 24, Y: -50}}} {
		k.flatCap(m[0], m[1], 0.35, 0.3, line)
	}
	k.flatEll(V{X: 26, Y: -65}, 1.1, 1.4, -0.2, line)
	k.flatEll(V{X: 32.5, Y: -61}, 1.5, 1.1, -0.15, rgb(0xf0a020))
	k.flatEll(V{X: 32.8, Y: -61}, 0.45, 0.9, 0, ink)
	k.flatEll(V{X: 38.4, Y: -56.5}, 1, 0.8, 0, ink)
	k.flatCap(V{X: 34.5, Y: -53.2}, V{X: 37.5, Y: -53.8}, 0.3, 0.3, ink)
	k.flatCap(V{X: 33, Y: -55.5}, V{X: 35, Y: -55}, 0.25, 0.25, line)
}

// ---------------------------------------------------------------- le lion et la lionne

// drawLion : d'après ses images. Le lion : doré, une grande crinière brune qui couvre la tête, le
// cou et le poitrail, le museau crème, le ventre clair, la touffe brune au bout de la queue. La
// lionne : orangée, le poitrail et le museau crème, les oreilles roses, la truffe rouge.
func drawLion(dst *ebiten.Image, x, y, f, s, walk, t float64, male bool) {
	ink := rgb(0x2a1a0e)
	fur, far := rgb(0xf2c457), rgb(0xd9a33e)
	cream, tuft := rgb(0xf8e6b4), rgb(0x8a4a1e)
	if !male {
		fur, far = rgb(0xf1a83c), rgb(0xd88a2a)
	}
	k := &sketch{dst: dst, x: x, y: y, f: f, s: s, ink: ink, o: 1.2}
	ellipse(dst, x, y+2, 36*s, 6*s, rgba(0x000000, 0.18))
	sw := math.Sin(walk*8) * 7
	legs := []skLeg{
		{V{X: -18, Y: -34}, V{X: -23, Y: -16}, V{X: -19, Y: -4}, 6.5, 3.8, 3.4},
		{V{X: 19, Y: -32}, V{X: 20, Y: -16}, V{X: 21, Y: -4}, 5.8, 3.8, 3.4},
		{V{X: -22, Y: -34}, V{X: -27, Y: -16}, V{X: -23, Y: -4}, 7, 4, 3.6},
		{V{X: 15, Y: -32}, V{X: 15, Y: -16}, V{X: 16, Y: -4}, 6.2, 4, 3.6},
	}
	for i := range legs {
		legs[i] = legs[i].swing(sw * []float64{1, -1, -1, 1}[i])
	}
	paw := func(l skLeg, c color.Color) { k.ell(l.foot.Add(V{X: 1.8, Y: 1.2}), 4.8, 2.7, 0, c) }
	toes := func(l skLeg) {
		for _, dx := range []float64{1, 3.2} {
			k.flatCap(l.foot.Add(V{X: dx, Y: 0.4}), l.foot.Add(V{X: dx, Y: 3}), 0.3, 0.3, ink)
		}
	}
	for _, l := range legs[:2] {
		k.leg(l, far)
		paw(l, far)
		k.group()
		toes(l)
	}
	// la queue : elle descend, puis se relève un peu ; la touffe brune au bout
	wv := math.Sin(t*1.3) * 1.5
	tail := []V{{X: -29, Y: -40}, {X: -37, Y: -30}, {X: -45, Y: -22}, {X: -55, Y: -19 + wv*0.5}}
	for i := 0; i+1 < len(tail); i++ {
		k.capsule(tail[i], tail[i+1], 2.4, 2.2, fur)
	}
	end := tail[len(tail)-1]
	k.ell(end.Add(V{X: -3, Y: 0}), 5, 3.2, 0.3+wv*0.05, tuft)
	k.group()
	body := []skBlob{{V{X: -2, Y: -40}, 26, 11.5}, {V{X: 14, Y: -41}, 12, 13}, {V{X: -19, Y: -40}, 11, 11.5}}
	for _, b := range body {
		k.ell(b.c, b.rx, b.ry, 0, fur)
	}
	for _, l := range legs[2:] {
		k.leg(l, fur)
		paw(l, fur)
	}
	if male {
		k.group()
		// la crinière : une grande masse brune autour de la tête, du cou et du poitrail
		mane := rgb(0xa5552a)
		k.ell(V{X: 20, Y: -50}, 13, 17, 0.25, mane)
		k.ell(V{X: 27, Y: -58}, 11, 12, 0, mane)
		k.ell(V{X: 14, Y: -44}, 9, 12, 0.3, mane)
		k.group()
		for i := 0; i < 7; i++ { // ses mèches
			a := -2.2 + float64(i)*0.55
			c := V{X: 22, Y: -52}
			p := c.Add(V{X: math.Cos(a) * 6, Y: math.Sin(a) * 8})
			k.flatCap(p, p.Add(V{X: math.Cos(a) * 5, Y: math.Sin(a) * 6}), 0.6, 0.2, rgb(0x7a3a18))
		}
		k.ell(V{X: 28, Y: -66}, 2.6, 2.6, 0, fur) // l'oreille, dans la crinière
		k.ell(V{X: 32, Y: -58}, 6.2, 6, 0, fur)   // la tête
		k.capsule(V{X: 35, Y: -55}, V{X: 40, Y: -54}, 4.2, 3.6, fur)
	} else {
		k.capsule(V{X: 17, Y: -44}, V{X: 26, Y: -56}, 9, 7, fur) // le cou
		k.ell(V{X: 24, Y: -70}, 3, 3.4, -0.2, fur)               // les oreilles
		k.ell(V{X: 31, Y: -70}, 3, 3.4, 0.2, fur)
		k.ell(V{X: 30, Y: -61}, 8, 7.5, 0, fur) // la tête
		k.capsule(V{X: 34, Y: -57}, V{X: 39, Y: -55}, 4.6, 4, fur)
	}
	k.group()
	for _, l := range legs[2:] {
		toes(l)
	}
	// le ventre et le museau crème, les yeux, la truffe, la bouche
	k.flatEll(V{X: -3, Y: -30.5}, 17, 2, 0, cream)
	if male {
		k.flatCap(V{X: 34, Y: -54}, V{X: 40, Y: -53.5}, 3, 2.6, cream)
		k.flatEll(V{X: 34, Y: -60}, 1.2, 0.8, -0.2, ink)
		k.flatEll(V{X: 28, Y: -66}, 1.2, 1.2, 0, rgb(0xd9903a))
		k.flatEll(V{X: 40.5, Y: -56.5}, 1.1, 0.9, 0, rgb(0x3a2418))
		k.flatCap(V{X: 36, Y: -51.5}, V{X: 39.5, Y: -52}, 0.3, 0.3, ink)
	} else {
		k.flatEll(V{X: 23, Y: -45}, 3.6, 6.5, 0.5, cream) // le poitrail
		k.flatCap(V{X: 33, Y: -55}, V{X: 39, Y: -54}, 3.4, 3, cream)
		k.flatEll(V{X: 24, Y: -70}, 1.5, 1.9, -0.2, rgb(0xc8607a))
		k.flatEll(V{X: 31, Y: -70}, 1.5, 1.9, 0.2, rgb(0xc8607a))
		k.flatEll(V{X: 34.5, Y: -62}, 1.7, 1.5, 0, rgb(0xffffff))
		k.flatEll(V{X: 34.8, Y: -62}, 1, 1.1, 0, rgb(0x5a4a7a))
		k.flatEll(V{X: 35, Y: -62.3}, 0.35, 0.35, 0, rgb(0xffffff))
		k.flatEll(V{X: 39.5, Y: -57.5}, 1.5, 1.1, 0, rgb(0xb83a3a)) // la truffe rouge
		k.flatCap(V{X: 34.5, Y: -52.5}, V{X: 39, Y: -53}, 0.3, 0.3, ink)
	}
}

// ---------------------------------------------------------------- l'orque et le dauphin

// drawWhale : d'après ses images (de profil, la tête à droite). Le dauphin : gris-bleu, le ventre
// clair, le rostre, l'œil rond qui brille, le sourire. L'orque : noire, la tache blanche derrière
// l'œil, la gorge et le ventre blancs, la tache blanche du flanc, la grande nageoire (plus haute
// chez le mâle). Ils nagent à la surface et bondissent de temps en temps.
func drawWhale(dst *ebiten.Image, x, y, f, s, t float64, orca, male bool) {
	jump := math.Max(0, math.Sin(t*0.35)) // (de temps en temps, il bondit hors de l'eau)
	jump = math.Max(0, jump-0.85) / 0.15
	lift := math.Sin(jump*math.Pi) * 50 * s
	if lift > 1 {
		ellipse(dst, x, y+4, 30*s, 8*s, rgba(0xffffff, 0.5))
	} else {
		ellipse(dst, x, y+4, 46*s, 9*s, rgba(0xffffff, 0.35)) // (le sillage, à la surface)
	}
	ink := rgb(0x1a2028)
	body, fin, belly := rgb(0x8aa6c2), rgb(0x7592b0), rgb(0xe3ecf3)
	if orca {
		ink = rgb(0x0a0b0e)
		body, fin, belly = rgb(0x22252b), rgb(0x1a1c21), rgb(0xfafafa)
	}
	k := &sketch{dst: dst, x: x, y: y - lift, f: f, s: s * 0.95, ink: ink, o: 1.3}
	k.rot = -math.Cos(jump*math.Pi) * 0.5 * jump
	// la nageoire pectorale du côté lointain, puis le corps arqué, la queue et ses deux lobes
	k.ell(V{X: 18, Y: -2}, 2.4, 5.5, 0.9, fin)
	k.group()
	k.ell(V{X: 4, Y: -13}, 24, 12, -0.04, body)
	k.ell(V{X: 24, Y: -12}, 13, 10, 0.08, body)
	k.capsule(V{X: -14, Y: -11}, V{X: -40, Y: -3}, 10, 3.2, body)
	k.ell(V{X: -46, Y: -8}, 8, 3.2, -0.8, fin)
	k.ell(V{X: -46, Y: 2}, 8, 3.2, 0.5, fin)
	h := 13.0
	if orca {
		h = 17
		if male {
			h = 28
		}
	}
	mid := V{X: -2 - h*0.08, Y: -22 - h*0.55} // la nageoire du dos, courbée vers l'arrière
	k.capsule(V{X: 1, Y: -21}, mid, 7, 3.4, body)
	k.capsule(mid, V{X: -5 - h*0.25, Y: -22 - h}, 3.4, 0.8, body)
	if !orca {
		k.capsule(V{X: 33, Y: -8}, V{X: 44, Y: -5}, 4.6, 2.8, body) // le rostre
	}
	k.ell(V{X: 13, Y: -1}, 2.8, 7, 0.9, fin) // la nageoire pectorale de devant
	k.group()
	if orca {
		k.flatEll(V{X: 22, Y: -4.5}, 12, 3.6, -0.06, belly)                      // la gorge et le ventre
		k.flatEll(V{X: -16, Y: -6}, 9, 3.4, -0.3, belly)                         // la tache du flanc
		k.flatEll(V{X: 23, Y: -17}, 5.5, 2.4, -0.1, belly)                       // derrière l'œil
		k.flatCap(V{X: 27, Y: -8}, V{X: 36, Y: -9.5}, 0.35, 0.35, rgb(0x55585e)) // la bouche
		k.flatEll(V{X: 30, Y: -13}, 1, 1, 0, rgb(0x55585e))
	} else {
		k.flatEll(V{X: 20, Y: -4.5}, 15, 3.4, -0.04, belly)
		k.flatCap(V{X: 34, Y: -5.5}, V{X: 43, Y: -4}, 1.6, 1, belly)
		k.flatEll(V{X: 29, Y: -14}, 2.2, 2.2, 0, ink)
		k.flatEll(V{X: 29.6, Y: -14.6}, 0.7, 0.7, 0, rgb(0xffffff))
		k.flatCap(V{X: 32, Y: -8}, V{X: 38, Y: -9.5}, 0.4, 0.4, ink) // le sourire
	}
}
