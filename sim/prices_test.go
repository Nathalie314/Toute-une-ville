package sim

import (
	"fmt"
	"math"
	"testing"
)

// TestPaliers : la règle des paliers (prices.go). Si ce test échoue après un ajout :
//   - un nouveau lieu : ajouter son coefficient à attendus (il est calculé par la règle) ;
//   - des marchandises ajoutées à un lieu existant : les anciens prix ne doivent pas baisser.
//     Monter extension[lieu] (prices.go) jusqu'à retrouver le coefficient attendu ; le test
//     vérifie aussi que le lieu reste dans la norme (tout débloquer coûte au plus 3 fois le
//     lieu suivant). S'il en sort, les nouvelles marchandises sont trop chères : baisser leurs prix.
func TestPaliers(t *testing.T) {
	// (30/12 : la fabrique de pâtes, après la pâtisserie : tous les lieux suivants coûtent deux fois plus, accepté ;
	// puis le restaurant italien, après le centre aquatique : de même ; 25/12 : la Saucière, après l'herboristerie : de même)
	attendus := map[string]float64{
		"cremerie": 2.857, "exotique": 0.9877, "boulangerie": 22.22, "glacier": 14.91, "port": 1.284, "elevage": 49.36,
		"boucherie": 43.15, "domaine": 90.25, "creperie": 76, "patisserie": 1506, "pates": 2233, "huilerie": 933.8, "herbo": 1162, "sauciere": 1.12e+04, "parc": 232, "pharma": 8708, "pizzeria": 2.41e+04, "salon": 1.922e+07, "zoo": 551.6, "aqua": 685.2, "italien": 2.41e+05, "aeroport": 1.046e+11, "animalerie": 5.046e+10, "veto": 9.19e+10, "cirque": 2.238e+11, "palais": 2.156e+05, "mine": 2.028e+05, "bijouterie": 9.432e+07, "japon": 1.783e+06, "fleuriste": 7.456e+06, "teinturerie": 1.058e+07, "parfumerie": 2.058e+07, "filature": 3.976e+07, "mode": 8.28e+06, "mer": 4.232e+08, "sylvi": 7.74e+08, "papeterie": 1.372e+09, "bricolage": 2.912e+09, "meubles": 5.488e+09, "hotel": 1.89e+09, "grand": 1.55e+10,
	}
	g := NewGame()
	for _, p := range g.Places {
		r := PriceRank(p.ID)
		if r < palierFrom {
			continue
		}
		want, ok := attendus[p.ID]
		if !ok {
			t.Errorf("%s : nouveau lieu, coefficient %.4g à ajouter à attendus", p.ID, p.Scale)
			continue
		}
		if math.Abs(p.Scale/want-1) > 0.01 {
			t.Errorf("%s : coefficient %.4g au lieu de %.4g (les prix du lieu ont bougé : voir extension, prices.go)", p.ID, p.Scale, want)
		}
		sum := 0.0
		for _, u := range p.Unlocks {
			sum += u.Cost
		}
		if k := sum / nextPrice(r); k > 3*palier/1.2 {
			t.Errorf("%s : tout débloquer coûte %.1f fois le lieu suivant (norme : %.1f) : nouvelles marchandises trop chères", p.ID, k, palier)
		}
	}
}

// TestSuperPaliers : au supermarché, les rayons des produits d'un lieu coûtent ensemble le
// quart de son prix d'achat, ses magasiniers la moitié (superPrices). Un nouveau produit
// vendu au supermarché doit avoir un lieu d'origine (SourceOf), sinon ses prix ne suivent pas.
func TestSuperPaliers(t *testing.T) {
	g := NewGame()
	sup := g.Place("super")
	ray, mag := map[string]float64{}, map[string]float64{}
	for _, u := range sup.Unlocks {
		var it Item
		if _, err := fmt.Sscanf(u.ID, "r_%d", &it); err == nil {
			id := g.SourceOf(it)
			if id == "" {
				t.Errorf("rayon %s : produit sans lieu d'origine", Items[it].Name)
			}
			ray[id] += u.Cost
		}
	}
	for _, z := range SuperZones {
		for _, u := range sup.ups {
			if u.Key != sup.key(teamKey(z.ID)) {
				continue
			}
			for l, it := range g.superOrder(z.Items) { // (le k-ième magasinier : le k-ième produit rencontré)
				if l < len(u.Costs) {
					mag[g.SourceOf(it)] += u.Costs[l]
				}
			}
		}
	}
	for id, r := range ray {
		_, pr := g.superSource(firstOf(g, id))
		if pr <= 0 {
			continue
		}
		// (15/12) au moins la règle : plus si un lieu commençait moins cher que la fin du précédent
		if r < superRayons*pr*0.95 {
			t.Errorf("%s : ses rayons coûtent %.3g au lieu d'au moins %.3g", id, r, superRayons*pr)
		}
		if mag[id] < superMagas*pr*0.95 {
			t.Errorf("%s : ses magasiniers coûtent %.3g au lieu d'au moins %.3g", id, mag[id], superMagas*pr)
		}
	}
	// (15/12, demande) dans chaque espace, dans l'ordre où on rencontre les produits, les prix montent
	for _, z := range SuperZones {
		prev := 0.0
		for _, it := range g.superOrder(z.Items) {
			for _, u := range sup.Unlocks {
				if u.ID == fmt.Sprintf("r_%d", it) && u.Cost > 0 {
					if u.Cost < prev {
						t.Errorf("espace %s : le rayon %s (%.0f) coûte moins que le précédent (%.0f)", z.ID, Items[it].Name, u.Cost, prev)
					}
					prev = u.Cost
				}
			}
		}
		for _, u := range sup.ups {
			if u.Key == sup.key(teamKey(z.ID)) {
				for l := 1; l < len(u.Costs) && l < len(z.Items); l++ {
					if u.Costs[l] < u.Costs[l-1] {
						t.Errorf("espace %s : le magasinier %d coûte moins que le précédent", z.ID, l+1)
					}
				}
			}
		}
	}
}

// firstOf : un produit vendu au supermarché qui vient du lieu id.
func firstOf(g *Game, id string) Item {
	for _, z := range SuperZones {
		for _, it := range z.Items {
			if g.SourceOf(it) == id {
				return it
			}
		}
	}
	return 0
}
