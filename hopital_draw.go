package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// L'hôpital (16/12) : en haut, les bureaux des spécialistes puis la radio, le scanner, l'IRM ; au
// milieu, le grand couloir ; en bas, la direction, le hall (l'accueil, la salle d'attente), la
// réserve des médicaments, la prise de sang et son laboratoire, le ménage, les blocs opératoires
// et les salles d'accouchement. Les patients arrivent en ambulance.

const hopRed = 0xe74c3c

// hopNurseLook : un infirmier (tenue bleu ciel).
func hopNurseLook(i int) look {
	lk := lookFrom(5300 + i*37)
	lk.shirt, lk.pants, lk.badge = 0x8fc3e8, 0x8fc3e8, true
	lk.woman = i%2 == 0
	lk.long = lk.woman
	lk.skirt = 0
	return lk
}

// hopCoatLook : un médecin (blouse blanche) ; surg : en tenue de bloc (vert, charlotte).
func hopCoatLook(n int, surg bool) look {
	lk := lookFrom(5500 + n*53)
	lk.shirt, lk.pants, lk.badge = 0xfbfbfb, 0x3a4a5a, true
	lk.skirt = 0
	if surg {
		lk.shirt, lk.pants, lk.hat = 0x3a9a7a, 0x3a9a7a, 6
	}
	return lk
}

// hopTechLook : un manipulateur, un préleveur, le laborantin (blouse blanche, pantalon bleu).
func hopTechLook(n int) look {
	lk := lookFrom(5700 + n*41)
	lk.shirt, lk.pants, lk.skirt = 0xf4f8fb, 0x2f6aa8, 0
	return lk
}

// hopCleanLook : le ménage (blouse violette).
func hopCleanLook(i int) look {
	lk := lookFrom(5900 + i*29)
	lk.shirt, lk.pants, lk.skirt = 0x8e6bbf, 0x4a3a6a, 0
	return lk
}

// hopRoomName : le nom peint au sol de chaque salle du bas.
var hopRoomName = map[string]string{"direction": "DIRECTEUR", "hall": "ACCUEIL", "reserve": "RÉSERVE", "sang": "PRISE DE SANG",
	"menage": "MÉNAGE", "bloc_1": "BLOC 1", "bloc_2": "BLOC 2", "accouch_1": "MATERNITÉ 1", "accouch_2": "MATERNITÉ 2",
	"radiot_1": "RADIOTHÉRAPIE 1", "radiot_2": "RADIOTHÉRAPIE 2"}

func (g *game) hopitalGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	gs := g.sim
	road(dst, tl, br, sim.RoadY)
	bx, by, bw, bh := sim.HopBldX, sim.HopBldY, sim.HopBldW, sim.HopBldH
	dx := sim.HopDoorX()
	rect(dst, dx-100, by+bh, 200, sim.RoadY-16-by-bh, rgb(0xd6d2c8))
	ws := sim.HopWingSlots() // (18/12 : l'aile des chambres, au-dessus, juste de sa largeur)
	wx0, wx1 := ws[0].X-60, ws[len(ws)/2-1].X+ws[0].W+60
	slab(dst, wx0, sim.HopWingY, wx1-wx0, by-sim.HopWingY+40, 8, 16, 0xc8d0d8)
	slab(dst, bx, by, bw, bh, 8, 16, 0xc8d0d8)
	g.hopWingGround(dst, p)
	// le couloir
	rect(dst, bx+40, sim.HopCorY, bw-80, sim.HopCorH, rgb(0xdfe7ee))
	for x := bx + 40; x < bx+bw-40; x += 90 {
		rect(dst, x, sim.HopMidY-3, 45, 6, rgba(0x6fb0e0, 0.35)) // (la ligne bleue à suivre)
	}
	// la rangée du haut
	for i := 0; i < sim.HopTopN(); i++ {
		r := sim.HopTop(i)
		var rm *sim.HopRoom
		name := ""
		col := uint32(0xe9e2d0)
		if i < sim.HopSpecN {
			rm = p.HopRoomOf("bureau", i+1)
			name = sim.HopSpecs[i].Doctor
		} else {
			kind := sim.HopTopKinds[(i-sim.HopSpecN)/3]
			rm = p.HopRoomOf(kind, (i-sim.HopSpecN)%3+1)
			name = sim.HopExamName[kind]
			col = 0xd6e6f2
			if kind == "echo" {
				col = 0xe2dcf0
			}
		}
		al := 1.0
		if !gs.HopBuilt(rm) {
			al = 0.35
		}
		rect(dst, r.X, r.Y, r.W, r.H, rgba(col, al))
		hopPlate(dst, name, r.C().X, r.Y+24, r.W-30, al) // (18/12, demande : chaque salle dit ce qu'elle est)
		if rm.Dirty {
			hopStains(dst, r, i)
		}
	}
	breakFloorL(dst, sim.HopPauseMed(), "PAUSE DES MÉDECINS") // (17/12, demande)
	if ps := sim.HopPass(); true {                            // le passage vers les chambres
		rect(dst, ps.X, ps.Y, ps.W, ps.H+4, rgb(0xdfe7ee))
		for y := ps.Y + 20; y < ps.Y+ps.H; y += 90 {
			rect(dst, ps.C().X-3, y, 6, 45, rgba(0x6fb0e0, 0.35))
		}
		sayFit(dst, "CHAMBRES", ps.C().X, sim.HopBldY+90, 18, true, 0, ps.W-20, rgba(0x2b3a5a, 0.55))
	}
	// la rangée du bas
	for i, id := range sim.HopBotIDs() {
		r := sim.HopBot(id)
		col := uint32(0xeef1f4)
		built := true
		switch id {
		case "direction":
			col = 0xd9c4a0
		case "reserve":
			col = 0xe4e0d4
		case "sang":
			col = 0xf2e4e8
			built = gs.HopBuilt(p.HopRoomOf("sang", 1))
		case "menage":
			col = 0xe0dcec
		case "bloc_1", "bloc_2":
			col = 0xcfe8dc
			built = gs.HopBuilt(p.HopRoomOf("bloc", int(id[5]-'0')))
		case "accouch_1", "accouch_2":
			col = 0xf6dde8
			built = gs.HopBuilt(p.HopRoomOf("accouch", int(id[8]-'0')))
		case "radiot_1", "radiot_2":
			col = 0xd8dcc8
			built = gs.HopBuilt(p.HopRoomOf("radiot", int(id[7]-'0')))
		}
		al := 1.0
		if !built {
			al = 0.35
		}
		if id == "pause" { // (16/12, demande : la salle de pause, comme à la caserne)
			breakFloor(dst, r)
			continue
		}
		rect(dst, r.X, r.Y, r.W, r.H, rgba(col, al))
		if id == "hall" { // un carrelage clair
			for x := r.X; x < r.X+r.W; x += 80 {
				line(dst, x, r.Y, x, r.Y+r.H, 1, rgba(0xa8b8c8, 0.4))
			}
			for y := r.Y; y < r.Y+r.H; y += 80 {
				line(dst, r.X, y, r.X+r.W, y, 1, rgba(0xa8b8c8, 0.4))
			}
		}
		hopPlate(dst, hopRoomName[id], r.C().X, r.Y+r.H-26, r.W-30, al)
		_ = i
	}
	for _, rm := range p.Hop.Rooms { // (les salles du bas à salir : les blocs, les postes)
		if rm.Dirty && rm.Area.Y > sim.HopCorY {
			hopStains(dst, rm.Area, rm.N)
		}
	}
	// les murs, avec leurs portes sur le couloir
	wall := rgb(0x5a6470)
	door := 130.0
	for i := 0; i < sim.HopTopN(); i++ {
		r := sim.HopTop(i)
		rect(dst, r.X+r.W+sim.HopGap/2-6, r.Y-20, 12, r.H+20, wall)
		rect(dst, r.X-sim.HopGap/2, r.Y+r.H-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
		rect(dst, r.X+(r.W+door)/2, r.Y+r.H-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
	}
	if r := sim.HopPauseMed(); true {
		ps := sim.HopPass() // (les murs du passage : le premier est celui de la pause des médecins)
		rect(dst, ps.X+ps.W+sim.HopGap/2-6, ps.Y+sim.HopChamH, 12, sim.HopCorY-ps.Y-sim.HopChamH, wall)
		rect(dst, r.X+r.W+sim.HopGap/2-6, ps.Y+sim.HopChamH, 12, r.Y-ps.Y-sim.HopChamH, wall)
		rect(dst, r.X+r.W+sim.HopGap/2-6, r.Y-20, 12, r.H+20, wall)
		rect(dst, r.X-sim.HopGap/2, r.Y+r.H-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
		rect(dst, r.X+(r.W+door)/2, r.Y+r.H-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
	}
	for _, id := range sim.HopBotIDs() {
		r := sim.HopBot(id)
		rect(dst, r.X+r.W+sim.HopGap/2-6, r.Y, 12, r.H+20, wall)
		if id == "hall" { // (le hall est ouvert sur le couloir)
			continue
		}
		rect(dst, r.X-sim.HopGap/2, r.Y-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
		rect(dst, r.X+(r.W+door)/2, r.Y-6, (r.W-door)/2+sim.HopGap/2, 12, wall)
	}
	// la porte d'entrée, le panneau
	rect(dst, dx-90, by+bh-14, 180, 14, rgb(0x9fd3ff))
	tw := textWidth("HÔPITAL", 26, true) + 110
	roundRect(dst, dx-tw/2, by+bh+26, tw, 46, 10, rgb(0xffffff))
	strokeRect(dst, dx-tw/2, by+bh+26, tw, 46, 3, rgb(hopRed))
	drawHopCross(dst, dx-tw/2+30, by+bh+49, 14)
	say(dst, "HÔPITAL", dx+16, by+bh+49, 26, true, 0, rgb(hopRed))
	// le tableau du facteur épidémiologique, devant l'entrée (on le voit en arrivant)
	bxx, byy := dx+170, by+bh+40
	roundRect(dst, bxx, byy, 330, 104, 10, rgb(0x2b3a4a))
	sayFit(dst, "Facteur épidémiologique", bxx+165, byy+22, 16, true, 0, 310, rgb(0xcfe0f0))
	say(dst, gs.EpidRiskText(), bxx+165, byy+58, 30, true, 0, rgb(0xffe066))
	sayFit(dst, tr.F("{n} patients par heure", "n", itoa(gs.HopPerHour())), bxx+165, byy+90, 14, false, 0, 310, rgb(0xcfe0f0))
}

// hopWingGround : l'aile des chambres (18/12) : son couloir, les chambres, le poste de soins, les murs.
func (g *game) hopWingGround(dst *ebiten.Image, p *sim.Place) {
	gs := g.sim
	slots := sim.HopWingSlots()
	x0, x1 := slots[0].X-20, slots[len(slots)/2-1].X+slots[0].W+20
	rect(dst, x0, sim.HopWingCorY, x1-x0, sim.HopWingCorH, rgb(0xdfe7ee))
	for x := x0 + 20; x < x1-20; x += 90 {
		rect(dst, x, sim.HopWingMidY-3, 45, 6, rgba(0x6fb0e0, 0.35))
	}
	ns := sim.HopNurseStation()
	rect(dst, ns.X, ns.Y, ns.W, ns.H, rgb(0xe8f0f6))
	for _, rm := range p.Hop.Rooms {
		if rm.Kind != "chambre" {
			continue
		}
		r := rm.Area
		al := 1.0
		if !gs.HopBuilt(rm) {
			al = 0.35
		}
		rect(dst, r.X, r.Y, r.W, r.H, rgba(0xf3ece0, al))
		ty := r.Y + r.H - 20
		if sim.HopChamRow(rm.N) == 1 {
			ty = r.Y + 20
		} else { // (la fenêtre, sur le mur du dehors)
			rect(dst, r.X+60, r.Y-8, r.W-120, 8, rgba(0x9fd3ff, 0.5+0.5*al))
		}
		hopPlate(dst, tr.F("CHAMBRE {n}", "n", itoa(rm.N)), r.C().X, ty, r.W-30, al)
		if rm.Dirty {
			hopStains(dst, r, rm.N)
		}
	}
	wall := rgb(0x5a6470)
	door := 110.0
	ps := sim.HopPass()
	for i, r := range slots {
		rect(dst, r.X+r.W+sim.HopGap/2-6, r.Y, 12, r.H, wall)
		if i == 0 || i == len(slots)/2 {
			rect(dst, r.X-sim.HopGap/2-6, r.Y, 12, r.H, wall)
		}
		y := r.Y + r.H - 6 // (la rangée du haut : porte en bas)
		if r.Y > sim.HopWingCorY {
			if r.X == ps.X {
				continue // (le passage : ouvert)
			}
			y = r.Y - 6
		}
		rect(dst, r.X-sim.HopGap/2, y, (r.W-door)/2+sim.HopGap/2, 12, wall)
		rect(dst, r.X+(r.W+door)/2, y, (r.W-door)/2+sim.HopGap/2, 12, wall)
	}
}

// hopPlate : la plaque qui dit ce qu'est une salle (18/12, demande : « dans chaque salle, indique ce dont il
// s'agit ») ; pâle tant que la salle n'est pas achetée.
func hopPlate(dst *ebiten.Image, name string, x, y, maxW, al float64) {
	w := math.Min(maxW, textWidth(tr.T(name), 17, true)+28)
	roundRect(dst, x-w/2, y-15, w, 30, 8, rgba(0xffffff, 0.35+0.5*al))
	sayFit(dst, name, x, y, 17, true, 0, w-14, rgba(0x2b3a5a, 0.45+0.5*al))
}

// drawChamBed : le lit d'une chambre (vu de dessus, l'oreiller en haut) et sa table de chevet.
func drawChamBed(dst *ebiten.Image, c V) {
	roundRect(dst, c.X-44, c.Y-90, 92, 186, 12, rgba(0x000000, 0.14))
	roundRect(dst, c.X-46, c.Y-96, 92, 184, 12, rgb(0xb8c4d0))
	roundRect(dst, c.X-40, c.Y-90, 80, 172, 10, rgb(0xffffff))
	roundRect(dst, c.X-30, c.Y-86, 60, 30, 12, rgb(0xf2f4f6))  // (l'oreiller)
	roundRect(dst, c.X-40, c.Y-20, 80, 102, 10, rgb(0x8fc3e8)) // (la couverture)
	roundRect(dst, c.X+64, c.Y-90, 50, 46, 6, rgb(0xc8a878))   // (la table de chevet)
	circle(dst, c.X+89, c.Y-67, 10, rgb(0xfff4c0))
}

// drawMealTray : un plateau repas vu de dessus (18/12) : l'assiette, le verre, le pain, le dessert ;
// vide : l'assiette nettoyée, des miettes.
func drawMealTray(dst *ebiten.Image, x, y float64, empty bool) {
	roundRect(dst, x-27, y-17, 58, 38, 6, rgba(0x000000, 0.15))
	roundRect(dst, x-29, y-19, 58, 38, 6, rgb(0xd9c7a8))
	roundRect(dst, x-26, y-16, 52, 32, 5, rgb(0xeadbc0))
	circle(dst, x-8, y, 12, rgb(0xffffff))
	if !empty {
		circle(dst, x-11, y-2, 5, rgb(0xd98a3a))           // (le plat)
		circle(dst, x-4, y+3, 4, rgb(0x6aa84f))            // (les légumes)
		circle(dst, x+14, y+8, 5, rgb(0xf6e3a6))           // (le dessert)
		roundRect(dst, x+8, y-14, 14, 8, 4, rgb(0xd9a35a)) // (le pain)
	} else {
		circle(dst, x+14, y+8, 5, rgb(0xffffff))
		circle(dst, x+10, y-10, 1.5, rgb(0xc9a06a))
		circle(dst, x+16, y-8, 1.5, rgb(0xc9a06a))
	}
	circle(dst, x+18, y-4, 5, rgba(0xbfe3f5, 0.9)) // (le verre d'eau)
}

// hopStains : une salle sale (quelques taches au sol).
func hopStains(dst *ebiten.Image, r sim.Rect, k int) {
	for j := 0; j < 4; j++ {
		x := r.X + 40 + math.Mod(float64(k*97+j*131), r.W-80)
		y := r.Y + 60 + math.Mod(float64(k*61+j*89), r.H-120)
		ellipse(dst, x, y, 22+float64(j%2)*10, 12, rgba(0x8a7a5a, 0.35))
	}
}

// drawHopCross : une croix rouge.
func drawHopCross(dst *ebiten.Image, x, y, s float64) {
	rect(dst, x-s/3, y-s, 2*s/3, 2*s, rgb(hopRed))
	rect(dst, x-s, y-s/3, 2*s, 2*s/3, rgb(hopRed))
}

func (g *game) hopitalDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	gs := g.sim
	t := g.t
	h := p.Hop
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	// le directeur
	d := sim.HopDirDesk()
	add(d.X, d.Y+200, func() {
		o := officeDesk{kind: offDirecteur, cx: d.X, top: d.Y - 60, guests: 2, t: t}
		o.w, o.h = officeSize(o.kind)
		if gs.HasDirector() {
			lk := hopCoatLook(0, false)
			lk.shirt = 0x2b3a5a
			o.sitter = &lk
		}
		drawOffice(dst, o)
	})
	// l'accueil
	dk := sim.HopDesk()
	add(dk.X, dk.Y+dk.H, func() {
		roundRect(dst, dk.X+6, dk.Y+8, dk.W, dk.H, 10, rgba(0x000000, 0.16))
		roundRect(dst, dk.X, dk.Y, dk.W, dk.H, 10, rgb(0xf4f4f4))
		rect(dst, dk.X, dk.Y+dk.H-16, dk.W, 16, rgb(hopRed))
		say(dst, "Accueil", dk.C().X, dk.Y+26, 18, true, 0, rgb(0x2b3a5a))
	})
	// les chaises de la salle d'attente
	for i := 0; i < sim.HopChairs; i++ {
		c := sim.HopChair(i)
		add(c.X, c.Y-1, func() {
			roundRect(dst, c.X-24, c.Y-22, 48, 44, 8, rgb(0x4a7ab8))
			roundRect(dst, c.X-26, c.Y+14, 52, 14, 6, rgb(0x3a5a8a))
		})
	}
	// la réserve des médicaments
	for k := 0; k < sim.PharN; k++ {
		s := sim.HopShelf(k)
		n := h.Stock[k]
		k := k
		add(s.X, s.Y+s.H, func() {
			roundRect(dst, s.X+5, s.Y+6, s.W, s.H, 6, rgba(0x000000, 0.16))
			roundRect(dst, s.X, s.Y, s.W, s.H, 6, rgb(0x9a8a70))
			roundRect(dst, s.X+5, s.Y+5, s.W-10, s.H-10, 4, rgb(0xd8ccb0))
			for j := 0; j < min(n, 6); j++ {
				drawItem(dst, sim.PharMed(k), s.X+20+float64(j%3)*30, s.Y+22+float64(j/3)*34, 13)
			}
			say(dst, itoa(n), s.C().X, s.Y+s.H+14, 15, true, 0, rgb(0x4a3a28))
		})
	}
	// les salles de pause : des infirmiers et du personnel des salles, des médecins, du ménage (17/12 :
	// ses tables et sa machine à café, dans sa salle)
	for _, k := range []string{"pause", "med", "menage"} {
		breakFurnitureT(dst, sim.HopPauseRoom(k), sim.HopPauseTables(k), t, add)
	}
	// le ménage : son chariot (en bas à droite, sous les tables)
	m := sim.HopBot("menage")
	cx, cy := m.X+m.W-250, m.Y+m.H-100
	add(cx+30, cy+50, func() {
		roundRect(dst, cx, cy, 70, 50, 6, rgb(0xf5c518))
		circle(dst, cx+20, cy+25, 14, rgb(0x5a9bd5))
		line(dst, cx+60, cy-10, cx+90, cy+60, 5, rgb(0x8a6a44))
	})
	// le laboratoire
	lb := sim.HopLabo()
	add(lb.C().X, lb.Y+140, func() {
		if !gs.HopBuilt(p.HopRoomOf("sang", 1)) {
			return
		}
		roundRect(dst, lb.X+6, lb.Y+8, lb.W, 110, 8, rgba(0x000000, 0.16))
		roundRect(dst, lb.X, lb.Y, lb.W, 110, 8, rgb(0xeef2f4))
		strokeRect(dst, lb.X, lb.Y, lb.W, 110, 3, rgb(0x9aa8b4))
		circle(dst, lb.X+50, lb.Y+50, 18, rgb(0x3d434b)) // (le microscope)
		circle(dst, lb.X+50, lb.Y+50, 8, rgb(0x9fd3ff))
		for j := 0; j < 5; j++ { // (les tubes)
			roundRect(dst, lb.X+100+float64(j)*18, lb.Y+30, 10, 50, 5, rgb(0xc0392b))
		}
		if len(h.Lab) > 0 {
			k := h.LabT / sim.HopLaboT
			rect(dst, lb.X+20, lb.Y+96, (lb.W-40)*k, 8, rgb(0x2fa86b))
			sayFit(dst, tr.F("Analyses : {n}", "n", itoa(len(h.Lab))), lb.C().X, lb.Y-16, 15, true, 0, lb.W, rgb(0x6a2a3a))
		}
	})
	if gs.Levels["hopital.laborantin"] > 0 {
		at := V{X: lb.C().X, Y: lb.Y + 160}
		add(at.X, at.Y, func() { drawPerson(dst, at, V{Y: -1}, 0, false, hopTechLook(99), nil) })
	}
	// les salles : le matériel, leur employé
	for _, rm := range h.Rooms {
		rm := rm
		if !gs.HopBuilt(rm) {
			continue
		}
		c := rm.Pos
		switch rm.Kind {
		case "bureau":
			top := rm.Area.Y + 85
			add(c.X, top+130, func() {
				o := officeDesk{kind: offPsy, cx: c.X, top: top, guests: 1, t: t}
				o.w, o.h = officeSize(o.kind)
				if rm.Staff != nil && rm.Staff.AtPost() {
					lk := hopCoatLook(rm.N, false)
					o.sitter = &lk
				}
				drawOffice(dst, o)
			})
		case "radio", "echo", "scanner", "irm", "radiot":
			add(c.X, c.Y-100, func() { drawHopMachine(dst, rm.Kind, c, rm.Busy != nil, t) }) // (sous le patient allongé)
			if a := rm.Area; a.Y < sim.HopCorY && rm.Kind != "radiot" {                      // (30/12, demande : l'appareil cachait le nom de la salle)
				add(c.X, c.Y-99, func() { hopPlate(dst, sim.HopExamName[rm.Kind], a.C().X, a.Y+24, a.W-30, 1) })
			}
		case "sang":
			add(c.X, c.Y+30, func() {
				drawOfficeChair(dst, c, -1, 0xc0607a)
				roundRect(dst, c.X+40, c.Y-60, 40, 40, 6, rgb(0xeef2f4)) // (le chariot)
				roundRect(dst, c.X+48, c.Y-50, 8, 24, 4, rgb(0xc0392b))
			})
		case "bloc", "accouch":
			add(c.X, c.Y-100, func() { drawHopBed(dst, rm.Kind, c, t) })
		case "chambre":
			add(c.X, c.Y-100, func() { drawChamBed(dst, c) })
			switch rm.Tray { // (18/12) son plateau repas : sur ses genoux, puis vide sur la table de chevet
			case 1:
				add(c.X, c.Y+2, func() { drawMealTray(dst, c.X, c.Y+38, false) })
			case 2:
				add(c.X, c.Y-99, func() { drawMealTray(dst, c.X+89, c.Y-58, true) })
			}
		}
		if st := rm.Staff; st != nil && !(rm.Kind == "bureau" && st.AtPost()) { // (le médecin à son bureau : drawOffice)
			a := st.A
			surg := rm.Kind == "bloc" || rm.Kind == "accouch"
			cleaning := st.AtPost() && rm.Dirty && rm.Busy == nil
			add(a.Pos.X, a.Pos.Y, func() {
				var lk look
				switch {
				case rm.Kind == "bureau":
					lk = hopCoatLook(rm.N, false)
				case surg:
					lk = hopCoatLook(100+rm.N*7+len(rm.Kind), true)
				default:
					lk = hopTechLook(rm.N*13 + len(rm.Kind))
				}
				if st.Resting() {
					lk.sit, lk.stool = true, true
				}
				wt := a.WalkT
				if cleaning {
					wt = t
				}
				drawPerson(dst, a.Pos, a.Face, wt, a.Moving || cleaning, lk, nil)
			})
		}
		if st := rm.Anes; st != nil { // (18/12) l'anesthésiste, à la tête du patient
			a := st.A
			add(a.Pos.X, a.Pos.Y, func() {
				lk := hopCoatLook(200+rm.N*11, true)
				lk.shirt, lk.pants = 0x4a7ab8, 0x4a7ab8
				if st.Resting() {
					lk.sit, lk.stool = true, true
				}
				drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving, lk, nil)
			})
		}
		if rm.Busy != nil && rm.Dur > 0 && rm.Kind != "bureau" { // (la progression de l'examen)
			k := math.Min(1, rm.T/rm.Dur)
			x, y := c.X-60, c.Y-150
			roundRect(dst, x, y, 120, 12, 6, rgba(0x000000, 0.35))
			roundRect(dst, x+2, y+2, 116*k, 8, 4, rgb(0x2fa86b))
		}
	}
	// le poste de soins de l'aile des chambres
	if ns := sim.HopNurseStation(); gs.HopBuilt(p.HopRoomOf("chambre", 1)) {
		add(ns.C().X, ns.Y+150, func() {
			x, y := ns.C().X, ns.Y+70
			roundRect(dst, x-104, y+8, 210, 70, 10, rgba(0x000000, 0.16))
			roundRect(dst, x-110, y, 210, 70, 10, rgb(0xf4f4f4))
			rect(dst, x-110, y+54, 210, 16, rgb(hopRed))
			sayFit(dst, "Poste de soins", x-5, y+28, 16, true, 0, 190, rgb(0x2b3a5a))
		})
		cr := sim.HopMealCart() // (18/12) le chariot des plateaux repas
		add(cr.C().X, cr.Y+cr.H, func() {
			roundRect(dst, cr.X+4, cr.Y+6, cr.W, cr.H, 8, rgba(0x000000, 0.16))
			roundRect(dst, cr.X, cr.Y, cr.W, cr.H, 8, rgb(0xc8ced6))
			roundRect(dst, cr.X+4, cr.Y+4, cr.W-8, cr.H-8, 6, rgb(0xe4e8ee))
			for k := 0; k < 3; k++ {
				rect(dst, cr.X+10, cr.Y+10+float64(k)*14, cr.W-20, 8, rgb(0xd9c7a8))
			}
			for _, dx := range []float64{12, cr.W - 12} {
				circle(dst, cr.X+dx, cr.Y+cr.H+2, 5, rgb(0x4a4f57))
			}
			sayFit(dst, "Repas", cr.C().X, cr.Y-12, 14, true, 0, cr.W+20, rgb(0x2b3a5a))
		})
	}
	// les infirmiers, le ménage
	for _, n := range h.Nurses {
		n := n
		a := n.A
		add(a.Pos.X, a.Pos.Y, func() {
			lk := hopNurseLook(n.I)
			if n.Resting() {
				lk.sit, lk.stool = true, true
			}
			drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving, lk, a.Carry)
			if n.Tray { // (un plateau repas, porté devant lui)
				drawMealTray(dst, a.Pos.X+a.Face.X*14, a.Pos.Y-62, false)
			}
			if n.Talking() {
				speechBubble(dst, a.Pos.X+10, a.Pos.Y-150, []string{"bla", "bla bla", "bla bla bla"}[int(t*1.5+float64(n.I))%3], 0x2f6aa8)
			}
		})
	}
	for _, c := range h.Cleaners {
		c := c
		a := c.A
		add(a.Pos.X, a.Pos.Y, func() {
			lk := hopCleanLook(c.I)
			if c.Resting() {
				lk.sit, lk.stool = true, true
			}
			drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving || c.Cleaning(), lk, nil)
			if c.Cleaning() { // (le balai à franges)
				sw := math.Sin(t * 6)
				line(dst, a.Pos.X+18, a.Pos.Y-50, a.Pos.X+30+20*sw, a.Pos.Y+10, 5, rgb(0x8a6a44))
				ellipse(dst, a.Pos.X+30+20*sw, a.Pos.Y+14, 18, 8, rgb(0xd8d0c0))
			}
		})
	}
	// les patients
	for _, c := range h.Patients {
		c := c
		if !c.Visible() {
			continue
		}
		lk := lookFrom(c.Look)
		lk.woman = c.Woman
		if !c.Woman {
			lk.skirt = 0
		}
		inBed := c.State == sim.HpChair && c.Bed != nil // (dans le lit de sa chambre)
		lying := inBed || c.State == sim.HpRoom && c.Room != nil && c.Room.Kind != "bureau" && c.Room.Kind != "sang"
		seated := (c.State == sim.HpChair && !inBed) || (c.State == sim.HpRoom && c.Room != nil && (c.Room.Kind == "bureau" || c.Room.Kind == "sang"))
		add(c.Pos.X, c.Pos.Y+1, func() {
			switch {
			case lying:
				drawLying(dst, c.Pos.Add(V{Y: -10}), lk, false, t)
			case seated:
				l := lk
				l.sit, l.stool = true, true
				drawPerson(dst, c.Pos, V{Y: -1}, 0, false, l, nil)
			default:
				drawPerson(dst, c.Pos, c.Face, c.WalkT, c.Moving, lk, nil)
			}
		})
		add(c.Pos.X, c.Pos.Y+3000, func() { g.drawHopNeed(dst, c, seated, lying) })
		if c.Perf > 0 { // (18/12) la chimiothérapie : la poche sur son pied, qui se vide
			px, py := c.Pos.X-60, c.Pos.Y
			k := c.Perf / sim.HopChimioT
			add(px, py+20, func() {
				line(dst, px, py-150, px, py+10, 4, rgb(0x8a96a4))
				roundRect(dst, px-14, py-170, 28, 40, 8, rgba(0xffffff, 0.9))
				roundRect(dst, px-11, py-167+34*(1-k), 22, 34*k+1, 6, rgb(0xf5c518))
				line(dst, px, py-130, c.Pos.X-15, py-40, 2, rgba(0xf5c518, 0.8))
			})
		}
	}
	// les ambulances
	for _, a := range h.Ambs {
		a := a
		add(a.Pos.X, a.Pos.Y+60, func() { drawAmbulance(dst, a.Pos.X, a.Pos.Y, a.State != 1, t) })
	}
	return ds
}

// drawHopNeed : au-dessus du patient, son besoin (une fois interrogé), sa patience, et à la sortie
// s'il est guéri.
func (g *game) drawHopNeed(dst *ebiten.Image, c *sim.HopPatient, seated, lying bool) {
	y := c.Pos.Y - 160
	if seated {
		y = c.Pos.Y - 130
	}
	if lying {
		y = c.Pos.Y - 120
	}
	x := c.Pos.X
	switch {
	case c.State == sim.HpLeave && c.Cured > 0:
		roundRect(dst, x-26, y-20, 52, 40, 12, rgb(0x2fa86b))
		line(dst, x-11, y+1, x-3, y+9, 5, rgb(0xffffff)) // (une coche)
		line(dst, x-3, y+9, x+12, y-9, 5, rgb(0xffffff))
		return
	case c.State == sim.HpLeave && c.Angry:
		roundRect(dst, x-20, y-20, 40, 40, 12, rgb(0xd9342b))
		say(dst, "!", x, y, 26, true, 0, rgb(0xffffff))
		return
	case c.State == sim.HpLeave:
		return
	case c.Talk && c.Spec >= 0 && c.State == sim.HpRoom:
		speechBubble(dst, x+20, y-10, []string{"bla", "bla bla", "bla bla bla"}[int(g.t*1.5)%3], 0x3a3a3a)
		return
	}
	if c.Spec < 0 {
		if c.State == sim.HpChair && !c.Talk {
			hopPatienceBar(dst, x, y+26, c.Patience())
		}
		return
	}
	s := sim.HopSpecs[c.Spec]
	txt := tr.T(s.Need)
	w := textWidth(txt, 15, true) + 40
	roundRect(dst, x-w/2, y-14, w, 28, 10, rgba(0xffffff, 0.92))
	drawHopCross(dst, x-w/2+14, y, 6)
	say(dst, txt, x+8, y, 15, true, 0, rgb(0x2b3a5a))
	if c.N > 0 { // (ses demandes : remplies en vert, ratées en rouge)
		for i := 0; i < c.N; i++ {
			col := uint32(0xc8ccd0)
			if i < c.Done {
				col = 0x2fa86b
			} else if i < c.Done+c.Failed {
				col = 0xd9342b
			}
			circle(dst, x-float64(c.N-1)*7+float64(i)*14, y+24, 5, rgb(col))
		}
	}
	if c.Patience() < 1 && c.State == sim.HpChair {
		hopPatienceBar(dst, x, y+40, c.Patience())
	}
}

func hopPatienceBar(dst *ebiten.Image, x, y, k float64) {
	roundRect(dst, x-30, y-4, 60, 8, 4, rgba(0x000000, 0.35))
	col := uint32(0x2fa86b)
	if k < 0.35 {
		col = 0xd9342b
	}
	roundRect(dst, x-29, y-3, 58*k, 6, 3, rgb(col))
}

// drawHopMachine : la radio (une table et son bras), le scanner (un anneau), l'IRM (un tunnel).
func drawHopMachine(dst *ebiten.Image, kind string, c V, busy bool, t float64) {
	roundRect(dst, c.X-40, c.Y-90, 80, 190, 14, rgba(0x000000, 0.14))
	roundRect(dst, c.X-36, c.Y-96, 72, 186, 12, rgb(0xdfe4ea)) // (la table)
	roundRect(dst, c.X-30, c.Y-90, 60, 174, 10, rgb(0xf6f8fa))
	switch kind {
	case "radio":
		line(dst, c.X+70, c.Y-120, c.X+70, c.Y+40, 10, rgb(0x8a96a4))
		line(dst, c.X+70, c.Y-120, c.X+10, c.Y-120, 10, rgb(0x8a96a4))
		roundRect(dst, c.X-20, c.Y-136, 40, 32, 6, rgb(0x5a6470))
	case "scanner":
		ellipse(dst, c.X, c.Y-110, 92, 40, rgb(0xb8c4d0))
		ellipse(dst, c.X, c.Y-110, 60, 22, rgb(0x3d434b))
		if busy {
			a := t * 4
			circle(dst, c.X+math.Cos(a)*70, c.Y-110+math.Sin(a)*28, 6, rgb(0x6fb0e0))
		}
	case "irm":
		roundRect(dst, c.X-100, c.Y-170, 200, 120, 30, rgb(0xb8c4d0))
		roundRect(dst, c.X-50, c.Y-150, 100, 100, 40, rgb(0x3d434b))
		rect(dst, c.X-96, c.Y-160, 12, 100, rgb(0x6fb0e0))
	case "echo": // (18/12) le chariot, son écran et sa sonde
		roundRect(dst, c.X+58, c.Y-80, 56, 90, 8, rgb(0xeef2f4))
		roundRect(dst, c.X+64, c.Y-74, 44, 34, 4, rgb(0x1d2a33))
		if busy {
			ellipse(dst, c.X+86, c.Y-57, 14, 9, rgba(0xd8e8f0, 0.4+0.3*math.Sin(t*5)))
		}
		line(dst, c.X+70, c.Y-20, c.X+30, c.Y-10, 3, rgb(0x5a6470))
		roundRect(dst, c.X+20, c.Y-18, 14, 20, 5, rgb(0xd0d8e0))
	case "radiot": // (18/12) l'accélérateur : un grand bras tournant au-dessus de la table
		a := 0.0
		if busy {
			a = math.Sin(t*0.8) * 0.6
		}
		cx, cy := c.X+math.Sin(a)*30, c.Y-130
		roundRect(dst, cx-90, cy-50, 180, 70, 24, rgb(0xd8dcc8))
		roundRect(dst, cx-40, cy-20, 80, 50, 14, rgb(0x6a7060))
		circle(dst, cx, cy+10, 14, rgb(0xfff4a0))
		rect(dst, c.X-130, c.Y-200, 260, 10, rgba(0xf5c518, 0.8)) // (la bande jaune : le bunker)
	}
}

// drawHopBed : le bloc (la table, la grande lampe) ; la salle d'accouchement (le lit, le berceau).
func drawHopBed(dst *ebiten.Image, kind string, c V, t float64) {
	if kind == "bloc" {
		roundRect(dst, c.X-44, c.Y-96, 88, 196, 12, rgba(0x000000, 0.14))
		roundRect(dst, c.X-40, c.Y-100, 80, 190, 10, rgb(0x6a8a80))
		roundRect(dst, c.X-34, c.Y-94, 68, 178, 8, rgb(0x9fd0c0))
		circle(dst, c.X-110, c.Y-90, 46, rgba(0xfff6c0, 0.55)) // (le scialytique)
		circle(dst, c.X-110, c.Y-90, 30, rgb(0xfffbe6))
		roundRect(dst, c.X+80, c.Y-120, 60, 44, 6, rgb(0x2b2b2b)) // (le moniteur)
		k := math.Mod(t, 1)
		line(dst, c.X+86, c.Y-98, c.X+86+48*k, c.Y-98-8*math.Sin(k*20), 3, rgb(0x3fe08a))
		return
	}
	roundRect(dst, c.X-50, c.Y-96, 100, 200, 14, rgba(0x000000, 0.14))
	roundRect(dst, c.X-46, c.Y-100, 92, 194, 12, rgb(0xd88aa8))
	roundRect(dst, c.X-40, c.Y-94, 80, 182, 10, rgb(0xfde8f0))
	roundRect(dst, c.X-30, c.Y-90, 60, 34, 12, rgb(0xffffff)) // (l'oreiller)
	roundRect(dst, c.X+80, c.Y+10, 60, 80, 20, rgb(0xf0d0a0)) // (le berceau)
	roundRect(dst, c.X+86, c.Y+16, 48, 68, 16, rgb(0xfff4e0))
}

// drawAmbulance : une ambulance vue de dessus (l'avant à droite), gyrophares allumés en roulant.
func drawAmbulance(dst *ebiten.Image, x, y float64, siren bool, t float64) {
	ellipse(dst, x+6, y+10, 150, 60, rgba(0x000000, 0.2))
	for _, wx := range []float64{-80, 70} {
		rect(dst, x+wx-18, y-58, 36, 12, rgb(0x222222))
		rect(dst, x+wx-18, y+46, 36, 12, rgb(0x222222))
	}
	roundRect(dst, x-130, y-50, 260, 100, 14, rgb(0xf4f4f4))
	roundRect(dst, x+70, y-46, 56, 92, 12, rgb(0xe8e8e8)) // (la cabine)
	roundRect(dst, x+96, y-40, 22, 80, 6, rgb(0x6fa8dc))  // (le pare-brise)
	rect(dst, x-130, y-8, 200, 16, rgb(hopRed))
	drawHopCross(dst, x-40, y, 22)
	k := 0.0
	if siren {
		k = math.Mod(t*4, 1)
	}
	c1, c2 := uint32(0x2e86de), uint32(0x1b4f8a)
	if k > 0.5 {
		c1, c2 = c2, c1
	}
	roundRect(dst, x+54, y-40, 14, 30, 4, rgb(c1))
	roundRect(dst, x+54, y+10, 14, 30, 4, rgb(c2))
}

// hopitalHint : ce qu'il reste à faire pour que l'hôpital marche.
func (g *game) hopitalHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	switch {
	case !gs.HasDirector():
		return "Accueille le directeur de l'hôpital (100 points d'université) : sa case est dans la direction, en bas à gauche.", p.Spots[0].Zone.C(), true
	case gs.HopNurses() == 0:
		return "Forme un infirmier (points du lycée), dans le hall : sans lui, personne n'accueille les patients.", V{}, false
	case gs.Levels["hopital.medecin_1"] == 0:
		return "Achète le bureau du dentiste (en haut à gauche), puis fais venir son médecin (points d'université).", V{}, false
	}
	return "", V{}, false
}
