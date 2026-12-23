package sim

import "testing"

// Le restaurant italien : juste après le centre aquatique ; rien n'est offert ; ses fournisseurs ont un quai
// vers lui ; chaque client prend une assiette de pâtes et une bière ; tout équipé, il sert chacun de ses plats.
func TestItalien(t *testing.T) {
	g := NewGame()
	p := g.Place("italien")
	if p == nil {
		t.Fatal("pas de restaurant italien")
	}
	if MapRank("italien") != MapRank("aqua")+1 {
		t.Fatal("le restaurant italien n'est pas juste après le centre aquatique")
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && s.Built {
			t.Fatalf("%s est offert", s.ID)
		}
	}
	if !p.EarnsMoney() {
		t.Fatal("le restaurant italien doit apparaître au tableau des gains")
	}
	for id, it := range map[string]Item{"pates": Spaghetti, "boucherie": Jambon, "cremerie": Fromage, "ferme": Tomate,
		"exotique": Poivre, "huilerie": HuileOlive, "herbo": Basilic, "port": Palourde, "domaine": Biere} {
		ok := false
		for _, s := range g.Place(id).Stations {
			ok = ok || s.Kind == Dock && s.To == "italien"
		}
		if !ok {
			t.Fatalf("%s : pas de quai vers le restaurant italien (%s)", id, Items[it].Name)
		}
	}
	for _, id := range []string{"domaine"} {
		q := g.Place(id)
		q.Owned = true
		q.UnlockNow("biere")
	}
	g.ItalShowcase(1)
	for i := 0; i < 30*600; i++ {
		if i%300 == 0 {
			for _, st := range p.Stations {
				if st.Kind == Pallet {
					st.Pile = st.PileMax
				}
			}
		}
		p.step(1.0/30, true)
	}
	for _, it := range ItalDishes {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("%s : jamais préparé", Items[it].Name)
		}
		t.Logf("%s : %d", Items[it].Name, g.Stats.Made[Items[it].Name])
	}
	if p.Served < 20 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	t.Logf("servis : %d", p.Served)
}
