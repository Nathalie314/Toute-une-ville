package sim

import "testing"

// Le restaurant de la mer : les postes s'achètent par paires (une entrée et un plat), chaque client prend une
// entrée et un plat, la table reçoit vin blanc, baguette et beurre (un pour deux), et le plat n'arrive
// qu'une fois toutes les entrées de la table servies.
func TestMer(t *testing.T) {
	g := NewGame()
	p := g.Place("mer")
	if p == nil || p.Crep == nil {
		t.Fatal("pas de restaurant de la mer")
	}
	// les paires : quatre achats de postes, le plat construit avec l'entrée
	pairs := 0
	for _, u := range p.Unlocks {
		if i := merIndex(u.ID); i >= 0 {
			if i%2 == 1 {
				t.Fatalf("le plat %s s'achète seul", u.ID)
			}
			pairs++
		}
		if u.ID == "terrasse" {
			t.Fatal("une terrasse à la mer")
		}
	}
	if pairs != 4 || len(p.Crep.Tables) != 12 {
		t.Fatalf("%d paires, %d tables", pairs, len(p.Crep.Tables))
	}
	if p.Station("mer_brandade").Unlock != "mer_huitres" {
		t.Fatal("la brandade ne vient pas avec les huîtres")
	}
	for id, st := range map[string]string{"domaine": "vin_blanc", "boulangerie": "four_baguette", "cremerie": "beurre"} {
		q := g.Place(id)
		q.Owned = true
		for _, u := range q.Unlocks {
			if u.ID == st {
				q.complete(u)
			}
		}
	}
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	if !p.Station("mer_pave").Built {
		t.Fatal("le pavé de saumon n'est pas construit avec les rillettes")
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	g.Cur = p
	money0, served0 := 0.0, 0
	early := 0
	for i := 0; i < 30*900; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		if i == 30*300 {
			money0, served0 = g.Money, p.Served
		}
		g.Step(1.0 / 30)
		for _, cg := range p.Crep.Groups {
			main, starter := false, false
			for _, it := range cg.Got {
				main = main || IsMerMain(it)
			}
			for _, it := range append(append([]Item{}, cg.Wants...), cg.Later...) {
				starter = starter || IsMerStarter(it)
			}
			if main && starter {
				early++
			}
		}
	}
	if early > 0 {
		t.Fatalf("un plat servi avant la fin des entrées (%d fois)", early)
	}
	made := map[string]int{}
	for k := 0; k < MerN; k++ {
		made[Items[MerDish(k)].Name] = g.Stats.Made[Items[MerDish(k)].Name]
	}
	rate := (g.Money - money0) / 600
	t.Logf("faits : %v ; servis : %d ; %.3g €/s", made, p.Served-served0, rate)
	for n, c := range made {
		if c == 0 {
			t.Fatalf("%s : jamais fait", n)
		}
	}
	if p.Served-served0 < 50 {
		t.Fatalf("seulement %d clients servis en 10 minutes", p.Served-served0)
	}
}
