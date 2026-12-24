package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Les plantes de l'herboristerie, redessinées d'après les images de la conceptrice (31/12) : laurier, thym,
// estragon, ciboulette, menthe, basilic, verveine, citronnelle, passiflore (pétales allongés), camomille
// (pétales fins et pointus, feuilles en plumes) et eucalyptus (feuilles rondes, comme des pièces).

// herbLeafPts : le contour d'une feuille, de sa base (x, y) vers sa pointe, dans la direction a.
// k < 1 : la feuille est la plus large près de sa base (laurier, basilic) ; round > 0 : bout arrondi.
func herbLeafPts(x, y, a, L, W, k, round float64) []V {
	const n = 9
	ca, sa := math.Cos(a), math.Sin(a)
	pts := make([]V, 0, 2*n+2)
	at := func(t, side float64) V {
		w := W * math.Pow(math.Sin(math.Pi*math.Min(1, math.Pow(t, k)*(1-round*0.35)+round*0.35*t)), 0.85)
		if round > 0 && t >= 1 {
			w = W * round * 0.5
		}
		px, py := L*t, side*w
		return V{x + px*ca - py*sa, y + px*sa + py*ca}
	}
	for i := 0; i <= n; i++ {
		pts = append(pts, at(float64(i)/n, 1))
	}
	if round > 0 {
		tip := V{x + L*(1+round*0.08)*ca, y + L*(1+round*0.08)*sa}
		pts = append(pts, tip)
	}
	for i := n; i >= 1; i-- {
		pts = append(pts, at(float64(i)/n, -1))
	}
	return pts
}

// herbLeaf : une feuille pleine, son contour sombre (out > 0) et sa nervure.
func herbLeaf(dst *ebiten.Image, x, y, a, L, W, k, round float64, col uint32, out float64) {
	if out > 0 {
		ox, oy := math.Cos(a)*out, math.Sin(a)*out
		polygon(dst, herbLeafPts(x-ox, y-oy, a, L+2*out, W+out, k, round), shade(col, 0.55))
	}
	polygon(dst, herbLeafPts(x, y, a, L, W, k, round), rgb(col))
	if L > 6 {
		line(dst, x, y, x+math.Cos(a)*L*0.85, y+math.Sin(a)*L*0.85, math.Max(0.6, W*0.12), shade(col, 0.7))
	}
}

// herbVeins : les nervures secondaires d'une grande feuille (basilic, menthe).
func herbVeins(dst *ebiten.Image, x, y, a, L, W float64, col color.Color) {
	ca, sa := math.Cos(a), math.Sin(a)
	for j := 1; j <= 4; j++ {
		t := float64(j) / 5.5
		bx, by := x+ca*L*t, y+sa*L*t
		for _, s := range []float64{-1, 1} {
			dx, dy := L*0.18, s*W*0.7
			line(dst, bx, by, bx+dx*ca-dy*sa, by+dx*sa+dy*ca, math.Max(0.5, W*0.07), col)
		}
	}
}

// herbBlade : une feuille longue et fine qui retombe en arc (citronnelle, ciboulette).
func herbBlade(dst *ebiten.Image, x, y, a, L, w, bend float64, col color.Color) {
	px, py := x, y
	for i := 1; i <= 5; i++ {
		t := float64(i) / 5
		aa := a + bend*t*t
		nx, ny := px+math.Cos(aa)*L/5, py+math.Sin(aa)*L/5
		line(dst, px, py, nx, ny, w*(1.1-t*0.7), col)
		px, py = nx, ny
	}
}

// herbFlower : une fleur vue de face, n pétales en feuille (fins et pointus, ou allongés au bout rond).
func herbFlower(dst *ebiten.Image, x, y, r float64, n int, pet, mid uint32, petW, round float64) {
	// (sans nervure ; un liseré à peine plus sombre, pour que le blanc se voie sur un fond clair)
	for j := 0; j < n; j++ {
		a := float64(j)*2*math.Pi/float64(n) + 0.2
		bx, by := x+math.Cos(a)*r*0.25, y+math.Sin(a)*r*0.25
		polygon(dst, herbLeafPts(bx-math.Cos(a)*0.6, by-math.Sin(a)*0.6, a, r*0.85+1.2, r*petW+0.6, 0.9, round), shade(mid, 1))
		polygon(dst, herbLeafPts(bx, by, a, r*0.85, r*petW, 0.9, round), rgb(pet))
	}
}

// herbIconNew : l'icône d'une des onze plantes redessinées (faux pour les autres).
func herbIconNew(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	switch it {
	case sim.Laurier:
		// un rameau en diagonale, des feuilles ovales et pointues, alternées
		x0, y0, x1, y1 := x-r*0.75, y+r*0.8, x+r*0.7, y-r*0.65
		line(dst, x0, y0, x1, y1, r*0.06, rgb(0xb89a4a))
		a := math.Atan2(y1-y0, x1-x0)
		for j := 0; j < 5; j++ {
			t := 0.2 + float64(j)*0.18
			bx, by := x0+(x1-x0)*t, y0+(y1-y0)*t
			s := float64(j%2*2 - 1)
			col := []uint32{0x4f8a2a, 0x6aa83a, 0x3f7a2a}[j%3]
			herbLeaf(dst, bx, by, a+s*0.85, r*0.62, r*0.17, 0.85, 0, col, r*0.03)
		}
		herbLeaf(dst, x1, y1, a, r*0.45, r*0.13, 0.85, 0, 0x6aa83a, r*0.03)
	case sim.Thym:
		// un petit bouquet de brins fins, des feuilles minuscules, noué d'un lien
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*r*0.3
			line(dst, x+float64(k)*r*0.04, y+r*0.9, tx, y-r*0.85, r*0.04, rgb(0x7a5a3a))
			for j := 0; j < 7; j++ {
				ly := y - r*0.8 + float64(j)*r*0.2
				lx := x + float64(k)*r*0.04 + (tx-x-float64(k)*r*0.04)*(y+r*0.9-ly)/(r*1.75)
				for _, s := range []float64{-1, 1} {
					herbLeaf(dst, lx, ly, -math.Pi/2+s*1.0, r*0.16, r*0.05, 1, 0, 0x6a9a5a, 0)
				}
			}
		}
		line(dst, x-r*0.35, y+r*0.45, x+r*0.35, y+r*0.5, r*0.07, rgb(0xd8c0a0))
		line(dst, x+r*0.1, y+r*0.5, x+r*0.45, y+r*0.65, r*0.04, rgb(0xd8c0a0))
	case sim.Estragon:
		// une tige claire, de longues feuilles étroites
		x0, y0, x1, y1 := x-r*0.35, y+r*0.95, x+r*0.1, y-r*0.9
		line(dst, x0, y0, x1, y1, r*0.06, rgb(0xb8cc68))
		a := math.Atan2(y1-y0, x1-x0)
		for j := 0; j < 6; j++ {
			t := 0.15 + float64(j)*0.15
			bx, by := x0+(x1-x0)*t, y0+(y1-y0)*t
			s := float64(j%2*2 - 1)
			col := []uint32{0x5a8a2a, 0x7aa83a, 0x4a7a1e}[j%3]
			herbLeaf(dst, bx, by, a+s*0.5, r*0.75, r*0.08, 1, 0, col, 0)
		}
		herbLeaf(dst, x1, y1, a, r*0.5, r*0.07, 1, 0, 0x8ab84a, 0)
	case sim.Ciboulette:
		// une botte de longues tiges fines, le pied plus pâle
		for k := 0; k < 9; k++ {
			a := -math.Pi/2 + 0.35 + float64(k-4)*0.1
			herbBlade(dst, x-r*0.45, y+r*0.85, a, r*1.75, r*0.08, 0.15*float64(k%3-1), rgb([]uint32{0x3a8a2a, 0x4a9a32, 0x2f7a22}[k%3]))
		}
		for k := 0; k < 3; k++ {
			line(dst, x-r*0.7+float64(k)*r*0.07, y+r*0.95, x-r*0.4+float64(k)*r*0.07, y+r*0.6, r*0.1, rgb(0xc8e0a8))
		}
	case sim.Menthe:
		// quatre feuilles dentelées en croix, un petit cœur de feuilles
		for _, l := range []struct{ a, L, W float64 }{{-math.Pi / 2, 0.85, 0.32}, {math.Pi + 0.25, 0.85, 0.3}, {-0.25, 0.85, 0.3}, {math.Pi/2 - 0.5, 0.65, 0.26}} {
			herbLeaf(dst, x, y, l.a, r*l.L, r*l.W, 0.8, 0, 0x3fae5a, r*0.05)
			herbVeins(dst, x, y, l.a, r*l.L, r*l.W, shade(0x3fae5a, 0.7))
			// les dents : de petits crans sombres sur le bord
			ca, sa := math.Cos(l.a), math.Sin(l.a)
			for j := 1; j <= 4; j++ {
				t := float64(j) / 5
				w := r * l.W * math.Pow(math.Sin(math.Pi*math.Pow(t, 0.8)), 0.85)
				for _, s := range []float64{-1, 1} {
					px, py := r*l.L*t, s*w
					circle(dst, x+px*ca-py*sa, y+px*sa+py*ca, r*0.035, shade(0x3fae5a, 0.55))
				}
			}
		}
		for k := 0; k < 3; k++ {
			herbLeaf(dst, x, y-r*0.05, -math.Pi/2+float64(k-1)*1.2, r*0.32, r*0.13, 0.8, 0, 0x5ac872, r*0.03)
		}
	case sim.Basilic:
		// une grande feuille bombée, sa queue, ses nervures
		a := -math.Pi/2 + 0.6
		bx, by := x-r*0.45, y+r*0.65
		line(dst, bx-r*0.18, by+r*0.3, bx, by, r*0.09, rgb(0x5a9a2a))
		herbLeaf(dst, bx, by, a, r*1.45, r*0.55, 0.7, 0, 0x5aa832, r*0.05)
		herbVeins(dst, bx, by, a, r*1.45, r*0.55, shade(0x5aa832, 0.6))
		ellipse(dst, bx+math.Cos(a)*r*0.8+r*0.1, by+math.Sin(a)*r*0.8, r*0.15, r*0.07, rgba(0xffffff, 0.25))
	case sim.Verveine:
		// une tige, de longues feuilles pointues par paires, une touffe de jeunes feuilles au sommet
		line(dst, x, y+r*0.95, x+r*0.05, y-r*0.3, r*0.07, rgb(0x8ac85a))
		for j, l := range []struct{ y, a float64 }{{0.55, 0.55}, {0.05, 0.3}} {
			for _, s := range []float64{-1, 1} {
				a := -math.Pi/2 + s*(math.Pi/2-l.a)
				herbLeaf(dst, x, y+r*l.y, a+s*0.25, r*0.85, r*0.2, 0.9, 0, []uint32{0x5aae3a, 0x6abe4a}[j], 0)
			}
		}
		for k := -2; k <= 2; k++ {
			herbLeaf(dst, x+r*0.05, y-r*0.25, -math.Pi/2+float64(k)*0.4, r*0.6, r*0.07, 1, 0, 0x9ad86a, 0)
		}
	case sim.Citronnelle:
		// une touffe de longues feuilles qui retombent, sur un pied blanc renflé
		for k := -4; k <= 4; k++ {
			a := -math.Pi/2 + float64(k)*0.12
			col := []uint32{0x8ac84a, 0xa8d85a, 0x6aae3a}[(k+4)%3]
			herbBlade(dst, x, y+r*0.45, a, r*1.3, r*0.07, float64(k)*0.35+0.2*float64(k%2), rgb(col))
		}
		ellipse(dst, x, y+r*0.65, r*0.13, r*0.3, rgb(0xf0f0d8))
		line(dst, x, y+r*0.4, x, y+r*0.9, r*0.03, rgb(0xd8d8b8))
	case sim.Passiflore:
		// des feuilles derrière, dix pétales mauves allongés, la couronne de filaments violets
		for _, a := range []float64{-2.6, -1.9, 2.4} {
			herbLeaf(dst, x, y, a, r*0.95, r*0.28, 0.9, 0, 0x6aa84a, 0)
		}
		herbFlower(dst, x, y, r*0.85, 10, 0xc8a0d8, 0xa880c0, 0.2, 1)
		for j := 0; j < 24; j++ {
			a := float64(j) * math.Pi / 12
			line(dst, x, y, x+math.Cos(a)*r*0.42, y+math.Sin(a)*r*0.42, r*0.035, rgb([]uint32{0x5a3aa8, 0x8a6ad8}[j%2]))
		}
		circle(dst, x, y, r*0.16, rgb(0x2a2a6a))
		circle(dst, x, y, r*0.09, rgb(0x9ac85a))
		for k := -1; k <= 1; k++ {
			line(dst, x, y, x+float64(k)*r*0.18, y-r*0.3, r*0.04, rgb(0x9ac85a))
			circle(dst, x+float64(k)*r*0.18, y-r*0.32, r*0.06, rgb(0xa8b85a))
		}
	case sim.Camomille:
		// des pétales blancs fins et pointus, un gros cœur jaune orangé bombé
		line(dst, x+r*0.1, y+r*0.3, x+r*0.25, y+r*0.95, r*0.06, rgb(0x5a9a3a))
		herbFlower(dst, x, y-r*0.05, r*0.95, 16, 0xffffff, 0xc8ccc0, 0.15, 0)
		circle(dst, x, y-r*0.05, r*0.34, rgb(0xd8a020))
		circle(dst, x-r*0.05, y-r*0.1, r*0.26, rgb(0xf0b830))
		circle(dst, x-r*0.1, y-r*0.15, r*0.1, rgba(0xfff0a0, 0.6))
	case sim.Eucalyptus:
		// un rameau à la tige claire, des feuilles rondes comme des pièces, une sur deux plus pâle
		x0, y0, x1, y1 := x-r*0.15, y+r*0.95, x+r*0.15, y-r*0.9
		line(dst, x0, y0, x1, y1, r*0.06, rgb(0xc8b888))
		for j := 0; j < 7; j++ {
			t := 0.12 + float64(j)*0.13
			bx, by := x0+(x1-x0)*t, y0+(y1-y0)*t
			s := float64(j%2*2 - 1)
			rr := r * (0.32 - float64(j)*0.025)
			cx, cy := bx+s*rr*1.05, by-rr*0.2
			line(dst, bx, by, cx, cy, r*0.03, rgb(0xc8b888))
			col := []uint32{0x5a9a82, 0xa8d0c0, 0x4a8a72}[j%3]
			circle(dst, cx, cy, rr+r*0.02, shade(col, 0.75))
			circle(dst, cx, cy, rr, rgb(col))
			line(dst, bx, by, cx+s*rr*0.6, cy-rr*0.2, r*0.025, rgba(0xffffff, 0.45))
		}
	default:
		return false
	}
	return true
}

// herbPlantNew : la plante dans son champ (faux pour celles qui gardent leur dessin).
func herbPlantNew(dst *ebiten.Image, it sim.Item, x, y, gr, sway, h float64) bool {
	ripe := gr >= 1
	g := math.Max(0.35, gr)
	switch it {
	case sim.Laurier:
		// un arbuste : quelques rameaux, des feuilles sombres, ovales et pointues
		line(dst, x, y, x, y-h*0.35, 3, rgb(0x7a5a3a))
		for k := -2; k <= 2; k++ {
			a := -math.Pi/2 + float64(k)*0.35
			x1, y1 := x+math.Cos(a)*h*0.9+sway, y-h*0.3+math.Sin(a)*h*0.7
			line(dst, x, y-h*0.3, x1, y1, 1.6, rgb(0x8a6a3a))
			for j := 1; j <= 3; j++ {
				t := float64(j) / 3.3
				bx, by := x+(x1-x)*t, y-h*0.3+(y1-y+h*0.3)*t
				s := float64(j%2*2 - 1)
				herbLeaf(dst, bx, by, a+s*0.9, 9*g, 2.6*g, 0.85, 0, []uint32{0x3a6a2a, 0x4f8a2a}[(j+k+2)%2], 0)
			}
			herbLeaf(dst, x1, y1, a, 8*g, 2.4*g, 0.85, 0, 0x5a9a32, 0)
		}
	case sim.Thym:
		// un petit coussin de brins fins aux feuilles minuscules, des fleurettes roses
		for k := -4; k <= 4; k++ {
			a := -math.Pi/2 + float64(k)*0.22
			x1, y1 := x+math.Cos(a)*h*0.8+sway, y+math.Sin(a)*h*0.7
			line(dst, x+float64(k), y, x1, y1, 1, rgb(0x7a6a4a))
			for j := 1; j <= 4; j++ {
				t := float64(j) / 4.3
				bx, by := x+(x1-x)*t, y+(y1-y)*t
				ellipse(dst, bx-1.5, by, 1.8*g+0.4, 1*g+0.3, rgb(0x6a9a5a))
				ellipse(dst, bx+1.5, by, 1.8*g+0.4, 1*g+0.3, rgb(0x7aa86a))
			}
			if ripe && k%2 == 0 {
				circle(dst, x1, y1-1, 1.8, rgb(0xe8a8d0))
			}
		}
	case sim.Estragon:
		// des tiges claires dressées, de longues feuilles étroites
		for k := -2; k <= 2; k++ {
			tx := x + float64(k)*6 + sway
			line(dst, x+float64(k)*2, y, tx, y-h, 1.5, rgb(0xb8cc68))
			a := math.Atan2(-h, tx-x-float64(k)*2)
			for j := 1; j <= 4; j++ {
				t := float64(j) / 4.5
				bx, by := x+float64(k)*2+(tx-x-float64(k)*2)*t, y-h*t
				s := float64((j+k)%2*2 - 1)
				herbLeaf(dst, bx, by, a+s*0.55, 11*g, 1.4*g, 1, 0, []uint32{0x5a8a2a, 0x7aa83a}[(j+k+2)%2], 0)
			}
		}
	case sim.Menthe:
		// des tiges, des feuilles dentelées vert tendre par paires
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*10 + sway
			line(dst, x+float64(k)*3, y, tx, y-h, 1.8, rgb(0x3a8a3a))
			for j := 1; j <= 3; j++ {
				ly := y - h*float64(j)/3.4
				lx := x + float64(k)*3 + (tx-x-float64(k)*3)*float64(j)/3.4
				for _, s := range []float64{-1, 1} {
					herbLeaf(dst, lx, ly, -math.Pi/2+s*1.25, 8*g, 3.4*g, 0.8, 0, 0x3fae5a, 0.7)
				}
			}
			herbLeaf(dst, tx, y-h, -math.Pi/2, 6*g, 2.6*g, 0.8, 0, 0x5ac872, 0.6)
		}
	case sim.Basilic:
		// de grandes feuilles bombées, d'un vert vif, et l'épi de fleurs blanches
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*10 + sway
			line(dst, x+float64(k)*3, y, tx, y-h, 2, rgb(0x5a9a2a))
			for j := 1; j <= 3; j++ {
				ly := y - h*float64(j)/3.6
				lx := x + float64(k)*3 + (tx-x-float64(k)*3)*float64(j)/3.6
				for _, s := range []float64{-1, 1} {
					herbLeaf(dst, lx, ly, -math.Pi/2+s*1.15, 10*g, 4.6*g, 0.7, 0, 0x4f9e32, 0.7)
				}
			}
		}
		if ripe {
			ellipse(dst, x+sway, y-h-4, 3, 6, rgb(0xf4f0e0))
		}
	case sim.Verveine:
		// des tiges, de longues feuilles pointues par paires, une touffe de jeunes feuilles au sommet
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*11 + sway
			line(dst, x+float64(k)*3, y, tx, y-h, 1.8, rgb(0x8ac85a))
			for j := 1; j <= 2; j++ {
				ly := y - h*float64(j)/2.8
				lx := x + float64(k)*3 + (tx-x-float64(k)*3)*float64(j)/2.8
				for _, s := range []float64{-1, 1} {
					herbLeaf(dst, lx, ly, -math.Pi/2+s*1.0, 12*g, 3*g, 0.9, 0, 0x5aae3a, 0)
				}
			}
			for m := -1; m <= 1; m++ {
				herbLeaf(dst, tx, y-h, -math.Pi/2+float64(m)*0.45, 8*g, 1.2*g, 1, 0, 0x9ad86a, 0)
			}
		}
		if ripe {
			for k := -1; k <= 1; k++ {
				circle(dst, x+float64(k)*11+sway, y-h-6, 2.2, rgb(0xf4f0f8))
			}
		}
	case sim.Citronnelle:
		// une touffe de longues feuilles qui retombent en arc, les pieds blancs
		for k := -4; k <= 4; k++ {
			a := -math.Pi/2 + float64(k)*0.1
			col := []uint32{0x8ac84a, 0xa8d85a, 0x6aae3a}[(k+4)%3]
			herbBlade(dst, x+float64(k), y-4, a, h*1.15, 2.6, float64(k)*0.3+0.15*float64(k%2)+sway*0.02, rgb(col))
		}
		for k := -1; k <= 1; k++ {
			ellipse(dst, x+float64(k)*4, y-2, 2.2, 5, rgb(0xf0f0d8))
		}
	case sim.Passiflore:
		// une liane sur un tuteur, puis la fleur : pétales mauves allongés, couronne de filaments violets
		line(dst, x, y, x, y-h-6, 2, rgb(0x8a6a4a))
		for j := 0; j < 4; j++ {
			s := float64(j%2*2 - 1)
			herbLeaf(dst, x, y-h*float64(j+1)/5, -math.Pi/2+s*1.1, 11, 4, 0.9, 0, 0x4a9a3a, 0)
		}
		if gr > 0.5 {
			r := 5 + 7*math.Min(1, (gr-0.5)*2)
			fx, fy := x+sway, y-h
			herbFlower(dst, fx, fy, r*1.1, 10, 0xc8a0d8, 0xa880c0, 0.2, 1)
			for k := 0; k < 16; k++ {
				a := float64(k) * math.Pi / 8
				line(dst, fx, fy, fx+math.Cos(a)*r*0.55, fy+math.Sin(a)*r*0.55, 1, rgb([]uint32{0x5a3aa8, 0x8a6ad8}[k%2]))
			}
			circle(dst, fx, fy, r*0.2, rgb(0x2a2a6a))
			circle(dst, fx, fy, r*0.11, rgb(0x9ac85a))
		}
	case sim.Camomille:
		// des feuilles fines et découpées comme des plumes, des fleurs aux pétales blancs pointus
		for k := -2; k <= 2; k++ {
			a := -math.Pi/2 + float64(k)*0.5
			x1, y1 := x+math.Cos(a)*14*g, y-3+math.Sin(a)*10*g
			line(dst, x, y-2, x1, y1, 1.2, rgb(0x3a8a32))
			for j := 1; j <= 3; j++ {
				t := float64(j) / 3.5
				bx, by := x+(x1-x)*t, y-2+(y1-y+2)*t
				line(dst, bx, by, bx+math.Cos(a-0.9)*4*g, by+math.Sin(a-0.9)*4*g, 1, rgb(0x4a9a3a))
				line(dst, bx, by, bx+math.Cos(a+0.9)*4*g, by+math.Sin(a+0.9)*4*g, 1, rgb(0x4a9a3a))
			}
		}
		for k := -1; k <= 1; k++ {
			tx := x + float64(k)*11 + sway
			ty := y - h + float64(k*k)*6
			line(dst, x+float64(k)*3, y, tx, ty, 1.8, rgb(0x5a9a3a))
			if gr > 0.45 {
				r := 4 + 6*math.Min(1, (gr-0.45)*2)
				herbFlower(dst, tx, ty, r, 14, 0xffffff, 0xc8ccc0, 0.17, 0)
				circle(dst, tx, ty, r*0.38, rgb(0xd8a020))
				circle(dst, tx-r*0.05, ty-r*0.06, r*0.28, rgb(0xf0b830))
			}
		}
	case sim.Eucalyptus:
		// un jeune arbre à l'écorce claire, des rameaux de feuilles rondes vert-de-gris
		line(dst, x, y, x+sway*0.5, y-h*0.6, 3, rgb(0xc8b8a0))
		for k := -2; k <= 2; k++ {
			a := -math.Pi/2 + float64(k)*0.45
			x0, y0 := x+sway*0.5, y-h*0.55
			x1, y1 := x0+math.Cos(a)*h*0.75+sway, y0+math.Sin(a)*h*0.65
			line(dst, x0, y0, x1, y1, 1.4, rgb(0xc8b888))
			for j := 1; j <= 3; j++ {
				t := float64(j) / 3.2
				bx, by := x0+(x1-x0)*t, y0+(y1-y0)*t
				s := float64((j+k)%2*2 - 1)
				rr := (4.2 - float64(j)*0.6) * g
				col := []uint32{0x5a9a82, 0xa8d0c0, 0x4a8a72}[(j+k+3)%3]
				circle(dst, bx+s*rr, by, rr+0.6, shade(col, 0.75))
				circle(dst, bx+s*rr, by, rr, rgb(col))
			}
		}
	default:
		return false
	}
	return true
}
