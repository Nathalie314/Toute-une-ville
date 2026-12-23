package sim

import "testing"

// L'aéroport : le dernier lieu de la rangée du haut ; rien n'est offert ; tout équipé, les avions décollent,
// les passagers paient leur billet, passent la sûreté (quelques saisies), achètent au drugstore, et des
// touristes vont à l'hôtel.
func TestAeroport(t *testing.T) {
	g := NewGame()
	p := g.Place("aeroport")
	if p == nil {
		t.Fatal("pas d'aéroport")
	}
	top := TopRow()
	if top[len(top)-1] != "aeroport" {
		t.Fatal("l'aéroport n'est pas le dernier lieu de la rangée du haut")
	}
	if !p.EarnsMoney() {
		t.Fatal("l'aéroport doit apparaître au tableau des gains")
	}
	for _, u := range p.Unlocks {
		if u.Done {
			t.Fatalf("%s est offert", u.ID)
		}
	}
	for _, it := range AirShop {
		if g.AirSupplier(it) == "" {
			t.Fatalf("%s : pas de fournisseur", Items[it].Name)
		}
	}
	if g.HotZones("aeroport") != 0 {
		t.Fatal("zones chaudes avant l'achat")
	}
	g.HotShowcase(1)
	g.AirShowcase(1)
	if g.HotZones("aeroport") != AirGates {
		t.Fatalf("zones chaudes : %d", g.HotZones("aeroport"))
	}
	m0, hot := g.Money, 0.0
	const secs = 900
	for i := 0; i < 30*secs; i++ {
		if i%600 == 0 {
			for _, it := range AirShop {
				p.airAddStock(it, p.AirStockMax())
			}
		}
		if i == 30*300 {
			m0, hot = g.Money, 0
		}
		p.step(1.0/30, true)
		h0 := g.Money
		g.Place("hotel").step(1.0/30, false)
		hot += g.Money - h0
	}
	lv := func(k string) int { return g.Levels["aeroport."+k] }
	t.Logf("vols %d, passagers %d, enregistrés %d, saisies %d, achats %d, touristes %d, en cours %d", lv("vols"), lv("passagers"), p.Served, lv("saisies"), lv("achats"), lv("touristes"), len(p.Air.Pax))
	t.Logf("gains : %.3g /s (et l'hôtel %.3g /s)", (g.Money-m0-hot)/(secs-300), hot/(secs-300))
	if lv("vols") < 20 || lv("passagers") < 500 {
		t.Errorf("trop peu de vols (%d) ou de passagers (%d)", lv("vols"), lv("passagers"))
	}
	if lv("saisies") == 0 || lv("achats") == 0 || lv("touristes") == 0 {
		t.Error("pas de saisie, d'achat au drugstore ou de touriste")
	}
	for k := 0; k < AirGates; k++ {
		if p.AirCap(k) != 100 {
			t.Errorf("porte %d : %d places", k+1, p.AirCap(k))
		}
	}
}
