package sim

import "testing"

// TestPalais : tout acheté, palettes pleines : les confiseurs font tourner les machines (la
// pectine va aux chaudrons des pâtes de fruits), garnissent les vitrines, et les clients viennent
// en voiture, prennent un caddie, achètent dans un ou deux espaces et le rendent.
func TestPalais(t *testing.T) {
	g := NewGame()
	p := g.Place("palais")
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	g.Cur = g.Place("ferme")
	fill := func() {
		for _, s := range p.Stations {
			if s.Kind == Pallet {
				s.Pile = s.PileMax
			}
		}
	}
	m0 := g.Money
	maxCarts, maxIn := 0, 0
	queued, maxQ := 0, 0
	made := map[Item]int{}
	for i := 0; i < 30*1800; i++ {
		if i%300 == 0 {
			fill()
		}
		g.Step(1.0 / 30)
		maxCarts = max(maxCarts, p.CartsTotal()-p.CartsFree())
		maxIn = max(maxIn, len(p.Customers))
		q := 0
		for _, c := range p.Customers {
			if c.State == cQueue {
				q++
			}
		}
		queued += q
		maxQ = max(maxQ, q)
		if p.CartsFree() < 0 {
			t.Fatal("caddies négatifs")
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Shelf {
			made[s.Item] += s.Stock
		}
	}
	empty := 0
	for _, it := range PalaisSold {
		if made[it] == 0 {
			empty++
		}
	}
	t.Logf("30 min : %d servis, %.3g €/s, %d clients au plus, %d caddies pris au plus, %d vitrines vides, %d confiseurs",
		p.Served, (g.Money-m0)/1800, maxIn, maxCarts, empty, len(p.Workers))
	t.Logf("caisses : %.1f clients vers ou dans les files en moyenne, %d au plus", float64(queued)/(30*1800), maxQ)
	if p.Served < 50 || maxCarts == 0 || maxCarts > p.CartsTotal() {
		t.Fatalf("servis %d, caddies %d / %d", p.Served, maxCarts, p.CartsTotal())
	}
	if pf := p.Station("pf_coco"); pf == nil || !pf.Built {
		t.Fatal("pas de chaudron de pâtes de fruits à la noix de coco")
	}
	if g.Stats.Made[Items[PFCoco].Name] == 0 && made[PFCoco] == 0 {
		t.Fatal("la pectine n'arrive pas aux chaudrons")
	}
	if empty > len(PalaisSold)/3 {
		t.Fatalf("%d vitrines vides sur %d", empty, len(PalaisSold))
	}
}
