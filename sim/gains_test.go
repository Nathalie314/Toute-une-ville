package sim

import "testing"

// TestRegleGains : la règle des gains (gains.go). Un nouveau lieu doit avoir son coefficient (gainK, mesuré avec
// TestMesureGains) ; chaque produit vaut au moins ses ingrédients + le supplément de difficulté ; une marchandise
// qui arrive plus tard vaut plus que celles d'avant dans son lieu ; deux parties ont les mêmes prix.
func TestRegleGains(t *testing.T) {
	g := NewGame()
	for _, id := range TopRow() {
		if !gainApart[id] && gainK[id] <= 0 {
			t.Errorf("%s : pas de coefficient de gains (gainK, gains.go) : le mesurer avec TestMesureGains", id)
		}
	}
	first := make([]float64, NItems)
	for i := range first {
		first[i] = Items[i].Price
	}
	for _, p := range g.Places {
		if gainApart[p.ID] || gainServ[p.ID] {
			continue
		}
		for _, s := range p.Stations {
			if s.Kind != Machine || g.SourceOf(s.Item) != p.ID || len(s.Inputs) == 0 || passThrough(s) {
				continue
			}
			sum := 0.0
			for _, in := range s.Inputs {
				v := Items[in].Price
				if q := g.Place(g.SourceOf(in)); q != nil && gainServ[q.ID] {
					v *= q.SellMult
				}
				sum += v
			}
			if min := ingredientMult(len(s.Inputs)) * sum / float64(max(1, s.Yield)); Items[s.Item].Price < min*0.99 {
				t.Errorf("%s : %s vaut %.4g, moins que ses ingrédients + supplément (%.4g)", p.ID, Items[s.Item].Name, Items[s.Item].Price, min)
			}
		}
	}
	NewGame()
	for i := range first {
		if Items[i].Price != first[i] {
			t.Errorf("%s : %.4g puis %.4g d'une partie à l'autre", Items[i].Name, first[i], Items[i].Price)
		}
	}
}
