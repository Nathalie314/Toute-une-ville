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
	maxIn, maxCap := 0, 0
	seen := map[int]bool{}
	for i := 0; i < 30*3600; i++ {
		g.Step(1.0 / 30)
		maxIn = max(maxIn, p.AqVisitors())
		maxCap = max(maxCap, p.AqMax()) // (une panne baisse le nombre de places)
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
	if maxIn > maxCap {
		t.Fatalf("visiteurs : %d pour %d places", maxIn, maxCap)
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

// TestAquaPannes : des zones tombent en panne, se vident, les réparateurs les réparent ;
// une panne en cours survit à la sauvegarde.
func TestAquaPannes(t *testing.T) {
	g := NewGame()
	p := aqOpenAll(g)
	g.Cur = g.Place("ferme")
	for i := 0; i < 30*3*3600; i++ {
		g.Step(1.0 / 30)
		if i%30 == 0 {
			for _, zn := range p.Aq.Zones {
				if !zn.Broken {
					continue
				}
				for _, l := range zn.Lanes {
					if len(l.Occ) > 0 {
						t.Fatalf("%s en panne, et quelqu'un dedans", zn.K.ID)
					}
				}
				if len(zn.Queue) > 0 {
					t.Fatalf("%s en panne, et une file devant", zn.K.ID)
				}
			}
		}
	}
	t.Logf("3 h : %d pannes, %d réparations, %d repartis", p.Aq.Breakdowns, p.Aq.Repairs, p.Served)
	if p.Aq.Breakdowns == 0 || p.Aq.Repairs == 0 {
		t.Fatalf("pannes %d, réparations %d", p.Aq.Breakdowns, p.Aq.Repairs)
	}
	// sauvegarde : une panne à moitié réparée
	zn := p.Aq.Zones[AqSauna]
	zn.Broken, zn.Fix = true, 300
	s := g.Snapshot(0)
	g2 := NewGame()
	g2.Restore(s, 0)
	q := g2.Place("aqua")
	if !q.AqBroken(AqSauna) || q.AqFixLeft(AqSauna) != 300 {
		t.Fatalf("panne après chargement : %v, reste %.0f", q.AqBroken(AqSauna), q.AqFixLeft(AqSauna))
	}
}

// TestAquaSansReparateur : sans réparateur, une zone en panne reste fermée.
func TestAquaSansReparateur(t *testing.T) {
	g := NewGame()
	p := aqOpenAll(g)
	g.Levels[p.key("reparateurs")] = 0
	g.Cur = g.Place("ferme")
	for i := 0; i < 30*2*3600; i++ {
		g.Step(1.0 / 30)
	}
	if p.Aq.Repairs != 0 || p.Aq.Breakdowns == 0 {
		t.Fatalf("pannes %d, réparations %d", p.Aq.Breakdowns, p.Aq.Repairs)
	}
	t.Logf("2 h sans réparateur : %d zones en panne, %d ouvertes", p.Aq.Breakdowns, p.AqOpenN())
}

// TestAquaCars : un car arrive, ses 20 nageurs ne vont qu'au grand bassin, paient, repartent.
func TestAquaCars(t *testing.T) {
	g := NewGame()
	p := aqOpenAll(g)
	g.Cur = g.Place("ferme")
	for _, id := range aqBusFrom {
		g.Place(id).Owned = false
	}
	if len(g.aqBusEvent()) != 0 {
		t.Fatal("un car sans lieu d'origine")
	}
	g.Place("caserne").Owned = true
	if len(g.aqBusEvent()) == 0 {
		t.Fatal("pas de car des pompiers")
	}
	for i := 0; i < 30*60; i++ {
		g.Step(1.0 / 30)
	}
	m0, s0 := p.Aq.Visits, p.Served
	p.aqBusArrive(AqBusSchool)
	inGrand := 0
	for i := 0; i < 30*1800; i++ {
		g.Step(1.0 / 30)
		for z, zn := range p.Aq.Zones {
			for _, l := range zn.Lanes {
				for _, b := range l.Occ {
					if b.Bus != 0 && z != AqGrand {
						t.Fatalf("un nageur du car dans %s", zn.K.ID)
					}
					if b.Bus != 0 {
						inGrand++
					}
				}
			}
		}
	}
	left := 0
	for _, b := range p.Aq.Bathers {
		if b.Bus != 0 {
			left++
			t.Logf("encore là : état %d zone %d", b.State, b.Z)
		}
	}
	t.Logf("30 min : %d entrées, %d repartis, car : %d restent", p.Aq.Visits-m0, p.Served-s0, left)
	if inGrand == 0 || left > 0 {
		t.Fatalf("car : vu au grand bassin %d, restent %d", inGrand, left)
	}
	for _, b := range p.Aq.Bays {
		if b.used {
			t.Fatal("l'aire des cars reste occupée")
		}
	}
	// grand bassin en panne : pas de car
	p.Aq.Zones[AqGrand].Broken = true
	if len(g.aqBusEvent()) != 0 {
		t.Fatal("un car alors que le grand bassin est en panne")
	}
}

// TestAquaFige : jeu fermé, le centre est figé : on retrouve ses baigneurs là où ils étaient, et
// ils continuent leur visite.
func TestAquaFige(t *testing.T) {
	g := NewGame()
	p := aqOpenAll(g)
	g.Cur = g.Place("ferme")
	for i := 0; i < 30*600; i++ {
		g.Step(1.0 / 30)
	}
	in := 0
	pos := map[int]V{}
	for _, b := range p.Aq.Bathers {
		if b.Swim && b.Bus == 0 && !b.out && (b.State == bIn || b.State == bZoneQ) {
			in++
			pos[b.Look] = b.Pos
		}
	}
	if in < 10 {
		t.Fatalf("seulement %d baigneurs dans les zones", in)
	}
	s := g.Snapshot(1000)
	g2 := NewGame()
	g2.Restore(s, 1000+3600)
	p2 := g2.Place("aqua")
	got := 0
	for _, b := range p2.Aq.Bathers {
		if q, ok := pos[b.Look]; ok && b.Pos.Dist(q) < 1 {
			got++
		}
	}
	if got < in*9/10 {
		t.Fatalf("%d baigneurs retrouvés à leur place sur %d", got, in)
	}
	served := p2.Served
	g2.Cur = g2.Place("ferme")
	for i := 0; i < 30*600; i++ {
		g2.Step(1.0 / 30)
	}
	if p2.Served <= served || len(p2.Aq.Bathers) == 0 {
		t.Fatalf("après le retour : %d servis (avant %d), %d baigneurs", p2.Served, served, len(p2.Aq.Bathers))
	}
}
