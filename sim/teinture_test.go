package sim

import "testing"

// TestTeinturerie (19/12) : une teinturerie toute équipée fait ses pigments et ses produits, et des clients les
// achètent ; chaque machine de l'atelier a fabriqué quelque chose, chaque cuve aussi.
func TestTeinturerie(t *testing.T) {
	g := NewGame()
	p := g.Place("teinturerie")
	if p == nil || PriceRank("teinturerie") != PriceRank("fleuriste")+1 {
		t.Fatal("la teinturerie vient juste après le fleuriste")
	}
	g.TeintShowcase(1)
	g.Cur = p
	roule := 0
	for i := 0; i < 30*600; i++ {
		g.Step(1.0 / 30)
		if len(p.Tap.Items) > 0 {
			roule++
		}
	}
	if roule == 0 {
		t.Error("rien n'a roulé sur le tapis")
	}
	made := 0
	for _, it := range TeintSold {
		made += g.Stats.Made[Items[it].Name]
	}
	t.Logf("produits faits : %d, clients servis : %d", made, p.Served)
	if made < 50 || p.Served < 5 {
		t.Fatalf("la teinturerie ne tourne pas : %d produits, %d clients", made, p.Served)
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && !s.IsCasier() && g.Stats.Made[Items[s.Item].Name] == 0 {
			t.Errorf("« %s » n'a rien fait", s.Name)
		}
	}
}

// TestTeintureCamions : la cire et le miel de ma ferme, l'huile de lin et le brou de l'huilerie, les dahlias et
// les iris du fleuriste arrivent en camion sur les palettes de la teinturerie (avec leurs drones).
func TestTeintureCamions(t *testing.T) {
	g := NewGame()
	g.TeintShowcase(2)
	for _, id := range []string{"ferme", "ferme", "huilerie", "huilerie"} {
		g.Showcase(id)
	}
	g.FleurShowcase(1)
	for _, c := range []struct {
		pl string
		it Item
	}{{"ferme", CireAbeille}, {"ferme", Miel}, {"huilerie", BrouNoix}, {"huilerie", HuileLin}, {"fleuriste", Dahlia}, {"fleuriste", Iris}} {
		q := g.Place(c.pl)
		if s := q.byItem(c.it); len(s) == 0 {
			t.Fatalf("%s : pas d'étal pour %s", c.pl, Items[c.it].Name)
		}
		for _, s := range q.Stations {
			if s.Kind == Shelf && s.Item == c.it && !s.Built {
				t.Fatalf("%s : « %s » n'est pas construite", c.pl, s.Name)
			}
		}
		g.Levels[q.key(droneKey(c.it))] = 1
	}
	p := g.Place("teinturerie")
	for _, u := range p.Unlocks {
		if u.Requires == nil || u.Requires() {
			p.complete(u)
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done && u.Locked != "Il faut la filature ou la papeterie" && u.Locked != "Il faut la filature, la papeterie ou le magasin de bricolage" { // (les réserves de la filature : TestFilatureCamions)
			t.Errorf("la teinturerie : « %s » reste bloqué (%s)", u.Name, u.Locked)
		}
	}
	for _, z := range teintZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	for _, s := range p.Stations {
		if s.Kind == Field {
			s.Plants = nil
			for k, sl := range s.Slots {
				s.Plants = append(s.Plants, Plant{P: sl, G: float64(k%4) / 3})
			}
		}
	}
	p.syncStaff()
	g.Cur = p
	for i := 0; i < 30*900; i++ {
		g.Step(1.0 / 30)
	}
	for _, it := range []Item{CireAbeille, Miel, BrouNoix, HuileLin, Dahlia, Iris} {
		pal := p.pallet(it)
		if pal == nil {
			t.Fatalf("pas de palette pour %s", Items[it].Name)
		}
		t.Logf("%s : %d sur la palette", Items[it].Name, pal.Pile)
	}
	for _, it := range []Item{PigOrange, PigVert, PigBrun, PastelRose, AquaPetite, PeintRouge} {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("rien fait avec ce qui vient d'ailleurs : %s", Items[it].Name)
		}
	}
}
