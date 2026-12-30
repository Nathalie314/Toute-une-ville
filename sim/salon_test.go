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

// TestSalonRobotCommande : le robot nettoie les postes (les coiffeurs ne nettoient plus) ; un
// mariage (zone des hommes seule) arrive, ses clients sont coiffés et la commande est livrée.
func TestSalonRobotCommande(t *testing.T) {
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
	for _, id := range []string{"bac_hommes_1", "bac_hommes_2", "poste_hommes_1", "poste_hommes_2", "poste_hommes_3", "robot_hommes"} {
		buy(id)
	}
	for j := 1; j <= len(SalShelfItems(0)); j++ {
		buy("etagere_hommes_" + itoa(j))
	}
	for c := 2; c <= 10; c++ {
		g.Levels[p.key("coupe_hommes_"+itoa(c))] = 1
	}
	g.Levels[p.key(teamKey("hommes"))] = 6
	// des objets tout de suite
	for _, sh := range p.Salon.Zones[0].Shelves {
		sh.Stock = sh.StockMax
	}
	o := g.salonOrder()
	if o == nil || o.Who != WhoMariage {
		t.Fatal("sans école ni zone d'enfants, la commande du salon est un mariage")
	}
	for _, l := range o.Lines {
		if z, _ := SalCmdCut(l.Coupe); z != 0 {
			t.Fatal("mariage sans la zone des femmes : seulement des hommes")
		}
	}
	o.Gift = giftOf(o.Who)
	g.Order = o
	g.orderT = 1e9
	cleaned := false
	for i := 0; i < 30*60*40 && g.Order == o; i++ {
		g.Step(1.0 / 30)
		for _, w := range p.Salon.Zones[0].Staff {
			if w.Task == 4 {
				t.Fatal("un coiffeur nettoie alors que la zone a son robot")
			}
		}
		if p.Salon.Zones[0].Robot.Cleaning {
			cleaned = true
		}
	}
	if !cleaned {
		t.Fatal("le robot n'a jamais nettoyé")
	}
	if g.Order == o {
		got, n := 0, 0
		for _, l := range o.Lines {
			got, n = got+l.Got, n+l.N
		}
		t.Fatalf("mariage pas livré en 40 minutes (%d/%d)", got, n)
	}
	if g.Levels[p.key("mariages")] != 1 {
		t.Fatal("mariage pas compté")
	}
}

// TestSalCutPrix : (26/12) les formations valent de 1 h à 3 h des points d'école, fixés à l'achat de la zone.
func TestSalCutPrix(t *testing.T) {
	g := NewGame()
	p := g.Place("salon")
	p.Owned = true
	g.Levels["salon.tarif_fixe_hommes"] = 1
	g.Levels["salon.tarif_hommes_marketing"] = 100
	g.Levels["salon.tarif_hommes_formation"] = 300
	p.salPrice(0)
	if c := p.upgrade(p.key("coupe_hommes_2")).Costs[0]; c != 100 {
		t.Fatalf("2e coupe : %v (1 h : 100)", c)
	}
	if c := p.upgrade(p.key("coupe_hommes_10")).Costs[0]; c != 900 {
		t.Fatalf("dernière coupe : %v (3 h : 900)", c)
	}
	if c := p.upgrade(p.key("coupe_femmes_2")).Costs[0]; c != 30 {
		t.Fatalf("zone pas achetée : %v (prix plancher)", c)
	}
}

// TestSalonComptoir : (30/12, sa remarque) les clients contournent le comptoir de la caisse, ils ne le traversent pas.
func TestSalonComptoir(t *testing.T) {
	g := NewGame()
	p := g.Place("salon")
	p.Owned = true
	for _, id := range []string{"bac_hommes_1", "bac_hommes_2", "poste_hommes_1", "poste_hommes_2"} {
		p.complete(p.unlock(id))
	}
	g.Levels[p.key(teamKey("hommes"))] = 3
	g.Levels[p.key("etoiles_hommes")] = 5
	r := SalRegBody(0)
	r = Rect{r.X + 5, r.Y + 5, r.W - 10, r.H - 10}
	in, paid := 0, 0
	for i := 0; i < 30*60*10; i++ {
		g.Step(1.0 / 30)
		for _, c := range p.Salon.Zones[0].Clients {
			if r.Has(c.Pos) {
				in++
			}
		}
	}
	paid = g.Levels[p.key("clients_hommes")]
	if paid < 5 {
		t.Fatalf("seulement %d clients ont payé", paid)
	}
	if in > 0 {
		t.Fatalf("des clients dans le comptoir (%d images)", in)
	}
}
