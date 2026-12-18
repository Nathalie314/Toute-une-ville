package sim

import "testing"

// TestMurier (18/12) : le mûrier est le 7e arbre du verger, ses mûres ont une palette dans chacun des
// lieux qui s'en servent (crèmerie, glacier, pâtisserie, palais) et les quais de la ferme les y portent.
func TestMurier(t *testing.T) {
	g := NewGame()
	f := g.farm()
	s := f.Station("murier")
	if s == nil || s.Item != Mure || !s.Column {
		t.Fatal("pas de colonne du mûrier à la ferme")
	}
	if len(VergerIDs) != 7 || len(Fruits) != 7 {
		t.Fatal("le verger doit avoir 7 arbres")
	}
	if b := f.Station("fleurs").Body; b.X < s.Body.X+s.Body.W {
		t.Fatal("le champ de fleurs chevauche le mûrier")
	}
	for _, id := range []string{"cremerie", "glacier", "patisserie", "palais"} {
		p := g.Place(id)
		p.Owned = true
		for _, st := range p.Stations {
			if st.Kind == Machine && st.Item != Mure {
				for _, in := range st.Inputs {
					if in == Mure {
						st.Built = true
					}
				}
			}
		}
		if p.pallet(Mure) == nil {
			t.Errorf("%s : pas de palette pour les mûres", id)
		}
		ok := false
		for _, q := range f.Stations {
			if q.Kind == Dock && q.To == id && g.dockAccepts(q, Mure) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s : aucun quai de la ferme n'y porte les mûres", id)
		}
	}
}
