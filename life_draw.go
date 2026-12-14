package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// UN PEU DE VIE (7/12, demande : « les policiers et les travailleurs de la prison qui ne font rien
// peuvent aller en pause café, ou bien sifflotent ; les conducteurs des camions peuvent bavarder
// entre eux, aller se boire un café, discuter, ou nettoyer leur camion »).
//
// Tout est du dessin : une journée type, qui se répète, calculée à partir de l'heure (rien n'est
// sauvegardé, rien ne change dans la simulation). Chacun a son poste, d'où il part :
//   - bavarder avec son voisin (ils se retrouvent à mi-chemin) ;
//   - nettoyer son véhicule (une éponge, des bulles, un seau) ;
//   - boire un café : assis dans la salle de pause, ou debout près d'un distributeur ;
//   - le reste du temps, à son poste : il sifflote (ou travaille à son bureau).
// Deux voisins ont la même journée : ils bavardent ensemble, et partent en pause ensemble.

const lifeSpeed = 135.0

// ce qu'il fait
const (
	actHome     = iota // à son poste
	actWalk            // en chemin
	actChat            // il bavarde
	actWash            // il nettoie son véhicule
	actCoffee          // assis dans la salle de pause, une tasse à la main
	actCoffeeUp        // debout près du distributeur, un gobelet à la main
)

// lifePlan : la journée type de quelqu'un.
type lifePlan struct {
	home, homeFace V
	homeT          float64 // le temps à son poste, en plus (les gens de bureau y restent longtemps)
	mateGo         []V     // le chemin vers son voisin (nil : pas de voisin) ; le dernier point : où il bavarde
	mateFace       V
	wash           []V // autour de son véhicule (nil : pas de véhicule)
	washFace       []V
	toSeat         []V // le chemin jusqu'à sa place (la dernière) pour le café
	seatFace       V
	seated         bool
	walkSlot       float64 // le temps d'aller jusqu'au café (le même pour deux voisins)
	phase          float64
}

// lifeState : ce qu'on voit à un instant.
type lifeState struct {
	pos, face V
	moving    bool
	walkT     float64
	act       int
}

type lifeSeg struct {
	dur  float64
	path []V // une marche (au moins 2 points) ; sinon, il reste en path[0]
	face V
	act  int // ce qu'il fait à l'arrivée (ou sur place)
}

func pathLength(ps []V) float64 {
	l := 0.0
	for i := 1; i < len(ps); i++ {
		l += ps[i].Sub(ps[i-1]).Len()
	}
	return l
}

// lifeAlong : le point à la distance d le long du chemin, et la direction.
func lifeAlong(ps []V, d float64) (V, V) {
	for i := 1; i < len(ps); i++ {
		s := ps[i].Sub(ps[i-1])
		l := s.Len()
		if d <= l && l > 0 {
			return ps[i-1].Add(s.Mul(d / l)), s.Mul(1 / l)
		}
		d -= l
	}
	n := len(ps)
	if n >= 2 {
		s := ps[n-1].Sub(ps[n-2])
		if s.Len() > 0 {
			return ps[n-1], s.Mul(1 / s.Len())
		}
	}
	return ps[n-1], V{Y: 1}
}

func reversed(ps []V) []V {
	r := make([]V, len(ps))
	for i := range ps {
		r[len(ps)-1-i] = ps[i]
	}
	return r
}

// segs : la journée, morceau par morceau (même durée totale pour tous ceux qui ont le même walkSlot
// et le même homeT : deux voisins restent ensemble).
func (pl lifePlan) segs() []lifeSeg {
	h := pl.home
	stay := func(d float64, p, f V, act int) lifeSeg { return lifeSeg{dur: d, path: []V{p}, face: f, act: act} }
	walk := func(d float64, ps []V, f V, act int) lifeSeg { return lifeSeg{dur: d, path: ps, face: f, act: act} }
	s := []lifeSeg{stay(25+pl.homeT, h, pl.homeFace, actHome)}
	if len(pl.mateGo) > 0 {
		go1 := append([]V{h}, pl.mateGo...)
		m := go1[len(go1)-1]
		s = append(s, walk(7, go1, pl.mateFace, actChat), stay(22, m, pl.mateFace, actChat), walk(7, reversed(go1), pl.homeFace, actHome))
	} else {
		s = append(s, stay(36, h, pl.homeFace, actHome))
	}
	if len(pl.wash) > 0 {
		s = append(s, walk(9, []V{h, pl.wash[0]}, pl.washFace[0], actWash))
		for i := range pl.wash {
			if i > 0 {
				s = append(s, walk(3, []V{pl.wash[i-1], pl.wash[i]}, pl.washFace[i], actWash))
			}
			s = append(s, stay(10, pl.wash[i], pl.washFace[i], actWash))
		}
		s = append(s, walk(9, []V{pl.wash[len(pl.wash)-1], h}, pl.homeFace, actHome))
	} else {
		s = append(s, stay(9+10+3+10+3+10+9, h, pl.homeFace, actHome))
	}
	if len(pl.toSeat) > 0 {
		go2 := append([]V{h}, pl.toSeat...)
		end := go2[len(go2)-1]
		a := actCoffeeUp
		if pl.seated {
			a = actCoffee
		}
		s = append(s, walk(pl.walkSlot, go2, pl.seatFace, a), stay(35, end, pl.seatFace, a), walk(pl.walkSlot, reversed(go2), pl.homeFace, actHome))
	}
	s = append(s, stay(15, h, pl.homeFace, actHome))
	return s
}

// at : où il est, et ce qu'il fait, à l'instant t.
func (pl lifePlan) at(t float64) lifeState {
	ss := pl.segs()
	tot := 0.0
	for _, s := range ss {
		tot += s.dur
	}
	tt := math.Mod(t+pl.phase, tot)
	if tt < 0 {
		tt += tot
	}
	for _, s := range ss {
		if tt >= s.dur {
			tt -= s.dur
			continue
		}
		if len(s.path) < 2 {
			return lifeState{pos: s.path[0], face: s.face, act: s.act}
		}
		d := tt * lifeSpeed
		l := pathLength(s.path)
		if l/lifeSpeed > s.dur { // (trop loin pour le temps donné : il presse le pas)
			d = tt / s.dur * l
		}
		if d >= l {
			return lifeState{pos: s.path[len(s.path)-1], face: s.face, act: s.act}
		}
		p, f := lifeAlong(s.path, d)
		return lifeState{pos: p, face: f, moving: true, walkT: tt, act: actWalk}
	}
	return lifeState{pos: pl.home, face: pl.homeFace, act: actHome}
}

// lifeSlot : le temps de marche jusqu'au café pour tout un groupe (le plus long chemin, et un peu).
func lifeSlot(ps []lifePlan) float64 {
	m := 0.0
	for _, p := range ps {
		m = math.Max(m, pathLength(append([]V{p.home}, p.toSeat...)))
	}
	return math.Ceil(m/lifeSpeed) + 3
}

// pairUp : deux voisins (i, i+1) ont rendez-vous à mi-chemin, à « gap » l'un de l'autre ; via : un
// détour éventuel (le même y pour les deux : l'allée où ils se retrouvent).
func pairUp(a, b *lifePlan, viaY float64, useVia bool) {
	m := a.home.Add(b.home).Mul(0.5)
	if useVia {
		m.Y = viaY
	}
	d := b.home.Sub(a.home)
	if d.Len() == 0 {
		return
	}
	d = d.Mul(1 / d.Len())
	pa, pb := m.Sub(d.Mul(38)), m.Add(d.Mul(38))
	if useVia {
		a.mateGo = []V{{X: a.home.X, Y: viaY}, pa}
		b.mateGo = []V{{X: b.home.X, Y: viaY}, pb}
	} else {
		a.mateGo, b.mateGo = []V{pa}, []V{pb}
	}
	a.mateFace, b.mateFace = d, d.Mul(-1)
}

// drawLifer : quelqu'un, selon ce qu'il fait.
func drawLifer(dst *ebiten.Image, st lifeState, lk look, t float64, idx int, whistle bool) {
	ph := t + float64(idx)*1.37
	x, y := st.pos.X, st.pos.Y
	switch st.act {
	case actWalk:
		drawPerson(dst, st.pos, st.face, st.walkT, true, lk, nil)
	case actChat:
		drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
		if math.Mod(ph*0.45+float64(idx%2)*0.5, 1) < 0.5 { // (chacun son tour)
			chatBubble(dst, x, y, ph)
		}
	case actWash:
		drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
		drawWashing(dst, st.pos, st.face, ph)
	case actCoffee:
		lk.sit, lk.stool = true, true
		drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
		drawCup(dst, x+18, y-38, ph)
		if math.Mod(ph*0.3, 1) < 0.3 {
			chatBubble(dst, x, y+12, ph)
		}
	case actCoffeeUp:
		drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
		drawCup(dst, x+18, y-52, ph)
	default: // à son poste : il sifflote (pas tout le temps)
		if whistle && math.Mod(ph, 14) < 8 {
			lk.mouth = 2
			drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
			drawNotes(dst, x, y, ph)
		} else {
			drawPerson(dst, st.pos, st.face, 0, false, lk, nil)
		}
	}
}

// chatBubble : une bulle de bavardage, ses trois points qui s'animent.
func chatBubble(dst *ebiten.Image, x, y, ph float64) {
	bx, by := x+26, y-150
	roundRect(dst, bx-30, by-18, 60, 36, 14, rgba(0xffffff, 0.95))
	polygon(dst, []V{{X: bx - 18, Y: by + 14}, {X: bx - 4, Y: by + 14}, {X: bx - 22, Y: by + 30}}, rgba(0xffffff, 0.95))
	for i := 0; i < 3; i++ {
		k := math.Sin(ph*6 - float64(i)*0.9)
		circle(dst, bx-14+float64(i)*14, by-k*3, 4.2, rgb(0x5a5a6a))
	}
}

// drawCup : une tasse de café fumante.
func drawCup(dst *ebiten.Image, x, y, ph float64) {
	roundRect(dst, x-7, y-6, 14, 13, 3, rgb(0xf4f1ea))
	rect(dst, x-6, y-5, 12, 3, rgb(0x6b3f22))
	for i := 0; i < 2; i++ {
		k := math.Mod(ph*0.7+float64(i)*0.5, 1)
		circle(dst, x-3+float64(i)*6+math.Sin(k*8)*3, y-12-k*22, 2.5+k*2, rgba(0xffffff, 0.6*(1-k)))
	}
}

// drawWashing : l'éponge qui frotte le véhicule, les bulles, le seau.
func drawWashing(dst *ebiten.Image, pos, face V, ph float64) {
	a := ph * 5
	sx := pos.X + face.X*34 + math.Cos(a)*10
	sy := pos.Y - 52 + face.Y*20 + math.Sin(a)*8
	roundRect(dst, sx-9, sy-6, 18, 12, 4, rgb(0xf2d23c))
	for i := 0; i < 6; i++ {
		k := math.Mod(ph*0.5+float64(i)/6, 1)
		bx := pos.X + face.X*40 + math.Sin(float64(i)*2.3)*22
		by := pos.Y - 50 + face.Y*24 - k*46
		ring(dst, bx, by, 3+k*4, 1.4, rgba(0xffffff, 0.85*(1-k)))
	}
	bx, by := pos.X-face.Y*30-face.X*14+24, pos.Y+6 // le seau, à côté
	polygon(dst, []V{{X: bx - 13, Y: by - 22}, {X: bx + 13, Y: by - 22}, {X: bx + 10, Y: by}, {X: bx - 10, Y: by}}, rgb(0x3b7dd8))
	ellipse(dst, bx, by-22, 13, 4, rgb(0xcfe8f7))
}

// ---------------------------------------------------------------- la salle de pause

// breakSeats : les places assises autour des tables de la salle de pause (et le sens où l'on regarde).
func breakSeats(r sim.Rect) (seats, faces []V) {
	for _, tc := range breakTables(r) {
		seats = append(seats, V{X: tc.X - 78, Y: tc.Y + 14}, V{X: tc.X + 78, Y: tc.Y + 14}, V{X: tc.X, Y: tc.Y - 40})
		faces = append(faces, V{X: 1}, V{X: -1}, V{Y: 1})
	}
	return
}

// breakTables : les tables rondes (deux).
func breakTables(r sim.Rect) []V {
	if r.H < 600 { // (une pièce basse : les deux tables côte à côte)
		return []V{{X: r.X + r.W*0.3, Y: r.Y + r.H*0.6}, {X: r.X + r.W*0.72, Y: r.Y + r.H*0.6}}
	}
	return []V{{X: r.X + r.W*0.32, Y: r.Y + r.H*0.36}, {X: r.X + r.W*0.68, Y: r.Y + r.H*0.6}}
}

// breakDoor : l'entrée de la salle de pause, vue de l'intérieur (côté gauche ou en haut).
func breakFloor(dst *ebiten.Image, r sim.Rect) { breakFloorL(dst, r, "SALLE DE PAUSE") }

// breakFloorL : le sol d'une salle de pause, avec son nom.
func breakFloorL(dst *ebiten.Image, r sim.Rect, name string) {
	rect(dst, r.X, r.Y, r.W, r.H, rgb(0xe6d3b3)) // du parquet clair
	for y := r.Y; y < r.Y+r.H; y += 40 {
		rect(dst, r.X, y, r.W, 2, rgba(0xa88a5c, 0.3))
	}
	roundRect(dst, r.X+r.W*0.12, r.Y+r.H*0.22, r.W*0.76, r.H*0.6, 30, rgba(0xc8553d, 0.18)) // un grand tapis
	say(dst, name, r.C().X, r.Y+r.H-24, 20, true, 0, rgba(0x5a3a1a, 0.7))
}

// breakFurniture : le comptoir (la machine à café qui fume, l'évier, le micro-ondes), le frigo, les
// tables et leurs chaises, une plante, un canapé (si la pièce est haute).
func breakFurniture(dst *ebiten.Image, r sim.Rect, t float64, add func(x, y float64, fn func())) {
	breakFurnitureT(dst, r, breakTables(r), t, add)
}

// breakFurnitureT : la même, avec ses tables (l'hôpital en a plus de deux).
func breakFurnitureT(dst *ebiten.Image, r sim.Rect, tables []V, t float64, add func(x, y float64, fn func())) {
	// le comptoir, contre le mur du haut
	cx0, cw := r.X+110, r.W-250 // (à gauche, l'entrée de la prison)
	add(r.C().X, r.Y+90, func() {
		roundRect(dst, cx0, r.Y+18, cw, 64, 8, rgb(0x8a6a4a))
		rect(dst, cx0, r.Y+18, cw, 10, rgb(0xb89a74))
		// la machine à café
		mx := cx0 + 30
		roundRect(dst, mx, r.Y-6, 54, 66, 6, rgb(0x2b2b33))
		rect(dst, mx+8, r.Y+4, 38, 14, rgb(0x5fae8a))
		roundRect(dst, mx+18, r.Y+36, 18, 16, 3, rgb(0xf4f1ea))
		for i := 0; i < 2; i++ {
			k := math.Mod(t*0.6+float64(i)*0.5, 1)
			circle(dst, mx+27+math.Sin(k*7)*4, r.Y+28-k*40, 4+k*4, rgba(0xffffff, 0.5*(1-k)))
		}
		// l'évier
		roundRect(dst, mx+90, r.Y+30, 70, 40, 6, rgb(0xc9ced4))
		rect(dst, mx+122, r.Y+20, 6, 16, rgb(0x9aa0a8))
		// le micro-ondes
		roundRect(dst, mx+190, r.Y+2, 80, 50, 6, rgb(0xe8eaee))
		rect(dst, mx+198, r.Y+10, 50, 34, rgb(0x2b3a4a))
		// des tasses
		for i := 0; i < 3; i++ {
			roundRect(dst, mx+290+float64(i)*22, r.Y+40, 14, 14, 3, rgb([]uint32{0xd9342b, 0x3b7dd8, 0xf5c518}[i]))
		}
	})
	// le frigo, dans le coin
	fx := r.X + r.W - 120
	add(fx+45, r.Y+150, func() {
		roundRect(dst, fx, r.Y+14, 90, 130, 8, rgb(0xf4f4f4))
		rect(dst, fx, r.Y+60, 90, 3, rgb(0xc9ced4))
		rect(dst, fx+72, r.Y+28, 5, 22, rgb(0x9aa0a8))
		rect(dst, fx+72, r.Y+74, 5, 40, rgb(0x9aa0a8))
	})
	// les tables rondes et leurs chaises
	var seats []V
	for _, tc := range tables {
		seats = append(seats, V{X: tc.X - 78, Y: tc.Y + 14}, V{X: tc.X + 78, Y: tc.Y + 14}, V{X: tc.X, Y: tc.Y - 40})
	}
	for _, s := range seats {
		s := s
		add(s.X, s.Y-1, func() {
			roundRect(dst, s.X-22, s.Y-34, 44, 30, 6, rgb(0x6a8caf))
			roundRect(dst, s.X-22, s.Y-48, 44, 14, 5, rgb(0x4f7090))
		})
	}
	for _, tc := range tables {
		tc := tc
		add(tc.X, tc.Y+30, func() {
			ellipse(dst, tc.X+4, tc.Y+30, 54, 14, rgba(0x000000, 0.18))
			rect(dst, tc.X-4, tc.Y, 8, 30, rgb(0x6b4a2b))
			ellipse(dst, tc.X, tc.Y, 58, 32, rgb(0xb07a48))
			ellipse(dst, tc.X, tc.Y-3, 52, 27, rgb(0xc98f58))
			roundRect(dst, tc.X+10, tc.Y-12, 12, 12, 3, rgb(0xf4f1ea)) // une tasse oubliée
			circle(dst, tc.X-16, tc.Y-4, 8, rgb(0xd9a441))             // une assiette de biscuits
			circle(dst, tc.X-16, tc.Y-4, 4, rgb(0xa0672f))
		})
	}
	// une plante
	px, py := r.X+50, r.Y+r.H-60
	if r.H < 600 {
		px, py = r.X+r.W-50, r.Y+r.H-50
	}
	add(px, py, func() {
		roundRect(dst, px-18, py-36, 36, 36, 6, rgb(0xa0522d))
		circle(dst, px, py-56, 26, rgb(0x3f8f3a))
		circle(dst, px-10, py-70, 16, rgb(0x52a84a))
	})
	if r.H >= 600 { // un canapé et sa table basse, en bas à droite
		sx, sy := r.X+r.W-260, r.Y+r.H-110
		add(sx+110, sy+40, func() {
			roundRect(dst, sx, sy-20, 220, 60, 14, rgb(0x7a4a8a))
			roundRect(dst, sx+12, sy-6, 94, 40, 10, rgb(0x9a64ac))
			roundRect(dst, sx+114, sy-6, 94, 40, 10, rgb(0x9a64ac))
			roundRect(dst, sx+40, sy-110, 140, 50, 8, rgb(0x8a6a4a)) // la table basse
			rect(dst, sx+60, sy-100, 40, 26, rgb(0xe8d9b5))          // un magazine
		})
	}
}

// vendingMachine : un distributeur de boissons chaudes (sur les parkings, pour les chauffeurs).
func vendingMachine(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x+4, y+4, 44, 10, rgba(0x000000, 0.2))
	roundRect(dst, x-38, y-120, 76, 124, 8, rgb(0x8a2f2a))
	rect(dst, x-30, y-110, 44, 70, rgb(0x2b2b33))
	for i := 0; i < 3; i++ { // des gobelets à travers la vitre
		roundRect(dst, x-26+float64(i)*14, y-70, 10, 14, 2, rgb(0xf4f1ea))
	}
	rect(dst, x+20, y-110, 10, 60, rgb(0xc9ced4)) // les boutons
	for i := 0; i < 4; i++ {
		circle(dst, x+25, y-102+float64(i)*14, 3, rgb(0xf5c518))
	}
	roundRect(dst, x-20, y-30, 40, 22, 4, rgb(0x1b1b22)) // la trappe
	k := math.Mod(t*0.6, 1)
	circle(dst, x, y-44-k*30, 4+k*3, rgba(0xffffff, 0.45*(1-k)))
}
