package sim

import "testing"

// TestSylvi : le sylviculteur tout équipé abat, range, fabrique et vend ses neuf bois de chauffage ; on
// mesure ce qu'il rapporte (environ deux fois le restaurant de la mer, 2,4 × 10⁹ €/s).
func TestSylvi(t *testing.T) {
	g := NewGame()
	g.SylShowcase(1)
	p := g.Place("sylvi")
	g.Cur = p
	money0 := 0.0
	for i := 0; i < 30*900; i++ {
		if i == 30*300 {
			money0 = g.Money
		}
		g.Step(1.0 / 30)
	}
	for _, it := range SylSold {
		if g.Stats.Made[Items[it].Name] < 1 {
			t.Errorf("%s : jamais fabriqué", Items[it].Name)
		}
	}
	if p.Served < 50 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	t.Logf("tout équipé : %.3g €/s, %d clients", (g.Money-money0)/600, p.Served)
}
