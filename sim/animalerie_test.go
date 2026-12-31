package sim

import (
	"strings"
	"testing"
)

// L'animalerie : ses besoins existent ; toute équipée, elle fabrique, son camion remplit la réserve et les rayons,
// les enclos se remplissent et les clients repartent avec des animaux (un à la fois).
func TestAnimalerie(t *testing.T) {
	g := NewGame()
	p := g.Place("animalerie")
	for _, u := range p.Unlocks {
		if u.Name == "" || u.Zone.W == 0 {
			t.Errorf("%s : sans nom ou sans case", u.ID)
		}
		for _, nd := range strings.Split(u.Need, ",") {
			if nd == "" {
				continue
			}
			id, st, _ := strings.Cut(nd, ":")
			q := g.Place(id)
			if q == nil {
				t.Errorf("%s : lieu %q inconnu", u.ID, id)
				continue
			}
			ok := q.Station(st) != nil
			for _, x := range q.Unlocks {
				if x.ID == st {
					ok = true
				}
			}
			if st != "" && !ok {
				t.Errorf("%s : %q introuvable", u.ID, nd)
			}
		}
	}
	for _, it := range append(append([]Item{}, AnimInputs...), AnimAcc...) {
		if g.SourceOf(it) == "" || Items[it].Price <= 0 {
			t.Errorf("%s : sans fournisseur ou sans prix", Items[it].Name)
		}
	}
	g.AnimShowcase(1)
	birthday := 0
	for i := 0; i < 60; i++ {
		o := g.animOrder()
		if o == nil {
			t.Fatal("pas de commande à l'animalerie")
		}
		for _, l := range o.Lines {
			if IsPet(l.It) && l.N != 1 {
				t.Errorf("commande de %d %s", l.N, Items[l.It].Name)
			}
		}
		if o.Who == WhoBirthday {
			birthday++
		}
	}
	if birthday == 0 {
		t.Error("jamais d'anniversaire")
	}
	g.Cur = p
	g.Stats.Served = 0
	sold := g.Levels["animalerie.vendus"]
	m0 := g.Money
	for i := 0; i < 30*600; i++ {
		if i%900 == 0 { // (les fournisseurs ne sont pas équipés : on remplit la réserve et les rayons)
			for _, s := range p.Stations {
				if s.Built && s.Kind == Pallet {
					s.Pile = s.PileMax
				}
				if s.Built && strings.HasPrefix(s.ID, "acc_") {
					s.Stock = s.StockMax
				}
			}
		}
		g.Step(1.0 / 30)
		for _, c := range p.Customers {
			for _, w := range c.Wants {
				if IsPet(w.It) && w.N > 1 {
					t.Fatalf("un client veut %d %s", w.N, Items[w.It].Name)
				}
			}
		}
	}
	made := 0
	for _, it := range AnimMade {
		made += g.Stats.Made[Items[it].Name]
	}
	own := 0.0
	for _, x := range g.income {
		if x.place == "animalerie" && x.t >= g.T-300 {
			own += x.a
		}
	}
	t.Logf("en 10 min : %d clients, %d animaux vendus, %d produits faits ; l'animalerie : %.3g /s (5 dernières min) ; en tout %.3g /s",
		g.Stats.Served, g.Levels["animalerie.vendus"]-sold, made, own/300, (g.Money-m0)/600)
	if g.Levels["animalerie.vendus"]-sold < 20 || made < 100 || g.Stats.Served < 50 {
		t.Errorf("l'animalerie tourne mal")
	}
	for _, s := range p.Stations {
		if s.Kind == Pallet && s.Pile == 0 {
			t.Logf("palette vide : %s", s.Name)
		}
		if s.Kind == Shelf && strings.HasPrefix(s.ID, "acc_") && s.Stock == 0 {
			t.Logf("rayon vide : %s", s.Name)
		}
	}
}

// TestAnimGraines : (31/12, testeur) le camion trouve des graines de tournesol et de lin à l'huilerie (elles ne vont
// que du champ à la presse : il cueille une plante mûre).
func TestAnimGraines(t *testing.T) {
	g := NewGame()
	g.AnimShowcase(1)
	p := g.Place("animalerie")
	n := [2]int{}
	for i := 0; i < 30*1200; i++ {
		g.Step(1.0 / 30)
		if i%30 == 0 {
			for k, it := range []Item{Tournesol, Lin} {
				if p.airBuy(it) {
					n[k]++
				}
			}
		}
	}
	if n[0] == 0 || n[1] == 0 {
		t.Fatalf("graines achetées en 20 min : tournesol %d, lin %d", n[0], n[1])
	}
}
