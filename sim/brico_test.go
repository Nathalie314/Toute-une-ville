package sim

import "testing"

// TestBrico : le bricolage tout équipé (palettes remplies comme par les camions et le train) fabrique et vend ses
// quinze produits, dans le magasin et dans la cour des matériaux ; on mesure ce qu'il rapporte (environ deux fois
// la papeterie).
func TestBrico(t *testing.T) {
	g := NewGame()
	g.BricoShowcase(1)
	p := g.Place("bricolage")
	g.Cur = p
	money0 := 0.0
	cars, paid := 0, 0
	seen, gone := map[*CourCar]bool{}, map[*CourCar]bool{}
	for i := 0; i < 30*900; i++ {
		if i == 30*300 {
			money0 = g.Money
		}
		for _, c := range p.Brico.Cars {
			if !seen[c] {
				seen[c] = true
				cars++
			}
			if c.Paid && !gone[c] {
				gone[c] = true
				paid++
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
	for _, it := range BricoSold {
		if g.Stats.Made[Items[it].Name] < 1 {
			t.Errorf("%s : jamais fabriqué", Items[it].Name)
		}
	}
	if p.Served < 50 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	if cars < 10 || paid < 5 {
		t.Errorf("la cour : %d voitures, %d ont payé", cars, paid)
	}
	t.Logf("tout équipé : %.3g €/s, %d clients (%d voitures dans la cour, %d ont payé)", (g.Money-money0)/600, p.Served, cars, paid)
}

// TestBricoTrain : le train du bricolage va chercher le fer à la mine (le drone du fer le charge) et le décharge
// sur la palette du fer.
func TestBricoTrain(t *testing.T) {
	g := NewGame()
	g.MineShowcase(1)
	g.BricoShowcase(2)
	p := g.Place("bricolage")
	for _, u := range p.Unlocks {
		if u.ID == "clous" {
			p.complete(u)
		}
	}
	fer := p.Station("pal_fer")
	fer.Pile = 0
	most := 0
	for i := 0; i < 30*600; i++ {
		g.Step(1.0 / 30)
		most = max(most, fer.Pile)
	}
	if most < 20 {
		t.Errorf("la palette du fer n'a reçu que %d lingots (train : état %d)", most, p.Brico.Train.State)
	}
}

// TestSylviBrico : avec le bricolage, le sylviculteur ouvre ses pins et les réserves du bricolage ; ses camions
// livrent le pin, le châtaignier, le chêne, le frêne et le hêtre au bricolage, l'huilerie son huile et son brou.
func TestSylviBrico(t *testing.T) {
	g := NewGame()
	s := g.Place("sylvi")
	g.SylShowcase(1)
	for _, u := range s.Unlocks {
		if u.ID == "bois_oeuvre" && u.Done {
			t.Errorf("bois d'œuvre : acheté sans le bricolage")
		}
	}
	g.BricoShowcase(2)
	p := g.Place("bricolage")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range s.Unlocks {
		if !u.Done && (u.Requires == nil || u.Requires()) {
			s.complete(u)
		}
	}
	for _, z := range sylZones {
		g.Levels[s.key(teamKey(z.ID))] = z.Max()
	}
	s.syncStaff()
	for _, st := range s.Stations {
		if st.Kind == Shelf && st.NoSale {
			g.Levels[s.key(droneKey(st.Item))] = 1
		}
	}
	got := map[Item]int{}
	for i := 0; i < 30*1500; i++ {
		g.Step(1.0 / 30)
		for _, it := range SylBrico {
			if q := p.pallet(it); q != nil && q.Pile > got[it] {
				got[it] = q.Pile
			}
		}
	}
	for _, it := range SylBrico {
		if got[it] == 0 {
			t.Errorf("%s : jamais arrivé au bricolage", Items[it].Name)
		}
	}
}
