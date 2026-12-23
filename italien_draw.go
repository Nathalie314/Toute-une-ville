package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le restaurant italien (30/12) : une trattoria. Le sol en tomettes, des murs ocre avec un liseré vert, blanc et
// rouge, des nappes à carreaux verts, une petite place avec sa fontaine et ses citronniers derrière le mur de
// droite (pas de terrasse). En cuisine : une grande marmite d'eau qui bout et la poêle de la sauce.

// italHall : le sol de la salle (des tomettes), une vieille Vespa et un tonneau de vin près de l'entrée.
func (g *game) italHall(dst *ebiten.Image, p *sim.Place, kx, sy, kw float64) {
	rect(dst, kx, sy, kw, sim.CrepBotY-sy, rgb(0xd98c5f))
	const tw = 64.0
	for y := sy; y < sim.CrepBotY; y += tw {
		off := 0.0
		if int((y-sy)/tw)%2 == 1 {
			off = tw / 2
		}
		line(dst, kx, y, kx+kw, y, 2, rgba(0x8a4a2a, 0.35))
		for x := kx - off; x < kx+kw; x += tw {
			if x > kx {
				line(dst, x, y, x, math.Min(y+tw, sim.CrepBotY), 2, rgba(0x8a4a2a, 0.3))
			}
		}
	}
	// un grand tapis vert sous les tables du milieu
	roundRect(dst, 900, 600, 2300, 420, 30, rgba(0x2a7a3a, 0.10))
	// la Vespa, à gauche de l'entrée
	vx, vy := sim.CrepDoorX-420, sim.CrepBotY-120.0
	ellipse(dst, vx+6, vy+44, 70, 12, rgba(0x000000, 0.18))
	circle(dst, vx-46, vy+30, 18, rgb(0x2b2b2b))
	circle(dst, vx+46, vy+30, 18, rgb(0x2b2b2b))
	roundRect(dst, vx-56, vy-10, 112, 40, 18, rgb(0x8fd0c8))
	roundRect(dst, vx+20, vy-46, 18, 50, 6, rgb(0x8fd0c8))
	line(dst, vx+10, vy-50, vx+50, vy-50, 5, rgb(0x3a3a3a))
	roundRect(dst, vx-40, vy-22, 50, 16, 8, rgb(0x6a4a2a))
	// le tonneau de vin, à droite de l'entrée
	bx, by := sim.CrepDoorX+420, sim.CrepBotY-120.0
	ellipse(dst, bx+4, by+46, 50, 10, rgba(0x000000, 0.18))
	roundRect(dst, bx-40, by-44, 80, 90, 22, rgb(0x8a5a33))
	for _, dy := range []float64{-26, 0, 26} {
		rect(dst, bx-40, by+dy-4, 80, 7, rgb(0x5a5c60))
	}
	circle(dst, bx, by, 8, rgb(0x5a3a1e))
}

// italWalls : des murs ocre crépis, un liseré vert, blanc et rouge.
func italWalls(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	rect(dst, b.X, b.Y, b.W, b.H, rgb(0xe8b96a))
	for k := 0; k < int(b.W*b.H/900); k++ { // (le crépi)
		x := b.X + math.Mod(float64(k)*37.7, math.Max(1, b.W))
		y := b.Y + math.Mod(float64(k)*19.3, math.Max(1, b.H))
		circle(dst, x, y, 1.5, rgba(0xb07a3a, 0.35))
	}
	cols := []uint32{0x2a8a3a, 0xffffff, 0xc8302a}
	if b.W >= b.H {
		h := math.Min(9, b.H/3)
		for i, c := range cols {
			rect(dst, b.X, b.Y+float64(i)*h, b.W, h, rgb(c))
		}
	} else {
		w := math.Min(9, b.W/3)
		for i, c := range cols {
			rect(dst, b.X+float64(i)*w, b.Y, w, b.H, rgb(c))
		}
	}
}

// italPiazza : la petite place derrière le mur de droite : des pavés, une fontaine, deux citronniers en pot.
func (g *game) italPiazza(dst *ebiten.Image, x0, x1 float64) {
	if x1 <= x0 {
		return
	}
	rect(dst, x0, 300, x1-x0, sim.CrepBotY-280, rgb(0xcfc4b0))
	for y := 300.0; y < sim.CrepBotY+20; y += 36 {
		off := 0.0
		if int(y/36)%2 == 1 {
			off = 24
		}
		for x := x0 + off; x < x1; x += 48 {
			roundRect(dst, x+2, y+2, 44, 32, 8, rgb(0xbdb19b))
		}
	}
	cx, cy := (x0+x1)/2, 760.0
	circle(dst, cx, cy, 150, rgb(0x9a948a))
	circle(dst, cx, cy, 132, rgb(0x5fb4e6))
	for k := 0; k < 6; k++ { // (les jets d'eau)
		a := float64(k)*math.Pi/3 + g.t*0.5
		r := 50 + 20*math.Sin(g.t*3+float64(k))
		circle(dst, cx+math.Cos(a)*r, cy+math.Sin(a)*r, 6, rgba(0xffffff, 0.7))
	}
	circle(dst, cx, cy, 30, rgb(0xb8b2a6))
	circle(dst, cx, cy, 14, rgb(0xd8f0ff))
	for _, d := range []float64{-1, 1} { // les citronniers
		tx, ty := cx+d*260, 440.0
		roundRect(dst, tx-34, ty+30, 68, 54, 10, rgb(0xb5562a))
		circle(dst, tx, ty, 58, rgb(0x3f8a3a))
		circle(dst, tx-18, ty-14, 36, rgb(0x56a24a))
		for k := 0; k < 6; k++ {
			a := float64(k) * 1.1
			circle(dst, tx+math.Cos(a)*34, ty+math.Sin(a)*30, 8, rgb(0xf5d33a))
		}
	}
}

// italStation : un poste de chef : la marmite où cuisent les pâtes, la poêle de la sauce.
func (g *game) italStation(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	roundRect(dst, b.X+14, b.Y+78, 130, 50, 8, rgb(0x2b2b2b)) // (le piano de cuisson)
	// la marmite, et ses bulles quand ça bout
	circle(dst, b.X+50, b.Y+100, 26, rgb(0x9aa0a8))
	circle(dst, b.X+50, b.Y+100, 21, rgb(0xd6ecf5))
	if s.Working {
		for k := 0; k < 5; k++ {
			a := g.t*3 + float64(k)*1.3
			circle(dst, b.X+50+math.Cos(a)*11, b.Y+100+math.Sin(a)*9, 3, rgba(0xffffff, 0.9))
		}
		for k := 0; k < 3; k++ {
			yy := b.Y + 70 - math.Mod(g.t*30+float64(k)*14, 40)
			circle(dst, b.X+40+float64(k)*12, yy, 6, rgba(0xffffff, 0.45))
		}
	}
	// la poêle de la sauce
	circle(dst, b.X+108, b.Y+102, 20, rgb(0x3a3a3a))
	line(dst, b.X+126, b.Y+102, b.X+146, b.Y+96, 6, rgb(0x2b2b2b))
	if s.Working || s.Pile > 0 {
		circle(dst, b.X+108, b.Y+102, 15, rgb(italSauce(s.Item)))
	}
	drawItem(dst, s.Item, b.X+b.W-46, b.Y+102, 20)
	if s.Pile > 0 {
		say(dst, "Prêt !", b.X+b.W-46, b.Y+50, 16, true, 0, rgb(0x2fa86b))
	}
	sign(dst, b.C().X, b.Y+b.H-4, s.Name)
}

// italSauce : la couleur de la sauce d'un plat.
func italSauce(it sim.Item) uint32 {
	switch it - sim.ItalFirst {
	case 0, 2, 9, 11: // bolognaise, arrabbiata, sauce tomate, lasagnes
		return 0xc8302a
	case 6: // pesto
		return 0x4a9a3a
	case 5: // courgettes
		return 0x7ab85a
	case 7: // crème-saumon
		return 0xf5c6a8
	case 8: // palourdes
		return 0xe8dcb8
	}
	return 0xf6ecd0 // (crème, fromage)
}

// drawItemItal : les assiettes de pâtes du restaurant italien.
func drawItemItal(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if !sim.IsItalDish(it) {
		return false
	}
	k := int(it - sim.ItalFirst)
	// l'assiette creuse
	ellipse(dst, x, y+r*0.15, r*1.05, r*0.8, rgb(0xd8dde2))
	ellipse(dst, x, y+r*0.1, r*0.95, r*0.7, rgb(0xffffff))
	pc := rgb(0xf2d27a)
	sauce := rgb(italSauce(it))
	switch k {
	case 0, 1, 8: // les spaghetti et les linguine : un nid de pâtes longues
		for j := 0; j < 4; j++ {
			ring(dst, x, y, r*(0.18+float64(j)*0.12), r*0.08, pc)
		}
	case 3: // les macaronis gratinés : un plat doré
		ellipse(dst, x, y, r*0.7, r*0.5, rgb(0xf0c060))
		for j := 0; j < 6; j++ {
			circle(dst, x-r*0.4+float64(j%3)*r*0.4, y-r*0.15+float64(j/3)*r*0.3, r*0.1, rgb(0xc8862a))
		}
	case 11: // les lasagnes : une part en couches
		for j := 0; j < 4; j++ {
			c := pc
			if j%2 == 1 {
				c = sauce
			}
			rect(dst, x-r*0.5, y-r*0.35+float64(j)*r*0.18, r, r*0.18, c)
		}
		rect(dst, x-r*0.5, y-r*0.4, r, r*0.08, rgb(0xd9a040))
	case 9, 10: // les raviolis, les tortellinis
		for j := 0; j < 5; j++ {
			a := float64(j) * 2 * math.Pi / 5
			px, py := x+math.Cos(a)*r*0.38, y+math.Sin(a)*r*0.28
			if k == 9 {
				roundRect(dst, px-r*0.17, py-r*0.17, r*0.34, r*0.34, r*0.05, rgb(0xf5c542))
			} else {
				circle(dst, px, py, r*0.16, rgb(0xf5c542))
				circle(dst, px, py, r*0.06, rgb(0xfff4d0))
			}
		}
	default: // les pâtes courtes : penne, farfalle, rigatoni, fusilli, tagliatelles en nid
		for j := 0; j < 7; j++ {
			a := float64(j) * 0.9
			px, py := x+math.Cos(a)*r*0.4*float64(j%3)/2, y+math.Sin(a)*r*0.3*float64(j%3)/2
			ellipse(dst, px, py, r*0.16, r*0.09, pc)
		}
	}
	// la sauce sur le dessus (pas sur les macaronis ni les lasagnes)
	if k != 3 && k != 11 {
		ellipse(dst, x, y-r*0.02, r*0.32, r*0.22, sauce)
	}
	switch k {
	case 6, 9: // une feuille de basilic
		ellipse(dst, x+r*0.12, y-r*0.18, r*0.14, r*0.08, rgb(0x2a7a3a))
	case 8: // deux palourdes
		ellipse(dst, x-r*0.45, y+r*0.12, r*0.16, r*0.12, rgb(0xd8c8a8))
		ellipse(dst, x+r*0.45, y+r*0.1, r*0.16, r*0.12, rgb(0xd8c8a8))
	case 7: // le saumon
		rect(dst, x-r*0.1, y-r*0.1, r*0.25, r*0.12, rgb(0xf08a5a))
	case 1, 4: // des lardons de jambon
		for j := 0; j < 3; j++ {
			rect(dst, x-r*0.2+float64(j)*r*0.15, y-r*0.05+float64(j%2)*r*0.1, r*0.1, r*0.08, rgb(0xe89a9a))
		}
	}
	return true
}
