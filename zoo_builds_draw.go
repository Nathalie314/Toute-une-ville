package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Le zoo, étape 3 : les stands des coins et les douze bâtiments uniques.

// drawZooCorner : un stand d'un coin du grand tour (crêpes, pizzas, glaces, pâtisseries) ; il a
// toujours à manger. Fermé (commande du zoo ratée) : un panneau « Fermé ».
func drawZooCorner(dst *ebiten.Image, c *sim.ZooCorner, t float64) {
	b := c.St.Body
	cols := []uint32{0xe0735a, 0xd9443a, 0x5fb3d9, 0xd68fb8}
	col := cols[c.K]
	ellipse(dst, b.C().X+8, b.Y+b.H-4, b.W*0.58, 26, rgba(0x000000, 0.18))
	// la cabane
	roundRect(dst, b.X+14, b.Y+44, b.W-28, b.H-58, 10, rgb(0xf6ecd9))
	rect(dst, b.X+14, b.Y+b.H-40, b.W-28, 26, shade(col, 0.8))
	// le comptoir, côté allée (en bas pour les stands du haut, en haut pour ceux du bas)
	cy := b.Y + b.H - 70
	if !c.Top {
		cy = b.Y + 60
	}
	roundRect(dst, b.X+30, cy, b.W-60, 24, 6, rgb(0xb98a5a))
	rect(dst, b.X+30, cy+18, b.W-60, 6, rgb(0x8f6640))
	// le vendeur (miraculeusement toujours là)
	vx, vy := b.C().X+70, cy-24
	if !c.Top {
		vy = cy + 50
	}
	circle(dst, vx, vy+18, 22, rgb(0xf4f4f4))
	circle(dst, vx, vy-6, 15, rgb(0xf1c9a5))
	rect(dst, vx-14, vy-24, 28, 10, rgb(0xffffff))
	// les produits sur le comptoir
	its := []sim.Item{sim.CrepeNature}
	switch c.K {
	case 1:
		its = sim.Pizzas[:3]
	case 2:
		its = sim.IceSold[:3]
	case 3:
		its = sim.PatisserieSold[:3]
	}
	for i, it := range its {
		drawItem(dst, it, b.X+70+float64(i)*46, cy+6, 17)
	}
	// l'auvent rayé et le toit
	for k := 0.0; k < b.W; k += 40 {
		cc := rgb(col)
		if int(k/40)%2 == 1 {
			cc = rgb(0xffffff)
		}
		w := math.Min(40, b.W-k)
		rect(dst, b.X+k, b.Y, w, 46, cc)
		ellipse(dst, b.X+k+w/2, b.Y+46, w/2, 9, cc)
	}
	// l'enseigne : le produit, en grand
	big := its[0]
	if c.K > 0 {
		big = its[int(t/2)%len(its)]
	}
	circle(dst, b.C().X, b.Y-22, 34, rgb(0xfff6e0))
	ring(dst, b.C().X, b.Y-22, 34, 4, rgb(col))
	drawItem(dst, big, b.C().X, b.Y-22, 24)
	if c.Sold < 1.2 { // une vente : une petite pièce qui monte
		say(dst, "€", b.C().X+60, b.Y-50-c.Sold*30, 22, true, 0, rgb(0xf2c230))
	}
	if c.Closed > 0 {
		drawClosedSign(dst, b.C().X, b.Y+b.H/2, c.Closed)
	}
}

// drawClosedSign : un panneau « Fermé » (et le temps qui reste).
func drawClosedSign(dst *ebiten.Image, x, y, left float64) {
	roundRect(dst, x-80, y-30, 160, 60, 10, rgb(0x6e2a22))
	roundRect(dst, x-75, y-25, 150, 50, 8, rgb(0xd9534f))
	say(dst, "Fermé", x, y-6, 22, true, 0, rgb(0xffffff))
	m, s := int(left)/60, int(left)%60
	say(dst, itoa(m)+":"+pad2(s), x, y+15, 15, true, 0, rgb(0xffe0d8))
}

func pad2(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

// drawZooBuild : le bâtiment unique n° i (un chemin pavé le relie à l'allée).
func drawZooBuild(dst *ebiten.Image, i int, t float64) {
	r := sim.ZooBuildRect(i)
	side := sim.ZooBuildSide(i)
	right := side == 'L' // (l'allée à gauche : l'entrée de ce côté)
	door := sim.ZooBuildDoor(i)
	cx, cy := r.C().X, r.C().Y
	// le chemin pavé jusqu'à l'allée
	switch side {
	case 'L', 'R':
		dx := r.X + r.W
		if right {
			dx = r.X
		}
		rect(dst, math.Min(dx, door.X), door.Y-70, math.Abs(door.X-dx), 60, rgb(0xd9c9a8))
	case 'U':
		rect(dst, cx-30, door.Y, 60, r.Y+40-door.Y, rgb(0xd9c9a8))
	default:
		rect(dst, cx-30, r.Y+r.H-40, 60, door.Y-(r.Y+r.H-40), rgb(0xd9c9a8))
	}
	ellipse(dst, cx+14, r.Y+r.H-6, r.W*0.52, 34, rgba(0x000000, 0.16))
	id := sim.ZooBuilds[i].ID
	switch id {
	case "grotte": // un rocher, l'entrée sombre, des chauves-souris
		for k, e := range [][4]float64{{0, 30, 300, 170}, {-170, 60, 150, 120}, {170, 50, 150, 130}, {-60, -40, 180, 110}, {80, -30, 170, 110}} {
			ellipse(dst, cx+e[0], cy+e[1], e[2], e[3], rgb([]uint32{0x8a8178, 0x7a7168, 0x958b80, 0x9d958b, 0x857c72}[k]))
		}
		ex := cx + 180
		if right {
			ex = cx - 180
		}
		ellipse(dst, ex, cy+90, 70, 80, rgb(0x2a2420))
		rect(dst, ex-70, cy+90, 140, 80, rgb(0x2a2420))
		for k := 0; k < 6; k++ {
			a := t*1.3 + float64(k)*1.05
			bx, by := cx+math.Cos(a)*(150+float64(k%3)*40), cy-60+math.Sin(a*1.4)*70
			wing := 12 + 8*math.Sin(t*14+float64(k))
			line(dst, bx-22, by-wing, bx, by, 5, rgb(0x2b2236))
			line(dst, bx+22, by-wing, bx, by, 5, rgb(0x2b2236))
			circle(dst, bx, by, 6, rgb(0x2b2236))
		}
	case "insectarium": // un pavillon au toit de verre en alvéoles, une coccinelle
		building(dst, r, 0xb8d8a0, 0x4f8a3c)
		for row := 0; row < 3; row++ {
			for col := 0; col < 6; col++ {
				hx := r.X + 90 + float64(col)*85 + float64(row%2)*42
				hy := r.Y + 30 + float64(row)*48
				hexagon(dst, hx, hy, 26, rgba(0xbfe8f0, 0.85))
			}
		}
		ladybug(dst, cx, r.Y+r.H-110, 46, t)
	case "fossiles": // un musée à colonnes, un squelette de dinosaure sur le fronton
		roundRect(dst, r.X+10, r.Y+90, r.W-20, r.H-100, 6, rgb(0xeee3c8))
		polygon(dst, []V{{X: r.X - 10, Y: r.Y + 100}, {X: cx, Y: r.Y - 20}, {X: r.X + r.W + 10, Y: r.Y + 100}}, rgb(0xd8caa8))
		polygon(dst, []V{{X: r.X + 40, Y: r.Y + 88}, {X: cx, Y: r.Y + 10}, {X: r.X + r.W - 40, Y: r.Y + 88}}, rgb(0xe8dcbc))
		for k := 0; k < 7; k++ {
			x := r.X + 50 + float64(k)*((r.W-100)/6)
			rect(dst, x-14, r.Y+110, 28, r.H-150, rgb(0xfaf5e8))
			rect(dst, x-4, r.Y+110, 4, r.H-150, rgb(0xdcd2bb))
		}
		rect(dst, r.X+10, r.Y+r.H-40, r.W-20, 30, rgb(0xcfc2a2))
		dinoSkeleton(dst, cx, r.Y+60, 0.8)
	case "voliere": // un grand dôme de filet, des arbres, des oiseaux
		ellipse(dst, cx, cy+20, r.W/2, r.H/2+10, rgb(0x9cc97a))
		drawTree(dst, cx-120, cy+60, 0.9)
		drawTree(dst, cx+110, cy+40, 1)
		for k := 0; k < 7; k++ {
			a := t*0.9 + float64(k)*0.9
			bx, by := cx+math.Cos(a)*(120+float64(k%3)*50), cy+math.Sin(a*1.3)*80
			bird(dst, bx, by, []uint32{0xe74c3c, 0x3498db, 0xf1c40f, 0x2ecc71, 0xe67e22, 0x9b59b6, 0x1abc9c}[k], t+float64(k))
		}
		for k := -4; k <= 4; k++ { // le filet
			x := cx + float64(k)*r.W/9
			line(dst, x, r.Y+10, x, r.Y+r.H-20, 2, rgba(0xffffff, 0.55))
		}
		for k := 0; k < 6; k++ {
			y := r.Y + 20 + float64(k)*r.H/6
			line(dst, r.X+20, y, r.X+r.W-20, y, 2, rgba(0xffffff, 0.55))
		}
		ring(dst, cx, cy+20, r.W/2, 6, rgb(0x6d7f86))
	case "tortues": // une mare, du sable, des tortues
		roundRect(dst, r.X, r.Y+20, r.W, r.H-30, 40, rgb(0xe6d3a3))
		ellipse(dst, cx-40, cy+10, 190, 110, rgb(0x5aa6c8))
		ellipse(dst, cx-50, cy, 160, 85, rgb(0x6fbad8))
		for k := 0; k < 5; k++ {
			tx := r.X + 90 + float64(k)*110
			ty := cy + 120 - float64(k%2)*40
			if k == 1 || k == 2 {
				ty = cy - 10
			}
			turtle(dst, tx+math.Sin(t*0.3+float64(k))*12, ty, 1)
		}
		strokeRect(dst, r.X, r.Y+20, r.W, r.H-30, 6, rgb(0x9a7a4a))
	case "requins": // un bâtiment bleu, un tunnel de verre, des requins
		building(dst, r, 0x7fb3d5, 0x2c5f8a)
		roundRect(dst, r.X+40, r.Y+70, r.W-80, r.H-130, 60, rgb(0x2d79b5))
		roundRect(dst, r.X+60, r.Y+90, r.W-120, r.H-170, 50, rgb(0x4aa3df))
		for k := 0; k < 3; k++ {
			sx := r.X + 90 + math.Mod(t*60+float64(k)*170, r.W-180)
			shark(dst, sx, r.Y+130+float64(k)*50, 0.9)
		}
		for k := 0; k < 5; k++ { // les arceaux du tunnel
			x := r.X + 90 + float64(k)*(r.W-180)/4
			line(dst, x, r.Y+75, x, r.Y+r.H-65, 4, rgba(0xffffff, 0.4))
		}
	case "vivarium": // un pavillon de terre cuite, des terrariums, un serpent
		building(dst, r, 0xe0b48a, 0xa0522d)
		for k := 0; k < 4; k++ {
			x := r.X + 50 + float64(k)*135
			roundRect(dst, x, r.Y+80, 110, 90, 8, rgba(0xc8e8d0, 0.9))
			rect(dst, x, r.Y+150, 110, 20, rgb(0x8a6a3a))
		}
		snake(dst, cx, r.Y+r.H-100, t)
	case "papillons": // une serre de verre, des fleurs, des papillons
		roundRect(dst, r.X, r.Y+10, r.W, r.H-20, 30, rgba(0xd8f2f0, 0.95))
		for k := 0; k < 12; k++ {
			fx, fy := r.X+50+float64(k%6)*100, r.Y+90+float64(k/6)*150
			circle(dst, fx, fy, 22, rgb(0x5aa64a))
			circle(dst, fx, fy-6, 10, rgb([]uint32{0xf06292, 0xffb74d, 0xba68c8, 0xfff176}[k%4]))
		}
		for k := 0; k < 7; k++ { // l'armature
			x := r.X + float64(k)*r.W/6
			line(dst, x, r.Y+14, x, r.Y+r.H-14, 3, rgb(0xffffff))
		}
		line(dst, r.X, cy, r.X+r.W, cy, 3, rgb(0xffffff))
		strokeRect(dst, r.X, r.Y+10, r.W, r.H-20, 5, rgb(0xe0e8e8))
		for k := 0; k < 6; k++ {
			a := t*0.7 + float64(k)*1.1
			butterfly(dst, cx+math.Cos(a)*(150+float64(k%2)*80), cy+math.Sin(a*1.6)*90, []uint32{0xff7043, 0x42a5f5, 0xffca28, 0xab47bc, 0x66bb6a, 0xec407a}[k], t+float64(k))
		}
	case "pandas": // la bambouseraie, une pagode, un panda
		roundRect(dst, r.X, r.Y+20, r.W, r.H-30, 30, rgb(0x8fbf6a))
		for k := 0; k < 14; k++ {
			x := r.X + 30 + float64(k)*42
			if x > cx-90 && x < cx+90 {
				continue
			}
			h := 160 + float64(k%3)*40
			rect(dst, x, r.Y+r.H-30-h, 9, h, rgb(0x6aa84f))
			for y := r.Y + r.H - 30 - h; y < r.Y+r.H-30; y += 40 {
				rect(dst, x-1, y, 11, 4, rgb(0x4e8a38))
				ellipse(dst, x+14, y+6, 14, 5, rgb(0x7cc35b))
			}
		}
		pagoda(dst, cx, r.Y+30)
		panda(dst, cx, r.Y+r.H-80, t)
	case "nocturama": // un dôme bleu nuit, la lune, des étoiles, deux yeux de hibou
		roundRect(dst, r.X+10, r.Y+120, r.W-20, r.H-130, 10, rgb(0x2c3e6b))
		ellipse(dst, cx, r.Y+130, r.W/2-10, 130, rgb(0x1f2d55))
		for k := 0; k < 14; k++ {
			sx := r.X + 60 + float64((k*97)%500)
			sy := r.Y + 30 + float64((k*53)%140)
			if (k*37)%5 == 0 {
				continue
			}
			tw := 2 + 1.5*math.Sin(t*3+float64(k))
			circle(dst, sx, sy, tw+1, rgb(0xfff8c0))
		}
		circle(dst, cx+170, r.Y+60, 34, rgb(0xfff2a8))
		circle(dst, cx+186, r.Y+50, 30, rgb(0x1f2d55))
		blink := math.Mod(t, 4) < 0.15
		for _, ox := range []float64{-26, 26} {
			circle(dst, cx+ox, r.Y+r.H-110, 20, rgb(0xf6c945))
			if !blink {
				circle(dst, cx+ox, r.Y+r.H-110, 9, rgb(0x111111))
			} else {
				rect(dst, cx+ox-20, r.Y+r.H-112, 40, 4, rgb(0x111111))
			}
		}
	case "ferme": // une grange rouge, du foin, des chèvres
		building(dst, sim.Rect{X: r.X + 20, Y: r.Y + 20, W: 330, H: 260}, 0xc0392b, 0x7b2a20)
		rect(dst, r.X+140, r.Y+180, 90, 100, rgb(0xf5e6c8))
		line(dst, r.X+140, r.Y+180, r.X+230, r.Y+280, 6, rgb(0xc0392b))
		line(dst, r.X+230, r.Y+180, r.X+140, r.Y+280, 6, rgb(0xc0392b))
		roundRect(dst, r.X+380, r.Y+80, r.W-400, r.H-100, 20, rgb(0x9cc97a))
		strokeRect(dst, r.X+380, r.Y+80, r.W-400, r.H-100, 5, rgb(0xb08a5a))
		for k := 0; k < 3; k++ {
			goat(dst, r.X+430+float64(k)*60+math.Sin(t*0.5+float64(k)*2)*15, r.Y+150+float64(k%2)*90)
		}
		ellipse(dst, r.X+60, r.Y+r.H-30, 40, 22, rgb(0xe8c860))
	case "otaries": // un bassin, des rochers, des otaries (l'une jongle avec un ballon)
		roundRect(dst, r.X, r.Y+20, r.W, r.H-30, 50, rgb(0xd9d0c0))
		roundRect(dst, r.X+30, r.Y+50, r.W-60, r.H-90, 40, rgb(0x3d9ad1))
		roundRect(dst, r.X+45, r.Y+65, r.W-90, r.H-120, 34, rgb(0x5bb2e3))
		ellipse(dst, cx-130, cy, 70, 46, rgb(0x8a8178))
		ellipse(dst, cx+150, cy+40, 80, 50, rgb(0x958b80))
		sealion(dst, cx-130, cy-20, false, t)
		sealion(dst, cx+150, cy+20, true, t)
		sealion(dst, cx+20+math.Sin(t*0.6)*60, cy+90, false, t+1)
	}
	signY := r.Y + r.H + 26
	sign(dst, cx, signY, sim.ZooBuilds[i].Name)
}

// ---------------------------------------------------------------- petits dessins

func hexagon(dst *ebiten.Image, x, y, r float64, c interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) {
	var pts []V
	for k := 0; k < 6; k++ {
		a := math.Pi/6 + float64(k)*math.Pi/3
		pts = append(pts, V{X: x + r*math.Cos(a), Y: y + r*math.Sin(a)})
	}
	polygon(dst, pts, c)
}

func ladybug(dst *ebiten.Image, x, y, r, t float64) {
	circle(dst, x, y-r*0.9, r*0.45, rgb(0x222222))
	circle(dst, x, y, r, rgb(0xd62828))
	line(dst, x, y-r, x, y+r, 4, rgb(0x222222))
	for _, d := range [][2]float64{{-0.45, -0.3}, {0.45, -0.3}, {-0.5, 0.35}, {0.5, 0.35}, {0, 0.7}} {
		circle(dst, x+d[0]*r, y+d[1]*r, r*0.16, rgb(0x222222))
	}
}

func dinoSkeleton(dst *ebiten.Image, x, y, s float64) {
	c := rgb(0x8a7a5a)
	line(dst, x-110*s, y+10*s, x+60*s, y-10*s, 6*s, c) // la colonne
	line(dst, x+60*s, y-10*s, x+110*s, y-40*s, 6*s, c) // le cou
	circle(dst, x+118*s, y-44*s, 12*s, c)              // la tête
	for k := 0; k < 6; k++ {                           // les côtes
		rx := x - 40*s + float64(k)*16*s
		line(dst, rx, y, rx-4*s, y+24*s, 3*s, c)
	}
	line(dst, x-30*s, y+10*s, x-36*s, y+40*s, 5*s, c)
	line(dst, x+40*s, y-5*s, x+44*s, y+40*s, 5*s, c)
}

func bird(dst *ebiten.Image, x, y float64, col uint32, t float64) {
	w := 10 + 7*math.Sin(t*12)
	line(dst, x-16, y-w, x, y, 4, rgb(col))
	line(dst, x+16, y-w, x, y, 4, rgb(col))
	circle(dst, x, y, 6, rgb(col))
}

func turtle(dst *ebiten.Image, x, y, s float64) {
	circle(dst, x+30*s, y, 10*s, rgb(0x7a9a4a))
	for _, d := range [][2]float64{{-18, -16}, {18, -16}, {-18, 16}, {18, 16}} {
		circle(dst, x+d[0]*s, y+d[1]*s, 7*s, rgb(0x7a9a4a))
	}
	ellipse(dst, x, y, 28*s, 22*s, rgb(0x5a6e32))
	hexagon(dst, x, y, 10*s, rgb(0x7f9446))
	for k := 0; k < 6; k++ {
		a := float64(k) * math.Pi / 3
		hexagon(dst, x+math.Cos(a)*16*s, y+math.Sin(a)*13*s, 5*s, rgb(0x6f8540))
	}
}

func shark(dst *ebiten.Image, x, y, s float64) {
	ellipse(dst, x, y, 50*s, 13*s, rgb(0x6e7f8e))
	polygon(dst, []V{{X: x - 5*s, Y: y - 10*s}, {X: x + 10*s, Y: y - 30*s}, {X: x + 18*s, Y: y - 10*s}}, rgb(0x5d6d7b))
	polygon(dst, []V{{X: x - 45*s, Y: y}, {X: x - 70*s, Y: y - 18*s}, {X: x - 66*s, Y: y + 16*s}}, rgb(0x5d6d7b))
	ellipse(dst, x+6*s, y+5*s, 34*s, 5*s, rgb(0xdfe6ea))
	circle(dst, x+34*s, y-3*s, 2.5*s, rgb(0x111111))
}

func snake(dst *ebiten.Image, x, y, t float64) {
	prev := V{X: x - 130, Y: y}
	for k := 1; k <= 26; k++ {
		px := x - 130 + float64(k)*10
		py := y + math.Sin(float64(k)*0.5+t*2)*18
		line(dst, prev.X, prev.Y, px, py, 14-float64(k)*0.25, rgb(0x5a9a3a))
		prev = V{X: px, Y: py}
	}
	circle(dst, prev.X+6, prev.Y, 10, rgb(0x4a8a2a))
	line(dst, prev.X+14, prev.Y, prev.X+26, prev.Y+math.Sin(t*10)*4, 2, rgb(0xd62828))
}

func butterfly(dst *ebiten.Image, x, y float64, col uint32, t float64) {
	w := 0.4 + 0.6*math.Abs(math.Sin(t*9))
	ellipse(dst, x-10*w, y-5, 10*w, 9, rgb(col))
	ellipse(dst, x+10*w, y-5, 10*w, 9, rgb(col))
	ellipse(dst, x-8*w, y+6, 7*w, 6, shade(col, 0.85))
	ellipse(dst, x+8*w, y+6, 7*w, 6, shade(col, 0.85))
	line(dst, x, y-8, x, y+9, 3, rgb(0x333333))
}

func pagoda(dst *ebiten.Image, x, y float64) {
	rect(dst, x-60, y+60, 120, 90, rgb(0xc0392b))
	polygon(dst, []V{{X: x - 100, Y: y + 70}, {X: x - 60, Y: y + 30}, {X: x + 60, Y: y + 30}, {X: x + 100, Y: y + 70}}, rgb(0x2d4a3a))
	polygon(dst, []V{{X: x - 75, Y: y + 32}, {X: x - 40, Y: y}, {X: x + 40, Y: y}, {X: x + 75, Y: y + 32}}, rgb(0x2d4a3a))
	rect(dst, x-22, y+100, 44, 50, rgb(0x5a2a1a))
}

func panda(dst *ebiten.Image, x, y, t float64) {
	ellipse(dst, x, y+12, 36, 30, rgb(0xf4f4f4))
	ellipse(dst, x, y+14, 38, 12, rgb(0x222222))
	circle(dst, x, y-22, 24, rgb(0xf8f8f8))
	circle(dst, x-18, y-40, 9, rgb(0x222222))
	circle(dst, x+18, y-40, 9, rgb(0x222222))
	ellipse(dst, x-9, y-24, 7, 9, rgb(0x222222))
	ellipse(dst, x+9, y-24, 7, 9, rgb(0x222222))
	circle(dst, x, y-14, 4, rgb(0x222222))
	a := math.Sin(t * 2)
	line(dst, x+26, y+4, x+52, y-24+a*4, 5, rgb(0x6aa84f)) // la tige de bambou qu'il mange
}

func goat(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x, y, 24, 15, rgb(0xf2efe6))
	circle(dst, x+22, y-10, 10, rgb(0xf2efe6))
	line(dst, x+22, y-18, x+16, y-30, 3, rgb(0x8a7a6a))
	line(dst, x+26, y-18, x+30, y-30, 3, rgb(0x8a7a6a))
	for _, lx := range []float64{-14, -6, 8, 16} {
		line(dst, x+lx, y+8, x+lx, y+22, 4, rgb(0xd8d2c4))
	}
}

func sealion(dst *ebiten.Image, x, y float64, ball bool, t float64) {
	ellipse(dst, x, y+14, 26, 34, rgb(0x6b4f3a))
	circle(dst, x, y-24, 15, rgb(0x7a5c45))
	ellipse(dst, x, y-14, 7, 5, rgb(0x5a4030))
	circle(dst, x-6, y-28, 2.5, rgb(0x111111))
	circle(dst, x+6, y-28, 2.5, rgb(0x111111))
	ellipse(dst, x-24, y+20, 14, 6, rgb(0x5e4433))
	ellipse(dst, x+24, y+20, 14, 6, rgb(0x5e4433))
	if ball {
		by := y - 58 - math.Abs(math.Sin(t*3))*30
		circle(dst, x, by, 13, rgb(0xe74c3c))
		rect(dst, x-13, by-3, 26, 6, rgb(0xffffff))
	}
}
