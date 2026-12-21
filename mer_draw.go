package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le restaurant de la mer (21/12) : la salle de la crêperie habillée en bord de mer (plancher blanchi,
// hublots, filet de pêche, bouée, ancre), la plage de l'autre côté du mur de droite, des postes froids
// (les entrées, sur la glace pilée) et chauds (les plats, sur le feu), et ses huit plats.

// merHall : le sol de la salle (un plancher blanchi, un grand tapis bleu) et sa décoration.
func (g *game) merHall(dst *ebiten.Image, p *sim.Place, kx, sy, kw float64) {
	// le sol : une marinière (de larges bandes blanches et bleu marine), un plancher en dessous
	rect(dst, kx, sy, kw, sim.CrepBotY-sy, rgb(0xf7f8fa))
	k := 0
	for y := sy; y < sim.CrepBotY; y += 60 {
		if k%2 == 1 {
			rect(dst, kx, y, kw, math.Min(60, sim.CrepBotY-y), rgb(0xdbe8f5)) // (un bleu très doux : rappeler la marinière sans gêner la lecture)
		}
		k++
	}
	for x := kx + 300.0; x < kx+kw; x += 300 { // (les lattes)
		line(dst, x, sy, x, sim.CrepBotY, 1.2, rgba(0x000000, 0.06))
	}
	// un filet de pêche dans le coin en bas à droite, avec ses flotteurs
	nx, ny := p.RestoBX1()-420, sim.CrepBotY-300.0
	for k := 0; k <= 8; k++ {
		f := float64(k) / 8
		line(dst, nx+f*380, ny, nx+380, ny+f*280, 2, rgba(0x6e5a3a, 0.55))
		line(dst, nx+f*380, ny, nx+f*380*0.2, ny+280, 2, rgba(0x6e5a3a, 0.4))
	}
	for k := 0; k < 5; k++ {
		circle(dst, nx+40+float64(k)*80, ny+6, 11, rgb(0xf08a24))
	}
	// une bouée de sauvetage et une ancre, près de l'entrée
	bx, by := sim.CrepDoorX-420, sim.CrepBotY-110.0
	ring(dst, bx, by, 40, 18, rgb(0xffffff))
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		line(dst, bx+math.Cos(a)*31, by+math.Sin(a)*31, bx+math.Cos(a)*49, by+math.Sin(a)*49, 14, rgb(0xd9342b))
	}
	ax, ay := sim.CrepDoorX+420, sim.CrepBotY-140.0
	ac := rgb(0x3d4a5c)
	ring(dst, ax, ay-46, 12, 5, ac)
	line(dst, ax, ay-34, ax, ay+50, 9, ac)
	line(dst, ax-30, ay-14, ax+30, ay-14, 7, ac)
	for _, d := range []float64{-1, 1} {
		line(dst, ax, ay+50, ax+d*38, ay+22, 8, ac)
		polygon(dst, []V{{X: ax + d*38, Y: ay + 6}, {X: ax + d*52, Y: ay + 30}, {X: ax + d*30, Y: ay + 28}}, ac)
	}
}

// merWalls : les murs blancs à liseré bleu, et des hublots (la vue sur la mer) dans le mur du bas.
func merWalls(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	rect(dst, b.X, b.Y, b.W, b.H, rgb(0xffffff))
	// des rayures bretonnes : bleu marine et blanc, le long du mur
	if b.W >= b.H {
		n := 0
		for y := b.Y; y < b.Y+b.H; y += 12 {
			if n%2 == 0 {
				rect(dst, b.X, y, b.W, math.Min(6, b.Y+b.H-y), rgb(0x9dbbdc))
			}
			n++
		}
	} else {
		n := 0
		for x := b.X; x < b.X+b.W; x += 12 {
			if n%2 == 0 {
				rect(dst, x, b.Y, math.Min(6, b.X+b.W-x), b.H, rgb(0x9dbbdc))
			}
			n++
		}
	}
	if s.ID == "mur_bas_g" || s.ID == "mur_bas_d" || s.ID == "mur_gauche" || s.ID == "mur_droite" {
		vert := b.H > b.W
		n := b.W
		if vert {
			n = b.H
		}
		for k := 160.0; k < n-80; k += 420 {
			x, y := b.X+k, b.Y+b.H/2
			if vert {
				x, y = b.X+b.W/2, b.Y+k
			}
			if vert && (y < sim.CrepWallY+sim.CrepWallH || y > sim.CrepBotY-40) {
				continue // (les hublots donnent sur la salle)
			}
			r := math.Min(b.W, b.H)/2 + 4 // (dans l'épaisseur du mur)
			circle(dst, x, y, r, rgb(0xb08a3a))
			circle(dst, x, y, r*0.75, rgb(0x5fb4e6))
			ellipse(dst, x-r*0.2, y-r*0.25, r*0.3, r*0.18, rgba(0xffffff, 0.7))
		}
	}
}

// merBeach : la plage derrière le mur de droite (pas de terrasse) : le sable, les vagues.
func (g *game) merBeach(dst *ebiten.Image, x0, x1 float64) {
	if x1 <= x0 {
		return
	}
	rect(dst, x0, 300, x1-x0, sim.CrepBotY-280, rgb(0xf1dfb0))
	sea := x0 + (x1-x0)*0.55
	rect(dst, sea, 300, x1-sea, sim.CrepBotY-280, rgb(0x3d8fd1))
	for y := 330.0; y < sim.CrepBotY; y += 70 {
		w := math.Sin(g.t*1.5+y/90) * 14
		ellipse(dst, sea+w, y, 22, 8, rgba(0xffffff, 0.8))
		line(dst, sea+60, y+20, sea+160, y+20, 3, rgba(0xffffff, 0.35))
	}
	// un parasol, une serviette
	roundRect(dst, x0+80, 700, 90, 180, 10, rgb(0xd9342b))
	for k := 0; k < 4; k++ {
		rect(dst, x0+80, 715+float64(k)*44, 90, 18, rgb(0xffffff))
	}
}

// merStation : un poste de chef. Les entrées : une planche sur de la glace pilée ; les plats : le feu
// et une poêle (fumante quand ça cuit).
func (g *game) merStation(dst *ebiten.Image, s *sim.Station) {
	b := s.Body
	if sim.IsMerStarter(s.Item) {
		roundRect(dst, b.X+14, b.Y+80, 130, 46, 8, rgb(0xdff1fb))
		for k := 0; k < 14; k++ {
			circle(dst, b.X+24+float64(k%7)*18, b.Y+92+float64(k/7)*18, 6, rgba(0xffffff, 0.9))
		}
		if s.Working || s.Pile > 0 {
			ellipse(dst, b.X+80, b.Y+102, 36, 14, rgb(0xffffff))
			drawItem(dst, s.Item, b.X+80, b.Y+98, 13)
		}
	} else {
		roundRect(dst, b.X+14, b.Y+78, 130, 50, 8, rgb(0x2b2b2b))
		ring(dst, b.X+79, b.Y+103, 20, 4, rgb(0x3a7bd5))
		if s.Working {
			for k := 0; k < 8; k++ {
				a := float64(k) * math.Pi / 4
				circle(dst, b.X+79+math.Cos(a)*20, b.Y+103+math.Sin(a)*9, 3, rgb(0x5aa0ff))
			}
		}
		ellipse(dst, b.X+79, b.Y+100, 30, 14, rgb(0x55595e))
		line(dst, b.X+108, b.Y+100, b.X+140, b.Y+92, 6, rgb(0x2b2b2b))
		if s.Working || s.Pile > 0 {
			drawItem(dst, s.Item, b.X+79, b.Y+97, 12)
		}
		if s.Working {
			for k := 0; k < 3; k++ {
				yy := b.Y + 70 - math.Mod(g.t*30+float64(k)*14, 40)
				circle(dst, b.X+66+float64(k)*13, yy, 6, rgba(0xffffff, 0.45))
			}
		}
	}
	drawItem(dst, s.Item, b.X+b.W-46, b.Y+102, 20)
	if s.Pile > 0 {
		say(dst, "Prêt !", b.X+b.W-46, b.Y+50, 16, true, 0, rgb(0x2fa86b))
	}
	sign(dst, b.C().X, b.Y+b.H-4, s.Name)
}

// drawItemMer : les entrées et les plats du restaurant de la mer.
func drawItemMer(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.MerFirst || it >= sim.MerFirst+sim.MerN {
		return false
	}
	plate := func(c uint32) {
		ellipse(dst, x, y+r*0.15, r*1.05, r*0.75, rgb(0xb8c4cc))
		ellipse(dst, x, y+r*0.1, r, r*0.7, rgb(c))
	}
	switch it - sim.MerFirst {
	case 0: // le plateau d'huîtres : de la glace, six huîtres ouvertes, un citron
		ellipse(dst, x, y+r*0.15, r*1.05, r*0.78, rgb(0x8c969e))
		ellipse(dst, x, y+r*0.1, r*0.98, r*0.72, rgb(0xe6f2f8))
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			hx, hy := x+math.Cos(a)*r*0.55, y+r*0.1+math.Sin(a)*r*0.38
			ellipse(dst, hx, hy, r*0.24, r*0.16, rgb(0x9a958a))
			ellipse(dst, hx, hy, r*0.16, r*0.1, rgb(0xd8d2bf))
		}
		circle(dst, x, y+r*0.1, r*0.2, rgb(0xf6e04a))
	case 1: // la brandade : un gratin doré dans un plat
		plate(0xf4f1ea)
		ellipse(dst, x, y+r*0.05, r*0.72, r*0.45, rgb(0xe9c77a))
		for k := 0; k < 5; k++ {
			circle(dst, x-r*0.45+float64(k)*r*0.22, y+r*(0.05+0.1*float64(k%2)), r*0.09, rgb(0xc8913f))
		}
		ellipse(dst, x+r*0.4, y-r*0.18, r*0.1, r*0.05, rgb(0x4f8a2a))
	case 2: // la Saint-Jacques sur son lit de mangue : une coquille, la noix, des dés orange
		polygon(dst, []V{{X: x, Y: y + r*0.6}, {X: x - r*0.95, Y: y - r*0.2}, {X: x - r*0.5, Y: y - r*0.7}, {X: x + r*0.5, Y: y - r*0.7}, {X: x + r*0.95, Y: y - r*0.2}}, rgb(0xf1d7b8))
		for k := -2; k <= 2; k++ {
			line(dst, x, y+r*0.55, x+float64(k)*r*0.35, y-r*0.6, r*0.06, rgb(0xd9b48a))
		}
		for k := 0; k < 5; k++ {
			rect(dst, x-r*0.5+float64(k)*r*0.22, y-r*0.05+float64(k%2)*r*0.12, r*0.16, r*0.16, rgb(0xf5a524))
		}
		ellipse(dst, x, y-r*0.15, r*0.3, r*0.22, rgb(0xfbf4e6))
		ellipse(dst, x, y-r*0.2, r*0.22, r*0.12, rgb(0xe8c48a))
	case 3: // les moules frites : une cocotte noire pleine de moules, des frites à côté
		ellipse(dst, x-r*0.2, y+r*0.1, r*0.75, r*0.55, rgb(0x2b2b2b))
		for k := 0; k < 7; k++ {
			a := float64(k) * math.Pi * 2 / 7
			ellipse(dst, x-r*0.2+math.Cos(a)*r*0.38, y+r*0.05+math.Sin(a)*r*0.25, r*0.17, r*0.09, rgb(0x1f2440))
			ellipse(dst, x-r*0.2+math.Cos(a)*r*0.38, y+r*0.05+math.Sin(a)*r*0.25, r*0.08, r*0.04, rgb(0xf08a3a))
		}
		roundRect(dst, x+r*0.45, y-r*0.35, r*0.5, r*0.8, r*0.08, rgb(0xd9342b))
		for k := 0; k < 4; k++ {
			rect(dst, x+r*0.5+float64(k)*r*0.11, y-r*0.65+float64(k%2)*r*0.1, r*0.08, r*0.45, rgb(0xf6cf5a))
		}
	case 4: // la salade de gambas : des feuilles, deux gambas roses, des quartiers d'orange et de tomate
		plate(0xffffff)
		for k := 0; k < 5; k++ {
			ellipse(dst, x-r*0.5+float64(k)*r*0.25, y+r*0.1, r*0.2, r*0.13, rgb(0x6cbf4a))
		}
		for _, d := range []float64{-1, 1} {
			for k := 0; k < 6; k++ {
				a := math.Pi*0.2 + float64(k)/5*math.Pi*0.9
				circle(dst, x+d*r*0.25+math.Cos(a)*r*0.25, y-r*0.05+math.Sin(a)*r*0.2*d, r*0.08, rgb(0xf07a5a))
			}
		}
		circle(dst, x-r*0.6, y+r*0.3, r*0.14, rgb(0xf5a524))
		circle(dst, x+r*0.6, y+r*0.3, r*0.14, rgb(0xd9342b))
	case 5: // le tartare saumon-thon : deux petits cylindres (orange, rouge sombre), une rondelle de citron
		plate(0xffffff)
		ellipse(dst, x-r*0.3, y+r*0.2, r*0.3, r*0.15, rgb(0xd9603a))
		rect(dst, x-r*0.6, y-r*0.2, r*0.6, r*0.4, rgb(0xf08060))
		ellipse(dst, x-r*0.3, y-r*0.2, r*0.3, r*0.15, rgb(0xf7a080))
		ellipse(dst, x+r*0.35, y+r*0.2, r*0.3, r*0.15, rgb(0x8a1f2a))
		rect(dst, x+r*0.05, y-r*0.2, r*0.6, r*0.4, rgb(0xa82a3a))
		ellipse(dst, x+r*0.35, y-r*0.2, r*0.3, r*0.15, rgb(0xc84050))
		circle(dst, x, y+r*0.45, r*0.15, rgb(0xf6e04a))
	case 6: // les rillettes de sardines : un pot, des tartines
		roundRect(dst, x-r*0.75, y-r*0.5, r*0.7, r*0.9, r*0.12, rgb(0xeef3f7))
		rect(dst, x-r*0.7, y-r*0.2, r*0.6, r*0.55, rgb(0xd8c8b0))
		rect(dst, x-r*0.8, y-r*0.6, r*0.8, r*0.18, rgb(0x2b6cb0))
		for k := 0; k < 2; k++ {
			roundRect(dst, x+r*0.05, y-r*0.35+float64(k)*r*0.5, r*0.8, r*0.35, r*0.1, rgb(0xd9a35a))
			rect(dst, x+r*0.12, y-r*0.3+float64(k)*r*0.5, r*0.66, r*0.2, rgb(0xe8dcc8))
		}
	case 7: // le pavé de saumon rôti au miel : le pavé doré, du riz, de la salade
		plate(0xffffff)
		ellipse(dst, x+r*0.35, y+r*0.15, r*0.4, r*0.28, rgb(0xfbfaf4))
		for k := 0; k < 6; k++ {
			circle(dst, x+r*0.2+float64(k%3)*r*0.15, y+r*(0.08+0.12*float64(k/3)), r*0.05, rgb(0xe6e1d0))
		}
		ellipse(dst, x-r*0.6, y+r*0.25, r*0.22, r*0.14, rgb(0x6cbf4a))
		roundRect(dst, x-r*0.45, y-r*0.35, r*0.7, r*0.45, r*0.1, rgb(0xf08a5a))
		roundRect(dst, x-r*0.45, y-r*0.38, r*0.7, r*0.18, r*0.08, rgb(0xd9862a))
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.35+float64(k)*r*0.2, y-r*0.2, x-r*0.25+float64(k)*r*0.2, y, r*0.04, rgba(0xffffff, 0.6))
		}
	}
	return true
}
