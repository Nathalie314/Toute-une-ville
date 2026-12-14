package sim

import "math"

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
	{"pizza_saumon", "Pizzas crème-saumon", PizzaCremeSaumon, []Item{PatePizza, Creme, Saumon, Basilic}, 5, 30000, "De la pâte, de la crème (crèmerie), du saumon (port) et du basilic (herboristerie).", "port:saumon,herbo"},
	{"pizza_poulet", "Pizzas poulet-ananas", PizzaPouletAnanas, []Item{PatePizza, Tomate, CuissePoulet, Ananas, Basilic}, 6, 45000, "De la pâte, des tomates, des cuisses de poulet (boucherie), de l'ananas (ferme exotique) et du basilic (herboristerie).", "boucherie:cuisses,ferme:tomate,herbo"},
	{"pizza_fromages", "Pizzas 3 fromages", Pizza3Fromages, []Item{PatePizza, Fromage, FromageChevre, FromageBrebis, Basilic}, 6, 60000, "De la pâte, trois fromages de la crèmerie (vache, chèvre, brebis) et du basilic (herboristerie).", "cremerie:fromage_brebis,herbo"},
	{"pizza_oeuf", "Pizzas œuf-olives", PizzaOeufOlive, []Item{PatePizza, Oeuf, Olive, Tomate, Basilic}, 6, 80000, "De la pâte, un œuf, des olives (huilerie), des tomates et du basilic (herboristerie).", "ferme:tomate,herbo"},
	{"pizza_jambon", "Pizzas jambon-fromage", PizzaJambon, []Item{PatePizza, Jambon, Fromage, Olive, Tomate, Basilic}, 7, 100000, "De la pâte, du jambon (boucherie), du fromage de vache, des olives, des tomates et du basilic (herboristerie).", "boucherie:jambon,ferme:tomate,herbo"},
	{"pizza_magret", "Pizzas magret-figues-noix", PizzaMagretFigue, []Item{PatePizza, Tomate, Magret, Figue, Noix, Basilic}, 8, 130000, "De la pâte, des tomates, du magret (boucherie), des figues (ferme), des noix (huilerie) et du basilic (herboristerie).", "boucherie:magret,ferme:figuier,huilerie:noyer,herbo"},
}

// PizzaInputs : la réserve de la cuisine (une palette par ingrédient).
var PizzaInputs = []Item{Farine, HuileOlive, Creme, Saumon, Tomate, CuissePoulet, Ananas, Fromage, FromageChevre, FromageBrebis, Oeuf, Olive, Jambon, Magret, Figue, Noix, Basilic} // (14/12 : le basilic de l'herboristerie, dans chaque pizza)

var pizzaSpec = workshopSpec{
	id: "pizzeria", name: "La pizzeria", price: 1, seed: 97,
	inputs: PizzaInputs, recipes: pizzaRecipes,
	staff: "Commis", staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000, 3800000}, upBase: 20000, // (un par poste, et un pour le four)
	sign: "Comptoir", bio: "Au feu de bois", w: CrepW + PizzaDX, perRow: 5, docks: []string{},
}

// PizzaDX : la salle de la pizzeria, plus large que celle de la crêperie (7/12 : neuf frigos de
// desserts avec le donut et le cannelé ; tout ce qui est à droite, four et terrasse, se décale).
const PizzaDX = 400.0

var pizzaCfg = &restoCfg{recipes: pizzaRecipes, base: PatePizza, mains: Pizzas, fridge: PizzaDesserts}

// PizzaDessertMult : une part de gâteau à la pizzeria (× le prix d'une part à la pâtisserie).
const PizzaDessertMult = 3.0

func newPizzeria(g *Game) *Place {
	p := newWorkshop(g, pizzaSpec)
	setupResto(g, p, pizzaCfg)
	addOven(p)
	addScooters(p)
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

// ---------------------------------------------------------------- le four (étape 2)
//
// Un seul four, dans le coin droit de la cuisine. Les commis y portent les pizzas crues des
// chefs (à gauche du four) ; elles cuisent OvenTime secondes ; cuites, elles attendent à droite
// qu'un commis les emporte au comptoir. Sa capacité (crues et cuites ensemble) s'achète
// (« Four plus grand »). C'est la zone chaude de la pizzeria (incendies).

// OvenTime : une pizza cuit en tant de secondes.
const OvenTime = 20.0

// OvenCap : combien de pizzas le four tient à ce niveau.
func OvenCap(l int) int { return 4 + 2*l }

type cookSlot struct {
	it Item // la pizza crue qui cuit
	t  float64
}

// oven : le four du lieu (nil ailleurs qu'à la pizzeria).
func (p *Place) oven() *Station {
	if p.Crep == nil || p.ID != "pizzeria" {
		return nil
	}
	return p.Station("four")
}

// ovenLoad : les pizzas dans le four (crues et cuites).
func ovenLoad(s *Station) int {
	n := 0
	for i := range Pizzas {
		n += s.Buf[Pizzas[i]] + s.Buf[PizzasCrues[i]]
	}
	return n
}

// ovenRoom : la place libre dans le four, en comptant ce que les commis y apportent.
func ovenRoom(s *Station) int {
	n := s.BufMax - ovenLoad(s)
	for _, r := range PizzasCrues {
		n -= s.claim[r]
	}
	return n
}

// OvenCooking : les pizzas du four, pour le dessin (crue et avancement, ou cuite : t = 1).
func (s *Station) OvenCooking() (its []Item, prog []float64) {
	for _, c := range s.cooks {
		its = append(its, c.it)
		prog = append(prog, math.Min(1, c.t/OvenTime))
	}
	for _, it := range Pizzas {
		for k := 0; k < s.Buf[it]; k++ {
			its = append(its, it)
			prog = append(prog, 1)
		}
	}
	return
}

// OvenLoad : pour l'affichage (« 3 / 6 »).
func (s *Station) OvenLoad() int { return ovenLoad(s) }

// stepOven : la cuisson.
func (p *Place) stepOven(s *Station, dt float64) {
	s.BufMax = OvenCap(p.g.Levels[p.key("four")])
	// (après un chargement de partie, les crues comptées dans Buf recommencent à cuire)
	n := 0
	for _, r := range PizzasCrues {
		n += s.Buf[r]
	}
	if n != len(s.cooks) {
		s.cooks = s.cooks[:0]
		for _, r := range PizzasCrues {
			for k := 0; k < s.Buf[r]; k++ {
				s.cooks = append(s.cooks, cookSlot{it: r})
			}
		}
	}
	s.Working = len(s.cooks) > 0
	keep := s.cooks[:0]
	f := 1 + 3*p.ptsF("pts_four_vit")
	for _, c := range s.cooks {
		c.t += dt * f
		if c.t >= OvenTime {
			if out, ok := CookedPizza(c.it); ok {
				s.Buf[c.it]--
				s.Buf[out]++
				p.g.made(out)
				p.g.emit(Event{Kind: EvMade, Pos: s.OutZone.C(), It: out})
			}
			continue
		}
		keep = append(keep, c)
	}
	s.cooks = keep
}

// ovenPut : une pizza crue entre au four.
func (s *Station) ovenPut(it Item) {
	s.Buf[it]++
	s.cooks = append(s.cooks, cookSlot{it: it})
}

// addOven : le four et son amélioration (à la création de la pizzeria).
func addOven(p *Place) {
	s := &Station{ID: "four", Name: "Four", Kind: Oven, Built: true, BufMax: OvenCap(0)}
	s.Body = Rect{3000 + PizzaDX, -620, 400, 270}
	s.Zone = Rect{3000 + PizzaDX, -330, 190, 90}
	s.OutZone = Rect{3210 + PizzaDX, -330, 190, 90}
	p.Stations = append(p.Stations, s)
	// les chefs posent des pizzas crues (le four les cuit)
	for i, r := range pizzaRecipes {
		if i > 0 {
			p.Station(r.id).Item = PizzasCrues[i-1]
		}
	}
	if tr := p.Station("poubelle"); tr != nil { // (le compost descend sous le four)
		tr.Body = Rect{3360 + PizzaDX, -60, 70, 70}
		tr.Zone = Rect{3340 + PizzaDX, -100, 110, 150}
	}
	p.Inside, p.RestSpot = V{2900, 20}, V{2900, 20}
	p.ups = append(p.ups, &Upgrade{Key: p.key("four"), Name: "Four plus grand", Max: 8, Base: 15000, Mult: 2.1,
		Desc: func(l int) string { return "Le four cuit " + itoa(OvenCap(l)) + " pizzas à la fois." }})
	p.Spots = append(p.Spots, &Spot{ID: "four", Label: "Four plus grand", Zone: Rect{3060 + PizzaDX, -210, 140, 124},
		Done: func(l int) string { return "Le four cuit " + itoa(OvenCap(l)) + " pizzas à la fois !" }})
}

// pizzaPointKinds : les points d'école de la pizzeria (étape 4) : comme la crêperie, plus le four
// et les scooters.
func (p *Place) pizzaPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x3 := func(n int) string { return pctVal(3 * n) }
	// primaire
	add("pts_ent_vit", "ouvrier", "Commis", "Vitesse de marche", "Les commis marchent plus vite (+1 % par point).", pctVal)
	add("pts_mains", "ouvrier", "Commis", "Mains expertes", "Les commis prennent et posent plus vite (+1 % par point).", pctVal)
	add("pts_ent_cap", "ouvrier", "Commis", "Charge", "Les commis portent plus (+1 objet tous les 5 points).",
		func(n int) string { return "+" + itoa(n/5) + " objet(s)" })
	add("pts_serv_vit", "ouvrier", "Serveurs", "Vitesse", "Les serveurs marchent plus vite (+1 % par point).", pctVal)
	add("pts_tablette", "ouvrier", "Serveurs", "Tablette", "Les commandes se prennent plus vite (+1 % par point).", pctVal)
	add("pts_nettoyage", "ouvrier", "Serveurs", "Nettoyage", "Les tables se nettoient plus vite (+1 % par point).", pctVal)
	add("pts_chef_nat_vit", "ouvrier", "Pizzaïolo", "Vitesse", "La pâte se fait plus vite (+3 % par point ; elle consomme autant).", x3)
	add("pts_chef_nat_rent", "ouvrier", "Pizzaïolo", "Rentabilité", "Chaque pâte peut être gratuite : elle ne consomme alors ni farine ni huile.", rentVal)
	add("pts_chef_sal_vit", "ouvrier", "Chefs des pizzas", "Vitesse", "Les pizzas se garnissent plus vite (+3 % par point ; elles consomment autant).", x3)
	add("pts_chef_sal_rent", "ouvrier", "Chefs des pizzas", "Rentabilité", "Chaque pizza peut être gratuite : elle ne consomme alors aucun ingrédient.", rentVal)
	add("pts_four_vit", "ouvrier", "Four", "Cuisson", "Les pizzas cuisent plus vite (+3 % par point).", x3)
	add("pts_scoot_vit", "ouvrier", "Scooters", "Vitesse", "Les scooters livrent et reviennent plus vite (+3 % par point).", x3)
	// collège
	add("pts_reclame", "marketing", "Réclame", "Clients", "Plus de tables de clients à la fois (+1 % par point) : attention à ne pas les faire trop attendre.", pctVal)
	add("pts_cadeaux", "marketing", "Réclame", "Cadeaux", "Les cadeaux des commandes de la pizzeria durent plus longtemps (+1 % par point) et les cadeaux spéciaux viennent plus souvent.", pctVal)
	add("pts_bonheur", "marketing", "Clients heureux", "Bonheur", "La jauge de bonheur des clients baisse moins vite (-0,5 % par point).",
		func(n int) string { return "-" + itoa(n/2) + " %" })
	// lycée
	add("pts_pourboire", "comptable", "Pourboires", "Pourboires", "Une table contente laisse plus : +1 % de l'addition tous les 5 points (1 % au départ, sans maximum).",
		func(n int) string { return itoa(1+n/5) + " %" })
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les ventes (et les livraisons) rapportent plus (+1 % par point).", pctVal)
	add("pts_logist", "comptable", "Logistique", "Commandes", "Plus de temps pour livrer les commandes (+1 % par point).", pctVal)
}
