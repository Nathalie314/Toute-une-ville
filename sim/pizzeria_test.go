package sim

import "testing"

// La pizzeria : avec sa réserve pleine (ingrédients et desserts), les chefs font des pizzas
// sur commande et les tables paient pizza et dessert.
func TestPizzeria(t *testing.T) {
	g := NewGame()
	g.Place("patisserie").Owned = true
	for _, u := range g.Place("patisserie").Unlocks {
		g.Place("patisserie").complete(u)
	}
	p := g.Place("pizzeria")
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	g.Cur = p
	fill := func() {
		for _, s := range p.Stations {
			if s.Kind == Pallet {
				s.Pile = s.PileMax
			}
		}
	}
	for i := 0; i < 30*600; i++ {
		if i%300 == 0 {
			fill()
		}
		g.Step(1.0 / 30)
	}
	made := 0
	for _, it := range Pizzas {
		made += g.Stats.Made[Items[it].Name]
	}
	if made == 0 || p.Served == 0 {
		t.Fatalf("pizzas faites : %d, clients servis : %d", made, p.Served)
	}
	t.Logf("pizzas faites : %d, clients servis : %d", made, p.Served)
}
