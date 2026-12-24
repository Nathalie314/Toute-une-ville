package sim

import "testing"

// Le premier arrivé à la caisse passe en premier, même s'il est entré plus tard à la ferme.
func TestQueueOrder(t *testing.T) {
	g := NewGame()
	p := g.farm()
	reg := p.Register()
	a := &Customer{State: cShop, idx: 1, Wants: []Want{{It: Ble, N: 1, Got: 0}}, Pos: V{500, 1300}} // n'a rien : part
	b := &Customer{State: cShop, idx: 1, Wants: []Want{{It: Ble, N: 1, Got: 1}}, Pos: reg.QueueHead}
	p.Customers = []*Customer{a, b}
	p.customerStep(b, 0.01) // b arrive à la caisse
	c := &Customer{State: cShop, idx: 1, Wants: []Want{{It: Ble, N: 1, Got: 1}}, Pos: V{1500, 1300}}
	p.Customers = append([]*Customer{c}, p.Customers...) // c est entré avant tout le monde à la ferme
	p.customerStep(c, 0.01)                              // mais arrive à la caisse après b
	p.customerStep(b, 0.01)
	p.customerStep(c, 0.01)
	if b.slot != 0 || c.slot != 1 {
		t.Fatalf("ordre de passage : b=%d c=%d", b.slot, c.slot)
	}
}

// Au supermarché, devant un rayon au cadenas (plus personne ne fabrique le produit), le client lit la pancarte
// et passe à la suite sans attendre ; devant un rayon simplement vide, il attend.
func TestRayonCadenas(t *testing.T) {
	g := NewGame()
	sp := g.Place("super")
	sp.Owned = true
	var s *Station
	for _, st := range sp.Stations {
		if st.Kind == Shelf && len(st.ID) > 6 && st.ID[:6] == "rayon_" && st.Item != Ble {
			if from, _, _ := g.rayonSource(st.Item); from == nil {
				s = st
				break
			}
		}
	}
	if s == nil {
		t.Skip("aucun rayon sans fabricant")
	}
	s.Built, s.Stock = true, 0
	c := &Customer{State: cShop, Wants: []Want{{It: s.Item, N: 2}, {It: s.Item, N: 1}}, Pos: s.Spot}
	sp.Customers = []*Customer{c}
	for i := 0; i < 30*3 && c.idx == 0; i++ {
		sp.customerStep(c, 1.0/30)
	}
	if c.idx == 0 {
		t.Fatalf("il attend devant le rayon au cadenas (%.1f s)", c.Wait)
	}
	if !g.rayonLocked(s) {
		t.Fatal("rayon pas au cadenas")
	}
}
