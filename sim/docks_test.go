package sim

import "testing"

// TestCremerieDocks : la crèmerie livre sa crème au glacier, son beurre à la boulangerie… (15/12 : la liste
// de ses quais avait glissé dans un commentaire, plus aucune crème n'arrivait au glacier).
func TestCremerieDocks(t *testing.T) {
	g := NewGame()
	for _, to := range []string{"super", "boulangerie", "glacier", "patisserie", "creperie", "pizzeria", "palais", "japon"} {
		ok := false
		for _, s := range g.Place("cremerie").Stations {
			if s.Kind == Dock && s.To == to {
				ok = true
			}
		}
		if !ok {
			t.Errorf("la crèmerie n'a pas de quai vers %s", to)
		}
	}
}
