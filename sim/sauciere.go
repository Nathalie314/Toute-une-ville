package sim

import "math"

// La Saucière (25/12/2026, juste après l'herboristerie sur la carte). Demande : « un autre lieu, pour faire des
// sauces […] Moutarde (avec un champ de moutarde derrière) / Moutarde au miel / Mayonnaise / Ketchup / Sauce béarnaise
// / Sauce cocktail […] J'aimerais la placer juste après l'huilerie et ses produits iraient au supermarché. » Puis :
// « La Saucière », « vente sur place oui + supermarché », oui au vinaigre fait sur place et au whisky dans la sauce
// cocktail, et toutes les sauces proposées en plus ; « il la faut après l'herboristerie et l'huilerie » (la ciboulette)
// « et du coup, les prix des autres lieux augmentent. C'est bien ce que je veux. »
//
// Un atelier comme la fabrique de pâtes (newWorkshop) : une boutique (vitrines, caisse, commandes) et l'espace
// « Sauces » du supermarché. Derrière le bâtiment, de l'autre côté de la route des camions, un champ de moutarde.
// La vinaigrerie fait du vinaigre avec le vin blanc du domaine ; le moulin à moutarde broie les graines du champ
// avec le vinaigre ; puis douze sauces, avec les produits de ma ferme, de l'huilerie, de la crèmerie, de la ferme
// exotique, de l'herboristerie et du domaine, apportés par leurs camions.

const (
	GrainesMoutarde = SauceFirst + iota
	Vinaigre
	Moutarde
	MoutardeMiel
	Mayonnaise
	Vinaigrette
	Ketchup
	SauceTomate
	Pesto
	SaucePoivre
	Hollandaise
	Bearnaise
	SauceTartare
	SauceBarbecue
	SauceCocktail
	sauceEnd
)

// SaucesSold : ce que vend la Saucière (et l'espace « Sauces » du supermarché), dans l'ordre d'achat.
var SaucesSold = []Item{Vinaigre, Moutarde, MoutardeMiel, Mayonnaise, Vinaigrette, Ketchup, SauceTomate, Pesto,
	SaucePoivre, Hollandaise, Bearnaise, SauceTartare, SauceBarbecue, SauceCocktail}

func init() {
	if sauceEnd != MineraiPlatine {
		panic("sauciere.go : NItems à mettre à jour (items.go)")
	}
	// (après l'herboristerie : plus cher que ses tisanes ; chaque sauce vaut plus que ce qu'elle consomme)
	for it, v := range map[Item]ItemInfo{
		GrainesMoutarde: {"Graines de moutarde", 150}, Vinaigre: {"Vinaigre de vin blanc", 1800},
		Moutarde: {"Moutarde", 2600}, MoutardeMiel: {"Moutarde au miel", 3000}, Mayonnaise: {"Mayonnaise", 3400},
		Vinaigrette: {"Vinaigrette", 3700}, Ketchup: {"Ketchup", 4000}, SauceTomate: {"Sauce tomate", 4400},
		Pesto: {"Pesto", 4800}, SaucePoivre: {"Sauce au poivre", 5200}, Hollandaise: {"Sauce hollandaise", 5600},
		Bearnaise: {"Sauce béarnaise", 6200}, SauceTartare: {"Sauce tartare", 6800}, SauceBarbecue: {"Sauce barbecue", 7400},
		SauceCocktail: {"Sauce cocktail", 10500},
	} {
		Items[it] = v
	}
}

// SauceFieldY : haut du champ de moutarde, derrière le bâtiment (au nord de la route des camions).
const (
	sauceLift   = 150.0
	SauceFieldY = -430.0 - sauceLift
	SauceTop    = SauceFieldY - 120
)

// sauceSpec : la vinaigrerie, le moulin à moutarde, puis les douze sauces (prix : +25 % de l'une à la suivante ;
// le champ de moutarde s'achète entre la vinaigrerie et le moulin).
var sauceSpec = func() workshopSpec {
	sp := workshopSpec{
		id: "sauciere", name: "La Saucière", price: 70000000, seed: 131,
		inputs: []Item{VinBlanc, Oeuf, Miel, Tomate, HuileTournesol, HuileOlive, Beurre, Creme, SucrePoudre, Citron, Poivre,
			Estragon, Ciboulette, Basilic, Whisky},
		staff: "Sauciers", cashCost: 9500, upBase: 12500,
		sign: "Vitrine", bio: "Fait maison", shift2: true, tall: true, gap: 240,
		lift: sauceLift, dockMid: true, perRow: 7, shelfStep: 240,
		docks: []string{"super"},
	}
	type sauce struct {
		id, name string
		out      Item
		in       []Item
		t        float64
		hint     string
		needs    string
	}
	sauces := []sauce{
		{"vinaigrerie", "Vinaigrerie", Vinaigre, []Item{VinBlanc}, 3, "Le vin blanc du domaine tourne doucement en vinaigre.", "domaine:vin_blanc"},
		{"moulin_moutarde", "Moulin à moutarde", Moutarde, []Item{GrainesMoutarde, Vinaigre}, 3, "Les graines du champ, broyées avec du vinaigre.", "sauciere:champ_moutarde"},
		{"moutarde_miel", "Moutarde au miel", MoutardeMiel, []Item{Moutarde, Miel}, 3.5, "Moutarde et miel de ma ferme.", "ferme:ruche"},
		{"mayonnaise", "Batteur à mayonnaise", Mayonnaise, []Item{Oeuf, HuileTournesol, Moutarde}, 4, "Œufs, huile de tournesol (huilerie) et moutarde.", "ferme:poulailler,huilerie:presse_tournesol"},
		{"vinaigrette", "Vinaigrette", Vinaigrette, []Item{HuileTournesol, Vinaigre, Moutarde}, 3.5, "Huile de tournesol, vinaigre et moutarde.", "huilerie:presse_tournesol"},
		{"ketchup", "Marmite à ketchup", Ketchup, []Item{Tomate, SucrePoudre, Vinaigre}, 4, "Tomates de ma ferme, sucre (ferme exotique) et vinaigre.", "ferme:tomate,exotique:moulin_sucre"},
		{"sauce_tomate", "Sauce tomate", SauceTomate, []Item{Tomate, HuileOlive, Basilic}, 4, "Tomates, huile d'olive et basilic (herboristerie).", "ferme:tomate,huilerie:moulin_olive,herbo:basilic"},
		{"pesto", "Mortier à pesto", Pesto, []Item{Basilic, HuileOlive}, 4, "Basilic pilé dans l'huile d'olive.", "herbo:basilic,huilerie:moulin_olive"},
		{"sauce_poivre", "Sauce au poivre", SaucePoivre, []Item{Creme, Poivre}, 4.5, "Crème (crèmerie) et poivre (ferme exotique).", "cremerie:creme,exotique:sechoir_poivre"},
		{"hollandaise", "Sauce hollandaise", Hollandaise, []Item{Beurre, Oeuf, Citron}, 5, "Beurre, jaunes d'œufs et citron.", "cremerie:beurre,ferme:poulailler,exotique:citronnier"},
		{"bearnaise", "Sauce béarnaise", Bearnaise, []Item{Beurre, Oeuf, Estragon, Vinaigre}, 5, "Beurre, œufs, estragon (herboristerie) et vinaigre.", "cremerie:beurre,ferme:poulailler,herbo:estragon"},
		{"tartare", "Sauce tartare", SauceTartare, []Item{Mayonnaise, Ciboulette}, 4.5, "Mayonnaise et ciboulette (herboristerie).", "herbo:ciboulette"},
		{"barbecue", "Sauce barbecue", SauceBarbecue, []Item{Ketchup, Miel}, 4.5, "Ketchup et miel.", "ferme:ruche"},
		{"cocktail", "Sauce cocktail", SauceCocktail, []Item{Mayonnaise, Ketchup, Whisky}, 5.5, "Mayonnaise, ketchup et un trait de whisky (domaine).", "domaine:whisky"},
	}
	for k, s := range sauces {
		j := k
		if k > 0 {
			j++ // (le champ de moutarde est le 2e achat)
		}
		cost := niceRound(4000 * math.Pow(1.25, float64(j)))
		sp.recipes = append(sp.recipes, recipe{s.id, s.name, s.out, s.in, s.t, cost, s.hint, s.needs})
		sp.staffCosts = append(sp.staffCosts, niceRound(2000*math.Pow(1.25, float64(j)))) // (un saucier par machine)
	}
	sp.staffCosts = append(sp.staffCosts, niceRound(2000*1.25)) // (et un pour le champ)
	return sp
}()

// SauceFieldCost : le champ de moutarde (avant coefficient), entre la vinaigrerie et le moulin.
const SauceFieldCost = 5000.0

// SauceVinYield, SauceMoutYield : une bouteille de vin donne quatre vinaigres ; une mouture, deux pots de moutarde.
const (
	SauceVinYield  = 4
	SauceMoutYield = 2
)

func newSauciere(g *Game) *Place {
	p := newWorkshop(g, sauceSpec)
	p.Top = SauceTop
	m := p.Station("vinaigrerie")
	m.Yield, m.PileMax = SauceVinYield, 30
	for _, id := range []string{"mayonnaise", "ketchup"} { // (elles servent aussi aux sauces tartare, barbecue et cocktail)
		q := p.Station(id)
		q.Yield, q.PileMax = 2, 24
	}
	m = p.Station("moulin_moutarde")
	m.Yield, m.PileMax = SauceMoutYield, 24
	// le champ de moutarde, derrière le bâtiment, au-dessus du moulin (douze colonnes, trois rangées)
	mc := m.Body.C().X
	cols := 12
	fw := 40 + 80*float64(cols)
	fx := math.Max(140, mc-fw/2)
	f := &Station{ID: "champ_moutarde", Name: "Champ de moutarde", Kind: Field, Item: GrainesMoutarde, Time: 7, Unlock: "champ_moutarde"}
	f.Body = Rect{fx, SauceFieldY, fw, fieldH}
	f.Zone = f.Body
	for k, r := range []int{2, 1, 0} {
		for j := 0; j < cols; j++ {
			cc := j
			if k%2 == 1 {
				cc = cols - 1 - j
			}
			f.Slots = append(f.Slots, V{fx + 60 + float64(cc)*80, SauceFieldY + 60 + float64(r)*90})
		}
	}
	f.Plants = []Plant{{P: f.Slots[0], G: 1}}
	p.Stations = append(p.Stations, f)
	c := f.Body.C()
	u := &Unlock{ID: "champ_moutarde", Name: "Champ de moutarde", Cost: SauceFieldCost, Zone: Rect{c.X - 90, c.Y - 65, 180, 130},
		Hint: "Derrière la Saucière : des graines de moutarde pour le moulin."}
	p.Unlocks = append([]*Unlock{p.Unlocks[0], u}, p.Unlocks[1:]...)
	return p
}

// SauceShowcase : captures d'écran (CAPSAUCE=1 : toute équipée, 2 : tout juste achetée).
func (g *Game) SauceShowcase(n int) {
	p := g.Place("sauciere")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, id := range []string{"cremerie", "super", "domaine", "huilerie", "herbo", "exotique"} {
		g.Place(id).Owned = true
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	for _, it := range SaucesSold {
		g.Levels[p.key(droneKey(it))] = 1
	}
	f := p.Station("champ_moutarde")
	f.Plants = nil
	for k, sl := range f.Slots {
		f.Plants = append(f.Plants, Plant{P: sl, G: float64(k%4) / 3})
	}
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
	}
	p.syncStaff()
	cur := g.Cur
	g.Cur = p
	for i := 0; i < 30*120; i++ {
		g.Step(1.0 / 30)
	}
	g.Cur = cur
}
