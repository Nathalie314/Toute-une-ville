package sim

import "testing"

// TestHotel : l'hôtel tout équipé (réserve et buffets pleins, comme par la camionnette) meuble ses chambres, fait
// le ménage, reçoit ses clients et gagne de l'argent ; on mesure ce qu'il rapporte.
func TestHotel(t *testing.T) {
	g := NewGame()
	g.HotShowcase(1)
	p := g.Place("hotel")
	ready, furn := 0, 0
	for n := 0; n < HotRooms; n++ {
		if l, _ := p.HotFurn(n, HfLit); l > 0 {
			furn++
		}
		if s := p.HotState(n); s == HrReady || s == HrBusy {
			ready++
		}
	}
	if furn < 12 {
		t.Errorf("seulement %d chambres meublées après 4 minutes", furn)
	}
	var money0 float64
	var served0 int
	for i := 0; i < 30*1800; i++ {
		if i == 30*1200 {
			money0, served0 = g.Money, p.Served
		}
		for _, it := range HotReserve {
			if p.HotStock(it) < 5 {
				p.addStock(it, 5)
			}
		}
		for k, it := range HotBreakfast {
			if p.HotHasBuffet(k) && p.HotStock(it) < 5 {
				p.addStock(it, 5)
			}
		}
		p.step(1.0/30, false)
	}
	if p.Served == served0 {
		t.Fatalf("aucun client servi (chambres prêtes ou occupées : %d)", ready)
	}
	t.Logf("tout équipé : %.3g €/s, %d nuits en 10 min, réputation %.2f, %d pourboires, %d meubles montés, %d chambres faites",
		(g.Money-money0)/600, p.Served-served0, p.Rep, g.Levels["hotel.pourboires"], g.Levels["hotel.meubles_montes"], g.Levels["hotel.chambres_faites"])
	m := NewGame()
	m.MeubShowcase(1)
	mp := m.Place("meubles")
	m0 := m.Money
	for i := 0; i < 30*600; i++ {
		for _, s := range mp.Stations {
			if s.Kind == Pallet {
				s.Pile = s.PileMax
			}
		}
		mp.step(1.0/30, false)
	}
	t.Logf("magasin de meubles tout équipé : %.3g €/s", (m.Money-m0)/600)
}

// TestHotelDebut : tout juste acheté, avec trois chambres, un homme à tout faire et un agent : la première chambre
// se meuble et reçoit un client.
func TestHotelDebut(t *testing.T) {
	g := NewGame()
	g.HotShowcase(3)
	p := g.Place("hotel")
	for i := 0; i < 30*120; i++ {
		p.step(1.0/30, false)
	}
	if p.Served == 0 {
		t.Errorf("aucun client servi en 6 minutes (chambre 1 : %d)", p.HotState(0))
	}
}
