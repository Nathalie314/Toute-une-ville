package sim

import "testing"

// Le Grand Restaurant : les chefs s'achètent par trois (une entrée, un plat, un dessert), chaque client prend
// les trois, servis l'un après l'autre ; la table reçoit sel, poivre et vin rouge ; le poivre de la desserte
// n'est pas celui de la cuisine.
func TestGrand(t *testing.T) {
	g := NewGame()
	p := g.Place("grand")
	if p == nil || p.Crep == nil {
		t.Fatal("pas de Grand Restaurant")
	}
	trios := 0
	for _, u := range p.Unlocks {
		if i := grandIndex(u.ID); i >= 0 {
			if i%3 != 0 {
				t.Fatalf("le poste %s s'achète seul", u.ID)
			}
			trios++
		}
		if u.ID == "terrasse" {
			t.Fatal("une terrasse au Grand Restaurant")
		}
	}
	if trios != 4 || len(p.Crep.Tables) != 21 {
		t.Fatalf("%d trios, %d tables", trios, len(p.Crep.Tables))
	}
	if p.Station("gr_fruits").Unlock != "gr_mimosa" || p.Station("gr_steak").Unlock != "gr_mimosa" {
		t.Fatal("le steak frites et la salade de fruits ne viennent pas avec les œufs mimosa")
	}
	if p.Station("desserte_poivre") == nil || p.crepFridge(Poivre) == p.Station("palette_"+itoa(int(Poivre))) {
		t.Fatal("pas de poivre sur la desserte")
	}
	// les postes et les palettes ne se chevauchent pas, et restent dans les murs
	var solid []*Station
	for _, s := range p.Stations {
		if (s.Kind == Machine || s.Kind == Pallet) && s.Body.W > 0 {
			solid = append(solid, s)
			if s.Body.X+s.Body.W > p.RestoBX1() {
				t.Errorf("%s dépasse le mur de droite", s.ID)
			}
		}
	}
	for i, a := range solid {
		for _, b := range solid[i+1:] {
			if x, y := a.Body, b.Body; x.X < y.X+y.W && y.X < x.X+x.W && x.Y < y.Y+y.H && y.Y < x.Y+x.H {
				t.Errorf("%s et %s se chevauchent", a.ID, b.ID)
			}
		}
	}
	for id, st := range map[string]string{"domaine": "vin_rouge", "port": "marais", "exotique": "sechoir_poivre"} {
		q := g.Place(id)
		q.Owned = true
		for _, u := range q.Unlocks {
			if u.ID == st {
				q.complete(u)
			}
		}
	}
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	if !p.Station("gr_millefeuille").Built {
		t.Fatal("le mille-feuille n'est pas construit avec le foie gras")
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	g.Cur = p
	money0, served0 := 0.0, 0
	early := 0
	for i := 0; i < 30*900; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		if i == 30*300 {
			money0, served0 = g.Money, p.Served
		}
		g.Step(1.0 / 30)
		for _, cg := range p.Crep.Groups {
			got := map[int]bool{}
			for _, it := range cg.Got {
				got[GrandCourse(it)] = true
			}
			for _, it := range append(append([]Item{}, cg.Wants...), cg.Later...) {
				if c := GrandCourse(it); c >= 0 && got[c+1] || c == 0 && got[2] {
					early++
				}
			}
		}
	}
	if early > 0 {
		t.Fatalf("un plat servi avant la fin du service d'avant (%d fois)", early)
	}
	made := map[string]int{}
	for k := 0; k < GrandN; k++ {
		made[Items[GrandDish(k)].Name] = g.Stats.Made[Items[GrandDish(k)].Name]
	}
	rate := (g.Money - money0) / 600
	t.Logf("faits : %v ; servis : %d ; %.3g €/s", made, p.Served-served0, rate)
	for n, c := range made {
		if c == 0 {
			t.Fatalf("%s : jamais fait", n)
		}
	}
	if p.Served-served0 < 50 {
		t.Fatalf("seulement %d clients servis en 10 minutes", p.Served-served0)
	}
}
