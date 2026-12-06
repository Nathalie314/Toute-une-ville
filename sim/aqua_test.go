package sim

import "testing"

// aqOpenAll : tout le centre aquatique acheté.
func aqOpenAll(g *Game) *Place {
	p := g.Place("aqua")
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	return p
}

// TestAquaVisiteurs : tout acheté, les visiteurs arrivent, paient, se changent, font leurs
// activités dans les zones de leur âge, jamais plus que la capacité, et repartent.
func TestAquaVisiteurs(t *testing.T) {
	g := NewGame()
	p := aqOpenAll(g)
	g.Cur = g.Place("ferme")
	if p.AqOpenN() != AqN {
		t.Fatalf("zones ouvertes : %d", p.AqOpenN())
	}
	m0 := g.Money
	served := 0
	maxIn := 0
	seen := map[int]bool{}
	for i := 0; i < 30*3600; i++ {
		g.Step(1.0 / 30)
		maxIn = max(maxIn, p.AqVisitors())
		if i%300 == 0 {
			for z := 0; z < AqN; z++ {
				zn := p.Aq.Zones[z]
				n := 0
				for _, l := range zn.Lanes {
					n += len(l.Occ)
					for _, b := range l.Occ {
						if !aqAllowed(b, z) {
							t.Fatalf("%s : un visiteur de l'âge %d", zn.K.ID, b.Age)
						}
						seen[z] = true
					}
				}
				if n > p.AqCap(z) {
					t.Fatalf("%s : %d dedans pour %d places", zn.K.ID, n, p.AqCap(z))
				}
			}
		}
	}
	served = p.Served
	if maxIn > p.AqMax() {
		t.Fatalf("visiteurs : %d pour %d places", maxIn, p.AqMax())
	}
	if len(seen) != AqN {
		t.Fatalf("zones visitées : %d sur %d", len(seen), AqN)
	}
	rate := (g.Money - m0) / 3600
	t.Logf("max %d visiteurs (places %d), %d repartis en 1 h, %.3g €/s, entrée %.3g", maxIn, p.AqMax(), served, rate, p.AqFee())
	if served < 100 {
		t.Fatalf("seulement %d visiteurs repartis en une heure", served)
	}
	// personne de bloqué : chaque visiteur change d'état ou bouge
	st := map[*Bather]V{}
	for _, b := range p.Aq.Bathers {
		st[b] = b.Pos
	}
	for i := 0; i < 30*300; i++ {
		g.Step(1.0 / 30)
	}
	stuck := 0
	for _, b := range p.Aq.Bathers {
		if q, ok := st[b]; ok && q == b.Pos && b.State != bIn && b.State != bZoneQ && b.State != bVestQ && b.State != bDeskQ {
			stuck++
			t.Logf("immobile : état %d zone %d pos %v", b.State, b.Z, b.Pos)
		}
	}
	if stuck > 0 {
		t.Fatalf("%d visiteurs immobiles", stuck)
	}
}
