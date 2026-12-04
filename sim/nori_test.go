package sim

import "testing"

// La nori : le bassin à algues donne des algues fraîches ; le séchoir (acheté à part) en fait de la
// nori, vendue à l'étal. Sans séchoir, pas de nori.
func TestNori(t *testing.T) {
	g := NewGame()
	p := g.Place("port")
	p.Owned = true
	g.Levels["port.ouvriers"] = 18
	g.Levels["port.cases_crabes"] = 15
	var sech *Unlock
	for _, u := range p.Unlocks {
		if u.ID == "sechoir_nori" {
			sech = u
			continue
		}
		p.complete(u)
	}
	if sech == nil || !p.Visible(sech) {
		t.Fatal("le séchoir ne se propose pas après le bassin à algues")
	}
	p.syncStaff()
	for i := 0; i < 30*300; i++ {
		g.Step(1.0 / 30)
	}
	if g.Stats.Made[Items[Nori].Name] > 0 {
		t.Fatal("de la nori sans séchoir")
	}
	p.complete(sech)
	for i := 0; i < 30*600; i++ {
		g.Step(1.0 / 30)
	}
	if n := g.Stats.Made[Items[Nori].Name]; n == 0 {
		t.Fatal("le séchoir ne fait pas de nori")
	}
	t.Logf("nori faite : %d, à l'étal : %d", g.Stats.Made[Items[Nori].Name], p.Station("etal_"+itoa(int(Nori))).Stock)
}
