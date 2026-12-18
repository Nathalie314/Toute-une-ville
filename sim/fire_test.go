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

// TestIncendieToutSauve (6/12, signalé : « 15 sur 15 sauvés » et plus de drones) : les drones, les
// étals, l'entrepôt et les niveaux des machines comptent comme des éléments ; tout sauvé, rien
// n'est perdu ; sans camions, tout brûle.
func TestIncendieToutSauve(t *testing.T) {
	for _, trucks := range []bool{true, false} {
		g := NewGame()
		p := g.Place("patisserie")
		p.Owned = true
		for _, u := range p.Unlocks {
			p.complete(u)
		}
		var keys []string
		want := map[string]int{}
		drone := ""
		for _, sp := range p.Spots {
			if u := p.SpotUpgrade(sp); u != nil && fireSpot(sp) && u.Max > 0 {
				g.Levels[u.Key] = u.Max // (plusieurs drones au même étal : un seul élément, sauvé en entier)
				want[u.Key] = u.Max
				keys = append(keys, u.Key)
				if drone == "" && len(sp.ID) > 6 && sp.ID[:6] == "drone_" {
					drone = u.Key
				}
			}
		}
		for _, u := range p.stationUps("") {
			g.Levels[u.Key] = 1
			want[u.Key] = 1
			keys = append(keys, u.Key)
		}
		if drone == "" {
			t.Fatal("pas de case de drone à la pâtisserie")
		}
		n := g.FireElems("patisserie")
		if n < len(keys)+len(p.Unlocks) {
			t.Fatalf("éléments : %d, il en faut au moins %d", n, len(keys)+len(p.Unlocks))
		}
		if m := g.FireElemsMax("patisserie"); n != m {
			t.Fatalf("tout acheté : %d éléments, le maximum annoncé est %d", n, m)
		}
		if trucks {
			g.Levels["caserne.commandant"] = 1
			for k := 1; k <= CasTruckN; k++ {
				g.Levels["caserne.camion_"+itoa(k)], g.Levels["caserne.pompier_"+itoa(k)] = 1, 1
				g.Levels["caserne.camion_niv_"+itoa(k)] = g.TruckLvlMax()
			}
			if g.SaveCapacity() < n {
				t.Fatalf("5 camions au maximum sauvent %d éléments sur %d", g.SaveCapacity(), n)
			}
		}
		g.burn(p)
		for _, k := range keys {
			if got := g.Levels[k]; (got == want[k]) != trucks {
				t.Fatalf("camions %v : %s = %d après le feu", trucks, k, got)
			}
		}
		for _, u := range p.Unlocks {
			if u.Done != trucks {
				t.Fatalf("camions %v : %s acheté = %v après le feu", trucks, u.ID, u.Done)
			}
		}
	}
}

// TestIncendieOrdre : l'ordre de sauvetage suit ce que vaut chaque élément avec ses niveaux (une
// machine bon marché mais très améliorée passe devant une plus chère jamais améliorée).
func TestIncendieOrdre(t *testing.T) {
	g := NewGame()
	p := g.Place("patisserie")
	p.Owned = true
	var cheap, dear *Unlock
	for _, u := range p.Unlocks {
		if len(p.stationUps(u.ID)) == 0 {
			continue
		}
		p.complete(u)
		if cheap == nil || u.Cost < cheap.Cost {
			cheap = u
		}
	}
	// ce que vaut la machine la moins chère, toute améliorée ; la plus chère qui vaut moins qu'elle
	// (18/12 : avec la tarte aux mûres, la dernière machine vaut plus que la première toute améliorée)
	ups := p.stationUps(cheap.ID)
	for _, u := range ups {
		g.Levels[u.Key] = u.Max
	}
	val := cheap.Cost
	for _, u := range ups {
		val += g.spent(u)
	}
	for _, u := range ups {
		g.Levels[u.Key] = 0
	}
	for _, u := range p.Unlocks {
		if u != cheap && u.Done && u.Cost < val && (dear == nil || u.Cost > dear.Cost) {
			dear = u
		}
	}
	if dear == nil || dear.Cost <= cheap.Cost {
		t.Fatal("il faut deux machines améliorables")
	}
	first := func() *Unlock {
		for _, e := range p.fireElems() {
			if e.u == cheap || e.u == dear {
				return e.u
			}
		}
		return nil
	}
	if first() != dear {
		t.Fatal("sans amélioration, la machine la plus chère passe d'abord")
	}
	for _, u := range ups {
		g.Levels[u.Key] = u.Max
	}
	if first() != cheap {
		t.Fatalf("la machine améliorée (%.0f) doit passer devant la plus chère (%.0f)", val, dear.Cost)
	}
}

// Palais des Douceurs (12/12, signalé) : une caisse brûlée mais sa caissière sauvée ; la caisse rachetée,
// la caissière revient, visible, à sa place.
func TestIncendieCaisseRachetee(t *testing.T) {
	g := NewGame()
	p := g.Place("palais")
	p.Owned = true
	var u *Unlock
	for _, x := range p.Unlocks {
		if x.ID == "caisse2" {
			u = x
		}
	}
	u.Paid = u.Cost
	p.complete(u)
	g.Levels[p.key("caissiere2")] = 1
	g.Enter(p)
	g.Step(1.0 / 30)
	r := p.Station("caisse2")
	if r.Cashier == nil {
		t.Fatal("pas de caissière à la caisse 2")
	}
	g.StartFire(p.ID)
	for i := 0; i < 30*5; i++ {
		g.Step(1.0 / 30)
	}
	r.Cashier.Hidden = true // (au vestiaire pendant l'incendie)
	g.Levels["caserne.camion_1"], g.Levels["caserne.pompier_1"] = 0, 0
	u.Done, r.Built = false, false // (la caisse brûle ; la caissière, sauvée, garde son niveau)
	g.burn(p)
	g.Levels[p.key("caissiere2")] = 1
	g.Theft = nil
	u.Paid = u.Cost
	p.complete(u)
	for i := 0; i < 30; i++ {
		g.Step(1.0 / 30)
	}
	if r.Cashier == nil || r.Cashier.Hidden {
		t.Fatal("la caisse rachetée n'a pas de caissière visible")
	}
}
