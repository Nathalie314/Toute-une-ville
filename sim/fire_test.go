package sim

import (
	"math"
	"testing"
)

// TestIncendie : zones chaudes, prévention, ce que sauvent les camions, le lieu remis à zéro.
func TestIncendie(t *testing.T) {
	g := NewGame()
	b := g.Place("boulangerie")
	b.Owned = true
	g.Enter(b)
	g.Step(1.0 / 30)
	if !g.Place("caserne").Owned {
		t.Fatal("la caserne ne s'ouvre pas avec la boulangerie")
	}
	for _, id := range []string{"four_baguette", "pain_mie", "brioches", "croissants"} {
		for _, u := range b.Unlocks {
			if u.ID == id {
				b.complete(u)
			}
		}
	}
	if n := g.HotZones("boulangerie"); n != 4 {
		t.Fatalf("zones chaudes : %d (4 fours)", n)
	}
	lv := g.Levels
	lv["boulangerie.caissiere"], lv["boulangerie.ouvriers"], lv["boulangerie.etals"] = 1, 2, 3
	b.Station("croissants").Pile = 5
	// la prévention
	lv["pts.ppi"] = 2000
	if !g.SpendPPI("boulangerie", 2000) || g.PPIOf("boulangerie") != PPIMax || g.FireRisk("boulangerie") != 0.1 {
		t.Fatalf("PPI : %d, risque %.2f", g.PPIOf("boulangerie"), g.FireRisk("boulangerie"))
	}
	// deux camions (l'un amélioré) : 3 éléments sauvés : la caissière, les deux ouvriers
	lv["caserne.commandant"], lv["caserne.camion_1"], lv["caserne.pompier_1"], lv["caserne.camion_2"], lv["caserne.pompier_2"] = 1, 1, 1, 1, 1
	lv["pts.ouvrier"] = TruckUpCost
	if !g.BuyTruckUp(1) || g.SaveCapacity() != 3 {
		t.Fatalf("capacité des camions : %d", g.SaveCapacity())
	}
	g.startFire("boulangerie")
	for g.Theft != nil {
		g.Step(1.0 / 30)
	}
	if lv["boulangerie.caissiere"] != 1 || lv["boulangerie.ouvriers"] != 2 || lv["boulangerie.etals"] != 0 {
		t.Fatalf("après le feu : caissière %d, ouvriers %d, étals %d", lv["boulangerie.caissiere"], lv["boulangerie.ouvriers"], lv["boulangerie.etals"])
	}
	if b.Station("croissants").Built || b.Station("croissants").Pile != 0 || b.Station("four_baguette").Built || g.HotZones("boulangerie") != 0 {
		t.Fatal("tous les fours devaient brûler, même celui de départ")
	}
	// un camion de plus : il sauve le four le plus cher
	for _, u := range b.Unlocks {
		if u.ID == "brioches" || u.ID == "pain_mie" {
			b.complete(u)
		}
	}
	lv["caserne.camion_3"], lv["caserne.pompier_3"] = 1, 1
	g.startFire("boulangerie")
	s := g.Snapshot(1000) // (on quitte pendant l'incendie : il finit jeu fermé)
	h := NewGame()
	h.Restore(s, 1000+600)
	hb := h.Place("boulangerie")
	if h.Theft != nil || !hb.Station("brioches").Built || hb.Station("pain_mie").Built {
		t.Fatalf("incendie fini jeu fermé : il fallait sauver les brioches (le plus cher) et perdre le pain de mie")
	}
}

// TestFourDepartAncienne : une partie d'avant garde son four de départ (il était offert).
func TestFourDepartAncienne(t *testing.T) {
	g := NewGame()
	g.Place("boulangerie").Owned = true
	s := g.Snapshot(1000)
	delete(s.Levels, "migr.depart") // (une sauvegarde d'avant les incendies)
	h := NewGame()
	h.Restore(s, 1000)
	if !h.Place("boulangerie").Station("four_baguette").Built {
		t.Fatal("le four de départ d'une ancienne partie a disparu")
	}
	n := NewGame()
	n.Place("boulangerie").Owned = true
	s = n.Snapshot(1000)
	h = NewGame()
	h.Restore(s, 1000)
	if h.Place("boulangerie").Station("four_baguette").Built {
		t.Fatal("une nouvelle partie doit acheter son premier four")
	}
}

// TestIncendieLivraisons : après l'incendie, les nouveaux employés approvisionnent le four racheté
// (les livraisons promises par les employés partis ne le bloquent plus).
func TestIncendieLivraisons(t *testing.T) {
	g := NewGame()
	b := g.Place("boulangerie")
	b.Owned = true
	for _, u := range b.Unlocks {
		if u.ID == "four_baguette" {
			b.complete(u)
		}
	}
	b.Station("four_baguette").claim[Farine] += 12 // (un boulanger était en route avec de la farine)
	g.burn(b)
	for _, u := range b.Unlocks {
		if u.ID == "four_baguette" {
			b.complete(u)
		}
	}
	g.Levels["boulangerie.ouvriers"] = 1
	for _, st := range b.Stations {
		if st.Kind == Pallet && st.Item == Farine {
			st.Pile = 40
		}
	}
	before := g.Stats.Made["Baguette"]
	for i := 0; i < 30*120; i++ {
		g.Step(1.0 / 30)
	}
	if g.Stats.Made["Baguette"] == before {
		t.Fatal("le four racheté après l'incendie ne reçoit pas de farine")
	}
}

// Pendant un incendie, la caissière fuit au vestiaire (elle ne lève pas les bras comme devant
// des voleurs) ; après, celle qui est sauvée est de retour à sa caisse.
func TestIncendieCaissiereFuit(t *testing.T) {
	g := NewGame()
	b := g.Place("boulangerie")
	b.Owned = true
	for _, u := range b.Unlocks {
		if u.ID == "four_baguette" {
			b.complete(u) // (une zone chaude)
		}
	}
	g.Levels["boulangerie.caissiere"] = 1
	b.syncStaff()
	g.Levels["caserne.commandant"], g.Levels["caserne.camion_1"], g.Levels["caserne.pompier_1"] = 1, 1, 1
	g.StartFire("boulangerie")
	if g.Theft == nil || !g.Theft.Fire {
		t.Fatal("pas d'incendie")
	}
	for i := 0; i < 30*20; i++ {
		g.Step(1.0 / 30)
	}
	c := b.Registers()[0].Cashier
	if c == nil || !c.Hidden {
		t.Fatal("la caissière n'est pas au vestiaire pendant l'incendie")
	}
	for i := 0; i < 30*120 && g.Theft != nil; i++ {
		g.Step(1.0 / 30)
	}
	r := b.Registers()[0]
	if r.Cashier == nil || r.Cashier.Hidden || r.Cashier.Pos != r.Spot {
		t.Fatal("la caissière sauvée n'est pas revenue à sa caisse")
	}
}

// L'assurance incendie : racheter ce qui a brûlé coûte moins cher (même avec des points placés après).
func TestIncendieAssurance(t *testing.T) {
	g := NewGame()
	b := g.Place("boulangerie")
	b.Owned = true
	var four *Unlock
	for _, u := range b.Unlocks {
		if u.ID == "brioches" {
			four = u
			b.complete(u)
		}
	}
	var etals *Upgrade
	for _, u := range b.PlaceUpgrades() {
		if u.Key == "boulangerie.etals" {
			etals = u
		}
	}
	plein0, plein2 := etals.Cost(0), etals.Cost(2)
	g.Levels["boulangerie.etals"] = 3
	g.burn(b) // (aucun camion : tout brûle)
	if four.Done || g.Levels["boulangerie.etals"] != 0 {
		t.Fatal("l'incendie n'a rien détruit")
	}
	if etals.Cost(0) != plein0 {
		t.Fatal("réduction sans assurance")
	}
	g.Levels["boulangerie.pts_assurance"] = 50 // (placés après l'incendie)
	g.Step(1.0 / 30)
	if c := etals.Cost(2); math.Abs(c-plein2/2) > plein2*0.02 {
		t.Fatalf("étals niveau 3 : %v au lieu de %v", c, plein2/2)
	}
	if c := etals.Cost(3); c < plein2 {
		t.Fatal("un niveau jamais acheté ne doit pas être réduit")
	}
	if math.Abs(four.Paid-four.Cost/2) > four.Cost*0.02 {
		t.Fatalf("machine : l'assurance a payé %v sur %v", four.Paid, four.Cost)
	}
	g.Levels["boulangerie.pts_assurance"] = 500
	if g.Insurance("boulangerie") != 0.9 {
		t.Fatal("assurance au-delà de 90 %")
	}
}

// Le parking de la crêperie ne brûle pas (il est dehors).
func TestIncendieParking(t *testing.T) {
	g := NewGame()
	c := g.Place("creperie")
	c.Owned = true
	g.Levels["creperie.parking"] = 3
	g.burn(c)
	if g.Levels["creperie.parking"] != 3 {
		t.Fatalf("parking après l'incendie : %d", g.Levels["creperie.parking"])
	}
	found := false
	for _, k := range c.PointKinds() {
		if k.Key == "pts_cadeaux" && k.Type == "marketing" {
			found = true
		}
	}
	if !found {
		t.Fatal("pas de « Cadeaux » dans les points du collège de la crêperie")
	}
}
