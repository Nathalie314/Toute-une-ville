package sim

import (
	"strings"
	"testing"
)

// TestFilature (19/12) : une filature toute équipée élève ses animaux, file ses fibres, tisse, et des clients
// achètent à la mercerie ; chaque machine (et chaque bâtiment d'animaux) a fait quelque chose ; le tapis roule.
func TestFilature(t *testing.T) {
	g := NewGame()
	p := g.Place("filature")
	if p == nil || PriceRank("filature") != PriceRank("parfumerie")+1 {
		t.Fatal("la filature vient juste après la parfumerie")
	}
	g.FilShowcase(1)
	g.Cur = p
	roule := 0
	for i := 0; i < 30*600; i++ {
		if i%300 == 0 { // (les palettes venues d'ailleurs restent pleines : les camions, c'est TestFilatureCamions)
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
	for _, it := range FilSold {
		made += g.Stats.Made[Items[it].Name]
	}
	t.Logf("produits faits : %d, clients servis : %d", made, p.Served)
	if made < 50 || p.Served < 5 {
		t.Fatalf("la filature ne tourne pas : %d produits, %d clients", made, p.Served)
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && g.Stats.Made[Items[s.Item].Name] == 0 {
			t.Errorf("« %s » n'a rien fait", s.Name)
		}
	}
	for _, id := range []string{"bergerie", "chevrerie", "clapier", "magnanerie"} {
		if sp, _ := p.speedOf(p.Station(id)); sp != 1 {
			t.Errorf("%s : vitesse %v sans points de soigneurs", id, sp)
		}
	}
}

// TestFilatureCamions : le foin, les carottes et les feuilles du mûrier de ma ferme, le rouge, le bleu et le
// jaune de la teinturerie arrivent en camion sur les palettes de la filature.
func TestFilatureCamions(t *testing.T) {
	g := NewGame()
	g.FilShowcase(2)
	g.Place("elevage").Owned = true
	for _, id := range []string{"ferme", "ferme"} {
		g.Showcase(id)
	}
	g.TeintShowcase(1)
	src := []struct {
		pl string
		it Item
	}{{"ferme", Foin}, {"ferme", Carotte}, {"ferme", FeuilleMurier}, {"teinturerie", PigRouge}, {"teinturerie", PigIndigo}, {"teinturerie", PigJaune}}
	for _, c := range src {
		q := g.Place(c.pl)
		found := false
		for _, s := range q.Stations {
			if s.Kind == Shelf && s.Item == c.it {
				found = true
				if !s.Built {
					t.Fatalf("%s : « %s » n'est pas construite", c.pl, s.Name)
				}
			}
		}
		if !found {
			t.Fatalf("%s : pas d'étal pour %s", c.pl, Items[c.it].Name)
		}
		g.Levels[q.key(droneKey(c.it))] = 2
	}
	p := g.Place("filature")
	for _, u := range p.Unlocks {
		if u.Requires == nil || u.Requires() {
			p.complete(u)
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done && !strings.HasPrefix(u.ID, "res_mode_") && u.ID != "draps" && u.ID != "serviettes" { // (les réserves de la Mode : TestModeCamions ; les métiers de l'hôtel, avec lui)
			t.Errorf("la filature : « %s » reste bloqué (%s)", u.Name, u.Locked)
		}
	}
	for _, z := range filZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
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
	for _, it := range []Item{Laine, Angora, Cachemire, Cocon, PeloteRouge, PeloteBleue, PeloteJaune} {
		if g.Stats.Made[Items[it].Name] == 0 {
			t.Errorf("rien fait avec ce qui vient d'ailleurs : %s", Items[it].Name)
		}
	}
}
