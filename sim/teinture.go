package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LA TEINTURERIE (19/12, après le fleuriste). Des couleurs faites avec des plantes, comme autrefois. Trois rangées :
//
//   le jardin des teintures : garance, pastel, gaude, acacias (la gomme arabique), coquelicots, indigo, sureau, safran
//   les cuves               : chaque plante y bout et devient un pigment (une poudre de couleur, qui ne se vend
//                             pas) ; les dahlias et les iris arrivent du fleuriste, le brou de noix de l'huilerie ;
//                             le mélangeur fait le noir ; à gauche, les palettes des bases (huile de lin de
//                             l'huilerie, miel et cire d'abeille de ma ferme) et la réserve de gomme
//   l'atelier               : une machine par produit (peintures, encres, aquarelles, pastels, les boîtes et le
//                             coffret de l'artiste), sa vitrine dessous
//
// Les bases, comme les vrais peintres : la peinture à l'huile de lin, l'encre et l'aquarelle à la gomme arabique
// (l'aquarelle avec un peu de miel), le pastel à la cire d'abeille. Plus tard, les pigments partiront à La Filature.
// Les commandes des particuliers, les voleurs, l'incendie (les cuves chauffent) ; rien au supermarché.

const (
	// le jardin
	Garance = TeintFirst + iota
	PastelPl
	Gaude
	Coquelicot
	Safran
	IndigoPl
	Sureau
	Gomme
	// ce qui vient d'ailleurs (en camion)
	CireAbeille // (ma ferme : une seconde récolte des ruches)
	BrouNoix    // (l'huilerie : l'écorce verte des noix)
	// les pigments (les cuves)
	PigRouge
	PigBleu
	PigJaune
	PigRose
	PigOrange
	PigVert
	PigIndigo
	PigViolet
	PigBrun
	PigNoir
	PigOr
	// les produits (l'atelier)
	PeintRouge
	PeintBleue
	PeintJaune
	AquaPetite
	PastelRose
	PastelOrange
	PeintVerte
	EncreBleue
	PastelViolet
	EncreBrune
	EncreNoire
	AquaGrande
	BoitePeinture
	BoitePastels
	CoffretArtiste
	teintEnd
)

// teintField : un champ du jardin des teintures.
type teintField struct {
	id, name string
	it       Item
	t        float64
}

var teintFields = []teintField{
	{"garance", "Garance", Garance, 7}, {"pastel", "Pastel des teinturiers", PastelPl, 7.5}, {"gaude", "Gaude", Gaude, 8},
	{"acacias", "Acacias", Gomme, 8}, {"coquelicots", "Coquelicots", Coquelicot, 8.5}, {"indigo", "Indigotiers", IndigoPl, 9},
	{"sureau", "Sureaux", Sureau, 9.5}, {"safran", "Safran", Safran, 11},
}

// teintSlot : une place de la rangée du milieu (une cuve, une palette, la réserve de gomme).
type teintSlot struct {
	id, name string
	kind     Kind
	out      Item
	in       []Item
	t        float64
	unlock   string // le déblocage qui la construit
	team     string
}

// teintMid : la rangée du milieu, de gauche à droite : les bases de l'atelier près de ses premières machines,
// puis les cuves dans l'ordre où elles s'achètent (une palette juste avant la cuve qu'elle nourrit).
var teintMid = []teintSlot{
	{"pal_huile", "Palette : huile de lin", Pallet, HuileLin, nil, 0, "peint_rouge", "atelier"},
	{"pal_miel", "Palette : miel", Pallet, Miel, nil, 0, "aqua_petite", "atelier"},
	{"pal_cire", "Palette : cire d'abeille", Pallet, CireAbeille, nil, 0, "pastel_rose", "atelier"},
	{"res_gomme", "Réserve de gomme", Machine, Gomme, []Item{Gomme}, 0.3, "acacias", "jardin"},
	{"cuve_garance", "Cuve de garance", Machine, PigRouge, []Item{Garance}, 3, "cuve_garance", "jardin"},
	{"cuve_pastel", "Cuve de pastel", Machine, PigBleu, []Item{PastelPl}, 3.2, "cuve_pastel", "jardin"},
	{"cuve_gaude", "Cuve de gaude", Machine, PigJaune, []Item{Gaude}, 3.4, "cuve_gaude", "jardin"},
	{"cuve_coquelicot", "Cuve de coquelicots", Machine, PigRose, []Item{Coquelicot}, 3.6, "cuve_coquelicot", "jardin"},
	{"pal_dahlia", "Palette : dahlias", Pallet, Dahlia, nil, 0, "cuve_dahlia", "jardin"},
	{"cuve_dahlia", "Cuve de dahlias", Machine, PigOrange, []Item{Dahlia}, 3.8, "cuve_dahlia", "jardin"},
	{"pal_iris", "Palette : iris", Pallet, Iris, nil, 0, "cuve_iris", "jardin"},
	{"cuve_iris", "Cuve d'iris", Machine, PigVert, []Item{Iris}, 4, "cuve_iris", "jardin"},
	{"cuve_indigo", "Cuve d'indigo", Machine, PigIndigo, []Item{IndigoPl}, 4.2, "cuve_indigo", "jardin"},
	{"cuve_sureau", "Cuve de sureau", Machine, PigViolet, []Item{Sureau}, 4.4, "cuve_sureau", "jardin"},
	{"pal_brou", "Palette : brou de noix", Pallet, BrouNoix, nil, 0, "cuve_brou", "jardin"},
	{"cuve_brou", "Cuve de brou de noix", Machine, PigBrun, []Item{BrouNoix}, 4.6, "cuve_brou", "jardin"},
	{"cuve_noir", "Mélangeur du noir", Machine, PigNoir, []Item{PigIndigo, PigRouge, PigBrun}, 5, "cuve_noir", "jardin"},
	{"cuve_safran", "Cuve de safran", Machine, PigOr, []Item{Safran}, 5, "cuve_safran", "jardin"},
}

// teintTable : une machine de l'atelier.
type teintTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
}

// teintTables : dans l'ordre de l'atelier (de gauche à droite), qui est celui des vitrines et des achats.
var teintTables = []teintTable{
	{"peint_rouge", "Peinture rouge", PeintRouge, []Item{PigRouge, HuileLin}, 4},
	{"peint_bleue", "Peinture bleue", PeintBleue, []Item{PigBleu, HuileLin}, 4},
	{"peint_jaune", "Peinture jaune", PeintJaune, []Item{PigJaune, HuileLin}, 4.5},
	{"aqua_petite", "Aquarelles (petite boîte)", AquaPetite, []Item{PigRouge, PigBleu, PigJaune, Gomme, Miel}, 6},
	{"pastel_rose", "Pastels roses", PastelRose, []Item{PigRose, CireAbeille}, 4.5},
	{"pastel_orange", "Pastels orange", PastelOrange, []Item{PigOrange, CireAbeille}, 5},
	{"peint_verte", "Peinture verte", PeintVerte, []Item{PigVert, HuileLin}, 5},
	{"encre_bleue", "Encre bleue", EncreBleue, []Item{PigIndigo, Gomme}, 5},
	{"pastel_violet", "Pastels violets", PastelViolet, []Item{PigViolet, CireAbeille}, 5.5},
	{"encre_brune", "Encre brune", EncreBrune, []Item{PigBrun, Gomme}, 5.5},
	{"encre_noire", "Encre noire", EncreNoire, []Item{PigNoir, Gomme}, 6},
	{"aqua_grande", "Aquarelles (grande boîte)", AquaGrande, []Item{PigOr, PigVert, PigViolet, Gomme, Miel}, 7},
	{"boite_peinture", "Boîtes de peinture", BoitePeinture, []Item{PeintRouge, PeintBleue, PeintJaune, PeintVerte}, 7},
	{"boite_pastels", "Boîtes de pastels", BoitePastels, []Item{PastelRose, PastelOrange, PastelViolet}, 7},
	{"coffret", "Coffrets de l'artiste", CoffretArtiste, []Item{BoitePeinture, AquaGrande, BoitePastels, EncreNoire}, 9},
}

// TeintSold : ce que vendent les vitrines (dans l'ordre de l'atelier).
var TeintSold = func() []Item {
	var out []Item
	for _, t := range teintTables {
		out = append(out, t.out)
	}
	return out
}()

// TeintPourFil : les pigments qui partent aussi à la filature (19/12), et leurs réserves.
var TeintPourFil = []Item{PigRouge, PigIndigo, PigJaune}

var teintRes = map[Item]string{PigRouge: "res_rouge", PigIndigo: "res_bleu", PigJaune: "res_jaune"}

// TeintPigments : les pigments, dans l'ordre des cuves.
var TeintPigments = []Item{PigRouge, PigBleu, PigJaune, PigRose, PigOrange, PigVert, PigIndigo, PigViolet, PigBrun, PigNoir, PigOr}

func init() {
	if teintEnd != ParfFirst {
		panic("teinture.go : NItems à mettre à jour (items.go)")
	}
	for i, n := range []string{"Garance", "Feuilles de pastel", "Gaude", "Coquelicots", "Safran", "Feuilles d'indigo", "Baies de sureau", "Gomme arabique"} {
		Items[Garance+Item(i)] = ItemInfo{n, 120 + 10*float64(i)}
	}
	Items[CireAbeille] = ItemInfo{"Cire d'abeille", 60}
	Items[BrouNoix] = ItemInfo{"Brou de noix", 70}
	for i, n := range []string{"Rouge de garance", "Bleu de pastel", "Jaune de gaude", "Rose de coquelicot", "Orange de dahlia", "Vert d'iris",
		"Bleu indigo", "Violet de sureau", "Brun de noix", "Noir", "Or de safran"} {
		Items[TeintPigments[i]] = ItemInfo{n, 1000 + 100*float64(i)}
	}
	// les produits : un lieu qui vient après le fleuriste (ses bouquets : 20 à 140 millions ; tout équipée, elle rapporte environ deux fois plus que lui) ; une boîte vaut un
	// peu plus que ce qu'elle contient
	names := map[Item]string{PeintRouge: "Peinture rouge", PeintBleue: "Peinture bleue", PeintJaune: "Peinture jaune",
		AquaPetite: "Petite boîte d'aquarelles", PastelRose: "Pastel rose", PastelOrange: "Pastel orange", PeintVerte: "Peinture verte",
		EncreBleue: "Encre bleue", PastelViolet: "Pastel violet", EncreBrune: "Encre brune", EncreNoire: "Encre noire",
		AquaGrande: "Grande boîte d'aquarelles", BoitePeinture: "Boîte de peinture", BoitePastels: "Boîte de pastels",
		CoffretArtiste: "Coffret de l'artiste"}
	k := 0
	for _, t := range teintTables {
		pr := 0.0
		for _, in := range t.in {
			if in >= PeintRouge && in < teintEnd {
				pr += Items[in].Price
			}
		}
		if pr > 0 {
			pr = niceRound(pr * 1.3) // (une boîte, le coffret)
		} else {
			pr = niceRound(1.25e8 * math.Pow(1.12, float64(k)))
			k++
		}
		Items[t.out] = ItemInfo{names[t.out], pr}
	}
	// les cuves chauffent : elles peuvent prendre feu
	for _, s := range teintMid {
		if s.kind == Machine && s.id != "res_gomme" {
			hotIDs["teinturerie"] = append(hotIDs["teinturerie"], s.id)
		}
	}
}

// Géométrie : les machines de l'atelier fixent la largeur ; le jardin et la rangée des cuves se répartissent au-dessus.
const (
	TeintX0     = 700.0  // bord gauche du jardin et de l'atelier
	TeintTableW = 520.0  // d'une machine de l'atelier à la suivante
	TeintTop    = -760.0 // haut du terrain
	teintFieldY = -640.0 // haut des champs
	TeintCuveY  = 90.0   // haut de la rangée des cuves
)

// TeintW : la largeur du lieu.
var TeintW = TeintX0 + float64(len(teintTables))*TeintTableW + 900

// teintSpan : la largeur du jardin, des cuves et de l'atelier.
var teintSpan = float64(len(teintTables)) * TeintTableW

// TeintFieldX, TeintMidX, TeintTableX : le milieu d'un champ, d'une place de la rangée du milieu, d'une machine de l'atelier.
func TeintFieldX(k int) float64 {
	return TeintX0 + (float64(k)+0.5)*teintSpan/float64(len(teintFields))
}
func TeintMidX(k int) float64   { return TeintX0 + (float64(k)+0.5)*teintSpan/float64(len(teintMid)) }
func TeintTableX(k int) float64 { return TeintX0 + (float64(k)+0.5)*TeintTableW }

// les deux espaces : le jardin et les cuves (un teinturier par champ et par cuve), l'atelier (un artisan par machine)
var teintZones = func() []*ShopZone {
	n := len(teintFields)
	for _, s := range teintMid {
		if s.kind == Machine && s.id != "res_gomme" {
			n++
		}
	}
	jc, ac := make([]float64, n), make([]float64, len(teintTables))
	for k := range jc {
		jc[k] = math.Round(5000*math.Pow(1.3, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.4, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "jardin", Name: "Jardin et cuves", X0: TeintX0, X1: TeintX0 + teintSpan, RestY: TeintCuveY - 55, Costs: jc},
		{ID: "atelier", Name: "Atelier", X0: TeintX0, X1: TeintX0 + teintSpan, RestY: 975, Costs: ac},
	}
}()

// teintUnlocks : les déblocages, dans l'ordre (rien n'est offert, 19/12) ; à côté, ce qu'il faut ailleurs.
var teintUnlocks = []struct{ id, needs string }{
	{"garance", ""}, {"cuve_garance", ""}, {"peint_rouge", "huilerie:presse_lin"},
	{"pastel", ""}, {"cuve_pastel", ""}, {"peint_bleue", "huilerie:presse_lin"},
	{"gaude", ""}, {"cuve_gaude", ""}, {"peint_jaune", "huilerie:presse_lin"},
	{"acacias", ""}, {"aqua_petite", "ferme:ruche"},
	{"coquelicots", ""}, {"cuve_coquelicot", ""}, {"pastel_rose", "ferme:stock_cire"},
	{"cuve_dahlia", "fleuriste:res_dahlias"}, {"pastel_orange", "ferme:stock_cire"},
	{"cuve_iris", "fleuriste:res_iris"}, {"peint_verte", "huilerie:presse_lin"},
	{"indigo", ""}, {"cuve_indigo", ""}, {"encre_bleue", ""},
	{"sureau", ""}, {"cuve_sureau", ""}, {"pastel_violet", "ferme:stock_cire"},
	{"cuve_brou", "huilerie:stock_brou"}, {"encre_brune", ""},
	{"cuve_noir", ""}, {"encre_noire", ""},
	{"safran", ""}, {"cuve_safran", ""}, {"aqua_grande", "ferme:ruche"},
	{"boite_peinture", ""}, {"boite_pastels", ""}, {"coffret", ""},
}

// teintHint : l'explication d'un déblocage.
func teintHint(id string) string {
	switch id {
	case "acacias":
		return "Les acacias donnent la gomme arabique : la base des encres et des aquarelles."
	case "cuve_dahlia":
		return "Les dahlias arrivent du fleuriste, en camion : ils donnent un orange cuivré."
	case "cuve_iris":
		return "Les iris arrivent du fleuriste, en camion : ils donnent le vert d'iris des peintres d'autrefois."
	case "cuve_brou":
		return "Le brou de noix arrive de l'huilerie, en camion : il donne un brun profond."
	case "cuve_noir":
		return "Le mélangeur fait le noir avec trois pigments : le bleu indigo, le rouge de garance et le brun de noix."
	}
	for _, f := range teintFields {
		if f.id == id {
			return "Une plante à teinture : elle ne se vend pas, elle part à sa cuve."
		}
	}
	for _, s := range teintMid {
		if s.id == id {
			return "La plante bout dans la cuve et devient un pigment, une poudre de couleur pour l'atelier."
		}
	}
	return "Une machine de l'atelier : un artisan y fait ce produit avec les pigments et les bases, puis le pose dans sa vitrine."
}

// newTeinture : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de la rangée du
// milieu à la place la plus proche des machines qui s'en servent (reorderMid).
func newTeinture(g *Game) *Place {
	reorderMid(&teintMidDone, teintMid, func() *Place { return newTeinture0(g) }, func(c teintSlot) string { return c.id }, TeintMidX)
	return newTeinture0(g)
}

var teintMidDone bool

func newTeinture0(g *Game) *Place {
	W := TeintW
	p := &Place{ID: "teinturerie", Name: "La teinturerie", W: W, H: 1800, Top: TeintTop,
		g: g, rng: rand.New(rand.NewSource(419)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// le jardin : un champ de trois colonnes et cinq rangées par plante
	for k, c := range teintFields {
		cx := TeintFieldX(k)
		cols := 3
		fw := 40 + 80*float64(cols)
		fx := cx - fw/2
		s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.it, Time: c.t, Unlock: c.id, Team: "jardin"}
		s.Body = Rect{fx, teintFieldY, fw, 5*90 + 60}
		s.Zone = s.Body
		for kk, r := range []int{4, 3, 2, 1, 0} {
			for j := 0; j < cols; j++ {
				cc := j
				if kk%2 == 1 {
					cc = cols - 1 - j
				}
				s.Slots = append(s.Slots, V{fx + 60 + float64(cc)*80, teintFieldY + 60 + float64(r)*90})
			}
		}
		s.Plants = []Plant{{P: s.Slots[0], G: 1}}
		p.Stations = append(p.Stations, s)
	}
	// la rangée du milieu : les palettes, la réserve de gomme, les cuves
	for k, c := range teintMid {
		cx := TeintMidX(k)
		unl := c.unlock
		if c.id == "res_gomme" {
			unl = "acacias"
		}
		if c.kind == Pallet {
			s := &Station{ID: c.id, Name: c.name, Kind: Pallet, Item: c.out, PileMax: 40, Unlock: unl, Team: c.team}
			s.Body = Rect{cx - 80, TeintCuveY + 40, 160, 90}
			s.Zone = Rect{cx - 85, TeintCuveY + 178, 170, 90}
			p.Stations = append(p.Stations, s)
			continue
		}
		m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.t, PileMax: 24, BufMax: 10, Unlock: unl, Team: c.team, Shared: true}
		if c.id == "res_gomme" {
			m.PileMax, m.BufMax = 40, 12
		}
		m.Body = Rect{cx - 100, TeintCuveY, 200, 160}
		m.Zone = Rect{cx - 115, TeintCuveY + 178, 112, 90}
		m.OutZone = Rect{cx + 3, TeintCuveY + 178, 112, 90}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une machine par produit, sa vitrine dessous
	for k, t := range teintTables {
		cx := TeintTableX(k)
		mw := 260 + 40*math.Max(0, float64(len(t.in)-2))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: "atelier"}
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
	// (19/12, la filature) les réserves de rouge, de bleu et de jaune, à gauche de la rangée des cuves : les
	// teinturiers y rangent le surplus (l'atelier d'abord), un drone les porte au camion de la filature
	for i, it := range TeintPourFil {
		x := 40 + float64(i)*195
		s := &Station{ID: teintRes[it], Name: tr.F("Réserve : {p}", "p", Items[it].Name), Kind: Shelf, Item: it,
			StockMax: 30, NoSale: true, Team: "jardin", Unlock: teintRes[it]}
		s.Body = Rect{x, TeintCuveY + 30, 170, shelfH}
		s.Zone = Rect{x - 10, TeintCuveY + 102, 190, 92}
		s.Spot = V{x + 85, TeintCuveY + 200}
		s.Pad = Rect{x + 25, TeintCuveY + 205, 120, 104}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_filature", "filature", 1450)   // (près des réserves, à droite du portail)
	p.dock("quai_papeterie", "papeterie", 1710) // (23/12 : les pigments des papiers de couleur de la papeterie)
	p.dock("quai_bricolage", "bricolage", 1970) // (24/12 : le pigment jaune de la peinture du bricolage)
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

	// --- déblocages, dans l'ordre : de 5 000 à 500 000 (avant le coefficient du lieu)
	for i, u := range teintUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == u.id && (s.Kind == Field || s.Kind == Machine) && !(s.ID == "res_gomme") {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Field {
					at = Rect{c.X - 90, s.Body.Y + s.Body.H - 140, 180, 130}
				}
				break
			}
		}
		cost := niceRound(5000 * math.Pow(500000.0/5000, float64(i)/float64(len(teintUnlocks)-1)))
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: teintHint(u.id)}
		if need := u.needs; need != "" {
			un.Requires = func() bool { return g.needsMet(need) }
			un.Locked, un.Need = needsText(need), need
		}
		p.Unlocks = append(p.Unlocks, un)
	}
	for i, it := range TeintPourFil { // (19/12) dès que la filature est achetée (et la cuve), sans se montrer avant
		id, cuve := teintRes[it], []string{"cuve_garance", "cuve_indigo", "cuve_gaude"}[i]
		c := p.Station(id).Body.C()
		p.Unlocks = append(p.Unlocks, (&Unlock{ID: id, Name: p.Station(id).Name, Cost: []float64{520000, 540000, 560000}[i],
			Zone: Rect{c.X - 85, c.Y - 40, 170, 130}, Hint: []string{"Le surplus de ce pigment part en camion à la filature et à la papeterie (l'atelier d'abord).", "Le surplus de ce pigment part en camion à la filature et à la papeterie (l'atelier d'abord).", "Le surplus de ce pigment part en camion à la filature, à la papeterie et au bricolage (l'atelier d'abord)."}[i],
			Requires: func() bool {
				return (g.Owns("filature") || g.Owns("papeterie") || (i == 2 && g.Owns("bricolage"))) && p.builtOrUnlocked(cuve)
			},
			Locked: []string{"Il faut la filature ou la papeterie", "Il faut la filature ou la papeterie", "Il faut la filature, la papeterie ou le magasin de bricolage"}[i], Secret: true}).waitFor([][]string{{"filature", "papeterie"}, {"filature", "papeterie"}, {"filature", "papeterie", "bricolage"}}[i]...))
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
	for _, u := range p.droneUpgrades(2) { // (19/12) les drones des réserves de la filature (pas des vitrines)
		for _, it := range TeintPourFil {
			if u.Key == k(droneKey(it)) {
				p.ups = append(p.ups, u)
			}
		}
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" }})
	for _, st := range p.Stations {
		if st.Kind == Shelf && st.NoSale {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return tr.F("Drone acheté pour « {p} » !", "p", Items[it].Name) }})
		}
	}
	// les embauches : à gauche du jardin (teinturiers) et de l'atelier (artisans), hors des chemins
	for _, z := range teintZones {
		z := z
		y := -420.0
		label, done := "Teinturier", "Teinturier +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Artisan", "Artisan +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{TeintX0 - 280, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupTapis(TeintX0-60, TeintX0+teintSpan+60, func(s *Station) bool { return s.Kind == Machine && s.Body.Y > 400 })
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// brouTime : le temps d'un brou de noix, selon les noyers adultes de l'huilerie (comme la sève du sapotillier).
func (p *Place) brouTime() float64 {
	n := 0
	for _, id := range []string{"noyer", "noyer_2", "noyer_3"} {
		if s := p.Station(id); s != nil && s.Built {
			for _, pl := range s.Plants {
				if pl.Young <= 0 {
					n++
				}
			}
		}
	}
	if n == 0 {
		return 1e9
	}
	return 24 / float64(n)
}

// TeintShowcase : une teinturerie toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les palettes
// venues d'ailleurs sont pleines.
func (g *Game) TeintShowcase(n int) {
	p := g.Place("teinturerie")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range teintZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	g.Levels[p.key("caissiere")] = 1
	for _, s := range p.Stations {
		if p.Tap != nil && s.Kind == Machine && s.Body.Y > 400 {
			g.Levels[p.key(tapisKey(s.ID))] = 1
		}
		if s.Kind == Field {
			s.Plants = nil
			for k, sl := range s.Slots {
				s.Plants = append(s.Plants, Plant{P: sl, G: float64(k%4) / 3})
			}
		}
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// teintOrder : un particulier commande des couleurs (nil : moins de deux vitrines), même celles que la
// teinturerie ne fait pas encore (pour amener à les ouvrir), une fois sur cinq : la rentrée d'un élève des
// beaux-arts (un coffret, des encres noires, des boîtes de pastels).
func (g *Game) teintOrder() *Order {
	p := g.Place("teinturerie")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("teinturerie"), At: "teinturerie", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.2 {
		o.Lines = []OrderLine{{It: CoffretArtiste, N: 1}, {It: EncreNoire, N: 3 + g.rng.Intn(4)}, {It: BoitePastels, N: 2 + g.rng.Intn(3)}}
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
