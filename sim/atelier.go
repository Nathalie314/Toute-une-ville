package sim

import (
	"math"
	"math/rand"
	"sort"
	"strings"
)

// Ateliers : la boulangerie, la crèmerie et le glacier.
// Les ingrédients arrivent de la ferme en camion dans la réserve (palettes),
// on les porte aux machines, puis on met les produits en vitrine.
// Un quai envoie aussi les produits au supermarché.

type recipe struct {
	id, name string
	out      Item
	in       []Item
	time     float64
	cost     float64 // 0 : déjà là
	hint     string
	needs    string // lieu qu'il faut avoir acheté (ex. la crèmerie, pour le beurre)
}

type workshopSpec struct {
	id, name   string
	price      float64
	inputs     []Item
	recipes    []recipe
	staff      string // nom des employés
	cashCost   float64
	staffCosts []float64
	upBase     float64
	sign, bio  string
	seed       int64
	w          float64  // largeur minimale (2700 par défaut ; agrandie s'il faut pour les machines)
	perRow     int      // machines par rangée (4 par défaut)
	docks      []string // lieux où partent ses camions (le supermarché par défaut)
	shift2     bool     // 2e rangée décalée d'un cran à droite (rien derrière la caissière)
	gap        float64  // allée entre deux machines (machineGap par défaut)
	dockNear   bool     // quais juste après la dernière vitrine
	tall       bool     // file de la caisse plus courte (elle ne doit pas sortir par la vitrine)
	shelfStep  float64  // d'une vitrine à la suivante (0 : 190)
	lift       float64  // le bâtiment grandit vers le haut d'autant (tout l'intérieur monte) : les quais passent sous les vitrines
	dockX0     float64  // (avec lift) x du premier quai, à droite de la porte des clients
	palNear    bool     // chaque palette au-dessus de la première machine qui en a besoin (moins de pas pour les ouvriers)
	palBest    bool     // chaque palette au plus près de toutes les machines qui en ont besoin (palBestXs)
	dockMid    bool     // les quais centrés sous la rangée des vitrines (sans toucher la porte des clients)
}

var bakerySpec = workshopSpec{
	id: "boulangerie", name: "La boulangerie", price: 50000, seed: 31,
	inputs: []Item{Farine, FarineMais, Oeuf, Lait, Beurre, SucrePoudre, Chocolat},
	recipes: []recipe{
		{"four_baguette", "Tradition", Pain, []Item{Farine}, 3, 800, "Farine de blé → baguette.", ""}, // (plus offert : un incendie peut le détruire, il se rachète)
		{"pain_mie", "Pain de mie", PainMie, []Item{Farine}, 3.5, 1500, "Farine de blé → pain de mie.", ""},
		{"four_mais", "Baguette maïs", BaguetteMais, []Item{FarineMais}, 3, 2500, "Farine de maïs → baguette de maïs.", ""},
		{"four_mele", "Pain blé-maïs", PainMele, []Item{Farine, FarineMais}, 4, 5000, "Les deux farines ensemble.", ""},
		{"brioches", "Brioches", Brioche, []Item{Farine, Oeuf, Beurre, SucrePoudre}, 5, 9000, "Farine, œufs, beurre et sucre.", "cremerie:beurre,exotique:moulin_sucre"},
		{"croissants", "Croissants", Croissant, []Item{Farine, Oeuf, Lait, Beurre, SucrePoudre}, 5, 30000, "Farine, œufs, lait, beurre et sucre.", "cremerie:beurre,exotique:moulin_sucre"},
		{"pains_choco", "Pains au chocolat / chocolatines", PainChoco, []Item{Farine, Oeuf, Beurre, Chocolat}, 6, 60000, "Farine, œufs, beurre et chocolat.", "cremerie:beurre,exotique:chocolaterie"},
	},
	staff: "Boulangers", cashCost: 3000, staffCosts: []float64{4000, 10000, 25000, 60000, 150000, 350000, 800000}, upBase: 5000, // (un boulanger par machine)
	sign: "Vitrine", bio: "Fait maison", shift2: true, tall: true, dockMid: true, // (31/12 : les quais centrés sous les vitrines ; avant : juste à droite des pains au chocolat)
	docks:     []string{"super", "zoo", "mer", "grand"}, // (les pains et viennoiseries des stands du zoo ; 21/12 : les baguettes du restaurant de la mer ; 29/12 : la brioche du Grand Restaurant)
	w:         3850,                                     // (29/12 : la boulangerie s'allonge pour le quai du Grand Restaurant)
	shelfStep: 280,                                      // (vitrines écartées : un lieu aéré)
}

// cremerieSpec : la crèmerie, avec les trois laits de la ferme. Le beurre se
// fait avec la crème de la crèmerie (les employés la portent au baratteur).
var cremerieSpec = workshopSpec{
	id: "cremerie", name: "La crèmerie", price: 22000, seed: 41,
	inputs: []Item{Lait, LaitChevre, LaitBrebis, Fraise, Cerise, Miel, Vanille, SucrePoudre, Chocolat, Banane, CafeMoulu, Mangue, NoixCoco, Sapotille, Sel, Noisette, Mure},
	recipes: []recipe{
		{"creme", "Écrémeuse", Creme, []Item{Lait}, 3, 0, "", ""},
		{"beurre", "Baratte à beurre", Beurre, []Item{Creme}, 4, 2400, "La crème devient du beurre.", ""},
		{"fromage_blanc", "Fromage blanc", FromageBlanc, []Item{Lait}, 3, 3600, "Lait de vache.", ""},
		{"yaourt", "Yaourts de vache", Yaourt, []Item{Lait}, 3, 4800, "Lait de vache.", ""},
		{"fromage", "Fromage de vache", Fromage, []Item{Lait}, 5, 7200, "Lait de vache.", ""},
		{"yaourt_chevre", "Yaourts de chèvre", YaourtChevre, []Item{LaitChevre}, 4, 10000, "Lait de chèvre.", ""},
		{"fromage_chevre", "Fromage de chèvre", FromageChevre, []Item{LaitChevre}, 5, 14000, "Lait de chèvre.", ""},
		{"yaourt_brebis", "Yaourts de brebis", YaourtBrebis, []Item{LaitBrebis}, 4, 18000, "Lait de brebis.", ""},
		{"fromage_brebis", "Fromage de brebis", FromageBrebis, []Item{LaitBrebis}, 6, 24000, "Lait de brebis.", ""},
		// (17/12, demande) les milk-shakes : chaque machine n'apparaît qu'avec le lieu qui donne son parfum
		// (ma ferme dès le début ; la ferme exotique, le port, l'huilerie : secrets, voir plus bas). La crèmerie est
		// un lieu du début : la règle des paliers borne tout ce qu'on y débloque à 3 fois le lieu suivant. Pour que les
		// milk-shakes coûtent plus que le fromage de brebis sans dépasser, les machines d'avant ont baissé
		// (17/12, demande : 0,4 fois leur prix d'avant)
		{"ms_fraise", "Milk-shakes à la fraise", MSFraise, []Item{Lait, Fraise}, 4, 25000, "Lait et fraises.", "ferme:fraisier"},
		{"ms_cerise", "Milk-shakes à la cerise", MSCerise, []Item{Lait, Cerise}, 4, 26400, "Lait et cerises.", "ferme:cerisier"},
		{"ms_mure", "Milk-shakes à la mûre", MSMure, []Item{Lait, Mure}, 4, 27800, "Lait et mûres.", "ferme:murier"}, // (18/12)
		{"ms_miel", "Milk-shakes au miel", MSMiel, []Item{Lait, Miel}, 4, 29200, "Lait et miel.", "ferme:ruche"},
		{"ms_vanille", "Milk-shakes à la vanille", MSVanille, []Item{Lait, Vanille, SucrePoudre}, 4, 30600, "Lait, vanille et sucre.", "exotique"},
		{"ms_chocolat", "Milk-shakes au chocolat", MSChocolat, []Item{Lait, Chocolat}, 4, 32000, "Lait et chocolat.", "exotique"},
		{"ms_banane", "Milk-shakes à la banane", MSBanane, []Item{Lait, Banane}, 4, 33400, "Lait et bananes.", "exotique"},
		{"ms_cafe", "Milk-shakes au café", MSCafe, []Item{Lait, CafeMoulu, SucrePoudre}, 4, 34800, "Lait, café moulu et sucre.", "exotique"},
		{"ms_mangue", "Milk-shakes à la mangue", MSMangue, []Item{Lait, Mangue}, 4, 36200, "Lait et mangues.", "exotique"},
		{"ms_coco", "Milk-shakes à la noix de coco", MSCoco, []Item{Lait, NoixCoco}, 4, 37600, "Lait et noix de coco.", "exotique"},
		{"ms_sapotille", "Milk-shakes à la sapotille", MSSapotille, []Item{Lait, Sapotille}, 4, 39000, "Lait et sapotilles.", "exotique:sapotillier"},
		{"ms_caramel", "Milk-shakes caramel au beurre salé", MSCaramel, []Item{Lait, SucrePoudre, Beurre, Sel}, 5, 40400, "Lait, sucre, beurre et sel.", "port"},
		{"ms_noisette", "Milk-shakes à la noisette", MSNoisette, []Item{Lait, Noisette}, 4, 41800, "Lait et noisettes.", "huilerie"},
	},
	staff: "Crémiers", cashCost: 4500, staffCosts: []float64{6000, 15000, 38000, 90000, 220000, 500000, 1100000, 2400000, 5000000, 10000000, 20000000, 40000000, 80000000, 160000000, 320000000, 640000000, 1280000000, 2560000000, 5120000000, 10240000000, 20480000000, 40960000000}, upBase: 7000, // (17/12 : un crémier par machine, milk-shakes compris)
	sign: "Vitrine", bio: "Fermier", palBest: true, // (31/12 : chaque palette au plus près de ses machines)
	w: 4150, perRow: 11, // (17/12 : 11 par rangée, deux rangées avec les milk-shakes)
	// (15/12 : ces quais avaient glissé dans le commentaire ci-dessus → plus aucune livraison de la crèmerie)
	docks: []string{"super", "boulangerie", "glacier", "patisserie", "creperie", "pizzeria", "palais", "japon", "mer", "grand", "pates", "italien"}, shift2: true, tall: true, dockNear: true, // (29/12 : le beurre du Grand Restaurant)
	shelfStep: 280,               // (vitrines écartées comme à la boulangerie ; le lieu s'allonge pour ses quais : 4150 de large pour le 8e, 13/12)
	lift:      150, dockX0: 1340, // (le bâtiment monte : ses quais sous les vitrines, le premier à droite de la porte)
}

// patisserieSpec : la pâtisserie (12e lieu). Sa particularité : chaque recette
// demande au moins 3 ingrédients, venus de ma ferme (pommes, farine, cerises,
// œufs, lait, fraises), de la crèmerie (beurre) et de la ferme exotique (riz,
// vanille, chocolat, café moulu). Rien n'est offert : même la tarte s'achète.
// Les prix de l'éclair et du fraisier (7/12 : ils passent après le donut ; avant 40 000 et 60 000).
const (
	patEclair   = 52700.0 // (18/12 : ×0,85 comme toute la pâtisserie, voir prices.go)
	patFraisier = 59500.0
)

var patisserieSpec = workshopSpec{
	id: "patisserie", name: "La pâtisserie", price: 64000000, seed: 83,
	inputs: []Item{Pomme, Beurre, Farine, Riz, Lait, Vanille, Cerise, Oeuf, Chocolat, CafeMoulu, Citron, Fraise, SucrePoudre, Rhum, Sapotille, Mure},
	// (7/12, demande : les machines dans l'ordre du nombre d'ingrédients, du moins au plus ; le donut
	// et le cannelé arrivent, l'éclair et le fraisier passent après : leurs prix montent, ce qui était
	// payé reste payé : migratePatisserie)
	recipes: []recipe{
		{"tarte_pommes", "Tartes aux pommes", TartePommes, []Item{Pomme, Beurre, Farine}, 5, 4200, "Pommes, beurre et farine.", "cremerie:beurre,ferme:pommier"},
		{"riz_lait", "Riz au lait", RizLait, []Item{Riz, Lait, Vanille}, 5, 7600, "Riz, lait et vanille.", "exotique:riz,exotique:vanille"},
		{"clafoutis", "Clafoutis aux cerises", Clafoutis, []Item{Cerise, Farine, Oeuf, Lait}, 6, 12800, "Cerises, farine, œufs et lait.", "ferme:cerisier"},
		{"gateau", "Gâteaux au chocolat", Gateau, []Item{Chocolat, Beurre, Farine, Oeuf}, 6, 21200, "Chocolat, beurre, farine et œufs.", "exotique:chocolaterie,cremerie:beurre"},
		{"tarte_citron", "Tartes au citron meringuées", TarteCitron, []Item{Oeuf, Citron, Farine, Beurre}, 7, 42500, "Œufs, citrons, farine et beurre.", "exotique:citronnier,cremerie:beurre"},
		{"donut", "Donuts", Donut, []Item{Lait, SucrePoudre, Oeuf, Farine}, 6, 46800, "Lait, sucre, œufs et farine.", "exotique:moulin_sucre"},
		{"eclair", "Éclairs au café", Eclair, []Item{Farine, Oeuf, Lait, Beurre, CafeMoulu}, 7, patEclair, "Farine, œufs, lait, beurre et café moulu.", "exotique:moulin_cafe,cremerie:beurre"},
		{"fraisier", "Fraisiers", Fraisier, []Item{Farine, Oeuf, Lait, Beurre, Fraise}, 7, patFraisier, "Farine, œufs, lait, beurre et fraises.", "ferme:fraisier,cremerie:beurre"},
		{"canele", "Cannelés", Canele, []Item{Lait, Farine, Rhum, SucrePoudre, Beurre, Oeuf, Vanille}, 8, 76500, "Lait, farine, rhum, sucre, beurre, œufs et vanille.", "domaine:rhum,exotique:moulin_sucre,exotique:vanille,cremerie:beurre"},
		{"tarte_sapotille", "Tartes à la sapotille", TarteSapotille, []Item{Sapotille, Farine, Beurre, SucrePoudre}, 7, 85000, "Sapotilles, farine, beurre et sucre.", "exotique:sapotillier,exotique:moulin_sucre,cremerie:beurre"}, // (17/12)
		{"tarte_mures", "Tartes aux mûres", TarteMures, []Item{Mure, Farine, Beurre, SucrePoudre}, 7, 97800, "Mûres, farine, beurre et sucre.", "ferme:murier,exotique:moulin_sucre,cremerie:beurre"},                                // (18/12)
	},
	staff: "Pâtissiers", cashCost: 9000, staffCosts: []float64{10000, 25000, 60000, 150000, 350000, 800000, 1800000, 4000000, 9000000, 19000000, 40000000}, upBase: 12000, // (un par machine)
	sign: "Vitrine", bio: "Fait maison", shift2: true, tall: true, dockMid: true, gap: 260, // (31/12, demande : les quais centrés sous les vitrines)
	perRow: 6, shelfStep: 280, // (deux rangées de 6 avec la tarte aux mûres, 18/12 ; vitrines écartées, un lieu aéré)
	docks: []string{"super", "pizzeria"}, // (les desserts de la pizzeria : 1 gâteau = 8 parts)
}

// iceSpec : le glacier. Les sorbets : seulement le fruit (et de l'eau) ; les
// glaces : crème, œufs et le parfum (vanille, café, noix de coco, chocolat, poire et chocolat).
var iceSpec = workshopSpec{
	id: "glacier", name: "Le glacier", price: 80000, seed: 37, w: 3300,
	inputs: []Item{Fraise, Mure, Mangue, Ananas, Vanille, CafeMoulu, NoixCoco, Creme, Oeuf, Chocolat, Poire, Menthe, Sapotille}, // (30/12, demande : les mûres juste après les fraises, près de la glace à la mûre)
	recipes: []recipe{
		{"sorbet_fraise", "Sorbet à la fraise", SorbetFraise, []Item{Fraise}, 3, 0, "", ""},
		{"glace_mure", "Glace à la mûre", GlaceMure, []Item{Creme, Oeuf, Mure}, 6, 15000, "Crème, œufs et mûres.", "cremerie:creme,ferme:murier"}, // (18/12)
		{"sorbet_mangue", "Sorbet à la mangue", SorbetMangue, []Item{Mangue}, 4, 25000, "Des mangues (ferme exotique).", "exotique:manguier"},
		{"sorbet_ananas", "Sorbet à l'ananas", SorbetAnanas, []Item{Ananas}, 4, 35000, "Des ananas (ferme exotique).", "exotique:ananas"},
		{"glace_vanille", "Glace à la vanille", GlaceVanille, []Item{Creme, Oeuf, Vanille}, 5, 42000, "Crème, œufs et vanille.", "cremerie:creme,exotique:vanille"},
		{"glace_cafe", "Glace au café", GlaceCafe, []Item{Creme, Oeuf, CafeMoulu}, 5, 50000, "Crème, œufs et café moulu.", "cremerie:creme,exotique:moulin_cafe"},
		{"glace_coco", "Glace à la noix de coco", GlaceCoco, []Item{Creme, Oeuf, NoixCoco}, 5, 65000, "Crème, œufs et noix de coco.", "cremerie:creme,exotique:cocotier"},
		{"glace_choco", "Glace au chocolat", GlaceChoco, []Item{Creme, Oeuf, Chocolat}, 6, 90000, "Crème, œufs et chocolat.", "cremerie:creme,exotique:chocolaterie"},
		{"glace_poire", "Glace poire-chocolat", GlacePoireChoco, []Item{Creme, Oeuf, Poire, Chocolat}, 7, 120000, "Crème, œufs, poires et chocolat.", "cremerie:creme,exotique:chocolaterie"},
		{"glace_sapotille", "Glace à la sapotille", GlaceSapotille, []Item{Creme, Oeuf, Sapotille}, 6, 140000, "Crème, œufs et sapotilles.", "cremerie:creme,exotique:sapotillier"}, // (17/12)
		{"glace_menthe", "Glace à la menthe", GlaceMenthe, []Item{Creme, Oeuf, Menthe}, 6, 160000, "Crème, œufs et menthe fraîche (herboristerie).", "cremerie:creme,herbo:menthe"}, // (14/12)
	},
	staff: "Serveurs", cashCost: 6000, staffCosts: []float64{8000, 20000, 50000, 120000, 300000, 700000, 1500000, 3200000, 6800000, 14000000, 29000000}, upBase: 9000, // (un par fabrique)
	sign: "Parasols", bio: "Recettes maison", shift2: true, tall: true, perRow: 6, // (14/12 : cinq fabriques par rangée avec la glace à la menthe ; six avec la glace à la mûre, 18/12)
	gap: 320, dockMid: true, docks: []string{"super", "creperie"}, // (31/12 : quais centrés sous les vitrines) // (fabriques larges : on circule bien entre elles ; la glace vanille part aussi à la crêperie)
	shelfStep: 280, // (vitrines écartées comme à la crèmerie)
}

// Disposition des ateliers (jeu aéré) : chaque machine est suivie de sa case
// « Stock + » (stockBoxW) puis d'une allée (machineGap) ; deux rangées de
// machines ; sous la 2e rangée, un couloir libre (on y passe sans marcher dans
// aucune zone) avant les vitrines.
const (
	stockBoxW    = 118.0 // case « Stock + » à droite d'une machine (14 + 104)
	machineGap   = 240.0 // allée entre une machine (avec sa case) et la suivante
	workshopRow0 = 450.0 // haut de la 1re rangée de machines
	workshopRowG = 350.0 // d'une rangée à l'autre
	workshopShY  = shelfY + 120.0
	workshopPad  = 85.0 // bases des drones plus près des vitrines (le mur du bas est à 1514)
)

// machineW : largeur d'une machine (beaucoup d'ingrédients : plus large, sa zone de dépôt aussi).
func machineW(r recipe) float64 { return 260 + 70*math.Max(0, float64(len(r.in)-2)) }

func newWorkshop(g *Game, sp workshopSpec) *Place {
	per := sp.perRow
	if per == 0 {
		per = 4
	}
	gap := machineGap
	if sp.gap > 0 {
		gap = sp.gap
	}
	// positions des machines, rangée par rangée
	mx := make([]float64, len(sp.recipes))
	end := 0.0
	x := 200.0
	for i, r := range sp.recipes {
		if i%per == 0 && i > 0 {
			x = 200
			if sp.shift2 && len(mx) > 1 {
				x = mx[1] // (jamais de machine derrière la caissière : la 2e rangée commence à la 2e colonne)
			}
		}
		mx[i] = x
		x += machineW(r) + stockBoxW
		end = math.Max(end, x)
		x += gap
	}
	// assez large pour les machines, une allée, puis le compost contre le mur de droite
	W := math.Max(math.Max(sp.w, 2700), end+gap+330)
	if sp.docks == nil {
		sp.docks = []string{"super"}
	}
	p := &Place{ID: sp.id, Name: sp.name, W: W, H: 1800, g: g, rng: rand.New(rand.NewSource(sp.seed)),
		Rep: 3, Price: sp.price, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 18, LeaveOff: V{170, 60}, OnlyStocked: true, RepGain: 0.008}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.setupParking()
	p.RestSpot = V{W - 550, 1440}
	p.Start = V{1250, 1420} // (sous les vitrines)

	// réserve
	pal := math.Min(290, (W-300)/float64(len(sp.inputs))) // (resserrées s'il y en a beaucoup)
	var best map[Item]float64
	if sp.palBest {
		best = palBestXs(sp, mx, W)
	}
	for i, it := range sp.inputs {
		x := 200 + float64(i)*pal
		if sp.palNear {
			x = palNearX(sp, mx, it, i, pal)
		}
		if bx, ok := best[it]; ok {
			x = bx
		}
		s := &Station{ID: "palette_" + itoa(int(it)), Name: "Palette : " + Items[it].Name, Kind: Pallet, Item: it, PileMax: 40, Built: true}
		s.Body = Rect{x, 170, 160, 90}
		s.Zone = Rect{x - 5, 280, 170, 90}
		p.Stations = append(p.Stations, s)
	}
	// machines (deux rangées) et vitrines
	row0, rowGap, sy := workshopRow0, workshopRowG, workshopShY
	step := sp.shelfStep
	if step == 0 {
		step = 190
	}
	for i, r := range sp.recipes {
		x := mx[i]
		y := row0 + float64(i/per)*rowGap
		unl := r.id
		if r.cost == 0 {
			unl = ""
		}
		s := &Station{ID: r.id, Name: r.name, Kind: Machine, Item: r.out, Inputs: r.in, Time: r.time, PileMax: 12, BufMax: 10, Unlock: unl, BaseCost: math.Max(r.cost, 3000)}
		// beaucoup d'ingrédients : une machine et une zone de dépôt plus larges (jeu aéré)
		mw := machineW(r)
		s.Body = Rect{x, y, mw, 150}
		s.Zone = Rect{x - 10, y + 150 + 18, mw - 130, 90}
		s.OutZone = Rect{x + mw - 120, y + 150 + 18, 130, 90}
		p.Stations = append(p.Stations, s)
		sx := 450 + float64(i)*step
		sh := &Station{ID: "etal_" + itoa(int(r.out)), Name: "Vitrine : " + Items[r.out].Name, Kind: Shelf, Item: r.out, StockMax: 12, Unlock: unl}
		sh.Body = Rect{sx, sy, 150, shelfH}
		sh.Zone = Rect{sx - 10, sy - 95, 170, 92}
		sh.Spot = V{sx + 75, sy + shelfH + 38}
		sh.PadOff = workshopPad
		p.Stations = append(p.Stations, sh)
	}
	qd := 5
	if sp.tall {
		qd = 4 // la file ne doit pas sortir par la vitrine
	}
	reg := &Station{ID: "caisse", Name: "Caisse", Kind: Register, HireKey: "caissiere", QueueDown: qd}
	reg.Body = Rect{180, sy, 210, shelfH}
	reg.Spot = V{285, sy - 40}
	reg.Zone = Rect{200, sy - 100, 170, 96}
	reg.QueueHead = V{285, sy + shelfH + 40}
	p.Stations = append(p.Stations, reg)
	// le compost contre le mur de droite, à hauteur de la 1re rangée : hors des
	// allées et loin des cases (le mur est à W - 96)
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{W - 250, row0 + 40, 70, 70}
	trash.Zone = Rect{W - 270, row0, 110, 150}
	// les quais juste après la dernière vitrine (le premier vers le supermarché)
	dockX := func(i int) float64 { return W - 500 - float64(i)*350 }
	if sp.dockNear {
		last := 450 + float64(len(sp.recipes)-1)*step + 150
		dockX = func(i int) float64 { return last + 60 + float64(i)*350 }
	}
	if sp.dockX0 > 0 {
		dockX = func(i int) float64 { return sp.dockX0 + float64(i)*350 }
	}

	p.Stations = append(p.Stations, trash)
	// quais : un par destination (le premier vers le supermarché)
	for i, to := range sp.docks {
		id := "quai"
		if i > 0 {
			id = "quai_" + to
		}
		p.dock(id, to, dockX(i))
	}
	if sp.dockMid {
		p.centerDocks()
	}
	if sp.id == "boulangerie" || sp.id == "cremerie" || sp.id == "patisserie" || sp.id == "pates" || sp.id == "glacier" || sp.id == "creperie" || sp.id == "boucherie" || sp.id == "pizzeria" { // (30/12 : la fabrique de pâtes) // (29/12, demande : plus de commandes au restaurant de la mer)
		// caisse des commandes (boulangerie, crèmerie, glacier : la cantine de l'école ; crèmerie, pâtisserie : des particuliers)
		cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
		cmd.Body = Rect{W - 280, 1300, 180, 60}
		cmd.Zone = Rect{W - 290, 1372, 200, 96}
		p.Stations = append(p.Stations, cmd)
	}

	// déblocages
	for _, r := range sp.recipes {
		if r.cost == 0 {
			continue
		}
		s := p.Station(r.id)
		c := s.Body.C()
		u := &Unlock{ID: r.id, Name: r.name, Cost: r.cost, Zone: Rect{c.X - 90, c.Y - 65, 180, 130}, Hint: r.hint}
		if need := r.needs; need != "" {
			u.Requires = func() bool { return g.needsMet(need) }
			u.Locked, u.Need = needsText(need), need
			// (17/12) les milk-shakes : invisibles tant que le lieu de leur parfum n'est pas acheté
			u.Secret = sp.id == "cremerie" && !strings.HasPrefix(need, "ferme:")
			if u.Secret { // (29/12 : montré tant que son lieu n'est pas acheté : « Se débloquera avec la ferme exotique »)
				id := strings.SplitN(need, ":", 2)[0]
				u.Avec = []string{id}
				u.AvecText = "Se débloquera avec " + placeName(id)
			}
		}
		p.Unlocks = append(p.Unlocks, u)
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// améliorations au sol
	k := p.key
	b := sp.upBase
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{sp.cashCost}, Desc: func(int) string { return "Elle encaisse à ta place." }},
		{Key: k("ouvriers"), Name: sp.staff, Max: len(sp.staffCosts), Now: true, Costs: sp.staffCosts, // (autant que de machines)
			Desc: func(l int) string {
				return "Ils portent les ingrédients aux machines et garnissent les vitrines. Embauchés : " + itoa(l) + "."
			}},
		{Key: k("etals"), Name: "Vitrines plus grandes", Max: 6, Base: b * 0.6, Mult: 2.3, Desc: func(l int) string { return "Chaque vitrine contient " + itoa(shelfN(12, l)) + " produits." }},
		{Key: k("entrepot"), Name: "Entrepôt", Max: 12, Base: b * 0.4, Mult: 1.6, Desc: func(l int) string {
			return "Chaque palette de la réserve contient " + itoa(PalletMax(p.ID, l)) + " produits."
		}},
	}
	shelvesTo100(p.ups[2]) // (les vitrines montent jusqu'à 100 produits, comme les étals de la ferme ; 10/12 : tous les ateliers)
	scale := map[string]float64{"boulangerie": 2, "cremerie": 2.5, "glacier": 3, "boucherie": 4, "patisserie": 4, "pates": 4}[sp.id]
	p.ups = append(p.ups, p.droneUpgrades(scale)...)
	spot := func(id, label string, z Rect, needs string, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Needs: needs, Done: done})
	}
	// drones : un par vitrine (base sous la vitrine) ; soute et hélices près des employés
	for _, st := range p.Stations {
		if st.Kind == Shelf {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return "Drone acheté pour la vitrine « " + Items[it].Name + " » !" }})
		}
	}
	spot("caissiere", "Caissière", Rect{40, 960, 145, 130}, "", func(int) string { return "Caissière embauchée !" })
	spot("etals", "Vitrines +", Rect{40, 1105, 130, 120}, "", func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" })
	// (l'entrepôt s'agrandit à gauche de la réserve, côté zone du joueur)
	spot("entrepot", "Entrepôt", Rect{45, 170, 130, 124}, "", func(l int) string { return "Entrepôt agrandi : " + itoa(PalletMax(p.ID, l)) + " par palette !" })
	spot("ouvriers", sp.staff, Rect{W - 710, 1290, 130, 124}, "", func(l int) string { return "Nouvel employé : +1 !" })
	if sp.lift > 0 {
		p.liftInterior(sp.lift)
	}
	p.setupYard(-620)
	p.spawnT = 1
	return p
}

// placeName : « la crèmerie », « le supermarché »…
func placeName(id string) string {
	return map[string]string{"ferme": "la ferme", "super": "le supermarché", "boulangerie": "la boulangerie",
		"cremerie": "la crèmerie", "glacier": "le glacier", "ecole": "l'école", "italien": "le restaurant italien", "aeroport": "l'aéroport", "animalerie": "l'animalerie", "veto": "la clinique vétérinaire",
		"elevage": "la ferme d'élevage", "boucherie": "la boucherie-charcuterie", "exotique": "la ferme exotique", "port": "le port", "domaine": "le domaine", "creperie": "la crêperie", "patisserie": "la pâtisserie", "pates": "la fabrique de pâtes", "herbo": "l'herboristerie", "pharma": "la pharmacie", "parc": "le parc d'attractions", "huilerie": "l'huilerie", "pizzeria": "la pizzeria", "salon": "le salon de coiffure", "zoo": "le zoo", "aqua": "le centre aquatique", "palais": "le Palais des Douceurs", "mine": "la mine", "bijouterie": "la bijouterie", "japon": "le restaurant japonais", "fleuriste": "le fleuriste", "teinturerie": "la teinturerie", "parfumerie": "la parfumerie", "filature": "la filature", "mode": "la Maison de la Mode", "mer": "le restaurant de la mer", "sylvi": "le sylviculteur", "papeterie": "la papeterie", "bricolage": "le magasin de bricolage", "meubles": "le magasin de meubles", "commissariat": "le commissariat", "prison": "la prison", "caserne": "la caserne de pompiers", "hopital": "l'hôpital", "biblio": "la bibliothèque", "hotel": "l'hôtel", "grand": "le Grand Restaurant", "musee": "le musée"}[id]
}

// needsMet : « lieu » (acheté) ou « lieu:station » (station construite), séparés par des virgules.
func (g *Game) needsMet(needs string) bool {
	for _, n := range strings.Split(needs, ",") {
		id, st, _ := strings.Cut(n, ":")
		q := g.Place(id)
		if q == nil || !q.Owned {
			return false
		}
		if st != "" && !q.builtOrUnlocked(st) {
			return false
		}
	}
	return true
}

// needsText : ce qu'il manque, en clair.
func needsText(needs string) string {
	txt := map[string]string{"cremerie:beurre": "le beurre de la crèmerie", "cremerie:creme": "la crème (crèmerie)",
		// (30/12 : le restaurant italien)
		"pates:presse_spaghetti": "les spaghetti (fabrique de pâtes)", "pates:presse_penne": "les penne (fabrique de pâtes)",
		"pates:presse_macaronis": "les macaronis (fabrique de pâtes)", "pates:presse_farfalle": "les farfalle (fabrique de pâtes)",
		"pates:presse_rigatoni": "les rigatoni (fabrique de pâtes)", "pates:presse_fusilli": "les fusilli (fabrique de pâtes)",
		"pates:presse_tagliatelles": "les tagliatelles (fabrique de pâtes)", "pates:presse_linguine": "les linguine (fabrique de pâtes)",
		"pates:presse_raviolis": "les raviolis (fabrique de pâtes)", "pates:presse_tortellinis": "les tortellinis (fabrique de pâtes)",
		"pates:presse_lasagnes": "les lasagnes (fabrique de pâtes)", "boucherie:jambon": "le jambon (boucherie)",
		"herbo:basilic": "le basilic (herboristerie)", "ferme:courgette": "les courgettes (ma ferme)", "port:palourdes": "les palourdes (port)",
		"domaine:vin_blanc": "le vin blanc (domaine)", "domaine:biere": "la bière (domaine)", "cremerie:fromage_chevre": "le fromage de chèvre (crèmerie)",
		"exotique:chocolaterie": "la chocolaterie (ferme exotique)", "exotique:raffinerie": "la raffinerie (ferme exotique)",
		"exotique:moulin_sucre": "le sucre en poudre (ferme exotique)",
		"exotique:manguier":     "les mangues (ferme exotique)", "exotique:ananas": "les ananas (ferme exotique)",
		"exotique:cocotier": "les noix de coco (ferme exotique)",
		"ferme:cerisier":    "le cerisier (ma ferme)", "ferme:fraisier": "les fraisiers (ma ferme)", "exotique:riz": "le riz (ferme exotique)",
		"ferme:pommier": "le pommier (ma ferme)", "ferme:poirier": "le poirier (ma ferme)", "ferme:pdt": "les pommes de terre (ma ferme)", "ferme:silo": "le silo à blé (ma ferme)",
		"exotique:stock_canne": "la réserve de canne (ferme exotique)",
		"exotique:vanille":     "la vanille (ferme exotique)", "exotique:moulin_cafe": "le café moulu (ferme exotique)",
		"elevage:mare": "les canards (ferme d'élevage)", "elevage:bovin": "les bovins (ferme d'élevage)",
		"elevage:ovin": "les ovins (ferme d'élevage)", "elevage:porc": "les porcs (ferme d'élevage)",
		"elevage:abattoir_canard": "l'abattoir des canards (ferme d'élevage)", "elevage:abattoir_boeuf": "l'abattoir des bœufs (ferme d'élevage)",
		"elevage:abattoir_veau": "l'abattoir des veaux (ferme d'élevage)", "elevage:abattoir_mouton": "l'abattoir des moutons (ferme d'élevage)",
		"elevage:abattoir_agneau": "l'abattoir des agneaux (ferme d'élevage)", "elevage:abattoir_porc": "l'abattoir des porcs (ferme d'élevage)",
		"boucherie:saucisse": "les saucisses (boucherie)", "boucherie:hache": "le steak haché (boucherie)", "boucherie:magret": "les magrets (boucherie)",
		"ferme:chou": "la salade (ma ferme)", "ferme:poireau": "les poireaux (ma ferme)", "port:thon": "le thon (port)",
		"exotique:bananier": "les bananes (ferme exotique)", "exotique:cannelle": "la cannelle (ferme exotique)",
		"cremerie:fromage_brebis": "le fromage de brebis (crèmerie)", "glacier:glace_vanille": "la glace à la vanille (glacier)", "domaine:whisky": "le whisky (domaine)", "domaine:rhum": "le rhum (domaine)",
		"exotique:citronnier": "les citrons (ferme exotique)", "exotique:oranger": "les oranges (ferme exotique)",
		"ferme:abricotier": "l'abricotier (ma ferme)", "ferme:figuier": "le figuier (ma ferme)", "ferme:ruche": "les ruches (ma ferme)",
		"ferme:etable": "l'étable (ma ferme)", "ferme:poulailler": "le poulailler (ma ferme)", "port:marais": "le marais salant (port)", "port:perles": "le parc à huîtres perlières (port)",
		"huilerie:noisetier": "les noisetiers (huilerie)", "huilerie:noyer": "les noyers (huilerie)", "huilerie:presse_tournesol": "la presse à tournesol (huilerie)",
		"domaine:alcool_poire": "l'alcool de poire (domaine)", "domaine:vodka": "la vodka (domaine)", "palais:pectine": "le chaudron à pectine",
		"palais:four_chicle": "le four à chiclé", "exotique:stock_seve": "la réserve de sève (ferme exotique)", "exotique:sapotillier": "le sapotillier (ferme exotique)",
		"herbo:menthe": "la menthe (herboristerie)", "ferme:murier": "le mûrier (ma ferme)", "herbo:eucalyptus": "l'eucalyptus (herboristerie)",
		"huilerie:presse_lin": "la presse à lin (huilerie)", "huilerie:stock_brou": "la réserve de brou (huilerie)", "ferme:stock_cire": "la réserve de cire (ma ferme)",
		"fleuriste:res_dahlias": "la réserve de dahlias (fleuriste)", "fleuriste:res_iris": "la réserve d'iris (fleuriste)",
		"fleuriste:res_roses": "la réserve de roses (fleuriste)", "fleuriste:res_jasmin": "la réserve de jasmin (fleuriste)", "fleuriste:res_lys": "la réserve de lys (fleuriste)",
		"herbo:alambic_lavande": "l'alambic à lavande (herboristerie)", "huilerie:moulin_olive": "le moulin à huile d'olive (huilerie)",
		"port:huitres": "les huîtres (port)", "port:cabillaud": "le cabillaud (port)", "port:stjacques": "les coquilles Saint-Jacques (port)",
		"port:moules": "les moules (port)", "port:gambas": "les gambas (port)", "port:saumon": "le saumon (port)", "port:sardine": "les sardines (port)",
		"cremerie:fromage_blanc": "le fromage blanc (crèmerie)", "ferme:tomate": "les tomates (ma ferme)", // (21/12 : le restaurant de la mer)
		"huilerie:olivier": "les oliviers (huilerie)", "port:langoustines": "les langoustines (port)", "port:homards": "les homards (port)", // (29/12 : le Grand Restaurant)
		"boucherie:foie_gras": "le foie gras (boucherie)", "boucherie:steak": "les steaks (boucherie)", "exotique:sechoir_poivre": "le séchoir à poivre (ferme exotique)",
		"boulangerie:brioches": "les brioches (boulangerie)", "exotique:avocatier": "les avocats (ferme exotique)", "domaine:vin_rouge": "le vin rouge (domaine)",
		"ferme:grenier": "le grenier à foin (ma ferme)", "ferme:carotte": "les carottes (ma ferme)", "ferme:stock_feuilles": "la réserve de feuilles (ma ferme)",
		"teinturerie:res_rouge": "la réserve de rouge (teinturerie)", "teinturerie:res_bleu": "la réserve de bleu (teinturerie)",
		"teinturerie:res_jaune":    "la réserve de jaune (teinturerie)",
		"filature:res_mode_tissus": "les réserves de tissus (filature)", "filature:res_mode_pelotes": "les réserves de pelotes (filature)",
		"filature:res_mode_fils": "les réserves de fils (filature)", "elevage:peau_vache": "la réserve de peaux de vache (ferme d'élevage)",
		"elevage:peau_veau": "la réserve de peaux de veau (ferme d'élevage)", "elevage:peau_mouton": "la réserve de peaux de mouton (ferme d'élevage)",
		"exotique:hevea": "les hévéas (ferme exotique)", "mine:fonderie_cuivre": "la fonderie de cuivre (mine)",
		"mine:fonderie_argent": "la fonderie d'argent (mine)",
		"sylvi:foret_papier":   "la forêt à papier (sylviculteur)", "sylvi:tour_bols": "le tour à bols (sylviculteur)",
		"sylvi:jouets": "les jouets en bois (sylviculteur)", "sylvi:crayons": "les crayons (sylviculteur)",
		"sylvi:bois_oeuvre": "le bois d'œuvre (sylviculteur)", "mine:fonderie_fer": "la fonderie de fer (mine)",
		"sylvi:teck": "les tecks (sylviculteur)", "sylvi:acajou": "les acajous (sylviculteur)", "sylvi:ebene": "les ébéniers (sylviculteur)",
		"mine:fonderie_or": "la fonderie d'or (mine)", "cremerie:fromage": "le fromage de vache (crèmerie)"}
	var parts []string
	for _, n := range strings.Split(needs, ",") {
		t := txt[n]
		if t == "" {
			id, _, _ := strings.Cut(n, ":")
			t = placeName(id)
		}
		parts = append(parts, t)
	}
	return "Il faut " + strings.Join(parts, " et ")
}

// builtOrUnlocked : la station « id » est construite, ou le déblocage « id » est
// payé (« elevage:bovin » : le déblocage des bovins, dont le pré s'appelle pre_bovin).
func (p *Place) builtOrUnlocked(id string) bool {
	if s := p.Station(id); s != nil {
		return s.Built
	}
	for _, u := range p.Unlocks {
		if u.ID == id {
			return u.Done
		}
	}
	return false
}

// liftInterior : le bâtiment grandit vers le haut : tout l'intérieur (réserve, machines,
// vitrines, caisse, cases au sol, achats) monte de dy ; les quais (au bord de la route) et
// le parking ne bougent pas. (Crèmerie : ses quais passent sous ses vitrines.)
func (p *Place) liftInterior(dy float64) {
	p.Top = -dy
	p.Lift = dy
	mv := func(r *Rect) {
		if r.W > 0 || r.H > 0 {
			r.Y -= dy
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Dock || s.yard {
			continue
		}
		mv(&s.Body)
		mv(&s.Zone)
		mv(&s.OutZone)
		mv(&s.OutZone2)
		if s.Spot != (V{}) {
			s.Spot.Y -= dy
		}
		if s.QueueHead != (V{}) {
			s.QueueHead.Y -= dy
		}
	}
	for _, sp := range p.Spots {
		mv(&sp.Zone)
	}
	for _, u := range p.Unlocks {
		mv(&u.Zone)
	}
}

// palNearX : (31/12, demande : à la fabrique de pâtes, « décaler vers la droite le stock d'œufs, de viande et de
// fromage pour qu'ils soient au-dessus des machines qui en ont besoin ») la palette se pose au-dessus de la première
// machine qui l'utilise (sans chevaucher la palette d'avant).
func palNearX(sp workshopSpec, mx []float64, it Item, i int, pal float64) float64 {
	x := 200 + float64(i)*pal
	for k, r := range sp.recipes {
		for _, in := range r.in {
			if in == it {
				return math.Max(x, mx[k])
			}
		}
	}
	return x
}

// palBestXs : (31/12, demande : à la crèmerie, « place l'entrepôt de manière à rentabiliser au maximum les
// mouvements des employés (par exemple : mettre à droite, au-dessus du milk-shake à la noisette, les noisettes) »)
// chaque palette vise le milieu des machines qui l'utilisent (les noisettes au-dessus de leur seul milk-shake, le
// premier ingrédient, le lait, reste à gauche, au-dessus des premières machines) ; on les range dans cet ordre, une tous les palGap au moins, en les écartant le moins
// possible de leur place idéale (régression isotone : les palettes qui se gênent se partagent l'écart).
func palBestXs(sp workshopSpec, mx []float64, W float64) map[Item]float64 {
	const palW, palGap = 160.0, 220.0
	type pl struct {
		it    Item
		ideal float64
	}
	var ps []pl
	for i, it := range sp.inputs {
		sum, n := 0.0, 0.0
		for k, r := range sp.recipes {
			for _, in := range r.in {
				if in == it {
					sum += mx[k] + (machineW(r)-120)/2 // (le milieu de sa zone de dépôt)
					n++
				}
			}
		}
		ideal := 200 + float64(i)*palGap
		if n > 0 {
			ideal = sum/n - palW/2
		}
		if i == 0 { // (31/12, demande : « le lait reste à gauche » : la crèmerie est un lieu de départ, le joueur a
			ideal = 0 // peu de points d'école ; ses premières machines, à gauche, ont leur lait tout près)
		}
		ps = append(ps, pl{it, ideal})
	}
	sort.SliceStable(ps, func(a, b int) bool { return ps[a].ideal < ps[b].ideal })
	// x[i] = y[i] + i·palGap, y croissant au plus près de ideal[i] − i·palGap (moindres carrés)
	type block struct{ sum, n float64 }
	var bs []block
	for i, q := range ps {
		bs = append(bs, block{q.ideal - float64(i)*palGap, 1})
		for len(bs) > 1 && bs[len(bs)-2].sum/bs[len(bs)-2].n > bs[len(bs)-1].sum/bs[len(bs)-1].n {
			a, b := bs[len(bs)-2], bs[len(bs)-1]
			bs = append(bs[:len(bs)-2], block{a.sum + b.sum, a.n + b.n})
		}
	}
	out := map[Item]float64{}
	i := 0
	lo := 200.0                                      // (l'entrepôt est à gauche, à x 45)
	hi := W - 330 - palW - float64(len(ps)-1)*palGap // (rien contre le mur de droite)
	for _, b := range bs {
		y := math.Max(lo, math.Min(hi, b.sum/b.n))
		for k := 0; k < int(b.n); k++ {
			out[ps[i].it] = y + float64(i)*palGap
			i++
		}
	}
	return out
}

// centerDocks : les quais du lieu centrés sous ses vitrines (dockMidXs).
func (p *Place) centerDocks() {
	x0, x1 := math.Inf(1), math.Inf(-1)
	var ds []*Station
	for _, s := range p.Stations {
		switch s.Kind {
		case Shelf:
			x0, x1 = math.Min(x0, s.Body.X), math.Max(x1, s.Body.X+s.Body.W)
		case Dock:
			ds = append(ds, s)
		}
	}
	for i, x := range dockMidXs(x0, x1, len(ds)) {
		ds[i].Body = Rect{x, 1585, 230, 50}
		ds[i].Zone = Rect{x - 10, 1470, 250, 110}
	}
}

// dockMidXs : (31/12, demande : « rapprocher les quais de livraison de l'entrée afin de les centrer à peu près sous
// les étals, afin d'équilibrer les déplacements des drones ») les bords gauches de n quais (un tous les 300) centrés
// sous les vitrines [x0, x1] ; ceux qui toucheraient la porte des clients (x = 1250) passent à sa droite, et aucun
// ne va sous la file de la caisse.
func dockMidXs(x0, x1 float64, n int) []float64 {
	const step, w = 300.0, 230.0
	x := math.Max(480, (x0+x1)/2-(float64(n-1)*step+w)/2)
	var out []float64
	for i := 0; i < n; i++ {
		if x+w+10 > 1150 && x-10 < 1350 {
			x = 1360
		}
		out = append(out, x)
		x += step
	}
	return out
}
