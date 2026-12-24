package sim

import (
	"math"
	"math/rand"
)

// LA PARFUMERIE (19/12, après la teinturerie). Des parfums, des savons et des bougies, faits avec des fleurs.
// Trois rangées, comme la teinturerie :
//
//   le jardin des parfums : violettes, mimosa, orangers (la fleur d'oranger), tubéreuses, ylang-ylang, patchouli,
//                           vétiver
//   les alambics          : chaque fleur y devient une essence (qui ne se vend pas) ; les roses, le jasmin, les lys
//                           et les iris arrivent du fleuriste ; la vanille de la ferme exotique infuse dans sa cuve ;
//                           l'alambic des roses et celui de la fleur d'oranger donnent aussi une eau florale, qui se
//                           vend telle quelle ; à gauche, les palettes de l'atelier : la vodka du domaine, la cire
//                           d'abeille de ma ferme, l'huile essentielle de lavande de l'herboristerie, l'huile d'olive
//                           de l'huilerie
//   l'atelier             : une machine par produit (eaux de toilette, parfums, savons, bougies, le coffret) ;
//                           les vitrines, dessous, avec leurs testeurs
//
// Les bases : l'eau de toilette et le parfum à la vodka (de l'alcool), le savon à l'huile d'olive, la bougie à la
// cire d'abeille. Les flacons arrivent tout seuls. Les commandes des particuliers, de l'hôpital (des savons, de
// l'eau de rose) et de l'école (la fête des mères) ; les voleurs ; l'incendie (les alambics) ; rien au supermarché.

const (
	// le jardin
	Violette = ParfFirst + iota
	Mimosa
	FleurOranger
	Tubereuse
	Ylang
	Patchouli
	Vetiver
	// les essences (les alambics)
	EssViolette
	EssMimosa
	Neroli
	EssTubereuse
	EssYlang
	EssPatchouli
	EssVetiver
	EssRose
	EssJasmin
	EssIris
	EssLys
	ExtVanille
	// les produits (dans l'ordre des vitrines)
	EdtViolette
	EdtMimosa
	BougieMimosa
	EdtLavande
	SavonLavande
	EauRose
	EdtRose
	SavonRose
	EauOranger
	EdtOranger
	SavonOranger
	EdtJasmin
	ParfClairbourg
	BougieVanille
	ParfSoir
	ParfOriental
	ParfBoise
	CoffretParfum
	parfEnd
)

var parfFields = []teintField{
	{"violettes", "Violettes", Violette, 7}, {"mimosa", "Mimosas", Mimosa, 7.5}, {"orangers", "Orangers", FleurOranger, 8},
	{"tubereuses", "Tubéreuses", Tubereuse, 8.5}, {"ylang", "Ylang-ylang", Ylang, 9}, {"patchouli", "Patchouli", Patchouli, 9.5},
	{"vetiver", "Vétiver", Vetiver, 10},
}

// parfMid : la rangée du milieu, de gauche à droite : les alambics dans l'ordre où ils s'achètent (une palette juste
// avant l'alambic qu'elle nourrit), les palettes de l'atelier près de leurs premières machines (la vodka au milieu :
// onze machines s'en servent).
var parfMid = []teintSlot{
	{"alambic_violette", "Alambic des violettes", Machine, EssViolette, []Item{Violette}, 3, "alambic_violette", "jardin"},
	{"alambic_mimosa", "Alambic du mimosa", Machine, EssMimosa, []Item{Mimosa}, 3.2, "alambic_mimosa", "jardin"},
	{"pal_cire", "Palette : cire d'abeille", Pallet, CireAbeille, nil, 0, "bougie_mimosa", "atelier"},
	{"pal_lavande", "Palette : huile essentielle de lavande", Pallet, HELavande, nil, 0, "edt_lavande", "atelier"},
	{"pal_olive", "Palette : huile d'olive", Pallet, HuileOlive, nil, 0, "savon_lavande", "atelier"},
	{"pal_rose", "Palette : roses", Pallet, Rose, nil, 0, "alambic_rose", "jardin"},
	{"alambic_rose", "Alambic des roses", Machine, EssRose, []Item{Rose}, 3.4, "alambic_rose", "jardin"},
	{"alambic_oranger", "Alambic de la fleur d'oranger", Machine, Neroli, []Item{FleurOranger}, 3.6, "alambic_oranger", "jardin"},
	{"pal_jasmin", "Palette : jasmin", Pallet, Jasmin, nil, 0, "alambic_jasmin", "jardin"},
	{"alambic_jasmin", "Alambic du jasmin", Machine, EssJasmin, []Item{Jasmin}, 3.8, "alambic_jasmin", "jardin"},
	{"pal_vodka", "Palette : vodka", Pallet, Vodka, nil, 0, "edt_violette", "atelier"},
	{"pal_vanille", "Palette : vanille", Pallet, Vanille, nil, 0, "cuve_vanille", "jardin"},
	{"cuve_vanille", "Cuve d'infusion de vanille", Machine, ExtVanille, []Item{Vanille}, 4, "cuve_vanille", "jardin"},
	{"alambic_tubereuse", "Alambic des tubéreuses", Machine, EssTubereuse, []Item{Tubereuse}, 4.2, "alambic_tubereuse", "jardin"},
	{"pal_lys", "Palette : lys", Pallet, Lys, nil, 0, "alambic_lys", "jardin"},
	{"alambic_lys", "Alambic des lys", Machine, EssLys, []Item{Lys}, 4.4, "alambic_lys", "jardin"},
	{"alambic_ylang", "Alambic de l'ylang-ylang", Machine, EssYlang, []Item{Ylang}, 4.6, "alambic_ylang", "jardin"},
	{"alambic_patchouli", "Alambic du patchouli", Machine, EssPatchouli, []Item{Patchouli}, 4.8, "alambic_patchouli", "jardin"},
	{"alambic_vetiver", "Alambic du vétiver", Machine, EssVetiver, []Item{Vetiver}, 5, "alambic_vetiver", "jardin"},
	{"pal_iris", "Palette : iris", Pallet, Iris, nil, 0, "alambic_iris", "jardin"},
	{"alambic_iris", "Alambic des iris", Machine, EssIris, []Item{Iris}, 5.2, "alambic_iris", "jardin"},
}

// parfEaux : les alambics qui donnent aussi une eau florale (leur seconde sortie).
var parfEaux = map[string]Item{"alambic_rose": EauRose, "alambic_oranger": EauOranger}

// parfTables : l'atelier, de gauche à droite (l'ordre des achats).
var parfTables = []teintTable{
	{"edt_violette", "Eau de toilette à la violette", EdtViolette, []Item{EssViolette, Vodka}, 4},
	{"edt_mimosa", "Eau de toilette au mimosa", EdtMimosa, []Item{EssMimosa, Vodka}, 4},
	{"bougie_mimosa", "Bougies au mimosa", BougieMimosa, []Item{EssMimosa, CireAbeille}, 4.5},
	{"edt_lavande", "Eau de toilette à la lavande", EdtLavande, []Item{HELavande, Vodka}, 4.5},
	{"savon_lavande", "Savons à la lavande", SavonLavande, []Item{HELavande, HuileOlive}, 4.5},
	{"edt_rose", "Eau de toilette à la rose", EdtRose, []Item{EssRose, Vodka}, 5},
	{"savon_rose", "Savons à la rose", SavonRose, []Item{EssRose, HuileOlive}, 5},
	{"edt_oranger", "Eau de toilette à la fleur d'oranger", EdtOranger, []Item{Neroli, Vodka}, 5},
	{"savon_oranger", "Savons à la fleur d'oranger", SavonOranger, []Item{Neroli, HuileOlive}, 5.5},
	{"edt_jasmin", "Eau de toilette au jasmin", EdtJasmin, []Item{EssJasmin, Vodka}, 5.5},
	{"parf_clairbourg", "Parfum « Clairbourg »", ParfClairbourg, []Item{EssRose, EssJasmin, ExtVanille, Vodka}, 7},
	{"bougie_vanille", "Bougies à la vanille", BougieVanille, []Item{ExtVanille, CireAbeille}, 5.5},
	{"parf_soir", "Parfum « Soir d'été »", ParfSoir, []Item{EssTubereuse, EssLys, EssJasmin, Vodka}, 7},
	{"parf_oriental", "Parfum « Oriental »", ParfOriental, []Item{EssYlang, EssPatchouli, ExtVanille, Vodka}, 7.5},
	{"parf_boise", "Parfum « Boisé »", ParfBoise, []Item{EssVetiver, EssIris, EssPatchouli, Vodka}, 8},
	{"coffret_parfum", "Atelier des coffrets", CoffretParfum, []Item{ParfClairbourg, SavonRose, BougieVanille}, 9},
	// (31/12, le cirque) le maquillage de scène des artistes : de la cire, de l'huile, des essences
	{"fard_blanc", "Fards : blanc de clown", FardBlanc, []Item{CireAbeille, HuileOlive}, 5},
	{"fard_rouge", "Fards : rouge", FardRouge, []Item{CireAbeille, EssRose}, 5.5},
	{"fard_paillete", "Fards : pailletés", FardPaillete, []Item{CireAbeille, EssIris, HuileOlive}, 6},
	{"fond_teint", "Fonds de teint de scène", FondTeint, []Item{HuileOlive, EssViolette}, 6},
}

// ParfSold : ce que vendent les vitrines, dans leur ordre (les eaux florales près de leur alambic).
var ParfSold = func() []Item {
	var out []Item
	for it := EdtViolette; it < parfEnd; it++ {
		out = append(out, it)
	}
	return append(out, CirqFards...) // (31/12 : le maquillage du cirque, qui se vend aussi ici)
}()

// ParfEssences : les essences, dans l'ordre des alambics.
var ParfEssences = []Item{EssViolette, EssMimosa, EssRose, Neroli, EssJasmin, ExtVanille, EssTubereuse, EssLys, EssYlang, EssPatchouli, EssVetiver, EssIris}

func init() {
	if parfEnd != FilFirst {
		panic("parfum.go : NItems à mettre à jour (items.go)")
	}
	for i, n := range []string{"Violettes", "Mimosa", "Fleurs d'oranger", "Tubéreuses", "Fleurs d'ylang-ylang", "Feuilles de patchouli", "Racines de vétiver"} {
		Items[Violette+Item(i)] = ItemInfo{n, 130 + 10*float64(i)}
	}
	for i, n := range []string{"Essence de violette", "Essence de mimosa", "Néroli", "Essence de tubéreuse", "Essence d'ylang-ylang", "Essence de patchouli",
		"Essence de vétiver", "Essence de rose", "Essence de jasmin", "Essence d'iris", "Essence de lys", "Extrait de vanille"} {
		Items[EssViolette+Item(i)] = ItemInfo{n, 1200 + 100*float64(i)}
	}
	// les produits : un lieu qui vient après la teinturerie (environ deux fois ce qu'elle rapporte) ; le coffret
	// vaut un peu plus que ce qu'il contient
	names := map[Item]string{EdtViolette: "Eau de toilette à la violette", EdtMimosa: "Eau de toilette au mimosa", BougieMimosa: "Bougie au mimosa",
		EdtLavande: "Eau de toilette à la lavande", SavonLavande: "Savon à la lavande", EauRose: "Eau de rose", EdtRose: "Eau de toilette à la rose",
		SavonRose: "Savon à la rose", EauOranger: "Eau de fleur d'oranger", EdtOranger: "Eau de toilette à la fleur d'oranger",
		SavonOranger: "Savon à la fleur d'oranger", EdtJasmin: "Eau de toilette au jasmin", ParfClairbourg: "Parfum « Clairbourg »",
		BougieVanille: "Bougie à la vanille", ParfSoir: "Parfum « Soir d'été »", ParfOriental: "Parfum « Oriental »", ParfBoise: "Parfum « Boisé »",
		CoffretParfum: "Coffret parfumé", FardBlanc: "Fard blanc", FardRouge: "Fard rouge", FardPaillete: "Fard pailleté",
		FondTeint: "Fond de teint de scène"}
	for k, it := range ParfSold {
		if it == CoffretParfum {
			continue
		}
		Items[it] = ItemInfo{names[it], niceRound(1.7e8 * math.Pow(1.12, float64(k)))}
	}
	pr := 0.0
	for _, t := range parfTables {
		if t.out == CoffretParfum {
			for _, in := range t.in {
				pr += Items[in].Price
			}
		}
	}
	Items[CoffretParfum] = ItemInfo{names[CoffretParfum], niceRound(pr * 1.3)}
	// les alambics chauffent : ils peuvent prendre feu
	for _, s := range parfMid {
		if s.kind == Machine {
			hotIDs["parfumerie"] = append(hotIDs["parfumerie"], s.id)
		}
	}
}

// Géométrie : comme la teinturerie.
const (
	ParfX0     = 700.0
	ParfTableW = 520.0
	ParfTop    = -760.0
	parfFieldY = -640.0
	ParfAlamY  = 90.0 // haut de la rangée des alambics
)

// ParfW : la largeur du lieu.
var ParfW = ParfX0 + float64(len(parfTables))*ParfTableW + 900

var parfSpan = float64(len(parfTables)) * ParfTableW

// ParfFieldX, ParfMidX, ParfTableX, ParfVitX : le milieu d'un champ, d'une place de la rangée du milieu, d'une
// machine de l'atelier, d'une vitrine.
func ParfFieldX(k int) float64 { return ParfX0 + (float64(k)+0.5)*parfSpan/float64(len(parfFields)) }
func ParfMidX(k int) float64   { return ParfX0 + (float64(k)+0.5)*parfSpan/float64(len(parfMid)) }
func ParfTableX(k int) float64 { return ParfX0 + (float64(k)+0.5)*ParfTableW }
func ParfVitX(k int) float64   { return ParfX0 + (float64(k)+0.5)*parfSpan/float64(len(ParfSold)) }

// les deux espaces : le jardin et les alambics (un distillateur par champ et par alambic), l'atelier (un
// parfumeur par machine)
var parfZones = func() []*ShopZone {
	n := len(parfFields)
	for _, s := range parfMid {
		if s.kind == Machine {
			n++
		}
	}
	jc, ac := make([]float64, n), make([]float64, len(parfTables))
	for k := range jc {
		jc[k] = math.Round(5000*math.Pow(1.3, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.4, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "jardin", Name: "Jardin et alambics", X0: ParfX0, X1: ParfX0 + parfSpan, RestY: ParfAlamY - 55, Costs: jc},
		{ID: "atelier", Name: "Atelier", X0: ParfX0, X1: ParfX0 + parfSpan, RestY: 975, Costs: ac},
	}
}()

// parfUnlocks : les déblocages, dans l'ordre (rien n'est offert : « le joueur n'est plus un débutant ») ; à côté,
// ce qu'il faut ailleurs.
var parfUnlocks = []struct{ id, needs string }{
	{"violettes", ""}, {"alambic_violette", ""}, {"edt_violette", "domaine:vodka"},
	{"mimosa", ""}, {"alambic_mimosa", ""}, {"edt_mimosa", ""},
	{"bougie_mimosa", "ferme:stock_cire"},
	{"edt_lavande", "herbo:alambic_lavande"}, {"savon_lavande", "huilerie:moulin_olive"},
	{"alambic_rose", "fleuriste:res_roses"}, {"edt_rose", ""}, {"savon_rose", ""},
	{"orangers", ""}, {"alambic_oranger", ""}, {"edt_oranger", ""}, {"savon_oranger", ""},
	{"alambic_jasmin", "fleuriste:res_jasmin"}, {"edt_jasmin", ""},
	{"cuve_vanille", "exotique:vanille"}, {"parf_clairbourg", ""}, {"bougie_vanille", ""},
	{"tubereuses", ""}, {"alambic_tubereuse", ""}, {"alambic_lys", "fleuriste:res_lys"}, {"parf_soir", ""},
	{"ylang", ""}, {"alambic_ylang", ""}, {"patchouli", ""}, {"alambic_patchouli", ""}, {"parf_oriental", ""},
	{"vetiver", ""}, {"alambic_vetiver", ""}, {"alambic_iris", "fleuriste:res_iris"}, {"parf_boise", ""},
	{"coffret_parfum", ""},
	// (31/12, le cirque) le maquillage, plus cher que le coffret (extCost, extension)
	{"fard_blanc", ""}, {"fard_rouge", ""}, {"fard_paillete", ""}, {"fond_teint", ""},
}

// parfHint : l'explication d'un déblocage.
func parfHint(id string) string {
	switch id {
	case "alambic_rose":
		return "Les roses arrivent du fleuriste, en camion : l'alambic en tire l'essence de rose, et de l'eau de rose qui se vend telle quelle."
	case "alambic_oranger":
		return "La fleur d'oranger donne le néroli, et de l'eau de fleur d'oranger qui se vend telle quelle."
	case "alambic_jasmin", "alambic_lys", "alambic_iris":
		return "Ces fleurs arrivent du fleuriste, en camion : l'alambic en tire l'essence."
	case "cuve_vanille":
		return "Les gousses de vanille arrivent de la ferme exotique, en bateau puis en camion : elles infusent dans la cuve."
	case "bougie_mimosa", "bougie_vanille":
		return "Une bougie : de la cire d'abeille (ma ferme) et une essence."
	case "savon_lavande", "savon_rose", "savon_oranger":
		return "Un savon : de l'huile d'olive (l'huilerie) et une essence."
	case "edt_lavande":
		return "L'huile essentielle de lavande arrive de l'herboristerie, en camion."
	case "coffret_parfum":
		return "Le coffret : un parfum « Clairbourg », un savon à la rose et une bougie à la vanille."
	}
	for _, f := range parfFields {
		if f.id == id {
			return "Une fleur à parfum : elle ne se vend pas, elle part à son alambic."
		}
	}
	for _, s := range parfMid {
		if s.id == id {
			return "La fleur passe dans l'alambic et devient une essence, pour l'atelier."
		}
	}
	return "Une machine de l'atelier : un parfumeur y fait ce produit avec les essences et les bases (vodka, cire, huile d'olive), puis le pose dans sa vitrine."
}

// newParfum : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de la rangée du
// milieu à la place la plus proche des machines qui s'en servent (reorderMid).
func newParfum(g *Game) *Place {
	reorderMid(&parfMidDone, parfMid, func() *Place { return newParfum0(g) }, func(c teintSlot) string { return c.id }, ParfMidX)
	return newParfum0(g)
}

var parfMidDone bool

func newParfum0(g *Game) *Place {
	W := ParfW
	p := &Place{ID: "parfumerie", Name: "La parfumerie", W: W, H: 1800, Top: ParfTop,
		g: g, rng: rand.New(rand.NewSource(523)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// le jardin : un champ de trois colonnes et cinq rangées par fleur
	for k, c := range parfFields {
		cx := ParfFieldX(k)
		cols := 3
		fw := 40 + 80*float64(cols)
		fx := cx - fw/2
		s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.it, Time: c.t, Unlock: c.id, Team: "jardin"}
		s.Body = Rect{fx, parfFieldY, fw, 5*90 + 60}
		s.Zone = s.Body
		for kk, r := range []int{4, 3, 2, 1, 0} {
			for j := 0; j < cols; j++ {
				cc := j
				if kk%2 == 1 {
					cc = cols - 1 - j
				}
				s.Slots = append(s.Slots, V{fx + 60 + float64(cc)*80, parfFieldY + 60 + float64(r)*90})
			}
		}
		s.Plants = []Plant{{P: s.Slots[0], G: 1}}
		p.Stations = append(p.Stations, s)
	}
	// la rangée du milieu : les palettes, les alambics, la cuve de vanille
	for k, c := range parfMid {
		cx := ParfMidX(k)
		if c.kind == Pallet {
			s := &Station{ID: c.id, Name: c.name, Kind: Pallet, Item: c.out, PileMax: 40, Unlock: c.unlock, Team: c.team}
			s.Body = Rect{cx - 80, ParfAlamY + 40, 160, 90}
			s.Zone = Rect{cx - 85, ParfAlamY + 178, 170, 90}
			p.Stations = append(p.Stations, s)
			continue
		}
		m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.t, PileMax: 24, BufMax: 10, Unlock: c.unlock, Team: c.team, Shared: true}
		m.Body = Rect{cx - 100, ParfAlamY, 200, 160}
		m.Zone = Rect{cx - 115, ParfAlamY + 178, 112, 90}
		m.OutZone = Rect{cx + 3, ParfAlamY + 178, 112, 90}
		if eau, ok := parfEaux[c.id]; ok { // (l'essence au milieu, l'eau florale à droite)
			m.Two, m.Item2 = true, eau
			m.Zone = Rect{cx - 172, ParfAlamY + 178, 108, 90}
			m.OutZone = Rect{cx - 56, ParfAlamY + 178, 108, 90}
			m.OutZone2 = Rect{cx + 60, ParfAlamY + 178, 108, 90}
		}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une machine par produit
	for k, t := range parfTables {
		cx := ParfTableX(k)
		mw := 260 + 40*math.Max(0, float64(len(t.in)-2))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: "atelier"}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
	}
	// les vitrines, réparties sur toute la boutique (les eaux florales s'ouvrent avec leur alambic)
	for k, it := range ParfSold {
		cx := ParfVitX(k)
		unl := ""
		for _, t := range parfTables {
			if t.out == it {
				unl = t.id
			}
		}
		for id, eau := range parfEaux {
			if eau == it {
				unl = id
			}
		}
		s := &Station{ID: "etal_" + itoa(int(it)), Name: "Vitrine : " + Items[it].Name, Kind: Shelf, Item: it, StockMax: 12, Unlock: unl, Team: "atelier"}
		s.Body = Rect{cx - 110, shelfY, 220, shelfH}
		s.Zone = Rect{cx - 118, shelfY - 95, 236, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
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
	for i, u := range parfUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == u.id && (s.Kind == Field || s.Kind == Machine) {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Field {
					at = Rect{c.X - 90, s.Body.Y + s.Body.H - 140, 180, 130}
				}
				break
			}
		}
		cost := extCost(5000, 500000, i, len(parfUnlocks), len(CirqFards))
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: parfHint(u.id)}
		if need := u.needs; need != "" {
			un.Requires = func() bool { return g.needsMet(need) }
			un.Locked, un.Need = needsText(need), need
		}
		p.Unlocks = append(p.Unlocks, un)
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
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" }})
	// les embauches : à gauche du jardin (distillateurs) et de l'atelier (parfumeurs), hors des chemins
	for _, z := range parfZones {
		z := z
		y := -420.0
		label, done := "Distillateur", "Distillateur +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Parfumeur", "Parfumeur +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{ParfX0 - 280, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupTapis(ParfX0-60, ParfX0+parfSpan+60, func(s *Station) bool { return s.Kind == Machine && s.Body.Y > 400 })
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// ParfShowcase : une parfumerie toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les palettes venues
// d'ailleurs sont pleines.
func (g *Game) ParfShowcase(n int) {
	p := g.Place("parfumerie")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range parfZones {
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

// parfOrder : un particulier commande des parfums (nil : moins de deux vitrines), même ceux que la parfumerie ne
// fait pas encore (pour amener à les ouvrir) ; une fois sur cinq, un cadeau de mariage (un coffret, des parfums
// « Clairbourg », des bougies à la vanille).
func (g *Game) parfOrder() *Order {
	p := g.Place("parfumerie")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("parfumerie"), At: "parfumerie", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.2 {
		o.Lines = []OrderLine{{It: CoffretParfum, N: 1}, {It: ParfClairbourg, N: 2 + g.rng.Intn(2)}, {It: BougieVanille, N: 2 + g.rng.Intn(3)}}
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
