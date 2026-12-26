package sim

import "testing"

// La Saucière : juste après l'herboristerie ; rien n'est offert ; avec ses fournisseurs (ma ferme, la crèmerie,
// la ferme exotique, le domaine, l'huilerie, l'herboristerie), tout équipée, elle fait chacune de ses sauces et
// les vend.
func TestSauciere(t *testing.T) {
	g := NewGame()
	p := g.Place("sauciere")
	if p == nil {
		t.Fatal("pas de Saucière")
	}
	if MapRank("sauciere") != MapRank("herbo")+1 {
		t.Fatal("la Saucière n'est pas juste après l'herboristerie")
	}
	for _, s := range p.Stations {
		if (s.Kind == Machine || s.Kind == Field) && s.Built {
			t.Fatalf("%s est offert", s.ID)
		}
	}
	for _, id := range []string{"ferme", "ferme", "cremerie", "exotique", "domaine", "huilerie", "herbo"} {
		g.Showcase(id)
	}
	g.Place("domaine").UnlockNow("whisky") // (le whisky de la sauce cocktail s'ouvre plus tard au domaine)
	p.Owned = true
	for _, u := range p.Unlocks {
		if u.Requires != nil && !u.Requires() {
			t.Fatalf("%s ne s'achète pas : %s", u.ID, p.LockedText(u))
		}
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	f := p.Station("champ_moutarde") // (les pousses du champ s'achètent une à une : toutes achetées)
	f.Plants = nil
	for k, sl := range f.Slots {
		f.Plants = append(f.Plants, Plant{P: sl, G: float64(k%4) / 3})
	}
	p.syncStaff()
	g.Cur = p
	for i := 0; i < 30*1800; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
	}
	for _, it := range SaucesSold {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("%s : jamais fait", Items[it].Name)
		}
	}
	if p.Served < 20 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	t.Logf("servis : %d", p.Served)
	for _, it := range SaucesSold {
		t.Logf("%s : %d", Items[it].Name, g.Stats.Made[Items[it].Name])
	}
}
