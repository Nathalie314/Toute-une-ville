package sim

import (
	"strings"
	"testing"
)

// TestVeto : la clinique vétérinaire toute équipée soigne et toilette des animaux, et rapporte à peu près deux
// fois l'animalerie ; chaque ingrédient a son lieu d'origine, chaque besoin existe.
func TestVeto(t *testing.T) {
	g := NewGame()
	for _, it := range append(append([]Item{}, VetInputs...), VetSoap, VetTowel) {
		if g.SourceOf(it) == "" {
			t.Fatalf("%s : pas de lieu d'origine", Items[it].Name)
		}
	}
	for _, m := range vetMachines {
		for _, n := range strings.Split(m.needs, ",") {
			id, st, _ := strings.Cut(n, ":")
			q := g.Place(id)
			ok := q != nil && q.Station(st) != nil
			for _, u := range q.Unlocks {
				ok = ok || u.ID == st
			}
			if !ok {
				t.Fatalf("%s : %q n'existe pas", m.id, n)
			}
		}
	}
	g.VetShowcase(1)
	p := g.Place("veto")
	p.Rep = 5
	g.Cur = p
	g.Stats.Served = 0
	served0 := p.Served
	for i := 0; i < 30*600; i++ {
		if i%900 == 0 { // (les fournisseurs ne sont pas équipés : on remplit la réserve)
			for _, s := range p.Stations {
				if s.Built && s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
	}
	own := 0.0
	for _, x := range g.income {
		if x.place == "veto" && x.t >= g.T-300 {
			own += x.a
		}
	}
	t.Logf("en 10 min : %d clients, %d soignés, %d toilettés, %d opérations ; la clinique : %.3g /s (5 dernières min)",
		p.Served-served0, g.Levels["veto.soignes"], g.Levels["veto.toilettes"], g.Levels["veto.operations"], own/300)
	if p.Served-served0 < 50 || g.Levels["veto.soignes"] < 20 || g.Levels["veto.toilettes"] < 20 || g.Levels["veto.operations"] < 3 {
		t.Error("la clinique tourne mal")
	}
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Stock == 0 {
			t.Logf("armoire vide : %s", s.Name)
		}
	}
}
