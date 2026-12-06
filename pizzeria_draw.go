package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// drawItemPizza : les icônes de la pizzeria (la pâte, puis une pizza ronde vue de dessus,
// chacune avec sa garniture).
func drawItemPizza(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	crust := uint32(0xd9a45a)
	if c, ok := sim.CookedPizza(it); ok { // crue : la pâte reste pâle
		it, crust = c, 0xf3e3c3
	}
	base := func(sauce uint32) {
		circle(dst, x, y, r*0.95, rgb(crust)) // la croûte
		circle(dst, x, y, r*0.8, rgb(sauce))
	}
	dots := func(n int, rad, size float64, c uint32, phase float64) {
		for k := 0; k < n; k++ {
			a := phase + float64(k)/float64(n)*2*math.Pi
			circle(dst, x+math.Cos(a)*r*rad, y+math.Sin(a)*r*rad, r*size, rgb(c))
		}
	}
	switch it {
	case sim.PatePizza:
		// une boule de pâte farinée
		ellipse(dst, x, y+r*0.2, r*0.85, r*0.6, rgb(0xf3e3c3))
		ellipse(dst, x-r*0.15, y, r*0.45, r*0.25, rgba(0xffffff, 0.6))
		circle(dst, x+r*0.4, y+r*0.35, r*0.05, rgba(0xc8b08a, 0.8))
		circle(dst, x-r*0.35, y+r*0.45, r*0.05, rgba(0xc8b08a, 0.8))
	case sim.PizzaCremeSaumon:
		base(0xfbf3dc)
		dots(5, 0.45, 0.17, 0xf28c6a, 0.3)
		dots(4, 0.2, 0.06, 0x3f8f2a, 1) // l'aneth
	case sim.PizzaPouletAnanas:
		base(0xd9402b)
		dots(4, 0.5, 0.16, 0xf0d9b0, 0)   // le poulet
		dots(4, 0.5, 0.13, 0xf6d53b, 0.8) // l'ananas
		circle(dst, x, y, r*0.14, rgb(0xf6d53b))
	case sim.Pizza3Fromages:
		base(0xf6dc7a)
		dots(3, 0.42, 0.2, 0xfff6dc, 0.2)
		dots(3, 0.42, 0.15, 0xf0b84a, 1.25)
		circle(dst, x, y, r*0.13, rgb(0xe8e0cc))
	case sim.PizzaOeufOlive:
		base(0xd9402b)
		circle(dst, x, y, r*0.32, rgb(0xffffff))
		circle(dst, x, y, r*0.15, rgb(0xf5b51a))
		dots(6, 0.6, 0.07, 0x2b2b2b, 0.4)
	case sim.PizzaJambon:
		base(0xd9402b)
		dots(4, 0.45, 0.2, 0xf2a0a0, 0.5) // le jambon
		dots(4, 0.45, 0.1, 0xfff3c4, 1.3) // le fromage
		dots(4, 0.2, 0.06, 0x2b2b2b, 0)   // les olives
	case sim.PizzaMagretFigue:
		base(0xfbf3dc)
		dots(4, 0.45, 0.17, 0x8a2a2a, 0)   // le magret
		dots(4, 0.45, 0.13, 0x7a3a6a, 0.8) // les figues
		dots(3, 0.15, 0.08, 0xa8763a, 0.3) // les noix
	default:
		return false
	}
	return true
}

// drawOven : le four à bois de la pizzeria : un dôme de briques sur son socle, la gueule où
// brillent les braises, les pizzas qui cuisent (une petite jauge chacune), la cheminée qui fume.
func drawOven(dst *ebiten.Image, s *sim.Station, t float64) {
	b := s.Body
	cx := b.C().X
	// le socle (pierre)
	roundRect(dst, b.X, b.Y+150, b.W, b.H-150, 12, rgb(0x8f8a80))
	rect(dst, b.X, b.Y+150, b.W, 14, rgb(0xb3ada2))
	for k := 0; k < 4; k++ {
		line(dst, b.X+float64(k+1)*b.W/5, b.Y+170, b.X+float64(k+1)*b.W/5, b.Y+b.H-6, 2, rgba(0x5a554c, 0.5))
	}
	// la cheminée et sa fumée
	rect(dst, cx+90, b.Y-40, 40, 90, rgb(0x7a3a22))
	rect(dst, cx+84, b.Y-48, 52, 14, rgb(0x5e2c18))
	for k := 0; k < 3; k++ {
		ph := math.Mod(t*0.6+float64(k)/3, 1)
		circle(dst, cx+110+math.Sin(t+float64(k))*10, b.Y-60-ph*80, 12+ph*14, rgba(0xd0d0d0, 0.5*(1-ph)))
	}
	// le dôme de briques
	ellipse(dst, cx, b.Y+150, b.W/2-10, 140, rgb(0xb5562e))
	ellipse(dst, cx, b.Y+150, b.W/2-30, 120, rgb(0xc4673a))
	for r := 0; r < 5; r++ { // les rangs de briques
		y := b.Y + 40 + float64(r)*22
		line(dst, cx-b.W/2+40+float64(4-r)*6, y, cx+b.W/2-40-float64(4-r)*6, y, 2, rgba(0x7a3a22, 0.5))
	}
	rect(dst, b.X+6, b.Y+150, b.W-12, 10, rgb(0x8f8a80)) // (le bas du dôme posé sur le socle)
	// la gueule : braises et flammes
	ellipse(dst, cx, b.Y+150, 110, 62, rgb(0x2a1a12))
	glow := 0.6 + 0.25*math.Sin(t*5)
	ellipse(dst, cx, b.Y+140, 96, 40, rgba(0xff7a1a, glow*0.55))
	for k := 0; k < 5; k++ {
		fx := cx - 60 + float64(k)*30
		h := 26 + 10*math.Sin(t*7+float64(k)*1.7)
		polygon(dst, []V{{X: fx - 10, Y: b.Y + 148}, {X: fx + 10, Y: b.Y + 148}, {X: fx, Y: b.Y + 148 - h}}, rgba(0xffb030, 0.85))
	}
	// les pizzas qui cuisent, au bord de la gueule (jauge dessous)
	its, prog := s.OvenCooking()
	n := 0
	for i, it := range its {
		if prog[i] >= 1 || n >= 6 {
			continue
		}
		x := cx - 125 + float64(n)*50
		drawItem(dst, it, x, b.Y+172, 18)
		roundRect(dst, x-18, b.Y+196, 36, 7, 3, rgba(0x000000, 0.35))
		roundRect(dst, x-17, b.Y+197, 34*prog[i], 5, 2, rgb(0xffb030))
		n++
	}
	sign(dst, cx, b.Y+b.H-4, tr.F("Four : {n} / {max}", "n", itoa(s.OvenLoad()), "max", itoa(s.BufMax)))
}

// drawScooterAt : un scooter de livraison (rouge, un coffre à pizzas à l'arrière), vu de côté ;
// right : il roule vers la droite. Avec son livreur dessus (casque) s'il roule.
func drawScooterAt(dst *ebiten.Image, x, y float64, right, rider bool, lk look) {
	d := 1.0
	if !right {
		d = -1
	}
	ellipse(dst, x, y+28, 70, 12, rgba(0x000000, 0.18))
	for _, wx := range []float64{-42, 40} {
		circle(dst, x+wx*d, y+16, 15, rgb(0x2b2b2b))
		circle(dst, x+wx*d, y+16, 6, rgb(0xb0b0b0))
	}
	// la caisse du scooter
	polygon(dst, []V{{X: x - 40*d, Y: y + 8}, {X: x + 30*d, Y: y + 8}, {X: x + 48*d, Y: y - 18}, {X: x + 40*d, Y: y - 24}, {X: x + 18*d, Y: y + 0}, {X: x - 30*d, Y: y - 2}}, rgb(0xc0392b))
	roundRect(dst, x-44, y-12, 88, 12, 6, rgb(0xa02a1e))
	// la selle, le guidon
	roundRect(dst, x-38, y-20, 50, 9, 4, rgb(0x2b2b2b))
	line(dst, x+40*d, y-24, x+44*d, y-46, 4, rgb(0x5a5a5a))
	line(dst, x+36*d, y-46, x+52*d, y-46, 4, rgb(0x2b2b2b))
	circle(dst, x+50*d, y-30, 5, rgb(0xfff3a0)) // le phare
	// le coffre à pizzas, à l'arrière
	bx := x - 52*d
	roundRect(dst, bx-24, y-56, 48, 38, 5, rgb(0xf7f3ea))
	rect(dst, bx-24, y-42, 48, 8, rgb(0xc0392b))
	rect(dst, bx-24, y-34, 48, 4, rgb(0x2e8b57))
	if rider {
		lk.hat, lk.hatC = 0, 0
		// le livreur assis : jambes, buste, casque
		line(dst, x-10*d, y-16, x+14*d, y-6, 7, rgb(lk.pants))
		roundRect(dst, x-22, y-58, 26, 42, 10, rgb(lk.shirt))
		line(dst, x-4*d, y-48, x+38*d, y-46, 6, rgb(lk.shirt))
		circle(dst, x-9, y-70, 14, rgb(lk.skin))
		ellipse(dst, x-9, y-76, 16, 12, rgb(0xc0392b)) // le casque
		rect(dst, x-9+4*d-6, y-74, 12, 5, rgba(0x9fd3ff, 0.9))
	}
}

// drawScooter : un scooter de la pizzeria, son livreur et sa commande (la bulle du téléphone).
func (g *game) drawScooter(dst *ebiten.Image, p *sim.Place, sc *sim.Scooter) {
	b := sc.Bay
	lk := lookFrom(sc.Idx*977 + 31)
	lk.shirt, lk.pants, lk.hat, lk.hatC = 0xc0392b, 0x2b3a55, 2, 0xc0392b
	// sa place, peinte sur le trottoir
	dashedRect(dst, b.X-95, b.Y-50, 190, 100, 3, 14, 0, rgba(0xffffff, 0.6))
	if sc.State == sim.ScAway {
		f := p.AwayProgress(sc)
		T := p.ScooterTrip()
		trip := T * f // (les 12 premières et dernières secondes : on le voit partir et revenir)
		left := (1 - f) * T
		switch {
		case trip < 12:
			k := trip / 12
			if k < 0.4 { // (il part vers la droite : la voie du bas, on roule à droite)
				drawScooterAt(dst, b.X, b.Y+(sim.RoadY+110-b.Y)*k/0.4, true, true, lk)
			} else {
				drawScooterAt(dst, b.X+1600*(k-0.4)/0.6, sim.RoadY+110, true, true, lk)
			}
		case left < 12:
			k := left / 12
			if k < 0.4 { // (il revient vers la gauche : la voie du haut)
				drawScooterAt(dst, b.X, b.Y+(sim.RoadY+40-b.Y)*k/0.4, false, true, lk)
			} else {
				drawScooterAt(dst, b.X+1600*(k-0.4)/0.6, sim.RoadY+40, false, true, lk)
			}
		default:
			say(dst, "En livraison", b.X, b.Y-8, 17, true, 0, rgba(0xffffff, 0.9))
			say(dst, tr.F("retour dans {t}", "t", clock(left)), b.X, b.Y+16, 15, false, 0, rgba(0xffffff, 0.8))
		}
		return
	}
	drawScooterAt(dst, b.X, b.Y, true, false, lk)
	drawPerson(dst, V{X: b.X + 72, Y: b.Y + 6}, V{X: 0, Y: 1}, 0, false, lk, nil)
	if sc.State != sim.ScWaitFood {
		return
	}
	// la bulle du téléphone : la commande (ce qui reste à charger) et le temps depuis l'appel
	el := sc.Elapsed()
	n := len(sc.Wants)
	cols := min(5, max(1, n))
	rows := (n + 4) / 5
	w := 46 + float64(cols)*34
	h := 58 + float64(max(1, rows))*34
	x0, y0 := b.X+72-w/2, b.Y-80-h
	roundRect(dst, x0, y0, w, h, 12, rgb(0xffffff))
	polygon(dst, []V{{X: b.X + 62, Y: y0 + h}, {X: b.X + 82, Y: y0 + h}, {X: b.X + 72, Y: y0 + h + 14}}, rgb(0xffffff))
	// le téléphone
	roundRect(dst, x0+10, y0+10, 18, 30, 4, rgb(0x2b2b2b))
	rect(dst, x0+13, y0+14, 12, 20, rgb(0x9fd3ff))
	for i, it := range sc.Wants {
		drawItem(dst, it, x0+52+float64(i%5)*34, y0+26+float64(i/5)*34, 14)
	}
	c := uint32(0x2fa86b) // payée entière
	if pay := sim.ScooterPay(el + p.ScooterTrip()/2); pay <= 0 {
		c = 0xc0392b
	} else if pay < 1 {
		c = 0xe67e22
	}
	say(dst, clock(el), x0+w/2, y0+h-18, 17, true, 0, rgb(c))
	if len(sc.Got) > 0 {
		say(dst, tr.F("{n} dans le coffre", "n", itoa(len(sc.Got))), b.X-20, b.Y+62, 14, true, 0, rgba(0x3b2a10, 0.85))
	}
}
