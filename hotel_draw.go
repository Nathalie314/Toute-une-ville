package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// L'hôtel (sim/hotel.go) : à gauche, le rez-de-chaussée (le restaurant du petit-déjeuner en haut, la réserve et
// la salle de pause au milieu, l'accueil et ses quatre guichets en bas, la porte) ; à droite, les quatre étages
// dessinés côte à côte (deux colonnes de cinq chambres de part et d'autre du couloir, l'ascenseur et l'office en
// bas du couloir).

const (
	hotBordeaux = 0x7a1f35
	hotGold     = 0xd9a63a
	hotNavy     = 0x23304f
	hotCream    = 0xf4ecd8
)

// les couleurs des meubles, du niveau 1 (pin clair) au niveau 5 (laqué blanc et or)
var hotFurnCol = [6]uint32{0, 0xd8b98a, 0xb07a4a, 0x7a4a2a, 0x4a2a1a, 0xf2ead8}
var hotFurnTrim = [6]uint32{0, 0xa88a5a, 0x7a5030, 0x4a2a1a, 0x2a160c, hotGold}

// les couleurs des panneaux des portes
var hotStateCol = map[int]uint32{sim.HrClosed: 0x8a8a8a, sim.HrToDo: 0xf08c2a, sim.HrReady: 0x3aa655, sim.HrBusy: 0xd23a3a}

// hotOwnStation : l'hôtel dessine lui-même son accueil.
func hotOwnStation(s *sim.Station) bool { return s.ID == "caisse" }

// hotelLook : les agents d'accueil (costume bleu nuit, gilet bordeaux), les hommes et femmes à tout faire (bleu
// de travail), le ménage (blouse lilas, tablier blanc).
func hotelLook(n int) look {
	lk := lookFrom(n)
	switch {
	case n >= 43000:
		lk.shirt, lk.pants, lk.vest, lk.badge = hotNavy, hotNavy, hotBordeaux, true
	case n >= 42000:
		lk.shirt, lk.apron, lk.pants = 0xa98bc9, 0xffffff, 0x4a4a5a
	default:
		lk.shirt, lk.pants, lk.apron = 0x2f5f9a, 0x2f5f9a, 0
		lk.hat, lk.hatC = 2, 0x2f5f9a
	}
	return lk
}

// hotelGround : la route, le trottoir, le bâtiment, les sols, les chambres et leurs meubles.
func (g *game) hotelGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	road(dst, tl, br, sim.RoadY)
	x0, x1 := sim.HotX0, sim.HotW-200
	// le trottoir et le parvis
	rect(dst, x0-200, sim.HotY1+26, x1-x0+400, sim.RoadY-sim.HotY1-26, rgb(0xd8d2c6))
	for x := x0 - 200; x < x1+200; x += 90 {
		line(dst, x, sim.HotY1+26, x, sim.RoadY, 1.2, rgba(0x9a948a, 0.5))
	}
	roundRect(dst, sim.HotDoorX-160, sim.HotY1+26, 320, sim.RoadY-sim.HotY1-40, 8, rgb(hotBordeaux)) // (le tapis rouge)
	rect(dst, sim.HotDoorX-140, sim.HotY1+26, 280, sim.RoadY-sim.HotY1-40, rgba(0xffffff, 0.06))
	// le bâtiment : le rez-de-chaussée, puis les étages
	slab(dst, x0-30, sim.HotY0-30, sim.HotLobbyW+60, sim.HotY1-sim.HotY0+56, 10, 12, 0xb9b2a6)
	for f := 0; f < sim.HotFloors; f++ {
		fx := sim.HotFloorX(f)
		slab(dst, fx-10, sim.HotY0-30, sim.HotFloorW+20, sim.HotY1-sim.HotY0+56, 10, 12, 0xb9b2a6)
		if f == 0 { // (la passerelle du rez-de-chaussée vers les étages : l'ascenseur)
			rect(dst, x0+sim.HotLobbyW+30, sim.HotY1-200, fx-x0-sim.HotLobbyW-40, 120, rgba(0x9a948a, 0.4))
		} else {
			rect(dst, fx-sim.HotFloorDX+sim.HotFloorW+10, sim.HotY1-200, sim.HotFloorDX-sim.HotFloorW-20, 120, rgba(0x9a948a, 0.4))
		}
	}
	// le restaurant : un parquet en point de Hongrie
	rect(dst, x0, sim.HotY0, sim.HotLobbyW, sim.HotRestY1-sim.HotY0, rgb(0xd9b88a))
	for y := sim.HotY0; y < sim.HotRestY1; y += 40 {
		for x := x0; x < x0+sim.HotLobbyW; x += 80 {
			o := 0.0
			if int((y-sim.HotY0)/40)%2 == 1 {
				o = 40
			}
			line(dst, x+o, y, x+o+40, y+40, 1, rgba(0x9a7a4a, 0.35))
		}
	}
	// le hall : du marbre clair, un damier
	rect(dst, x0, sim.HotRestY1, sim.HotLobbyW, sim.HotY1-sim.HotRestY1, rgb(0xeeeae2))
	for y := sim.HotRestY1; y < sim.HotY1; y += 100 {
		for x := x0; x < x0+sim.HotLobbyW; x += 100 {
			if (int((x-x0)/100)+int((y-sim.HotRestY1)/100))%2 == 0 {
				rect(dst, x, y, 100, 100, rgb(0xdcd6ca))
			}
		}
	}
	// le long tapis de l'allée, du hall au restaurant
	rect(dst, sim.HotAisleX-140, sim.HotRestY1, 280, sim.HotY1-sim.HotRestY1, rgb(hotBordeaux))
	rect(dst, sim.HotAisleX-128, sim.HotRestY1, 256, sim.HotY1-sim.HotRestY1, rgb(0x8f2a42))
	line(dst, sim.HotAisleX, sim.HotRestY1, sim.HotAisleX, sim.HotY1, 3, rgba(hotGold, 0.5)) // (deux voies)
	// la réserve (béton) et la salle de pause (moquette)
	rect(dst, x0+20, sim.HotResY0, 1010, sim.HotResY1-sim.HotResY0, rgb(0xb8b4ac))
	strokeRect(dst, x0+20, sim.HotResY0, 1010, sim.HotResY1-sim.HotResY0, 6, rgb(0x6a6660))
	say(dst, "Réserve", x0+525, sim.HotResY0+28, 24, true, 0, rgb(0x3a3630))
	rect(dst, 1470, sim.HotResY0, 910, sim.HotResY1-sim.HotResY0, rgb(0x8a9ab0))
	strokeRect(dst, 1470, sim.HotResY0, 910, sim.HotResY1-sim.HotResY0, 6, rgb(0x4a5a70))
	say(dst, "Salle de pause", 1925, sim.HotResY0+28, 24, true, 0, rgb(0xffffff))
	// le mur entre le restaurant et le hall (une large ouverture sur l'allée)
	rect(dst, x0, sim.HotRestY1-10, sim.HotAisleX-150-x0, 20, rgb(0xcfc7ba))
	rect(dst, sim.HotAisleX+150, sim.HotRestY1-10, x0+sim.HotLobbyW-sim.HotAisleX-150, 20, rgb(0xcfc7ba))
	// les tables du restaurant (nappes blanches)
	for k := 0; k < sim.HotSeats/2; k++ {
		t := sim.HotTable(k)
		ellipse(dst, t.C().X+5, t.Y+t.H+6, t.W*0.55, 10, rgba(0x000000, 0.15))
		roundRect(dst, t.X, t.Y, t.W, t.H, 14, rgb(0xffffff))
		strokeRect(dst, t.X+6, t.Y+6, t.W-12, t.H-12, 1.5, rgba(hotGold, 0.6))
		circle(dst, t.C().X, t.C().Y, 9, rgb(0xd04a6a)) // (une fleur)
		for s := 0; s < 2; s++ {
			at := sim.HotSeat(2*k + s)
			roundRect(dst, at.X-22, at.Y-24, 44, 48, 10, rgb(hotBordeaux))
		}
	}
	// les étages
	for f := 0; f < sim.HotFloors; f++ {
		g.hotFloorGround(dst, p, f, tl, br)
	}
	// l'enseigne, au-dessus de la porte, et ses étoiles
	cx := sim.HotDoorX
	tw := textWidth(tr.T("HÔTEL"), 34, true) + 120
	roundRect(dst, cx-tw/2, sim.HotY1+36, tw, 60, 10, rgb(hotBordeaux))
	strokeRect(dst, cx-tw/2+5, sim.HotY1+41, tw-10, 50, 2, rgb(hotGold))
	say(dst, "HÔTEL", cx, sim.HotY1+60, 34, true, 0, rgb(hotCream))
	st := p.HotStars()
	for i := 0; i < 5; i++ {
		c := uint32(0x6a4a50)
		if i < st {
			c = hotGold
		}
		hotStar(dst, cx-48+float64(i)*24, sim.HotY1+84, 8, c)
	}
	// la porte tournante
	rect(dst, cx-110, sim.HotY1-8, 220, 26, rgb(0x9fc6d8))
	strokeRect(dst, cx-110, sim.HotY1-8, 220, 26, 3, rgb(hotGold))
}

// hotStar : une étoile à cinq branches.
func hotStar(dst *ebiten.Image, x, y, r float64, c uint32) {
	for k := 0; k < 5; k++ {
		a := -math.Pi/2 + float64(k)*2*math.Pi/5
		line(dst, x, y, x+r*math.Cos(a), y+r*math.Sin(a), r*0.7, rgb(c))
	}
	circle(dst, x, y, r*0.45, rgb(c))
}

// hotFloorGround : un étage (le couloir, les chambres, l'ascenseur, l'office).
func (g *game) hotFloorGround(dst *ebiten.Image, p *sim.Place, f int, tl, br V) {
	fx := sim.HotFloorX(f)
	if fx > br.X+50 || fx+sim.HotFloorW < tl.X-50 {
		return
	}
	rect(dst, fx, sim.HotY0, sim.HotFloorW, sim.HotY1-sim.HotY0, rgb(0xcfc7ba))
	// le couloir : une moquette à motifs
	cx := sim.HotCorX(f)
	rect(dst, cx-sim.HotCorW/2, sim.HotY0, sim.HotCorW, sim.HotY1-sim.HotY0, rgb(0x2f4a6a))
	for y := sim.HotY0 + 30; y < sim.HotY1; y += 80 {
		ellipse(dst, cx, y, 30, 14, rgba(hotGold, 0.35))
	}
	// le palier, en bas : l'ascenseur et l'office
	rect(dst, fx+10, sim.HotY1-170, sim.HotFloorW-20, 160, rgb(0x3a5578))
	lf := sim.HotLift(f)
	g.hotLiftDoor(dst, lf.X, lf.Y+40, f+1)
	g.hotCart(dst, p, f, sim.HotOfficeBody(f))
	// le nom de l'étage, et l'étoile qu'il lui faut
	open := f < p.HotFloorsOpen()
	lab := tr.F("Étage {n}", "n", itoa(f+1))
	roundRect(dst, fx+20, sim.HotY1-150, 200, 46, 10, rgba(0x000000, 0.35))
	say(dst, lab, fx+120, sim.HotY1-127, 22, true, 0, rgb(0xffffff))
	if !open {
		roundRect(dst, fx+20, sim.HotY1-96, 260, 40, 10, rgba(0x6a1a1a, 0.7))
		say(dst, tr.F("Il faut {n} étoiles", "n", itoa(f+1)), fx+150, sim.HotY1-76, 17, true, 0, rgb(0xffe0a0))
	}
	for k := 0; k < sim.HotPerFloor; k++ {
		g.hotRoomGround(dst, p, f*sim.HotPerFloor+k)
	}
}

// hotCart : le chariot de ménage (le linge plié, le savon, le papier, les truffes ; un sac pour le linge sale).
// (ce qui manque est pâle ; à côté, ce qu'il en reste)
func (g *game) hotCart(dst *ebiten.Image, p *sim.Place, f int, b sim.Rect) {
	ellipse(dst, b.C().X+4, b.Y+b.H+6, b.W*0.6, 9, rgba(0x000000, 0.22))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0xd8dce4))
	strokeRect(dst, b.X, b.Y, b.W, b.H, 3, rgb(0x8a909a))
	roundRect(dst, b.X+8, b.Y+b.H-36, b.W-16, 30, 8, rgb(0xa98bc9)) // (le sac du linge sale)
	for i, it := range sim.HotCartItems {
		x, y := b.X+20+float64(i%2)*30, b.Y+18+float64(i/2)*30
		drawItem(dst, it, x, y, 10)
		if p.HotCart(f, it) == 0 {
			circle(dst, x, y, 12, rgba(0xd8dce4, 0.75))
		}
	}
	for _, wy := range []float64{b.Y + 10, b.Y + b.H - 10} {
		circle(dst, b.X-3, wy, 6, rgb(0x2b2b2b))
		circle(dst, b.X+b.W+3, wy, 6, rgb(0x2b2b2b))
	}
}

// hotLiftDoor : les portes de l'ascenseur (et le numéro de l'étage).
func (g *game) hotLiftDoor(dst *ebiten.Image, x, y float64, n int) {
	roundRect(dst, x-80, y-90, 160, 100, 8, rgb(0x6a6a72))
	rect(dst, x-62, y-78, 60, 88, rgb(0xb8bcc4))
	rect(dst, x+2, y-78, 60, 88, rgb(0xb8bcc4))
	line(dst, x, y-78, x, y+10, 2, rgb(0x55585e))
	roundRect(dst, x-22, y-112, 44, 22, 5, rgb(0x1a1a1a))
	say(dst, itoa(n), x, y-101, 15, true, 0, rgb(0xff9a3a))
}

// hotRoomGround : une chambre (vide si pas achetée).
func (g *game) hotRoomGround(dst *ebiten.Image, p *sim.Place, n int) {
	r := sim.HotRoom(n)
	st := p.HotState(n)
	if st == sim.HrNone {
		rect(dst, r.X, r.Y, r.W, r.H, rgb(0xa8a298))
		strokeRect(dst, r.X, r.Y, r.W, r.H, 5, rgb(0x8a8478))
		say(dst, tr.F("Chambre {n}", "n", itoa(n+1)), r.C().X, r.Y+30, 18, true, 0, rgba(0x3a3630, 0.6))
		return
	}
	// le parquet, les murs
	rect(dst, r.X, r.Y, r.W, r.H, rgb(0xe2c9a0))
	for y := r.Y + 30; y < r.Y+r.H; y += 30 {
		line(dst, r.X, y, r.X+r.W, y, 1, rgba(0xa8875a, 0.3))
	}
	strokeRect(dst, r.X, r.Y, r.W, r.H, 7, rgb(0xf0e8dc))
	// la porte, sur le couloir, et son panneau
	right := sim.HotRoomCol(n) == 0
	dx := r.X + r.W - 4
	if !right {
		dx = r.X - 4
	}
	rect(dst, dx, r.Y+r.H/2-50, 8, 100, rgb(0x7a4a2a))
	px := r.X + r.W + 24
	if !right {
		px = r.X - 24
	}
	roundRect(dst, px-22, r.Y+r.H/2-110, 44, 44, 8, rgb(hotStateCol[st]))
	say(dst, itoa(n+1), px, r.Y+r.H/2-88, 17, true, 0, rgb(0xffffff))
	// la salle de bain (la douche, le lavabo, les toilettes ; la serviette, le savon), puis la chambre
	g.hotBathroom(dst, p, n)
	r = sim.HotBedroom(n)
	// le tapis
	mx := func(x, w float64) float64 { // (la colonne de droite : en miroir)
		if right {
			return r.X + x
		}
		return r.X + r.W - x - w
	}
	roundRect(dst, mx(6, 340), r.Y+120, 340, 260, 18, rgba(hotBordeaux, 0.25))
	// les meubles : le lit, la table de chevet, l'armoire, la table, la chaise
	bed := sim.Rect{X: mx(6, 240), Y: r.Y + 150, W: 240, H: 200}
	chev := sim.Rect{X: mx(6, 80), Y: r.Y + 60, W: 80, H: 70}
	arm := sim.Rect{X: mx(330, 170), Y: r.Y + 20, W: 170, H: 70}
	// (la table dans l'angle du bas, côté couloir ; la chaise devant sa longueur)
	tab := sim.Rect{X: mx(r.W-156, 150), Y: r.Y + r.H - 92, W: 150, H: 86}
	chair := sim.Rect{X: tab.C().X - 30, Y: tab.Y - 66, W: 60, H: 56}
	lvl := func(f int) int { l, _ := p.HotFurn(n, f); return l }
	// le lit
	if l := lvl(sim.HfLit); l > 0 {
		ellipse(dst, bed.C().X+6, bed.Y+bed.H+6, bed.W*0.5, 10, rgba(0x000000, 0.18))
		roundRect(dst, bed.X, bed.Y, bed.W, bed.H, 10, rgb(hotFurnCol[l]))
		hx := bed.X + 6
		if !right {
			hx = bed.X + bed.W - 40
		}
		roundRect(dst, hx, bed.Y-6, 34, bed.H+12, 8, rgb(hotFurnTrim[l])) // (la tête de lit)
		inX := bed.X + 44
		if !right {
			inX = bed.X + 10
		}
		if p.HotHasDrap(n) {
			roundRect(dst, inX, bed.Y+10, bed.W-54, bed.H-20, 8, rgb(0xffffff))
			roundRect(dst, inX+(bed.W-54)*0.35, bed.Y+10, (bed.W-54)*0.65, bed.H-20, 8, rgb(0xc8d8f0)) // (la couette)
			if !right {
				roundRect(dst, inX, bed.Y+10, (bed.W-54)*0.65, bed.H-20, 8, rgb(0xc8d8f0))
			}
		} else {
			roundRect(dst, inX, bed.Y+10, bed.W-54, bed.H-20, 8, rgb(0xd8d0c0)) // (le matelas nu)
			for y := bed.Y + 26; y < bed.Y+bed.H-14; y += 22 {
				line(dst, inX+6, y, inX+bed.W-60, y, 2, rgba(0xa8a090, 0.6))
			}
		}
		// les oreillers
		ox := inX + 6
		if !right {
			ox = inX + bed.W - 54 - 52
		}
		roundRect(dst, ox, bed.Y+22, 46, 70, 10, rgb(0xfaf6ee))
		roundRect(dst, ox, bed.Y+bed.H-92, 46, 70, 10, rgb(0xfaf6ee))
		hotLvlTag(dst, bed.C().X, bed.Y+bed.H+14, l)
	} else {
		hotEmpty(dst, bed, sim.Lit)
	}
	// la table de chevet (la truffe, le savon)
	if l := lvl(sim.HfChevet); l > 0 {
		roundRect(dst, chev.X, chev.Y, chev.W, chev.H, 6, rgb(hotFurnCol[l]))
		strokeRect(dst, chev.X+4, chev.Y+4, chev.W-8, chev.H-8, 2, rgb(hotFurnTrim[l]))
		if p.HotHasAmen(n, sim.HaTruffe) {
			drawItem(dst, sim.Truffes, chev.C().X, chev.C().Y, 13)
		}
		hotLvlTag(dst, chev.C().X, chev.Y-12, l)
	} else {
		hotEmpty(dst, chev, sim.TableChevet)
	}
	// l'armoire
	if l := lvl(sim.HfArmoire); l > 0 {
		ellipse(dst, arm.C().X+4, arm.Y+arm.H+4, arm.W*0.5, 8, rgba(0x000000, 0.18))
		roundRect(dst, arm.X, arm.Y, arm.W, arm.H, 6, rgb(hotFurnCol[l]))
		line(dst, arm.C().X, arm.Y+6, arm.C().X, arm.Y+arm.H-6, 2, rgb(hotFurnTrim[l]))
		circle(dst, arm.C().X-8, arm.C().Y, 4, rgb(hotGold))
		circle(dst, arm.C().X+8, arm.C().Y, 4, rgb(hotGold))
		hotLvlTag(dst, arm.C().X, arm.Y+arm.H+14, l)
	} else {
		hotEmpty(dst, arm, sim.Armoire)
	}
	// la table (la feuille et le crayon)
	if l := lvl(sim.HfTable); l > 0 {
		ellipse(dst, tab.C().X+4, tab.Y+tab.H+4, tab.W*0.5, 8, rgba(0x000000, 0.18))
		roundRect(dst, tab.X, tab.Y, tab.W, tab.H, 8, rgb(hotFurnCol[l]))
		strokeRect(dst, tab.X+5, tab.Y+5, tab.W-10, tab.H-10, 2, rgb(hotFurnTrim[l]))
		hotLvlTag(dst, tab.C().X, tab.Y-12, l)
	} else {
		hotEmpty(dst, tab, sim.TableManger)
	}
	if p.HotHasAmen(n, sim.HaFeuille) {
		rect(dst, tab.C().X-30, tab.C().Y-20, 40, 50, rgb(0xffffff))
		strokeRect(dst, tab.C().X-30, tab.C().Y-20, 40, 50, 1, rgb(0xb0b0b0))
	}
	if p.HotHasAmen(n, sim.HaCrayon) {
		line(dst, tab.C().X+18, tab.C().Y-18, tab.C().X+30, tab.C().Y+24, 4, rgb(0xf2c230))
	}
	// la chaise
	if l := lvl(sim.HfChaise); l > 0 {
		roundRect(dst, chair.X, chair.Y, chair.W, chair.H, 8, rgb(hotFurnCol[l]))
		rect(dst, chair.X-4, chair.Y-4, chair.W+8, 12, rgb(hotFurnTrim[l])) // (le dossier, à l'opposé de la table)
	} else {
		hotEmpty(dst, chair, sim.Chaise)
	}
	// le client qui dort
	if c := p.Hot.Occ[n]; c != nil && c.Sleeping() && l1(p, n) {
		lk := lookFrom(c.A.Look)
		hx := bed.X + 70
		if !right {
			hx = bed.X + bed.W - 70
		}
		circle(dst, hx, bed.C().Y, 22, rgb(lk.skin))
		ellipse(dst, hx-6, bed.C().Y, 16, 20, rgb(lk.hair))
		zz := math.Mod(g.t, 2)
		say(dst, "z", hx+30, bed.C().Y-40-zz*12, 18+zz*4, true, 0, rgba(0x2b3a67, 1-zz/2))
		say(dst, "Z", hx+50, bed.C().Y-70-zz*12, 22+zz*4, true, 0, rgba(0x2b3a67, 0.8-zz/3))
	}
}

// hotBathroom : la salle de bain d'une chambre, vue de dessus (d'après celle de la prison) : un carrelage en damier,
// la douche (petit carrelage, caniveau, pommeau, paroi vitrée), le lavabo et son miroir, les toilettes ; la
// serviette sur son porte-serviettes et le savon sur le lavabo, quand le ménage les a posés.
func (g *game) hotBathroom(dst *ebiten.Image, p *sim.Place, n int) {
	b := sim.HotBath(n)
	in := b
	in.X, in.Y, in.W, in.H = b.X+6, b.Y+6, b.W-12, b.H-12
	const sq = 24.0
	for yy := in.Y; yy < in.Y+in.H; yy += sq {
		for xx := in.X; xx < in.X+in.W; xx += sq {
			c := rgb(0xeef1f3)
			if (int((xx-in.X)/sq)+int((yy-in.Y)/sq))%2 == 0 {
				c = rgb(0xc9d3da)
			}
			rect(dst, xx, yy, math.Min(sq, in.X+in.W-xx), math.Min(sq, in.Y+in.H-yy), c)
		}
	}
	// la douche, en haut
	sh := 150.0
	rect(dst, in.X, in.Y, in.W, sh, rgb(0xcfd8de))
	for yy := in.Y; yy < in.Y+sh; yy += 10 {
		line(dst, in.X, yy, in.X+in.W, yy, 1, rgba(0xffffff, 0.6))
	}
	for xx := in.X; xx < in.X+in.W; xx += 10 {
		line(dst, xx, in.Y, xx, in.Y+sh, 1, rgba(0xffffff, 0.6))
	}
	rect(dst, in.C().X-40, in.Y+sh-26, 80, 8, rgb(0x8a9097))
	for xx := in.C().X - 36; xx < in.C().X+36; xx += 6 {
		rect(dst, xx, in.Y+sh-24, 2, 4, rgb(0x5a5f66))
	}
	rect(dst, in.C().X-2, in.Y+2, 4, 18, rgb(0xb0b6bc))
	circle(dst, in.C().X, in.Y+24, 11, rgb(0xc8ced4))
	circle(dst, in.C().X, in.Y+24, 7, rgb(0x9aa3ad))
	rect(dst, in.X, in.Y+sh-3, in.W*0.62, 6, rgba(0xb8dcef, 0.85)) // (la paroi vitrée)
	rect(dst, in.X, in.Y+sh-3, in.W*0.62, 2, rgba(0xffffff, 0.85))
	// le lavabo et son miroir, au milieu, contre le mur du fond
	wall := in.X + 4 // (le mur du fond : à gauche pour la colonne de gauche)
	dir := 1.0
	if sim.HotRoomCol(n) == 1 {
		wall, dir = in.X+in.W-4, -1
	}
	ly := in.Y + sh + 120
	rect(dst, math.Min(wall, wall+dir*8), ly-60, 8, 120, rgb(0xcfe6f2))  // (le miroir)
	rect(dst, math.Min(wall, wall+dir*70), ly-48, 70, 96, rgb(0xe8e2d8)) // (le meuble du lavabo)
	ellipse(dst, wall+dir*38, ly, 30, 38, rgb(0xffffff))
	ellipse(dst, wall+dir*40, ly, 19, 26, rgb(0xdfe6ea))
	circle(dst, wall+dir*40, ly, 3.5, rgb(0x9aa3ad))
	rect(dst, math.Min(wall+dir*6, wall+dir*22), ly-4, 16, 8, rgb(0xb0b6bc))
	if p.HotHasAmen(n, sim.HaSavon) {
		drawItem(dst, sim.SavonRose, wall+dir*36, ly-58, 13)
	}
	// les toilettes, en bas, contre le mur du fond
	ty := in.Y + in.H - 70
	rect(dst, math.Min(wall, wall+dir*30), ty-30, 30, 60, rgb(0xf4f6f8))
	strokeRect(dst, math.Min(wall, wall+dir*30), ty-30, 30, 60, 2, rgb(0xb8c0c8))
	ellipse(dst, wall+dir*62, ty, 34, 26, rgb(0xf4f6f8))
	ellipse(dst, wall+dir*64, ty, 22, 16, rgb(0xb8d4e6))
	// le porte-serviettes, contre la cloison du bas de la douche (côté chambre), et la serviette
	tx := in.X + in.W - 70
	if sim.HotRoomCol(n) == 1 {
		tx = in.X + 10
	}
	ry := in.Y + sh + 24
	rect(dst, tx, ry, 60, 5, rgb(0xb0b6bc))
	if p.HotHasAmen(n, sim.HaServiette) {
		roundRect(dst, tx+4, ry, 52, 70, 6, rgb(0x9ad0e8))
		line(dst, tx+8, ry+56, tx+52, ry+56, 3, rgb(0x6aa8c8))
	}
	// la cloison et la porte de la salle de bain (vers la chambre)
	cx := b.X + b.W
	if sim.HotRoomCol(n) == 1 {
		cx = b.X
	}
	rect(dst, cx-4, b.Y, 8, b.H, rgb(0xf0e8dc))
	rect(dst, cx-4, b.Y+b.H-115, 8, 90, rgb(0xe2c9a0)) // (en bas : loin du lit, qui est contre ce mur)
}

func l1(p *sim.Place, n int) bool { l, _ := p.HotFurn(n, sim.HfLit); return l > 0 }

// hotEmpty : la place d'un meuble qui manque (un contour en pointillés, l'icône pâle).
func hotEmpty(dst *ebiten.Image, r sim.Rect, it sim.Item) {
	for x := r.X; x < r.X+r.W; x += 16 {
		line(dst, x, r.Y, math.Min(x+8, r.X+r.W), r.Y, 2, rgba(0x6a5a4a, 0.5))
		line(dst, x, r.Y+r.H, math.Min(x+8, r.X+r.W), r.Y+r.H, 2, rgba(0x6a5a4a, 0.5))
	}
	for y := r.Y; y < r.Y+r.H; y += 16 {
		line(dst, r.X, y, r.X, math.Min(y+8, r.Y+r.H), 2, rgba(0x6a5a4a, 0.5))
		line(dst, r.X+r.W, y, r.X+r.W, math.Min(y+8, r.Y+r.H), 2, rgba(0x6a5a4a, 0.5))
	}
}

// hotLvlTag : le niveau d'un meuble (des petites étoiles).
func hotLvlTag(dst *ebiten.Image, x, y float64, l int) {
	w := float64(l)*14 + 8
	roundRect(dst, x-w/2, y-9, w, 18, 8, rgba(0x2b2140, 0.7))
	for i := 0; i < l; i++ {
		hotStar(dst, x-w/2+11+float64(i)*14, y, 5, hotGold)
	}
}

// hotelDrawables : l'accueil, les buffets, la réserve, le personnel, les clients, les taxis.
func (g *game) hotelDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable) []drawable {
	t := g.t
	h := p.Hot
	// les guichets de l'accueil
	for d := 0; d < sim.HotDesks; d++ {
		b := sim.HotDeskBody(d)
		d := d
		ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawHotDesk(dst, b, d, p.HotDeskHired(d)) }})
		if p.HotDeskHired(d) {
			at := sim.HotDeskBack(d)
			a := h.Desk[d]
			ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() {
				lk := hotelLook(a.Look)
				drawPerson(dst, at, V{Y: 1}, 0, false, lk, nil)
			}})
		}
	}
	// le grand panneau des étoiles et la plante du hall, la cabine de l'ascenseur
	lb := sim.HotLiftBody()
	ds = append(ds, drawable{x: lb.C().X, y: lb.Y + lb.H, fn: func() { g.hotLiftDoor(dst, sim.HotLiftLobby.X, sim.HotLiftLobby.Y-20, 0) }})
	for _, at := range []V{{X: sim.HotX0 + 80, Y: sim.HotY1 - 60}, {X: sim.HotX0 + sim.HotLobbyW - 80, Y: sim.HotY1 - 60}, {X: sim.HotX0 + 80, Y: sim.HotRestY1 - 40}, {X: 2300, Y: sim.HotRestY1 - 40}} {
		at := at
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { upright(at.X, at.Y, func() { drawHotPalm(dst, at) }) }})
	}
	// les buffets achetés
	for k, it := range sim.HotBreakfast {
		if !p.HotHasBuffet(k) {
			continue
		}
		b := sim.HotBuffet(k)
		it := it
		ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawHotBuffet(dst, b, it, p.HotStock(it), p.HotStockMax()) }})
	}
	// la réserve
	for k, it := range sim.HotReserve {
		b := sim.HotResPal(k)
		it := it
		ds = append(ds, drawable{x: b.C().X, y: b.Y + b.H, fn: func() { drawHotPallet(dst, b, it, p.HotStock(it)) }})
	}
	// le personnel
	for f := 0; f < sim.HotFloors; f++ {
		if p.HotHandyLevel(f) > 0 {
			ds = g.hotStaffDrawable(dst, ds, h.Handy[f], p.HotHandyLevel(f), t)
		}
		if p.HotCleanHired(f) {
			ds = g.hotStaffDrawable(dst, ds, h.Clean[f], 0, t)
		}
	}
	// les clients
	for _, c := range h.Clients {
		c := c
		if !c.Visible() || c.Sleeping() {
			continue
		}
		a := c.A
		ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() {
			lk := lookFrom(a.Look)
			lk.woman = c.Woman
			if !c.Woman {
				lk.skirt = 0
			}
			lk.sit = c.Eating()
			lk.stool = c.Eating()
			var carry []sim.Item
			if c.Breakfast() && len(c.Ate) > 0 {
				carry = c.Ate[len(c.Ate)-1:]
			}
			drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving, lk, carry)
		}})
		if c.Breakfast() || c.Leaving() || c.Angry {
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y + 2000, fn: func() { drawHotWants(dst, c) }})
		} else if w, pt := c.Waiting(); w && pt < 0.95 {
			ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y + 2000, fn: func() { drawPatience(dst, a.Pos.X, a.Pos.Y-150, pt) }})
		}
	}
	// les taxis, et la camionnette des fournitures
	for _, tx := range h.Taxis {
		tx := tx
		ds = append(ds, drawable{x: tx.Pos.X, y: tx.Pos.Y, fn: func() { drawHotTaxi(dst, tx, t) }})
	}
	if h.Van > 0 {
		at := V{X: sim.HotX0 + 1700, Y: sim.RoadY + 40}
		ds = append(ds, drawable{x: at.X, y: at.Y, fn: func() { drawHotVan(dst, at) }})
	}
	return ds
}

func (g *game) hotStaffDrawable(dst *ebiten.Image, ds []drawable, s *sim.HotStaff, lvl int, t float64) []drawable {
	a := s.A
	if a.Pos.X == 0 && a.Pos.Y == 0 {
		return ds
	}
	ds = append(ds, drawable{x: a.Pos.X, y: a.Pos.Y, fn: func() {
		lk := hotelLook(a.Look)
		lk.woman = s.Woman
		if s.Woman && s.Clean {
			lk.skirt = 0xa98bc9
		}
		if s.Working {
			lk.armsUp = math.Mod(t, 0.8) < 0.4
		}
		drawPerson(dst, a.Pos, a.Face, a.WalkT, a.Moving, lk, a.Carry)
		if lvl > 0 { // (le niveau de l'homme ou la femme à tout faire, au-dessus de lui)
			hotLvlTag(dst, a.Pos.X, a.Pos.Y-150, lvl)
		}
	}})
	return ds
}

// drawPatience : une petite jauge (vert, orange, rouge).
func drawPatience(dst *ebiten.Image, x, y, pt float64) {
	pc := uint32(0x7ed957)
	if pt < 0.5 {
		pc = 0xf5a623
	}
	if pt < 0.25 {
		pc = 0xff5a4a
	}
	roundRect(dst, x-40, y, 80, 8, 4, rgba(0x000000, 0.25))
	roundRect(dst, x-40, y, 80*pt, 8, 4, rgb(pc))
}

// drawHotWants : au petit-déjeuner, ses trois envies (pâles s'il ne les a pas trouvées) ; en partant, son visage.
func drawHotWants(dst *ebiten.Image, c *sim.HotClient) {
	x, y := c.A.Pos.X, c.A.Pos.Y-170
	if c.Breakfast() && len(c.Wants) > 0 {
		w := float64(len(c.Wants))*36 + 12
		roundRect(dst, x-w/2, y-20, w, 40, 12, rgba(0xffffff, 0.93))
		for i, it := range c.Wants {
			ix := x - w/2 + 24 + float64(i)*36
			drawItem(dst, it, ix, y, 13)
			if c.Got(it) {
				circle(dst, ix+11, y+11, 7, rgb(0x3aa655))
			}
		}
		return
	}
	hc, smile := uint32(0xf5c542), true
	switch c.Happy {
	case 2:
		hc, smile = 0xe0a060, false
	case 0:
		return
	}
	circle(dst, x, y, 16, rgb(hc))
	circle(dst, x-6, y-4, 2.2, rgb(0x3a2a22))
	circle(dst, x+6, y-4, 2.2, rgb(0x3a2a22))
	if smile {
		line(dst, x-7, y+5, x, y+9, 2, rgb(0x3a2a22))
		line(dst, x, y+9, x+7, y+5, 2, rgb(0x3a2a22))
	} else {
		line(dst, x-7, y+9, x, y+5, 2, rgb(0x3a2a22))
		line(dst, x, y+5, x+7, y+9, 2, rgb(0x3a2a22))
	}
	if c.Happy == 3 { // (le pourboire)
		circle(dst, x+24, y-14, 10, rgb(hotGold))
		say(dst, "+", x+24, y-14, 14, true, 0, rgb(0xffffff))
	}
}

// drawHotDesk : un guichet de l'accueil (bois sombre, plateau de marbre, une sonnette).
func drawHotDesk(dst *ebiten.Image, b sim.Rect, d int, hired bool) {
	ellipse(dst, b.C().X+6, b.Y+b.H+10, b.W*0.55, 12, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0x4a2a1a))
	roundRect(dst, b.X-4, b.Y-6, b.W+8, 22, 6, rgb(0xeae4dc))
	circle(dst, b.X+30, b.Y+4, 8, rgb(hotGold))
	rect(dst, b.X+b.W-60, b.Y-14, 40, 14, rgb(0x2b2b33))
	if !hired {
		if d == 0 {
			say(dst, "Accueil", b.C().X, b.Y+b.H+16, 15, true, 0, rgb(0x4a2a1a))
		} else {
			roundRect(dst, b.C().X-40, b.Y+20, 80, 26, 6, rgba(0x000000, 0.35))
			say(dst, "Fermé", b.C().X, b.Y+33, 14, true, 0, rgb(0xffffff))
		}
	}
}

// drawHotBuffet : un buffet (une nappe, des plats, le produit, ce qu'il en reste).
func drawHotBuffet(dst *ebiten.Image, b sim.Rect, it sim.Item, n, max int) {
	ellipse(dst, b.C().X+4, b.Y+b.H+6, b.W*0.55, 9, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 8, rgb(0xffffff))
	rect(dst, b.X, b.Y+b.H-22, b.W, 22, rgb(hotBordeaux))
	shown := min(4, (n+2)/3)
	for i := 0; i < shown; i++ {
		drawItem(dst, it, b.X+22+float64(i%2)*48, b.Y+24+float64(i/2)*30, 14)
	}
	if n == 0 {
		drawItem(dst, it, b.C().X, b.Y+38, 14)
		rect(dst, b.X+4, b.Y+4, b.W-8, b.H-30, rgba(0xffffff, 0.55))
	}
	say(dst, itoa(n), b.C().X, b.Y+b.H-11, 14, true, 0, rgb(0xffffff))
}

// drawHotPallet : une palette de la réserve.
func drawHotPallet(dst *ebiten.Image, b sim.Rect, it sim.Item, n int) {
	ellipse(dst, b.C().X+6, b.Y+b.H+6, b.W*0.55, 10, rgba(0x000000, 0.18))
	roundRect(dst, b.X, b.Y, b.W, b.H, 6, rgb(0xa77d4f))
	for y := b.Y + 12; y < b.Y+b.H; y += 30 {
		rect(dst, b.X+6, y, b.W-12, 8, rgb(0x8a6238))
	}
	k := min(4, (n+4)/5)
	for i := 0; i < k; i++ {
		cx := b.X + 30 + float64(i%2)*60
		cy := b.Y + b.H - 28 - float64(i/2)*34
		roundRect(dst, cx-24, cy-16, 48, 32, 4, rgb(0xd9b98a))
		strokeRect(dst, cx-24, cy-16, 48, 32, 2, rgb(0x8a6238))
	}
	drawItem(dst, it, b.X+26, b.Y+22, 16)
	roundRect(dst, b.X+b.W-50, b.Y+6, 44, 26, 8, rgba(0x2b2140, 0.85))
	say(dst, itoa(n), b.X+b.W-28, b.Y+19, 16, true, 0, rgb(0xffffff))
}

// drawHotPalm : un palmier en pot (le hall, le restaurant).
func drawHotPalm(dst *ebiten.Image, at V) {
	ellipse(dst, at.X+4, at.Y+4, 34, 10, rgba(0x000000, 0.2))
	roundRect(dst, at.X-26, at.Y-44, 52, 46, 8, rgb(hotGold))
	rect(dst, at.X-26, at.Y-44, 52, 6, rgb(0xb8862a))
	line(dst, at.X, at.Y-44, at.X+4, at.Y-150, 7, rgb(0x8a6a3a))
	for k := 0; k < 7; k++ {
		a := -math.Pi + float64(k)*math.Pi/6
		ex, ey := at.X+4+math.Cos(a)*70, at.Y-150+math.Sin(a)*40+20
		line(dst, at.X+4, at.Y-150, ex, ey, 9, rgb(0x3a8a3a))
	}
}

// drawHotTaxi : un taxi jaune (de profil, sur la route).
func drawHotTaxi(dst *ebiten.Image, tx *sim.HotTaxi, t float64) {
	x, y := tx.Pos.X, tx.Pos.Y
	fx := tx.Dir
	bump := 0.0
	if tx.Moving {
		bump = math.Abs(math.Sin(t*18)) * 1.2
	}
	ellipse(dst, x, y+2, 62, 10, rgba(0x000000, 0.25))
	roundRect(dst, x-60, y-38-bump, 120, 30, 12, rgb(0xf2c230))
	roundRect(dst, x-34-fx*6, y-62-bump, 62, 28, 12, rgb(0xf2c230))
	roundRect(dst, x-28-fx*6, y-57-bump, 24, 20, 5, rgb(0xbfe3f5))
	roundRect(dst, x+0-fx*6, y-57-bump, 24, 20, 5, rgb(0xbfe3f5))
	for i := 0; i < 8; i++ { // (le damier)
		c := uint32(0x1a1a1a)
		if i%2 == 1 {
			c = 0xffffff
		}
		rect(dst, x-48+float64(i)*12, y-26-bump, 12, 8, rgb(c))
	}
	roundRect(dst, x-18-fx*6, y-74-bump, 36, 12, 4, rgb(0x1a1a1a))
	say(dst, "TAXI", x-fx*6, y-68-bump, 9, true, 0, rgb(0xf2c230))
	circle(dst, x+fx*56, y-28-bump, 5, rgb(0xfff3b0))
	circle(dst, x-fx*57, y-28-bump, 4, rgb(0xe74c3c))
	for _, wx := range []float64{-34, 34} {
		circle(dst, x+wx, y-8, 13, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
}

// drawHotVan : la camionnette de l'hôtel (elle rapporte les fournitures des commerces de la ville).
func drawHotVan(dst *ebiten.Image, at V) {
	x, y := at.X, at.Y
	ellipse(dst, x, y+2, 80, 11, rgba(0x000000, 0.25))
	roundRect(dst, x-80, y-70, 120, 62, 8, rgb(0xffffff))
	roundRect(dst, x+38, y-52, 44, 44, 10, rgb(hotBordeaux))
	roundRect(dst, x+50, y-46, 24, 18, 4, rgb(0xbfe3f5))
	say(dst, "HÔTEL", x-20, y-40, 16, true, 0, rgb(hotBordeaux))
	for _, wx := range []float64{-50, 50} {
		circle(dst, x+wx, y-8, 13, rgb(0x2b2b2b))
		circle(dst, x+wx, y-8, 6, rgb(0xb0b0b0))
	}
}

// hotelHint : les premiers conseils (la première chambre, l'homme ou la femme à tout faire, le ménage, l'accueil).
func (g *game) hotelHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	gs := g.sim
	if !p.HotOwned(0) {
		for _, u := range p.Unlocks {
			if u.ID == sim.HotRoomID(0) {
				if u.Zone.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
			}
		}
	}
	for _, sp := range p.Spots {
		if (sp.ID == "bricoleurs" && gs.Levels["hotel.bricoleurs"] == 0) || (sp.ID == "menage" && gs.Levels["hotel.menage"] == 0 && gs.Levels["hotel.bricoleurs"] > 0) {
			if sp.Zone.Has(pl.Pos) {
				return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
			}
			if sp.ID == "bricoleurs" {
				return "Embauche un homme ou une femme à tout faire : il montera les meubles dans la chambre.", sp.Zone.C(), true
			}
			return "Embauche le personnel de ménage : il mettra les draps, et la chambre ouvrira.", sp.Zone.C(), true
		}
	}
	if !p.HotDeskHired(0) {
		for _, c := range p.Hot.Clients {
			if w, _ := c.Waiting(); w {
				at := sim.HotDeskBack(0)
				if pl.Pos.Dist(at) < 90 {
					return "Reste derrière l'accueil : tu donnes les clés et tu encaisses.", V{}, false
				}
				return "Un client attend à l'accueil : va derrière le guichet, ou embauche un agent d'accueil.", at, true
			}
		}
	}
	return "", V{}, false
}

// drawItemHotel : les draps et la serviette de bain (faux si ce n'en est pas un).
func drawItemHotel(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	switch it {
	case sim.Draps:
		roundRect(dst, x-r*0.9, y-r*0.55, r*1.8, r*1.1, r*0.15, rgb(0xffffff))
		strokeRect(dst, x-r*0.9, y-r*0.55, r*1.8, r*1.1, r*0.08, rgb(0xb8c8e0))
		line(dst, x-r*0.9, y-r*0.15, x+r*0.9, y-r*0.15, r*0.08, rgb(0xb8c8e0))
		line(dst, x-r*0.9, y+r*0.2, x+r*0.9, y+r*0.2, r*0.08, rgb(0xb8c8e0))
	case sim.Serviette:
		roundRect(dst, x-r*0.75, y-r*0.6, r*1.5, r*1.2, r*0.2, rgb(0x9ad0e8))
		line(dst, x-r*0.75, y+r*0.3, x+r*0.75, y+r*0.3, r*0.14, rgb(0x6aa8c8))
		for k := -2; k <= 2; k++ {
			line(dst, x+float64(k)*r*0.3, y+r*0.6, x+float64(k)*r*0.3, y+r*0.78, r*0.08, rgb(0x6aa8c8))
		}
	default:
		return false
	}
	return true
}
