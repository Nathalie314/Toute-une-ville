package sim

import "testing"

// La fabrique de pâtes : rien n'est offert ; le moulin attend le silo à blé de ma ferme (lui-même montré dès que la
// fabrique est achetée) ; tout équipée, elle fait chacune de ses pâtes et les vend.
func TestPates(t *testing.T) {
	g := NewGame()
	p := g.Place("pates")
	if p == nil {
		t.Fatal("pas de fabrique de pâtes")
	}
	if MapRank("pates") != MapRank("patisserie")+1 {
		t.Fatal("la fabrique de pâtes n'est pas juste après la pâtisserie")
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && s.Built {
			t.Fatalf("%s est offert", s.ID)
		}
	}
	ferme := g.Place("ferme")
	var silo *Unlock
	for _, u := range ferme.Unlocks {
		if u.ID == "silo" {
			silo = u
		}
	}
	if silo.Requires() || !ferme.ShowLocked(silo) || ferme.LockedText(silo) != "Se débloquera avec le domaine ou la fabrique de pâtes" {
		t.Fatalf("silo avant la fabrique : %q", ferme.LockedText(silo))
	}
	p.Owned = true
	if !silo.Requires() {
		t.Fatal("le silo ne s'achète pas avec la fabrique de pâtes")
	}
	var moulin *Unlock
	for _, u := range p.Unlocks {
		if u.ID == "moulin_semoule" {
			moulin = u
		}
	}
	if moulin == nil || moulin.Cost <= 0 || moulin.Requires() {
		t.Fatal("le moulin à semoule s'achète sans le silo")
	}
	ferme.complete(silo)
	if !moulin.Requires() {
		t.Fatal("le moulin à semoule ne s'achète pas avec le silo")
	}
	// les quais : le blé et les œufs de ma ferme, le steak haché de la boucherie, le fromage de la crèmerie
	for id, it := range map[string]Item{"ferme": Ble, "boucherie": SteakHache, "cremerie": Fromage} {
		ok := false
		for _, s := range g.Place(id).Stations {
			ok = ok || s.Kind == Dock && s.To == "pates"
		}
		if !ok {
			t.Fatalf("%s : pas de quai vers la fabrique de pâtes (%s)", id, Items[it].Name)
		}
	}
	for _, id := range []string{"boucherie", "cremerie"} {
		g.Place(id).Owned = true
	}
	g.Place("boucherie").UnlockNow("hache")
	g.Place("cremerie").UnlockNow("fromage")
	ferme.UnlockNow("poulailler")
	for _, u := range p.Unlocks {
		if u.Requires != nil && !u.Requires() {
			t.Fatalf("%s ne s'achète pas : %s", u.ID, p.LockedText(u))
		}
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	g.Cur = p
	for i := 0; i < 30*1800; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
	}
	for _, it := range PatesSold {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("%s : jamais fait", Items[it].Name)
		}
	}
	if p.Served < 20 {
		t.Errorf("seulement %d clients servis", p.Served)
	}
	t.Logf("servis : %d", p.Served)
	for _, it := range PatesSold {
		t.Logf("%s : %d", Items[it].Name, g.Stats.Made[Items[it].Name])
	}
}
