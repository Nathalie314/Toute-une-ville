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
	staff: "Commis", staffCosts: []float64{15000, 35000, 80000, 180000, 400000, 850000, 1800000, 3800000}, upBase: 20000, // (un par poste, et un pour le four)
	sign: "Comptoir", bio: "Au feu de bois", w: CrepW, perRow: 5, docks: []string{},
}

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
	for _, c := range s.cooks {
		c.t += dt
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
	s.Body = Rect{3000, -620, 400, 270}
	s.Zone = Rect{3000, -330, 190, 90}
	s.OutZone = Rect{3210, -330, 190, 90}
	p.Stations = append(p.Stations, s)
	// les chefs posent des pizzas crues (le four les cuit)
	for i, r := range pizzaRecipes {
		if i > 0 {
			p.Station(r.id).Item = PizzasCrues[i-1]
		}
	}
	if tr := p.Station("poubelle"); tr != nil { // (le compost descend sous le four)
		tr.Body = Rect{3360, -60, 70, 70}
		tr.Zone = Rect{3340, -100, 110, 150}
	}
	p.Inside, p.RestSpot = V{2900, 20}, V{2900, 20}
	p.ups = append(p.ups, &Upgrade{Key: p.key("four"), Name: "Four plus grand", Max: 8, Base: 15000, Mult: 2.1,
		Desc: func(l int) string { return "Le four cuit " + itoa(OvenCap(l)) + " pizzas à la fois." }})
	p.Spots = append(p.Spots, &Spot{ID: "four", Label: "Four plus grand", Zone: Rect{3060, -210, 140, 124},
		Done: func(l int) string { return "Le four cuit " + itoa(OvenCap(l)) + " pizzas à la fois !" }})
}
