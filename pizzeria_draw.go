package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// drawItemPizza : les icônes de la pizzeria (la pâte, puis une pizza ronde vue de dessus,
// chacune avec sa garniture).
func drawItemPizza(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	base := func(sauce uint32) {
		circle(dst, x, y, r*0.95, rgb(0xd9a45a)) // la croûte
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
