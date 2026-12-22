package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le magasin de meubles (25/12) : la voie du train et la réserve, l'atelier (l'ébénisterie, les bois rares), la
// salle d'exposition (ses cinq pièces meublées), le quai de livraison et ses camions, et les icônes.

const meubBrun = 0x7a4a2a

const meubShelfY = 1130.0 // (la rangée des vitrines : sim, shelfY)

// les pièces de la salle d'exposition : le sol, le tapis
var meubRoomFloor = []uint32{0xd8b07a, 0xe8d8c8, 0xc8a070, 0xb89070, 0x5a3a2a}
var meubRoomRug = []uint32{0xa04a3a, 0x8aa0c0, 0x6a8a5a, 0x4a5a7a, 0xc8a040}

// meubWood : la couleur du bois de chaque meuble.
var meubWood = map[sim.Item]uint32{
	sim.Teck: 0xb8864a, sim.Acajou: 0x8a3a24, sim.Ebene: 0x2a2220,
	sim.Chaise: 0xd8b07a, sim.TableManger: 0x9a6a3a, sim.Buffet: 0x8a5a2a, sim.TableChevet: 0xd8c09a,
	sim.Lit: 0xd8b07a, sim.Commode: 0x9a6a3a, sim.Armoire: 0xc8a878, sim.Etagere: 0xecd09a, sim.Fauteuil: 0xc89a6a,
	sim.Canape: 0xe0c08a, sim.Bureau: 0xa87a4a, sim.Coffre: 0xa87a4a, sim.Horloge: 0x8a5a2a,
	sim.TableTeck: 0xb8864a, sim.CommodeAcajou: 0x8a3a24, sim.CabinetEbene: 0x2a2220,
}

// meubGround : la voie du train, la réserve, l'atelier, la salle d'exposition, le quai de livraison.
func (g *game) meubGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	x0, x1 := sim.MeubX0, sim.MeubX0+float64(len(sim.MeubSold))*sim.MeubTableW
	// la voie du train (celui du bricolage), et les goulottes des trappes jusqu'aux palettes des métaux
	bijTrack(dst, tl.X-40, br.X+40, sim.MeubTrainY)
	for _, it := range sim.MeubMetals {
		st := p.Station("pal_" + itoa(int(it)))
		if st == nil || !st.Built {
			continue
		}
		hx := sim.MeubPalX(it)
		y0, y1 := sim.MeubTrainY+50, sim.MeubResY-34
		rect(dst, hx-34, y0, 68, y1-y0, rgb(0x3a3d42))
		rect(dst, hx-26, y0, 52, y1-y0, rgb(0x55595f))
		on := p.MeubTrainUnloading(it)
		ph := 0.0
		if on {
			ph = math.Mod(t*120, 26)
		}
		for yy := y0 + ph; yy < y1; yy += 26 {
			line(dst, hx-26, yy, hx+26, yy, 2, rgba(0x222428, 0.8))
		}
		if on {
			for yy := y0 + math.Mod(t*120, 52); yy < y1-10; yy += 52 {
				drawItem(dst, it, hx, yy, 13)
			}
		}
		roundRect(dst, hx-60, y1-14, 120, 28, 8, rgb(0x2a2a2a))
		rect(dst, hx-50, y1-6, 100, 12, rgb(0xf2c230))
	}
	roundRect(dst, x0-170, sim.MeubTrainY-150, 340, 56, 12, rgb(0x2f6a3a))
	say(dst, "Train du bricolage", x0, sim.MeubTrainY-122, 20, true, 0, rgb(0xfff1c4))
	// la réserve : un plancher de chantier
	cy := sim.MeubResY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x6a4a2a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xc8a878))
	for y := cy - 30; y < cy+290; y += 40 {
		line(dst, x0-30, y, x1+30, y, 2, rgba(0x8a6a4a, 0.35))
	}
	roundRect(dst, x0-150, cy-30, 280, 34, 10, rgb(meubBrun))
	say(dst, "LA RÉSERVE", x0-10, cy-13, 18, true, 0, rgb(0xfff1c4))
	// l'atelier : un parquet clair, de la sciure ; l'atelier des bois rares plus sombre
	rx := sim.MeubX0 + 13*sim.MeubTableW
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0x5a3a22))
	roundRect(dst, x0-30, 430, rx-x0+30, 480, 26, rgb(0xe0c8a0))
	roundRect(dst, rx+10, 430, x1-rx+20, 480, 26, rgb(0xa88060))
	for x := x0; x < x1; x += 60 {
		line(dst, x, 432, x, 908, 1, rgba(0x8a6a4a, 0.25))
	}
	for k := 0; k < 120; k++ { // (les copeaux)
		x := x0 + hash2(k, 7, 191)*(x1-x0)
		y := 450 + hash2(k, 8, 192)*440
		circle(dst, x, y, 2+3*hash2(k, 9, 193), rgba(0xf0dcb0, 0.6))
	}
	roundRect(dst, x0-130, 440, 300, 34, 10, rgb(meubBrun))
	say(dst, "L'ÉBÉNISTERIE", x0+20, 457, 18, true, 0, rgb(0xfff1c4))
	roundRect(dst, rx+40, 440, 300, 34, 10, rgb(0x2a2220))
	say(dst, "LES BOIS RARES", rx+190, 457, 18, true, 0, rgb(0xf2d34a))
	// la salle d'exposition : une pièce meublée par groupe de meubles, avec son sol, son tapis, son mur
	roundRect(dst, 110, 960, x1-80, 520, 30, rgb(0x4a3a2a))
	roundRect(dst, 120, 970, x1-100, 500, 26, rgb(0xf0e6d6))
	for r := range sim.MeubRooms {
		rx0, rx1 := sim.MeubRoomX(r)
		rect(dst, rx0, 990, rx1-rx0, 460, rgb(meubRoomFloor[r]))
		for x := rx0; x < rx1; x += 50 { // (les lames du parquet)
			line(dst, x, 990, x, 1450, 1, rgba(0x000000, 0.08))
		}
		rect(dst, rx0, 990, rx1-rx0, 70, shadeC(rgb(meubRoomRug[r]), 0.6)) // (le mur du fond, et sa frise)
		for x := rx0 + 20; x < rx1-20; x += 40 {
			circle(dst, x, 1025, 6, rgba(0xffffff, 0.35))
		}
		roundRect(dst, (rx0+rx1)/2-300, meubShelfY-50, 600, 240, 30, rgba(meubRoomRug[r], 0.55))
		roundRect(dst, (rx0+rx1)/2-280, meubShelfY-34, 560, 208, 24, rgba(0xffffff, 0.12))
		if r == len(sim.MeubRooms)-1 { // (la galerie des bois rares : un tapis rouge, des cordons dorés)
			for x := rx0 + 30; x < rx1-30; x += 140 {
				rect(dst, x, 1080, 8, 50, rgb(0xc8a040))
				circle(dst, x+4, 1080, 9, rgb(0xf2d34a))
			}
		}
		roundRect(dst, (rx0+rx1)/2-160, 1404, 320, 40, 10, rgb(0xfff8e6)) // (le nom de la pièce, en bas : les meubles sont en haut)
		say(dst, sim.MeubRooms[r], (rx0+rx1)/2, 1424, 20, true, 0, rgb(0x5a3a2a))
	}
	// le quai de livraison : du bitume, les places des camions
	qx0 := sim.MeubQX0
	rect(dst, qx0, 950, p.W-qx0, sim.RoadY-950, rgb(0x5a5a5e))
	roundRect(dst, qx0+260, 960, sim.MeubTrucks*sim.MeubSlotW, 90, 10, rgb(0x8a8e92)) // (le quai)
	rect(dst, qx0+260, 1040, sim.MeubTrucks*sim.MeubSlotW, 12, rgb(0xf2c230))
	for k := 0; k <= sim.MeubTrucks; k++ {
		x := sim.MeubSlotX(0) - sim.MeubSlotW/2 + float64(k)*sim.MeubSlotW
		rect(dst, x-3, sim.MeubTruckY, 6, sim.MeubTruckH+40, rgba(0xffffff, 0.8))
	}
	roundRect(dst, qx0+330, 880, 520, 48, 10, rgb(meubBrun))
	say(dst, "QUAI DE LIVRAISON", qx0+590, 904, 22, true, 0, rgb(0xfff1c4))
	// la route, l'entrée du magasin, l'enseigne
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, rgb(0xd8d0c0))
	roundRect(dst, gx-210, 1470, 420, 46, 8, rgb(meubBrun))
	say(dst, "MEUBLES", gx, 1493, 26, true, 0, rgb(0xfff1c4))
}

// drawMeubMachine : un établi d'ébéniste (un rabot qui va et vient, des serre-joints, le meuble en cours).
func drawMeubMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	top := uint32(0xc89a6a)
	if s.Team == "rares" {
		top = 0x6a4a3a
	}
	rect(dst, b.X+20, b.Y+90, 12, b.H-90, rgb(0x5a3a2a))
	rect(dst, b.X+b.W-32, b.Y+90, 12, b.H-90, rgb(0x5a3a2a))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 6, rgb(top))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, shadeC(rgb(top), 1.15))
	rect(dst, b.X+20, b.Y-10, b.W-40, 56, rgb(0x8a6a4a)) // (le panneau à outils : rabot, ciseaux, scie)
	for k := 0; k < 5; k++ {
		x := b.X + 40 + float64(k)*(b.W-80)/4
		line(dst, x, b.Y, x, b.Y+30, 4, rgb(0x5a5a5e))
		rect(dst, x-5, b.Y+26, 10, 12, rgb(0xd8b07a))
	}
	// le rabot qui va et vient sur la planche
	d := 0.0
	if s.Working {
		d = math.Sin(t*5) * 40
	}
	roundRect(dst, cx-60, b.Y+50, 140, 16, 4, rgb(meubWood[s.Item]|0))
	roundRect(dst, cx-10+d, b.Y+36, 40, 18, 5, rgb(0x5a5a5e))
	rect(dst, cx-2+d, b.Y+28, 8, 10, rgb(0xd8b07a))
	if s.Working {
		for k := 0; k < 3; k++ {
			circle(dst, cx+40+d+float64(k)*8, b.Y+40-float64(k)*6, 4, rgba(0xf0dcb0, 0.8))
		}
	}
	for k, in := range s.Inputs { // ce qui attend sur l'établi
		if s.Buf[in] > 0 {
			drawItem(dst, in, b.X+36+float64(k)*40, b.Y+b.H-30, 14)
		}
	}
	drawItem(dst, s.Item, b.X+b.W-50, b.Y+24, 24)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+14, b.Y+12, 15, true, 0, rgb(0xffffff))
	}
}

// drawMeubExpo : un meuble exposé dans sa pièce (en grand), avec le nombre qu'il en reste.
func drawMeubExpo(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	c := b.C()
	ellipse(dst, c.X, b.Y+b.H, b.W*0.5, 14, rgba(0x000000, 0.18))
	if s.Stock > 0 {
		drawItem(dst, s.Item, c.X, c.Y-10, 52)
	} else {
		drawItem(dst, s.Item, c.X, c.Y-10, 52)
		roundRect(dst, c.X-60, c.Y-70, 120, 120, 14, rgba(0xf0e6d6, 0.7))
		roundRect(dst, c.X-34, b.Y-70, 68, 26, 6, rgb(0xe74c3c))
		say(dst, "VIDE", c.X, b.Y-57, 17, true, 0, rgb(0xffffff))
	}
	roundRect(dst, c.X-60, b.Y+b.H+4, 120, 26, 6, rgb(0xfff8e6))
	say(dst, itoa(s.Stock)+" / "+itoa(s.StockMax), c.X, b.Y+b.H+17, 16, true, 0, rgb(0x4a3a20))
}

// drawMeubTruck : un camion de livraison (cabine, caisse aux couleurs du magasin) ; on voit sa cargaison par la
// porte arrière quand il charge.
func drawMeubTruck(dst *ebiten.Image, tk *sim.MeubTruck, t float64) {
	x, y := tk.Pos.X, tk.Pos.Y
	fx := 1.0 // (vers la droite ; en revenant, vers la gauche)
	if tk.State == 5 {
		fx = -1
	}
	bump := 0.0
	if tk.Moving {
		bump = math.Abs(math.Sin(t*16)) * 1.2
	}
	ellipse(dst, x, y+4, 104, 13, rgba(0x000000, 0.25))
	// la caisse
	roundRect(dst, x-100-fx*10, y-112-bump, 150, 100, 8, rgb(0xf4ece0))
	rect(dst, x-100-fx*10, y-80-bump, 150, 22, rgb(meubBrun))
	say(dst, "MEUBLES", x-25-fx*10, y-69-bump, 15, true, 0, rgb(0xfff1c4))
	// la cabine
	cx := x + fx*68
	roundRect(dst, cx-30, y-80-bump, 60, 68, 10, rgb(0x2a5a8a))
	roundRect(dst, cx-18+fx*6, y-72-bump, 30, 24, 5, rgb(0xbfe3f5))
	circle(dst, cx+fx*28, y-30-bump, 5, rgb(0xfff3b0))
	for _, wx := range []float64{-70, -20, 68} {
		circle(dst, x+wx*fx, y-8, 15, rgb(0x2b2b2b))
		circle(dst, x+wx*fx, y-8, 6, rgb(0xb0b0b0))
	}
	if tk.State == 1 { // le chargement : le livreur va et vient entre le quai et le camion, un meuble dans les bras
		ph := math.Abs(math.Sin(t * 2.2))
		lk := lookFrom(5151 + tk.Slot)
		lk.shirt, lk.pants = meubBrun, 0x3a3a4a
		its := tk.LoadItems()
		var carry []sim.Item
		if len(its) > 0 && ph > 0.4 {
			carry = []sim.Item{its[int(t)%len(its)]}
		}
		drawPerson(dst, V{X: x - 30, Y: y - 130 - 60*ph}, V{Y: 1}, t, true, lk, carry)
	}
}

// meubDrawables : les camions de livraison, le train du bricolage quand il est là.
func (g *game) meubDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	for _, tk := range p.Meub.Trucks {
		tk := tk
		if tk.State == 4 {
			continue
		}
		ds = append(ds, drawable{x: tk.Pos.X, y: tk.Pos.Y + 10, fn: func() { drawMeubTruck(dst, tk, t) }})
	}
	if tr := p.MeubTrain(); tr != nil {
		x := tr.X
		moving := tr.State != 10
		cars := g.sim.BricoTrainCars()
		items := bricoTrainItems(g.sim.Place("bricolage"))
		ds = append(ds, drawable{x: x, y: sim.MeubTrainY + 40, fn: func() { drawTrainStyle(dst, x, sim.MeubTrainY, cars, items, moving, t, bricoStyle) }})
	}
	return ds
}

// drawItemMeub : les icônes du magasin de meubles et des bois rares (faux si ce n'en est pas une).
func drawItemMeub(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Teck || it > sim.CabinetEbene {
		return false
	}
	wood := rgb(meubWood[it])
	dk := shadeC(wood, 0.72)
	lt := shadeC(wood, 1.18)
	metal := rgb(0x5a5f66)
	switch it {
	case sim.Bureau, sim.Coffre, sim.Horloge:
		metal = rgb(0xc87a3a) // (le cuivre)
	case sim.CommodeAcajou, sim.CabinetEbene:
		metal = rgb(0xf2c230) // (l'or)
	}
	knob := func(kx, ky float64) { circle(dst, kx, ky, r*0.06, metal) }
	leg := func(lx, ly, h float64) { rect(dst, lx-r*0.05, ly, r*0.1, h, dk) }
	switch it {
	case sim.Teck, sim.Acajou, sim.Ebene: // une grume : l'écorce, les cernes
		roundRect(dst, x-r*0.9, y-r*0.4, r*1.8, r*0.8, r*0.4, rgb(0x5a3a22))
		ellipse(dst, x+r*0.7, y, r*0.3, r*0.4, lt)
		ring(dst, x+r*0.7, y, r*0.2, r*0.04, dk)
	case sim.Chaise: // une chaise : dossier à barreaux, assise, pieds
		rect(dst, x-r*0.35, y-r*0.9, r*0.1, r*1.7, dk)
		rect(dst, x+r*0.25, y-r*0.9, r*0.1, r*1.7, dk)
		for k := 0; k < 3; k++ {
			rect(dst, x-r*0.3, y-r*0.8+float64(k)*r*0.22, r*0.6, r*0.08, wood)
		}
		roundRect(dst, x-r*0.5, y, r*1.0, r*0.18, r*0.05, lt)
		leg(x-r*0.4, y+r*0.18, r*0.62)
		leg(x+r*0.4, y+r*0.18, r*0.62)
	case sim.TableManger, sim.TableTeck: // une table : le plateau, quatre pieds
		roundRect(dst, x-r*0.95, y-r*0.3, r*1.9, r*0.22, r*0.05, lt)
		rect(dst, x-r*0.95, y-r*0.1, r*1.9, r*0.08, dk)
		leg(x-r*0.8, y-r*0.02, r*0.85)
		leg(x+r*0.8, y-r*0.02, r*0.85)
		leg(x-r*0.45, y-r*0.02, r*0.7)
		leg(x+r*0.45, y-r*0.02, r*0.7)
		if it == sim.TableTeck { // (un vase dessus)
			roundRect(dst, x-r*0.1, y-r*0.65, r*0.2, r*0.35, r*0.08, rgb(0x3a8aa0))
		}
	case sim.Buffet, sim.Commode, sim.CommodeAcajou: // un meuble bas à tiroirs (le buffet : deux portes en haut)
		roundRect(dst, x-r*0.9, y-r*0.6, r*1.8, r*1.25, r*0.06, wood)
		rect(dst, x-r*0.95, y-r*0.68, r*1.9, r*0.1, dk)
		for k := 0; k < 3; k++ {
			yy := y - r*0.5 + float64(k)*r*0.38
			roundRect(dst, x-r*0.8, yy, r*1.6, r*0.32, r*0.04, lt)
			if it == sim.Buffet && k == 0 {
				line(dst, x, yy, x, yy+r*0.32, r*0.03, dk)
				knob(x-r*0.12, yy+r*0.16)
				knob(x+r*0.12, yy+r*0.16)
				continue
			}
			rect(dst, x-r*0.15, yy+r*0.13, r*0.3, r*0.06, metal)
		}
		leg(x-r*0.8, y+r*0.65, r*0.2)
		leg(x+r*0.8, y+r*0.65, r*0.2)
	case sim.TableChevet: // une table de chevet : un tiroir, une lampe
		roundRect(dst, x-r*0.45, y-r*0.2, r*0.9, r*0.75, r*0.05, wood)
		roundRect(dst, x-r*0.38, y-r*0.12, r*0.76, r*0.28, r*0.04, lt)
		knob(x, y+r*0.02)
		leg(x-r*0.38, y+r*0.55, r*0.35)
		leg(x+r*0.38, y+r*0.55, r*0.35)
		rect(dst, x-r*0.04, y-r*0.55, r*0.08, r*0.35, metal)
		polygon(dst, []V{{X: x - r*0.25, Y: y - r*0.55}, {X: x + r*0.25, Y: y - r*0.55}, {X: x + r*0.15, Y: y - r*0.9}, {X: x - r*0.15, Y: y - r*0.9}}, rgb(0xf2e0a0))
	case sim.Lit: // un lit : tête de lit, matelas de toile, oreiller, couverture
		roundRect(dst, x-r*0.95, y-r*0.8, r*0.22, r*1.4, r*0.08, wood)
		roundRect(dst, x-r*0.78, y-r*0.15, r*1.7, r*0.4, r*0.1, rgb(0xf4f0e6))
		roundRect(dst, x-r*0.72, y-r*0.32, r*0.45, r*0.22, r*0.1, rgb(0xffffff))
		roundRect(dst, x-r*0.25, y-r*0.2, r*1.15, r*0.42, r*0.1, rgb(0x6a8ac0))
		rect(dst, x-r*0.85, y+r*0.25, r*1.8, r*0.14, dk)
		leg(x-r*0.8, y+r*0.39, r*0.4)
		leg(x+r*0.8, y+r*0.39, r*0.4)
	case sim.Armoire: // une armoire : deux grandes portes, une corniche
		roundRect(dst, x-r*0.6, y-r*0.9, r*1.2, r*1.8, r*0.05, wood)
		rect(dst, x-r*0.66, y-r*0.98, r*1.32, r*0.12, dk)
		line(dst, x, y-r*0.86, x, y+r*0.86, r*0.04, dk)
		roundRect(dst, x-r*0.52, y-r*0.78, r*0.45, r*1.55, r*0.03, lt)
		roundRect(dst, x+r*0.07, y-r*0.78, r*0.45, r*1.55, r*0.03, lt)
		knob(x-r*0.1, y)
		knob(x+r*0.1, y)
	case sim.Etagere: // une étagère à livres : des planches, des livres de couleur
		rect(dst, x-r*0.7, y-r*0.9, r*0.1, r*1.8, dk)
		rect(dst, x+r*0.6, y-r*0.9, r*0.1, r*1.8, dk)
		cols := []uint32{0xc0392b, 0x2a5a8a, 0x3a7a3a, 0xd8a020, 0x6a3a8a}
		for k := 0; k < 4; k++ {
			yy := y - r*0.88 + float64(k)*r*0.45
			rect(dst, x-r*0.6, yy+r*0.38, r*1.2, r*0.07, wood)
			if k < 3 {
				for j := 0; j < 6; j++ {
					rect(dst, x-r*0.55+float64(j)*r*0.18, yy+r*0.08+float64((j+k)%2)*r*0.05, r*0.14, r*0.3-float64((j+k)%2)*r*0.05, rgb(cols[(j+k)%len(cols)]))
				}
			}
		}
	case sim.Fauteuil, sim.Canape: // un fauteuil, un canapé : dossier, accoudoirs, coussins de toile
		w := r * 0.75
		if it == sim.Canape {
			w = r * 1.0
		}
		fab := rgb(0xc8b89a)
		if it == sim.Canape {
			fab = rgb(0x8aa08a)
		}
		roundRect(dst, x-w, y-r*0.6, w*2, r*0.7, r*0.15, shadeC(fab, 0.85))
		roundRect(dst, x-w-r*0.1, y-r*0.2, r*0.3, r*0.7, r*0.12, fab)
		roundRect(dst, x+w-r*0.2, y-r*0.2, r*0.3, r*0.7, r*0.12, fab)
		n := 1
		if it == sim.Canape {
			n = 3
		}
		cw := (w*2 - r*0.4) / float64(n)
		for k := 0; k < n; k++ {
			roundRect(dst, x-w+r*0.2+float64(k)*cw, y+r*0.05, cw-r*0.05, r*0.35, r*0.1, shadeC(fab, 1.1))
		}
		leg(x-w+r*0.05, y+r*0.5, r*0.25)
		leg(x+w-r*0.05, y+r*0.5, r*0.25)
	case sim.Bureau: // un bureau : le plateau, un caisson à tiroirs, un encrier
		roundRect(dst, x-r*0.95, y-r*0.35, r*1.9, r*0.2, r*0.04, lt)
		roundRect(dst, x+r*0.2, y-r*0.15, r*0.7, r*0.95, r*0.04, wood)
		for k := 0; k < 3; k++ {
			rect(dst, x+r*0.25, y-r*0.08+float64(k)*r*0.3, r*0.6, r*0.25, lt)
			knob(x+r*0.55, y+r*0.04+float64(k)*r*0.3)
		}
		leg(x-r*0.85, y-r*0.15, r*0.95)
		roundRect(dst, x-r*0.6, y-r*0.6, r*0.25, r*0.25, r*0.05, rgb(0x2a2a4a))
		line(dst, x-r*0.45, y-r*0.6, x-r*0.3, y-r*0.9, r*0.04, rgb(0xf4f0e6))
	case sim.Coffre: // un coffre : couvercle bombé, ferrures et serrure en cuivre
		roundRect(dst, x-r*0.85, y-r*0.2, r*1.7, r*0.85, r*0.06, wood)
		roundRect(dst, x-r*0.88, y-r*0.6, r*1.76, r*0.5, r*0.25, lt)
		for _, dx := range []float64{-0.55, 0.55} {
			rect(dst, x+dx*r-r*0.06, y-r*0.6, r*0.12, r*1.25, metal)
		}
		roundRect(dst, x-r*0.12, y-r*0.2, r*0.24, r*0.3, r*0.05, metal)
		circle(dst, x, y-r*0.06, r*0.05, rgb(0x2a2a2a))
	case sim.Horloge: // une horloge comtoise : la caisse haute, le cadran, le balancier doré
		roundRect(dst, x-r*0.35, y-r*0.95, r*0.7, r*1.9, r*0.08, wood)
		circle(dst, x, y-r*0.62, r*0.26, rgb(0xf4ecd8))
		ring(dst, x, y-r*0.62, r*0.26, r*0.04, metal)
		line(dst, x, y-r*0.62, x+r*0.12, y-r*0.72, r*0.03, rgb(0x2a2a2a))
		line(dst, x, y-r*0.62, x, y-r*0.45, r*0.03, rgb(0x2a2a2a))
		roundRect(dst, x-r*0.2, y-r*0.25, r*0.4, r*0.95, r*0.06, rgba(0x2a1a10, 0.6))
		line(dst, x, y-r*0.22, x+r*0.06, y+r*0.45, r*0.03, metal)
		circle(dst, x+r*0.06, y+r*0.5, r*0.1, metal)
	case sim.CabinetEbene: // un cabinet : deux portes noires, des incrustations dorées, des pieds tournés
		roundRect(dst, x-r*0.7, y-r*0.85, r*1.4, r*1.4, r*0.05, wood)
		rect(dst, x-r*0.78, y-r*0.95, r*1.56, r*0.14, rgb(0x3a3230))
		line(dst, x, y-r*0.8, x, y+r*0.5, r*0.04, rgb(0x4a4240))
		for _, dx := range []float64{-0.35, 0.35} {
			ring(dst, x+dx*r, y-r*0.15, r*0.22, r*0.04, metal)
			circle(dst, x+dx*r, y-r*0.15, r*0.06, metal)
		}
		knob(x-r*0.08, y+r*0.1)
		knob(x+r*0.08, y+r*0.1)
		for _, dx := range []float64{-0.6, 0.6} {
			ellipse(dst, x+dx*r, y+r*0.68, r*0.08, r*0.14, metal)
		}
	}
	return true
}
