package sim

import "testing"

// TestParfumerie (19/12) : une parfumerie toute équipée fait ses essences et ses produits, et des clients les
// achètent ; chaque machine a fabriqué quelque chose, les alambics des roses et de la fleur d'oranger leurs eaux.
func TestParfumerie(t *testing.T) {
	g := NewGame()
	p := g.Place("parfumerie")
	if p == nil || PriceRank("parfumerie") != PriceRank("teinturerie")+1 {
		t.Fatal("la parfumerie vient juste après la teinturerie")
	}
	g.ParfShowcase(1)
	g.Cur = p
	roule := 0
	for i := 0; i < 30*600; i++ {
		if i%300 == 0 { // (les palettes venues d'ailleurs restent pleines : les camions, c'est TestParfumCamions)
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
		if len(p.Tap.Items) > 0 {
			roule++
		}
	}
	if roule == 0 {
		t.Error("rien n'a roulé sur le tapis")
	}
	made := 0
	for _, it := range ParfSold {
		made += g.Stats.Made[Items[it].Name]
	}
	t.Logf("produits faits : %d, clients servis : %d", made, p.Served)
	if made < 50 || p.Served < 5 {
		t.Fatalf("la parfumerie ne tourne pas : %d produits, %d clients", made, p.Served)
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && g.Stats.Made[Items[s.Item].Name] == 0 {
			t.Errorf("« %s » n'a rien fait", s.Name)
		}
	}
	for _, it := range []Item{EauRose, EauOranger} {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("pas d'%s", Items[it].Name)
		}
	}
	if o := g.schoolOrder("parfumerie"); o != nil && o.Who != WhoMeres {
		t.Errorf("la fête des mères : %q", o.Who)
	}
}

// TestParfumCamions : la vodka du domaine, la cire de ma ferme, l'huile essentielle de lavande de
// l'herboristerie, l'huile d'olive de l'huilerie, la vanille de la ferme exotique, les roses, le jasmin, les lys et
// les iris du fleuriste arrivent en camion (ou en bateau) sur les palettes de la parfumerie.
func TestParfumCamions(t *testing.T) {
	g := NewGame()
	g.ParfShowcase(2)
	for _, id := range []string{"ferme", "ferme", "huilerie", "huilerie", "exotique", "domaine", "herbo"} {
		g.Showcase(id)
	}
	g.FleurShowcase(1)
	src := []struct {
		pl string
		it Item
	}{{"ferme", CireAbeille}, {"huilerie", HuileOlive}, {"exotique", Vanille}, {"domaine", Vodka}, {"herbo", HELavande},
		{"fleuriste", Rose}, {"fleuriste", Jasmin}, {"fleuriste", Lys}, {"fleuriste", Iris}}
	for _, c := range src {
		q := g.Place(c.pl)
		if s := q.byItem(c.it); len(s) == 0 {
			t.Fatalf("%s : pas d'étal pour %s", c.pl, Items[c.it].Name)
		}
		for _, s := range q.Stations {
			if s.Kind == Shelf && s.Item == c.it && !s.Built {
				t.Fatalf("%s : « %s » n'est pas construite", c.pl, s.Name)
			}
		}
		g.Levels[q.key(droneKey(c.it))] = 2
	}
	p := g.Place("parfumerie")
	for _, u := range p.Unlocks {
		if u.Requires == nil || u.Requires() {
			p.complete(u)
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			t.Errorf("la parfumerie : « %s » reste bloqué (%s)", u.Name, u.Locked)
		}
	}
	for _, z := range parfZones {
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
		if i%300 == 0 { // (les étals d'où partent les drones restent garnis : on ne teste que le transport)
			for _, c := range src {
				for _, s := range g.Place(c.pl).Stations {
					if s.Kind == Shelf && s.Item == c.it && s.Stock < 10 {
						s.Stock = 10
					}
				}
			}
		}
		g.Step(1.0 / 30)
	}
	for _, c := range src {
		pal := p.pallet(c.it)
		if pal == nil {
			t.Fatalf("pas de palette pour %s", Items[c.it].Name)
		}
		t.Logf("%s : %d sur la palette", Items[c.it].Name, pal.Pile)
	}
	for _, it := range []Item{BougieMimosa, SavonLavande, EssRose, EssJasmin, EssLys, EssIris, ExtVanille} {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("rien fait avec ce qui vient d'ailleurs : %s", Items[it].Name)
		}
	}
	alc := 0 // (la vodka : onze machines se la partagent, les plus chères d'abord)
	for _, tb := range parfTables {
		for _, in := range tb.in {
			if in == Vodka {
				alc += g.Stats.Made[Items[tb.out].Name]
			}
		}
	}
	if alc == 0 {
		t.Error("rien fait avec la vodka du domaine")
	}
}
