package sim

import "testing"

// Le parc ne commande que pour les stands qu'il a (pas de sucre sans la barbe à papa).
func TestCommandesParcStands(t *testing.T) {
	g := NewGame()
	for _, id := range []string{"parc", "exotique", "glacier", "creperie"} {
		g.Place(id).Owned = true
	}
	if o := g.parcOrder(); o != nil {
		t.Fatalf("sans stand, le parc commande : %+v", o)
	}
	pc := g.Place("parc")
	pc.Station("stand_popcorn").Built = true
	for i := 0; i < 50; i++ {
		if o := g.parcOrder(); o == nil || o.At != "ferme" {
			t.Fatalf("avec le pop-corn seul : %+v", o)
		}
	}
	if g.parcOrderAt("exotique") != nil {
		t.Fatal("du sucre sans la barbe à papa")
	}
	pc.Station("stand_barbe").Built = true
	if g.parcOrderAt("exotique") == nil {
		t.Fatal("pas de sucre avec la barbe à papa")
	}
}
