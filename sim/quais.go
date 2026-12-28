package sim

import "math"

const dockTie = 5e-5 // (voir arrangeDocks)

// (31/12, demande : « regarde les quais de chargement dans tous les lieux pour rentabiliser le déplacement des
// drones ») arrangeDocks : les quais d'un lieu gardent leurs emplacements (la rangée reste telle qu'elle a été
// dessinée), mais chacun prend celui où les drones des étals qu'il sert volent le moins (étal → quai → base) :
// la meilleure répartition possible (méthode hongroise). Les camions suivent leur quai ; la sauvegarde ne
// connaît que les noms des quais : rien ne change pour elle. Chaque étal compte autant que de machines s'en servent
// là-bas (dockWeight).
func (p *Place) arrangeDocks() {
	var docks []*Station
	for _, s := range p.Stations {
		if s.Kind == Dock {
			docks = append(docks, s)
		}
	}
	n := len(docks)
	if n < 2 {
		return
	}
	type slot struct {
		body, zone Rect
		north      bool
	}
	slots := make([]slot, n)
	for i, q := range docks {
		slots[i] = slot{q.Body, q.Zone, q.North}
	}
	cost := make([][]float64, n)
	for i, q := range docks {
		cost[i] = make([]float64, n)
		served := p.dockShelves(q)
		for k, sl := range slots {
			c := sl.zone.C()
			for _, s := range served {
				above := V{s.Body.C().X, s.Body.Y - 10}
				d := above.Sub(c).Len() + c.Sub(s.DronePad().C()).Len()
				// (28/12/2026, sa remarque sur le quai de la crèmerie, envoyé tout en bas, à l'opposé du sel : les quais
				// d'un seul produit coûtaient presque autant partout) un petit départage : un long vol compte un peu
				// plus que deux courts, donc à égalité, le quai dont le produit est le plus loin passe devant
				cost[i][k] += p.dockWeight(q, s.Item) * (d + d*d*dockTie)
			}
		}
	}
	for i, k := range hungarian(cost) {
		docks[i].Body, docks[i].Zone, docks[i].North = slots[k].body, slots[k].zone, slots[k].north
	}
}

// dockWeight : (27/12, demande : « si un élément est utile pour 10 machines sur 15, il doit compter plus qu'un
// élément utile dans seulement une seule ! ») le poids d'un produit pour un quai : le nombre de machines du lieu
// d'arrivée qui s'en servent (au moins 1 : un rayon du supermarché, une palette sans machine).
func (p *Place) dockWeight(q *Station, it Item) float64 {
	n := 0
	if to := p.g.Place(q.To); to != nil {
		for _, x := range to.Stations {
			for _, in := range x.Inputs {
				if in == it {
					n++
					break
				}
			}
		}
	}
	return math.Max(1, float64(n))
}

// dockShelves : les étals de ce lieu dont le produit peut partir par ce quai (le lieu d'arrivée a une palette pour
// lui, même pas encore achetée ; au supermarché, un rayon).
func (p *Place) dockShelves(q *Station) []*Station {
	to := p.g.Place(q.To)
	if to == nil {
		return nil
	}
	var out []*Station
	for _, s := range p.Stations {
		if s.Kind != Shelf {
			continue
		}
		ok := false
		if to.ID == "super" {
			for _, u := range to.Unlocks {
				ok = ok || u.ID == "r_"+itoa(int(s.Item))
			}
		} else {
			for _, x := range to.Stations {
				ok = ok || x.Kind == Pallet && (x.Item == s.Item || to.Zoo != nil && s.Item == Boeuf && x.Item == ViandeZoo)
			}
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

// hungarian : la répartition (ligne i → colonne a[i]) d'une matrice carrée de coûts qui coûte le moins.
func hungarian(c [][]float64) []int {
	n := len(c)
	u, v := make([]float64, n+1), make([]float64, n+1)
	pr, way := make([]int, n+1), make([]int, n+1) // pr[j] : la ligne (1…n) placée sur la colonne j
	for i := 1; i <= n; i++ {
		pr[0] = i
		j0 := 0
		minv := make([]float64, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = math.Inf(1)
		}
		for {
			used[j0] = true
			i0, delta, j1 := pr[j0], math.Inf(1), 0
			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				if cur := c[i0-1][j-1] - u[i0] - v[j]; cur < minv[j] {
					minv[j], way[j] = cur, j0
				}
				if minv[j] < delta {
					delta, j1 = minv[j], j
				}
			}
			for j := 0; j <= n; j++ {
				if used[j] {
					u[pr[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if pr[j0] == 0 {
				break
			}
		}
		for j0 != 0 {
			j1 := way[j0]
			pr[j0] = pr[j1]
			j0 = j1
		}
	}
	a := make([]int, n)
	for j := 1; j <= n; j++ {
		if pr[j] > 0 {
			a[pr[j]-1] = j - 1
		}
	}
	return a
}
