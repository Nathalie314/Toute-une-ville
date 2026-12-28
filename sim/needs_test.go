package sim

import (
	"strings"
	"testing"
)

// TestNeedsExistent (28/12) : ce qu'un achat attend d'un autre lieu (« port:sardine ») existe bien là-bas, machine ou
// achat ; sinon l'achat ne s'ouvre jamais (les rillettes de sardines du restaurant de la mer attendaient
// « port:sardine », qui n'existe pas : les sardines du port sont là dès le départ).
func TestNeedsExistent(t *testing.T) {
	g := NewGame()
	for _, p := range g.Places {
		for _, u := range p.Unlocks {
			if u.Need == "" {
				continue
			}
			for _, n := range strings.Split(u.Need, ",") {
				id, st, _ := strings.Cut(n, ":")
				q := g.Place(id)
				if q == nil {
					t.Errorf("%s, %s : lieu inconnu (%s)", p.ID, u.ID, n)
					continue
				}
				if st == "" {
					continue
				}
				ok := q.Station(st) != nil
				for _, v := range q.Unlocks {
					ok = ok || v.ID == st
				}
				if !ok {
					t.Errorf("%s, %s : %s n'existe pas", p.ID, u.ID, n)
				}
			}
		}
	}
}
