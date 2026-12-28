package sim

import "math"

// La règle des temps (28/12/2026). Sa remarque : à la crèmerie, les fromages de chèvre et de brebis « avancent
// beaucoup moins vite que les autres » ; puis « ça me paraîtrait normal, par exemple, que la vitesse de production
// dépende du nombre d'ingrédients. Plus la marchandise est compliquée à produire (beaucoup d'ingrédients) et plus il
// faut du temps » ; « Oui ta proposition ».
//
// Puis (son exemple : à la ferme d'élevage, le poulailler prend du maïs, « ingrédient de base » ; l'abattoir prend
// du poulet, « un ingrédient transformé une fois » : « Le poulet pourrait "valoir" plus que le maïs ») : un
// ingrédient compte 1, plus un tiers par transformation qu'il a déjà subie (sa profondeur : 0 pour ce qui pousse,
// se pêche, se creuse ; une machine donne 1 de plus que le plus profond de ses ingrédients).
//
// Chaque lieu garde son rythme (T, le temps d'une marchandise d'un seul ingrédient de base : la moyenne de ses
// machines d'avant, ramenées à celle-là) ; la complexité c d'une recette est la somme de ses ingrédients :
//
//	temps = T × (1 + (c − 1) / 3)
//
// Plus aucun temps de machine écrit à la main ne compte. À part : les rangements (ce qui entre ressort tel quel :
// casiers du fleuriste, tas du parc à grumes, réserves), les laboratoires de la pharmacie (au rythme des
// explorateurs) et les machines dont le temps suit leurs arbres (sève, brou, feuilles de mûrier).
func timeRuleSkip(p *Place, s *Station) bool {
	if s.Kind != Machine || len(s.Inputs) == 0 || passThrough(s) {
		return true
	}
	switch {
	case p.ID == "pharma":
		return true
	case s.ID == "seve" || s.ID == "brou" || s.ID == "feuilles":
		return true
	}
	return false
}

// TimeRuleMult : le temps d'une recette de complexité c, en temps d'une recette d'un ingrédient de base.
func TimeRuleMult(c float64) float64 { return 1 + math.Max(0, c-1)/3 }

// itemDepth : le nombre de transformations d'un produit (0 : il pousse, se pêche, se creuse… ; une machine : 1 de
// plus que le plus profond de ses ingrédients). Les rangements ne transforment rien.
func (g *Game) itemDepth(it Item, memo map[Item]int, seen map[Item]bool) int {
	if d, ok := memo[it]; ok {
		return d
	}
	if seen[it] { // (une boucle : on s'arrête là)
		return 0
	}
	seen[it] = true
	d := 0
	for _, p := range g.Places {
		for _, s := range p.Stations {
			if s.Kind != Machine || len(s.Inputs) == 0 || passThrough(s) || (s.Item != it && !(s.Two && s.Item2 == it)) {
				continue
			}
			for _, in := range s.Inputs {
				d = max(d, 1+g.itemDepth(in, memo, seen))
			}
		}
	}
	memo[it] = d
	return d
}

// recipeComplexity : la somme de ses ingrédients (chacun 1, plus un tiers par transformation).
func (g *Game) recipeComplexity(s *Station, memo map[Item]int) float64 {
	c := 0.0
	for _, in := range s.Inputs {
		c += 1 + float64(g.itemDepth(in, memo, map[Item]bool{}))/3
	}
	return c
}

// PlaceRhythm : le rythme d'un lieu (T), calculé une fois.
var PlaceRhythm = map[string]float64{}

func (g *Game) applyTimeRule() {
	memo := map[Item]int{}
	for _, p := range g.Places {
		T, ok := PlaceRhythm[p.ID]
		if !ok {
			sum, n := 0.0, 0
			for _, s := range p.Stations {
				if timeRuleSkip(p, s) {
					continue
				}
				sum += s.Time / TimeRuleMult(g.recipeComplexity(s, memo))
				n++
			}
			if n == 0 {
				continue
			}
			T = math.Round(sum/float64(n)*10) / 10
			PlaceRhythm[p.ID] = T
		}
		for _, s := range p.Stations {
			if !timeRuleSkip(p, s) {
				s.Time = math.Round(T*TimeRuleMult(g.recipeComplexity(s, memo))*10) / 10
			}
		}
	}
}
