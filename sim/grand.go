package sim

import "math"

// Le Grand Restaurant (29/12) : le cinquième restaurant, bâti comme le restaurant de la mer (setupResto :
// même cuisine, même salle, mêmes serveurs, pourboires, pause jeu fermé), sans terrasse, en bien plus grand :
// douze chefs, vingt et une tables.
//
// Chaque client prend une entrée, un plat et un dessert, servis l'un après l'autre : le plat une fois les
// entrées de la table mangées, le dessert une fois les plats mangés. Chaque table reçoit du sel, du poivre
// (un de chaque) et du vin rouge (une bouteille pour deux) : la desserte des serveurs les garde, les camions
// du port, de la ferme exotique et du domaine la remplissent. « Tout se fait sur place » : la cuisine reçoit
// les produits bruts (rien de tout prêt : les frites, la meringue, le sorbet, le feuilletage sont faits par
// les chefs), d'où des plats plus longs à préparer. Les chefs se débloquent trois par trois : une entrée, un
// plat et un dessert ensemble (rien n'est offert).
//
// Le poivre sert en cuisine (le pressé de foie gras) et sur les tables : deux palettes, une dans la réserve,
// une sur la desserte ; les camions remplissent la moins pleine (grandPallet), les commis ne se servent pas
// sur la desserte (pickJob).

// GrandDX : la salle bien plus large que celle de la crêperie (36 palettes en réserve, 12 postes, 21 tables).
const GrandDX = 2000.0

// GrandBase : le prix de la première entrée (+12 % d'un plat au suivant).
const GrandBase = 1.6e11

// GrandN : le nombre de plats (entrées, plats et desserts mêlés, par trois).
const GrandN = 12

// GrandDish : le plat n° k (k%3 : 0 une entrée, 1 un plat, 2 un dessert).
func GrandDish(k int) Item { return GrandFirst + Item(k) }

// GrandCourse : le service de ce plat du Grand Restaurant (0 entrée, 1 plat, 2 dessert ; -1 : pas un plat).
func GrandCourse(it Item) int {
	if it < GrandFirst || it >= GrandFirst+GrandN {
		return -1
	}
	return int(it-GrandFirst) % 3
}

var grandNames = []string{"Œufs mimosa", "Steak frites", "Salade de fruits",
	"Carpaccio de Saint-Jacques", "Cabillaud, riz et huîtres chaudes", "Poire Conférence au chocolat",
	"Tartare de langoustines royales", "Homard et pommes vapeur", "Meringue et sorbet coco",
	"Pressé de foie gras mi-cuit", "Filet de bœuf Aubrac au beurre noisette", "Mille-feuille"}

func init() {
	if GrandFirst+GrandN != NItems {
		panic("grand.go : NItems à mettre à jour (items.go)")
	}
	for k, n := range grandNames {
		Items[GrandDish(k)] = ItemInfo{n, niceRound(GrandBase * math.Pow(1.12, float64(k)))}
	}
}

// GrandStarters, GrandMains, GrandDesserts : les entrées, les plats et les desserts, dans l'ordre d'achat.
var (
	GrandStarters = []Item{GrandFirst, GrandFirst + 3, GrandFirst + 6, GrandFirst + 9}
	GrandMains    = []Item{GrandFirst + 1, GrandFirst + 4, GrandFirst + 7, GrandFirst + 10}
	GrandDesserts = []Item{GrandFirst + 2, GrandFirst + 5, GrandFirst + 8, GrandFirst + 11}
)

// les postes, par trois (entrée, plat, dessert) ; le coût d'un trio : celui de l'entrée (le plat et le
// dessert viennent avec)
var grandRecipes = []recipe{
	{"gr_mimosa", "Œufs mimosa", GrandFirst, []Item{Oeuf, HuileTournesol, Citron, Olive, Chou}, 9, 0, "Des œufs (ma ferme), une mayonnaise maison à l'huile de tournesol (huilerie) et au citron (ferme exotique), des olives (huilerie) et de la salade (ma ferme).", "ferme:poulailler,huilerie:presse_tournesol,exotique:citronnier,huilerie:olivier,ferme:chou"},
	{"gr_steak", "Steak frites", GrandFirst + 1, []Item{SteakHache, PommeDeTerre, HuileOlive}, 11, 0, "Un steak haché (boucherie) et des frites maison : pommes de terre (ma ferme) et huile d'olive (huilerie).", "boucherie:hache,ferme:pdt,huilerie:moulin_olive"},
	{"gr_fruits", "Salade de fruits", GrandFirst + 2, []Item{Pomme, Poire, Ananas, Cerise, Mure}, 9, 0, "Des pommes, des poires, des cerises et des mûres (ma ferme), de l'ananas (ferme exotique).", "ferme:pommier,ferme:poirier,exotique:ananas,ferme:cerisier,ferme:murier"},
	{"gr_carpaccio", "Carpaccio de Saint-Jacques", GrandFirst + 3, []Item{SaintJacques, Citron, Tomate}, 9, 0, "Des Saint-Jacques (port) en fines tranches, du citron (ferme exotique) et des tomates (ma ferme).", "port:stjacques,exotique:citronnier,ferme:tomate"},
	{"gr_cabillaud", "Cabillaud, riz et huîtres chaudes", GrandFirst + 4, []Item{Cabillaud, Riz, Huitre}, 12, 0, "Du cabillaud et des huîtres chaudes (port), du riz (ferme exotique).", "port:cabillaud,exotique:riz,port:huitres"},
	{"gr_poire", "Poire Conférence au chocolat", GrandFirst + 5, []Item{Poire, Chocolat}, 9, 0, "Une poire Conférence pochée (ma ferme), nappée de chocolat fondu (ferme exotique).", "ferme:poirier,exotique:chocolaterie"},
	{"gr_tartare", "Tartare de langoustines royales", GrandFirst + 6, []Item{Langoustine, Avocat, Citron}, 10, 0, "Des langoustines (port), de l'avocat et du citron (ferme exotique).", "port:langoustines,exotique:avocatier,exotique:citronnier"},
	{"gr_homard", "Homard et pommes vapeur", GrandFirst + 7, []Item{Homard, Beurre, PommeDeTerre}, 13, 0, "Un homard grillé (port), du beurre (crèmerie) et des pommes de terre vapeur (ma ferme).", "port:homards,cremerie:beurre,ferme:pdt"},
	{"gr_meringue", "Meringue et sorbet coco", GrandFirst + 8, []Item{Oeuf, SucrePoudre, NoixCoco}, 13, 0, "Une meringue maison (œufs de ma ferme, sucre de la ferme exotique) et un sorbet à la noix de coco (ferme exotique), faits en cuisine.", "ferme:poulailler,exotique:moulin_sucre,exotique:cocotier"},
	{"gr_foiegras", "Pressé de foie gras mi-cuit", GrandFirst + 9, []Item{FoieGras, Poivre, Figue, Whisky, Brioche}, 12, 0, "Du foie gras de canard (boucherie), du poivre (ferme exotique), des figues (ma ferme), du whisky (domaine) et de la brioche (boulangerie).", "boucherie:foie_gras,exotique:sechoir_poivre,ferme:figuier,domaine:whisky,boulangerie:brioches"},
	{"gr_filet", "Filet de bœuf Aubrac au beurre noisette", GrandFirst + 10, []Item{Steak, Beurre, PommeDeTerre, Carotte}, 14, 0, "Un filet de bœuf (boucherie) rôti au beurre noisette (crèmerie), des pommes de terre et des carottes (ma ferme).", "boucherie:steak,cremerie:beurre,ferme:pdt,ferme:carotte"},
	{"gr_millefeuille", "Mille-feuille", GrandFirst + 11, []Item{Lait, Oeuf, SucrePoudre, Farine, Vanille}, 15, 0, "Une pâte feuilletée et une crème pâtissière maison : lait, œufs, farine (ma ferme), sucre et vanille (ferme exotique).", "ferme:etable,ferme:poulailler,exotique:moulin_sucre,ferme:moulin,exotique:vanille"},
}

// grandTrioCost : le coût de chaque trio, l'entrée, le plat et le dessert ensemble.
var grandTrioCost = []float64{180000, 300000, 480000, 750000}

// grandTrioNames, grandTrioHints : les trios (une entrée, un plat, un dessert), tels qu'on les achète.
var grandTrioNames = []string{"Œufs mimosa, steak frites, salade de fruits", "Carpaccio, cabillaud, poire au chocolat",
	"Tartare, homard, meringue", "Foie gras, filet de bœuf, mille-feuille"}
var grandTrioHints = []string{
	"Trois chefs : les œufs mimosa (œufs, huile de tournesol, citron, olives, salade), le steak frites (steak haché, pommes de terre, huile d'olive) et la salade de fruits (pommes, poires, ananas, cerises, mûres).",
	"Trois chefs : le carpaccio de Saint-Jacques (Saint-Jacques, citron, tomates), le cabillaud au riz et aux huîtres chaudes, et la poire Conférence au chocolat.",
	"Trois chefs : le tartare de langoustines royales (langoustines, avocat, citron), le homard et ses pommes vapeur (homard, beurre, pommes de terre), la meringue et son sorbet coco (œufs, sucre, noix de coco).",
	"Trois chefs : le pressé de foie gras mi-cuit (foie gras, poivre, figues, whisky, brioche), le filet de bœuf Aubrac au beurre noisette (steak, beurre, pommes de terre, carottes) et le mille-feuille (lait, œufs, sucre, farine, vanille).",
}

// GrandTable : ce que la desserte apporte à chaque table (le sel et le poivre : un de chaque ; le vin
// rouge : une bouteille pour deux).
var GrandTable = []Item{Sel, Poivre, VinRouge}

// grandTableNeeds : ce qu'il faut avoir ouvert ailleurs pour que la desserte en ait.
var grandTableNeeds = map[Item]string{Sel: "port:marais", Poivre: "exotique:sechoir_poivre", VinRouge: "domaine:vin_rouge"}

// GrandInputs : la réserve de la cuisine (une palette par ingrédient), puis la desserte (sel, vin rouge ; le
// poivre de la desserte : une palette à part, setupResto).
var GrandInputs = []Item{Oeuf, HuileTournesol, Citron, Olive, Chou, SteakHache, PommeDeTerre, HuileOlive, Pomme, Poire,
	Ananas, Cerise, Mure, SaintJacques, Tomate, Cabillaud, Riz, Huitre, Chocolat, Langoustine, Avocat, Homard, Beurre,
	SucrePoudre, NoixCoco, FoieGras, Poivre, Figue, Whisky, Brioche, Steak, Carotte, Lait, Farine, Vanille, Sel, VinRouge}

// GrandPalW, GrandPalStep : les palettes de la réserve, plus étroites (36 ingrédients).
const (
	GrandPalW    = 118.0
	GrandPalStep = 140.0
)

var grandSpec = workshopSpec{
	id: "grand", name: "Le Grand Restaurant", price: 1, seed: 131,
	inputs: GrandInputs, recipes: grandRecipes,
	staff: "Commis", upBase: 20000, // (un par poste : douze)
	staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000, 3800000, 8000000, 17000000, 36000000, 75000000},
	sign:       "Comptoir", bio: "Fait maison", w: CrepW + GrandDX, perRow: 6, docks: []string{},
}

var grandCfg = &restoCfg{recipes: grandRecipes, base: -1, mains: GrandMains, sweets: GrandStarters, fridge: GrandTable}

// GrandCols, GrandRows : la salle (7 colonnes de 3 tables : 9 de 2, puis 12 de 4).
var (
	GrandCols = []float64{560, 1300, 2040, 2780, 3520, 4260, 5000}
	GrandRows = []float64{470, 820, 1170}
)

// GrandTwos : les premières tables, de 2 ; les suivantes, de 4.
const GrandTwos = 9

// grandTableCosts : chaque table plus chère que la précédente (+15 %).
func grandTableCost(n int) float64 { return math.Round(8000*math.Pow(1.15, float64(n))/100) * 100 }

// GrandWineMult, GrandSaltMult : leurs prix au restaurant (× le prix d'origine).
const (
	GrandWineMult = 6.0
	GrandSaltMult = 3.0
)

func newGrand(g *Game) *Place {
	// (le plat et le dessert n'ont pas de coût : la recette de l'entrée du trio les achète ; voir newMer)
	spec := grandSpec
	spec.recipes = append([]recipe{}, grandRecipes...)
	for i := range spec.recipes {
		spec.recipes[i].cost = grandTrioCost[i/3] / 3
	}
	p := newWorkshop(g, spec)
	setupResto(g, p, grandCfg)
	bundleUnlocks(g, p, grandRecipes, 3, grandTrioCost, grandTrioNames, grandTrioHints)
	return p
}

// grandIndex : le n° du poste de ce déblocage (-1 : pas un poste).
func grandIndex(id string) int {
	for i, r := range grandRecipes {
		if r.id == id {
			return i
		}
	}
	return -1
}

// grandPallet : (le poivre) la palette la moins pleine, de la réserve ou de la desserte (les camions).
func (p *Place) grandPallet(it Item) *Station {
	var best *Station
	for _, s := range p.byItem(it) {
		if s.Kind != Pallet || !s.Built {
			continue
		}
		if best == nil || float64(s.Pile)/float64(max(1, s.PileMax)) < float64(best.Pile)/float64(max(1, best.PileMax)) {
			best = s
		}
	}
	return best
}

// grandOrder : un habitant commande deux ou trois plats du Grand Restaurant (ceux qu'il propose).
func (g *Game) grandOrder() *Order {
	p := g.Place("grand")
	var its []Item
	for k := 0; k < GrandN; k++ {
		if p.crepMade(GrandDish(k)) {
			its = append(its, GrandDish(k))
		}
	}
	if len(its) < 3 {
		return nil
	}
	o := &Order{Who: g.orderPerson("grand"), At: "grand", Left: orderTime, Total: orderTime, Fast: 60}
	k := 2
	if len(its) >= 6 && g.rng.Float64() < 0.4 {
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

// GrandShowcase : (captures) un Grand Restaurant tout équipé, la réserve pleine, des clients à table
// (mode 2 : tout juste acheté).
func (g *Game) GrandShowcase(mode int) {
	p := g.Place("grand")
	p.Owned = true
	if mode == 2 {
		return
	}
	for id, st := range map[string]string{"domaine": "vin_rouge", "port": "marais", "exotique": "sechoir_poivre",
		"boucherie": "foie_gras", "cremerie": "beurre", "huilerie": "moulin_olive", "boulangerie": "brioches"} { // (les fournisseurs : leurs quais vers le Grand Restaurant)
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
