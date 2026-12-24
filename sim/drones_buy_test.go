package sim

import "testing"

// TestDronesToujoursAchetables : (18/12, demande) le drone d'un étal s'achète dès que l'étal existe,
// même si aucun lieu ne veut encore son produit et que son rayon du supermarché n'est pas ouvert ;
// à la mine, même sans la bijouterie.
func TestDronesToujoursAchetables(t *testing.T) {
	g := NewGame()
	g.Money = 1e15
	n := 0
	for _, p := range g.Places {
		if !p.hasDrones() {
			continue
		}
		p.Owned = true
		for _, s := range p.Stations {
			if s.Kind != Shelf {
				continue
			}
			s.Built = true
			if !p.dockEver(s) {
				continue // (31/12 : un produit qu'aucun quai n'emportera jamais n'a pas de drone)
			}
			key := p.key(droneKey(s.Item))
			n++
			if !g.droneBuyable(key) {
				t.Errorf("%s : le drone de %s ne s'achète pas", p.ID, Items[s.Item].Name)
			}
			for _, sp := range p.Spots {
				if sp.Shelf == s && !p.SpotVisible(sp) {
					t.Errorf("%s : la case du drone de %s n'est pas proposée", p.ID, Items[s.Item].Name)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("aucun drone trouvé")
	}
	m := g.Place("mine")
	m.Owned = true
	for i := range MineOres {
		if !MineHasDrone(i) {
			continue
		}
		if st := m.Station(MineOres[i].Mach); st != nil {
			st.Built = true
		}
		for _, sp := range m.Spots {
			if sp.ID == MineDroneKey(i) && !m.SpotVisible(sp) {
				t.Errorf("mine : le drone de %s n'est pas proposé sans la bijouterie", MineOres[i].ID)
			}
		}
	}
}
