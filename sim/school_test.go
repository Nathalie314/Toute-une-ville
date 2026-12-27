package sim

import "testing"

// TestFirstPoint : (27/12) la page du premier point s'ouvre une seule fois par sorte ; une partie d'avant ne la voit
// pas pour ce qu'elle a déjà gagné.
func TestFirstPoint(t *testing.T) {
	g := NewGame()
	g.FirstPointsInit()
	if g.FirstPoint() != -1 {
		t.Fatalf("pas encore de point")
	}
	g.Levels["pts.marketing"] = 1
	if l := g.FirstPoint(); l != College {
		t.Fatalf("premier point collège : %d", l)
	}
	if g.FirstPoint() != -1 {
		t.Fatalf("une seule fois")
	}
	old := NewGame()
	delete(old.Levels, "premier.init")
	old.Levels["pts.comptable"] = 3
	old.FirstPointsInit()
	if old.FirstPoint() != -1 {
		t.Fatalf("partie d'avant : points déjà gagnés")
	}
}
