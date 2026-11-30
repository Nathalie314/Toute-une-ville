package sim

import "testing"

// L'historique : 10 événements au plus, le plus récent en premier, gardés dans la sauvegarde.
func TestHistorique(t *testing.T) {
	g := NewGame()
	for i := 0; i < 12; i++ {
		g.hist("ferme", 1, "événement "+itoa(i))
	}
	if len(g.History) != HistMax || g.History[0].Text != "événement 11" {
		t.Fatalf("historique : %d, le premier : %q", len(g.History), g.History[0].Text)
	}
	s := g.Snapshot(0)
	g2 := NewGame()
	g2.Restore(s, s.Unix)
	if len(g2.History) != HistMax || g2.History[9].Text != "événement 2" {
		t.Fatal("l'historique n'est pas gardé dans la sauvegarde")
	}
	// une commande ratée s'y inscrit
	g.Order = &Order{Who: "une cliente", At: "cremerie", Left: 0.01, Total: 100, Lines: []OrderLine{{It: Yaourt, N: 5}}}
	g.Place("cremerie").Owned = true
	for i := 0; i < 30 && g.Order != nil; i++ {
		g.Step(1.0 / 30)
	}
	if g.History[0].Good != -1 || g.History[0].Place != "cremerie" {
		t.Fatalf("commande ratée : %+v", g.History[0])
	}
}
