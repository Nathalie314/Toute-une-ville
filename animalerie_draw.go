package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// L'animalerie (sim/animalerie.go), vue de dessus : à gauche le hall des animaux (sol vert, neuf enclos : aquarium,
// cages, parcs, volière, terrarium), un vendeur à droite de chaque enclos ; une cloison ; à droite l'atelier des
// ateliers habituels (réserve, machines, vitrines) et les rayons des accessoires ; le camion sur la route du haut.

const (
	animOrange = 0xe0803a
	animGreen  = 0x5a9a4a
)

// animalerieGround : le sol des ateliers, puis le hall des animaux et sa cloison.
func (g *game) animalerieGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	g.workshopGround(dst, p, tl, br)
	x0, x1 := 36.0, sim.AnimHallX1
	rect(dst, x0, 146, x1-x0, 1368, rgb(0xe4efd8))
	for x := x0; x < x1; x += 90 {
		for y := 146.0; y < 1514; y += 90 {
			if int(x/90+y/90)%2 == 0 {
				rect(dst, x, y, math.Min(90, x1-x), math.Min(90, 1514-y), rgb(0xd4e6c4))
			}
		}
	}
	// la cloison entre le hall et l'atelier (ouverte en bas : les clients passent)
	slab(dst, x1, 146, sim.AnimShopX0-x1, 900, 4, 10, 0xc9b79a)
	roundRect(dst, x1-150, 1060, 300+sim.AnimShopX0-x1, 40, 10, rgb(animGreen))
	say(dst, "Les animaux", x1-150+(300+sim.AnimShopX0-x1)/2, 1080, 20, true, 0, rgb(0xffffff))
	// la porte des accessoires (31/12 : deux zones, deux portes) et son enseigne
	dx := sim.AnimAccDoorX
	rect(dst, dx-70, 1514, 140, 16, rgb(0xfbf4e8))
	tw := math.Max(280, textWidth(tr.T("ACCESSOIRES"), 24, true)+40)
	roundRect(dst, dx-tw/2, 1518, tw, 34, 8, rgb(animGreen))
	say(dst, "ACCESSOIRES", dx, 1535, 22, true, 0, rgb(0xffffff))
	// des empreintes de pattes sur le sol du hall
	for k := 0; k < 14; k++ {
		px, py := 300+float64(k)*190, 1180+12*math.Sin(float64(k))
		c := rgba(0x9ab88a, 0.55)
		circle(dst, px, py, 9, c)
		for j := 0; j < 3; j++ {
			circle(dst, px-9+float64(j)*9, py-12, 4, c)
		}
	}
}

// animOwnStation : l'animalerie dessine elle-même ses enclos.
func animOwnStation(s *sim.Station) bool { return len(s.ID) > 7 && s.ID[:7] == "enclos_" }

// animalerieDrawables : les enclos et leurs animaux, les vendeurs, le camion.
func (g *game) animalerieDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	a := p.Anim
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	for k, it := range sim.AnimPets {
		s := p.AnimEnclStation(k)
		if s == nil || !s.Built {
			continue
		}
		k, it, s := k, it, s
		r := s.Body
		add(r.C().X, r.Y+r.H, func() {
			animEnclDraw(dst, r, it, s.Stock, t, k)
			sign(dst, r.C().X, r.Y-14, s.Name)
		})
		at := sim.AnimSeller(k)
		if p.AnimSellerOf(k) {
			busy := a.Catch[k] > 0
			add(at.X, at.Y, func() {
				lk := lookFrom(61000 + k*53)
				lk.woman = k%2 == 1
				if lk.woman {
					lk.skirt = 0x3a4a3a
				}
				lk.shirt, lk.pants, lk.apron, lk.badge = animGreen, 0x3a4a3a, animOrange, true
				lk.armsUp = busy && math.Mod(t, 0.6) < 0.3
				face := V{X: -1}
				if busy {
					face = V{Y: 1}
				}
				drawPerson(dst, at, face, 0, false, lk, nil)
			})
		} else {
			add(at.X, at.Y+2000, func() { // (31/12, demande : une bulle, par-dessus tout, au-dessus de la place du vendeur)
				circle(dst, at.X, at.Y, 10, rgba(0x2b2140, 0.25))
				speechBubble(dst, at.X+60, at.Y-50+3*math.Sin(t*2+float64(k)), "Il faut un vendeur", 0xc0392b)
			})
		}
	}
	// le camion de l'animalerie, sur la route du haut, quand il revient de sa tournée en ville
	if a.Truck > 0 {
		x := sim.AnimW - 900
		add(x, 61, func() {
			truckFrom, truckTo = "animalerie", ""
			drawTruck(dst, x, 60, true)
		})
	}
	return ds
}

// animEnclDraw : un enclos vu de dessus, selon l'animal : aquarium, cage, parc, volière, terrarium…
func animEnclDraw(dst *ebiten.Image, r sim.Rect, it sim.Item, n int, t float64, k int) {
	switch it {
	case sim.PoissonRouge:
		roundRect(dst, r.X-6, r.Y-6, r.W+12, r.H+12, 10, rgb(0x6a7a88))
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0x5ab0e0))
		for j := 0; j < 5; j++ {
			ellipse(dst, r.X+40+float64(j)*90, r.Y+r.H-18, 34, 12, rgb(0xd8c48a)) // (le sable)
		}
		for j := 0; j < 4; j++ { // les algues
			bx := r.X + 60 + float64(j)*110
			for s := 0; s < 4; s++ {
				ox := 6 * math.Sin(t*2+float64(s+j))
				line(dst, bx+ox, r.Y+r.H-20-float64(s)*22, bx-ox, r.Y+r.H-42-float64(s)*22, 5, rgb(0x2a8a4a))
			}
		}
		for j := 0; j < 3; j++ { // les bulles
			by := r.Y + r.H - math.Mod(t*40+float64(j)*50, r.H)
			ring(dst, r.X+r.W-40+6*math.Sin(t*3+float64(j)), by, 5, 1.5, rgba(0xffffff, 0.8))
		}
	case sim.Hamster:
		roundRect(dst, r.X-4, r.Y-4, r.W+8, r.H+8, 8, rgb(0x2f8fd0))
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xf0e0b0))
		ring(dst, r.X+r.W-70, r.Y+70, 48, 6, rgb(0x2f8fd0)) // la roue
		for a := 0.0; a < 6.28; a += 0.785 {
			line(dst, r.X+r.W-70, r.Y+70, r.X+r.W-70+46*math.Cos(a+t*2), r.Y+70+46*math.Sin(a+t*2), 2, rgb(0x2f8fd0))
		}
	case sim.CochonInde, sim.LapinNain:
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0x9ad06a))
		for j := 0; j < 20; j++ { // la paille, l'herbe
			x := r.X + 15 + float64((j*97)%int(r.W-30))
			y := r.Y + 15 + float64((j*53)%int(r.H-30))
			line(dst, x, y, x+14, y-6, 3, rgb(0xe8cf6a))
		}
		roundRect(dst, r.X+16, r.Y+16, 90, 60, 10, rgb(0xa0703a)) // la cabane
		ellipse(dst, r.X+61, r.Y+56, 20, 14, rgb(0x4a3020))
	case sim.Perruche, sim.Canari:
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xeaf4f8))
		for j := 0; j < 2; j++ { // les perchoirs
			y := r.Y + 50 + float64(j)*80
			line(dst, r.X+30, y, r.X+r.W-30, y, 6, rgb(0x9a6a3a))
		}
	case sim.Tortue:
		roundRect(dst, r.X-6, r.Y-6, r.W+12, r.H+12, 10, rgb(0x6a5a40))
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xe6cf8a))
		ellipse(dst, r.X+r.W-80, r.Y+50, 50, 30, rgb(0x9a9a92))  // un rocher
		ellipse(dst, r.X+80, r.Y+r.H-40, 55, 24, rgb(0x5ab0e0))  // un bassin
		circle(dst, r.X+r.W-40, r.Y+30, 18, rgba(0xffd84a, 0.6)) // la lampe
	default: // chatons, chiots : un parc avec des coussins
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xf6e6d6))
		ellipse(dst, r.X+70, r.Y+60, 50, 34, rgb(0xd04a6a))
		ellipse(dst, r.X+70, r.Y+60, 36, 22, rgb(0xf08aa0))
		ellipse(dst, r.X+r.W-70, r.Y+r.H-50, 50, 34, rgb(0x4a7ad0))
		ellipse(dst, r.X+r.W-70, r.Y+r.H-50, 36, 22, rgb(0x8ab0f0))
	}
	// les animaux, qui bougent
	for j := 0; j < n; j++ {
		f := float64(j)*1.7 + float64(k)
		sx, sy := 0.5+0.38*math.Sin(t*0.35+f*2.1), 0.5+0.32*math.Sin(t*0.27+f*1.3)
		x, y := r.X+30+sx*(r.W-60), r.Y+28+sy*(r.H-56)
		dir := math.Cos(t*0.35+f*2.1) >= 0
		animPet(dst, it, x, y, 17, t+f, dir)
	}
	// les barreaux, la grille, la vitre
	switch it {
	case sim.PoissonRouge, sim.Tortue:
		rect(dst, r.X, r.Y, r.W, 8, rgba(0xffffff, 0.45))
	case sim.Hamster, sim.Perruche, sim.Canari:
		for x := r.X; x <= r.X+r.W; x += 22 {
			line(dst, x, r.Y, x, r.Y+r.H, 2, rgba(0xb0b8c0, 0.9))
		}
		strokeRect(dst, r.X, r.Y, r.W, r.H, 5, rgb(0x8a929a))
	default:
		strokeRect(dst, r.X, r.Y, r.W, r.H, 7, rgb(0xb08a5a))
		for x := r.X; x <= r.X+r.W; x += 55 {
			circle(dst, x, r.Y, 6, rgb(0x8a6a3a))
			circle(dst, x, r.Y+r.H, 6, rgb(0x8a6a3a))
		}
	}
}

// animPet : un animal, de profil (dir : tourné vers la droite) ; sert aussi d'icône.
func animPet(dst *ebiten.Image, it sim.Item, x, y, r float64, t float64, right bool) {
	d := 1.0
	if !right {
		d = -1
	}
	eye := func(ex, ey float64) { circle(dst, ex, ey, r*0.09, rgb(0x1a1a1a)) }
	switch it {
	case sim.PoissonRouge:
		w := math.Sin(t*8) * 0.25
		polygon(dst, []V{{X: x - d*r*0.6, Y: y}, {X: x - d*r*1.1, Y: y - r*(0.45+w)}, {X: x - d*r*1.1, Y: y + r*(0.45-w)}}, rgb(0xf07a20))
		ellipse(dst, x, y, r*0.75, r*0.45, rgb(0xf58a2a))
		eye(x+d*r*0.4, y-r*0.08)
	case sim.Hamster:
		ellipse(dst, x, y, r*0.75, r*0.55, rgb(0xd8a060))
		ellipse(dst, x, y+r*0.15, r*0.5, r*0.3, rgb(0xf6e2c0))
		circle(dst, x+d*r*0.35, y-r*0.45, r*0.18, rgb(0xe8b8a0))
		eye(x+d*r*0.45, y-r*0.15)
		circle(dst, x+d*r*0.72, y, r*0.08, rgb(0xd06a7a))
	case sim.CochonInde:
		ellipse(dst, x, y, r*0.9, r*0.55, rgb(0xf6f0e8))
		ellipse(dst, x-d*r*0.3, y-r*0.1, r*0.45, r*0.4, rgb(0xb0703a))
		ellipse(dst, x+d*r*0.5, y-r*0.05, r*0.35, r*0.32, rgb(0x6a4a2a))
		eye(x+d*r*0.62, y-r*0.12)
	case sim.LapinNain:
		hop := math.Abs(math.Sin(t*4)) * r * 0.25
		y -= hop
		ellipse(dst, x+d*r*0.35, y-r*0.75, r*0.12, r*0.38, rgb(0xd8d0c8))
		ellipse(dst, x+d*r*0.5, y-r*0.72, r*0.12, r*0.38, rgb(0xe8e0d8))
		ellipse(dst, x, y, r*0.7, r*0.5, rgb(0xe8e0d8))
		circle(dst, x+d*r*0.5, y-r*0.2, r*0.35, rgb(0xe8e0d8))
		circle(dst, x-d*r*0.7, y-r*0.05, r*0.18, rgb(0xffffff))
		eye(x+d*r*0.6, y-r*0.28)
	case sim.Perruche, sim.Canari:
		body, wing := uint32(0x5ac85a), uint32(0x2a8a3a)
		if it == sim.Canari {
			body, wing = 0xf8dc3a, 0xe0b020
		}
		flap := math.Sin(t*14) * r * 0.35
		polygon(dst, []V{{X: x - d*r*0.4, Y: y}, {X: x - d*r*1.1, Y: y + r*0.25}, {X: x - d*r*0.4, Y: y + r*0.25}}, rgb(wing))
		ellipse(dst, x, y, r*0.6, r*0.42, rgb(body))
		polygon(dst, []V{{X: x - d*r*0.2, Y: y - r*0.1}, {X: x + d*r*0.2, Y: y - r*0.1}, {X: x - d*r*0.1, Y: y - r*0.1 - flap}}, rgb(wing))
		circle(dst, x+d*r*0.45, y-r*0.3, r*0.3, rgb(body))
		polygon(dst, []V{{X: x + d*r*0.7, Y: y - r*0.36}, {X: x + d*r*0.95, Y: y - r*0.26}, {X: x + d*r*0.7, Y: y - r*0.18}}, rgb(0xf0a030))
		eye(x+d*r*0.52, y-r*0.36)
	case sim.Tortue:
		ellipse(dst, x+d*r*0.75, y, r*0.25, r*0.2, rgb(0x8ab05a))
		for _, s := range []float64{-1, 1} {
			ellipse(dst, x+r*0.4*s, y+r*0.38, r*0.15, r*0.12, rgb(0x8ab05a))
		}
		ellipse(dst, x, y, r*0.65, r*0.45, rgb(0x6a5a2a))
		for _, s := range []float64{-0.3, 0, 0.3} {
			circle(dst, x+r*s, y-r*0.05, r*0.14, rgb(0x8a7a3a))
		}
		eye(x+d*r*0.85, y-r*0.05)
	case sim.Chaton, sim.Chiot:
		fur, dark := uint32(0xf0a040), uint32(0xc07020)
		if it == sim.Chiot {
			fur, dark = 0xe8d2b0, 0x8a5a3a
		}
		wag := math.Sin(t*9) * r * 0.25
		line(dst, x-d*r*0.6, y-r*0.1, x-d*r*1.0, y-r*0.5+wag, r*0.16, rgb(dark))
		ellipse(dst, x, y, r*0.7, r*0.42, rgb(fur))
		for _, s := range []float64{-0.4, 0.35} {
			line(dst, x+r*s, y+r*0.2, x+r*s, y+r*0.55, r*0.14, rgb(fur))
		}
		hx, hy := x+d*r*0.55, y-r*0.35
		circle(dst, hx, hy, r*0.38, rgb(fur))
		if it == sim.Chaton {
			polygon(dst, []V{{X: hx - r*0.3, Y: hy - r*0.15}, {X: hx - r*0.22, Y: hy - r*0.55}, {X: hx - r*0.02, Y: hy - r*0.3}}, rgb(dark))
			polygon(dst, []V{{X: hx + r*0.3, Y: hy - r*0.15}, {X: hx + r*0.22, Y: hy - r*0.55}, {X: hx + r*0.02, Y: hy - r*0.3}}, rgb(dark))
		} else {
			ellipse(dst, hx-d*r*0.25, hy+r*0.05, r*0.12, r*0.28, rgb(dark))
			circle(dst, hx+d*r*0.38, hy+r*0.05, r*0.08, rgb(0x2a1a1a))
		}
		eye(hx+d*r*0.15, hy-r*0.05)
	}
}

// drawItemAnim : les icônes de l'animalerie (faux si ce n'en est pas une).
func drawItemAnim(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.CroqChien || it > sim.Chiot {
		return false
	}
	if sim.IsPet(it) {
		animPet(dst, it, x, y+r*0.1, r*0.95, 0, true)
		return true
	}
	bag := func(c, band uint32, kib uint32) { // un sac de croquettes, des croquettes devant
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.75}, {X: x + r*0.6, Y: y - r*0.75}, {X: x + r*0.7, Y: y + r*0.8}, {X: x - r*0.7, Y: y + r*0.8}}, rgb(c))
		rect(dst, x-r*0.6, y-r*0.85, r*1.2, r*0.18, rgb(band))
		ellipse(dst, x, y-r*0.05, r*0.38, r*0.3, rgb(0xffffff))
		for k := 0; k < 4; k++ {
			circle(dst, x-r*0.45+float64(k)*r*0.3, y+r*0.6, r*0.12, rgb(kib))
		}
	}
	switch it {
	case sim.CroqChien:
		bag(0xc0392b, 0xf0c040, 0x8a5a2a)
		circle(dst, x, y-r*0.05, r*0.12, rgb(0x6a4a2a)) // une patte
		for k := 0; k < 3; k++ {
			circle(dst, x-r*0.14+float64(k)*r*0.14, y-r*0.22, r*0.06, rgb(0x6a4a2a))
		}
	case sim.CroqChat:
		bag(0x7a4aa0, 0xf0c040, 0xb07a3a)
		polygon(dst, []V{{X: x - r*0.2, Y: y + r*0.05}, {X: x - r*0.12, Y: y - r*0.25}, {X: x, Y: y - r*0.05}}, rgb(0x4a3a5a))
		polygon(dst, []V{{X: x + r*0.2, Y: y + r*0.05}, {X: x + r*0.12, Y: y - r*0.25}, {X: x, Y: y - r*0.05}}, rgb(0x4a3a5a))
	case sim.PateeChat:
		ellipse(dst, x, y+r*0.35, r*0.8, r*0.3, rgb(0x9aa4ae))
		rect(dst, x-r*0.8, y-r*0.25, r*1.6, r*0.6, rgb(0xb8c2cc))
		ellipse(dst, x, y-r*0.25, r*0.8, r*0.3, rgb(0xd8e0e8))
		ellipse(dst, x, y-r*0.25, r*0.62, r*0.2, rgb(0xa0603a))
		rect(dst, x-r*0.8, y-r*0.05, r*1.6, r*0.22, rgb(0x2a8aa0))
	case sim.FriandChien:
		for _, o := range []float64{-0.3, 0.3} { // des os
			cy := y + r*o
			rect(dst, x-r*0.45, cy-r*0.1, r*0.9, r*0.2, rgb(0xe8c890))
			for _, s := range []float64{-1, 1} {
				circle(dst, x+s*r*0.5, cy-r*0.1, r*0.14, rgb(0xe8c890))
				circle(dst, x+s*r*0.5, cy+r*0.1, r*0.14, rgb(0xe8c890))
			}
		}
	case sim.GrainesOiseaux:
		polygon(dst, []V{{X: x - r*0.5, Y: y - r*0.8}, {X: x + r*0.5, Y: y - r*0.8}, {X: x + r*0.6, Y: y + r*0.8}, {X: x - r*0.6, Y: y + r*0.8}}, rgb(0xe8d8a0))
		for k := 0; k < 12; k++ {
			ellipse(dst, x-r*0.4+float64(k%4)*r*0.27, y-r*0.2+float64(k/4)*r*0.3, r*0.08, r*0.05, rgb([]uint32{0x3a3a3a, 0xd0a040, 0x9a6a3a}[k%3]))
		}
		animPet(dst, sim.Canari, x, y-r*0.5, r*0.35, 0, true)
	case sim.GranulesLapin:
		bag(0x5aa04a, 0xf08a2a, 0x9aa04a)
		polygon(dst, []V{{X: x - r*0.1, Y: y - r*0.3}, {X: x + r*0.1, Y: y - r*0.3}, {X: x, Y: y + r*0.2}}, rgb(0xf08a2a)) // une carotte
	case sim.NourPoisson:
		rect(dst, x-r*0.45, y-r*0.5, r*0.9, r*1.3, rgb(0x2a7ad0))
		rect(dst, x-r*0.5, y-r*0.8, r*1.0, r*0.32, rgb(0xf0c040))
		animPet(dst, sim.PoissonRouge, x, y+r*0.15, r*0.38, 0, true)
	case sim.Litiere:
		rect(dst, x-r*0.75, y-r*0.2, r*1.5, r*0.85, rgb(0x9a7ac0))
		rect(dst, x-r*0.65, y-r*0.1, r*1.3, r*0.4, rgb(0xe8dcc0))
		for k := 0; k < 6; k++ {
			circle(dst, x-r*0.5+float64(k)*r*0.2, y-r*0.02, r*0.06, rgb(0xc8b890))
		}
		line(dst, x+r*0.3, y-r*0.8, x+r*0.6, y-r*0.15, r*0.1, rgb(0x6a5a8a)) // la pelle
		ellipse(dst, x+r*0.6, y-r*0.1, r*0.18, r*0.1, rgb(0x6a5a8a))
	case sim.BalleChien:
		circle(dst, x, y, r*0.7, rgb(0xd8e83a))
		line(dst, x-r*0.65, y-r*0.2, x+r*0.65, y-r*0.2, r*0.08, rgb(0xffffff))
		line(dst, x-r*0.65, y+r*0.2, x+r*0.65, y+r*0.2, r*0.08, rgb(0xffffff))
		circle(dst, x-r*0.25, y-r*0.3, r*0.12, rgba(0xffffff, 0.6))
	case sim.CageOiseaux:
		ellipse(dst, x, y-r*0.5, r*0.65, r*0.35, rgb(0xd08a3a))
		for k := -3; k <= 3; k++ {
			line(dst, x+float64(k)*r*0.2, y-r*0.5, x+float64(k)*r*0.2, y+r*0.65, r*0.05, rgb(0xd08a3a))
		}
		rect(dst, x-r*0.7, y+r*0.6, r*1.4, r*0.15, rgb(0xb06a2a))
		ring(dst, x, y-r*0.9, r*0.12, r*0.05, rgb(0xd08a3a))
		animPet(dst, sim.Perruche, x, y+r*0.1, r*0.32, 0, true)
	case sim.PanierChien:
		ellipse(dst, x, y+r*0.1, r*0.85, r*0.6, rgb(0xb07a3a))
		for k := 0; k < 6; k++ {
			line(dst, x-r*0.7+float64(k)*r*0.28, y-r*0.35, x-r*0.7+float64(k)*r*0.28, y+r*0.55, r*0.05, rgb(0x8a5a2a))
		}
		ellipse(dst, x, y, r*0.6, r*0.38, rgb(0xd04a4a))
		ellipse(dst, x, y-r*0.05, r*0.45, r*0.26, rgb(0xf07a7a))
	case sim.ArbreChat:
		rect(dst, x-r*0.75, y+r*0.65, r*1.5, r*0.2, rgb(0xb8a080))
		rect(dst, x-r*0.12, y-r*0.6, r*0.24, r*1.3, rgb(0xd8c49a))
		for k := 0; k < 6; k++ {
			line(dst, x-r*0.12, y-r*0.5+float64(k)*r*0.2, x+r*0.12, y-r*0.42+float64(k)*r*0.2, r*0.04, rgb(0xa08a60))
		}
		roundRect(dst, x-r*0.6, y-r*0.15, r*0.6, r*0.16, r*0.05, rgb(0x8a6aa0))
		roundRect(dst, x, y-r*0.75, r*0.7, r*0.18, r*0.05, rgb(0x8a6aa0))
		circle(dst, x+r*0.45, y+r*0.2, r*0.12, rgb(0xd04a4a)) // une pompon qui pend
		line(dst, x+r*0.45, y-r*0.57, x+r*0.45, y+r*0.1, r*0.03, rgb(0x6a6a6a))
	default:
		return false
	}
	return true
}

// animalerieHint : les conseils de l'animalerie (pas de quai : son camion achète tout en ville).
func (g *game) animalerieHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if len(p.Unlocks) > 0 && !p.Unlocks[0].Done { // (au début : la première machine)
		u := p.Unlocks[0]
		if u.Zone.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
	}
	for k := range sim.AnimPets {
		if s := p.AnimEnclStation(k); s != nil && s.Built && !p.AnimSellerOf(k) {
			for _, sp := range p.Spots {
				if sp.ID == "vendeurs" {
					return tr.F("« {nom} » n'a pas de vendeur : sans lui, l'enclos ne vend rien. Embauche un vendeur.", "nom", tr.T(s.Name)), sp.Zone.C(), true
				}
			}
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Pallet && s.Built && s.Pile == 0 {
			return tr.F("Palette vide : le camion de l'animalerie achète « {p} » en ville toutes les 20 secondes, si un de tes lieux en fabrique.", "p", tr.T(sim.Items[s.Item].Name)), s.Body.C(), true
		}
	}
	return "", V{}, false
}
