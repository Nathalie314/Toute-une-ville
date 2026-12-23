package sim

import (
	"math"
	"slices"
	"strings"
)

// Le restaurant de la mer (21/12) : le quatrième restaurant, bâti comme la crêperie (setupResto :
// même cuisine, même salle, mêmes serveurs, pourboires, pause jeu fermé), sans terrasse.
//
// Chaque client prend une entrée et un plat (pas de dessert) ; l'entrée est servie d'abord, le
// plat une fois l'entrée mangée. Chaque table reçoit une bouteille de vin blanc, une baguette et
// du beurre pour deux : la desserte des serveurs (côté salle) les garde, les camions du domaine, de
// la boulangerie et de la crèmerie la remplissent. Un chef par plat ; les commis lui portent les
// ingrédients, puis les plats finis sur le comptoir. Les plats se débloquent par deux : une entrée
// et un plat ensemble (rien n'est offert).

// MerDX : la salle plus large que celle de la crêperie (19 palettes en réserve, une desserte).
const MerDX = 400.0

// MerBase : le prix de la première entrée (+12 % d'un plat au suivant).
const MerBase = 4.3e9

// MerN : le nombre de plats (entrées et plats mêlés, par paires).
const MerN = 8

// MerDish : le plat n° k (pair : une entrée ; impair : un plat).
func MerDish(k int) Item { return MerFirst + Item(k) }

// IsMerStarter : une entrée du restaurant de la mer.
func IsMerStarter(it Item) bool { return it >= MerFirst && it < MerFirst+MerN && (it-MerFirst)%2 == 0 }

// IsMerMain : un plat du restaurant de la mer.
func IsMerMain(it Item) bool { return it >= MerFirst && it < MerFirst+MerN && (it-MerFirst)%2 == 1 }

var merNames = []string{"Plateau d'huîtres", "Brandade de morue", "Saint-Jacques à la mangue", "Moules frites",
	"Salade de gambas", "Tartare saumon-thon", "Rillettes de sardines", "Pavé de saumon au miel"}

func init() {
	for k, n := range merNames {
		Items[MerDish(k)] = ItemInfo{n, niceRound(MerBase * math.Pow(1.12, float64(k)))}
	}
}

// MerStarters, MerMains : les entrées et les plats, dans l'ordre d'achat.
var MerStarters = []Item{MerFirst, MerFirst + 2, MerFirst + 4, MerFirst + 6}
var MerMains = []Item{MerFirst + 1, MerFirst + 3, MerFirst + 5, MerFirst + 7}

// les postes, par paires (entrée, plat) ; le coût d'une paire : celui de l'entrée (le plat vient avec)
var merRecipes = []recipe{
	{"mer_huitres", "Plateau d'huîtres", MerFirst, []Item{Huitre, Citron}, 5, 60000, "Des huîtres (port) et du citron (ferme exotique).", "port:huitres,exotique:citronnier"},
	{"mer_brandade", "Brandade de morue", MerFirst + 1, []Item{Cabillaud, PommeDeTerre, HuileOlive}, 7, 0, "Du cabillaud (port), des pommes de terre (ma ferme) et de l'huile d'olive (huilerie).", "port:cabillaud,ferme:pdt,huilerie:moulin_olive"},
	{"mer_stjacques", "Saint-Jacques à la mangue", MerFirst + 2, []Item{SaintJacques, Mangue}, 6, 100000, "Des coquilles Saint-Jacques (port) sur un lit de mangue (ferme exotique).", "port:stjacques,exotique:manguier"},
	{"mer_moules", "Moules frites", MerFirst + 3, []Item{Moule, PommeDeTerre, HuileTournesol}, 7, 0, "Des moules (port), des frites : pommes de terre (ma ferme) et huile de tournesol (huilerie).", "port:moules,ferme:pdt,huilerie:presse_tournesol"},
	{"mer_gambas", "Salade de gambas", MerFirst + 4, []Item{Gambas, Tomate, Orange}, 6, 160000, "Des gambas (port), des tomates (ma ferme) et des oranges (ferme exotique).", "port:gambas,ferme:tomate,exotique:oranger"},
	{"mer_tartare", "Tartare saumon-thon", MerFirst + 5, []Item{Saumon, Thon, Citron}, 7, 0, "Du saumon et du thon (port), du citron (ferme exotique).", "port:saumon,port:thon,exotique:citronnier"},
	{"mer_rillettes", "Rillettes de sardines", MerFirst + 6, []Item{Sardine, FromageBlanc}, 6, 250000, "Des sardines (port) et du fromage blanc (crèmerie).", "port:sardine,cremerie:fromage_blanc"},
	{"mer_pave", "Pavé de saumon au miel", MerFirst + 7, []Item{Saumon, Miel, Chou, Riz}, 8, 0, "Du saumon (port), du miel et de la salade (ma ferme), du riz (ferme exotique).", "port:saumon,ferme:ruche,ferme:chou,exotique:riz"},
}

// merPairCost : le coût de chaque paire, l'entrée et le plat ensemble (deux fois le prix d'un poste).
var merPairCost = []float64{120000, 200000, 320000, 500000}

// merPairNames, merPairHints : les paires (une entrée et un plat), telles qu'on les achète.
var merPairNames = []string{"Huîtres et brandade", "Saint-Jacques et moules frites", "Gambas et tartare", "Rillettes et pavé de saumon"}
var merPairHints = []string{
	"Une entrée et un plat : le plateau d'huîtres (huîtres du port, citron de la ferme exotique) et la brandade de morue (cabillaud du port, pommes de terre de ma ferme, huile d'olive de l'huilerie).",
	"Une entrée et un plat : les Saint-Jacques sur un lit de mangue (port, ferme exotique) et les moules frites (moules du port, pommes de terre de ma ferme, huile de tournesol de l'huilerie).",
	"Une entrée et un plat : la salade de gambas (gambas du port, tomates de ma ferme, oranges de la ferme exotique) et le tartare saumon-thon (port, citron de la ferme exotique).",
	"Une entrée et un plat : les rillettes de sardines (sardines du port, fromage blanc de la crèmerie) et le pavé de saumon rôti au miel (saumon du port, miel et salade de ma ferme, riz de la ferme exotique).",
}

// MerInputs : la réserve de la cuisine (une palette par ingrédient), puis la desserte des serveurs
// (vin blanc, baguettes, beurre : en salle).
var MerInputs = []Item{Huitre, Citron, Cabillaud, PommeDeTerre, HuileOlive, SaintJacques, Mangue, Moule, HuileTournesol,
	Gambas, Tomate, Orange, Saumon, Thon, Sardine, FromageBlanc, Miel, Chou, Riz, VinBlanc, Pain, Beurre}

// MerTable : ce que la desserte apporte à chaque table (un pour deux).
var MerTable = []Item{VinBlanc, Pain, Beurre}

var merSpec = workshopSpec{
	id: "mer", name: "Le restaurant de la mer", price: 1, seed: 113,
	inputs: MerInputs, recipes: merRecipes,
	staff: "Commis", staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000, 3800000}, upBase: 20000, // (un par poste)
	sign: "Comptoir", bio: "Pêche du jour", w: CrepW + MerDX, perRow: 4, docks: []string{},
}

var merCfg = &restoCfg{recipes: merRecipes, base: -1, mains: MerMains, sweets: MerStarters, fridge: MerTable}

// MerMainDelay : les plats arrivent ce temps après la fin des entrées (en secondes).
const MerMainDelay = 6.0

// MerWineMult, MerBreadMult, MerButterMult : leurs prix au restaurant (× le prix d'origine).
const (
	MerWineMult   = 6.0
	MerBreadMult  = 3.0
	MerButterMult = 3.0
)

func newMer(g *Game) *Place {
	// (les plats n'ont pas de coût : la recette de l'entrée de la paire les achète ; newWorkshop
	// laisserait le poste du plat « déjà là » : on lui donne un coût, puis on le rattache à l'entrée)
	spec := merSpec
	spec.recipes = append([]recipe{}, merRecipes...)
	for i := range spec.recipes {
		spec.recipes[i].cost = merPairCost[i/2] / 2
	}
	p := newWorkshop(g, spec)
	setupResto(g, p, merCfg)
	bundleUnlocks(g, p, merRecipes, 2, merPairCost, merPairNames, merPairHints)
	return p
}

// bundleUnlocks : les postes d'un restaurant s'achètent par groupes de « step » (la mer : une entrée et un
// plat ; le Grand Restaurant, 29/12 : une entrée, un plat et un dessert) ; le premier poste du groupe les
// construit tous, chaque groupe après le précédent (rien n'est offert).
func bundleUnlocks(g *Game, p *Place, recipes []recipe, step int, cost []float64, names, hints []string) {
	done := func(id string) bool { u := p.unlock(id); return u != nil && u.Done }
	index := func(id string) int {
		for i, r := range recipes {
			if r.id == id {
				return i
			}
		}
		return -1
	}
	var keep []*Unlock
	for _, u := range p.Unlocks {
		i := index(u.ID)
		switch {
		case i < 0:
			keep = append(keep, u)
		case i%step != 0:
			first := recipes[i-i%step].id
			if s := p.Station(u.ID); s != nil {
				s.Unlock = first
			}
			for _, sh := range p.byItem(recipes[i].out) {
				if sh.Kind == Shelf {
					sh.Unlock = first
				}
			}
		default:
			u.Cost = cost[i/step]
			u.Name, u.Hint = names[i/step], hints[i/step]
			var parts []string
			for k := i; k < i+step && k < len(recipes); k++ {
				parts = append(parts, recipes[k].needs)
			}
			need := strings.Join(parts, ",")
			prev := ""
			if i >= step {
				prev = recipes[i-step].id
			}
			u.Locked = needsText(need)
			uu := u
			u.Requires = func() bool {
				if prev != "" && !done(prev) {
					return false
				}
				// (cinq ou six choses à ouvrir ailleurs : la bulle ne dit que celles qui manquent encore)
				var miss []string
				for _, n := range strings.Split(need, ",") {
					if !g.needsMet(n) && !slices.Contains(miss, n) {
						miss = append(miss, n)
					}
				}
				if len(miss) > 0 {
					uu.Locked = needsText(strings.Join(miss, ","))
				}
				return len(miss) == 0
			}
			keep = append(keep, u)
		}
	}
	p.Unlocks = keep
}

// merIndex : le n° du poste de ce déblocage (-1 : pas un poste).
func merIndex(id string) int {
	for i, r := range merRecipes {
		if r.id == id {
			return i
		}
	}
	return -1
}

// merOrder : un habitant commande deux ou trois plats du restaurant de la mer (ceux qu'il propose).
func (g *Game) merOrder() *Order {
	p := g.Place("mer")
	var its []Item
	for k := 0; k < MerN; k++ {
		if p.crepMade(MerDish(k)) {
			its = append(its, MerDish(k))
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("mer"), At: "mer", Left: orderTime, Total: orderTime, Fast: 60}
	k := 2
	if len(its) >= 4 && g.rng.Float64() < 0.4 {
		k = 3
	}
	used := map[Item]bool{}
	value := 0.0
	for len(o.Lines) < k {
		it := its[g.rng.Intn(len(its))]
		if used[it] {
			continue
		}
		used[it] = true
		n := 2 + g.rng.Intn(4)
		o.Lines = append(o.Lines, OrderLine{It: it, N: n})
		value += Items[it].Price * float64(n)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// MerShowcase : (captures) un restaurant de la mer tout équipé, la réserve pleine, des clients à table
// (mode 2 : tout juste acheté).
func (g *Game) MerShowcase(mode int) {
	p := g.Place("mer")
	p.Owned = true
	if mode == 2 {
		return
	}
	for id, st := range map[string]string{"domaine": "vin_blanc", "boulangerie": "four_baguette", "cremerie": "beurre"} {
		q := g.Place(id)
		q.Owned = true
		for _, u := range q.Unlocks {
			if u.ID == st && !u.Done {
				q.complete(u)
			}
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	for i := 0; i < 30*150; i++ {
		if i%300 == 0 {
			for _, st := range p.Stations {
				if st.Kind == Pallet {
					st.Pile = st.PileMax
				}
			}
		}
		p.step(1.0/30, true)
	}
}
