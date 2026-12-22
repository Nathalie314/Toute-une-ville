package sim

import "testing"

// TestPapeterie : la papeterie toute équipée (palettes remplies comme par les camions) fabrique et vend ses quinze
// produits ; on mesure ce qu'elle rapporte (environ deux fois le sylviculteur, 5 × 10⁹ €/s).
func TestPapeterie(t *testing.T) {
	g := NewGame()
	g.PapShowcase(1)
	p := g.Place("papeterie")
	g.Cur = p
	money0 := 0.0
	vrac := map[Item]bool{}
	for i := 0; i < 30*900; i++ {
		if i == 30*300 {
			money0 = g.Money
		}
		for _, s := range p.Stations {
			if s.Kind == Shelf && s.Team == "reserve" && s.Stock > 0 {
				vrac[s.Item] = true
			}
		}
		if i%(30*20) == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
	}
	for _, it := range PapSold {
		if g.Stats.Made[Items[it].Name] < 1 && !vrac[it] {
			t.Errorf("%s : jamais fabriqué ni vendu", Items[it].Name)
		}
	}
	if p.Served < 50 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	t.Logf("tout équipée : %.3g €/s, %d clients", (g.Money-money0)/600, p.Served)
}

// TestSylviPapeterie : avec la papeterie, le sylviculteur ouvre sa forêt à papier et sa tournerie, et ses camions
// livrent la pâte à papier, les bols, les jouets, les crayons et le chêne à la papeterie.
func TestSylviPapeterie(t *testing.T) {
	g := NewGame()
	s := g.Place("sylvi")
	for _, u := range s.Unlocks {
		if u.Requires != nil && u.Requires() {
			t.Errorf("%s : visible sans la papeterie", u.ID)
		}
	}
	g.PapShowcase(2)
	g.SylShowcase(1)
	p := g.Place("papeterie")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, st := range s.Stations {
		if st.Kind == Shelf && st.NoSale {
			g.Levels[s.key(droneKey(st.Item))] = 1
		}
	}
	got := map[Item]int{}
	for i := 0; i < 30*1200; i++ {
		g.Step(1.0 / 30)
		for _, it := range SylPapet {
			if q := p.pallet(it); q != nil && q.Pile > got[it] {
				got[it] = q.Pile
			}
		}
	}
	for _, it := range SylPapet {
		if got[it] == 0 {
			t.Errorf("%s : jamais arrivé à la papeterie", Items[it].Name)
		}
	}
}
