package sim

import "testing"

// TestSalon : une zone du salon avec 2 bacs, 2 postes et 3 coiffeurs : les clients arrivent,
// passent au bac, au poste, à la caisse, paient et repartent ; rien ne reste bloqué.
func TestSalon(t *testing.T) {
	g := NewGame()
	p := g.Place("salon")
	p.Owned = true
	if p.SalZoneOpen(1) || !p.SalZoneOpen(0) {
		t.Fatal("seule la zone des hommes est ouverte au départ")
	}
	if n := p.SalStaffMax(0); n != 1 {
		t.Fatalf("employés permis sans bac ni poste : %d (1 attendu : la caisse)", n)
	}
	for _, id := range []string{"bac_hommes_1", "bac_hommes_2", "poste_hommes_1", "poste_hommes_2"} {
		u := p.unlock(id)
		if u == nil || !p.Visible(u) {
			t.Fatalf("%s : pas achetable", id)
		}
		p.complete(u)
	}
	if n := p.SalStaffMax(0); n != 5 {
		t.Fatalf("employés permis : %d (5 attendus)", n)
	}
	g.Levels[p.key(teamKey("hommes"))] = 3
	g.Levels[p.key("etoiles_hommes")] = 5 // (des clients à la fois)
	money := g.Money
	paid, maxIn := 0, 0
	for i := 0; i < 30*60*20; i++ {
		g.Step(1.0 / 30)
		maxIn = max(maxIn, len(p.Salon.Zones[0].Clients))
	}
	paid = g.Levels[p.key("clients_hommes")]
	if paid < 10 {
		t.Fatalf("seulement %d clients ont payé en 20 minutes", paid)
	}
	if g.Money <= money {
		t.Fatal("le salon n'a rien rapporté")
	}
	if maxIn > SalMaxClients[5]+2 {
		t.Fatalf("%d clients à la fois", maxIn)
	}
	// sans objet, 10 % de réussite : les étoiles retombent
	if s := p.SalStars(0); s > 3 {
		t.Fatalf("%d étoiles sans aucun objet", s)
	}
	// les autres zones restent vides
	if len(p.Salon.Zones[1].Clients) > 0 {
		t.Fatal("des clients dans une zone pas achetée")
	}
	t.Logf("%d clients servis, %d étoiles, %.0f gagnés", paid, p.SalStars(0), g.Money-money)
}

// TestSalonObjets : avec les étagères et les formations, les coiffeurs prennent leurs objets,
// les actions réussissent souvent et la zone gagne des étoiles ; un objet manquant reste raté.
func TestSalonObjets(t *testing.T) {
	g := NewGame()
	p := g.Place("salon")
	p.Owned = true
	buy := func(id string) {
		u := p.unlock(id)
		if u == nil || !p.Visible(u) {
			t.Fatalf("%s : pas achetable", id)
		}
		p.complete(u)
	}
	if u := p.unlock("etagere_femmes_1"); u == nil || p.Visible(u) {
		t.Fatal("les étagères d'une zone pas achetée ne se voient pas")
	}
	for _, id := range []string{"bac_hommes_1", "bac_hommes_2", "poste_hommes_1", "poste_hommes_2",
		"etagere_hommes_1", "etagere_hommes_2", "etagere_hommes_3", "etagere_hommes_4", "etagere_hommes_5"} {
		buy(id)
	}
	g.Levels[p.key(teamKey("hommes"))] = 5
	g.Levels[p.key("coupe_hommes_2")] = 1 // la coupe classique (ciseaux)
	if !p.SalKnows(0, 1) || p.SalKnows(0, 2) {
		t.Fatal("formations")
	}
	if _, n := SalCutPts(9); n != 50 {
		t.Fatal("prix de la dernière formation")
	}
	used := 0
	for i := 0; i < 30*60*20; i++ {
		g.Step(1.0 / 30)
		for _, sh := range p.Salon.Zones[0].Shelves {
			if sh.Stock < 0 || sh.Stock > sh.StockMax {
				t.Fatalf("étagère %s : %d", sh.ID, sh.Stock)
			}
		}
		for _, w := range p.Salon.Zones[0].Staff {
			used = max(used, len(w.A.Carry))
		}
	}
	if used == 0 {
		t.Fatal("aucun coiffeur n'a pris d'objet")
	}
	paid := g.Levels[p.key("clients_hommes")]
	if paid < 10 {
		t.Fatalf("seulement %d clients", paid)
	}
	if s := p.SalStars(0); s < 2 {
		t.Fatalf("%d étoiles avec les objets", s)
	}
	t.Logf("%d clients, %d étoiles", paid, p.SalStars(0))
}
