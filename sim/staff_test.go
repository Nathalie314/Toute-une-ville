package sim

import (
	"sort"
	"strings"
	"testing"
)

// La règle des employés : chacun coûte au plus la moitié de la machine de même rang.
func TestRegleEmployes(t *testing.T) {
	g := NewGame()
	g2 := NewGame() // (une deuxième partie : les prix ne doivent pas baisser deux fois)
	for _, p := range g.Places {
		if PriceRank(p.ID) < palierFrom {
			continue
		}
		var m, s []float64
		for _, u := range p.Unlocks {
			if u.Cost > 0 {
				m = append(m, u.Cost)
			}
		}
		if len(m) == 0 {
			continue
		}
		for _, u := range p.PlaceUpgrades() {
			if u.Pts != "" || !isStaffKey(strings.TrimPrefix(u.Key, p.ID+".")) {
				continue
			}
			u2 := g2.Place(p.ID).PlaceUpgrades()
			for l := 0; l < u.Max; l++ {
				s = append(s, u.Cost(l))
				for _, v := range u2 {
					if v.Key == u.Key && v.Cost(l) != u.Cost(l) {
						t.Errorf("%s niveau %d : %v puis %v", u.Key, l, u.Cost(l), v.Cost(l))
					}
				}
			}
		}
		sort.Float64s(m)
		sort.Float64s(s)
		for j, c := range s {
			if lim := m[min(j, len(m)-1)] / 2; c > lim*1.01 {
				t.Errorf("%s : employé n° %d à %v, plus que la moitié de la machine (%v)", p.ID, j+1, c, lim)
			}
		}
	}
}

// Un capitaine ne peut pas être placé sur un lieu en cours d'attaque.
func TestCapitaineAttaque(t *testing.T) {
	g := NewGame()
	g.Theft = &Theft{Place: "cremerie"}
	g.SetCamera(1, "cremerie")
	if g.PolCamera(1) == "cremerie" {
		t.Fatal("capitaine placé pendant l'attaque")
	}
	g.Theft.Fire = true // (un incendie n'empêche rien)
	g.SetCamera(1, "cremerie")
	if g.PolCamera(1) != "cremerie" {
		t.Fatal("capitaine refusé pendant un incendie")
	}
	g.Theft.Fire = false
	g.SetCamera(1, "cremerie") // (il y était déjà : rien ne change)
	if g.PolCamera(1) != "cremerie" {
		t.Fatal("le capitaine qui surveillait a perdu son lieu")
	}
}
