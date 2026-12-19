package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// La filature (19/12) : l'élevage et les champs (coton, lin, chanvre ; bergerie, clapier, chèvrerie, magnanerie), la
// rangée du filage (égreneuse, teilleuses, rouets, dévidoir), l'atelier (métiers à tisser, corderie, bacs de
// teinture) sur son tapis roulant, la mercerie, et les icônes (fibres, bobines, pelotes, toiles, rideaux, tapis).

const filColor = 0x8a5a3a

// filCol : la couleur d'une fibre, d'un fil, d'un tissu.
var filCol = map[sim.Item]uint32{
	sim.Coton: 0xfaf8f2, sim.LinTextile: 0x6a8ad8, sim.Chanvre: 0x5a8a3a, sim.Laine: 0xf2ead6, sim.Cachemire: 0xd8c0a0,
	sim.Angora: 0xfaf2f4, sim.Cocon: 0xf6eec8, sim.FeuilleMurier: 0x4a8a3a, sim.FilChanvre: 0xc8b078,
	sim.FilCoton: 0xf8f6f0, sim.FilLin: 0xd8ccb0, sim.PeloteLaine: 0xf2ead6, sim.ToileCoton: 0xf6f4ec, sim.ToileLin: 0xd8ccb0,
	sim.PeloteRouge: 0xc8323a, sim.DrapLaine: 0x8a7a6a, sim.PeloteAngora: 0xfaf0f4, sim.Corde: 0xc8a86a,
	sim.ToileChanvre: 0xb8a070, sim.TapisChanvre: 0xb8a070, sim.PeloteBleue: 0x2a4aa8, sim.PeloteJaune: 0xf0c82a,
	sim.PeloteCachemire: 0xd8c0a0, sim.RideauxLin: 0xe0d4b8, sim.KitTricot: 0xa8743a, sim.TapisLaine: 0xa83a3a,
	sim.RideauxCoton: 0x4a6ac8, sim.FilSoie: 0xfaf0d0, sim.Soie: 0xfaf0d8, sim.SoieTeinte: 0xc8284a, sim.TapisOrient: 0x9a1e2a,
}

// filPlantCol : la fleur (ou la capsule) de la plante, telle qu'on la voit pousser.
var filPlantCol = map[sim.Item]uint32{sim.Coton: 0xfaf8f2, sim.LinTextile: 0x6a8ad8, sim.Chanvre: 0x5a8a3a}

func init() {
	for it, c := range filPlantCol {
		cropCol[it] = c
	}
}

// filGround : le pré (champs et bâtiments d'animaux), le filage, l'atelier, la mercerie, la route.
func (g *game) filGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xece0c8)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// le pré : de l'herbe, une clôture de bois
	roundRect(dst, x0-40, -700, x1-x0+80, 690, 34, rgb(0x7aa85a))
	roundRect(dst, x0-30, -690, x1-x0+60, 670, 30, rgba(0xa0c880, 0.9))
	for x := x0 - 20; x < x1+20; x += 40 {
		rect(dst, x, -40, 6, 26, rgb(0x9a7048))
	}
	rect(dst, x0-20, -34, x1-x0+46, 5, rgb(0xb08458))
	rect(dst, x0-20, -22, x1-x0+46, 5, rgb(0xb08458))
	roundRect(dst, x0-150, -690, 300, 34, 10, rgb(filColor))
	say(dst, "L'ÉLEVAGE ET LES CHAMPS", x0, -673, 16, true, 0, rgb(0xfffbe6))
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	// le filage : un plancher de vieilles planches
	cy := sim.FilMidY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x8a6a4a))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xd8c0a0))
	for y := cy - 30; y < cy+290; y += 40 {
		line(dst, x0-30, y, x1+30, y, 2, rgba(0x8a6a4a, 0.35))
	}
	roundRect(dst, x0-130, cy-30, 260, 34, 10, rgb(filColor))
	say(dst, "LE FILAGE", x0, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un parquet de chêne
	roundRect(dst, x0-40, 462, x1-x0+80, 458, 30, rgb(0x9a7050))
	roundRect(dst, x0-30, 472, x1-x0+60, 438, 26, rgb(0xeedcc0))
	for x := x0 - 20.0; x < x1+20; x += 120 {
		line(dst, x, 474, x, 908, 2, rgba(0x9a7050, 0.35))
	}
	roundRect(dst, x0-130, 480, 270, 34, 10, rgb(filColor))
	say(dst, "L'ATELIER", x0+5, 497, 18, true, 0, rgb(0xfffbe6))
	g.drawTapis(dst, p, filColor)
	// (19/12) les réserves pour la Maison de la Mode, à droite du filage
	if st := p.Station(sim.FilResGroupFirst()); st != nil && st.Built {
		rx0, rx1 := sim.FilResX(0)-40, sim.FilResX(len(sim.ModeFromFil)-1)+210
		roundRect(dst, rx0, cy-40, rx1-rx0, 340, 24, rgb(0x8a6a4a))
		roundRect(dst, rx0+10, cy-30, rx1-rx0-20, 320, 20, rgb(0xe8dcc8))
		roundRect(dst, rx0+20, cy-30, 380, 34, 10, rgb(0x2a2a3a))
		say(dst, "RÉSERVES POUR LA MODE", rx0+210, cy-13, 16, true, 0, rgb(0xf0d890))
	}
	// la mercerie : un plancher clair, une frise de galon (rouge, bleu, jaune)
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0xa88a6a))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xfaf4ea))
	for i, x := 0, 120.0; x < p.W-140; i, x = i+1, x+40 {
		c := []uint32{0xc8323a, 0x2a4aa8, 0xf0c82a}[i%3]
		rect(dst, x, 1040, 40, 10, rgba(c, 0.6))
		rect(dst, x, 1440, 40, 10, rgba(c, 0.6))
	}
	roundRect(dst, 450, 1048, 260, 34, 10, rgb(filColor))
	say(dst, "LA MERCERIE", 580, 1065, 18, true, 0, rgb(0xfffbe6))
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-170, 1470, 340, 46, 8, rgb(filColor))
	say(dst, "LA FILATURE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des bobines géantes en devanture, le long de la boutique
	for i, x := 0, 80.0; x < p.W-80; i, x = i+1, x+90 {
		if math.Abs(x-gx) < 140 {
			continue
		}
		c := []uint32{0xc8323a, 0x2a4aa8, 0xf0c82a, 0xf2ead6}[i%4]
		rect(dst, x-14, 1520, 28, 6, rgb(0x9a6a3a))
		rect(dst, x-10, 1504, 20, 16, rgb(c))
		rect(dst, x-14, 1498, 28, 6, rgb(0x9a6a3a))
	}
}

// drawFilPlant : le coton, le lin, le chanvre (faux si ce n'en est pas un).
func drawFilPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it != sim.Coton && it != sim.LinTextile && it != sim.Chanvre {
		return false
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	h := 10 + 36*gr
	sway := 0.0
	if gr >= 1 {
		sway = math.Sin(t*2+x*0.01) * 2
	}
	switch it {
	case sim.Coton: // un buisson ; ses capsules s'ouvrent en boules blanches
		ellipse(dst, x+sway*0.5, y-h*0.5, 10+8*gr, 8+8*gr, rgb(0x4a7a3a))
		if gr >= 0.6 {
			for k := 0; k < 5; k++ {
				a := float64(k) * 1.26
				cx, cy := x+sway*0.5+math.Cos(a)*(5+7*gr), y-h*0.5+math.Sin(a)*(4+6*gr)
				circle(dst, cx, cy, 4, rgb(0x7a5a3a))
				circle(dst, cx, cy-2, 4+gr, rgb(0xfaf8f2))
			}
		}
	case sim.LinTextile: // de hautes tiges fines, des petites fleurs bleues
		for k := -2; k <= 2; k++ {
			tx := x + float64(k)*4 + sway
			line(dst, x+float64(k)*3, y, tx, y-h*1.1, 2, rgb(0x6a9a4a))
			if gr >= 0.55 {
				circle(dst, tx, y-h*1.1, 3.2, rgb(0x6a8ad8))
			}
		}
	default: // le chanvre : une haute tige, des feuilles dentelées en étoile
		line(dst, x, y, x+sway, y-h*1.2, 3, rgb(0x4a7a2a))
		for j := 0; j < 3; j++ {
			ly := y - h*(0.4+0.3*float64(j))
			for k := -2; k <= 2; k++ {
				a := -math.Pi/2 + float64(k)*0.5
				l := (7 + 5*gr) * (1 - 0.15*math.Abs(float64(k)))
				line(dst, x+sway*0.5, ly, x+sway*0.5+math.Cos(a)*l*1.4*float64(sgnI(k)), ly+math.Sin(a)*l*0.6+4, 2.5, rgb(0x5a8a3a))
			}
		}
	}
	return true
}

func sgnI(k int) int {
	if k < 0 {
		return -1
	}
	if k > 0 {
		return 1
	}
	return 0
}

// drawFilBeast : un animal de la filature, vu de côté (le mouton, la chèvre, le lapin).
func drawFilBeast(dst *ebiten.Image, id string, x, y, t float64, k int) {
	step := math.Sin(t*3+float64(k)) * 2
	switch id {
	case "bergerie": // un mouton mérinos : une grosse toison crème, la tête noire
		for _, d := range []float64{-10, 10} {
			rect(dst, x+d-2, y+8, 4, 12+step*0.3, rgb(0x2a2a2a))
		}
		for j := 0; j < 5; j++ {
			circle(dst, x-14+float64(j)*7, y-2+float64(j%2)*3, 10, rgb(0xf2ead6))
		}
		ellipse(dst, x+20, y-6, 7, 6, rgb(0x2a2a2a))
	case "chevrerie": // une chèvre cachemire : longs poils beiges, cornes
		for _, d := range []float64{-10, 10} {
			rect(dst, x+d-2, y+6, 4, 14+step*0.3, rgb(0x6a5a4a))
		}
		ellipse(dst, x, y, 20, 10, rgb(0xd8c0a0))
		ellipse(dst, x+20, y-10, 6, 7, rgb(0xd8c0a0))
		line(dst, x+19, y-16, x+14, y-24, 2, rgb(0x6a5a4a))
		line(dst, x+23, y-16, x+20, y-25, 2, rgb(0x6a5a4a))
		line(dst, x-6, y+8, x-6, y+14, 3, rgba(0xc8b090, 0.9))
	default: // un lapin angora : une boule de poils, deux longues oreilles
		ellipse(dst, x, y+4, 13, 10, rgb(0xfaf2f4))
		circle(dst, x+10, y-4, 7, rgb(0xfaf2f4))
		ellipse(dst, x+8, y-15+step*0.5, 2.5, 7, rgb(0xf4d8e0))
		ellipse(dst, x+13, y-15-step*0.5, 2.5, 7, rgb(0xf4d8e0))
		circle(dst, x+13, y-5, 1.3, rgb(0x2a2a2a))
	}
}

// drawFilMachine : un bâtiment d'animaux (son abri, son enclos), une machine du filage (égreneuse, teilleuse,
// rouet, dévidoir) ou une machine de l'atelier (métier à tisser, corderie, bac de teinture, table du kit).
func drawFilMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	col := rgb(filCol[s.Item])
	switch {
	case b.Y < 0: // un bâtiment d'animaux
		drawFilBarn(dst, s, t)
		return
	case b.Y < 400: // le filage
		drawFilSpinner(dst, s, t)
		for k := 0; k < min(4, (s.Pile+5)/6); k++ {
			drawItem(dst, s.Item, b.X+22+float64(k)*26, b.Y+b.H-6, 11)
		}
		return
	}
	// l'atelier
	switch s.ID {
	case "corderie": // la corderie : deux crochets qui tordent les fils, la corde tendue entre eux
		rect(dst, b.X+10, b.Y+60, 16, b.H-60, rgb(0x6a4a2a))
		rect(dst, b.X+b.W-26, b.Y+60, 16, b.H-60, rgb(0x6a4a2a))
		roundRect(dst, b.X, b.Y+50, 36, 30, 6, rgb(0x8a6a4a))
		roundRect(dst, b.X+b.W-36, b.Y+50, 36, 30, 6, rgb(0x8a6a4a))
		for k := 0; k < 3; k++ {
			ph := t*4*float64(btoi(s.Working)) + float64(k)*2.1
			line(dst, b.X+30, b.Y+60+float64(k)*5, b.X+b.W-30, b.Y+60+float64(k)*5+math.Sin(ph)*2, 3, col)
		}
	case "pelote_rouge", "pelote_bleue", "pelote_jaune", "soie_teinte", "tapis_chanvre", "tapis_laine", "rideaux_coton", "tapis_orient":
		if s.ID == "tapis_chanvre" || s.ID == "tapis_laine" || s.ID == "tapis_orient" || s.ID == "rideaux_coton" {
			drawFilLoom(dst, s, t, true)
			break
		}
		// un bac de teinture : le fil y trempe, puis sèche sur une perche
		roundRect(dst, b.X+10, b.Y+70, b.W*0.5, b.H-80, 14, rgb(0x8a6a4a))
		ellipse(dst, b.X+10+b.W*0.25, b.Y+76, b.W*0.25-6, 10, col)
		if s.Working {
			ph := math.Mod(t*0.8, 1)
			circle(dst, b.X+10+b.W*0.25+math.Sin(t*2)*12, b.Y+64-ph*24, 5+ph*5, rgba(0xffffff, 0.4*(1-ph)))
		}
		px := b.X + b.W*0.6
		rect(dst, px, b.Y+40, 6, b.H-40, rgb(0x6a4a2a))
		rect(dst, b.X+b.W-14, b.Y+40, 6, b.H-40, rgb(0x6a4a2a))
		rect(dst, px, b.Y+40, b.X+b.W-8-px, 6, rgb(0x6a4a2a))
		for k := 0; k < 3; k++ {
			x := px + 16 + float64(k)*((b.X+b.W-px-30)/3)
			roundRect(dst, x-6, b.Y+46, 12, 40, 5, col)
		}
	case "kit_tricot": // une table : des paniers, les trois pelotes, les aiguilles
		drawFilTable(dst, b)
		roundRect(dst, b.X+b.W/2-40, b.Y+40, 80, 30, 8, rgb(0xb8844a))
		for k := 0; k < 3; k++ {
			ball(dst, b.X+b.W/2-24+float64(k)*24, b.Y+40, 10, []uint32{0xc8323a, 0x2a4aa8, 0xf0c82a}[k])
		}
		line(dst, b.X+b.W/2+30, b.Y+30, b.X+b.W/2+60, b.Y+66, 3, rgb(0xc0c0c8))
	default:
		drawFilLoom(dst, s, t, false)
	}
	// ce qu'elle attend, et ce qu'elle a fait
	for k, in := range s.Inputs {
		if s.Buf[in] <= 0 {
			continue
		}
		drawItem(dst, in, b.X+24+float64(k)*30, b.Y+b.H-16, 11)
	}
	drawItem(dst, s.Item, cx, b.Y+20, 22)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+b.W-14, b.Y+12, 15, true, 0, rgb(filColor))
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ball : une pelote de laine (ses tours de fil).
func ball(dst *ebiten.Image, x, y, r float64, c uint32) {
	circle(dst, x, y, r, rgb(c))
	for k := -1; k <= 1; k++ {
		line(dst, x-r*0.8, y+float64(k)*r*0.4-r*0.2, x+r*0.8, y+float64(k)*r*0.4+r*0.2, math.Max(1, r*0.12), rgba(0x000000, 0.18))
	}
	circle(dst, x-r*0.35, y-r*0.35, r*0.22, rgba(0xffffff, 0.35))
}

// drawFilTable : une table de bois.
func drawFilTable(dst *ebiten.Image, b sim.Rect) {
	rect(dst, b.X+20, b.Y+90, 8, b.H-90, rgb(0x7a5034))
	rect(dst, b.X+b.W-28, b.Y+90, 8, b.H-90, rgb(0x7a5034))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 8, rgb(0xc8a070))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xdcb888))
}

// drawFilLoom : un métier à tisser (son cadre, la chaîne tendue, la toile qui avance, la navette) ; tapis = le
// métier vertical des tapis (un motif à bandes).
func drawFilLoom(dst *ebiten.Image, s *sim.Station, t float64, tapis bool) {
	b := s.Body
	col := rgb(filCol[s.Item])
	wood, dark := rgb(0xa8744a), rgb(0x6a4a2a)
	x0, x1 := b.X+16, b.X+b.W-16
	rect(dst, x0, b.Y+40, 10, b.H-40, dark)
	rect(dst, x1-10, b.Y+40, 10, b.H-40, dark)
	rect(dst, x0, b.Y+40, x1-x0, 10, wood)
	rect(dst, x0, b.Y+b.H-30, x1-x0, 10, wood)
	// la chaîne (les fils tendus)
	for x := x0 + 16; x < x1-12; x += 8 {
		line(dst, x, b.Y+50, x, b.Y+b.H-30, 1, rgba(0xf4ecd8, 0.8))
	}
	// la toile déjà tissée
	h := 30 + 10*math.Sin(t*0.3)*float64(btoi(s.Working))
	ty := b.Y + b.H - 30 - h
	rect(dst, x0+12, ty, x1-x0-24, h, col)
	if tapis { // des bandes de couleur (les pigments)
		cs := []uint32{0xc8323a, 0x2a4aa8, 0xf0c82a}
		for k := 0; k < 4; k++ {
			rect(dst, x0+12, ty+4+float64(k)*8, x1-x0-24, 3, rgba(cs[k%3], 0.85))
		}
	}
	// la navette qui va et vient
	if s.Working {
		nx := x0 + 20 + (x1-x0-50)*(0.5+0.5*math.Sin(t*4))
		roundRect(dst, nx, ty-8, 26, 8, 4, rgb(0x5a3a1e))
	}
}

// drawFilSpinner : une machine du filage.
func drawFilSpinner(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	col := rgb(filCol[s.Item])
	wood, dark := rgb(0xa8744a), rgb(0x6a4a2a)
	run := float64(btoi(s.Working))
	switch s.ID {
	case "egreneuse": // un coffre de fer, une trémie pleine de coton, des rouleaux
		roundRect(dst, b.X+20, b.Y+50, b.W-40, b.H-60, 10, rgb(0x6a7a8a))
		polygon(dst, []V{{X: b.X + 40, Y: b.Y + 20}, {X: b.X + b.W - 40, Y: b.Y + 20}, {X: b.X + b.W - 70, Y: b.Y + 54}, {X: b.X + 70, Y: b.Y + 54}}, rgb(0x8a9aa8))
		for k := 0; k < 4; k++ {
			circle(dst, b.X+64+float64(k)*24, b.Y+22, 9, rgb(0xfaf8f2))
		}
		for k := 0; k < 2; k++ {
			ry := b.Y + 80 + float64(k)*34
			roundRect(dst, b.X+34, ry, b.W-68, 22, 11, rgb(0x4a4a52))
			for j := 0; j < 6; j++ {
				xx := b.X + 40 + math.Mod(float64(j)*24+t*40*run, b.W-80)
				line(dst, xx, ry+2, xx, ry+20, 2, rgb(0x8a8a92))
			}
		}
	case "teilleuse_lin", "teilleuse_chanvre": // un bâti de bois, la roue à pales qui bat les tiges
		rect(dst, b.X+20, b.Y+60, 14, b.H-60, dark)
		rect(dst, b.X+b.W-34, b.Y+60, 14, b.H-60, dark)
		rect(dst, b.X+20, b.Y+b.H-24, b.W-40, 12, wood)
		a := t * 5 * run
		for k := 0; k < 6; k++ {
			aa := a + float64(k)*math.Pi/3
			line(dst, cx, b.Y+80, cx+math.Cos(aa)*52, b.Y+80+math.Sin(aa)*52, 7, wood)
		}
		circle(dst, cx, b.Y+80, 10, dark)
		// la botte de tiges qu'on bat
		for k := -3; k <= 3; k++ {
			line(dst, b.X+10, b.Y+40+float64(k)*3, b.X+70, b.Y+60+float64(k)*3, 2, col)
		}
	case "devidoir": // la bassine d'eau chaude (les cocons y flottent), le dévidoir qui tourne
		roundRect(dst, b.X+10, b.Y+90, 90, 60, 12, rgb(0x8a6a4a))
		ellipse(dst, b.X+55, b.Y+94, 40, 10, rgb(0xa8c8d8))
		for k := 0; k < 4; k++ {
			ellipse(dst, b.X+30+float64(k)*16, b.Y+94, 6, 4, rgb(0xf6eec8))
		}
		if s.Working {
			ph := math.Mod(t, 1)
			circle(dst, b.X+55, b.Y+80-ph*24, 5+ph*5, rgba(0xffffff, 0.4*(1-ph)))
		}
		rect(dst, b.X+b.W-70, b.Y+50, 8, b.H-50, dark)
		a := t * 4 * run
		for k := 0; k < 6; k++ {
			aa := a + float64(k)*math.Pi/3
			line(dst, b.X+b.W-66, b.Y+70, b.X+b.W-66+math.Cos(aa)*42, b.Y+70+math.Sin(aa)*42, 3, wood)
		}
		circle(dst, b.X+b.W-66, b.Y+70, 24, rgba(0xfaf0d0, 0.7))
		line(dst, b.X+90, b.Y+92, b.X+b.W-66, b.Y+70, 1, rgb(0xfaf0d0))
	default: // un rouet : sa grande roue, la pédale, le fuseau et la pelote qui grossit
		rect(dst, b.X+30, b.Y+b.H-26, b.W-60, 12, wood)
		line(dst, b.X+60, b.Y+b.H-20, cx-10, b.Y+80, 6, dark)
		wx, wy := cx-10, b.Y+76.0
		circle(dst, wx, wy, 56, wood)
		circle(dst, wx, wy, 49, rgb(0xd8c0a0))
		a := t * 3 * run
		for k := 0; k < 8; k++ {
			aa := a + float64(k)*math.Pi/4
			line(dst, wx, wy, wx+math.Cos(aa)*49, wy+math.Sin(aa)*49, 3, wood)
		}
		circle(dst, wx, wy, 7, dark)
		line(dst, wx+40, wy-30, b.X+b.W-30, b.Y+56, 1, rgb(0x5a3a1e))
		rect(dst, b.X+b.W-40, b.Y+46, 26, 6, dark)
		ball(dst, b.X+b.W-30, b.Y+66, 12, filCol[s.Item])
		// la fibre qui attend
		in := s.Inputs[0]
		if s.Buf[in] > 0 {
			drawItem(dst, in, b.X+28, b.Y+40, 14)
		}
	}
}

// drawFilBarn : un bâtiment d'animaux : l'abri à gauche (son toit, sa mangeoire), l'enclos à droite.
func drawFilBarn(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	in := s.Inputs[0]
	if s.ID == "magnanerie" { // une serre basse : des claies de feuilles où grignotent les vers, les cocons
		roundRect(dst, b.X+10, b.Y+40, b.W-20, b.H-50, 16, rgb(0x9a7a5a))
		roundRect(dst, b.X+20, b.Y+50, b.W-40, b.H-70, 12, rgba(0xe8f4f0, 0.9))
		for r := 0; r < 3; r++ {
			y := b.Y + 80 + float64(r)*60
			rect(dst, b.X+40, y+20, b.W-80, 8, rgb(0x8a6a4a))
			if s.Buf[in] > 0 || r == 0 {
				for k := 0; k < 10; k++ {
					ellipse(dst, b.X+60+float64(k)*36, y+14, 14, 8, rgb(0x4a8a3a))
				}
			}
			for k := 0; k < 6; k++ {
				wx := b.X + 70 + float64(k)*62 + math.Sin(t*0.8+float64(k+r))*6
				ellipse(dst, wx, y+12, 7, 3, rgb(0xf4f0e4))
			}
		}
		for k := 0; k < min(8, (s.Pile+2)/3); k++ {
			ellipse(dst, b.X+40+float64(k)*20, b.Y+b.H-6, 8, 5, rgb(0xf6eec8))
		}
		return
	}
	roof := map[string]uint32{"bergerie": 0x9a3a2a, "chevrerie": 0x6a5a3a, "clapier": 0x5a7a9a}[s.ID]
	// l'abri
	bw := b.W * 0.42
	rect(dst, b.X+10, b.Y+90, bw, b.H-100, rgb(0xd8b888))
	for y := b.Y + 100; y < b.Y+b.H-10; y += 18 {
		line(dst, b.X+10, y, b.X+10+bw, y, 2, rgba(0x8a6a4a, 0.4))
	}
	polygon(dst, []V{{X: b.X, Y: b.Y + 96}, {X: b.X + 10 + bw/2, Y: b.Y + 30}, {X: b.X + 20 + bw, Y: b.Y + 96}}, rgb(roof))
	roundRect(dst, b.X+10+bw/2-30, b.Y+b.H-90, 60, 80, 6, rgb(0x5a3a22))
	// la mangeoire (pleine si l'on a de quoi manger)
	roundRect(dst, b.X+bw+40, b.Y+b.H-40, 110, 24, 6, rgb(0x8a6a4a))
	if s.Buf[in] > 0 {
		drawItem(dst, in, b.X+bw+95, b.Y+b.H-44, 13)
	}
	// l'enclos et ses bêtes
	ex := b.X + bw + 26
	ew := b.X + b.W - 10 - ex
	for x := ex; x <= ex+ew; x += 30 {
		rect(dst, x, b.Y+70, 5, b.H-80, rgb(0x9a7048))
	}
	rect(dst, ex, b.Y+80, ew+5, 4, rgb(0xb08458))
	rect(dst, ex, b.Y+b.H-30, ew+5, 4, rgb(0xb08458))
	n := 4
	if s.ID == "clapier" {
		n = 5
	}
	for k := 0; k < n; k++ {
		wx := ex + 40 + float64(k)*(ew-70)/float64(n-1)*0.9 + math.Sin(t*0.4+float64(k)*1.7)*10
		wy := b.Y + 130 + float64(k%2)*60
		drawFilBeast(dst, s.ID, wx, wy, t, k)
	}
	// la toison, ou les poils peignés, en tas
	for k := 0; k < min(6, (s.Pile+3)/4); k++ {
		drawItem(dst, s.Item, b.X+30+float64(k)*26, b.Y+b.H-6, 11)
	}
	// on tond (ou on peigne) : des brins qui volent
	if s.Working {
		ph := math.Mod(t*0.9, 1)
		circle(dst, ex+60+ph*40, b.Y+120-ph*30, 4, rgba(filCol[s.Item], 1-ph))
	}
}

// drawFeuillesPanier : le panier de feuilles de mûrier de ma ferme (pour les vers à soie de la filature).
func drawFeuillesPanier(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.6, 9, rgba(0x000000, 0.22))
	roundRect(dst, b.X, b.Y+30, b.W, b.H-30, 14, rgb(0xb8884a))
	for k := 0; k < 4; k++ {
		line(dst, b.X+4, b.Y+40+float64(k)*14, b.X+b.W-4, b.Y+40+float64(k)*14, 2, rgb(0x8a6030))
	}
	ellipse(dst, cx, b.Y+30, b.W*0.5, 9, rgb(0x6a4a22))
	f := float64(s.Pile) / float64(max(1, s.PileMax))
	for k := 0; k < int(1+f*7); k++ {
		ellipse(dst, b.X+18+float64(k%4)*22, b.Y+26-float64(k/4)*8, 11, 7, rgb(0x4a8a3a))
	}
}

// drawItemFil : les icônes de la filature (faux si ce n'en est pas une).
func drawItemFil(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Coton || it > sim.TapisOrient {
		return false
	}
	c := filCol[it]
	switch it {
	case sim.Coton, sim.Laine, sim.Cachemire, sim.Angora: // une touffe (la capsule de coton, la toison)
		for k := 0; k < 5; k++ {
			a := float64(k) * 1.26
			circle(dst, x+math.Cos(a)*r*0.4, y+math.Sin(a)*r*0.32, r*0.4, rgb(c))
		}
		circle(dst, x, y, r*0.4, rgb(c))
		if it == sim.Coton {
			for k := 0; k < 3; k++ {
				a := math.Pi/2 + float64(k-1)*0.7
				line(dst, x, y+r*0.2, x+math.Cos(a)*r*0.7, y+math.Sin(a)*r*0.7, r*0.12, rgb(0x7a5a3a))
			}
		}
		ellipse(dst, x, y, r*0.75, r*0.6, rgba(0x000000, 0.06))
	case sim.LinTextile, sim.Chanvre: // une botte de tiges liée
		for k := -2; k <= 2; k++ {
			line(dst, x, y+r*0.8, x+float64(k)*r*0.18, y-r*0.7, r*0.1, rgb(0x6a9a4a))
		}
		if it == sim.LinTextile {
			for k := -2; k <= 2; k += 2 {
				circle(dst, x+float64(k)*r*0.18, y-r*0.75, r*0.14, rgb(0x6a8ad8))
			}
		}
		rect(dst, x-r*0.3, y+r*0.15, r*0.6, r*0.14, rgb(0xc8a060))
	case sim.Cocon: // trois cocons
		for k := 0; k < 3; k++ {
			ellipse(dst, x-r*0.4+float64(k)*r*0.4, y+float64(k%2)*r*0.3-r*0.1, r*0.3, r*0.45, rgb(c))
		}
	case sim.FeuilleMurier: // une feuille de mûrier, sa nervure
		ellipse(dst, x-r*0.25, y-r*0.15, r*0.45, r*0.5, rgb(c))
		ellipse(dst, x+r*0.25, y-r*0.15, r*0.45, r*0.5, rgb(c))
		polygon(dst, []V{{X: x - r*0.6, Y: y}, {X: x + r*0.6, Y: y}, {X: x, Y: y + r*0.8}}, rgb(c))
		line(dst, x, y-r*0.5, x, y+r*0.7, r*0.07, rgb(0x2a5a2a))
	case sim.FilChanvre: // un écheveau de fil
		ellipse(dst, x, y, r*0.75, r*0.45, rgb(c))
		ellipse(dst, x, y, r*0.45, r*0.2, rgba(0x8a6a3a, 0.6))
		rect(dst, x-r*0.08, y-r*0.5, r*0.16, r, rgb(0x8a6a3a))
	case sim.FilCoton, sim.FilLin, sim.FilSoie: // une bobine
		rect(dst, x-r*0.5, y-r*0.8, r, r*0.22, rgb(0xa8744a))
		rect(dst, x-r*0.5, y+r*0.58, r, r*0.22, rgb(0xa8744a))
		rect(dst, x-r*0.38, y-r*0.58, r*0.76, r*1.16, rgb(c))
		for k := 0; k < 4; k++ {
			line(dst, x-r*0.38, y-r*0.45+float64(k)*r*0.3, x+r*0.38, y-r*0.35+float64(k)*r*0.3, r*0.05, rgba(0x000000, 0.15))
		}
	case sim.PeloteLaine, sim.PeloteRouge, sim.PeloteAngora, sim.PeloteBleue, sim.PeloteJaune, sim.PeloteCachemire:
		ball(dst, x, y, r*0.75, c)
		line(dst, x+r*0.5, y+r*0.5, x+r*0.9, y+r*0.8, r*0.08, rgb(c))
	case sim.Corde: // une corde enroulée
		for k := 3; k >= 1; k-- {
			circle(dst, x, y, r*0.25*float64(k), rgb(0x8a6a3a))
			circle(dst, x, y, r*0.25*float64(k)-r*0.08, rgb(c))
		}
		line(dst, x+r*0.7, y, x+r*0.9, y+r*0.6, r*0.14, rgb(c))
	case sim.TapisChanvre, sim.TapisLaine, sim.TapisOrient: // un tapis : sa bordure, son motif, ses franges
		for k := 0; k < 6; k++ {
			line(dst, x-r*0.95, y-r*0.5+float64(k)*r*0.2, x-r*1.1, y-r*0.5+float64(k)*r*0.2, r*0.05, rgb(0xf4ecd8))
			line(dst, x+r*0.95, y-r*0.5+float64(k)*r*0.2, x+r*1.1, y-r*0.5+float64(k)*r*0.2, r*0.05, rgb(0xf4ecd8))
		}
		rect(dst, x-r*0.95, y-r*0.6, r*1.9, r*1.2, rgb(c))
		in := uint32(0xc8323a)
		switch it {
		case sim.TapisLaine:
			in = 0x2a4aa8
		case sim.TapisOrient:
			in = 0x1a2a6a
		}
		rect(dst, x-r*0.78, y-r*0.44, r*1.56, r*0.88, rgb(in))
		polygon(dst, []V{{X: x, Y: y - r*0.36}, {X: x + r*0.5, Y: y}, {X: x, Y: y + r*0.36}, {X: x - r*0.5, Y: y}}, rgb(0xf0c82a))
		if it == sim.TapisOrient {
			circle(dst, x, y, r*0.14, rgb(0xc8323a))
		}
	case sim.RideauxLin, sim.RideauxCoton: // deux pans de rideau sur leur tringle
		line(dst, x-r, y-r*0.75, x+r, y-r*0.75, r*0.1, rgb(0x6a4a2a))
		for _, d := range []float64{-1, 1} {
			polygon(dst, []V{{X: x + d*r*0.9, Y: y - r*0.7}, {X: x + d*r*0.1, Y: y - r*0.7}, {X: x + d*r*0.45, Y: y + r*0.85}, {X: x + d*r*0.9, Y: y + r*0.85}}, rgb(c))
			for k := 1; k < 3; k++ {
				line(dst, x+d*r*(0.1+0.27*float64(k)), y-r*0.7, x+d*r*(0.45+0.15*float64(k)), y+r*0.85, r*0.05, rgba(0x000000, 0.15))
			}
		}
		if it == sim.RideauxCoton { // un imprimé jaune
			for k := 0; k < 4; k++ {
				circle(dst, x+float64(k%2*2-1)*r*0.55, y-r*0.3+float64(k/2)*r*0.6, r*0.1, rgb(0xf0c82a))
			}
		}
	case sim.KitTricot: // un panier : trois pelotes, deux aiguilles
		line(dst, x-r*0.2, y-r*0.9, x+r*0.3, y+r*0.1, r*0.08, rgb(0xc0c0c8))
		line(dst, x+r*0.3, y-r*0.9, x-r*0.1, y+r*0.1, r*0.08, rgb(0xc0c0c8))
		for k := 0; k < 3; k++ {
			ball(dst, x-r*0.5+float64(k)*r*0.5, y-r*0.1, r*0.3, []uint32{0xc8323a, 0x2a4aa8, 0xf0c82a}[k])
		}
		roundRect(dst, x-r*0.9, y, r*1.8, r*0.75, r*0.15, rgb(c))
		line(dst, x-r*0.85, y+r*0.35, x+r*0.85, y+r*0.35, r*0.06, rgba(0x000000, 0.2))
	default: // un tissu plié (toile, drap, soie) : trois plis
		for k := 2; k >= 0; k-- {
			yy := y - r*0.5 + float64(k)*r*0.4
			roundRect(dst, x-r*0.85, yy, r*1.7, r*0.42, r*0.12, rgb(c))
			line(dst, x-r*0.8, yy+r*0.38, x+r*0.8, yy+r*0.38, r*0.05, rgba(0x000000, 0.18))
		}
		if it == sim.Soie || it == sim.SoieTeinte { // le reflet de la soie
			line(dst, x-r*0.6, y-r*0.4, x+r*0.2, y-r*0.4, r*0.08, rgba(0xffffff, 0.6))
		}
	}
	return true
}
