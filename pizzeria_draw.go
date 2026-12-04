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
