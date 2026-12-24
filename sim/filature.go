package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LA FILATURE (19/12, après la parfumerie). Un élevage pour le tissu, et sa mercerie. Trois rangées, comme la
// teinturerie et la parfumerie :
//
//   l'élevage et les champs : coton, lin textile (une autre variété que celui de l'huilerie), chanvre ; la bergerie
//                             (moutons mérinos : la laine), la chèvrerie (chèvres cachemire), le clapier (lapins
//                             angora), la magnanerie (vers à soie : les cocons). Les animaux sont élevés pour leur
//                             fibre (tondus, peignés), jamais pour leur viande. Ils mangent le foin et les carottes
//                             de ma ferme, et les feuilles de son mûrier (les vers à soie).
//   le filage               : une machine par fibre (égreneuse, teilleuses, rouets, dévidoir) ; les bobines et les
//                             pelotes se vendent telles quelles ; à côté, les palettes : le foin, les carottes, les
//                             feuilles, et trois pigments de la teinturerie (rouge, bleu, jaune)
//   l'atelier               : une machine par produit (corde, tissus, pelotes colorées, rideaux, tapis, kit de
//                             tricot), sur le tapis roulant (un par machine, à acheter)
//
// La boutique est une mercerie (demande : elle vient ici plutôt qu'à la Maison de la Mode). Les commandes des
// particuliers, de l'hôpital (des draps), du port (le marin : des cordes) et de la caserne (des cordes) ; les
// voleurs ; l'incendie (les machines du filage : la poussière de coton) ; rien au supermarché.

const (
	// les fibres
	Coton = FilFirst + iota
	LinTextile
	Chanvre
	Laine
	Cachemire
	Angora
	Cocon
	FeuilleMurier // (ma ferme : la seconde récolte du mûrier)
	FilChanvre    // (ne se vend pas : la corde, la toile, le tapis de chanvre)
	// les produits (dans l'ordre des vitrines)
	FilCoton
	FilLin
	PeloteLaine
	ToileCoton
	ToileLin
	PeloteRouge
	DrapLaine
	PeloteAngora
	Corde
	ToileChanvre
	TapisChanvre
	PeloteBleue
	PeloteJaune
	PeloteCachemire
	RideauxLin
	KitTricot
	TapisLaine
	RideauxCoton
	FilSoie
	Soie
	SoieTeinte
	TapisOrient
	filEnd
)

// filTop : la rangée du haut (champs et bâtiments d'animaux), de gauche à droite.
type filTopSlot struct {
	id, name string
	field    bool
	out      Item
	in       Item // ce que mangent les animaux
	t        float64
}

var filTop = []filTopSlot{
	{"coton", "Coton", true, Coton, 0, 7},
	{"lin", "Lin textile", true, LinTextile, 0, 7.5},
	{"bergerie", "Bergerie", false, Laine, Foin, 4},
	{"clapier", "Clapier", false, Angora, Carotte, 4.5},
	{"chanvre", "Chanvre", true, Chanvre, 0, 8},
	{"chevrerie", "Chèvrerie", false, Cachemire, Foin, 5},
	{"magnanerie", "Magnanerie", false, Cocon, FeuilleMurier, 5.5},
}

// filAnimals : les bâtiments d'animaux (points des soigneurs, « Sélection génétique »).
var filAnimals = map[string]bool{"bergerie": true, "clapier": true, "chevrerie": true, "magnanerie": true}

// filMid : la rangée du milieu (le filage et les palettes), de gauche à droite.
var filMid = []teintSlot{
	{"egreneuse", "Égreneuse à coton", Machine, FilCoton, []Item{Coton}, 3, "egreneuse", "elevage"},
	{"teilleuse_lin", "Teilleuse à lin", Machine, FilLin, []Item{LinTextile}, 3.2, "teilleuse_lin", "elevage"},
	{"pal_foin", "Palette : foin", Pallet, Foin, nil, 0, "bergerie", "elevage"},
	{"rouet_laine", "Rouet à laine", Machine, PeloteLaine, []Item{Laine}, 2.5, "rouet_laine", "elevage"},
	{"pal_rouge", "Palette : rouge de garance", Pallet, PigRouge, nil, 0, "pelote_rouge", "atelier"},
	{"pal_carottes", "Palette : carottes", Pallet, Carotte, nil, 0, "clapier", "elevage"},
	{"rouet_angora", "Rouet à angora", Machine, PeloteAngora, []Item{Angora}, 3.6, "rouet_angora", "elevage"},
	{"teilleuse_chanvre", "Teilleuse à chanvre", Machine, FilChanvre, []Item{Chanvre}, 3, "teilleuse_chanvre", "elevage"},
	{"pal_bleu", "Palette : bleu indigo", Pallet, PigIndigo, nil, 0, "pelote_bleue", "atelier"},
	{"pal_jaune", "Palette : jaune de gaude", Pallet, PigJaune, nil, 0, "pelote_jaune", "atelier"},
	{"rouet_cachemire", "Rouet à cachemire", Machine, PeloteCachemire, []Item{Cachemire}, 4, "rouet_cachemire", "elevage"},
	{"pal_feuilles", "Palette : feuilles de mûrier", Pallet, FeuilleMurier, nil, 0, "magnanerie", "elevage"},
	{"devidoir", "Dévidoir à cocons", Machine, FilSoie, []Item{Cocon}, 4, "devidoir", "elevage"},
}

// filTables : l'atelier, de gauche à droite (l'ordre des achats).
var filTables = []teintTable{
	{"toile_coton", "Métier à toile de coton", ToileCoton, []Item{FilCoton}, 4},
	{"toile_lin", "Métier à toile de lin", ToileLin, []Item{FilLin}, 4},
	{"pelote_rouge", "Pelotes rouges", PeloteRouge, []Item{PeloteLaine, PigRouge}, 4.5},
	{"drap_laine", "Métier à drap de laine", DrapLaine, []Item{PeloteLaine}, 4.5},
	{"corderie", "Corderie", Corde, []Item{FilChanvre}, 4.5},
	{"toile_chanvre", "Métier à toile de chanvre", ToileChanvre, []Item{FilChanvre}, 5},
	{"tapis_chanvre", "Tapis de chanvre", TapisChanvre, []Item{Corde, PigRouge}, 5.5},
	{"pelote_bleue", "Pelotes bleues", PeloteBleue, []Item{PeloteLaine, PigIndigo}, 5},
	{"pelote_jaune", "Pelotes jaunes", PeloteJaune, []Item{PeloteLaine, PigJaune}, 5},
	{"rideaux_lin", "Rideaux de lin", RideauxLin, []Item{ToileLin}, 5.5},
	{"kit_tricot", "Kits de tricot", KitTricot, []Item{PeloteRouge, PeloteBleue, PeloteJaune}, 6},
	{"tapis_laine", "Tapis de laine", TapisLaine, []Item{PeloteLaine, PigRouge, PigIndigo}, 6.5},
	{"rideaux_coton", "Rideaux de coton imprimés", RideauxCoton, []Item{ToileCoton, PigIndigo, PigJaune}, 6.5},
	{"soie", "Métier à soie", Soie, []Item{FilSoie}, 6},
	{"soie_teinte", "Soie teinte", SoieTeinte, []Item{Soie, PigRouge}, 6.5},
	{"tapis_orient", "Tapis d'Orient", TapisOrient, []Item{PeloteLaine, FilSoie, PigRouge, PigIndigo, PigJaune}, 9},
	// (26/12, l'hôtel) les draps de ses lits, ses serviettes de bain
	{"draps", "Métier à draps", Draps, []Item{ToileCoton}, 6},
	{"serviettes", "Métier à serviettes (éponge)", Serviette, []Item{FilCoton}, 6},
}

// FilSold : ce que vendent les vitrines, dans leur ordre (les bobines et les pelotes du filage aussi).
var FilSold = func() []Item {
	var out []Item
	for it := FilCoton; it < filEnd; it++ {
		out = append(out, it)
	}
	return append(out, Draps, Serviette) // (26/12 : pour l'hôtel ; ils se vendent aussi à la mercerie)
}()

// FilFibres : les fibres, dans l'ordre de la rangée du haut.
var FilFibres = []Item{Coton, LinTextile, Laine, Angora, Chanvre, Cachemire, Cocon}

func init() {
	if filEnd != ModeFirst {
		panic("filature.go : ModeFirst à mettre à jour (items.go)")
	}
	for i, n := range []string{"Coton", "Lin textile", "Chanvre", "Laine", "Cachemire", "Angora", "Cocons de soie", "Feuilles de mûrier", "Fil de chanvre"} {
		Items[Coton+Item(i)] = ItemInfo{n, 150 + 10*float64(i)}
	}
	Items[FeuilleMurier] = ItemInfo{"Feuilles de mûrier", 60}
	// les produits : un lieu qui vient après la parfumerie ; le kit de tricot vaut un peu plus que ce qu'il contient
	names := map[Item]string{FilCoton: "Bobine de fil de coton", FilLin: "Bobine de fil de lin", PeloteLaine: "Pelote de laine",
		ToileCoton: "Toile de coton", ToileLin: "Toile de lin", PeloteRouge: "Pelote de laine rouge", DrapLaine: "Drap de laine",
		PeloteAngora: "Pelote d'angora", Corde: "Corde de chanvre", ToileChanvre: "Toile de chanvre", TapisChanvre: "Tapis de chanvre",
		PeloteBleue: "Pelote de laine bleue", PeloteJaune: "Pelote de laine jaune", PeloteCachemire: "Pelote de cachemire",
		RideauxLin: "Rideaux de lin", KitTricot: "Kit de tricot", TapisLaine: "Tapis de laine", RideauxCoton: "Rideaux de coton imprimés",
		FilSoie: "Bobine de fil de soie", Soie: "Soie", SoieTeinte: "Soie teinte", TapisOrient: "Tapis d'Orient",
		Draps: "Draps", Serviette: "Serviette de bain"}
	for k, it := range FilSold {
		if it == KitTricot {
			continue
		}
		Items[it] = ItemInfo{names[it], niceRound(FilBase * math.Pow(1.12, float64(k)))}
	}
	Items[KitTricot] = ItemInfo{names[KitTricot], niceRound(1.3 * (Items[PeloteRouge].Price + Items[PeloteBleue].Price + Items[PeloteJaune].Price))}
	// les machines du filage : la poussière de coton, de lin… peut prendre feu
	for _, s := range filMid {
		if s.kind == Machine {
			hotIDs["filature"] = append(hotIDs["filature"], s.id)
		}
	}
}

// FilBase : le prix du premier produit (la bobine de fil de coton).
const FilBase = 2.4e8

// Géométrie : comme la parfumerie.
const (
	FilX0     = 700.0
	FilTableW = 520.0
	FilTop    = -760.0
	filTopY   = -640.0 // haut des champs et des bâtiments d'animaux
	FilMidY   = 90.0   // haut de la rangée du filage
)

// FilW : la largeur du lieu.
var FilW = FilX0 + float64(len(filTables))*FilTableW + 900 + FilResW

// (19/12, la Maison de la Mode) les réserves pour la Mode, à droite du tapis, au niveau du filage : les tissus,
// les pelotes, le fil de soie, la corde ; les ouvriers y rangent le surplus (les vitrines d'abord), un drone les
// porte au camion de la Mode.
const (
	FilResDX = 195.0 // d'une réserve à la suivante
	FilResW  = 14*FilResDX + 250
)

// FilResX : le bord gauche de la k-ième réserve pour la Mode.
func FilResX(k int) float64 { return FilX0 + filSpan + 400 + float64(k)*FilResDX }

var filSpan = float64(len(filTables)) * FilTableW

// FilTopX, FilMidX, FilTableX, FilVitX : le milieu d'une place de la rangée du haut, du filage, d'une machine de
// l'atelier, d'une vitrine.
func FilTopX(k int) float64   { return FilX0 + (float64(k)+0.5)*filSpan/float64(len(filTop)) }
func FilMidX(k int) float64   { return FilX0 + (float64(k)+0.5)*filSpan/float64(len(filMid)) }
func FilTableX(k int) float64 { return FilX0 + (float64(k)+0.5)*FilTableW }
func FilVitX(k int) float64   { return FilX0 + (float64(k)+0.5)*filSpan/float64(len(FilSold)) }

// les deux espaces : l'élevage, les champs et le filage (un éleveur par champ, par bâtiment d'animaux et par
// machine du filage), l'atelier (un tisserand par machine)
var filZones = func() []*ShopZone {
	n := len(filTop)
	for _, s := range filMid {
		if s.kind == Machine {
			n++
		}
	}
	jc, ac := make([]float64, n), make([]float64, len(filTables))
	for k := range jc {
		jc[k] = math.Round(6000*math.Pow(1.3, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(8000*math.Pow(1.4, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "elevage", Name: "Élevage et champs", X0: FilX0, X1: FilX0 + filSpan, RestY: FilMidY - 55, Costs: jc},
		{ID: "atelier", Name: "Atelier", X0: FilX0, X1: FilX0 + filSpan, RestY: 975, Costs: ac},
	}
}()

// filUnlocks : les déblocages, dans l'ordre (rien n'est offert) ; à côté, ce qu'il faut ailleurs.
var filUnlocks = []struct{ id, needs string }{
	{"coton", ""}, {"egreneuse", ""}, {"lin", ""}, {"teilleuse_lin", ""}, {"toile_coton", ""}, {"toile_lin", ""},
	{"bergerie", "ferme:grenier"}, {"rouet_laine", ""}, {"drap_laine", ""}, {"pelote_rouge", "teinturerie:res_rouge"},
	{"clapier", "ferme:carotte"}, {"rouet_angora", ""},
	{"chanvre", ""}, {"teilleuse_chanvre", ""}, {"corderie", ""}, {"toile_chanvre", ""}, {"tapis_chanvre", "teinturerie:res_rouge"},
	{"pelote_bleue", "teinturerie:res_bleu"}, {"pelote_jaune", "teinturerie:res_jaune"},
	{"chevrerie", "ferme:grenier"}, {"rouet_cachemire", ""},
	{"rideaux_lin", ""}, {"kit_tricot", ""}, {"tapis_laine", "teinturerie:res_rouge,teinturerie:res_bleu"},
	{"rideaux_coton", "teinturerie:res_bleu,teinturerie:res_jaune"},
	{"magnanerie", "ferme:stock_feuilles"}, {"devidoir", ""}, {"soie", ""}, {"soie_teinte", "teinturerie:res_rouge"},
	{"tapis_orient", "teinturerie:res_rouge,teinturerie:res_bleu,teinturerie:res_jaune"},
}

// filHint : l'explication d'un déblocage.
func filHint(id string) string {
	switch id {
	case "coton", "lin", "chanvre":
		return "Une plante à fibre : elle ne se vend pas, elle part au filage."
	case "bergerie":
		return "Les moutons mérinos mangent le foin de ta ferme (en camion) ; on les tond : la laine part au rouet."
	case "chevrerie":
		return "Les chèvres cachemire mangent le foin de ta ferme ; on les peigne : le cachemire part au rouet."
	case "clapier":
		return "Les lapins angora mangent les carottes de ta ferme (en camion) ; on les peigne : l'angora part au rouet."
	case "magnanerie":
		return "Les vers à soie mangent les feuilles du mûrier de ta ferme (en camion) et filent leurs cocons."
	case "egreneuse", "teilleuse_lin", "rouet_laine", "rouet_angora", "rouet_cachemire", "devidoir":
		return "Le filage : la fibre devient une bobine de fil ou une pelote, qui se vend telle quelle et sert à l'atelier."
	case "teilleuse_chanvre":
		return "Le chanvre devient du fil de chanvre (il ne se vend pas) : pour la corde, la toile et le tapis de chanvre."
	case "pelote_rouge", "pelote_bleue", "pelote_jaune":
		return "Une pelote de laine teinte : les pigments arrivent de la teinturerie, en camion."
	case "kit_tricot":
		return "Le kit de tricot : une pelote rouge, une bleue et une jaune."
	case "tapis_orient":
		return "Le tapis d'Orient : de la laine, de la soie, et le rouge, le bleu et le jaune de la teinturerie."
	}
	return "Une machine de l'atelier : un tisserand y fait ce produit, puis le pose dans sa vitrine."
}

// newFilature : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de la rangée du
// milieu à la place la plus proche des machines qui s'en servent (reorderMid).
func newFilature(g *Game) *Place {
	reorderMid(&filMidDone, filMid, func() *Place { return newFilature0(g) }, func(c teintSlot) string { return c.id }, FilMidX)
	return newFilature0(g)
}

var filMidDone bool

func newFilature0(g *Game) *Place {
	W := FilW
	p := &Place{ID: "filature", Name: "La filature", W: W, H: 1800, Top: FilTop,
		g: g, rng: rand.New(rand.NewSource(617)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// la rangée du haut : les champs (trois colonnes, cinq rangées) et les bâtiments d'animaux
	for k, c := range filTop {
		cx := FilTopX(k)
		if !c.field {
			m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: []Item{c.in}, Time: c.t, PileMax: 24, BufMax: 10, Unlock: c.id, Team: "elevage", Shared: true}
			m.Body = Rect{cx - 230, filTopY + 80, 460, 280}
			m.Zone = Rect{cx - 200, filTopY + 378, 190, 90}
			m.OutZone = Rect{cx + 10, filTopY + 378, 190, 90}
			p.Stations = append(p.Stations, m)
			continue
		}
		cols := 3
		fw := 40 + 80*float64(cols)
		fx := cx - fw/2
		s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.out, Time: c.t, Unlock: c.id, Team: "elevage"}
		s.Body = Rect{fx, filTopY, fw, 5*90 + 60}
		s.Zone = s.Body
		for kk, r := range []int{4, 3, 2, 1, 0} {
			for j := 0; j < cols; j++ {
				cc := j
				if kk%2 == 1 {
					cc = cols - 1 - j
				}
				s.Slots = append(s.Slots, V{fx + 60 + float64(cc)*80, filTopY + 60 + float64(r)*90})
			}
		}
		s.Plants = []Plant{{P: s.Slots[0], G: 1}}
		p.Stations = append(p.Stations, s)
	}
	// le filage et les palettes
	for k, c := range filMid {
		cx := FilMidX(k)
		if c.kind == Pallet {
			s := &Station{ID: c.id, Name: c.name, Kind: Pallet, Item: c.out, PileMax: 40, Unlock: c.unlock, Team: c.team}
			s.Body = Rect{cx - 80, FilMidY + 40, 160, 90}
			s.Zone = Rect{cx - 85, FilMidY + 178, 170, 90}
			p.Stations = append(p.Stations, s)
			continue
		}
		m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.t, PileMax: 24, BufMax: 10, Unlock: c.unlock, Team: c.team, Shared: true}
		m.Body = Rect{cx - 100, FilMidY, 200, 160}
		m.Zone = Rect{cx - 115, FilMidY + 178, 112, 90}
		m.OutZone = Rect{cx + 3, FilMidY + 178, 112, 90}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une machine par produit
	for k, t := range filTables {
		cx := FilTableX(k)
		mw := 260 + 40*math.Max(0, float64(len(t.in)-2))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: "atelier"}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
	}
	// les vitrines de la mercerie, réparties sur toute la boutique (les bobines et les pelotes du filage s'ouvrent
	// avec leur machine)
	for k, it := range FilSold {
		cx := FilVitX(k)
		unl := ""
		for _, t := range filTables {
			if t.out == it {
				unl = t.id
			}
		}
		for _, s := range filMid {
			if s.kind == Machine && s.out == it {
				unl = s.id
			}
		}
		s := &Station{ID: "etal_" + itoa(int(it)), Name: "Vitrine : " + Items[it].Name, Kind: Shelf, Item: it, StockMax: 12, Unlock: unl, Team: "atelier"}
		s.Body = Rect{cx - 100, shelfY, 200, shelfH}
		s.Zone = Rect{cx - 108, shelfY - 95, 216, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	// (19/12) les réserves pour la Mode : chacune rangée par l'espace qui fabrique ce qu'elle garde
	for k, it := range ModeFromFil {
		x := FilResX(k)
		team := "atelier"
		for _, c := range filMid {
			if c.kind == Machine && c.out == it {
				team = c.team
			}
		}
		s := &Station{ID: filResID(it), Name: tr.F("Réserve : {p}", "p", lowerFirst(Items[it].Name)), Kind: Shelf, Item: it,
			StockMax: 30, NoSale: true, Team: team, Unlock: filResGroup(it)}
		s.Body = Rect{x, FilMidY + 30, 170, shelfH}
		s.Zone = Rect{x - 10, FilMidY + 102, 190, 92}
		s.Spot = V{x + 85, FilMidY + 200}
		s.Pad = Rect{x + 25, FilMidY + 205, 120, 104}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_mode", "mode", FilResX(len(ModeFromFil)/2)-115)
	p.dock("quai_meubles", "meubles", FilResX(len(ModeFromFil)/2)+185) // (25/12 : la toile de lin des fauteuils, des lits et des canapés)
	// (31/12, demande : « On ne peut pas mettre un drone et un camion ? » : les serviettes de la clinique vétérinaire
	// partent comme partout, par le drone de leur vitrine et ce quai, juste dessous)
	if v := p.Station("etal_" + itoa(int(Serviette))); v != nil {
		p.dock("quai_veto", "veto", v.Body.X+v.Body.W/2-115)
	}
	// la laine sert à six machines de l'atelier (et se vend en pelotes) : une tonte en donne beaucoup, le rouet
	// en fait plusieurs pelotes
	p.Station("bergerie").Yield = 4
	p.Station("rouet_laine").Yield = 3
	p.Station("teilleuse_chanvre").Yield = 2 // (la corde, la toile et le tapis de chanvre)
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

	// --- déblocages, dans l'ordre : de 6 000 à 600 000 (avant le coefficient du lieu)
	for i, u := range filUnlocks {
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
		cost := niceRound(6000 * math.Pow(600000.0/6000, float64(i)/float64(len(filUnlocks)-1)))
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: filHint(u.id)}
		if need := u.needs; need != "" {
			un.Requires = func() bool { return g.needsMet(need) }
			un.Locked, un.Need = needsText(need), need
		}
		p.Unlocks = append(p.Unlocks, un)
	}
	// (19/12) les réserves pour la Mode : dès que la Mode est achetée (et la machine qui fait ce qu'elle garde),
	// sans se montrer avant ; plus chères que tout le reste de la filature
	// (trois achats : les tissus, les pelotes, les fils ; chacun ouvre plusieurs réserves)
	for k, gr := range filResGroups {
		var r Rect
		for _, it := range ModeFromFil {
			if filResGroup(it) == gr.id && r.W == 0 {
				r = p.Station(filResID(it)).Body
			}
		}
		p.Unlocks = append(p.Unlocks, (&Unlock{ID: gr.id, Name: gr.name, Cost: 620000 + 20000*float64(k),
			Zone: Rect{r.X, r.Y - 40, 170, 130}, Hint: "Le surplus part en camion à la Maison de la Mode (les vitrines d'abord).",
			Requires: func() bool {
				q := g.Place("mode")
				return q != nil && q.Owned
			},
			Locked: "Il faut la Maison de la Mode", Secret: true}).waitFor("mode"))
	}
	// (26/12) les draps et les serviettes (pour l'hôtel, et vendus à la mercerie) : à acheter tout de suite (sa demande),
	// plus chers que tout le reste de la filature
	for k, id := range []string{"draps", "serviettes"} {
		c := p.Station(id).Body.C()
		p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: p.Station(id).Name, Cost: 680000 + 20000*float64(k),
			Zone: Rect{c.X - 90, c.Y - 65, 180, 130}, Hint: "Des draps (de la toile de coton) et des serviettes de bain (du fil de coton, tissé en éponge) : vendus à la mercerie, et à l'hôtel."})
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
	for _, u := range p.droneUpgrades(2) { // (19/12) les drones des réserves de la Mode (pas des vitrines)
		for _, it := range ModeFromFil {
			if u.Key == k(droneKey(it)) {
				p.ups = append(p.ups, u)
			}
		}
	}
	// (20/12 : son testeur ne trouvait pas le drone de la réserve de fil : les drones des réserves de la Mode avaient
	// leur prix, mais pas de tuile pour les acheter)
	for _, st := range p.Stations {
		if st.Kind == Shelf && st.NoSale {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return "Drone acheté pour l'étal « " + Items[it].Name + " » !" }})
		}
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" }})
	// les embauches : à gauche de l'élevage (éleveurs) et de l'atelier (tisserands), hors des chemins
	for _, z := range filZones {
		z := z
		y := -420.0
		label, done := "Éleveur", "Éleveur +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Tisserand", "Tisserand +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{FilX0 - 280, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupTapis(FilX0-60, FilX0+filSpan+60, func(s *Station) bool { return s.Kind == Machine && s.Body.Y > 400 })
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// FilShowcase : une filature toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les palettes venues
// d'ailleurs sont pleines.
func (g *Game) FilShowcase(n int) {
	p := g.Place("filature")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range filZones {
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

// filOrder : un particulier (une tricoteuse, une couturière…) commande à la mercerie (nil : moins de deux
// vitrines), même ce qu'elle ne fait pas encore (pour amener à l'ouvrir) ; une fois sur cinq, de quoi tricoter
// tout l'hiver (des kits, des pelotes de cachemire et d'angora).
func (g *Game) filOrder() *Order {
	p := g.Place("filature")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("filature"), At: "filature", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.2 {
		o.Lines = []OrderLine{{It: KitTricot, N: 1 + g.rng.Intn(2)}, {It: PeloteCachemire, N: 3 + g.rng.Intn(4)}, {It: PeloteAngora, N: 3 + g.rng.Intn(4)}}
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
	o.Reward = math.Round(orderValue(o)*3/10) * 10
	return o
}

// marinOrder : le marin commande des cordes pour les bateaux du port (nil : pas de port).
func (g *Game) marinOrder() *Order {
	if q := g.Place("port"); q == nil || !q.Owned {
		return nil
	}
	o := &Order{Who: "le marin", At: "filature", Left: orderTime, Total: orderTime, Fast: 60,
		Lines: []OrderLine{{It: Corde, N: 8 + g.rng.Intn(13)}}}
	o.Reward = math.Round(orderValue(o)*3/10) * 10
	return o
}

// orderValue : ce que vaut une commande.
func orderValue(o *Order) float64 {
	v := 0.0
	for _, l := range o.Lines {
		v += Items[l.It].Price * float64(l.N)
	}
	return v
}

// feuilleTime : le temps d'un panier de feuilles, selon les mûriers adultes de ma ferme (comme la sève du
// sapotillier).
func (p *Place) feuilleTime() float64 {
	n := 0
	if s := p.Station("murier"); s != nil && s.Built {
		for _, pl := range s.Plants {
			if pl.Young <= 0 {
				n++
			}
		}
	}
	if n == 0 {
		return 1e9
	}
	return 16 / float64(n)
}

// filMaker : la machine de la filature qui fait ce produit.
func filMaker(it Item) string {
	for _, c := range filMid {
		if c.kind == Machine && c.out == it {
			return c.id
		}
	}
	for _, t := range filTables {
		if t.out == it {
			return t.id
		}
	}
	return ""
}

// filResGroups : les trois achats des réserves pour la Mode.
var filResGroups = []struct{ id, name string }{
	{"res_mode_tissus", "Réserves de tissus pour la Mode"},
	{"res_mode_pelotes", "Réserves de pelotes pour la Mode"},
	{"res_mode_fils", "Réserves de fils pour la Mode"},
}

// filResGroup : l'achat qui ouvre la réserve de ce produit.
func filResGroup(it Item) string {
	switch it {
	case ToileCoton, ToileLin, ToileChanvre, DrapLaine, Soie, SoieTeinte:
		return "res_mode_tissus"
	case FilSoie, Corde:
		return "res_mode_fils"
	}
	return "res_mode_pelotes"
}

// FilResGroupFirst : (dessin) la première réserve pour la Mode (construite : le coin des réserves s'affiche).
func FilResGroupFirst() string { return filResID(ModeFromFil[0]) }
