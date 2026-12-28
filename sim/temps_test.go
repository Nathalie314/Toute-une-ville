package sim

import (
	"math"
	"testing"
)

// TestRegleTemps : (28/12/2026) la règle des temps : dans un lieu, le temps ne dépend que de la complexité de la
// recette (ses ingrédients, chacun 1 plus un tiers par transformation). Sa remarque : les fromages de chèvre et de
// brebis avançaient moins vite que les autres.
func TestRegleTemps(t *testing.T) {
	g := NewGame()
	cr := g.Place("cremerie")
	for _, id := range []string{"fromage_chevre", "fromage_brebis", "yaourt_brebis", "fromage"} {
		if a, b := cr.Station(id).Time, cr.Station("fromage_blanc").Time; a != b {
			t.Errorf("crèmerie : %s %v s, fromage blanc %v s", id, a, b)
		}
	}
	el := g.Place("elevage")
	memo := map[Item]int{}
	for _, p := range g.Places {
		for _, a := range p.Stations {
			if timeRuleSkip(p, a) {
				continue
			}
			ca := g.recipeComplexity(a, memo)
			for _, b := range p.Stations {
				if timeRuleSkip(p, b) {
					continue
				}
				cb := g.recipeComplexity(b, memo)
				if cb > ca+1e-9 && b.Time < a.Time {
					t.Errorf("%s : %s (%.2f) %v s, %s (%.2f) %v s", p.ID, a.Name, ca, a.Time, b.Name, cb, b.Time)
				}
				if math.Abs(cb-ca) < 1e-9 && b.Time != a.Time {
					t.Errorf("%s : %s et %s, même complexité, %v s et %v s", p.ID, a.Name, b.Name, a.Time, b.Time)
				}
			}
		}
	}
	_ = el
}
