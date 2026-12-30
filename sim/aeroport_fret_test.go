package sim

import "testing"

// Le fret : un client négocié (points du collège), relié à un avion ; l'avion emporte le surplus (un rayon plein),
// décolle plein, et la marchandise est payée à son lieu au prix normal ; changer de client perd la cargaison.
func TestFret(t *testing.T) {
	g := NewGame()
	p := g.Place("aeroport")
	if len(g.FretClients()) < 500 {
		t.Fatalf("seulement %d clients", len(g.FretClients()))
	}
	for _, c := range g.FretClients() {
		if c.City == "" || g.SourceOf(c.It) != c.Place {
			t.Fatalf("%s : client mal fait", Items[c.It].Name)
		}
	}
	g.AirShowcase(1)
	if !p.FretOpen() || p.FretLoaders() != FretPlanes {
		t.Fatal("zone du fret pas équipée")
	}
	// une marchandise de ma ferme, sur un rayon
	var sh *Station
	for _, s := range g.Place("ferme").Stations {
		if s.Kind == Shelf && s.Built && s.StockMax > 0 {
			if _, ok := g.FretClientFor(s.Item); ok {
				sh = s
				break
			}
		}
	}
	if sh == nil {
		t.Fatal("pas de rayon à la ferme")
	}
	it := sh.Item
	if g.FretSetClient(0, it) {
		t.Fatal("client pas négocié accepté")
	}
	g.Levels["pts.marketing"] = FretClientCost(it)
	if !g.FretBuyClient(it) || g.Levels["pts.marketing"] != 0 || !p.FretClientOwned(it) {
		t.Fatal("négociation")
	}
	if !g.FretSetClient(0, it) {
		t.Fatal("affectation")
	}
	// rayon pas plein : rien ne part
	sh.Stock = sh.StockMax - 1
	for i := 0; i < 60; i++ {
		p.fretStep(0.5, false)
	}
	if p.Air.Fret[0].Load != 0 {
		t.Fatal("chargé alors que le rayon n'était pas plein")
	}
	m0, cap := g.Money, p.Air.Fret[0].Cap
	for i := 0; i < 400 && p.Air.Fret[0].State == frPark; i++ {
		sh.Stock = sh.StockMax
		p.fretStep(0.5, false)
	}
	if p.Air.Fret[0].State != frOut || g.Levels["aeroport.vols_fret"] != 1 {
		t.Fatalf("l'avion n'est pas parti (état %d, %d/%d)", p.Air.Fret[0].State, p.Air.Fret[0].Load, cap)
	}
	if g.Money <= m0 {
		t.Fatal("pas payé")
	}
	// il revient
	for i := 0; i < 2000 && p.Air.Fret[0].State != frPark; i++ {
		p.fretStep(0.5, false)
	}
	if p.Air.Fret[0].State != frPark || p.Air.Fret[0].Load != 0 {
		t.Fatal("pas revenu")
	}
	// changer de client : la cargaison est perdue
	for i := 0; i < 6; i++ {
		sh.Stock = sh.StockMax
		p.fretStep(1, false)
	}
	if p.FretLost(0) == 0 {
		t.Fatal("rien de chargé")
	}
	if !g.FretSetClient(0, -1) || p.Air.Fret[0].Load != 0 {
		t.Fatal("cargaison pas perdue")
	}
	if !p.FretClientOwned(it) {
		t.Fatal("le client doit rester négocié")
	}
}

// Le tapis des bagages : les passagers qui arrivent y prennent leur valise avant de sortir.
func TestAirBagages(t *testing.T) {
	g := NewGame()
	g.AirShowcase(1)
	p := g.Place("aeroport")
	claim, out := 0, 0
	for i := 0; i < 30*240; i++ {
		p.stepAeroport(1.0/30, false)
		for _, c := range p.Air.Pax {
			if !c.Arrival {
				continue
			}
			switch {
			case c.State == apClaim && c.Bag != 0:
				t.Fatal("une valise avant le tapis")
			case c.State == apClaim && len(c.path) == 0:
				claim++
			case c.State == apOut && c.Bag != 0:
				out++
			}
		}
	}
	if claim == 0 || out == 0 {
		t.Fatalf("tapis des bagages : %d attentes, %d sorties avec valise", claim, out)
	}
}
