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
	// puis le restaurant italien, après le centre aquatique : de même ; 25/12 : la Saucière, après l'herboristerie : de même ;
	// 25/12, la règle des gains : la courbe commence à 1 000 000 au lieu de 500 000, tous les coefficients × 2 ;
	// 50 000 puis 1 000 000 le même jour)
	attendus := map[string]float64{
		"cremerie": 5.714, "exotique": 1.975, "boulangerie": 44.44, "glacier": 29.82, "port": 2.568, "elevage": 98.72,
		"boucherie": 86.3, "domaine": 180.5, "creperie": 152, "patisserie": 3012, "pates": 4466, "huilerie": 1868, "herbo": 2324, "sauciere": 2.24e+04, "parc": 464, "pharma": 1.742e+04, "pizzeria": 4.82e+04, "salon": 3.844e+07, "zoo": 1103, "aqua": 1370, "italien": 4.82e+05, "aeroport": 2.092e+11, "animalerie": 1.009e+11, "veto": 1.838e+11, "cirque": 4.476e+11, "palais": 4.312e+05, "mine": 4.056e+05, "bijouterie": 1.886e+08, "japon": 3.566e+06, "fleuriste": 1.491e+07, "teinturerie": 2.116e+07, "parfumerie": 4.116e+07, "filature": 7.952e+07, "mode": 1.656e+07, "mer": 8.464e+08, "sylvi": 1.548e+09, "papeterie": 2.744e+09, "bricolage": 5.824e+09, "meubles": 1.098e+10, "hotel": 3.78e+09, "grand": 3.1e+10,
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
					mag[g.SourceOf(it)] += u.Costs[l] * sup.scale1() // (le coefficient du supermarché s'y ajoute : handScale)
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
