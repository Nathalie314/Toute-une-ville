package sim

import "testing"

// Le facteur épidémiologique : le nombre de lieux du haut à l'ouverture du parc, +1 par lieu ouvert
// ensuite, −0,1 par patient guéri, jamais sous 0,1.
func TestEpidFacteur(t *testing.T) {
	g := NewGame()
	if g.EpidActive() || g.EpidWeight("cremerie") != 0 {
		t.Fatal("pas d'épidémie avant le parc d'attractions")
	}
	for _, id := range TopRow() {
		if PriceRank(id) <= PriceRank("parc") { // (25/12 : l'huilerie passe avant le parc : il est 15e)
			g.Place(id).Owned = true
		}
	}
	g.Step(1.0 / 30)
	if f := g.EpidFactor(); f != 17 { // (30/12 : la fabrique de pâtes passe avant le parc ; 25/12 : la saucière aussi : il est 17e)
		t.Fatalf("facteur à l'ouverture du parc : %v, attendu 17", f)
	}
	if h := g.Place("hopital"); !h.Owned {
		t.Fatal("l'hôpital s'ouvre avec le parc")
	}
	g.Place("pharma").Owned = true
	g.Step(1.0 / 30)
	if f := g.EpidFactor(); f != 18 {
		t.Fatalf("facteur après la pharmacie : %v, attendu 18", f)
	}
	g.epidCured()
	if f := g.EpidFactor(); f != 17.9 {
		t.Fatalf("facteur après un patient guéri : %v, attendu 17,9", f)
	}
	for i := 0; i < 400; i++ {
		g.epidCured()
	}
	if f := g.EpidFactor(); f != 0.1 {
		t.Fatalf("facteur plancher : %v, attendu 0,1", f)
	}
	if g.EpidWeight("mine") != 0 || g.EpidWeight("hopital") != 0 {
		t.Fatal("ni la mine ni l'hôpital n'ont d'épidémie")
	}
}

// Une épidémie ferme le lieu 5 minutes, puis il rouvre.
func TestEpidFerme(t *testing.T) {
	g := NewGame()
	g.Place("parc").Owned = true
	g.StartEpid("ferme")
	if !g.EpidAt("ferme") || !g.Place("ferme").robbed() {
		t.Fatal("l'épidémie ferme le lieu")
	}
	for i := 0; i < 30*int(EpidTime+2); i++ {
		g.Step(1.0 / 30)
		if g.Theft != nil && !g.Theft.Epid {
			break
		}
	}
	if g.EpidAt("ferme") {
		t.Fatal("au bout de 5 minutes, le lieu rouvre")
	}
}

// Un hôpital équipé soigne : des patients guérissent, le facteur baisse.
func TestHopitalSoigne(t *testing.T) {
	g := NewGame()
	for _, id := range TopRow() {
		if PriceRank(id) <= PriceRank("parc") {
			g.Place(id).Owned = true
		}
	}
	g.Step(1.0 / 30)
	f0 := g.EpidFactor()
	g.HopShowcase(1)
	if g.HopCured() == 0 {
		t.Fatal("aucun patient guéri en 15 minutes")
	}
	if g.EpidFactor() >= f0 {
		t.Fatalf("le facteur aurait dû baisser : %v → %v", f0, g.EpidFactor())
	}
	if c := g.HopChance(6, 6); c != 1 {
		t.Fatalf("tout rempli : %v, attendu 100 %%", c)
	}
	if c := g.HopChance(0, 3); c != 0.1 {
		t.Fatalf("rien de rempli : %v, attendu 10 %%", c)
	}
}

// (16/12, demande) La salle de pause : le personnel sans travail va s'y asseoir.
func TestHopitalPause(t *testing.T) {
	g := NewGame()
	g.HopShowcase(1)
	p := g.Place("hopital")
	p.Hop.force = 1
	for i := 0; i < 30*120; i++ {
		p.step(1.0/30, false)
	}
	men, inf, med, sal := 0, 0, 0, 0
	for _, c := range p.Hop.Cleaners {
		if c.Resting() {
			men++
		}
	}
	for _, x := range p.Hop.Nurses {
		if x.Resting() {
			inf++
		}
	}
	for _, r := range p.Hop.Rooms {
		if r.Staff != nil && r.Staff.Resting() {
			if r.Kind == "bureau" {
				med++
				if r.Staff.rest.room != "med" {
					t.Fatalf("un médecin en pause en %q", r.Staff.rest.room)
				}
			} else {
				sal++
				if r.Staff.rest.room != "pause" {
					t.Fatalf("un employé en pause en %q", r.Staff.rest.room)
				}
			}
		}
	}
	t.Logf("ménage %d, infirmiers %d, médecins %d, salles %d", men, inf, med, sal)
	if men == 0 || med == 0 || inf+sal == 0 || inf+sal > HopPauseN("pause") || med > HopPauseN("med") {
		t.Fatalf("en pause : ménage %d, infirmiers %d, médecins %d, salles %d", men, inf, med, sal)
	}
}

// (18/12, demande) Les chambres : entre ses examens, le patient y attend ; la chambre est nettoyée après lui.
func TestHopitalChambres(t *testing.T) {
	g := NewGame()
	g.HopShowcase(1)
	p := g.Place("hopital")
	inBed, cleaned := 0, 0
	for i := 0; i < 30*600; i++ {
		p.step(1.0/30, false)
		for _, c := range p.Hop.Patients {
			if c.Bed != nil && c.State == HpChair && c.Pos.Dist(c.Bed.Pos) < 1 {
				inBed++
			}
		}
		for _, c := range p.Hop.Cleaners {
			if c.Cleaning() && c.room != nil && c.room.Kind == "chambre" {
				cleaned++
			}
		}
	}
	if inBed == 0 || cleaned == 0 {
		t.Fatalf("patients en chambre %d, chambres nettoyées %d", inBed, cleaned)
	}
	for n := 2; n <= HopChambreN; n++ {
		if hopChamCost(n) <= hopChamCost(n-1) {
			t.Fatalf("la chambre %d ne coûte pas plus que la %d", n, n-1)
		}
	}
}

// TestHopitalRepas : (18/12, demande) un patient qui va attendre longtemps dans sa chambre reçoit un
// plateau repas ; il le mange, et le ménage l'emporte avec le reste.
func TestHopitalRepas(t *testing.T) {
	g := NewGame()
	g.HopShowcase(1)
	p := g.Place("hopital")
	served, eaten, carried := 0, 0, 0
	var prev [64]int
	for i := 0; i < 30*900; i++ {
		p.step(1.0/30, false)
		for k, r := range p.Hop.Rooms {
			if r.Kind != "chambre" || k >= len(prev) {
				continue
			}
			if r.Tray == 1 && prev[k] == 0 {
				served++
			}
			if r.Tray == 2 && prev[k] == 1 {
				eaten++
			}
			prev[k] = r.Tray
		}
		for _, n := range p.Hop.Nurses {
			if n.Tray {
				carried++
			}
		}
	}
	t.Logf("plateaux servis %d, mangés %d", served, eaten)
	if served == 0 || eaten == 0 || carried == 0 {
		t.Fatalf("plateaux servis %d, mangés %d, portés %d", served, eaten, carried)
	}
}
