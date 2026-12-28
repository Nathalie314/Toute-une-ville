package sim

import (
	"encoding/json"
	"testing"
)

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
	if top[len(top)-4] != "aeroport" || top[len(top)-3] != "animalerie" || top[len(top)-2] != "veto" || top[len(top)-1] != "cirque" { // (31/12 : l'animalerie, la clinique vétérinaire, puis le cirque viennent après)
		t.Fatal("l'aéroport n'est pas suivi de l'animalerie, de la clinique vétérinaire et du cirque")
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

// TestAeroportPannes : des comptoirs, portiques et passerelles tombent en panne ; les réparateurs les réparent et les
// avions continuent de partir. Sans réparateur, une panne reste.
func TestAeroportPannes(t *testing.T) {
	g := NewGame()
	g.AirShowcase(1)
	p := g.Place("aeroport")
	n, seen := 0, map[int]bool{}
	for i := 0; i < 30*3600*2; i++ {
		if len(p.Air.Breaks) > n {
			seen[p.Air.Breaks[len(p.Air.Breaks)-1].Kind] = true
		}
		n = len(p.Air.Breaks)
		for _, b := range p.Air.Breaks {
			if b.Kind == AirBrDesk && len(p.Air.deskQ[b.K]) > 0 && p.airPickDesk() != b.K {
				t.Fatalf("comptoir %d en panne, et une file devant", b.K+1)
			}
		}
		p.step(1.0/30, true)
	}
	rep, vols := g.Levels["aeroport.reparations"], g.Levels["aeroport.vols"]
	t.Logf("2 h : %d réparations (sortes %v), %d vols, %d pannes en cours", rep, seen, vols, len(p.Air.Breaks))
	if rep < 5 || vols < 200 || len(seen) < 2 {
		t.Fatalf("réparations %d, vols %d, sortes %v", rep, vols, seen)
	}
	// sans réparateur
	g.Levels[p.key("reparateurs")] = 0
	p.Air.Fixers = nil
	p.Air.Breaks = []*AirBreak{{Kind: AirBrScan, K: 2}}
	for i := 0; i < 30*600; i++ {
		p.step(1.0/30, true)
	}
	if !p.AirBroken(AirBrScan, 2) {
		t.Fatal("sans réparateur, le portique 3 a été réparé")
	}
}

// TestAeroportSauvegarde : on quitte, on revient une heure plus tard : l'aéroport est comme on l'a laissé (les
// passagers à leur place, dans leurs files, les avions, la panne et son réparateur), puis il repart.
func TestAeroportSauvegarde(t *testing.T) {
	g := NewGame()
	g.AirShowcase(1)
	p := g.Place("aeroport")
	for i := 0; i < 30*300; i++ {
		p.step(1.0/30, true)
	}
	p.Air.Breaks = append(p.Air.Breaks, &AirBreak{Kind: AirBrDesk, K: 4, Fix: 120})
	s := g.Snapshot(1000)
	b, err := json.Marshal(struct {
		Jeu *Save `json:"jeu"`
	}{s})
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Jeu *Save `json:"jeu"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame()
	g2.Restore(f.Jeu, 1000+3600)
	q := g2.Place("aeroport")
	a, a2 := p.Air, q.Air
	alive := 0
	for _, c := range a.Pax {
		if c.State != apGone {
			alive++
		}
	}
	if len(a2.Pax) != alive || alive < 50 {
		t.Fatalf("passagers : %d avant, %d après", alive, len(a2.Pax))
	}
	for i, c := range a2.Pax {
		if c.A.Pos != a.Pax[i].A.Pos || c.State != a.Pax[i].State {
			t.Fatalf("passager %d : %v %d → %v %d", i, a.Pax[i].A.Pos, a.Pax[i].State, c.A.Pos, c.State)
		}
	}
	for k := 0; k < AirDesks; k++ {
		if len(a.deskQ[k]) != len(a2.deskQ[k]) {
			t.Fatalf("file du comptoir %d : %d → %d", k+1, len(a.deskQ[k]), len(a2.deskQ[k]))
		}
	}
	for k := 0; k < AirGates; k++ {
		if *a.Planes[k] != *a2.Planes[k] {
			t.Fatalf("avion %d : %+v → %+v", k+1, *a.Planes[k], *a2.Planes[k])
		}
	}
	if len(a2.Breaks) != len(a.Breaks) || !q.AirBroken(AirBrDesk, 4) || len(a2.Fixers) != len(a.Fixers) {
		t.Fatalf("pannes %d → %d, réparateurs %d → %d", len(a.Breaks), len(a2.Breaks), len(a.Fixers), len(a2.Fixers))
	}
	if g2.Levels["aeroport.vols"] != g.Levels["aeroport.vols"] {
		t.Fatalf("des vols hors ligne : %d → %d", g.Levels["aeroport.vols"], g2.Levels["aeroport.vols"])
	}
	v0 := g2.Levels["aeroport.vols"]
	for i := 0; i < 30*300; i++ {
		q.step(1.0/30, true)
	}
	t.Logf("%d passagers retrouvés, %d vols de plus après le retour", alive, g2.Levels["aeroport.vols"]-v0)
	if g2.Levels["aeroport.vols"]-v0 < 6 { // (28/12 : de 9 à 12 vols selon le hasard ; il faut seulement qu'il reparte)
		t.Fatal("l'aéroport ne repart pas après le chargement")
	}
}
