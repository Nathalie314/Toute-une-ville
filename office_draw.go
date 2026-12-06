package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Les bureaux vus de dessus (commissaire, capitaines, directeur de la prison, psy, assistant
// social, commandant des pompiers, chargés de prévention), d'après ses images : un plateau de bois,
// un fauteuil à roulettes, l'écran, le clavier, la souris et ce qui traîne sur le bureau ; la
// personne est assise, vue de dessus, les mains sur le clavier, comme aux restaurants.

// officeKind : ce qu'il y a sur le bureau.
type officeKind int

const (
	offCommissaire officeKind = iota
	offCapitaine
	offDirecteur
	offPsy
	offAS
	offCommandant
	offPrevention
)

// officeDesk : un bureau. Le plateau a son bord du haut en top (le fauteuil est au-dessus, tourné
// vers le bas) ; guests : les fauteuils des visiteurs, en face ; screens : la couleur de chaque écran.
type officeDesk struct {
	kind   officeKind
	cx     float64
	top    float64
	w, h   float64
	guests int
	sitter *look
	screen []uint32
	up     bool // (6/12) bureau de la rangée du bas : la porte est en haut, la personne s'assoit en bas, face à elle
	t      float64
}

// officeSize : la taille du plateau selon le bureau.
func officeSize(k officeKind) (w, h float64) {
	switch k {
	case offCommissaire:
		return 320, 120
	case offCapitaine:
		return 270, 120
	case offDirecteur, offCommandant:
		return 300, 120
	case offPsy, offAS:
		return 230, 104
	}
	return 260, 110
}

// officeGuest : la place du visiteur n° i (vue de dessus, il regarde vers le haut).
func officeGuest(cx, top, h float64, i, n int) V {
	if n == 1 {
		return V{X: cx, Y: top + h + 40}
	}
	return V{X: cx + float64(i*2-1)*62, Y: top + h + 40}
}

// drawOffice : tout le bureau (dans un seul drawable : le fauteuil sous le plateau, la personne
// par-dessus).
func drawOffice(dst *ebiten.Image, o officeDesk) {
	x, y, w, h, cx := o.cx-o.w/2, o.top, o.w, o.h, o.cx
	// Y : une hauteur sur le plateau, comptée depuis le bord de la personne (retournée si up)
	Y := func(off float64) float64 {
		if o.up {
			return y + h - off
		}
		return y + off
	}
	for i := 0; i < o.guests; i++ {
		g := officeGuest(cx, y, h, i, o.guests)
		dir := -1.0
		if o.up {
			g.Y, dir = y-40, 1
		}
		drawOfficeChair(dst, g, dir, 0x5a5f6a)
	}
	s, d := V{X: cx, Y: y - 6}, V{Y: 1}
	if o.up {
		s, d = V{X: cx, Y: y + h + 6}, V{Y: -1}
	}
	drawOfficeChair(dst, s, d.Y, 0x2b2f38)
	// le plateau
	roundRect(dst, x+7, y+9, w, h, 9, rgba(0x000000, 0.16))
	roundRect(dst, x-3, y-3, w+6, h+6, 10, rgb(0x7a5230))
	roundRect(dst, x, y, w, h, 8, rgb(0xc89a64))
	for i := 0; i < 5; i++ { // (le fil du bois)
		yy := y + 14 + float64(i)*(h-24)/4
		line(dst, x+12, yy, x+w-12, yy+1.5, 1.2, rgba(0x9a6e40, 0.35))
	}
	scr := func(i int) uint32 {
		if i < len(o.screen) {
			return o.screen[i]
		}
		return 0x5b9bd5
	}
	kb := V{X: cx, Y: Y(26)}
	switch o.kind {
	case offCommissaire:
		deskMonitor(dst, o.up, cx, Y(86), 110, scr(0))
		deskPapers(dst, cx-118, Y(38))
		deskPhone(dst, cx-112, Y(90))
		deskCoffee(dst, cx+104, Y(36))
		deskPlant(dst, cx+128, Y(88))
		deskPen(dst, cx-62, Y(80))
		rect(dst, cx-34, y+h-13, 68, 10, rgb(0x2b2b33)) // la plaque à son nom
		rect(dst, cx-28, y+h-10, 56, 4, rgb(0xd9b552))
	case offCapitaine:
		for k := -1; k <= 1; k++ { // les écrans de la vidéosurveillance
			deskMonitor(dst, o.up, cx+float64(k)*82, Y(86), 74, scr(k+1))
		}
		deskCoffee(dst, cx-112, Y(32))
		deskNotebook(dst, cx+108, Y(32))
	case offDirecteur:
		deskMonitor(dst, o.up, cx, Y(86), 100, scr(0))
		deskClipboard(dst, cx-114, Y(42))
		deskCoffee(dst, cx+104, Y(34))
		deskPlant(dst, cx-118, Y(92))
		deskPhone(dst, cx+110, Y(90))
		rect(dst, cx-34, y+h-13, 68, 10, rgb(0x2b2b33))
		rect(dst, cx-28, y+h-10, 56, 4, rgb(0xd9b552))
	case offPsy:
		kb = V{}
		deskNotebook(dst, cx, Y(30))
		deskPlant(dst, cx-86, Y(70))
		deskCoffee(dst, cx+80, Y(30))
		roundRect(dst, cx+60, Y(73)-13, 40, 26, 4, rgb(0x8ec5e8)) // la boîte de mouchoirs
		polygon(dst, []V{{X: cx + 74, Y: Y(64)}, {X: cx + 86, Y: Y(64)}, {X: cx + 82, Y: Y(56)}, {X: cx + 76, Y: Y(56)}}, rgb(0xffffff))
	case offAS:
		deskMonitor(dst, o.up, cx, Y(76), 90, scr(0))
		deskPapers(dst, cx-86, Y(34))
		deskPhone(dst, cx+86, Y(76))
		deskPen(dst, cx+86, Y(30))
	case offCommandant:
		deskMonitor(dst, o.up, cx, Y(86), 100, scr(0))
		deskHelmet(dst, cx-112, Y(44))
		deskPapers(dst, cx+104, Y(38))
		deskPhone(dst, cx+110, Y(92))
		deskCoffee(dst, cx-62, Y(86))
	default: // prévention
		deskMonitor(dst, o.up, cx, Y(80), 90, scr(0))
		deskPhone(dst, cx-96, Y(36))
		deskClipboard(dst, cx-98, Y(82))
		roundRect(dst, cx+70, Y(78)-20, 54, 40, 4, rgb(0xd8d8d8)) // l'imprimante
		py := Y(78) - 24                                          // (la feuille qui sort, côté mur)
		if o.up {
			py = Y(78) + 15
		}
		rect(dst, cx+76, py, 42, 9, rgb(0xffffff))
		rect(dst, cx+78, Y(86)-2, 38, 4, rgb(0x5a5f6a))
		deskCoffee(dst, cx+104, Y(28))
	}
	if kb.X != 0 {
		side := -1.0 // (la personne : en haut du bureau, ou en bas s'il est retourné)
		if o.up {
			side = 1
		}
		deskKeyboard(dst, kb.X, kb.Y, side)
		deskMouse(dst, cx+58, Y(28), side)
	}
	if o.sitter != nil {
		var hs [2]V
		if kb.X != 0 { // (il tape au clavier, l'autre main sur la souris de temps en temps)
			w := math.Sin(o.t*3+o.cx) > 0.3
			hs = [2]V{{X: cx - 20, Y: Y(26) + 2*math.Sin(o.t*11)}, {X: cx + 18, Y: Y(26) - 2*math.Sin(o.t*13)}}
			if w {
				hs[1] = V{X: cx + 56, Y: Y(30)}
			}
		} else { // (elle écrit dans son carnet)
			hs = [2]V{{X: cx - 22, Y: Y(30)}, {X: cx + 14 + 4*math.Sin(o.t*4), Y: Y(32)}}
		}
		if !o.up {
			hs[0], hs[1] = hs[1], hs[0] // (tourné vers le bas : sa main droite est à gauche de l'écran ; bras décroisés)
		}
		drawTopFigure(dst, s, d, *o.sitter, hs, nil)
	}
}

// drawOfficeChair : un fauteuil de bureau vu de dessus (dir : +1, tourné vers le bas, le dossier
// en haut ; -1, tourné vers le haut).
func drawOfficeChair(dst *ebiten.Image, s V, dir float64, col uint32) {
	for k := 0; k < 5; k++ { // le piétement à cinq branches
		a := float64(k)/5*2*math.Pi + 0.3
		e := s.Add(V{X: math.Cos(a) * 28, Y: math.Sin(a) * 28})
		line(dst, s.X, s.Y, e.X, e.Y, 5, rgb(0x3d434b))
		circle(dst, e.X, e.Y, 4, rgb(0x23262b))
	}
	roundRect(dst, s.X-22, s.Y-20, 44, 40, 12, rgb(col))
	roundRect(dst, s.X-18, s.Y-16, 36, 32, 10, shade(col, 1.25))
	by := s.Y - 34
	if dir < 0 {
		by = s.Y + 20
	}
	roundRect(dst, s.X-28, by, 56, 14, 7, rgb(col)) // le dossier
	rect(dst, s.X-29, s.Y-12, 7, 24, rgb(0x3d434b)) // les accoudoirs
	rect(dst, s.X+22, s.Y-12, 7, 24, rgb(0x3d434b))
}

// les objets du bureau, vus de dessus

func deskMonitor(dst *ebiten.Image, up bool, x, y, w float64, scr uint32) {
	if up { // (retourné : le pied au fond, l'écran vers la personne, en bas)
		roundRect(dst, x-16, y-14, 32, 12, 4, rgb(0x3d434b))
		roundRect(dst, x-w/2, y-4, w, 34, 4, rgb(0x2b2b2b))
		rect(dst, x-w/2+4, y, w-8, 26, rgb(scr))
		return
	}
	roundRect(dst, x-16, y+2, 32, 12, 4, rgb(0x3d434b)) // le pied
	roundRect(dst, x-w/2, y-30, w, 34, 4, rgb(0x2b2b2b))
	rect(dst, x-w/2+4, y-26, w-8, 26, rgb(scr))
	polygon(dst, []V{{X: x - w/2 + 4, Y: y - 26}, {X: x - w/2 + 22, Y: y - 26}, {X: x - w/2 + 4, Y: y - 6}}, rgba(0xffffff, 0.18))
}

// deskKeyboard : un clavier ; la barre d'espace du côté de la personne (side : -1 en haut, +1 en bas).
func deskKeyboard(dst *ebiten.Image, x, y, side float64) {
	roundRect(dst, x-42, y-11, 84, 22, 4, rgb(0x8a929c))
	ry := y - 8.0 // (les rangées de touches, loin de la personne)
	if side < 0 {
		ry = y - 3
	}
	for r := 0; r < 3; r++ {
		for c := 0; c < 10; c++ {
			rect(dst, x-38+float64(c)*7.8, ry+float64(r)*5.2, 6, 4, rgb(0xeef0f2))
		}
	}
	sy := y + 7.0
	if side < 0 {
		sy = y - 10
	}
	rect(dst, x-18, sy, 36, 3, rgb(0xeef0f2))
}

// deskMouse : une souris ; la séparation des boutons à l'opposé de la personne.
func deskMouse(dst *ebiten.Image, x, y, side float64) {
	ellipse(dst, x, y, 6, 9, rgb(0xe8e8e8))
	line(dst, x, y-side*9, x, y-side*3, 1, rgb(0x9aa3ad))
}

func deskCoffee(dst *ebiten.Image, x, y float64) {
	circle(dst, x, y, 12, rgb(0xffffff))
	circle(dst, x, y, 9, rgb(0xf0e6da))
	circle(dst, x, y, 6.5, rgb(0x6b3a1e))
	roundRect(dst, x+8, y-3, 7, 6, 2, rgb(0xf0e6da))
}

func deskPhone(dst *ebiten.Image, x, y float64) {
	roundRect(dst, x-17, y-12, 34, 24, 5, rgb(0x2b2b33))
	roundRect(dst, x-15, y-10, 30, 8, 4, rgb(0x4a4f5a)) // le combiné
	for c := 0; c < 3; c++ {
		for r := 0; r < 2; r++ {
			rect(dst, x-8+float64(c)*6, y+1+float64(r)*5, 4, 3, rgb(0xb0b6c0))
		}
	}
}

func deskPlant(dst *ebiten.Image, x, y float64) {
	circle(dst, x, y, 13, rgb(0xb5583a))
	circle(dst, x, y, 10, rgb(0x6e4a2a))
	for k := 0; k < 7; k++ {
		a := float64(k) * 0.9
		e := V{X: x + math.Cos(a)*18, Y: y + math.Sin(a)*18}
		line(dst, x, y, e.X, e.Y, 7, rgb([]uint32{0x3f8f3a, 0x5cb94f}[k%2]))
	}
	circle(dst, x, y, 4, rgb(0x2f7a32))
}

func deskPapers(dst *ebiten.Image, x, y float64) {
	polygon(dst, []V{{X: x - 18, Y: y - 20}, {X: x + 14, Y: y - 24}, {X: x + 18, Y: y + 18}, {X: x - 14, Y: y + 22}}, rgb(0xe8e4da))
	roundRect(dst, x-15, y-20, 30, 40, 2, rgb(0xffffff))
	for i := 0; i < 5; i++ {
		rect(dst, x-10, y-13+float64(i)*7, 20, 2, rgb(0xb0b6c0))
	}
	circle(dst, x+4, y-8, 5, rgb(0x5dade2)) // (un camembert)
}

func deskClipboard(dst *ebiten.Image, x, y float64) {
	roundRect(dst, x-15, y-20, 30, 40, 3, rgb(0x2b4a5a))
	rect(dst, x-11, y-15, 22, 32, rgb(0xffffff))
	roundRect(dst, x-6, y-22, 12, 6, 2, rgb(0x9aa3ad))
	for i := 0; i < 4; i++ {
		rect(dst, x-8, y-9+float64(i)*6, 16, 1.6, rgb(0x5a5f6a))
	}
}

func deskNotebook(dst *ebiten.Image, x, y float64) {
	rect(dst, x-26, y-15, 52, 30, rgb(0xffffff))
	line(dst, x, y-15, x, y+15, 2, rgb(0x5a5f6a))
	for i := 0; i < 4; i++ {
		rect(dst, x-22, y-9+float64(i)*6, 18, 1.2, rgb(0xa9cce3))
		rect(dst, x+4, y-9+float64(i)*6, 18, 1.2, rgb(0xa9cce3))
	}
	line(dst, x+8, y+10, x+22, y-8, 2.5, rgb(0xf0c419)) // le crayon
}

func deskPen(dst *ebiten.Image, x, y float64) {
	circle(dst, x, y, 9, rgb(0x2b2b33))
	circle(dst, x-3, y-2, 2.5, rgb(0xc0392b))
	circle(dst, x+3, y-1, 2.5, rgb(0x2f8fd0))
	circle(dst, x, y+3, 2.5, rgb(0xf0c419))
}

func deskHelmet(dst *ebiten.Image, x, y float64) {
	ellipse(dst, x, y, 22, 25, rgb(0x8a1f1f)) // le bord
	ellipse(dst, x, y-2, 17, 20, rgb(0xd9342b))
	rect(dst, x-2, y-21, 4, 38, rgb(0xb02a22)) // la crête
	circle(dst, x, y-8, 5, rgb(0xf0c419))      // l'écusson
}
