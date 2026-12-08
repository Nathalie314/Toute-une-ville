package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Les jardins des bâtiments uniques (8/12, demande : « on peut agrandir la zone qui leur est
// réservée pour prendre tout ce qui les entoure » ; pour le musée des fossiles, des squelettes de
// dinosaures dans la terre, d'après son image). Chaque bâtiment acheté a son sol et son décor à
// thème ; pas encore acheté, son jardin est une pelouse bordée de pointillés.

// gardenAreas : les morceaux libres du jardin autour du bâtiment (le premier est le plus grand).
func gardenAreas(i int) []sim.Rect {
	z, b := sim.ZooBuildZone(i), sim.ZooBuildRect(i)
	switch sim.ZooBuildSide(i) {
	case 'U':
		return []sim.Rect{
			{X: z.X + 40, Y: b.Y + b.H + 90, W: z.W - 80, H: z.Y + z.H - (b.Y + b.H + 90) - 40},
			{X: z.X + 40, Y: z.Y + 60, W: b.X - z.X - 140, H: b.H + 40},
			{X: b.X + b.W + 100, Y: z.Y + 60, W: z.X + z.W - (b.X + b.W) - 140, H: b.H + 40},
		}
	case 'L', 'R':
		return []sim.Rect{
			{X: z.X + 40, Y: z.Y + 40, W: z.W - 80, H: b.Y - z.Y - 110},
			{X: z.X + 40, Y: b.Y + b.H + 80, W: z.W - 80, H: z.Y + z.H - (b.Y + b.H + 80) - 40},
		}
	}
	return []sim.Rect{{X: z.X + 40, Y: z.Y + 40, W: z.W - 80, H: b.Y - z.Y - 110}}
}

// gardenStyle : le sol et la bordure de chaque jardin.
var gardenStyle = map[string][2]uint32{
	"grotte":      {0xa49c90, 0x7d756a},
	"insectarium": {0xa3d374, 0x6f9e4a},
	"fossiles":    {0xdcbf8f, 0xa98457},
	"voliere":     {0x98cc72, 0x5f8f43},
	"tortues":     {0x86b85a, 0x5f8f3f},
	"requins":     {0xe8dcc0, 0x9ab0bd},
	"vivarium":    {0xebd295, 0xc4a465},
	"papillons":   {0xa8d67c, 0x6f9e4a},
	"pandas":      {0x8fc46c, 0x4f7f3a},
	"nocturama":   {0x58786a, 0x34503f},
	"ferme":       {0xd8c27e, 0x8a6a3a},
	"otaries":     {0xe8dcc0, 0x9ab0bd},
}

// zooGardenGround : le sol d'un jardin (ce qui est à plat : bassins, fosses, massifs).
func zooGardenGround(dst *ebiten.Image, p *sim.Place, i int, t float64) {
	z := sim.ZooBuildZone(i)
	if !p.ZooBuildBuilt(i) { // une pelouse réservée, bordée de pointillés
		for x := z.X; x < z.X+z.W; x += 60 {
			rect(dst, x, z.Y, 30, 5, rgba(0xffffff, 0.3))
			rect(dst, x, z.Y+z.H-5, 30, 5, rgba(0xffffff, 0.3))
		}
		for y := z.Y; y < z.Y+z.H; y += 60 {
			rect(dst, z.X, y, 5, 30, rgba(0xffffff, 0.3))
			rect(dst, z.X+z.W-5, y, 5, 30, rgba(0xffffff, 0.3))
		}
		return
	}
	id := sim.ZooBuilds[i].ID
	st := gardenStyle[id]
	roundRect(dst, z.X, z.Y, z.W, z.H, 60, rgb(st[1]))
	roundRect(dst, z.X+14, z.Y+14, z.W-28, z.H-28, 50, rgb(st[0]))
	ar := gardenAreas(i)
	a := ar[0]
	seed := i*97 + 13
	speck := func(n int, c uint32, rx, ry float64) {
		for k := 0; k < n; k++ {
			x := z.X + 40 + hash2(seed, k, 1)*(z.W-80)
			y := z.Y + 40 + hash2(seed, k, 2)*(z.H-80)
			ellipse(dst, x, y, rx*(0.6+0.8*hash2(seed, k, 3)), ry, rgb(c))
		}
	}
	switch id {
	case "grotte":
		speck(int(z.W*z.H/30000), 0x8f877b, 26, 12)
		c := a.C()
		ellipse(dst, c.X, c.Y+40, a.W*0.28, a.H*0.22, rgb(0x5d564d)) // un bassin sombre
		ellipse(dst, c.X, c.Y+40, a.W*0.25, a.H*0.18, rgb(0x2d4b5e))
		ellipse(dst, c.X-a.W*0.08, c.Y+20, a.W*0.08, a.H*0.03, rgba(0xffffff, 0.2))
	case "insectarium": // des massifs ronds sur les côtés, des fleurs partout
		speck(int(z.W*z.H/14000), st[1], 18, 8)
		cols := []uint32{0xff8fb8, 0xffe066, 0xffffff, 0xc08aff, 0xff9d4d}
		for j, r := range ar[1:] {
			c := r.C()
			ellipse(dst, c.X, c.Y, r.W*0.42, r.H*0.4, rgb(0x7a5a3a))
			for k := 0; k < 60; k++ {
				u, v := hash2(seed, k, 20+j)*2*math.Pi, math.Sqrt(hash2(seed, k, 22+j))
				x, y := c.X+math.Cos(u)*v*r.W*0.38, c.Y+math.Sin(u)*v*r.H*0.36
				circle(dst, x, y, 9, rgb(0x5f9e4a))
				circle(dst, x+4, y-3, 5.5, rgb(cols[k%len(cols)]))
			}
		}
		for k := 0; k < 90; k++ {
			x := a.X + hash2(seed, k, 30)*a.W
			y := a.Y + hash2(seed, k, 31)*a.H
			circle(dst, x, y, 5, rgb(cols[k%len(cols)]))
		}
	case "papillons":
		speck(int(z.W*z.H/14000), st[1], 18, 8)
		cols := []uint32{0xff8fb8, 0xffe066, 0xffffff, 0xc08aff, 0xff9d4d}
		for _, r := range ar { // des massifs de fleurs
			rows := int(r.H / 150)
			for k := 0; k < rows; k++ {
				y := r.Y + 60 + float64(k)*150
				roundRect(dst, r.X+20, y-30, r.W-40, 60, 26, rgb(0x7a5a3a))
				for x := r.X + 40; x < r.X+r.W-40; x += 24 {
					circle(dst, x, y-8+10*hash2(int(x), k, seed), 9, rgb(0x5f9e4a))
					circle(dst, x+6, y-12+16*hash2(int(x), k, seed+1), 6, rgb(cols[(int(x/24)+k)%len(cols)]))
				}
			}
		}
	case "fossiles":
		speck(int(z.W*z.H/25000), 0xc9a774, 30, 12)
		kinds := []string{"trex", "cou", "stego", "trice", "ankylo"}
		k := 0
		for _, r := range ar {
			n := int(math.Max(1, math.Floor(r.W/480)))
			for j := 0; j < n; j++ {
				cx := r.X + r.W*(float64(j)+0.5)/float64(n)
				cy := r.Y + r.H*0.55
				s := math.Min(r.W/float64(n)/470, r.H/330)
				fossilPit(dst, cx, cy, s, kinds[k%len(kinds)], j%2 == 1)
				k++
			}
		}
	case "voliere":
		speck(int(z.W*z.H/18000), st[1], 20, 9)
		c := a.C()
		ellipse(dst, c.X+a.W*0.18, c.Y, a.W*0.3, a.H*0.3, rgb(0x6e8f5a)) // la mare des flamants
		ellipse(dst, c.X+a.W*0.18, c.Y, a.W*0.28, a.H*0.27, rgb(0x5fb3d9))
	case "tortues": // (d'après son image : un bassin en haricot bordé de sable)
		speck(int(z.W*z.H/16000), st[1], 22, 9)
		c := a.C()
		px, py, pr := c.X+a.W*0.12, c.Y, math.Min(a.H*0.42, a.W*0.2)
		kidney := func(g float64, col uint32) {
			ellipse(dst, px-pr*0.7, py, pr*0.85+g, pr*0.95+g, rgb(col))
			ellipse(dst, px+pr*0.5, py-pr*0.2, pr*1.05+g, pr*0.6+g, rgb(col))
		}
		kidney(26, 0xe9d29a)
		kidney(8, 0x3a8fd0)
		kidney(0, 0x5fb3e6)
		for k := 0; k < 9; k++ {
			x := px - pr*1.2 + hash2(seed, k, 4)*pr*2.2
			y := py - pr*0.5 + hash2(seed, k, 5)*pr
			line(dst, x, y, x+30, y+8*hash2(seed, k, 6), 2, rgba(0xffffff, 0.35))
		}
	case "requins", "otaries":
		c := a.C()
		w, h := a.W*0.86, a.H*0.78
		if id == "otaries" {
			w, h = a.W*0.62, a.H*0.8
		}
		roundRect(dst, c.X-w/2-16, c.Y-h/2-16, w+32, h+32, 70, rgb(0xb9c4c8))
		roundRect(dst, c.X-w/2, c.Y-h/2, w, h, 60, rgb(0x2f86c4))
		roundRect(dst, c.X-w/2+16, c.Y-h/2+16, w-32, h-32, 50, rgb(0x3d9bd8))
		for k := 0; k < 14; k++ {
			x := c.X - w/2 + 60 + hash2(seed, k, 1)*(w-160)
			y := c.Y - h/2 + 50 + hash2(seed, k, 2)*(h-100)
			rect(dst, x+20*math.Sin(t+float64(k)), y, 40, 4, rgba(0xffffff, 0.35))
		}
		if id == "otaries" { // l'îlot de rochers
			ellipse(dst, c.X, c.Y, w*0.16, h*0.18, rgb(0x8a8178))
			ellipse(dst, c.X-10, c.Y-8, w*0.12, h*0.12, rgb(0x9d958b))
		}
	case "vivarium":
		speck(int(z.W*z.H/20000), st[1], 30, 10)
		for k := 0; k < 8; k++ {
			x := a.X + hash2(seed, k, 5)*a.W
			y := a.Y + hash2(seed, k, 6)*a.H
			ellipse(dst, x, y, 70, 20, rgb(0xd8b86e))
		}
	case "pandas":
		speck(int(z.W*z.H/16000), st[1], 20, 9)
		c := a.C()
		py := c.Y + a.H*0.12
		ellipse(dst, c.X, py, a.W*0.36, a.H*0.1, rgb(0x6e8f5a))
		ellipse(dst, c.X, py, a.W*0.33, a.H*0.085, rgb(0x5fb3d9))
		// le petit pont rouge
		rect(dst, c.X-a.W*0.08, py-a.H*0.11, a.W*0.16, a.H*0.22, rgb(0xb85a3a))
		for k := 0; k < 6; k++ {
			y := py - a.H*0.11 + float64(k)*a.H*0.044
			line(dst, c.X-a.W*0.08, y, c.X+a.W*0.08, y, 2, rgb(0x8a3a24))
		}
		rect(dst, c.X-a.W*0.09, py-a.H*0.11, 8, a.H*0.22, rgb(0xc0392b))
		rect(dst, c.X+a.W*0.09-8, py-a.H*0.11, 8, a.H*0.22, rgb(0xc0392b))
	case "nocturama":
		speck(int(z.W*z.H/16000), st[1], 22, 9)
		for k := 0; k < 40; k++ { // de petites fleurs pâles
			x := z.X + 40 + hash2(seed, k, 7)*(z.W-80)
			y := z.Y + 40 + hash2(seed, k, 8)*(z.H-80)
			circle(dst, x, y, 4, rgb(0xcfe0ff))
		}
	case "ferme":
		speck(int(z.W*z.H/14000), 0xc4aa62, 22, 6)
		// l'enclos des chèvres : une barrière de bois
		r := sim.Rect{X: a.X + 20, Y: a.Y + 20, W: a.W*0.55 - 40, H: a.H - 40}
		roundRect(dst, r.X, r.Y, r.W, r.H, 20, rgb(0xa8c46a))
		for _, off := range []float64{0, 14} {
			strokeRect(dst, r.X, r.Y+off, r.W, r.H-off, 4, rgb(0x8a5a33))
		}
		for x := r.X; x <= r.X+r.W; x += 70 {
			rect(dst, x-5, r.Y-6, 10, 26, rgb(0x5e3b1e))
			rect(dst, x-5, r.Y+r.H-14, 10, 22, rgb(0x5e3b1e))
		}
		// le potager (citrouilles)
		v := sim.Rect{X: a.X + a.W*0.6, Y: a.Y + a.H*0.45, W: a.W * 0.38, H: a.H * 0.5}
		roundRect(dst, v.X, v.Y, v.W, v.H, 16, rgb(0x7a5a3a))
		for y := v.Y + 40; y < v.Y+v.H-20; y += 70 {
			for x := v.X + 40; x < v.X+v.W-20; x += 80 {
				circle(dst, x-14, y-10, 12, rgb(0x5f9e4a))
				ellipse(dst, x, y, 20, 15, rgb(0xe8822a))
				line(dst, x, y-15, x, y-6, 3, rgb(0x5f7f3a))
			}
		}
	}
}

// ---------------------------------------------------------------- les fossiles

// fossilBones : la forme d'un squelette (vu de profil, tourné vers la droite) : sa colonne (de la
// tête à la queue, avec l'épaisseur du corps), ses pattes (hanche, genou, pied).
type fossilBones struct {
	spine []V
	rad   []float64
	legs  [][3]V
	skull V
	sr    float64
}

var fossilKinds = map[string]fossilBones{
	"trex": {
		spine: []V{{X: 85, Y: -100}, {X: 45, Y: -72}, {X: 5, Y: -48}, {X: -40, Y: -32}, {X: -90, Y: -8}, {X: -140, Y: 16}, {X: -185, Y: 32}},
		rad:   []float64{16, 26, 32, 26, 16, 10, 5},
		legs:  [][3]V{{{X: -10, Y: -30}, {X: 22, Y: 18}, {X: 0, Y: 70}}, {{X: 50, Y: -62}, {X: 66, Y: -40}, {X: 74, Y: -28}}},
		skull: V{X: 112, Y: -112}, sr: 34,
	},
	"cou": {
		spine: []V{{X: 128, Y: -150}, {X: 112, Y: -100}, {X: 85, Y: -55}, {X: 45, Y: -22}, {X: -10, Y: -14}, {X: -65, Y: -10}, {X: -115, Y: 5}, {X: -160, Y: 25}, {X: -200, Y: 40}},
		rad:   []float64{9, 11, 15, 30, 38, 34, 20, 11, 5},
		legs:  [][3]V{{{X: 45, Y: 0}, {X: 48, Y: 34}, {X: 44, Y: 66}}, {{X: -70, Y: 0}, {X: -60, Y: 34}, {X: -68, Y: 66}}},
		skull: V{X: 140, Y: -164}, sr: 16,
	},
	"stego": {
		spine: []V{{X: 115, Y: 12}, {X: 85, Y: -4}, {X: 45, Y: -30}, {X: 0, Y: -42}, {X: -50, Y: -30}, {X: -100, Y: -6}, {X: -150, Y: 14}, {X: -190, Y: 24}},
		rad:   []float64{12, 15, 28, 34, 30, 20, 12, 7},
		legs:  [][3]V{{{X: 55, Y: -6}, {X: 58, Y: 28}, {X: 54, Y: 60}}, {{X: -55, Y: -6}, {X: -48, Y: 28}, {X: -56, Y: 60}}},
		skull: V{X: 135, Y: 18}, sr: 18,
	},
	"trice": {
		spine: []V{{X: 60, Y: -20}, {X: 20, Y: -26}, {X: -30, Y: -26}, {X: -80, Y: -14}, {X: -130, Y: 6}, {X: -175, Y: 22}},
		rad:   []float64{26, 33, 34, 28, 15, 7},
		legs:  [][3]V{{{X: 40, Y: 0}, {X: 46, Y: 32}, {X: 42, Y: 62}}, {{X: -70, Y: 0}, {X: -62, Y: 32}, {X: -70, Y: 62}}},
		skull: V{X: 100, Y: -30}, sr: 30,
	},
	"ankylo": {
		spine: []V{{X: 100, Y: 0}, {X: 55, Y: -14}, {X: 0, Y: -22}, {X: -55, Y: -16}, {X: -105, Y: -4}, {X: -150, Y: 4}, {X: -185, Y: 8}},
		rad:   []float64{16, 30, 35, 32, 20, 9, 6},
		legs:  [][3]V{{{X: 50, Y: 8}, {X: 54, Y: 34}, {X: 50, Y: 58}}, {{X: -55, Y: 8}, {X: -50, Y: 34}, {X: -56, Y: 58}}},
		skull: V{X: 122, Y: 4}, sr: 20,
	},
}

// fossilPit : une fosse de fouilles : la terre brune en forme d'animal, ses os crème (comme sur
// son image), quelques mottes, et une corde tendue entre quatre piquets.
func fossilPit(dst *ebiten.Image, cx, cy, s float64, kind string, flip bool) {
	f := fossilKinds[kind]
	fl := 1.0
	if flip {
		fl = -1
	}
	P := func(v V) V { return V{X: cx + v.X*s*fl, Y: cy + v.Y*s} }
	dirt, bone, hole := rgb(0x7a4a2e), rgb(0xf3e0a8), rgb(0x5a3420)
	// la fosse
	ellipse(dst, cx, cy, 235*s, 150*s, rgb(0xc49a6a))
	ellipse(dst, cx, cy+6*s, 220*s, 136*s, rgb(0xb88a5a))
	for k := 0; k < 10; k++ { // des mottes
		a := float64(k)*0.63 + float64(len(kind))
		ellipse(dst, cx+math.Cos(a)*200*s, cy+math.Sin(a)*120*s, 9*s, 6*s, dirt)
	}
	// la silhouette brune
	samples := func(fn func(q, n V, r float64)) {
		for k := 0; k+1 < len(f.spine); k++ {
			a, b := f.spine[k], f.spine[k+1]
			d := b.Sub(a)
			l := math.Hypot(d.X, d.Y)
			n := V{X: -d.Y / l, Y: d.X / l}
			if n.Y > 0 { // (la normale vers le dos)
				n = V{X: -n.X, Y: -n.Y}
			}
			steps := int(l / 6)
			for j := 0; j < steps; j++ {
				u := float64(j) / float64(steps)
				fn(a.Add(d.Mul(u)), n, f.rad[k]+(f.rad[k+1]-f.rad[k])*u)
			}
		}
	}
	samples(func(q, n V, r float64) {
		c := P(q)
		circle(dst, c.X, c.Y, (r+8)*s, dirt)
	})
	for _, lg := range f.legs {
		for k := 0; k < 2; k++ {
			a, b := P(lg[k]), P(lg[k+1])
			line(dst, a.X, a.Y, b.X, b.Y, 26*s, dirt)
			circle(dst, b.X, b.Y, 13*s, dirt)
		}
	}
	sk := P(f.skull)
	ellipse(dst, sk.X, sk.Y, (f.sr+10)*s, (f.sr*0.75+10)*s, dirt)
	// les os : vertèbres, côtes, pattes, crâne
	k := 0
	samples(func(q, n V, r float64) {
		k++
		if k%3 != 0 {
			return
		}
		c := P(q.Add(n.Mul(r * 0.35)))
		circle(dst, c.X, c.Y, math.Max(3, r*0.2)*s, bone)
		if r > 18 && k%6 == 0 { // une côte
			e := P(q.Add(n.Mul(-r * 0.85)).Add(V{X: -6}))
			line(dst, c.X, c.Y, e.X, e.Y, 5*s, bone)
		}
		if kind == "stego" && r > 12 && k%9 == 0 { // les plaques sur le dos
			tp := P(q.Add(n.Mul(r + 26)))
			b1, b2 := P(q.Add(n.Mul(r*0.6)).Add(V{X: -10})), P(q.Add(n.Mul(r*0.6)).Add(V{X: 10}))
			polygon(dst, []V{b1, tp, b2}, bone)
		}
		if kind == "ankylo" && r > 15 && k%6 == 3 {
			b := P(q.Add(n.Mul(r * 0.75)))
			circle(dst, b.X, b.Y, 6*s, bone)
		}
	})
	for _, lg := range f.legs {
		for k := 0; k < 2; k++ {
			a, b := P(lg[k]), P(lg[k+1])
			line(dst, a.X, a.Y, b.X, b.Y, 8*s, bone)
			circle(dst, b.X, b.Y, 6*s, bone)
		}
		ft := P(lg[2])
		for d := -1.0; d <= 1; d++ { // les griffes
			line(dst, ft.X, ft.Y, ft.X+(14+d*4)*s*fl, ft.Y+(4+d*3)*s, 4*s, bone)
		}
	}
	ellipse(dst, sk.X, sk.Y, f.sr*s, f.sr*0.72*s, bone)
	ellipse(dst, sk.X-f.sr*0.15*s*fl, sk.Y-f.sr*0.2*s, f.sr*0.24*s, f.sr*0.2*s, hole) // l'œil
	line(dst, sk.X-f.sr*0.2*s*fl, sk.Y+f.sr*0.3*s, sk.X+f.sr*0.9*s*fl, sk.Y+f.sr*0.25*s, 3*s, hole)
	switch kind {
	case "trice": // la collerette et les cornes
		fr := P(f.skull.Add(V{X: -28, Y: -10}))
		circle(dst, fr.X, fr.Y, 34*s, dirt)
		circle(dst, fr.X, fr.Y, 28*s, bone)
		circle(dst, fr.X-6*s*fl, fr.Y-4*s, 9*s, rgb(0xb8743a))
		circle(dst, fr.X+8*s*fl, fr.Y+6*s, 7*s, rgb(0xb8743a))
		ellipse(dst, sk.X, sk.Y, f.sr*0.95*s, f.sr*0.68*s, bone)
		ellipse(dst, sk.X-4*s*fl, sk.Y-6*s, 6*s, 5*s, hole)
		for _, h := range [][2]float64{{12, -18}, {26, 0}} {
			b := V{X: sk.X + h[0]*s*fl, Y: sk.Y + h[1]*s}
			polygon(dst, []V{{X: b.X - 5*s, Y: b.Y}, {X: b.X + 24*s*fl, Y: b.Y - 16*s}, {X: b.X + 5*s, Y: b.Y + 4*s}}, bone)
		}
	case "trex":
		for d := 0.0; d < 5; d++ { // les dents
			x := sk.X + (-8+d*8)*s*fl
			line(dst, x, sk.Y+f.sr*0.28*s, x, sk.Y+f.sr*0.45*s, 3*s, hole)
		}
	case "ankylo": // la massue au bout de la queue
		e := P(f.spine[len(f.spine)-1].Add(V{X: -14}))
		circle(dst, e.X, e.Y, 22*s, dirt)
		circle(dst, e.X-6*s*fl, e.Y-6*s, 11*s, bone)
		circle(dst, e.X+6*s*fl, e.Y-6*s, 11*s, bone)
		circle(dst, e.X, e.Y+6*s, 11*s, bone)
	case "stego": // les pointes de la queue
		e := P(f.spine[len(f.spine)-2])
		for _, d := range [][2]float64{{-10, -1}, {6, -1}} {
			b := V{X: e.X + d[0]*s*fl, Y: e.Y - 4*s}
			polygon(dst, []V{{X: b.X - 4*s, Y: b.Y}, {X: b.X - 12*s*fl, Y: b.Y - 26*s}, {X: b.X + 4*s, Y: b.Y}}, bone)
		}
	}
	// la corde entre quatre piquets
	pts := []V{{X: cx - 230*s, Y: cy - 140*s}, {X: cx + 230*s, Y: cy - 140*s}, {X: cx + 230*s, Y: cy + 140*s}, {X: cx - 230*s, Y: cy + 140*s}}
	for k := range pts {
		a, b := pts[k], pts[(k+1)%4]
		line(dst, a.X, a.Y, b.X, b.Y, 3, rgb(0xe8d6a0))
	}
	for _, q := range pts {
		circle(dst, q.X, q.Y, 7, rgb(0x5e3b1e))
	}
}

// ---------------------------------------------------------------- les objets debout

type gardenProp struct {
	at V
	fn func()
}

// gardenScatter : n points dans une zone, assez écartés les uns des autres.
func gardenScatter(r sim.Rect, n, seed int, gap float64) []V {
	var pts []V
	for k := 0; len(pts) < n && k < n*12; k++ {
		q := V{X: r.X + 30 + hash2(seed, k, 11)*(r.W-60), Y: r.Y + 30 + hash2(seed, k, 12)*(r.H-60)}
		ok := true
		for _, o := range pts {
			if o.Dist(q) < gap {
				ok = false
				break
			}
		}
		if ok {
			pts = append(pts, q)
		}
	}
	return pts
}

func rock(dst *ebiten.Image, x, y, s float64) {
	ellipse(dst, x+6*s, y, 42*s, 12*s, rgba(0x000000, 0.15))
	ellipse(dst, x, y-16*s, 40*s, 26*s, rgb(0x857c72))
	ellipse(dst, x-8*s, y-24*s, 26*s, 15*s, rgb(0x9d958b))
}

func stalagmite(dst *ebiten.Image, x, y, h float64) {
	polygon(dst, []V{{X: x - 16, Y: y}, {X: x, Y: y - h}, {X: x + 16, Y: y}}, rgb(0x8a8178))
	polygon(dst, []V{{X: x - 6, Y: y}, {X: x - 2, Y: y - h*0.8}, {X: x + 4, Y: y}}, rgb(0xa39a8f))
}

func deadTreeBats(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x+10, y, 40, 10, rgba(0x000000, 0.15))
	c := rgb(0x5a4636)
	line(dst, x, y, x, y-150, 12, c)
	line(dst, x, y-110, x-60, y-170, 7, c)
	line(dst, x, y-130, x+55, y-185, 7, c)
	line(dst, x-30, y-140, x-30, y-180, 4, c)
	for k, b := range []V{{X: -50, Y: -160}, {X: 40, Y: -172}, {X: -20, Y: -138}, {X: 20, Y: -150}} { // des chauves-souris pendues
		bx, by := x+b.X, y+b.Y+math.Sin(t*2+float64(k))*2
		line(dst, bx, by-8, bx, by, 2, c)
		ellipse(dst, bx, by+10, 7, 11, rgb(0x2b2236))
		circle(dst, bx-3, by+17, 1.5, rgb(0xffd23f))
		circle(dst, bx+3, by+17, 1.5, rgb(0xffd23f))
	}
}

func bat(dst *ebiten.Image, x, y, t float64) {
	w := 10 + 7*math.Sin(t*14)
	polygon(dst, []V{{X: x, Y: y}, {X: x - 24, Y: y - w}, {X: x - 12, Y: y + 2}}, rgb(0x2b2236))
	polygon(dst, []V{{X: x, Y: y}, {X: x + 24, Y: y - w}, {X: x + 12, Y: y + 2}}, rgb(0x2b2236))
	circle(dst, x, y, 6, rgb(0x2b2236))
}

func insectHotel(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+8, y, 70, 14, rgba(0x000000, 0.15))
	rect(dst, x-60, y-150, 120, 150, rgb(0x8a5a33))
	polygon(dst, []V{{X: x - 75, Y: y - 145}, {X: x, Y: y - 200}, {X: x + 75, Y: y - 145}}, rgb(0x6e4322))
	cols := []uint32{0xc9a774, 0x9a6a3a, 0xe0c890, 0x7a5a3a, 0xb88a5a, 0xd8b98c}
	for j := 0; j < 3; j++ {
		for i := 0; i < 3; i++ {
			cx, cy := x-38+float64(i)*38, y-125+float64(j)*42
			rect(dst, cx-17, cy-18, 34, 36, rgb(cols[(i+j*2)%len(cols)]))
			for k := 0; k < 4; k++ {
				circle(dst, cx-8+float64(k%2)*16, cy-8+float64(k/2)*16, 4, rgb(0x3a2a1a))
			}
		}
	}
}

func beehive(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x+6, y, 36, 10, rgba(0x000000, 0.15))
	rect(dst, x-30, y-70, 60, 70, rgb(0xf4efe0))
	for k := 0; k < 3; k++ {
		line(dst, x-30, y-50+float64(k)*20, x+30, y-50+float64(k)*20, 2, rgb(0xd8d0bc))
	}
	rect(dst, x-36, y-80, 72, 12, rgb(0xb85a3a))
	rect(dst, x-10, y-10, 20, 5, rgb(0x3a2a1a))
	for k := 0; k < 3; k++ { // des abeilles
		a := t*3 + float64(k)*2.1
		bx, by := x+math.Cos(a)*40, y-60+math.Sin(a*1.3)*24
		ellipse(dst, bx, by, 5, 4, rgb(0xffcf3f))
		line(dst, bx, by-4, bx, by+4, 2, rgb(0x222222))
	}
}

func tent(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+10, y, 110, 18, rgba(0x000000, 0.16))
	polygon(dst, []V{{X: x - 100, Y: y}, {X: x, Y: y - 130}, {X: x + 100, Y: y}}, rgb(0x9a8a5a))
	polygon(dst, []V{{X: x - 30, Y: y}, {X: x, Y: y - 90}, {X: x + 30, Y: y}}, rgb(0x5e4a2a))
	line(dst, x, y-130, x, y-160, 4, rgb(0x5e3b1e))
	polygon(dst, []V{{X: x, Y: y - 160}, {X: x + 34, Y: y - 150}, {X: x, Y: y - 140}}, rgb(0xe03c3c))
}

func wheelbarrow(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 46, 10, rgba(0x000000, 0.15))
	polygon(dst, []V{{X: x - 40, Y: y - 40}, {X: x + 30, Y: y - 40}, {X: x + 18, Y: y - 14}, {X: x - 30, Y: y - 14}}, rgb(0x3f8f4a))
	ellipse(dst, x-5, y-42, 32, 8, rgb(0x7a4a2e))
	line(dst, x+20, y-30, x+56, y-16, 4, rgb(0x5e3b1e))
	circle(dst, x-30, y-8, 10, rgb(0x333333))
	circle(dst, x-30, y-8, 4, rgb(0x999999))
}

func shovel(dst *ebiten.Image, x, y float64) {
	line(dst, x, y, x+8, y-80, 4, rgb(0x8a5a33))
	ellipse(dst, x-1, y+4, 9, 12, rgb(0x8a8f96))
	rect(dst, x+2, y-88, 14, 5, rgb(0x5e3b1e))
}

func flamingo(dst *ebiten.Image, x, y, t float64, k int) {
	ellipse(dst, x+4, y, 16, 5, rgba(0x000000, 0.12))
	line(dst, x, y, x, y-50, 3, rgb(0xe0607e))
	if k%2 == 0 {
		line(dst, x, y-30, x+10, y-36, 3, rgb(0xe0607e))
	}
	ellipse(dst, x+2, y-60, 22, 13, rgb(0xf6a0b8))
	bend := math.Sin(t*0.8+float64(k)) * 6
	line(dst, x+18, y-64, x+20+bend, y-96, 5, rgb(0xf6a0b8))
	circle(dst, x+22+bend, y-100, 7, rgb(0xf6a0b8))
	line(dst, x+27+bend, y-100, x+36+bend, y-92, 4, rgb(0x222222))
}

func perch(dst *ebiten.Image, x, y, t float64, k int) {
	ellipse(dst, x+6, y, 36, 9, rgba(0x000000, 0.15))
	line(dst, x, y, x, y-130, 7, rgb(0x6e4a2a))
	line(dst, x-40, y-110, x+40, y-110, 5, rgb(0x6e4a2a))
	cols := []uint32{0xe03c3c, 0x3a7cc0, 0x2e9e4a, 0xffc93c}
	for j := 0; j < 2; j++ { // deux perroquets
		px := x - 24 + float64(j)*48
		c := cols[(k+j)%len(cols)]
		ellipse(dst, px, y-128, 9, 16, rgb(c))
		circle(dst, px, y-146+math.Sin(t*2+float64(j))*1.5, 8, rgb(c))
		polygon(dst, []V{{X: px + 6, Y: y - 148}, {X: px + 14, Y: y - 144}, {X: px + 6, Y: y - 140}}, rgb(0xf6e0a0))
		line(dst, px, y-114, px-2, y-96, 4, rgb(shade32(c, 0.8)))
	}
}

func birdBath(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 30, 8, rgba(0x000000, 0.15))
	rect(dst, x-8, y-50, 16, 50, rgb(0xd8d0c0))
	ellipse(dst, x, y-56, 36, 12, rgb(0xd8d0c0))
	ellipse(dst, x, y-57, 28, 8, rgb(0x7fc4e8))
}

func cactus(dst *ebiten.Image, x, y, h float64) {
	ellipse(dst, x+6, y, 22, 7, rgba(0x000000, 0.15))
	c, d := rgb(0x4f9a4a), rgb(0x3f7f3a)
	roundRect(dst, x-12, y-h, 24, h, 12, c)
	roundRect(dst, x-30, y-h*0.7, 14, h*0.35, 7, c)
	rect(dst, x-24, y-h*0.42, 14, 10, c)
	roundRect(dst, x+16, y-h*0.85, 14, h*0.4, 7, c)
	rect(dst, x+8, y-h*0.5, 14, 10, c)
	line(dst, x, y-h+10, x, y-6, 2, d)
	circle(dst, x, y-h, 5, rgb(0xff8fb8))
}

func bamboo(dst *ebiten.Image, x, y, t float64, k int) {
	ellipse(dst, x+8, y, 50, 12, rgba(0x000000, 0.15))
	for j := 0; j < 5; j++ {
		bx := x - 30 + float64(j)*15
		h := 170 + 60*hash2(k, j, 3)
		sw := math.Sin(t*1.2+float64(j+k)) * 4
		line(dst, bx, y, bx+sw, y-h, 6, rgb(0x6aa84f))
		for s := 40.0; s < h; s += 40 {
			line(dst, bx-4+sw*s/h, y-s, bx+4+sw*s/h, y-s, 2, rgb(0x4a7f35))
		}
		polygon(dst, []V{{X: bx + sw, Y: y - h}, {X: bx + sw + 26, Y: y - h + 8}, {X: bx + sw + 4, Y: y - h + 14}}, rgb(0x7fbf5a))
		polygon(dst, []V{{X: bx + sw, Y: y - h + 30}, {X: bx + sw - 24, Y: y - h + 40}, {X: bx + sw - 2, Y: y - h + 44}}, rgb(0x7fbf5a))
	}
}

func stoneLantern(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 26, 8, rgba(0x000000, 0.15))
	rect(dst, x-8, y-50, 16, 50, rgb(0xa39a8f))
	rect(dst, x-18, y-76, 36, 28, rgb(0xb9b0a4))
	rect(dst, x-8, y-70, 16, 16, rgb(0xffe08a))
	polygon(dst, []V{{X: x - 30, Y: y - 76}, {X: x, Y: y - 98}, {X: x + 30, Y: y - 76}}, rgb(0x857c72))
}

func moonLamp(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x+4, y, 16, 6, rgba(0x000000, 0.16))
	rect(dst, x-3, y-110, 6, 110, rgb(0x2a3a4a))
	circle(dst, x, y-124, 26+2*math.Sin(t*2), rgba(0xfff3b0, 0.25))
	circle(dst, x, y-124, 15, rgb(0xfff3b0))
	circle(dst, x+6, y-128, 12, rgb(0x58786a)) // (un croissant)
}

func owlPost(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x+4, y, 18, 6, rgba(0x000000, 0.16))
	rect(dst, x-7, y-90, 14, 90, rgb(0x6e4a2a))
	ellipse(dst, x, y-112, 18, 24, rgb(0x8a6a4a))
	ellipse(dst, x, y-104, 11, 14, rgb(0xd8c4a0))
	blink := math.Mod(t+float64(int(x)%7), 4) < 0.15
	for _, d := range []float64{-7, 7} {
		circle(dst, x+d, y-122, 7, rgb(0xffffff))
		if blink {
			line(dst, x+d-5, y-122, x+d+5, y-122, 2, rgb(0x333333))
		} else {
			circle(dst, x+d, y-122, 4, rgb(0xffb020))
			circle(dst, x+d, y-122, 2, rgb(0x111111))
		}
	}
	polygon(dst, []V{{X: x - 4, Y: y - 116}, {X: x + 4, Y: y - 116}, {X: x, Y: y - 109}}, rgb(0xe8a030))
	polygon(dst, []V{{X: x - 16, Y: y - 130}, {X: x - 10, Y: y - 142}, {X: x - 6, Y: y - 132}}, rgb(0x8a6a4a))
	polygon(dst, []V{{X: x + 16, Y: y - 130}, {X: x + 10, Y: y - 142}, {X: x + 6, Y: y - 132}}, rgb(0x8a6a4a))
}

func glowMushroom(dst *ebiten.Image, x, y, t float64, k int) {
	g := 0.35 + 0.25*math.Sin(t*2+float64(k))
	circle(dst, x, y-20, 26, rgba(0x9fffe0, g*0.5))
	rect(dst, x-4, y-18, 8, 18, rgb(0xe8f0e0))
	ellipse(dst, x, y-20, 16, 9, rgb(0x6fe0c0))
	circle(dst, x-5, y-22, 2.5, rgb(0xffffff))
}

func hayBale(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 50, 12, rgba(0x000000, 0.15))
	roundRect(dst, x-46, y-50, 92, 50, 8, rgb(0xe8c860))
	for k := 0; k < 4; k++ {
		line(dst, x-40, y-40+float64(k)*10, x+40, y-40+float64(k)*10, 2, rgb(0xc9a83f))
	}
	line(dst, x-20, y-50, x-20, y, 3, rgb(0x8a5a33))
	line(dst, x+20, y-50, x+20, y, 3, rgb(0x8a5a33))
}

func hen(dst *ebiten.Image, x, y, t float64, k int) {
	peck := math.Max(0, math.Sin(t*3+float64(k)*1.7)) * 8
	ellipse(dst, x+3, y, 14, 4, rgba(0x000000, 0.12))
	ellipse(dst, x, y-14, 14, 11, rgb([]uint32{0xffffff, 0xb8743a, 0xf4efe0}[k%3]))
	circle(dst, x+12, y-24+peck, 7, rgb([]uint32{0xffffff, 0xb8743a, 0xf4efe0}[k%3]))
	circle(dst, x+12, y-31+peck, 3, rgb(0xe03c3c))
	polygon(dst, []V{{X: x + 18, Y: y - 25 + peck}, {X: x + 25, Y: y - 23 + peck}, {X: x + 18, Y: y - 21 + peck}}, rgb(0xf0a830))
	line(dst, x-2, y-4, x-2, y, 2, rgb(0xf0a830))
	line(dst, x+4, y-4, x+4, y, 2, rgb(0xf0a830))
}

func bleachers(dst *ebiten.Image, x, y, w float64) {
	ellipse(dst, x+10, y, w*0.55, 16, rgba(0x000000, 0.15))
	for k := 0; k < 4; k++ {
		yy := y - float64(k)*26
		rect(dst, x-w/2, yy-22, w, 22, rgb(0x9aa4ab))
		rect(dst, x-w/2, yy-22, w, 8, rgb([]uint32{0x3a7cc0, 0xe03c3c, 0x3a7cc0, 0xe03c3c}[k]))
	}
}

func buoy(dst *ebiten.Image, x, y, t float64) {
	b := math.Sin(t*2+x*0.01) * 3
	circle(dst, x, y+b, 13, rgb(0xff6a3d))
	rect(dst, x-13, y+b-3, 26, 6, rgb(0xffffff))
}

func anchorStatue(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 40, 10, rgba(0x000000, 0.15))
	c := rgb(0x4a5a6a)
	line(dst, x, y-10, x, y-110, 9, c)
	circle(dst, x, y-118, 12, c)
	circle(dst, x, y-118, 6, rgb(0xe8dcc0))
	line(dst, x-30, y-90, x+30, y-90, 7, c)
	line(dst, x-40, y-40, x, y-10, 8, c)
	line(dst, x+40, y-40, x, y-10, 8, c)
	// la bouée de sauvetage accrochée
	circle(dst, x+46, y-60, 20, rgb(0xff6a3d))
	circle(dst, x+46, y-60, 10, rgb(0xe8dcc0))
}

func lizard(dst *ebiten.Image, x, y, t float64) {
	w := math.Sin(t*3) * 6
	line(dst, x-40, y+w, x-10, y, 5, rgb(0x6aa84f))
	ellipse(dst, x+6, y, 20, 8, rgb(0x6aa84f))
	circle(dst, x+28, y-1, 7, rgb(0x5a983f))
	for _, d := range [][2]float64{{-4, -1}, {14, -1}} {
		line(dst, x+d[0], y, x+d[0]-6, y-12, 3, rgb(0x5a983f))
		line(dst, x+d[0], y, x+d[0]-6, y+12, 3, rgb(0x5a983f))
	}
}

// tortoiseTop : une grosse tortue vue de dessus (carapace sombre à écailles, d'après son image),
// tournée vers ang.
func tortoiseTop(dst *ebiten.Image, x, y, s, ang float64) {
	ca, sa := math.Cos(ang), math.Sin(ang)
	P := func(u, v float64) (float64, float64) { return x + (u*ca-v*sa)*s, y + (u*sa+v*ca)*s }
	sx, sy := P(4, 4)
	ellipse(dst, sx+6, sy+6, 50*s, 44*s, rgba(0x000000, 0.18))
	for _, l := range [][2]float64{{30, -34}, {30, 34}, {-28, -36}, {-28, 36}} { // les pattes
		lx, ly := P(l[0], l[1])
		circle(dst, lx, ly, 12*s, rgb(0x5e5546))
	}
	tx, ty := P(-52, 0)
	circle(dst, tx, ty, 6*s, rgb(0x5e5546))
	hx, hy := P(56, 0)
	circle(dst, hx, hy, 14*s, rgb(0x6a6050))
	ex1, ey1 := P(62, -6)
	ex2, ey2 := P(62, 6)
	circle(dst, ex1, ey1, 2.2*s, rgb(0x111111))
	circle(dst, ex2, ey2, 2.2*s, rgb(0x111111))
	circle(dst, x, y, 46*s, rgb(0x3a352c))
	circle(dst, x, y, 42*s, rgb(0x5a5242))
	hexagon(dst, x, y, 14*s, rgb(0x6e6553))
	for k := 0; k < 6; k++ {
		a := float64(k)*math.Pi/3 + ang
		hexagon(dst, x+math.Cos(a)*26*s, y+math.Sin(a)*26*s, 11*s, rgb(0x665d4b))
	}
	circle(dst, x-12*s, y-14*s, 8*s, rgba(0xffffff, 0.08))
}

// berryBush : un buisson rond, vert vif, semé de baies orange.
func berryBush(dst *ebiten.Image, x, y float64, seed int) {
	ellipse(dst, x+8, y, 60, 16, rgba(0x000000, 0.16))
	for k := 0; k < 6; k++ {
		a := float64(k) * math.Pi / 3
		circle(dst, x+math.Cos(a)*28, y-40+math.Sin(a)*20, 30, rgb(0x5fae3a))
	}
	circle(dst, x, y-44, 36, rgb(0x7cc94a))
	circle(dst, x-10, y-54, 18, rgb(0x9adb64))
	for k := 0; k < 9; k++ {
		circle(dst, x-40+hash2(seed, k, 1)*80, y-74+hash2(seed, k, 2)*60, 4, rgb(0xf0802a))
	}
}

// gardenFern : une touffe de grandes feuilles (fougère ou petit palmier) vue de dessus.
func gardenFern(dst *ebiten.Image, x, y, t float64, k int) {
	ellipse(dst, x+8, y, 70, 16, rgba(0x000000, 0.15))
	for j := 0; j < 8; j++ {
		a := float64(j)*math.Pi/4 + float64(k) + math.Sin(t*0.8+float64(j))*0.04
		ex, ey := x+math.Cos(a)*90, y-40+math.Sin(a)*60
		line(dst, x, y-40, ex, ey, 4, rgb(0x2f7a3a))
		for f := 0.2; f < 1; f += 0.16 {
			mx, my := x+(ex-x)*f, y-40+(ey-y+40)*f
			l := 26 * (1 - f*0.6)
			line(dst, mx, my, mx+math.Cos(a+1.2)*l, my+math.Sin(a+1.2)*l, 3, rgb(0x3f9a45))
			line(dst, mx, my, mx+math.Cos(a-1.2)*l, my+math.Sin(a-1.2)*l, 3, rgb(0x3f9a45))
		}
	}
}

func flowerArch(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+8, y, 80, 12, rgba(0x000000, 0.15))
	c := rgb(0x5e8f3e)
	for a := 0.0; a <= math.Pi+0.01; a += math.Pi / 14 {
		px, py := x-math.Cos(a)*70, y-90-math.Sin(a)*70
		circle(dst, px, py, 14, c)
		if int(a*10)%3 == 0 {
			circle(dst, px+4, py-4, 6, rgb(0xff8fb8))
		} else {
			circle(dst, px-3, py+3, 5, rgb(0xffe066))
		}
	}
	line(dst, x-70, y, x-70, y-90, 8, c)
	line(dst, x+70, y, x+70, y-90, 8, c)
}

func gardenBench(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x+6, y, 50, 10, rgba(0x000000, 0.15))
	rect(dst, x-44, y-36, 88, 10, rgb(0x8a5a33))
	rect(dst, x-44, y-24, 88, 8, rgb(0xa06a3f))
	for _, d := range []float64{-38, 34} {
		rect(dst, x+d, y-26, 5, 26, rgb(0x3a3a3a))
	}
}

// zooGardenProps : les objets debout d'un jardin acheté (rangés avec les autres par profondeur).
func zooGardenProps(dst *ebiten.Image, i int, t float64) []gardenProp {
	id := sim.ZooBuilds[i].ID
	ar := gardenAreas(i)
	a := ar[0]
	seed := i*53 + 5
	var ps []gardenProp
	add := func(at V, fn func()) { ps = append(ps, gardenProp{at, fn}) }
	every := func(n int, gap float64, fn func(V, int)) {
		k := 0
		for j, r := range ar {
			m := n
			if j > 0 {
				m = n / 2
			}
			for _, q := range gardenScatter(r, m, seed+j*31, gap) {
				q, kk := q, k
				add(q, func() { fn(q, kk) })
				k++
			}
		}
	}
	switch id {
	case "grotte":
		c := a.C()
		add(V{X: a.X + 120, Y: a.Y + a.H - 60}, func() { deadTreeBats(dst, a.X+120, a.Y+a.H-60, t) })
		for k, q := range []V{{X: c.X - a.W*0.3, Y: c.Y + 50}, {X: c.X + a.W*0.32, Y: c.Y + 70}, {X: c.X + a.W*0.38, Y: c.Y - 60}, {X: c.X - a.W*0.36, Y: c.Y - 80}} {
			q, h := q, 70+30*float64(k%2)
			add(q, func() {
				stalagmite(dst, q.X, q.Y, h)
				stalagmite(dst, q.X+26, q.Y+6, h*0.6)
			})
		}
		every(6, 170, func(q V, k int) { rock(dst, q.X, q.Y, 0.8+0.5*hash2(k, seed, 1)) })
		for k := 0; k < 5; k++ {
			k := k
			bq := V{X: c.X + math.Cos(t*0.7+float64(k)*1.3)*a.W*0.3, Y: c.Y - 120 + math.Sin(t*1.1+float64(k))*60}
			add(V{X: bq.X, Y: bq.Y + 300}, func() { bat(dst, bq.X, bq.Y, t+float64(k)) })
		}
	case "insectarium":
		c := a.C()
		add(V{X: c.X - a.W*0.3, Y: c.Y + 40}, func() { insectHotel(dst, c.X-a.W*0.3, c.Y+40) })
		add(V{X: c.X + a.W*0.05, Y: c.Y + a.H*0.3}, func() {
			ellipse(dst, c.X+a.W*0.05+8, c.Y+a.H*0.3, 70, 16, rgba(0x000000, 0.15))
			ladybug(dst, c.X+a.W*0.05, c.Y+a.H*0.3-50, 46, t)
		})
		for k := 0; k < 3; k++ {
			q := V{X: c.X + a.W*0.22 + float64(k)*100, Y: c.Y - 10 + float64(k%2)*40}
			add(q, func() { beehive(dst, q.X, q.Y, t) })
		}
		for k := 0; k < 6; k++ {
			k := k
			add(V{X: a.X, Y: a.Y + a.H}, func() {
				bx := c.X + math.Cos(t*0.9+float64(k)*1.1)*a.W*0.35
				by := c.Y + math.Sin(t*1.3+float64(k)*0.8)*a.H*0.3
				butterfly(dst, bx, by-60, []uint32{0xff9d4d, 0xc08aff, 0x5fb3d9}[k%3], t+float64(k))
			})
		}
	case "fossiles":
		bd := sim.ZooBuildRect(i)
		tx, ty := (bd.X+bd.W+sim.ZooBuildZone(i).X+sim.ZooBuildZone(i).W)/2, bd.Y+bd.H-10
		add(V{X: tx, Y: ty}, func() { scaled(tx, ty, 0.8, func() { tent(dst, tx, ty) }) })
		for j, r := range ar {
			q := V{X: r.X + 70, Y: r.Y + r.H - 30}
			add(q, func() { wheelbarrow(dst, q.X, q.Y) })
			s := V{X: r.X + r.W - 60, Y: r.Y + r.H - 20}
			if j == 0 {
				s = V{X: r.X + 60, Y: r.Y + 80}
			}
			add(s, func() { shovel(dst, s.X, s.Y) })
		}
	case "voliere":
		c := a.C()
		px := c.X + a.W*0.18
		for k := 0; k < 5; k++ {
			k := k
			q := V{X: px - a.W*0.2 + float64(k)*a.W*0.1, Y: c.Y - 10 + 20*hash2(k, seed, 2)}
			add(q, func() { flamingo(dst, q.X, q.Y, t, k) })
		}
		for k := 0; k < 2; k++ {
			k := k
			q := V{X: a.X + 90 + float64(k)*170, Y: a.Y + a.H*0.5 + float64(k)*60}
			add(q, func() { perch(dst, q.X, q.Y, t, k) })
		}
		every(4, 200, func(q V, k int) {
			if k%2 == 0 {
				birdBath(dst, q.X, q.Y)
			} else {
				perch(dst, q.X, q.Y, t, k)
			}
		})
		for k := 0; k < 6; k++ {
			k := k
			add(V{X: c.X, Y: c.Y + 400}, func() {
				bx := c.X + math.Cos(t*0.6+float64(k))*a.W*0.4
				by := c.Y - 120 + math.Sin(t*0.9+float64(k)*1.7)*80
				bird(dst, bx, by, []uint32{0xe03c3c, 0x3a7cc0, 0xffc93c}[k%3], t+float64(k))
			})
		}
	case "tortues":
		c := a.C()
		px, py, pr := c.X+a.W*0.12, c.Y, math.Min(a.H*0.42, a.W*0.2)
		// de gros rochers au bord du bassin, des buissons à baies, des fougères
		add(V{X: px - pr*1.55, Y: py - pr*0.5}, func() { rock(dst, px-pr*1.55, py-pr*0.5, 1.6) })
		add(V{X: px - pr*1.35, Y: py - pr*0.2}, func() { rock(dst, px-pr*1.35, py-pr*0.2, 0.9) })
		for k, q := range []V{{X: px - pr*1.6, Y: py + pr*0.5}, {X: px + pr*0.3, Y: py + pr*0.9}, {X: px + pr*1.75, Y: py - pr*0.1}, {X: px - pr*0.2, Y: py - pr*1.05}} {
			q, k := q, k
			add(q, func() { berryBush(dst, q.X, q.Y, seed+k) })
		}
		for k, q := range []V{{X: px + pr*1.6, Y: py + pr*0.7}, {X: px - pr*0.9, Y: py + pr*1.1}} {
			q, k := q, k
			add(q, func() { gardenFern(dst, q.X, q.Y, t, k) })
		}
		// les tortues, sur l'herbe de l'autre côté du bâtiment, qui avancent tout doucement
		lo := ar[len(ar)-1]
		for k, q := range gardenScatter(lo, 4, seed+3, 190) {
			k, q := k, q
			add(V{X: q.X, Y: q.Y + 30}, func() {
				ang := t*0.05 + float64(k)*1.9
				tortoiseTop(dst, q.X+math.Cos(ang)*30, q.Y+math.Sin(ang)*30, 0.75+0.3*float64(k%3), ang+math.Pi/2)
			})
		}
		add(V{X: lo.X + lo.W - 80, Y: lo.Y + lo.H - 20}, func() { berryBush(dst, lo.X+lo.W-80, lo.Y+lo.H-20, seed+9) })
		add(V{X: lo.X + 80, Y: lo.Y + lo.H - 10}, func() { gardenFern(dst, lo.X+80, lo.Y+lo.H-10, t, 3) })
	case "requins", "otaries":
		c := a.C()
		w, h := a.W*0.86, a.H*0.78
		if id == "otaries" {
			w, h = a.W*0.62, a.H*0.8
			add(V{X: c.X, Y: c.Y + 4}, func() { sealion(dst, c.X, c.Y-10, true, t) })
			for k := 0; k < 3; k++ {
				k := k
				add(V{X: c.X, Y: c.Y + h*0.3}, func() {
					a2 := t*0.5 + float64(k)*2.1
					sealion(dst, c.X+math.Cos(a2)*w*0.32, c.Y+math.Sin(a2)*h*0.3, false, t)
				})
			}
			for _, sx := range []float64{-1, 1} { // les gradins du spectacle
				x := c.X + sx*(w/2+(a.W-w)/4)
				add(V{X: x, Y: c.Y + 80}, func() {
					scaled(x, c.Y+80, 0.9, func() { bleachers(dst, x, c.Y+80, (a.W-w)/2-40) })
				})
			}
		} else {
			for k := 0; k < 3; k++ {
				k := k
				add(V{X: c.X, Y: c.Y - h/2}, func() {
					a2 := t*0.35 + float64(k)*2.1
					x, y := c.X+math.Cos(a2)*w*0.32, c.Y+math.Sin(a2)*h*0.3
					polygon(dst, []V{{X: x - 12, Y: y}, {X: x + 4, Y: y - 34}, {X: x + 16, Y: y}}, rgb(0x5d6d7b))
					ellipse(dst, x+2, y+2, 24, 5, rgba(0xffffff, 0.5))
				})
			}
			add(V{X: a.X + a.W - 60, Y: a.Y + a.H}, func() { anchorStatue(dst, a.X+a.W-60, a.Y+a.H) })
		}
		for k := 0; k < 10; k++ { // la ligne de bouées
			x := c.X - w/2 + 40 + float64(k)*(w-80)/9
			y := c.Y + h/2 - 50
			add(V{X: x, Y: y}, func() {
				buoy(dst, x, y, t)
			})
		}
	case "vivarium":
		every(7, 150, func(q V, k int) {
			switch k % 3 {
			case 0:
				cactus(dst, q.X, q.Y, 80+50*hash2(k, seed, 1))
			case 1:
				rock(dst, q.X, q.Y, 0.7)
			default:
				lizard(dst, q.X, q.Y, t+float64(k))
			}
		})
		add(V{X: a.C().X, Y: a.Y + a.H*0.7}, func() { snake(dst, a.C().X+60, a.Y+a.H*0.7, t) })
	case "papillons":
		c := a.C()
		add(V{X: c.X, Y: a.Y + a.H - 40}, func() { flowerArch(dst, c.X, a.Y+a.H-40) })
		add(V{X: c.X, Y: a.Y + a.H*0.45}, func() { gardenBench(dst, c.X, a.Y+a.H*0.45) })
		for k := 0; k < 14; k++ {
			k := k
			add(V{X: c.X, Y: c.Y + a.H}, func() {
				bx := c.X + math.Cos(t*0.7+float64(k)*0.9)*a.W*0.38
				by := c.Y + math.Sin(t*0.5+float64(k)*1.4)*a.H*0.4
				butterfly(dst, bx, by-40, []uint32{0xff9d4d, 0xc08aff, 0x5fb3d9, 0xffe066, 0xff8fb8}[k%5], t+float64(k))
			})
		}
	case "pandas":
		c := a.C()
		every(7, 160, func(q V, k int) {
			if math.Abs(q.Y-(c.Y+a.H*0.12)) < a.H*0.14 {
				return // (pas dans la mare)
			}
			bamboo(dst, q.X, q.Y, t, k)
		})
		add(V{X: c.X - a.W*0.2, Y: c.Y + a.H*0.35}, func() { panda(dst, c.X-a.W*0.2, c.Y+a.H*0.35-30, t) })
		add(V{X: c.X + a.W*0.2, Y: c.Y - a.H*0.12}, func() { panda(dst, c.X+a.W*0.2, c.Y-a.H*0.12-30, t+1.3) })
		for _, q := range []V{{X: a.X + 60, Y: a.Y + a.H - 40}, {X: a.X + a.W - 60, Y: a.Y + a.H - 40}} {
			q := q
			add(q, func() { stoneLantern(dst, q.X, q.Y) })
		}
	case "nocturama":
		c := a.C()
		for k := 0; k < 4; k++ {
			q := V{X: a.X + 80 + float64(k)*(a.W-160)/3, Y: a.Y + a.H - 40}
			add(q, func() { moonLamp(dst, q.X, q.Y, t) })
		}
		add(V{X: c.X - a.W*0.15, Y: c.Y}, func() { owlPost(dst, c.X-a.W*0.15, c.Y, t) })
		add(V{X: c.X + a.W*0.2, Y: c.Y - 60}, func() { owlPost(dst, c.X+a.W*0.2, c.Y-60, t+2) })
		every(10, 110, func(q V, k int) { glowMushroom(dst, q.X, q.Y, t, k) })
		for k := 0; k < 16; k++ { // des lucioles
			k := k
			add(V{X: c.X, Y: c.Y + a.H}, func() {
				if math.Sin(t*2.5+float64(k)*1.9) < 0.2 {
					return
				}
				fx := a.X + hash2(k, seed, 7)*a.W + math.Sin(t*0.8+float64(k))*30
				fy := a.Y + hash2(k, seed, 8)*a.H - 80 + math.Cos(t+float64(k))*20
				circle(dst, fx, fy, 9, rgba(0xfff59a, 0.35))
				circle(dst, fx, fy, 3.5, rgb(0xfff59a))
			})
		}
	case "ferme":
		r := sim.Rect{X: a.X + 20, Y: a.Y + 20, W: a.W*0.55 - 40, H: a.H - 40}
		for k := 0; k < 4; k++ {
			k := k
			add(V{X: r.X + r.W/2, Y: r.Y + r.H/2 + float64(k)}, func() {
				u := t*0.05 + float64(k)*1.7
				x := r.X + r.W*(0.5+0.35*math.Sin(u))
				y := r.Y + r.H*(0.5+0.3*math.Sin(u*1.3+float64(k)))
				goat(dst, x, y)
			})
		}
		for _, q := range []V{{X: a.X + a.W*0.68, Y: a.Y + 90}, {X: a.X + a.W*0.8, Y: a.Y + 120}, {X: a.X + a.W*0.92, Y: a.Y + 80}} {
			q := q
			add(q, func() { hayBale(dst, q.X, q.Y) })
		}
		for k := 0; k < 6; k++ {
			k := k
			q := V{X: a.X + a.W*0.62 + hash2(k, seed, 1)*a.W*0.34, Y: a.Y + a.H*0.25 + hash2(k, seed, 2)*a.H*0.15}
			add(q, func() { hen(dst, q.X, q.Y, t, k) })
		}
	}
	return ps
}
