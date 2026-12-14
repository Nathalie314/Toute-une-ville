package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// L'herboristerie : le sol (un espace par famille d'herbes), les seize plantes, les ruches,
// les séchoirs, les alambics, la presse à argan, les ateliers des soins, et les icônes des produits.

func init() {
	for it, c := range map[sim.Item]uint32{
		sim.Menthe: 0x3fae5a, sim.Basilic: 0x2f9a3a, sim.Ciboulette: 0x5aa83a, sim.Estragon: 0x6aa84a, sim.Thym: 0x6a8a5a,
		sim.Laurier: 0x3a6a3a, sim.Verveine: 0x8ac24a, sim.Citronnelle: 0xb8d86a, sim.Passiflore: 0x8a6ad8, sim.Camomille: 0xf5f0d8,
		sim.Lavande: 0x8a6ac8, sim.Eucalyptus: 0x7aa8a0, sim.Romarin: 0x4a7a5a, sim.Argan: 0xa8783a, sim.Souci: 0xf59a1e, sim.Arnica: 0xf5c518,
	} {
		cropCol[it] = c
	}
}

// herbZoneFloor : la couleur du sol de chaque espace.
var herbZoneFloor = map[string]uint32{"aromates": 0xdcecc4, "tisanes": 0xeef0c8, "huiles": 0xe4dcf0, "soins": 0xf3e4d0}

// herboGround : les espaces (leur nom), les chemins, la boutique, les ruches, la route.
func (g *game) herboGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	path := rgb(0xe2d3ae)
	for _, z := range sim.TeamZones(p.ID) {
		a := 0.85
		if !p.ZoneOpen(z.ID) {
			a = 0.35
		}
		roundRect(dst, z.X0-10, -230, z.X1-z.X0+20, 1240, 30, rgba(herbZoneFloor[z.ID], a))
	}
	// le chemin entre les herbes et les machines, celui devant les étals
	roundRect(dst, 300, 462, p.W-480, 110, 50, path)
	roundRect(dst, 60, 880, p.W-120, 150, 60, path)
	for _, z := range sim.TeamZones(p.ID) {
		a := 0.9
		if !p.ZoneOpen(z.ID) {
			a = 0.4
		}
		cx := (z.X0 + z.X1) / 2
		roundRect(dst, cx-130, -215, 260, 34, 10, rgba(0x4a6a3a, a))
		say(dst, strings.ToUpper(z.Name), cx, -198, 18, true, 0, rgba(0xfffbe6, a))
	}
	// la boutique : un carrelage de tomettes, des poutres
	roundRect(dst, 110, 1030, p.W-230, 430, 30, rgb(0xa8784a))
	roundRect(dst, 120, 1040, p.W-250, 410, 26, rgb(0xf0dcc0))
	for x := 120.0; x < p.W-140; x += 60 {
		for y := 1040.0; y < 1440; y += 60 {
			if int((x+y)/60)%2 == 0 {
				rect(dst, x+2, y+2, 56, 56, rgba(0xd9a878, 0.35))
			}
		}
	}
	// les ruches (le miel de ma ferme y attend sa palette)
	h := sim.HerbHives()
	for k := 0; k < 3; k++ {
		drawBeehive(dst, h.X-90+float64(k)*90, h.Y+float64(k%2)*60-40, g.t+float64(k))
	}
	// les colonnes sans champ des huiles et des soins : des pots de fleurs, des étagères de séchage
	for i, z := range sim.TeamZones(p.ID) {
		if i < 2 {
			continue
		}
		for k := 0; ; k++ {
			cx := sim.HerbColX(i, k)
			if cx > z.X1 {
				break
			}
			field := false
			for _, s := range p.Stations {
				if s.Kind == sim.Field && math.Abs(s.Body.C().X-cx) < 50 {
					field = true
				}
			}
			if field {
				continue
			}
			drawHerbPots(dst, cx, 260, i*7+k)
		}
	}
	road(dst, tl, br, sim.RoadY)
	gx := p.Gate.X
	rect(dst, gx-70, 1460, 140, 180, path)
	roundRect(dst, gx-160, 1470, 320, 46, 8, rgb(0x4a7a3a))
	say(dst, "L'HERBORISTERIE", gx, 1493, 24, true, 0, rgb(0xfffbe6))
	// une haie de lavande le long de la boutique (pas devant les quais)
	for x := 80.0; x < p.W-80; x += 34 {
		if math.Abs(x-gx) < 110 {
			continue
		}
		busy := false
		for _, s := range p.Stations {
			if s.Kind == sim.Dock && x > s.Zone.X-20 && x < s.Zone.X+s.Zone.W+20 {
				busy = true
			}
		}
		if busy {
			continue
		}
		ellipse(dst, x, 1530, 18, 12, rgb(0x5a7a4a))
		for k := 0; k < 3; k++ {
			ellipse(dst, x-8+float64(k)*8, 1518-float64(k%2)*4, 3, 7, rgb(0x9a7ad8))
		}
	}
}

// drawBeehive : une ruche en bois, ses abeilles.
func drawBeehive(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x, y+40, 36, 9, rgba(0x000000, 0.2))
	rect(dst, x-30, y-10, 60, 50, rgb(0xe8c068))
	rect(dst, x-30, y+8, 60, 3, rgb(0xb8903a))
	rect(dst, x-30, y+24, 60, 3, rgb(0xb8903a))
	polygon(dst, []V{{X: x - 38, Y: y - 8}, {X: x + 38, Y: y - 8}, {X: x + 30, Y: y - 26}, {X: x - 30, Y: y - 26}}, rgb(0x8a5a33))
	rect(dst, x-8, y+34, 16, 5, rgb(0x3a2a1a))
	for k := 0; k < 3; k++ {
		a := t*3 + float64(k)*2.1
		bx, by := x+math.Cos(a)*40, y-30+math.Sin(a*1.3)*14
		ellipse(dst, bx, by, 4, 3, rgb(0xf5c518))
		line(dst, bx-1, by-3, bx-1, by+3, 1.2, rgb(0x2b2b2b))
		ellipse(dst, bx, by-4, 3, 2, rgba(0xffffff, 0.7))
	}
}

// drawHerbPots : des pots de terre cuite et une étagère de séchage (décor).
func drawHerbPots(dst *ebiten.Image, x, y float64, seed int) {
	// l'étagère : des bouquets qui sèchent, tête en bas
	rect(dst, x-110, y-150, 6, 150, rgb(0x8a5a33))
	rect(dst, x+104, y-150, 6, 150, rgb(0x8a5a33))
	rect(dst, x-110, y-150, 220, 6, rgb(0x8a5a33))
	cols := []uint32{0x9a7ad8, 0x6aa84a, 0xf59a1e, 0x4a7a5a, 0xf5c518, 0x8ac24a}
	for k := 0; k < 6; k++ {
		bx := x - 90 + float64(k)*36
		line(dst, bx, y-144, bx, y-124, 1.5, rgb(0x6a4a2a))
		c := cols[(k+seed)%len(cols)]
		for j := 0; j < 4; j++ {
			ellipse(dst, bx-6+float64(j)*4, y-112+float64(j%2)*5, 3, 9, rgb(c))
		}
	}
	// les pots
	for k := 0; k < 3; k++ {
		px := x - 70 + float64(k)*70
		polygon(dst, []V{{X: px - 22, Y: y - 30}, {X: px + 22, Y: y - 30}, {X: px + 16, Y: y + 8}, {X: px - 16, Y: y + 8}}, rgb(0xc8683a))
		rect(dst, px-25, y-36, 50, 8, rgb(0xb05a30))
		c := cols[(k*2+seed)%len(cols)]
		circle(dst, px, y-46, 18, rgb(0x5a9a3a))
		for j := 0; j < 4; j++ {
			circle(dst, px-10+float64(j)*7, y-56+float64(j%2)*8, 4, rgb(c))
		}
	}
}

// drawHerbPlant : les plantes de l'herboristerie (faux si ce n'en est pas une).
func drawHerbPlant(dst *ebiten.Image, it sim.Item, x, y, gr, t float64) bool {
	if it < sim.Menthe || it > sim.Arnica {
		return false
	}
	ripe := gr >= 1
	sway := 0.0
	if ripe {
		sway = math.Sin(t*2+x*0.01) * 2
	}
	ellipse(dst, x, y+4, 18*math.Max(0.4, gr), 6, rgba(0x000000, 0.18))
	h := 10 + 34*gr
	leaf := rgb(cropCol[it])
	switch it {
	case sim.Menthe, sim.Basilic:
		// des feuilles larges, par paires, le long de tiges
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*9 + sway
			line(dst, x+float64(k)*3, y, tx, y-h, 2, rgb(0x3a7a2a))
			for j := 1; j <= 3; j++ {
				ly := y - h*float64(j)/3.5
				ellipse(dst, tx-6, ly, 6*gr+2, 3.5*gr+1.5, leaf)
				ellipse(dst, tx+6, ly, 6*gr+2, 3.5*gr+1.5, leaf)
			}
		}
		if it == sim.Basilic && ripe {
			ellipse(dst, x+sway, y-h-4, 4, 7, rgb(0xf4f0e0))
		}
	case sim.Ciboulette:
		// des tiges fines, des pompons mauves
		for k := -3; k <= 3; k++ {
			line(dst, x+float64(k)*2, y, x+float64(k)*4+sway, y-h, 1.8, leaf)
		}
		if gr > 0.5 {
			for k := -1; k <= 1; k++ {
				circle(dst, x+float64(k)*12+sway, y-h-3, 5, rgb(0xc88ad8))
			}
		}
	case sim.Estragon, sim.Romarin:
		// des feuilles en aiguilles sur des tiges dressées
		for k := -2; k <= 2; k++ {
			tx := x + float64(k)*6 + sway
			line(dst, x+float64(k)*2, y, tx, y-h, 1.8, rgb(0x4a6a3a))
			for j := 1; j <= 5; j++ {
				ly := y - h*float64(j)/6
				line(dst, tx, ly, tx-6, ly-4, 1.6, leaf)
				line(dst, tx, ly, tx+6, ly-4, 1.6, leaf)
			}
		}
		if it == sim.Romarin && ripe {
			for k := -1; k <= 1; k++ {
				circle(dst, x+float64(k)*8+sway, y-h*0.7, 2.5, rgb(0x8aa8e8))
			}
		}
	case sim.Thym:
		// un petit coussin gris-vert, des fleurettes roses
		for k := 0; k < 6; k++ {
			circle(dst, x-12+float64(k)*5+sway, y-6-h*0.3-float64(k%2)*5, 5+3*gr, leaf)
		}
		if ripe {
			for k := 0; k < 5; k++ {
				circle(dst, x-10+float64(k)*5+sway, y-10-h*0.45-float64(k%2)*4, 2, rgb(0xe8a8d0))
			}
		}
	case sim.Laurier:
		// un petit arbuste aux feuilles sombres et luisantes
		line(dst, x, y, x, y-h*0.5, 3, rgb(0x6a4a2a))
		for k := 0; k < 7; k++ {
			a := float64(k) * 0.9
			ellipse(dst, x+math.Cos(a)*10*gr+sway, y-h*0.7+math.Sin(a)*8*gr, 7*gr+2, 3.5*gr+1, leaf)
		}
		circle(dst, x-3+sway, y-h*0.8, 2, rgba(0xffffff, 0.35))
	case sim.Verveine, sim.Citronnelle:
		// de longues feuilles fines (la citronnelle : des touffes)
		for k := -3; k <= 3; k++ {
			line(dst, x+float64(k)*1.5, y, x+float64(k)*7+sway, y-h*(1-math.Abs(float64(k))*0.1), 2.5, leaf)
		}
		if it == sim.Verveine && gr > 0.6 {
			for k := -1; k <= 1; k++ {
				circle(dst, x+float64(k)*14+sway, y-h-2, 2.5, rgb(0xf4f0f8))
			}
		}
	case sim.Passiflore:
		// une liane sur un tuteur, la fleur étoilée mauve
		line(dst, x, y, x, y-h-6, 2, rgb(0x8a6a4a))
		for j := 0; j < 4; j++ {
			ellipse(dst, x+float64(j%2*2-1)*7, y-h*float64(j+1)/5, 6, 4, rgb(0x4a9a3a))
		}
		if gr > 0.5 {
			r := 4 + 6*math.Min(1, (gr-0.5)*2)
			for k := 0; k < 8; k++ {
				a := float64(k) * math.Pi / 4
				ellipse(dst, x+sway+math.Cos(a)*r, y-h+math.Sin(a)*r, r*0.45, r*0.45, rgb(0xf4f0fa))
			}
			circle(dst, x+sway, y-h, r*0.6, leaf)
			circle(dst, x+sway, y-h, r*0.25, rgb(0xf5d23a))
		}
	case sim.Camomille, sim.Souci, sim.Arnica:
		// des tiges, des fleurs : pétales (blancs, oranges, jaunes) autour d'un cœur
		pet, mid := rgb(0xffffff), rgb(0xf5c518)
		if it == sim.Souci {
			pet, mid = rgb(0xf59a1e), rgb(0xd0701a)
		}
		if it == sim.Arnica {
			pet, mid = rgb(0xf5c518), rgb(0xd09a10)
		}
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*11 + sway
			line(dst, x+float64(k)*3, y, tx, y-h+float64(k*k)*6, 2, rgb(0x5a9a3a))
			if gr > 0.45 {
				r := 3 + 5*math.Min(1, (gr-0.45)*2)
				for j := 0; j < 8; j++ {
					a := float64(j) * math.Pi / 4
					ellipse(dst, tx+math.Cos(a)*r, y-h+float64(k*k)*6+math.Sin(a)*r, r*0.5, r*0.5, pet)
				}
				circle(dst, tx, y-h+float64(k*k)*6, r*0.5, mid)
			}
		}
		ellipse(dst, x, y-4, 12, 4, rgb(0x5aa83a))
	case sim.Lavande:
		// une boule gris-vert, des épis violets
		ellipse(dst, x, y-6, 16*gr+4, 8*gr+3, rgb(0x7a9a7a))
		for k := -3; k <= 3; k++ {
			tx := x + float64(k)*5 + sway
			line(dst, x+float64(k)*2, y-6, tx, y-h, 1.4, rgb(0x6a8a6a))
			if gr > 0.4 {
				for j := 0; j < 3; j++ {
					ellipse(dst, tx, y-h+float64(j)*4, 2.5, 3, leaf)
				}
			}
		}
	case sim.Eucalyptus:
		// un jeune arbre, feuilles rondes bleutées
		line(dst, x, y, x+sway, y-h*1.2, 3, rgb(0xb8a8a0))
		for k := 0; k < 8; k++ {
			a := float64(k) * 0.8
			circle(dst, x+math.Cos(a)*11*gr+sway, y-h*0.9+math.Sin(a)*10*gr, 4.5*gr+1.5, leaf)
		}
	case sim.Argan:
		// un arganier : tronc tordu, petite couronne épineuse, fruits jaunes puis bruns
		line(dst, x, y, x-4, y-h*0.6, 4, rgb(0x7a5a3a))
		line(dst, x-4, y-h*0.6, x+4, y-h*0.9, 3, rgb(0x7a5a3a))
		for k := 0; k < 5; k++ {
			a := float64(k) * 1.26
			circle(dst, x+math.Cos(a)*12*gr+sway, y-h+math.Sin(a)*6*gr, 7*gr+2, rgb([]uint32{0x5a7a3a, 0x4f6a32, 0x6a8a42}[k%3]))
		}
		if ripe {
			for k := 0; k < 4; k++ {
				ellipse(dst, x-10+float64(k)*7+sway, y-h+4-float64(k%2)*6, 3, 4, rgb(0xc8a040))
			}
		}
	}
	return true
}

// drawHerbMachine : les machines de l'herboristerie (séchoirs et mélangeurs à tisanes, alambics,
// ensacheuse, presse à argan, ateliers des soins).
func drawHerbMachine(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	ellipse(dst, cx, b.Y+b.H, b.W*0.55, 16, rgba(0x000000, 0.18))
	work := 0.0
	if s.Working {
		work = 1
	}
	in0 := s.Inputs[0]
	switch {
	case strings.HasPrefix(s.ID, "alambic"):
		// l'alambic de cuivre : la cuve sur son feu, le col de cygne, le serpentin dans le bac
		rect(dst, b.X+20, b.Y+b.H-30, 120, 26, rgb(0x6a6a6a))
		if s.Working {
			for k := 0; k < 3; k++ {
				f := math.Abs(math.Sin(t*6 + float64(k)))
				ellipse(dst, b.X+50+float64(k)*30, b.Y+b.H-30, 8, 6+6*f, rgb(0xf08a24))
			}
		}
		ellipse(dst, b.X+80, b.Y+b.H-70, 52, 46, rgb(0xc8783a))
		ellipse(dst, b.X+66, b.Y+b.H-84, 18, 14, rgba(0xffffff, 0.3))
		rect(dst, b.X+70, b.Y+40, 20, 40, rgb(0xb8682a))
		line(dst, b.X+80, b.Y+40, b.X+180, b.Y+70, 6, rgb(0xb8682a))
		roundRect(dst, b.X+160, b.Y+70, 70, 70, 8, rgb(0x8aa8c0))
		for k := 0; k < 4; k++ {
			ellipse(dst, b.X+195, b.Y+82+float64(k)*14, 26, 5, rgb(0xb8682a))
		}
		drawItem(dst, in0, b.X+40, b.Y+30, 16)
		if s.Working && math.Mod(t*2, 1) < 0.5 {
			circle(dst, b.X+195, b.Y+150, 3, rgb(0xf5e9a0))
		}
		drawItem(dst, s.Item, b.X+b.W-24, b.Y+b.H-24, 18)
	case s.ID == "presse_argan":
		// la presse : un bac de noix, une vis, la cuve d'huile dorée
		roundRect(dst, b.X, b.Y+30, b.W, b.H-30, 8, rgb(0xf0e0c4))
		polygon(dst, []V{{X: b.X - 12, Y: b.Y + 40}, {X: cx, Y: b.Y - 10}, {X: b.X + b.W + 12, Y: b.Y + 40}}, rgb(0xa8683a))
		px := b.X + 80
		roundRect(dst, px-50, b.Y+b.H-50, 100, 36, 6, rgb(0x8a5a33))
		for k := 0; k < 5; k++ {
			drawItem(dst, sim.Argan, px-36+float64(k)*18, b.Y+b.H-40, 8)
		}
		py := b.Y + 60 + math.Abs(math.Sin(t*1.6))*14*work
		rect(dst, px-4, b.Y+40, 8, py-b.Y-40, rgb(0x5a5a5a))
		roundRect(dst, px-44, py, 88, 12, 4, rgb(0x6e6e6e))
		ox := b.X + b.W - 70
		roundRect(dst, ox-30, b.Y+60, 60, 70, 10, rgb(0xb8c0c6))
		if s.Working {
			circle(dst, ox, b.Y+142+math.Mod(t*2, 1)*10, 2.5, rgb(0xe8b03a))
		}
		drawItem(dst, s.Item, ox, b.Y+b.H-24, 18)
	case strings.HasPrefix(s.ID, "tisane"):
		// le séchoir : un meuble à claies où sèchent les feuilles, un grand bol où l'on mélange
		roundRect(dst, b.X+10, b.Y+20, 130, b.H-20, 8, rgb(0xb88a5a))
		for k := 0; k < 4; k++ {
			y := b.Y + 34 + float64(k)*30
			rect(dst, b.X+18, y, 114, 20, rgb(0xe8d8b0))
			for j := 0; j < 5; j++ {
				drawItem(dst, s.Inputs[(j+k)%len(s.Inputs)], b.X+30+float64(j)*22, y+10, 6)
			}
		}
		ellipse(dst, b.X+195, b.Y+b.H-40, 50, 20, rgb(0xf4f0e8))
		ellipse(dst, b.X+195, b.Y+b.H-46, 42, 12, rgb(0xb8d86a))
		a := t * 3 * work
		line(dst, b.X+195, b.Y+b.H-50, b.X+195+math.Cos(a)*30, b.Y+b.H-100, 4, rgb(0x8a5a33))
		drawItem(dst, s.Item, b.X+b.W-30, b.Y+30, 20)
	default:
		// un atelier : une table, des pots, un mortier ; le produit fini sur l'étagère
		building(dst, b, 0xf4ece0, 0x6a9a5a)
		roundRect(dst, b.X+20, b.Y+b.H-60, b.W-40, 20, 6, rgb(0x8a5a33))
		for k, in := range s.Inputs {
			drawItem(dst, in, b.X+50+float64(k)*44, b.Y+b.H-76, 13)
		}
		mx := b.X + b.W - 70
		ellipse(dst, mx, b.Y+b.H-74, 22, 14, rgb(0xd0c8b8))
		a := t * 4 * work
		line(dst, mx, b.Y+b.H-80, mx+math.Cos(a)*12, b.Y+b.H-110, 5, rgb(0x9a8a7a))
		drawItem(dst, s.Item, b.X+b.W-40, b.Y+66, 20)
	}
}

// drawItemHerbo : les icônes de l'herboristerie (faux si ce n'en est pas une).
func drawItemHerbo(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	switch {
	case it >= sim.Menthe && it <= sim.Arnica:
		herbIcon(dst, it, x, y, r)
	case it >= sim.TisVerveine && it <= sim.TisCamoMiel:
		// une boîte de tisane en carton, son étiquette, une feuille
		c := map[sim.Item]uint32{sim.TisVerveine: 0x8ac24a, sim.TisVervCitron: 0xe8d84a, sim.TisNuitCalme: 0x5a5aa8, sim.TisCamoMiel: 0xf5c518}[it]
		roundRect(dst, x-r*0.7, y-r*0.6, r*1.4, r*1.3, r*0.12, rgb(c))
		roundRect(dst, x-r*0.55, y-r*0.35, r*1.1, r*0.7, r*0.08, rgb(0xfffbe6))
		ellipse(dst, x, y, r*0.3, r*0.16, rgb(0x5a9a3a))
		if it == sim.TisNuitCalme {
			circle(dst, x+r*0.4, y-r*0.5, r*0.18, rgb(0xf5e9a0))
		}
		if it == sim.TisCamoMiel {
			circle(dst, x+r*0.42, y+r*0.42, r*0.2, rgb(0xd09a10))
		}
	case it >= sim.HELavande && it <= sim.HERomarin && it != sim.SachetLavande:
		// un petit flacon de verre brun, compte-gouttes, étiquette à la plante
		roundRect(dst, x-r*0.4, y-r*0.3, r*0.8, r*1.1, r*0.15, rgb(0x7a4a22))
		rect(dst, x-r*0.16, y-r*0.6, r*0.32, r*0.32, rgb(0x2b2b2b))
		ellipse(dst, x, y-r*0.75, r*0.14, r*0.18, rgb(0x2b2b2b))
		roundRect(dst, x-r*0.32, y, r*0.64, r*0.5, r*0.05, rgb(0xfffbe6))
		raw := map[sim.Item]sim.Item{sim.HELavande: sim.Lavande, sim.HEEucalyptus: sim.Eucalyptus, sim.HERomarin: sim.Romarin}[it]
		circle(dst, x, y+r*0.25, r*0.16, rgb(cropCol[raw]))
		line(dst, x-r*0.28, y-r*0.2, x-r*0.28, y+r*0.6, r*0.06, rgba(0xffffff, 0.35))
	case it == sim.SachetLavande:
		// un petit sac de tissu noué d'un ruban, des fleurs qui dépassent
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.2}, {X: x + r*0.6, Y: y - r*0.2}, {X: x + r*0.7, Y: y + r*0.8}, {X: x - r*0.7, Y: y + r*0.8}}, rgb(0xd8c8f0))
		rect(dst, x-r*0.45, y-r*0.3, r*0.9, r*0.14, rgb(0x8a6ac8))
		for k := 0; k < 4; k++ {
			ellipse(dst, x-r*0.3+float64(k)*r*0.2, y-r*0.55, r*0.08, r*0.22, rgb(0x8a6ac8))
		}
	case it == sim.HuileArgan:
		roundRect(dst, x-r*0.34, y-r*0.35, r*0.68, r*1.25, r*0.16, rgba(0xf4f4ea, 0.9))
		roundRect(dst, x-r*0.3, y-r*0.15, r*0.6, r*1.02, r*0.13, rgb(0xe8a83a))
		rect(dst, x-r*0.1, y-r*0.82, r*0.2, r*0.5, rgba(0xf4f4ea, 0.9))
		rect(dst, x-r*0.13, y-r*0.95, r*0.26, r*0.16, rgb(0x8a5a33))
		roundRect(dst, x-r*0.3, y+r*0.12, r*0.6, r*0.42, r*0.05, rgb(0xfff8e6))
		ellipse(dst, x, y+r*0.33, r*0.12, r*0.16, rgb(0xa8783a))
	case it == sim.CremeSouci || it == sim.BaumeArnica || it == sim.CremeNuit:
		// un pot rond, son couvercle, une fleur sur l'étiquette
		c := map[sim.Item]uint32{sim.CremeSouci: 0xf59a1e, sim.BaumeArnica: 0xf5c518, sim.CremeNuit: 0x3a3a7a}[it]
		roundRect(dst, x-r*0.7, y-r*0.2, r*1.4, r*0.9, r*0.2, rgb(0xfaf6ee))
		roundRect(dst, x-r*0.75, y-r*0.5, r*1.5, r*0.36, r*0.12, rgb(c))
		circle(dst, x, y+r*0.25, r*0.2, rgb(c))
		if it == sim.CremeNuit {
			circle(dst, x+r*0.3, y-r*0.33, r*0.1, rgb(0xf5e9a0))
		}
	case it == sim.SavonArgan:
		roundRect(dst, x-r*0.8, y-r*0.4, r*1.6, r*0.9, r*0.3, rgb(0xf0d8a8))
		roundRect(dst, x-r*0.55, y-r*0.2, r*1.1, r*0.5, r*0.2, rgba(0xffffff, 0.35))
		ellipse(dst, x, y+r*0.05, r*0.14, r*0.18, rgb(0xa8783a))
	case it == sim.Coffret:
		// une boîte cadeau verte, un ruban doré
		roundRect(dst, x-r*0.8, y-r*0.35, r*1.6, r*1.05, r*0.1, rgb(0x4a8a5a))
		rect(dst, x-r*0.85, y-r*0.55, r*1.7, r*0.3, rgb(0x3a7a4a))
		rect(dst, x-r*0.1, y-r*0.55, r*0.2, r*1.25, rgb(0xf5c518))
		ellipse(dst, x-r*0.22, y-r*0.65, r*0.22, r*0.14, rgb(0xf5c518))
		ellipse(dst, x+r*0.22, y-r*0.65, r*0.22, r*0.14, rgb(0xf5c518))
	case it == sim.GlaceMenthe:
		// un cornet, deux boules vert menthe, une pépite de chocolat
		polygon(dst, []V{{X: x - r*0.45, Y: y - r*0.05}, {X: x + r*0.45, Y: y - r*0.05}, {X: x, Y: y + r}}, rgb(0xd9a05a))
		circle(dst, x, y-r*0.25, r*0.45, rgb(0x9ee0b8))
		circle(dst, x, y-r*0.7, r*0.36, rgb(0x9ee0b8))
		circle(dst, x-r*0.15, y-r*0.3, r*0.07, rgb(0x5a3220))
		circle(dst, x+r*0.12, y-r*0.72, r*0.07, rgb(0x5a3220))
	default:
		return false
	}
	return true
}

// herbIcon : un brin de l'herbe (ou sa fleur), pour les étals et les mains des ouvriers.
func herbIcon(dst *ebiten.Image, it sim.Item, x, y, r float64) {
	c := rgb(cropCol[it])
	switch it {
	case sim.Camomille, sim.Souci, sim.Arnica, sim.Passiflore:
		pet := rgb(cropCol[it])
		mid := rgb(0xf5c518)
		if it == sim.Camomille {
			pet = rgb(0xffffff)
		}
		if it == sim.Souci {
			mid = rgb(0xd0701a)
		}
		if it == sim.Arnica {
			mid = rgb(0xd09a10)
		}
		line(dst, x, y+r*0.2, x, y+r*0.9, r*0.08, rgb(0x5a9a3a))
		for j := 0; j < 8; j++ {
			a := float64(j) * math.Pi / 4
			ellipse(dst, x+math.Cos(a)*r*0.4, y+math.Sin(a)*r*0.4-r*0.1, r*0.2, r*0.2, pet)
		}
		circle(dst, x, y-r*0.1, r*0.22, mid)
	case sim.Lavande:
		for k := -1; k <= 1; k++ {
			line(dst, x+float64(k)*r*0.1, y+r*0.9, x+float64(k)*r*0.35, y-r*0.4, r*0.06, rgb(0x6a8a6a))
			for j := 0; j < 4; j++ {
				ellipse(dst, x+float64(k)*r*0.35, y-r*0.4+float64(j)*r*0.18, r*0.1, r*0.12, c)
			}
		}
		rect(dst, x-r*0.2, y+r*0.5, r*0.4, r*0.1, rgb(0xd8c8f0))
	case sim.Argan:
		for k := 0; k < 3; k++ {
			ellipse(dst, x-r*0.35+float64(k)*r*0.35, y+float64(k%2)*r*0.2, r*0.25, r*0.32, c)
			ellipse(dst, x-r*0.4+float64(k)*r*0.35, y-r*0.1+float64(k%2)*r*0.2, r*0.08, r*0.1, rgba(0xffffff, 0.35))
		}
	case sim.Citronnelle, sim.Ciboulette:
		for k := -2; k <= 2; k++ {
			line(dst, x+float64(k)*r*0.06, y+r*0.9, x+float64(k)*r*0.18, y-r*0.8, r*0.09, c)
		}
		rect(dst, x-r*0.25, y+r*0.35, r*0.5, r*0.12, rgb(0xc8683a))
	default:
		// un bouquet : une tige, des feuilles par paires, un lien
		line(dst, x, y+r*0.9, x, y-r*0.7, r*0.08, rgb(0x3a6a2a))
		for j := 0; j < 3; j++ {
			ly := y - r*0.5 + float64(j)*r*0.4
			ellipse(dst, x-r*0.28, ly, r*0.3, r*0.16, c)
			ellipse(dst, x+r*0.28, ly-r*0.1, r*0.3, r*0.16, c)
		}
		rect(dst, x-r*0.15, y+r*0.55, r*0.3, r*0.1, rgb(0xc8683a))
	}
}
