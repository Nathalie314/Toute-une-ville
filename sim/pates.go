package sim

import "math"

// La fabrique de pâtes (30/12, 16e lieu de la carte, juste après la pâtisserie). Demande : « Elle n'utilise pas
// beaucoup de matières. Pour la semoule, je la verrais bien prendre le blé dans le silo à blé et le transformer
// elle-même en semoule », « Avec boutique, avec les œufs, et oui aux raviolis », « des points spécifiques pour le
// moulin qui fait la semoule et toutes les autres avec d'autres points "machines" », « Rien n'est offert à
// l'ouverture du lieu ».
//
// Un atelier comme la pâtisserie (newWorkshop) : le camion de ma ferme apporte le blé de son silo et les œufs ; le
// moulin à semoule moud le blé ; douze presses, chacune avec sa filière, font une forme de pâtes (semoule seule ;
// tagliatelles et lasagnes : avec des œufs ; raviolis : œufs et steak haché de la boucherie ; tortellinis : œufs
// et fromage de la crèmerie). Une boutique (vitrines, caisse, commandes) et l'espace « Pâtes » du supermarché.

const (
	Semoule = PatesFirst + iota
	Spaghetti
	Coquillettes
	Penne
	Macaronis
	Fusilli
	Farfalle
	Linguine
	Rigatoni
	Tagliatelles
	Lasagnes
	Raviolis
	Tortellinis
	patesEnd
)

// PatesSold : les pâtes de la fabrique, dans l'ordre d'achat (la semoule aussi se vend).
var PatesSold = []Item{Semoule, Spaghetti, Coquillettes, Penne, Macaronis, Fusilli, Farfalle, Linguine, Rigatoni, Tagliatelles, Lasagnes, Raviolis, Tortellinis}

func init() {
	if patesEnd != ItalFirst {
		panic("pates.go : ItalFirst à mettre à jour (items.go)")
	}
	names := []string{"Semoule de blé", "Spaghetti", "Coquillettes", "Penne", "Macaronis", "Fusilli", "Farfalle", "Linguine",
		"Rigatoni", "Tagliatelles", "Lasagnes", "Raviolis", "Tortellinis"}
	Items[Semoule] = ItemInfo{names[0], 900}
	for k := 1; k < len(names); k++ {
		Items[PatesFirst+Item(k)] = ItemInfo{names[k], niceRound(2800 * math.Pow(1.12, float64(k-1)))}
	}
}

// patesSpec : le moulin à semoule, puis les douze presses (prix : +25 % de l'une à la suivante).
var patesSpec = func() workshopSpec {
	sp := workshopSpec{
		id: "pates", name: "La fabrique de pâtes", price: 70000000, seed: 97,
		inputs: []Item{Ble, Oeuf, SteakHache, Fromage},
		staff:  "Pastiers", cashCost: 9000, upBase: 12000,
		sign: "Vitrine", bio: "Fait maison", shift2: true, tall: true, gap: 240,
		lift: 150, dockX0: 1340, // (31/12, demande : « rapprocher les quais de camion de l'entrée » : comme à la crèmerie, sous les vitrines)
		perRow: 7, shelfStep: 280, palNear: true, // (31/12 : œufs, viande, fromage au-dessus de leurs machines)
		docks: []string{"super", "italien"}, // (30/12 : les pâtes sèches du restaurant italien)
	}
	type press struct {
		id, name string
		out      Item
		in       []Item
		t        float64
		hint     string
		needs    string
	}
	sem := []Item{Semoule}
	oeuf := []Item{Semoule, Oeuf}
	presses := []press{
		{"moulin_semoule", "Moulin à semoule", Semoule, []Item{Ble}, 2.5, "Le blé du silo de ma ferme devient de la semoule.", "ferme:silo"},
		{"presse_spaghetti", "Presse à spaghetti", Spaghetti, sem, 3, "Semoule → spaghetti.", ""},
		{"presse_coquillettes", "Presse à coquillettes", Coquillettes, sem, 3, "Semoule → coquillettes.", ""},
		{"presse_penne", "Presse à penne", Penne, sem, 3, "Semoule → penne.", ""},
		{"presse_macaronis", "Presse à macaronis", Macaronis, sem, 3, "Semoule → macaronis.", ""},
		{"presse_fusilli", "Presse à fusilli", Fusilli, sem, 3.5, "Semoule → fusilli.", ""},
		{"presse_farfalle", "Presse à farfalle", Farfalle, sem, 3.5, "Semoule → farfalle.", ""},
		{"presse_linguine", "Presse à linguine", Linguine, sem, 3.5, "Semoule → linguine.", ""},
		{"presse_rigatoni", "Presse à rigatoni", Rigatoni, sem, 3.5, "Semoule → rigatoni.", ""},
		{"presse_tagliatelles", "Presse à tagliatelles", Tagliatelles, oeuf, 4, "Semoule et œufs.", "ferme:poulailler"},
		{"presse_lasagnes", "Presse à lasagnes", Lasagnes, oeuf, 4, "Semoule et œufs.", "ferme:poulailler"},
		{"presse_raviolis", "Presse à raviolis", Raviolis, []Item{Semoule, Oeuf, SteakHache}, 5, "Semoule et œufs, farcis au steak haché (boucherie).", "ferme:poulailler,boucherie:hache"},
		{"presse_tortellinis", "Presse à tortellinis", Tortellinis, []Item{Semoule, Oeuf, Fromage}, 5, "Semoule et œufs, farcis au fromage (crèmerie).", "ferme:poulailler,cremerie:fromage"},
	}
	for k, pr := range presses {
		cost := niceRound(4000 * math.Pow(1.25, float64(k)))
		sp.recipes = append(sp.recipes, recipe{pr.id, pr.name, pr.out, pr.in, pr.t, cost, pr.hint, pr.needs})
		sp.staffCosts = append(sp.staffCosts, niceRound(2000*math.Pow(1.25, float64(k)))) // (un pastier par machine)
	}
	return sp
}()

func newPates(g *Game) *Place {
	p := newWorkshop(g, patesSpec)
	// un sac de blé donne de quoi nourrir les douze presses : 8 semoules à chaque mouture
	m := p.Station("moulin_semoule")
	m.Yield, m.PileMax = PatesMoulinYield, 40
	return p
}

// PatesMoulinYield : les semoules d'une mouture (un blé).
const PatesMoulinYield = 8

// PatesShowcase : captures d'écran (CAPPATES=1 : toute équipée, 2 : tout juste achetée, avec ma ferme sans silo).
func (g *Game) PatesShowcase(n int) {
	p := g.Place("pates")
	p.Owned = true
	if n == 2 {
		return
	}
	g.farm().UnlockNow("silo")
	for _, id := range []string{"boucherie", "cremerie", "super"} {
		g.Place(id).Owned = true
	}
	g.Place("boucherie").UnlockNow("hache")
	g.Place("cremerie").UnlockNow("fromage")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	for _, it := range PatesSold {
		g.Levels[p.key(droneKey(it))] = 1
	}
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
	}
	p.syncStaff()
	cur := g.Cur
	g.Cur = p
	for i := 0; i < 30*120; i++ { // (deux minutes de travail : les vitrines se remplissent)
		g.Step(1.0 / 30)
	}
	g.Cur = cur
}
