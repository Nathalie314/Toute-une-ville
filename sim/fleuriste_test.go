package sim

import "testing"

// TestFleuriste (18/12) : un fleuriste tout équipé fait des bouquets (les jardiniers rangent les fleurs
// dans la chambre froide, les fleuristes composent et garnissent les vitrines) et des clients les achètent.
func TestFleuriste(t *testing.T) {
	g := NewGame()
	p := g.Place("fleuriste")
	if p == nil || PriceRank("fleuriste") != PriceRank("japon")+1 {
		t.Fatal("le fleuriste vient juste après le restaurant japonais")
	}
	if g.farm().Station("reserve_fleurs") != nil {
		t.Fatal("la réserve de fleurs de la ferme a disparu")
	}
	g.FleurShowcase(1)
	g.Cur = p
	for i := 0; i < 30*600; i++ {
		g.Step(1.0 / 30)
	}
	made, stocked := 0, 0
	for _, it := range FleurSold {
		made += g.Stats.Made[Items[it].Name]
	}
	for _, s := range p.Stations {
		if s.Kind == Shelf {
			stocked += s.Stock
		}
	}
	t.Logf("bouquets faits : %d, en vitrine : %d, clients servis : %d", made, stocked, p.Served)
	if made < 50 || p.Served < 5 {
		t.Fatalf("le fleuriste ne tourne pas : %d bouquets, %d clients", made, p.Served)
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && !s.IsCasier() && g.Stats.Made[Items[s.Item].Name] == 0 {
			t.Errorf("la table « %s » n'a rien fait", s.Name)
		}
	}
}
