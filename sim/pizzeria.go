package sim

// La pizzeria (16e lieu, après l'huilerie) : le deuxième restaurant, bâti comme la crêperie
// (setupResto : même salle, mêmes serveurs, même terrasse, pourboires, pause jeu fermé).
//
// En cuisine, le pizzaïolo fait de la pâte sans arrêt (farine, huile d'olive) ; un chef par
// pizza, derrière son plan de travail, ne fait la sienne que sur commande ; les commis lui portent
// la pâte et les ingrédients, puis la pizza au comptoir. (Le four, les scooters et leurs commandes
// par téléphone viennent aux étapes suivantes.) En salle : une pizza et un dessert par client, pas
// de boisson ; les desserts viennent de la pâtisserie (un gâteau = 8 parts), dans des frigos où
// les serveurs se servent.

var pizzaRecipes = []recipe{
	{"pate_pizza", "Pâte à pizza", PatePizza, []Item{Farine, HuileOlive}, 3, 20000, "Le pizzaïolo fait de la pâte sans arrêt (farine, huile d'olive) : toutes les pizzas en ont besoin.", "huilerie:moulin_olive"},
	{"pizza_saumon", "Pizzas crème-saumon", PizzaCremeSaumon, []Item{PatePizza, Creme, Saumon}, 5, 30000, "De la pâte, de la crème (crèmerie) et du saumon (port).", "port:saumon"},
	{"pizza_poulet", "Pizzas poulet-ananas", PizzaPouletAnanas, []Item{PatePizza, Tomate, CuissePoulet, Ananas}, 6, 45000, "De la pâte, des tomates, des cuisses de poulet (boucherie) et de l'ananas (ferme exotique).", "boucherie:cuisses,ferme:tomate"},
	{"pizza_fromages", "Pizzas 3 fromages", Pizza3Fromages, []Item{PatePizza, Fromage, FromageChevre, FromageBrebis}, 6, 60000, "De la pâte et trois fromages de la crèmerie : vache, chèvre, brebis.", "cremerie:fromage_brebis"},
	{"pizza_oeuf", "Pizzas œuf-olives", PizzaOeufOlive, []Item{PatePizza, Oeuf, Olive, Tomate}, 6, 80000, "De la pâte, un œuf, des olives (huilerie) et des tomates.", "ferme:tomate"},
	{"pizza_jambon", "Pizzas jambon-fromage", PizzaJambon, []Item{PatePizza, Jambon, Fromage, Olive, Tomate}, 7, 100000, "De la pâte, du jambon (boucherie), du fromage de vache, des olives et des tomates.", "boucherie:jambon,ferme:tomate"},
	{"pizza_magret", "Pizzas magret-figues-noix", PizzaMagretFigue, []Item{PatePizza, Tomate, Magret, Figue, Noix}, 8, 130000, "De la pâte, des tomates, du magret (boucherie), des figues (ferme) et des noix (huilerie).", "boucherie:magret,ferme:figuier,huilerie:noyer"},
}

// PizzaInputs : la réserve de la cuisine (une palette par ingrédient).
var PizzaInputs = []Item{Farine, HuileOlive, Creme, Saumon, Tomate, CuissePoulet, Ananas, Fromage, FromageChevre, FromageBrebis, Oeuf, Olive, Jambon, Magret, Figue, Noix}

var pizzaSpec = workshopSpec{
	id: "pizzeria", name: "La pizzeria", price: 1, seed: 97,
	inputs: PizzaInputs, recipes: pizzaRecipes,
	staff: "Commis", staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000}, upBase: 20000, // (un par poste)
	sign: "Comptoir", bio: "Au feu de bois", w: CrepW, perRow: 5, docks: []string{},
}

var pizzaCfg = &restoCfg{recipes: pizzaRecipes, base: PatePizza, mains: Pizzas, fridge: PizzaDesserts}

// PizzaDessertMult : une part de gâteau à la pizzeria (× le prix d'une part à la pâtisserie).
const PizzaDessertMult = 3.0

func newPizzeria(g *Game) *Place {
	p := newWorkshop(g, pizzaSpec)
	setupResto(g, p, pizzaCfg)
	return p
}

// pickDessert : un dessert pour un client de la pizzeria, parmi ceux que fait la pâtisserie.
func (p *Place) pickDessert() (Item, bool) {
	pat := p.g.Place("patisserie")
	if pat == nil || !pat.Owned {
		return 0, false
	}
	var ok []Item
	for _, it := range PizzaDesserts {
		for _, s := range pat.Stations {
			if s.Kind == Machine && s.Item == it && s.Built {
				ok = append(ok, it)
			}
		}
	}
	if len(ok) == 0 {
		return 0, false
	}
	return ok[p.rng.Intn(len(ok))], true
}
