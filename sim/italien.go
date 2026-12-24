package sim

import "math"

// Le restaurant italien (30/12) : le troisième restaurant, juste après le centre aquatique, bâti comme le
// restaurant de la mer (setupResto : même cuisine, même salle, mêmes serveurs, pourboires, pause jeu fermé),
// sans terrasse. « Ni entrée, ni dessert. Juste des pâtes. On y va que pour ça. »
//
// Chaque client prend une assiette de pâtes et une bière (« Pas de pain. Ça fait trop avec les pâtes. L'eau
// est sous-entendue partout. »). Les pâtes sèches arrivent de la fabrique de pâtes ; les sauces sont faites
// sur place avec les produits bruts de la ville. Un chef par plat ; les plats s'achètent un par un, du plus
// simple au plus riche (rien n'est offert). Pas de commandes (comme les autres restaurants depuis le 29/12).

// ItalDX : la salle plus large que celle de la crêperie (28 palettes en réserve, 12 postes, 15 tables).
const ItalDX = 1400.0

// ItalBase : le prix du premier plat (+12 % d'un plat au suivant).
const ItalBase = 1.0e6

// ItalN : le nombre de plats.
const ItalN = 12

// ItalDish : le plat n° k.
func ItalDish(k int) Item { return ItalFirst + Item(k) }

// IsItalDish : un plat du restaurant italien.
func IsItalDish(it Item) bool { return it >= ItalFirst && it < ItalFirst+ItalN }

var italNames = []string{"Spaghetti bolognaise", "Spaghetti carbonara", "Penne all'arrabbiata", "Macaronis au fromage gratinés",
	"Farfalle jambon-crème", "Rigatoni aux courgettes", "Fusilli au pesto", "Tagliatelles crème-saumon",
	"Linguine aux palourdes", "Raviolis sauce tomate", "Tortellinis crème-fromage", "Lasagnes bolognaises"}

func init() {
	if ItalFirst+ItalN != AnimFirst {
		panic("italien.go : AnimFirst à mettre à jour (items.go)")
	}
	for k, n := range italNames {
		Items[ItalDish(k)] = ItemInfo{n, niceRound(ItalBase * math.Pow(1.12, float64(k)))}
	}
	for k := range italRecipes {
		italRecipes[k].cost = niceRound(30000 * math.Pow(1.3, float64(k)))
	}
}

// ItalDishes : les plats, dans l'ordre d'achat.
var ItalDishes = func() []Item {
	var l []Item
	for k := 0; k < ItalN; k++ {
		l = append(l, ItalDish(k))
	}
	return l
}()

// les postes (un chef par plat), dans l'ordre d'achat ; les coûts : init
var italRecipes = []recipe{
	{"it_bolo", "Spaghetti bolognaise", ItalFirst, []Item{Spaghetti, SteakHache, Tomate}, 8, 0, "Des spaghetti (fabrique de pâtes), une sauce au steak haché (boucherie) et aux tomates (ma ferme).", "pates:presse_spaghetti,boucherie:hache,ferme:tomate"},
	{"it_carbo", "Spaghetti carbonara", ItalFirst + 1, []Item{Spaghetti, Oeuf, Jambon, Fromage}, 8, 0, "Des spaghetti (fabrique de pâtes), des œufs (ma ferme), du jambon (boucherie) et du fromage (crèmerie).", "pates:presse_spaghetti,ferme:poulailler,boucherie:jambon,cremerie:fromage"},
	{"it_arrabbiata", "Penne all'arrabbiata", ItalFirst + 2, []Item{Penne, Tomate, Poivre, HuileOlive}, 8, 0, "Des penne (fabrique de pâtes), une sauce tomate (ma ferme) bien poivrée (ferme exotique), à l'huile d'olive (huilerie).", "pates:presse_penne,ferme:tomate,exotique:sechoir_poivre,huilerie:moulin_olive"},
	{"it_macaronis", "Macaronis au fromage gratinés", ItalFirst + 3, []Item{Macaronis, Fromage, FromageChevre, FromageBrebis}, 9, 0, "Des macaronis (fabrique de pâtes) gratinés aux trois fromages de la crèmerie : vache, chèvre et brebis.", "pates:presse_macaronis,cremerie:fromage,cremerie:fromage_chevre,cremerie:fromage_brebis"},
	{"it_farfalle", "Farfalle jambon-crème", ItalFirst + 4, []Item{Farfalle, Jambon, Creme}, 8, 0, "Des farfalle (fabrique de pâtes), du jambon (boucherie) et de la crème (crèmerie).", "pates:presse_farfalle,boucherie:jambon,cremerie:creme"},
	{"it_rigatoni", "Rigatoni aux courgettes", ItalFirst + 5, []Item{Rigatoni, Courgette, HuileOlive}, 8, 0, "Des rigatoni (fabrique de pâtes), des courgettes (ma ferme) poêlées à l'huile d'olive (huilerie).", "pates:presse_rigatoni,ferme:courgette,huilerie:moulin_olive"},
	{"it_pesto", "Fusilli au pesto", ItalFirst + 6, []Item{Fusilli, Basilic, HuileOlive, Noix, Fromage}, 9, 0, "Des fusilli (fabrique de pâtes) et un pesto maison : basilic (herboristerie), huile d'olive et noix (huilerie), fromage (crèmerie).", "pates:presse_fusilli,herbo:basilic,huilerie:moulin_olive,huilerie:noyer,cremerie:fromage"},
	{"it_saumon", "Tagliatelles crème-saumon", ItalFirst + 7, []Item{Tagliatelles, Creme, Saumon}, 9, 0, "Des tagliatelles (fabrique de pâtes), de la crème (crèmerie) et du saumon (port).", "pates:presse_tagliatelles,cremerie:creme,port:saumon"},
	{"it_palourdes", "Linguine aux palourdes", ItalFirst + 8, []Item{Linguine, Palourde, VinBlanc, HuileOlive}, 10, 0, "Des linguine (fabrique de pâtes), des palourdes (port) au vin blanc (domaine) et à l'huile d'olive (huilerie).", "pates:presse_linguine,port:palourdes,domaine:vin_blanc,huilerie:moulin_olive"},
	{"it_raviolis", "Raviolis sauce tomate", ItalFirst + 9, []Item{Raviolis, Tomate, Basilic}, 9, 0, "Des raviolis (fabrique de pâtes), une sauce tomate (ma ferme) au basilic (herboristerie).", "pates:presse_raviolis,ferme:tomate,herbo:basilic"},
	{"it_tortellinis", "Tortellinis crème-fromage", ItalFirst + 10, []Item{Tortellinis, Creme, Fromage}, 9, 0, "Des tortellinis (fabrique de pâtes), de la crème et du fromage (crèmerie).", "pates:presse_tortellinis,cremerie:creme,cremerie:fromage"},
	{"it_lasagnes", "Lasagnes bolognaises", ItalFirst + 11, []Item{Lasagnes, SteakHache, Tomate, Lait, Fromage}, 12, 0, "Des lasagnes (fabrique de pâtes) cuites au four : steak haché (boucherie), tomates et lait de la béchamel (ma ferme), fromage gratiné (crèmerie).", "pates:presse_lasagnes,boucherie:hache,ferme:tomate,ferme:etable,cremerie:fromage"},
}

// ItalTable : ce que la desserte apporte à chaque client (une bière chacun).
var ItalTable = []Item{Biere}

// ItalInputs : la réserve de la cuisine (une palette par ingrédient), puis la desserte (la bière).
var ItalInputs = []Item{Spaghetti, SteakHache, Tomate, Oeuf, Jambon, Fromage, Penne, Poivre, HuileOlive, Macaronis,
	FromageChevre, FromageBrebis, Farfalle, Creme, Rigatoni, Courgette, Fusilli, Basilic, Noix, Tagliatelles, Saumon,
	Linguine, Palourde, VinBlanc, Raviolis, Tortellinis, Lasagnes, Lait, Biere}

var italSpec = workshopSpec{
	id: "italien", name: "Le restaurant italien", price: 1, seed: 139,
	inputs: ItalInputs, recipes: italRecipes,
	staff: "Commis", upBase: 20000, // (un par poste : douze)
	staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000, 3800000, 8000000, 17000000, 36000000, 75000000},
	sign:       "Comptoir", bio: "Fait maison", w: CrepW + ItalDX, perRow: 6, docks: []string{},
}

var italCfg = &restoCfg{recipes: italRecipes, base: -1, mains: ItalDishes, fridge: ItalTable}

// ItalCols, ItalRows : la salle (5 colonnes de 3 tables : 6 de 2, puis 9 de 4).
var (
	ItalCols = []float64{560, 1300, 2040, 2780, 3520}
	ItalRows = []float64{470, 820, 1170}
)

// ItalTwos : les premières tables, de 2 ; les suivantes, de 4.
const ItalTwos = 6

// italTableCost : chaque table plus chère que la précédente (+15 %).
func italTableCost(n int) float64 { return math.Round(8000*math.Pow(1.15, float64(n))/100) * 100 }

// ItalBeerMult : le prix d'une bière au restaurant (× son prix au domaine).
const ItalBeerMult = 5.0

func newItalien(g *Game) *Place {
	p := newWorkshop(g, italSpec)
	setupResto(g, p, italCfg)
	return p
}

// ItalShowcase : (captures) un restaurant italien tout équipé, la réserve pleine, des clients à table
// (mode 2 : tout juste acheté).
func (g *Game) ItalShowcase(mode int) {
	p := g.Place("italien")
	p.Owned = true
	if mode == 2 {
		return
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
