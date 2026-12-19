package sim

import "testing"

// TestBijouterieVol : la bijouterie attire 50 voleurs (45 de plus qu'un autre lieu) ; pendant un vol, ils vident
// les caisses des zones et raflent les bijoux des vitrines ; bijoutiers et vendeurs ne bougent plus.
func TestBijouterieVol(t *testing.T) {
	g := NewGame()
	g.Place("super").Owned = true
	avant := g.Thieves()
	g.BijShowcase(1)
	p := g.Place("bijouterie")
	if d := g.Thieves() - avant; d != BijThieves {
		t.Fatalf("la bijouterie (et sa mine, sans voleurs) apporte %d voleurs, %d attendus", d, BijThieves)
	}
	if len(g.eventGroups("bijouterie")) == 0 {
		t.Fatal("pas de vol possible à la bijouterie")
	}
	g.StartTheft("bijouterie")
	th := g.Theft
	n := len(th.targets)
	for i := 0; i < 30*60*30 && g.Theft != nil; i++ {
		g.stepTheft(1.0 / 30)
		p.step(1.0/30, false)
		if g.Theft != nil {
			for _, s := range p.BijSmiths(0) {
				if s.A.Moving {
					t.Fatal("un bijoutier bouge pendant le vol")
				}
			}
		}
	}
	if len(th.robbed) < n/2 || th.Stolen <= 0 { // (huit zones depuis le 13/12 : le temps du vol ne suffit pas à tout visiter)
		t.Fatalf("%d cibles sur %d visitées, %.3g volés", len(th.robbed), n, th.Stolen)
	}
	for z := range BijZones {
		for k := range BijKinds {
			if v := p.BijVit(z, k); v != nil && v.Stock > BijVitMax {
				t.Fatal("vitrine trop pleine")
			}
		}
	}
	t.Logf("%d cibles (caisses et vitrines), %.3g volés", n, th.Stolen)
}

// TestPerles (19/12) : le parc à huîtres perlières du port donne des perles, rangées dans la réserve de la criée ;
// un drone les porte au camion de la bijouterie, elles arrivent dans la réserve de la zone des perles.
func TestPerles(t *testing.T) {
	g := NewGame()
	g.BijShowcase(1)
	g.Showcase("port")
	port, b := g.Place("port"), g.Place("bijouterie")
	if !port.Station("parc_perles").Built || !port.Station("stock_perles").Built {
		t.Fatal("le parc à huîtres perlières n'est pas acheté")
	}
	z := BijZoneOf("perle")
	if !b.BijZoneOpen(z) || !b.BijHas(z, 9) {
		t.Fatal("la zone des perles n'est pas équipée")
	}
	g.Levels[port.key(droneKey(Perle))] = 1
	made := g.Stats.Made[Items[Perle].Name]
	got := 0
	g.Cur = b
	for i := 0; i < 30*900; i++ {
		g.Step(1.0 / 30)
		if pal := b.Bij.Zones[z].Gem; pal.Pile > got {
			got = pal.Pile
		}
	}
	if g.Stats.Made[Items[Perle].Name] == made {
		t.Error("le parc ne donne pas de perles")
	}
	if got == 0 && g.Stats.Made[Items[BijItem(z, 0)].Name] == 0 {
		t.Error("aucune perle n'arrive à la bijouterie")
	}
}
