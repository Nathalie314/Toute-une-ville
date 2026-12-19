package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le fleuriste (18/12) : le jardin (douze fleurs, la serre des orchidées), la chambre froide et ses
// casiers, l'atelier et ses tables de composition, la boutique, et les icônes des fleurs et des bouquets.

// fleurPetal : la couleur des pétales ; fleurHeart : celle du cœur.
var fleurPetal = map[sim.Item]uint32{
	sim.Tulipe: 0xe8344a, sim.Jonquille: 0xf7d21e, sim.Marguerite: 0xffffff, sim.Jacinthe: 0x7a6ae0,
	sim.Oeillet: 0xff7aa8, sim.Iris: 0x5a4ac8, sim.Pivoine: 0xf7a6c4, sim.Dahlia: 0xf0742a,
	sim.Lys: 0xfdf6ee, sim.Rose: 0xd8203a, sim.Jasmin: 0xfffcf4, sim.Orchidee: 0xd77ad8,
}
var fleurHeart = map[sim.Item]uint32{
	sim.Tulipe: 0x8a1a2a, sim.Jonquille: 0xf59a1e, sim.Marguerite: 0xf5c518, sim.Jacinthe: 0x5a4ab0,
	sim.Oeillet: 0xe0507e, sim.Iris: 0xf5d21e, sim.Pivoine: 0xf08aa8, sim.Dahlia: 0xc04a1a,
	sim.Lys: 0xf0a040, sim.Rose: 0x9a1028, sim.Jasmin: 0xf5e08a, sim.Orchidee: 0xf5f0f8,
}

func init() {
	for it, c := range fleurPetal {
		cropCol[it] = c
	}
}

// fleurOf : la fleur d'un produit du fleuriste (pour les couleurs), ou les fleurs d'un mélange.
func fleursOf(it sim.Item) []sim.Item {
	switch it {
	case sim.BqPrintanier:
		return []sim.Item{sim.Tulipe, sim.Jonquille, sim.Jacinthe}
	case sim.BqEte:
		return []sim.Item{sim.Marguerite, sim.Dahlia, sim.Iris}
	case sim.BqRomantique:
		return []sim.Item{sim.Rose, sim.Pivoine, sim.Rose}
	case sim.BqMariee:
		return []sim.Item{sim.Rose, sim.Lys, sim.Jasmin}
	case sim.CentreTable:
		return []sim.Item{sim.Oeillet, sim.Dahlia, sim.Lys}
	case sim.Couronne:
		return []sim.Item{sim.Marguerite, sim.Oeillet, sim.Jasmin}
	case sim.OrchideePot:
		return []sim.Item{sim.Orchidee}
	}
	if it >= sim.BqTulipes && it <= sim.BqJasmin {
		return []sim.Item{sim.Fleurs[it-sim.BqTulipes]}
	}
	return nil
}

// fleurGround : le jardin, la chambre froide, l'atelier, la boutique, la route.
func (g *game) fleurGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xe8dcc0)
	zs := sim.TeamZones(p.ID)
	x0, x1 := zs[0].X0, zs[0].X1
	// le jardin : une pelouse bordée de buis
	roundRect(dst, x0-40, -700, x1-x0+80, 690, 34, rgb(0x8cc46a))
	roundRect(dst, x0-30, -690, x1-x0+60, 670, 30, rgba(0xa6d67e, 0.9))
	roundRect(dst, x0-130, -690, 270, 34, 10, rgb(0x3a7a3a))
	say(dst, "LE JARDIN", x0+5, -673, 18, true, 0, rgb(0xfffbe6))
	// la serre des orchidées : une petite serre vitrée autour de leur champ
	if s := p.Station("orchidees"); s != nil && s.Built {
		b := s.Body
		roundRect(dst, b.X-26, b.Y-40, b.W+52, b.H+50, 12, rgba(0xd8f0f8, 0.55))
		for x := b.X - 20; x < b.X+b.W+30; x += 60 {
			rect(dst, x, b.Y-40, 4, b.H+50, rgba(0x8aa0a8, 0.6))
		}
		polygon(dst, []V{{X: b.X - 36, Y: b.Y - 40}, {X: b.X + b.W/2, Y: b.Y - 96}, {X: b.X + b.W + 36, Y: b.Y - 40}}, rgba(0xcfe9f2, 0.8))
		line(dst, b.X-36, b.Y-40, b.X+b.W/2, b.Y-96, 5, rgb(0x7f8a8e))
		line(dst, b.X+b.W/2, b.Y-96, b.X+b.W+36, b.Y-40, 5, rgb(0x7f8a8e))
	}
	// le chemin sous le jardin
	roundRect(dst, x0-60, -70, x1-x0+120, 110, 50, path)
	// la chambre froide : un long bâtiment carrelé de blanc, givré
	cy := sim.FleurFroidY
	roundRect(dst, x0-40, cy-40, x1-x0+80, 340, 24, rgb(0x9ab8c8))
	roundRect(dst, x0-30, cy-30, x1-x0+60, 320, 20, rgb(0xeaf4f8))
	for x := x0 - 20; x < x1+20; x += 50 {
		for y := cy - 20; y < cy+280; y += 50 {
			if int((x+y)/50)%2 == 0 {
				rect(dst, x+2, y+2, 46, 46, rgba(0xcfe4ee, 0.6))
			}
		}
	}
	for k := 0; k < 40; k++ { // (des flocons de givre sur le mur du haut)
		fx := x0 + math.Mod(float64(k)*397, x1-x0)
		say(dst, "*", fx, cy-26+math.Mod(float64(k)*13, 10), 16, true, 0, rgba(0xffffff, 0.8))
	}
	roundRect(dst, x0-150, cy-30, 290, 34, 10, rgb(0x3a6a8a))
	say(dst, "CHAMBRE FROIDE", x0-5, cy-13, 18, true, 0, rgb(0xffffff))
	// l'atelier : un parquet clair
	roundRect(dst, x0-40, 420, x1-x0+80, 500, 30, rgb(0xc8a070))
	roundRect(dst, x0-30, 430, x1-x0+60, 480, 26, rgb(0xf0e0c4))
	for x := x0 - 20.0; x < x1+20; x += 120 {
		line(dst, x, 432, x, 908, 2, rgba(0xc8a070, 0.4))
	}
	roundRect(dst, x0-130, 440, 270, 34, 10, rgb(0x9a4a6a))
	say(dst, "L'ATELIER", x0+5, 457, 18, true, 0, rgb(0xfffbe6))
	// la boutique : des tomettes roses
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0xc8789a))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xfbe4ec))
	for x := 120.0; x < p.W-140; x += 60 {
		for y := 1040.0; y < 1440; y += 60 {
			if int((x+y)/60)%2 == 0 {
				rect(dst, x+2, y+2, 56, 56, rgba(0xf0b8cc, 0.35))
			}
		}
	}
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-160, 1470, 320, 46, 8, rgb(0xc04a7a))
	say(dst, "LE FLEURISTE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// des bacs de fleurs le long de la boutique
	for x := 80.0; x < p.W-80; x += 40 {
		if math.Abs(x-gx) < 110 {
			continue
		}
		ellipse(dst, x, 1530, 20, 12, rgb(0x4a8a3a))
		c := sim.Fleurs[int(x/40)%len(sim.Fleurs)]
		circle(dst, x-6, 1520, 5, rgb(fleurPetal[c]))
		circle(dst, x+6, 1523, 5, rgb(fleurPetal[c]))
	}
}

// drawFleurPlant : les douze fleurs du jardin (faux si ce n'en est pas une).
func drawFleurPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it < sim.Tulipe || it > sim.Orchidee {
		return false
	}
	ripe := gr >= 1
	sway := 0.0
	if ripe {
		sway = math.Sin(t*2+x*0.01) * 2
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	h := 10 + 36*gr
	stem := rgb(0x3f8a3a)
	for k := -1; k <= 1; k++ {
		tx := x + float64(k)*10 + sway
		line(dst, x+float64(k)*3, y, tx, y-h+float64(k*k)*6, 2, stem)
		ellipse(dst, x+float64(k)*7, y-h*0.35, 7*gr+2, 3*gr+1, rgb(0x4f9a3a))
	}
	if gr < 0.45 {
		return true // (des feuilles seulement)
	}
	pc, hc := rgb(fleurPetal[it]), rgb(fleurHeart[it])
	s := math.Min(1, (gr-0.45)/0.55) // (le bouton s'ouvre)
	for k := -1; k <= 1; k++ {
		fx, fy := x+float64(k)*10+sway, y-h+float64(k*k)*6
		drawBloom(dst, it, fx, fy, (4+5*s)*1.0, pc, hc, s)
	}
	return true
}

// drawBloom : une fleur ouverte (r : son rayon ; s : 0 bouton fermé, 1 ouverte).
func drawBloom(dst *ebiten.Image, it sim.Item, x, y, r float64, pc, hc color.RGBA, s float64) {
	switch it {
	case sim.Tulipe: // une coupe
		polygon(dst, []V{{X: x - r, Y: y - r*1.2}, {X: x - r*0.35, Y: y - r*0.6}, {X: x, Y: y - r*1.3}, {X: x + r*0.35, Y: y - r*0.6}, {X: x + r, Y: y - r*1.2}, {X: x + r*0.8, Y: y + r*0.3}, {X: x - r*0.8, Y: y + r*0.3}}, pc)
	case sim.Jonquille: // une corolle étoilée, une trompette au milieu
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			ellipse(dst, x+math.Cos(a)*r*0.7, y+math.Sin(a)*r*0.7, r*0.55, r*0.55, pc)
		}
		circle(dst, x, y, r*0.5*math.Max(0.3, s), hc)
	case sim.Jacinthe, sim.Iris: // une grappe dressée (la jacinthe), des pétales tombants (l'iris)
		if it == sim.Jacinthe {
			for j := 0; j < 5; j++ {
				circle(dst, x+float64(j%2)*r*0.6-r*0.3, y-float64(j)*r*0.45+r*0.4, r*0.45, pc)
			}
			return
		}
		ellipse(dst, x-r*0.6, y+r*0.2, r*0.5, r*0.8, pc)
		ellipse(dst, x+r*0.6, y+r*0.2, r*0.5, r*0.8, pc)
		ellipse(dst, x, y-r*0.6, r*0.45, r*0.8, pc)
		circle(dst, x, y+r*0.1, r*0.25, hc)
	case sim.Lys: // une étoile à six pointes
		for k := 0; k < 6; k++ {
			a := float64(k)*math.Pi/3 - math.Pi/2
			polygon(dst, []V{{X: x, Y: y}, {X: x + math.Cos(a-0.3)*r*0.5, Y: y + math.Sin(a-0.3)*r*0.5}, {X: x + math.Cos(a)*r*1.3, Y: y + math.Sin(a)*r*1.3}, {X: x + math.Cos(a+0.3)*r*0.5, Y: y + math.Sin(a+0.3)*r*0.5}}, pc)
		}
		circle(dst, x, y, r*0.25, hc)
	case sim.Rose, sim.Pivoine, sim.Oeillet: // des pétales en couronnes serrées
		circle(dst, x, y, r, pc)
		circle(dst, x+r*0.15, y-r*0.15, r*0.65, shadeC(pc, 0.85))
		circle(dst, x, y, r*0.35, hc)
		if it == sim.Oeillet {
			for k := 0; k < 8; k++ {
				a := float64(k) * math.Pi / 4
				circle(dst, x+math.Cos(a)*r*0.9, y+math.Sin(a)*r*0.9, r*0.25, pc)
			}
		}
	case sim.Orchidee: // deux grands pétales, une lèvre
		ellipse(dst, x-r*0.7, y, r*0.6, r*0.45, pc)
		ellipse(dst, x+r*0.7, y, r*0.6, r*0.45, pc)
		ellipse(dst, x, y-r*0.6, r*0.4, r*0.6, pc)
		ellipse(dst, x, y+r*0.4, r*0.35, r*0.45, shadeC(pc, 0.75))
		circle(dst, x, y, r*0.18, hc)
	default: // marguerite, dahlia, jasmin : des pétales en rayons
		n := 8
		if it == sim.Dahlia {
			n = 12
		}
		if it == sim.Jasmin {
			n = 5
		}
		for k := 0; k < n; k++ {
			a := float64(k) * 2 * math.Pi / float64(n)
			ellipse(dst, x+math.Cos(a)*r*0.75, y+math.Sin(a)*r*0.75, r*0.42, r*0.42, pc)
		}
		circle(dst, x, y, r*0.38, hc)
	}
}

// drawFleurMachine : un casier de la chambre froide (une armoire vitrée, des seaux de fleurs) ou une
// table de composition (une grande table, les fleurs posées, le ruban, le bouquet fini).
func drawFleurMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 14, rgba(0x000000, 0.16))
	if s.IsCasier() {
		roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(0xb8c4cc))
		roundRect(dst, b.X+10, b.Y+10, b.W-20, b.H-20, 8, rgba(0xe8f6fc, 0.95))
		n := min(6, (s.Pile+5)/6)
		for k := 0; k < 3; k++ {
			bx := b.X + 40 + float64(k)*(b.W-80)/2
			if k < n || (k == 0 && s.Pile > 0) {
				for j := -1; j <= 1; j++ {
					line(dst, bx+float64(j)*6, b.Y+b.H-50, bx+float64(j)*12, b.Y+b.H-92, 2, rgb(0x3f8a3a))
					drawBloom(dst, s.Item, bx+float64(j)*12, b.Y+b.H-96, 9, rgb(fleurPetal[s.Item]), rgb(fleurHeart[s.Item]), 1)
				}
			}
			polygon(dst, []V{{X: bx - 24, Y: b.Y + b.H - 54}, {X: bx + 24, Y: b.Y + b.H - 54}, {X: bx + 18, Y: b.Y + b.H - 18}, {X: bx - 18, Y: b.Y + b.H - 18}}, rgb(0x8aa0b0))
		}
		rect(dst, b.X+10, b.Y+b.H*0.45, b.W-20, 3, rgba(0x9ab8c8, 0.7))
		line(dst, b.X+24, b.Y+20, b.X+60, b.Y+60, 3, rgba(0xffffff, 0.7)) // (un reflet sur la vitre)
		say(dst, itoa(s.Pile), b.X+b.W-24, b.Y+26, 16, true, 0, rgb(0x3a6a8a))
		return
	}
	// la table : un plateau de bois clair sur pieds
	rect(dst, b.X+20, b.Y+90, 8, b.H-90, rgb(0x8a5a33))
	rect(dst, b.X+b.W-28, b.Y+90, 8, b.H-90, rgb(0x8a5a33))
	roundRect(dst, b.X, b.Y+66, b.W, 30, 8, rgb(0xd9b080))
	roundRect(dst, b.X, b.Y+66, b.W, 8, 4, rgb(0xe8c898))
	// les fleurs posées sur la table, en attente
	for k, in := range s.Inputs {
		if s.Buf[in] <= 0 {
			continue
		}
		fx := b.X + 40 + float64(k)*50
		for j := 0; j < min(3, s.Buf[in]); j++ {
			line(dst, fx+float64(j)*8, b.Y+76, fx+float64(j)*8+20, b.Y+60, 2, rgb(0x3f8a3a))
			drawBloom(dst, in, fx+float64(j)*8+22, b.Y+58, 7, rgb(fleurPetal[in]), rgb(fleurHeart[in]), 1)
		}
	}
	// le rouleau de ruban, les ciseaux
	circle(dst, b.X+b.W-50, b.Y+52, 12, rgb(0xe8507a))
	circle(dst, b.X+b.W-50, b.Y+52, 4, rgb(0xf4e0e8))
	if s.Working { // le ruban se déroule
		a := t * 3
		line(dst, b.X+b.W-50, b.Y+64, b.X+b.W-50+math.Cos(a)*16, b.Y+80, 3, rgb(0xe8507a))
	}
	// le bouquet fini, debout dans un vase
	drawItem(dst, s.Item, cx, b.Y+24, 26)
	if s.Pile > 0 {
		say(dst, itoa(s.Pile), b.X+b.W-14, b.Y+12, 15, true, 0, rgb(0x9a4a6a))
	}
}

// drawItemFleur : les icônes du fleuriste (faux si ce n'en est pas une).
func drawItemFleur(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	if it < sim.Tulipe || it > sim.OrchideePot {
		return false
	}
	if it <= sim.Orchidee { // une fleur, sa tige
		line(dst, x, y+r, x, y-r*0.1, r*0.1, rgb(0x3f8a3a))
		ellipse(dst, x+r*0.25, y+r*0.45, r*0.3, r*0.12, rgb(0x4f9a3a))
		drawBloom(dst, it, x, y-r*0.35, r*0.55, rgb(fleurPetal[it]), rgb(fleurHeart[it]), 1)
		return true
	}
	fs := fleursOf(it)
	switch it {
	case sim.CentreTable: // une coupe basse garnie
		ellipse(dst, x, y+r*0.55, r*0.9, r*0.3, rgb(0xb88a5a))
		for k := 0; k < 5; k++ {
			f := fs[k%len(fs)]
			drawBloom(dst, f, x-r*0.6+float64(k)*r*0.3, y+r*0.1-float64(k%2)*r*0.25, r*0.28, rgb(fleurPetal[f]), rgb(fleurHeart[f]), 1)
		}
	case sim.Couronne: // un anneau de feuillage piqué de fleurs
		for k := 0; k < 12; k++ {
			a := float64(k) * math.Pi / 6
			ellipse(dst, x+math.Cos(a)*r*0.65, y+math.Sin(a)*r*0.65, r*0.22, r*0.16, rgb(0x4f9a3a))
		}
		for k := 0; k < 6; k++ {
			a := float64(k)*math.Pi/3 + 0.3
			f := fs[k%len(fs)]
			drawBloom(dst, f, x+math.Cos(a)*r*0.65, y+math.Sin(a)*r*0.65, r*0.2, rgb(fleurPetal[f]), rgb(fleurHeart[f]), 1)
		}
	case sim.OrchideePot: // un pot blanc, une tige courbée, trois fleurs
		polygon(dst, []V{{X: x - r*0.45, Y: y + r*0.3}, {X: x + r*0.45, Y: y + r*0.3}, {X: x + r*0.35, Y: y + r}, {X: x - r*0.35, Y: y + r}}, rgb(0xf4f4f4))
		line(dst, x, y+r*0.3, x, y-r*0.6, r*0.06, rgb(0x5a7a3a))
		line(dst, x, y-r*0.6, x+r*0.5, y-r*0.4, r*0.06, rgb(0x5a7a3a))
		ellipse(dst, x-r*0.2, y+r*0.2, r*0.35, r*0.12, rgb(0x3f8a3a))
		for k := 0; k < 3; k++ {
			drawBloom(dst, sim.Orchidee, x+float64(k)*r*0.25, y-r*0.55+float64(k)*r*0.12, r*0.2, rgb(fleurPetal[sim.Orchidee]), rgb(fleurHeart[sim.Orchidee]), 1)
		}
	default: // un bouquet : les fleurs en dôme, un cornet de papier kraft (blanc pour la mariée), un nœud
		paper := uint32(0xd8b484)
		if it == sim.BqMariee {
			paper = 0xfaf6f0
		}
		for k := 0; k < 7; k++ {
			a := -math.Pi/2 + (float64(k)-3)*0.35
			f := fs[k%len(fs)]
			fx, fy := x+math.Cos(a)*r*0.55, y-r*0.15+math.Sin(a)*r*0.45
			drawBloom(dst, f, fx, fy, r*0.24, rgb(fleurPetal[f]), rgb(fleurHeart[f]), 1)
		}
		polygon(dst, []V{{X: x - r*0.7, Y: y - r*0.1}, {X: x + r*0.7, Y: y - r*0.1}, {X: x + r*0.1, Y: y + r}, {X: x - r*0.1, Y: y + r}}, rgb(paper))
		line(dst, x-r*0.55, y-r*0.05, x+r*0.05, y+r*0.9, r*0.05, rgba(0x8a6a40, 0.5))
		col := uint32(0xe8507a)
		if strings.HasPrefix(sim.Items[it].Name, "Bouquet de mariée") {
			col = 0xf0d8a8
		}
		circle(dst, x-r*0.12, y+r*0.45, r*0.12, rgb(col))
		circle(dst, x+r*0.12, y+r*0.45, r*0.12, rgb(col))
	}
	return true
}

// shadeC : une couleur assombrie (k < 1).
func shadeC(c color.RGBA, k float64) color.RGBA {
	return color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), c.A}
}
