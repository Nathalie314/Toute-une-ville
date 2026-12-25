package sim

import (
	"strings"
	"testing"
)

// TestCirque : le cirque tout équipé donne ses séances (toutes les familles passent), vend billets et friandises,
// et rapporte à peu près deux fois la clinique vétérinaire ; chaque objet a son lieu d'origine, chaque besoin existe.
func TestCirque(t *testing.T) {
	g := NewGame()
	for it, src := range cirqSource {
		if g.SourceOf(it) == "" {
			t.Fatalf("%s : pas de lieu d'origine", Items[it].Name)
		}
		id, st, _ := strings.Cut(src, ":")
		if !g.Place(id).hasUnlockOrStation(st) {
			t.Fatalf("%q n'existe pas", src)
		}
	}
	for _, tt := range CirqTreats {
		id, st, _ := strings.Cut(tt.Need, ":")
		if g.SourceOf(tt.It) == "" || !g.Place(id).hasUnlockOrStation(st) {
			t.Fatalf("%q n'existe pas", tt.Need)
		}
	}
	vet := func() float64 {
		g := NewGame()
		g.VetShowcase(1)
		p := g.Place("veto")
		p.Rep = 5
		g.Cur = p
		for i := 0; i < 30*600; i++ {
			if i%900 == 0 {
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
		return own / 300
	}()
	g.CirqShowcase(1)
	p := g.Place("cirque")
	p.Rep = 5
	g.Cur = p
	s0, n0 := g.Levels["cirque.seances"], g.Levels["cirque.numeros"]
	for i := 0; i < 30*600; i++ {
		if i%900 == 0 { // (les fournisseurs ne fabriquent rien : on remplit les réserves)
			for _, s := range p.Stations {
				if s.Built && s.Kind == Pallet {
					s.Pile = s.PileMax
				}
				if s.Built && s.Kind == Shelf {
					s.Stock = s.StockMax
				}
			}
		}
		g.Step(1.0 / 30)
	}
	own := 0.0
	for _, x := range g.income {
		if x.place == "cirque" && x.t >= g.T-300 {
			own += x.a
		}
	}
	t.Logf("en 10 min : %d séances, %d numéros, %d billets, %d friandises, %d spectateurs ; le cirque : %.3g /s, la clinique : %.3g /s (×%.2f)",
		g.Levels["cirque.seances"]-s0, g.Levels["cirque.numeros"]-n0, g.Levels["cirque.billets"], g.Levels["cirque.friandises"],
		g.Levels["cirque.spectateurs"], own/300, vet, own/300/vet)
	if g.Levels["cirque.seances"]-s0 < 1 || g.Levels["cirque.numeros"]-n0 < 12 || g.Levels["cirque.friandises"] < 20 {
		t.Error("le cirque tourne mal")
	}
	if r := own / 300 / vet; r < 1.5 || r > 5 { // (25/12 : les deux coefficients sont réglés par la règle des gains,
		// chacun mesuré dans sa propre partie ; ici, stocks pleins, le cirque profite davantage)
		t.Errorf("le cirque rapporte ×%.2f la clinique (attendu : entre ×1,5 et ×5)", r)
	}
}

// hasUnlockOrStation : ce lieu a-t-il cet achat, ou ce poste ?
func (p *Place) hasUnlockOrStation(id string) bool {
	if p.Station(id) != nil {
		return true
	}
	for _, u := range p.Unlocks {
		if u.ID == id {
			return true
		}
	}
	return false
}
