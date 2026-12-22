package sim

import "testing"

// TestMeubles : le magasin de meubles tout équipé (palettes remplies comme par les camions et le train) fabrique et
// expose ses seize meubles ; les clients paient à la caisse, les camions livrent et rapportent l'argent ; on mesure
// ce qu'il rapporte (environ deux fois le bricolage).
func TestMeubles(t *testing.T) {
	g := NewGame()
	g.MeubShowcase(1)
	p := g.Place("meubles")
	g.Cur = p
	money0 := 0.0
	trips := 0
	was := map[*MeubTruck]int{}
	for i := 0; i < 30*900; i++ {
		if i == 30*300 {
			money0 = g.Money
		}
		if i%(30*20) == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
		for _, tk := range p.Meub.Trucks {
			if tk.State == 4 && was[tk] != 4 {
				trips++
			}
			was[tk] = tk.State
		}
	}
	for _, it := range MeubSold {
		if g.Stats.Made[Items[it].Name] < 1 {
			t.Errorf("%s : jamais fabriqué", Items[it].Name)
		}
	}
	if p.Served < 50 || trips < 10 {
		t.Errorf("seulement %d clients servis, %d tournées de livraison", p.Served, trips)
	}
	t.Logf("tout équipé : %.3g €/s, %d clients, %d tournées, %d meubles en attente", (g.Money-money0)/600, p.Served, trips, p.MeubPending())
}

// TestMeublesSansCamion : sans camion, les clients paient mais rien ne rapporte ; quand trop de meubles attendent,
// plus personne ne vient. Un camion acheté : l'argent arrive.
func TestMeublesSansCamion(t *testing.T) {
	g := NewGame()
	g.MeubShowcase(1)
	p := g.Place("meubles")
	g.Levels[p.key("camions")] = 0
	p.Meub.Trucks = nil
	p.Meub.Orders = nil
	m0 := g.Money
	for i := 0; i < 30*300; i++ {
		g.Step(1.0 / 30)
	}
	if g.Money != m0 && g.Stats.Earned > 0 {
		for _, r := range g.income {
			if r.place == "meubles" {
				t.Fatalf("sans camion, le magasin a gagné de l'argent")
			}
		}
	}
	if !p.meubFull() {
		t.Errorf("sans camion : %d meubles en attente, les clients viennent encore", p.MeubPending())
	}
	g.Levels[p.key("camions")] = 1
	got := false
	for i := 0; i < 30*200 && !got; i++ {
		g.Step(1.0 / 30)
		for _, r := range g.income {
			got = got || r.place == "meubles"
		}
	}
	if !got {
		t.Errorf("le camion n'a rien rapporté")
	}
}

// TestMeublesTrain : le train du bricolage porte au magasin de meubles le fer, le cuivre et l'or.
func TestMeublesTrain(t *testing.T) {
	g := NewGame()
	g.MineShowcase(1)
	g.BricoShowcase(2)
	g.MeubShowcase(2)
	p := g.Place("meubles")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	most := map[Item]int{}
	for _, it := range MeubMetals {
		p.pallet(it).Pile = 0
	}
	for i := 0; i < 30*900; i++ {
		g.Step(1.0 / 30)
		for _, it := range MeubMetals {
			most[it] = max(most[it], p.pallet(it).Pile)
		}
	}
	for _, it := range MeubMetals {
		if most[it] < 10 {
			t.Errorf("%s : seulement %d lingots arrivés aux meubles (train : état %d)", Items[it].Name, most[it], g.Place("bricolage").Brico.Train.State)
		}
	}
}

// TestSylviMeubles : avec le magasin de meubles, le sylviculteur ouvre ses bois rares ; ses camions livrent le teck,
// l'acajou et l'ébène (et les bois des réserves du bricolage) aux meubles.
func TestSylviMeubles(t *testing.T) {
	g := NewGame()
	s := g.Place("sylvi")
	g.SylShowcase(1)
	g.BricoShowcase(2)
	for _, u := range s.Unlocks {
		if (u.ID == "teck" || u.ID == "ebene") && u.Done {
			t.Errorf("%s : acheté sans le magasin de meubles", u.ID)
		}
	}
	g.MeubShowcase(2)
	p := g.Place("meubles")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for k := 0; k < 4; k++ {
		for _, u := range s.Unlocks {
			if !u.Done && (u.Requires == nil || u.Requires()) {
				s.complete(u)
			}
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
	want := []Item{Teck, Acajou, Ebene, BoisHetre, BoisPin}
	got := map[Item]int{}
	for i := 0; i < 30*1500; i++ {
		g.Step(1.0 / 30)
		for _, it := range want {
			if q := p.pallet(it); q != nil && q.Pile > got[it] {
				got[it] = q.Pile
			}
		}
	}
	for _, it := range want {
		if got[it] == 0 {
			t.Errorf("%s : jamais arrivé aux meubles", Items[it].Name)
		}
	}
}
