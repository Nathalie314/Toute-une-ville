package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La clinique vétérinaire (sim/veto.go), vue de dessus : à gauche la clinique (carrelage bleu clair) : en haut ses
// quatorze salles, en bas l'accueil, ses armoires, la salle d'attente, puis le laboratoire ; une cloison ; à droite
// le toilettage (carrelage rose) et ses douze postes. Le camion sur la route du haut.

const (
	vetBlue  = 0x2f8ab0
	vetPink  = 0xe06a9a
	vetGreen = 0x3aa07a
)

// vetGround : le bâtiment, les sols, les salles (murs, meubles), les chaises, les portes et leurs enseignes.
func (g *game) vetGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	rect(dst, tl.X-10, 10, br.X-tl.X+20, 100, rgb(0x6b6f74))
	road(dst, tl, br, sim.RoadY)
	slab(dst, 20, 130, p.W-100, 1400, 6, 16, 0x8a8478)
	tiles := func(x0, x1, y0, y1 float64, floor, tile uint32, s float64) {
		rect(dst, x0, y0, x1-x0, y1-y0, rgb(floor))
		for x := x0; x < x1; x += s {
			for y := y0; y < y1; y += s {
				if int((x-x0)/s+(y-y0)/s)%2 == 0 {
					rect(dst, x, y, math.Min(s, x1-x), math.Min(s, y1-y), rgb(tile))
				}
			}
		}
	}
	tiles(36, sim.VetWallX, 146, 1514, 0xf4f9fc, 0xe2eef5, 70)
	tiles(sim.VetWallX+20, p.W-96, 146, 1514, 0xfdf4f7, 0xf6e0e9, 70)
	tiles(sim.VetLabX0, sim.VetWallX-30, 650, 1330, 0xeceff1, 0xdfe4e7, 60) // le laboratoire
	say(dst, "LABORATOIRE", (sim.VetLabX0+sim.VetWallX)/2, 668, 18, true, 0, rgba(0x4a5a64, 0.6))
	// la cloison entre la clinique et le toilettage
	slab(dst, sim.VetWallX, 146, 20, 1368, 3, 8, 0xc9c3b8)
	// le couloir des salles
	rect(dst, 36, sim.VetLaneY-70, sim.VetWallX-36, 140, rgba(0xbcd8e6, 0.35))
	// les salles et les postes
	for i, r := range sim.VetRooms {
		g.vetRoomGround(dst, p, i, r)
	}
	// les chaises des salles d'attente
	for z := 1; z <= 2; z++ {
		col := uint32(vetBlue)
		if z == 2 {
			col = vetPink
		}
		for i := 0; i < sim.VetChairs(z); i++ {
			c := sim.VetChair(z, i)
			roundRect(dst, c.X-26, c.Y-34, 52, 16, 5, rgb(shade32(col, 0.75)))
			roundRect(dst, c.X-24, c.Y-20, 48, 34, 6, rgb(col))
		}
		ch := sim.VetChair(z, 0)
		say(dst, "Salle d'attente", ch.X+300, ch.Y-70, 17, true, 0, rgba(0x4a5a64, 0.6))
	}
	// la devanture, ses deux portes et leurs enseignes
	rect(dst, 20, 1514, sim.VetDoor1-90, 16, rgb(0x6f6a62))
	rect(dst, sim.VetDoor1+90, 1514, sim.VetDoor2-sim.VetDoor1-180, 16, rgb(0x6f6a62))
	rect(dst, sim.VetDoor2+90, 1514, p.W-100-sim.VetDoor2-70, 16, rgb(0x6f6a62))
	for z, t := range []string{"CLINIQUE VÉTÉRINAIRE", "TOILETTAGE"} {
		dx := sim.VetDoorX(z + 1)
		col := uint32(vetBlue)
		if z == 1 {
			col = vetPink
		}
		tw := math.Max(280, textWidth(tr.T(t), 24, true)+40)
		roundRect(dst, dx-tw/2, 1518, tw, 34, 8, rgb(col))
		say(dst, t, dx, 1535, 22, true, 0, rgb(0xffffff))
	}
	// une croix verte et des empreintes de pattes près de l'entrée
	vetCross(dst, sim.VetDoor1-300, 1450, 22)
	for k := 0; k < 8; k++ {
		px, py := 5200+float64(k)*190, 1440+10*math.Sin(float64(k))
		c := rgba(0xd8a0b8, 0.55)
		circle(dst, px, py, 9, c)
		for j := 0; j < 3; j++ {
			circle(dst, px-9+float64(j)*9, py-12, 4, c)
		}
	}
}

// vetCross : la croix verte des soins.
func vetCross(dst *ebiten.Image, x, y, r float64) {
	rect(dst, x-r*0.33, y-r, r*0.66, 2*r, rgb(vetGreen))
	rect(dst, x-r, y-r*0.33, 2*r, r*0.66, rgb(vetGreen))
}

// vetRoomGround : une salle (ou un poste) : son sol, ses murs, ses meubles ; pâle tant qu'elle n'est pas achetée.
func (g *game) vetRoomGround(dst *ebiten.Image, p *sim.Place, i int, r sim.VetRoom) {
	b := r.R
	built := p.VetBuilt(i)
	floor := uint32(0xffffff)
	switch r.Kind {
	case sim.VkBloc:
		floor = 0xd8efe6
	case sim.VkRadio:
		floor = 0xe4e8f0
	case sim.VkChenil:
		floor = 0xf3eadb
	}
	if r.Zone == 2 {
		floor = 0xfff8fb
	}
	if !built {
		roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgba(0xffffff, 0.35))
		for x := b.X; x < b.X+b.W; x += 24 {
			rect(dst, x, b.Y, 12, 3, rgba(0x8a9aa4, 0.6))
			rect(dst, x, b.Y+b.H-3, 12, 3, rgba(0x8a9aa4, 0.6))
		}
		return
	}
	rect(dst, b.X, b.Y, b.W, b.H, rgb(floor))
	wall := rgb(0x9aa6ae)
	if r.Zone == 1 {
		rect(dst, b.X-6, b.Y-6, b.W+12, 8, wall)
		rect(dst, b.X-6, b.Y-6, 8, b.H+12, wall)
		rect(dst, b.X+b.W-2, b.Y-6, 8, b.H+12, wall)
		d := sim.VetRoomDoor(r)
		rect(dst, b.X-6, b.Y+b.H-2, d.X-50-b.X+6, 8, wall)
		rect(dst, d.X+50, b.Y+b.H-2, b.X+b.W+6-d.X-50, 8, wall)
	} else {
		roundRect(dst, b.X-4, b.Y-4, b.W+8, b.H+8, 12, rgba(0xe06a9a, 0.25))
		rect(dst, b.X, b.Y, b.W, b.H, rgb(floor))
	}
	t := sim.VetRoomTable(r)
	steel := func(w, h float64) {
		ellipse(dst, t.X, t.Y+h/2+6, w*0.55, 8, rgba(0x000000, 0.15))
		roundRect(dst, t.X-w/2, t.Y-h/2, w, h, 8, rgb(0xb8c4cc))
		roundRect(dst, t.X-w/2+5, t.Y-h/2+5, w-10, h-10, 6, rgb(0xdde6ec))
	}
	switch r.Kind {
	case sim.VkConsult:
		steel(130, 70)
		roundRect(dst, b.X+14, b.Y+14, 70, 40, 5, rgb(0xc9a77a)) // le bureau, l'écran
		roundRect(dst, b.X+30, b.Y+20, 36, 24, 3, rgb(0x3a4a5a))
		vetCross(dst, b.X+b.W-40, b.Y+30, 12)
	case sim.VkRadio:
		steel(140, 76)
		roundRect(dst, t.X-30, t.Y-90, 60, 40, 8, rgb(0x6a7a8a)) // la tête de la radio
		rect(dst, t.X-6, t.Y-130, 12, 44, rgb(0x6a7a8a))
		roundRect(dst, b.X+16, b.Y+16, 80, 56, 5, rgb(0x1a2430)) // le négatoscope : des os
		line(dst, b.X+40, b.Y+30, b.X+70, b.Y+58, 4, rgb(0xeef4f8))
		circle(dst, b.X+40, b.Y+30, 5, rgb(0xeef4f8))
		circle(dst, b.X+70, b.Y+58, 5, rgb(0xeef4f8))
	case sim.VkEcho:
		steel(130, 70)
		roundRect(dst, b.X+16, b.Y+16, 80, 60, 6, rgb(0x2a2a34)) // l'écran : un cône gris
		polygon(dst, []V{{X: b.X + 56, Y: b.Y + 24}, {X: b.X + 30, Y: b.Y + 68}, {X: b.X + 82, Y: b.Y + 68}}, rgb(0x8a8a94))
	case sim.VkBloc:
		steel(150, 80)
		circle(dst, t.X, t.Y-6, 46, rgba(0xfffbe0, 0.35)) // la grande lampe
		circle(dst, t.X, t.Y-6, 22, rgba(0xfff3b0, 0.6))
		roundRect(dst, b.X+16, b.Y+16, 60, 40, 5, rgb(0x9aa6ae)) // le chariot des instruments
		for k := 0; k < 3; k++ {
			rect(dst, b.X+24+float64(k)*16, b.Y+24, 4, 24, rgb(0xeef4f8))
		}
	case sim.VkChenil:
		for s := 0; s < 3; s++ {
			cx := b.X + 50 + float64(s)*100
			roundRect(dst, cx-40, b.Y+30, 80, 70, 6, rgb(0xe8d6b8))
			for k := 0; k < 5; k++ {
				rect(dst, cx-36+float64(k)*18, b.Y+30, 3, 70, rgb(0x8a8a94))
			}
		}
	case sim.VkBain:
		roundRect(dst, t.X-75, t.Y-45, 150, 90, 30, rgb(0xf0f4f8))
		roundRect(dst, t.X-63, t.Y-33, 126, 66, 24, rgb(0x9ad4ee))
		for k := 0; k < 6; k++ {
			circle(dst, t.X-50+float64(k)*20, t.Y-20+8*math.Sin(g.t*2+float64(k)), 7, rgba(0xffffff, 0.8))
		}
	case sim.VkSechage:
		steel(130, 70)
		rect(dst, t.X+60, t.Y-80, 8, 70, rgb(0x6a6a74)) // le séchoir
		roundRect(dst, t.X+30, t.Y-96, 60, 26, 10, rgb(0xe06a9a))
	case sim.VkTonte:
		steel(130, 70)
		roundRect(dst, t.X+50, t.Y-20, 30, 12, 4, rgb(0x3a3a44)) // la tondeuse
	case sim.VkGriffes:
		roundRect(dst, t.X-50, t.Y-30, 100, 60, 10, rgb(0xd8c0d0))
	}
	sign(dst, b.C().X, b.Y-12, tr.F("{nom} n° {n}", "nom", tr.T(sim.VetKinds[r.Kind].Name), "n", itoa(r.N+1)))
}

// vetStaffLook : la tenue d'un employé (blouse blanche, tenue verte du bloc, tablier rose du toilettage).
func vetStaffLook(k, n int) look {
	lk := lookFrom(71000 + n*53 + k*7)
	lk.woman = (n+k)%2 == 1
	lk.skirt = 0
	lk.badge = true
	switch {
	case k == sim.VkBloc:
		lk.shirt, lk.pants, lk.hat, lk.hatC = 0x5aa58a, 0x5aa58a, 6, 0x5aa58a
	case k >= sim.VkBain:
		lk.woman, lk.long = true, true
		lk.shirt, lk.pants, lk.apron = 0xffffff, 0x6a4a6a, vetPink
	default:
		lk.shirt, lk.pants = 0xffffff, 0x2f6a8a
	}
	return lk
}

// vetDrawables : les employés des salles, les clients et leurs animaux, le camion.
func (g *game) vetDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	v := p.Vet
	t := g.t
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	for i, r := range sim.VetRooms {
		if !p.VetBuilt(i) {
			continue
		}
		i, r := i, r
		at := sim.VetRoomStaff(r)
		if p.VetHired(i) {
			busy := v.Work[i] > 0
			add(at.X, at.Y, func() {
				lk := vetStaffLook(r.Kind, i)
				if theftPlace == p.ID {
					lk.armsUp = true
				} else {
					lk.armsUp = busy && math.Mod(t+float64(i), 1.2) < 0.4
				}
				face := V{X: -1, Y: 0.4}
				drawPerson(dst, at, face, 0, false, lk, nil)
			})
		} else {
			add(at.X, at.Y, func() {
				roundRect(dst, at.X-60, at.Y-14, 120, 28, 8, rgba(0x2b2140, 0.55))
				say(dst, "Sans employé", at.X, at.Y, 14, true, 0, rgb(0xffffff))
			})
		}
	}
	for _, c := range v.Clients {
		if !c.Visible() {
			continue
		}
		c := c
		add(c.Pos.X, c.Pos.Y, func() {
			lk := lookFrom(c.Look)
			lk.woman = c.Look%3 != 0
			if !lk.woman {
				lk.skirt = 0
			}
			seated := c.Seated()
			lk.stool = seated
			drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, nil)
			if c.InRoom() && c.Room >= 0 {
				return // (l'animal est sur la table : dessiné plus bas)
			}
			right := c.Face.X >= 0
			px, py := c.Pos.X+30, c.Pos.Y-50
			if seated {
				px, py = c.Pos.X+38, c.Pos.Y-8
			}
			animPet(dst, c.Pet, px, py, 16, t*0.3, right)
			if c.Groomed {
				vetSparkle(dst, px, py-18, t)
			}
		})
		if c.InRoom() && c.Room >= 0 {
			r := sim.VetRooms[c.Room]
			tp := sim.VetRoomTable(r)
			if r.Kind == sim.VkChenil {
				tp = V{X: r.R.X + 50 + float64(c.Slot)*100, Y: r.R.Y + 66}
			}
			add(tp.X, tp.Y+30, func() {
				sz := 22.0
				if r.Kind == sim.VkChenil {
					sz = 18
				}
				animPet(dst, c.Pet, tp.X, tp.Y, sz, t*0.5, true)
				if r.Kind == sim.VkBain {
					for k := 0; k < 4; k++ {
						circle(dst, tp.X-20+float64(k)*13, tp.Y-14+4*math.Sin(t*3+float64(k)), 5, rgba(0xffffff, 0.9))
					}
				}
				if r.Kind == sim.VkChenil && math.Mod(t+float64(c.Slot), 2) < 1.2 {
					say(dst, "z", tp.X+20, tp.Y-26, 18, true, 0, rgba(0x4a5a8a, 0.8))
				}
			})
		}
	}
	if v.Truck > 0 {
		x := sim.VetW - 900
		add(x, 61, func() {
			truckFrom, truckTo = "veto", ""
			drawTruck(dst, x, 60, true)
		})
	}
	return ds
}

// vetSparkle : l'animal sort du bain : il brille.
func vetSparkle(dst *ebiten.Image, x, y, t float64) {
	for k := 0; k < 3; k++ {
		a := t*2 + float64(k)*2.1
		sx, sy := x+16*math.Cos(a), y+8*math.Sin(a)
		polygon(dst, []V{{X: sx, Y: sy - 6}, {X: sx + 2, Y: sy}, {X: sx, Y: sy + 6}, {X: sx - 2, Y: sy}}, rgba(0xfff3b0, 0.9))
	}
}

// drawItemVet : les remèdes de la clinique (flacons, tubes, seringue).
func drawItemVet(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.VetVaccin || it > sim.VetAntidouleur {
		return false
	}
	bottle := func(c, cap uint32) {
		roundRect(dst, x-r*0.45, y-r*0.5, r*0.9, r*1.2, r*0.2, rgb(c))
		rect(dst, x-r*0.22, y-r*0.85, r*0.44, r*0.38, rgb(cap))
		roundRect(dst, x-r*0.32, y-r*0.15, r*0.64, r*0.45, r*0.1, rgb(0xffffff))
		circle(dst, x, y+r*0.08, r*0.12, rgb(c))
	}
	tube := func(c uint32) {
		polygon(dst, []V{{X: x - r*0.7, Y: y - r*0.35}, {X: x + r*0.5, Y: y - r*0.35}, {X: x + r*0.5, Y: y + r*0.35}, {X: x - r*0.7, Y: y + r*0.35}}, rgb(0xf4f4f4))
		rect(dst, x+r*0.5, y-r*0.18, r*0.3, r*0.36, rgb(c))
		rect(dst, x-r*0.4, y-r*0.35, r*0.5, r*0.7, rgb(c))
	}
	switch it {
	case sim.VetVaccin: // une seringue
		rect(dst, x-r*0.75, y-r*0.18, r*1.1, r*0.36, rgb(0xe8f4fb))
		rect(dst, x-r*0.55, y-r*0.18, r*0.6, r*0.36, rgb(0x6ac0e8))
		rect(dst, x+r*0.35, y-r*0.05, r*0.5, r*0.1, rgb(0x9aa6ae))
		rect(dst, x-r*0.9, y-r*0.3, r*0.15, r*0.6, rgb(0x9aa6ae))
	case sim.VetAntipuces:
		bottle(0x5aa04a, 0xf0c040)
	case sim.VetVermifuge:
		bottle(0xd08a2a, 0xffffff)
	case sim.VetPommade:
		tube(0xe0a030)
	case sim.VetDigestif:
		bottle(0x8a6ac0, 0xffffff)
	case sim.VetAntidouleur:
		tube(0xc03a3a)
	}
	return true
}

// vetHint : les conseils de la clinique.
func (g *game) vetHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if len(p.Unlocks) > 0 && !p.Unlocks[0].Done { // (au début : la première salle de consultation)
		u := p.Unlocks[0]
		if u.Zone.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
	}
	for i, r := range sim.VetRooms {
		if p.VetBuilt(i) && !p.VetHired(i) {
			for _, sp := range p.Spots {
				if sp.ID == sim.VetKinds[r.Kind].Staff && p.SpotVisible(sp) {
					return tr.F("« {nom} » n'a pas d'employé : embauche-le, ou tiens-toi à sa place, à droite dans la salle.", "nom", tr.T(sim.VetKinds[r.Kind].Name)), sp.Zone.C(), true
				}
			}
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Pallet && s.Built && s.Pile == 0 {
			return tr.F("Réserve vide : le camion de la clinique achète « {p} » en ville toutes les 20 secondes, si un de tes lieux en fabrique.", "p", tr.T(sim.Items[s.Item].Name)), s.Body.C(), true
		}
	}
	return "", V{}, false
}
