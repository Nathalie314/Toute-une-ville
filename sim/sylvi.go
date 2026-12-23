package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LE SYLVICULTEUR (22/12, après le restaurant de la mer). Une forêt qu'on plante, qu'on abat et qu'on
// replante. Comme le fleuriste, trois rangées :
//
//   la forêt          : une parcelle par essence (châtaignier, hêtre, charme, chêne, frêne), ses bûcherons
//   le parc à grumes  : un tas par essence ; les bûcherons y rangent les troncs abattus
//   l'atelier         : une machine par produit (fendeuses, scie, broyeur, presse, meule à charbon), ses
//                       artisans (ils se servent au parc à grumes, fabriquent, garnissent les vitrines)
//
// En bas, la boutique : le bois de chauffage se vend sur place. Les commandes des particuliers, les voleurs,
// l'incendie (la meule à charbon). Plus tard (demande) : le bois d'œuvre (pour le magasin de bricolage), le
// papier et la tournerie (pour la papeterie) s'ajouteront, avec les lieux qui les achètent.

// Les bois, puis les produits (à la fin de la liste : sauvegardes).
const (
	BoisChataignier = SylFirst + iota
	BoisHetre
	BoisCharme
	BoisChene
	BoisFrene
	BuchesChataignier
	BuchesHetre
	PetitBois
	BuchesChene
	BuchesFrene
	Granules
	Briquettes
	CharbonBois
	PanierBuches
	sylEnd
)

// (23/12, la papeterie) la forêt à papier et la tournerie : quatre bois de plus, et ce qui part à la papeterie
const (
	Peuplier = Syl2First + iota
	Epicea
	Tilleul
	Cedre
	PatePapier
	BolBois
	JouetBois
	CrayonPapier
	syl2End
)

// Bois : les cinq bois de la forêt, dans l'ordre des parcelles.
var Bois = []Item{BoisChataignier, BoisHetre, BoisCharme, BoisChene, BoisFrene}

// sylCol : une parcelle de la forêt (et son tas au parc à grumes).
type sylCol struct {
	id, name string
	it       Item
	t        float64
	unlock   string // (la seconde forêt : le déblocage qui l'ouvre ; vide : son identifiant)
}

var sylCols = []sylCol{
	{"chataigniers", "Châtaigniers", BoisChataignier, 9, ""}, {"hetres", "Hêtres", BoisHetre, 10, ""}, {"charmes", "Charmes", BoisCharme, 10.5, ""},
	{"chenes", "Chênes", BoisChene, 12, ""}, {"frenes", "Frênes", BoisFrene, 11, ""},
}

// sylCols2 : (23/12) la forêt à papier (peupliers, épicéas) et le bois de la tournerie (tilleuls, cèdres), à
// droite de la première forêt ; ils ne s'ouvrent qu'avec la papeterie (les bols : du hêtre).
var sylCols2 = []sylCol{
	{"peupliers", "Peupliers", Peuplier, 9.5, "foret_papier"}, {"epiceas", "Épicéas", Epicea, 10, "foret_papier"},
	{"tilleuls", "Tilleuls", Tilleul, 11, "jouets"}, {"cedres", "Cèdres", Cedre, 12, "crayons"},
}

// sylTable : une machine de l'atelier.
type sylTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
	unlock   string // (la seconde partie : le déblocage qui l'ouvre ; vide : son identifiant)
}

// sylTables : dans l'ordre de l'atelier (de gauche à droite), qui est celui des vitrines et des achats.
var sylTables = []sylTable{
	{"buches_chataignier", "Fendeuse : châtaignier", BuchesChataignier, []Item{BoisChataignier}, 4, ""},
	{"buches_hetre", "Fendeuse : hêtre", BuchesHetre, []Item{BoisHetre}, 4, ""},
	{"petit_bois", "Scie à petit bois", PetitBois, []Item{BoisCharme}, 4.5, ""},
	{"buches_chene", "Fendeuse : chêne", BuchesChene, []Item{BoisChene}, 5, ""},
	{"buches_frene", "Fendeuse : frêne", BuchesFrene, []Item{BoisFrene}, 5, ""},
	{"granules", "Broyeur à granulés", Granules, []Item{BoisHetre, BoisFrene}, 6, ""},
	{"briquettes", "Presse à briquettes", Briquettes, []Item{BoisChataignier, BoisCharme}, 6, ""},
	{"charbon", "Meule à charbon", CharbonBois, []Item{BoisChene, BoisHetre}, 7, ""},
	{"panier", "Paniers de bûches", PanierBuches, []Item{BoisChene, BoisHetre, BoisCharme}, 8, ""},
}

// sylTables2 : (23/12) le moulin à papier et la tournerie ; ce qu'ils font ne se vend pas ici : il part en camion
// à la papeterie (une réserve sous chaque machine).
var sylTables2 = []sylTable{
	{"moulin_papier", "Moulin à papier", PatePapier, []Item{Peuplier, Epicea}, 6, "foret_papier"},
	{"tour_bols", "Tour à bols", BolBois, []Item{BoisHetre}, 5, "tour_bols"},
	{"tour_jouets", "Atelier des jouets", JouetBois, []Item{Tilleul}, 6, "jouets"},
	{"fab_crayons", "Fabrique de crayons", CrayonPapier, []Item{Cedre, CharbonBois}, 6, "crayons"},
}

// SylColPin : (24/12, le bricolage) la parcelle des pins, à droite de la forêt à papier.
var SylColPin = sylCol{"pins", "Pins", BoisPin, 9, "bois_oeuvre"}

// sylColsRares : (25/12, le magasin de meubles) les bois rares, encore à droite : un achat par essence.
var sylColsRares = []sylCol{
	{"tecks", "Tecks", Teck, 12, "teck"}, {"acajous", "Acajous", Acajou, 13, "acajou"}, {"ebeniers", "Ébéniers", Ebene, 14, "ebene"},
}

// SylMeub : (25/12) ce qui part au magasin de meubles depuis l'espace des bois rares (les autres bois : les
// réserves du bricolage, que ses camions emportent aussi).
var SylMeub = []Item{Teck, Acajou, Ebene}

// sylRabais : (25/12, demande : « diminue les prix des autres arbres si besoin pour que ça rentre dans le budget
// total ») avec les bois rares, tous les achats du sylviculteur coûtent 0,7 fois leur prix d'avant : il reste dans
// la norme (tout débloquer ≤ 3 fois le lieu suivant) ; son coefficient ne bouge pas.
const sylRabais = 0.7

// SylBrico : (24/12) ce qui part au bricolage : le pin, et les bois de la première forêt qui lui servent
// (châtaignier : terrasses et piquets ; chêne : linteaux ; frêne et hêtre : manches d'outils).
var SylBrico = []Item{BoisPin, BoisChataignier, BoisChene, BoisFrene, BoisHetre}

// SylPapet : ce qui part à la papeterie (la réserve d'épicéa : le tan de sa tannerie, l'écorce d'épicéa).
var SylPapet = []Item{PatePapier, BolBois, JouetBois, CrayonPapier, Epicea}

// SylSold : ce que vendent les vitrines (dans l'ordre des machines).
var SylSold = func() []Item {
	var out []Item
	for _, t := range sylTables {
		out = append(out, t.out)
	}
	return out
}()

// SylBase : le prix du premier produit (les autres : +12 % chacun). Tout équipé, le sylviculteur rapporte
// environ deux fois plus que le restaurant de la mer (TestSylvi).
const SylBase = 7.4e9

func init() {
	if sylEnd != Syl2First || syl2End != PapFirst {
		panic("sylvi.go : NItems à mettre à jour (items.go)")
	}
	for i, n := range []string{"Bois de châtaignier", "Bois de hêtre", "Bois de charme", "Bois de chêne", "Bois de frêne"} {
		Items[Bois[i]] = ItemInfo{n, 100 + 10*float64(i)}
	}
	names := map[Item]string{BuchesChataignier: "Bûches de châtaignier", BuchesHetre: "Bûches de hêtre", PetitBois: "Petit bois d'allumage",
		BuchesChene: "Bûches de chêne", BuchesFrene: "Bûches de frêne", Granules: "Granulés de bois", Briquettes: "Briquettes de bois",
		CharbonBois: "Charbon de bois", PanierBuches: "Panier de bûches"}
	for k, t := range sylTables {
		Items[t.out] = ItemInfo{names[t.out], niceRound(SylBase * math.Pow(1.12, float64(k)))}
	}
	for i, n := range []string{"Bois de peuplier", "Bois d'épicéa", "Bois de tilleul", "Bois de cèdre"} {
		Items[Peuplier+Item(i)] = ItemInfo{n, 150 + 10*float64(i)}
	}
	Items[PatePapier] = ItemInfo{"Pâte à papier", 2000}
	// (les bols, les jouets et les crayons : leur prix est celui de la papeterie, qui les vend ; papeterie.go)
}

// Géométrie : les machines de l'atelier fixent la largeur ; les parcelles se répartissent au-dessus.
const (
	SylX0     = 700.0  // bord gauche de la forêt et de l'atelier
	SylTableW = 560.0  // d'une machine à la suivante (sa case « Stock + », une allée)
	SylTop    = -900.0 // haut du terrain (la forêt monte au-dessus du parc à grumes)
	sylFieldY = -780.0 // haut des parcelles
	SylParcY  = 90.0   // haut des tas du parc à grumes
	sylStepX  = 110.0  // d'un arbre à l'autre (en largeur)
	sylStepY  = 105.0  // d'un arbre à l'autre (en hauteur)
	sylCols5  = 4      // arbres par rangée
	sylRows   = 6      // rangées d'arbres
)

// (23/12) la forêt à papier et la tournerie : à droite, après une allée ; quatre parcelles, quatre machines.
var (
	Syl2X0   = SylX0 + float64(len(sylTables))*SylTableW + 400
	Syl2Span = 3200.0
)

// Syl2ColX, Syl2TableX : le milieu d'une parcelle, d'une machine de la seconde partie.
func Syl2ColX(k int) float64   { return Syl2X0 + (float64(k)+0.5)*Syl2Span/float64(len(sylCols2)) }
func Syl2TableX(k int) float64 { return Syl2X0 + (float64(k)+0.5)*Syl2Span/float64(len(sylTables2)) }

// (24/12) le bois d'œuvre : encore à droite, une parcelle de pins et les réserves du bricolage.
var (
	Syl3X0   = Syl2X0 + Syl2Span + 400
	Syl3Span = 1700.0
)

// Syl3ResX : le milieu de la réserve n° k du bois d'œuvre (dans la rangée des vitrines).
func Syl3ResX(k int) float64 { return Syl3X0 + 700 + float64(k)*250 }

// (25/12) les bois rares : encore à droite, trois parcelles ; sous chacune, sa réserve pour le magasin de meubles.
var (
	Syl4X0   = Syl3X0 + Syl3Span + 400
	Syl4Span = 2100.0
)

// Syl4ColX : le milieu de la parcelle n° k des bois rares (et de sa réserve, dans la rangée des vitrines).
func Syl4ColX(k int) float64 { return Syl4X0 + 300 + float64(k)*600 }

// SylW : la largeur du lieu.
var SylW = Syl4X0 + Syl4Span + 900

// SylColW : d'une parcelle à la suivante.
var SylColW = float64(len(sylTables)) * SylTableW / float64(len(sylCols))

// SylColX : le milieu de la parcelle (et du tas) n° k ; SylTableX : le milieu de la machine n° k.
func SylColX(k int) float64   { return SylX0 + (float64(k)+0.5)*SylColW }
func SylTableX(k int) float64 { return SylX0 + (float64(k)+0.5)*SylTableW }

// les deux espaces (pour les embauches et le repos) : un bûcheron par parcelle, un artisan par machine
var sylZones = func() []*ShopZone {
	x1 := SylX0 + float64(len(sylTables))*SylTableW
	fc, ac, pc := make([]float64, len(sylCols)), make([]float64, len(sylTables)), make([]float64, len(sylCols2)+len(sylTables2))
	oc := make([]float64, 1+len(SylBrico))
	for k := range oc {
		oc[k] = math.Round(70000*math.Pow(1.3, float64(k))/100) * 100
	}
	rc := make([]float64, 2*len(sylColsRares))
	for k := range rc {
		rc[k] = math.Round(90000*math.Pow(1.3, float64(k))/100) * 100
	}
	for k := range fc {
		fc[k] = math.Round(5000*math.Pow(1.6, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.45, float64(k))/100) * 100
	}
	for k := range pc {
		pc[k] = math.Round(60000*math.Pow(1.3, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "foret", Name: "Forêt", X0: SylX0, X1: x1, RestY: SylParcY - 55, Costs: fc},
		{ID: "atelier", Name: "Atelier", X0: SylX0, X1: x1, RestY: 975, Costs: ac},
		// (23/12) la forêt à papier et la tournerie : un bûcheron par parcelle, un artisan par machine
		{ID: "papier", Name: "Papier et tournerie", X0: Syl2X0 - 100, X1: Syl2X0 + Syl2Span, RestY: SylParcY - 55, Costs: pc},
		// (24/12) le bois d'œuvre : un bûcheron pour les pins, un porteur par réserve du bricolage
		{ID: "oeuvre", Name: "Bois d'œuvre", X0: Syl3X0 - 100, X1: Syl3X0 + Syl3Span, RestY: SylParcY - 55, Costs: oc},
		// (25/12) les bois rares : un bûcheron par parcelle, un porteur par réserve du magasin de meubles
		{ID: "rares", Name: "Bois rares", X0: Syl4X0 - 100, X1: Syl4X0 + Syl4Span, RestY: SylParcY - 55, Costs: rc},
	}
}()

// sylUnlocks : les déblocages, dans l'ordre (prix de base, avant le coefficient du lieu).
var sylUnlocks = []string{
	"chataigniers", "buches_chataignier", "hetres", "buches_hetre", "charmes", "petit_bois",
	"chenes", "buches_chene", "frenes", "buches_frene", "granules", "briquettes", "charbon", "panier",
}

// sylUnlocks2 : (23/12) les déblocages de la papeterie (secrets jusqu'à son achat), plus chers que les autres.
// Quatre achats (la règle des paliers : le sylviculteur ne doit pas coûter plus de trois fois la papeterie) : la
// forêt à papier (peupliers, épicéas, moulin et réserves), le tour à bols, les jouets (tilleuls et leur atelier), les
// crayons (cèdres et leur fabrique).
var sylUnlocks2 = []string{"foret_papier", "tour_bols", "jouets", "crayons"}

// sylHint : l'explication d'un déblocage.
func sylHint(id string) string {
	switch id {
	case "foret_papier":
		return "Des peupliers, des épicéas et le moulin qui les broie en pâte à papier : elle part en camion à la papeterie, avec du bois d'épicéa (le tan de sa tannerie)."
	case "tour_bols":
		return "Un tour à bois : des bols en hêtre, qui partent en camion à la papeterie."
	case "jouets":
		return "Des tilleuls et l'atelier qui en fait des jouets en bois : ils partent en camion à la papeterie."
	case "crayons":
		return "Des cèdres et la fabrique de crayons : une mine de charbon de bois dans un crayon de cèdre. Ils partent en camion à la papeterie."
	case "teck":
		return "Des tecks, un bois rare qui ne craint pas l'eau : il part en camion au magasin de meubles (ses tables)."
	case "acajou":
		return "Des acajous, un bois rare d'un beau rouge : il part en camion au magasin de meubles (ses commodes)."
	case "ebene":
		return "Des ébéniers, le plus rare des bois, presque noir : il part en camion au magasin de meubles (ses cabinets)."
	case "bois_oeuvre":
		return "Des pins, et les réserves du bricolage : le pin, le châtaignier, le chêne, le frêne et le hêtre partent en camion à sa scierie et à ses outils."
	}
	for _, c := range sylCols {
		if c.id == id {
			return "Les bûcherons abattent les arbres, rangent les troncs au parc à grumes et replantent."
		}
	}
	return "Une machine de l'atelier : un artisan y travaille le bois du parc à grumes."
}

// IsSylTas : un tas du parc à grumes (les bûcherons y rangent les troncs, les artisans s'y servent).
func (s *Station) IsSylTas() bool {
	return s.place == "sylvi" && s.Kind == Machine && len(s.Inputs) == 1 && s.Inputs[0] == s.Item
}

// addSylCol : une parcelle de 4 × 6 arbres ; dessous, son tas au parc à grumes.
func (p *Place) addSylCol(c sylCol, cx float64) {
	fw := 40 + sylStepX*sylCols5
	fx := cx - fw/2
	unl, team := c.id, "foret"
	if c.unlock != "" {
		unl, team = c.unlock, "papier"
	}
	if c.unlock == "bois_oeuvre" {
		team = "oeuvre"
	}
	if c.unlock == "teck" || c.unlock == "acajou" || c.unlock == "ebene" {
		team = "rares"
	}
	s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.it, Time: c.t, Unlock: unl, Team: team}
	s.Body = Rect{fx, sylFieldY, fw, sylRows*sylStepY + 50}
	s.Zone = s.Body
	for kk := 0; kk < sylRows; kk++ {
		r := sylRows - 1 - kk
		for j := 0; j < sylCols5; j++ {
			cc := j
			if kk%2 == 1 {
				cc = sylCols5 - 1 - j
			}
			s.Slots = append(s.Slots, V{fx + 75 + float64(cc)*sylStepX, sylFieldY + 80 + float64(r)*sylStepY})
		}
	}
	s.Plants = []Plant{{P: s.Slots[0], G: 1}}
	p.Stations = append(p.Stations, s)
	m := &Station{ID: "tas_" + c.id, Name: "Grumes : " + c.name, Kind: Machine, Item: c.it, Inputs: []Item{c.it},
		Time: 0.3, PileMax: 40, BufMax: 12, Unlock: unl, Team: team, Shared: true}
	m.Body = Rect{cx - 130, SylParcY, 260, 160}
	m.Zone = Rect{cx - 135, SylParcY + 178, 130, 90}
	m.OutZone = Rect{cx + 5, SylParcY + 178, 130, 90}
	p.Stations = append(p.Stations, m)
}

func newSylvi(g *Game) *Place {
	W := SylW
	p := &Place{ID: "sylvi", Name: "Le sylviculteur", W: W, H: 1800, Top: SylTop,
		g: g, rng: rand.New(rand.NewSource(541)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// la forêt : une parcelle de 4 × 6 arbres par essence ; dessous, son tas au parc à grumes
	for k, c := range sylCols {
		p.addSylCol(c, SylColX(k))
	}
	// l'atelier : une machine par produit, sa vitrine dessous
	for k, t := range sylTables {
		cx := SylTableX(k)
		mw := 260 + 50*math.Max(0, float64(len(t.in)-1))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: "atelier"}
		m.Shared = t.id == "charbon" // (23/12 : la fabrique de crayons y prend son charbon de bois)
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
		s := &Station{ID: "etal_" + itoa(int(t.out)), Name: "Vitrine : " + Items[t.out].Name, Kind: Shelf, Item: t.out, StockMax: 12, Unlock: t.id, Team: "atelier"}
		s.Body = Rect{cx - 110, shelfY, 220, shelfH}
		s.Zone = Rect{cx - 118, shelfY - 95, 236, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	// (23/12) la forêt à papier et la tournerie, à droite ; leurs machines, et une réserve sous chacune
	for k, c := range sylCols2 {
		p.addSylCol(c, Syl2ColX(k))
	}
	for k, t := range sylTables2 {
		cx := Syl2TableX(k)
		mw := 260 + 50*math.Max(0, float64(len(t.in)-1))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.unlock, Team: "papier"}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
		s := &Station{ID: "res_" + t.id, Name: tr.F("Réserve : {p} (papeterie)", "p", lowerFirst(Items[t.out].Name)), Kind: Shelf, Item: t.out,
			StockMax: 30, NoSale: true, Unlock: t.unlock, Team: "papier"}
		s.Body = Rect{cx - 110, shelfY, 220, shelfH}
		s.Zone = Rect{cx - 118, shelfY - 95, 236, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	{ // la réserve d'épicéa (le tan de la tannerie de la papeterie), à droite de son tas au parc à grumes
		cx := Syl2ColX(1)
		s := &Station{ID: "res_epicea", Name: tr.F("Réserve : {p} (papeterie)", "p", lowerFirst(Items[Epicea].Name)), Kind: Shelf, Item: Epicea,
			StockMax: 30, NoSale: true, Team: "papier", Unlock: "foret_papier"}
		s.Body = Rect{cx + 170, SylParcY + 30, 180, shelfH}
		s.Zone = Rect{cx + 160, SylParcY + 102, 200, 92}
		s.Spot = V{cx + 260, SylParcY + 200}
		s.Pad = Rect{cx + 200, SylParcY + 205, 120, 104}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_papeterie", "papeterie", Syl2X0+Syl2Span/2-115)
	// (24/12) le bois d'œuvre : les pins (leur tas au parc à grumes), puis une réserve par bois du bricolage,
	// dans la rangée des vitrines ; les porteurs les remplissent aux tas du parc à grumes
	p.addSylCol(SylColPin, Syl3X0+250)
	for k, it := range SylBrico {
		cx := Syl3ResX(k)
		s := &Station{ID: "res_brico_" + itoa(int(it)), Name: tr.F("Réserve : {p} (bricolage)", "p", lowerFirst(Items[it].Name)), Kind: Shelf, Item: it,
			StockMax: 30, NoSale: true, Unlock: "bois_oeuvre", Team: "oeuvre"}
		s.Body = Rect{cx - 100, shelfY, 200, shelfH}
		s.Zone = Rect{cx - 108, shelfY - 95, 216, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_bricolage", "bricolage", Syl3X0+1000)
	// (25/12) les bois rares : leurs parcelles (leur tas au parc à grumes), une réserve sous chacune ; le quai des
	// meubles emporte aussi les bois des réserves du bricolage (hêtre, chêne, frêne, pin, châtaignier)
	for k, c := range sylColsRares {
		cx := Syl4ColX(k)
		p.addSylCol(c, cx)
		s := &Station{ID: "res_meub_" + itoa(int(c.it)), Name: tr.F("Réserve : {p} (meubles)", "p", lowerFirst(Items[c.it].Name)), Kind: Shelf, Item: c.it,
			StockMax: 30, NoSale: true, Unlock: c.unlock, Team: "rares"}
		s.Body = Rect{cx - 100, shelfY, 200, shelfH}
		s.Zone = Rect{cx - 108, shelfY - 95, 216, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_meubles", "meubles", Syl4ColX(1)+300)
	reg := &Station{ID: "caisse", Name: "Caisse", Kind: Register, HireKey: "caissiere", QueueDown: 5}
	reg.Body = Rect{180, shelfY, 210, shelfH}
	reg.Spot = V{285, shelfY - 40}
	reg.Zone = Rect{200, shelfY - 100, 170, 96}
	reg.QueueHead = V{285, shelfY + shelfH + 40}
	p.Stations = append(p.Stations, reg)
	trash := &Station{ID: "poubelle", Name: "Compost", Kind: Trash}
	trash.Body = Rect{W - 160, 925, 84, 76}
	trash.Zone = Rect{W - 180, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)

	// --- déblocages, dans l'ordre : de 5 000 à 500 000 (avant le coefficient du lieu) ; rien n'est offert
	for i, id := range sylUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == id && (s.Kind == Field || (s.Kind == Machine && !s.IsSylTas())) {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Field {
					at = Rect{c.X - 90, s.Body.Y + s.Body.H - 140, 180, 130}
				}
				break
			}
		}
		cost := niceRound(sylRabais * 5000 * math.Pow(500000.0/5000, float64(i)/float64(len(sylUnlocks)-1)))
		p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: name, Cost: cost, Zone: at, Hint: sylHint(id)})
	}
	// (23/12) la forêt à papier et la tournerie : dès que la papeterie est achetée (sans se montrer avant), de
	// 510 000 à 570 000 (plus cher que tout le reste)
	needs := map[string][]string{"tour_bols": {"hetres"}, "crayons": {"charbon"}, "bois_oeuvre": {"frenes"},
		"teck": {"bois_oeuvre"}, "acajou": {"teck"}, "ebene": {"acajou"}}
	for i, id := range append(append([]string{}, sylUnlocks2...), "bois_oeuvre", "teck", "acajou", "ebene") {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == id && s.Kind == Machine && !s.IsSylTas() {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				break
			}
		}
		cost := sylRabais * (510000 + 20000*float64(i))
		need := needs[id]
		where, locked := "papeterie", "Il faut la papeterie"
		if id == "bois_oeuvre" { // (24/12 : au parc à grumes, devant le tas des pins)
			where, locked, name = "bricolage", "Il faut le magasin de bricolage", "Bois d'œuvre"
			cost = sylRabais * 280000 // (une seule parcelle : le sylviculteur reste dans la norme, TestPaliers)
			c := p.Station("tas_pins").Body.C()
			at = Rect{c.X - 90, c.Y - 65, 180, 130}
		}
		for k, c := range sylColsRares { // (25/12 : les bois rares, au parc à grumes, devant leur tas ; plus chers que tout)
			if id == c.unlock {
				where, locked, name = "meubles", "Il faut le magasin de meubles", c.name
				cost = sylRabais * (590000 + 20000*float64(k))
				t := p.Station("tas_" + c.id).Body.C()
				at = Rect{t.X - 90, t.Y - 65, 180, 130}
			}
		}
		p.Unlocks = append(p.Unlocks, (&Unlock{ID: id, Name: name, Cost: cost, Zone: at, Hint: sylHint(id),
			Requires: func() bool {
				if !g.Owns(where) {
					return false
				}
				for _, n := range need {
					if !p.builtOrUnlocked(n) {
						return false
					}
				}
				return true
			},
			Locked: locked, Secret: true}).waitFor(where))
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// --- améliorations
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{2500}, Desc: func(int) string { return "Elle encaisse les clients à ta place." }},
		{Key: k("etals"), Name: "Vitrines plus grandes", Max: 6, Base: 3000, Mult: 2.3, Desc: func(l int) string { return "Chaque vitrine contient " + itoa(shelfN(12, l)) + " produits." }},
	}
	shelvesTo100(p.ups[1])
	p.ups = append(p.ups, p.teamUpgrades("Employé", "Il ne travaille que dans son espace.")...)
	for _, u := range p.droneUpgrades(2) { // (23/12) les drones des réserves de la papeterie (pas des vitrines)
		for _, it := range append(append(append([]Item{}, SylPapet...), SylBrico...), SylMeub...) {
			if u.Key == k(droneKey(it)) {
				p.ups = append(p.ups, u)
			}
		}
	}
	for _, st := range p.Stations {
		if st.Kind == Shelf && st.NoSale {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return tr.F("Drone acheté pour « {p} » !", "p", Items[it].Name) }})
		}
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" }})
	// les embauches : à gauche de la forêt (bûcherons) et de l'atelier (artisans), hors des chemins
	for _, z := range sylZones {
		z := z
		y := -480.0
		label, done := "Bûcheron", "Bûcheron +1 !"
		x := SylX0 - 280
		switch z.ID {
		case "atelier":
			y, label, done = 640, "Artisan", "Artisan +1 !"
		case "papier": // (dans l'allée entre les deux forêts)
			x, label, done = Syl2X0-310, "Papier et tournerie", "Embauché !"
		case "oeuvre": // (24/12 : dans l'allée suivante)
			x, label, done = Syl3X0-310, "Bois d'œuvre", "Embauché !"
		case "rares": // (25/12 : et la suivante)
			x, label, done = Syl4X0-310, "Bois rares", "Embauché !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{x, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// SylShowcase : un sylviculteur tout équipé (captures d'écran) ; n = 2 : tout juste acheté.
func (g *Game) SylShowcase(n int) {
	p := g.Place("sylvi")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		if u.Requires == nil || u.Requires() { // (la seconde forêt : seulement avec la papeterie)
			p.complete(u)
		}
	}
	for _, z := range sylZones {
		if (z.ID != "papier" || g.Owns("papeterie")) && (z.ID != "oeuvre" || g.Owns("bricolage")) && (z.ID != "rares" || g.Owns("meubles")) {
			g.Levels[p.key(teamKey(z.ID))] = z.Max()
		}
	}
	g.Levels[p.key("caissiere")] = 1
	for _, s := range p.Stations {
		if s.Kind == Field {
			s.Plants = nil
			for k, sl := range s.Slots {
				s.Plants = append(s.Plants, Plant{P: sl, G: float64(k%4) / 3})
			}
		}
		if s.IsSylTas() {
			s.Pile = 20
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// sylOrder : un particulier commande du bois pour l'hiver (nil : moins de deux vitrines). Une fois sur
// quatre, un gîte qui fait le plein : des paniers de bûches, du charbon pour le barbecue et du petit bois,
// même si le sylviculteur ne les fait pas encore (pour amener à les ouvrir).
func (g *Game) sylOrder() *Order {
	p := g.Place("sylvi")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built && !s.NoSale {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("sylvi"), At: "sylvi", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.25 {
		o.Lines = []OrderLine{{It: PanierBuches, N: 3 + g.rng.Intn(4)}, {It: CharbonBois, N: 4 + g.rng.Intn(4)}, {It: PetitBois, N: 6 + g.rng.Intn(6)}}
	} else {
		k := 2
		if len(its) >= 4 && g.rng.Float64() < 0.4 {
			k = 3
		}
		used := map[Item]bool{}
		for len(o.Lines) < k {
			it := its[g.rng.Intn(len(its))]
			if used[it] {
				continue
			}
			used[it] = true
			o.Lines = append(o.Lines, OrderLine{It: it, N: 3 + g.rng.Intn(6)})
		}
	}
	value := 0.0
	for _, l := range o.Lines {
		value += Items[l.It].Price * float64(l.N)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}
