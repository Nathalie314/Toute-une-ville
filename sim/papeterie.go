package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LA PAPETERIE (23/12, après le sylviculteur). Une boutique « un peu de tout » : des papiers, des cahiers, une
// trousse et des livres faits sur place, des magazines et des jeux à gratter imprimés sur place, et un rayon en vrac
// (bols, jouets en bois et crayons du sylviculteur). Pas de champ : deux rangées.
//
//   la réserve : les palettes de ce qui arrive en camion (la pâte à papier, les bols, les jouets et les crayons du
//                sylviculteur, les pigments rouge, bleu et jaune de la teinturerie, les peaux de vache de la ferme
//                d'élevage et l'épicéa du sylviculteur) et la tannerie (le cuir des trousses et des livres, tanné à
//                l'écorce d'épicéa, à l'ancienne) ; ses magasiniers garnissent aussi le rayon en vrac
//   l'atelier  : une machine par produit (moulin à feuilles, reliure, maroquinerie, imprimerie), ses papetiers
//
// En bas, la boutique. Les commandes des particuliers, de la rentrée des classes (l'école), du commissariat, de la
// prison et de l'hôpital ; les voleurs ; l'incendie (le papier brûle : l'imprimerie, la tannerie).

const (
	RamettePapier = PapFirst + iota
	FeuillesRouges
	Bristol
	CahierEcriture
	FeuillesBleues
	PapierDessin
	FeuillesJaunes
	CahierDessin
	TrousseCuir
	LivreRelie
	JeuGratter
	Magazine
	papEnd
)

// papTable : une machine de l'atelier (une vitrine chacune).
type papTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
}

var papTables = []papTable{
	{"ramette", "Moulin à feuilles : papier blanc", RamettePapier, []Item{PatePapier}, 4},
	{"feuilles_rouges", "Moulin à feuilles : rouge", FeuillesRouges, []Item{PatePapier, PigRouge}, 4.5},
	{"bristol", "Presse à bristol", Bristol, []Item{PatePapier}, 5},
	{"cahier_ecriture", "Reliure : cahiers d'écriture", CahierEcriture, []Item{PatePapier, PigIndigo}, 5},
	{"feuilles_bleues", "Moulin à feuilles : bleu", FeuillesBleues, []Item{PatePapier, PigIndigo}, 5},
	{"papier_dessin", "Moulin à feuilles : papier à dessin", PapierDessin, []Item{PatePapier}, 5.5},
	{"feuilles_jaunes", "Moulin à feuilles : jaune", FeuillesJaunes, []Item{PatePapier, PigJaune}, 5.5},
	{"cahier_dessin", "Reliure : cahiers de dessin", CahierDessin, []Item{PatePapier, PigRouge}, 6},
	{"trousse", "Maroquinerie : trousses", TrousseCuir, []Item{Cuir}, 6},
	{"livre", "Reliure : livres en cuir", LivreRelie, []Item{PatePapier, Cuir}, 7},
	{"jeu_gratter", "Imprimerie : jeux à gratter", JeuGratter, []Item{PatePapier, PigJaune, PigRouge}, 6.5},
	{"magazine", "Imprimerie : magazines", Magazine, []Item{PatePapier, PigRouge, PigIndigo, PigJaune}, 7.5},
}

// PapVrac : le rayon en vrac (du sylviculteur, vendu tel quel).
var PapVrac = []Item{BolBois, JouetBois, CrayonPapier}

// papVracID : le déblocage d'un produit du rayon en vrac.
var papVracID = map[Item]string{BolBois: "vrac_bols", JouetBois: "vrac_jouets", CrayonPapier: "vrac_crayons"}

// papUnlocks : les déblocages, dans l'ordre (rien n'est offert) ; à côté, ce qu'il faut ailleurs.
var papUnlocks = []struct{ id, needs string }{
	{"ramette", "sylvi:foret_papier"}, {"feuilles_rouges", "teinturerie:res_rouge"}, {"bristol", ""},
	{"cahier_ecriture", "teinturerie:res_bleu"}, {"feuilles_bleues", ""}, {"vrac_bols", "sylvi:tour_bols"},
	{"papier_dessin", ""}, {"feuilles_jaunes", "teinturerie:res_jaune"}, {"cahier_dessin", ""},
	{"vrac_jouets", "sylvi:jouets"}, {"tannerie", "elevage:peau_vache"}, {"trousse", ""},
	{"vrac_crayons", "sylvi:crayons"}, {"livre", ""}, {"jeu_gratter", ""}, {"magazine", ""},
}

// PapSold : ce que vendent les vitrines, dans l'ordre des achats (le rayon en vrac compris).
var PapSold = func() []Item {
	var out []Item
	for _, u := range papUnlocks {
		for _, t := range papTables {
			if t.id == u.id {
				out = append(out, t.out)
			}
		}
		for it, id := range papVracID {
			if id == u.id {
				out = append(out, it)
			}
		}
	}
	return out
}()

// PapBase : le prix du premier produit (les autres : +12 % chacun). Tout équipée, la papeterie rapporte environ
// deux fois plus que le sylviculteur (TestPapeterie).
const PapBase = 9.5e9

func init() {
	if papEnd != BricoFirst {
		panic("papeterie.go : NItems à mettre à jour (items.go)")
	}
	names := map[Item]string{RamettePapier: "Ramette de papier blanc", FeuillesRouges: "Feuilles rouges", Bristol: "Bristol",
		CahierEcriture: "Cahier d'écriture", FeuillesBleues: "Feuilles bleues", PapierDessin: "Papier à dessin à grain",
		FeuillesJaunes: "Feuilles jaunes", CahierDessin: "Cahier de dessin", TrousseCuir: "Trousse en cuir", LivreRelie: "Livre relié en cuir",
		JeuGratter: "Jeu à gratter", Magazine: "Magazine", BolBois: "Bol en bois", JouetBois: "Jouet en bois", CrayonPapier: "Crayon à papier"}
	for k, it := range PapSold {
		Items[it] = ItemInfo{names[it], niceRound(PapBase * math.Pow(1.12, float64(k)))}
	}
	hotIDs["papeterie"] = []string{"tannerie", "jeu_gratter", "magazine"} // (la tannerie chauffe, l'imprimerie et son papier)
}

// Géométrie : comme la parfumerie, sans le jardin.
const (
	PapX0     = 700.0
	PapTableW = 520.0
	PapTop    = -300.0 // le haut du lieu
	PapResY   = 90.0   // le haut de la rangée de la réserve
)

var papSpan = float64(len(papTables)) * PapTableW

// PapW : la largeur du lieu.
var PapW = PapX0 + papSpan + 900

// papMid : la rangée de la réserve, de gauche à droite (une palette près de ses premières machines).
var papMid = []teintSlot{
	{"pal_pate", "Palette : pâte à papier", Pallet, PatePapier, nil, 0, "ramette", "atelier"},
	{"pal_rouge", "Palette : pigment rouge", Pallet, PigRouge, nil, 0, "feuilles_rouges", "atelier"},
	{"pal_bleu", "Palette : pigment bleu", Pallet, PigIndigo, nil, 0, "cahier_ecriture", "atelier"},
	{"pal_bols", "Palette : bols en bois", Pallet, BolBois, nil, 0, "vrac_bols", "reserve"},
	{"pal_jaune", "Palette : pigment jaune", Pallet, PigJaune, nil, 0, "feuilles_jaunes", "atelier"},
	{"pal_jouets", "Palette : jouets en bois", Pallet, JouetBois, nil, 0, "vrac_jouets", "reserve"},
	{"pal_peau", "Palette : peaux de vache", Pallet, PeauVache, nil, 0, "tannerie", "reserve"},
	{"pal_epicea", "Palette : bois d'épicéa", Pallet, Epicea, nil, 0, "tannerie", "reserve"},
	{"tannerie", "Tannerie", Machine, Cuir, []Item{PeauVache, Epicea}, 5, "tannerie", "reserve"},
	{"pal_crayons", "Palette : crayons à papier", Pallet, CrayonPapier, nil, 0, "vrac_crayons", "reserve"},
}

// PapMidX, PapTableX, PapVitX : le milieu d'une place de la réserve, d'une machine de l'atelier, d'une vitrine.
func PapMidX(k int) float64   { return PapX0 + (float64(k)+0.5)*papSpan/float64(len(papMid)) }
func PapTableX(k int) float64 { return PapX0 + (float64(k)+0.5)*PapTableW }
func PapVitX(k int) float64   { return PapX0 + (float64(k)+0.5)*papSpan/float64(len(PapSold)) }

// les deux espaces : la réserve (un magasinier pour la tannerie et pour chaque rayon en vrac), l'atelier (un
// papetier par machine)
var papZones = func() []*ShopZone {
	rc, ac := make([]float64, 1+len(PapVrac)), make([]float64, len(papTables))
	for k := range rc {
		rc[k] = math.Round(6000*math.Pow(1.5, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.4, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "reserve", Name: "Réserve", X0: PapX0, X1: PapX0 + papSpan, RestY: PapResY - 55, Costs: rc},
		{ID: "atelier", Name: "Atelier", X0: PapX0, X1: PapX0 + papSpan, RestY: 975, Costs: ac},
	}
}()

// papHint : l'explication d'un déblocage.
func papHint(id string) string {
	switch id {
	case "ramette":
		return "La pâte à papier arrive du sylviculteur, en camion : le moulin en fait des feuilles blanches."
	case "feuilles_rouges", "feuilles_bleues", "feuilles_jaunes":
		return "Des feuilles de couleur : la pâte à papier et un pigment de la teinturerie."
	case "bristol", "papier_dessin":
		return "Un papier plus épais, fait avec la pâte à papier du sylviculteur."
	case "cahier_ecriture", "cahier_dessin":
		return "Des cahiers vierges : du papier relié, sous une couverture de couleur."
	case "tannerie":
		return "Les peaux de vache arrivent de la ferme d'élevage, l'épicéa du sylviculteur : on les tanne à l'écorce d'épicéa, à l'ancienne. Le cuir sert aux trousses et aux livres."
	case "trousse":
		return "Une trousse en cuir, cousue avec le cuir de la tannerie."
	case "livre":
		return "Un livre vide, relié en cuir : des pages blanches à écrire."
	case "jeu_gratter", "magazine":
		return "L'imprimerie imprime sur place, avec les pigments de la teinturerie."
	case "vrac_bols", "vrac_jouets", "vrac_crayons":
		return "Le rayon en vrac : ce que fait le sylviculteur arrive en camion et se vend tel quel. Un magasinier le range."
	}
	return ""
}

// newPapeterie : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de la rangée du
// milieu à la place la plus proche des machines qui s'en servent (reorderMid).
func newPapeterie(g *Game) *Place {
	reorderMid(&papMidDone, papMid, func() *Place { return newPapeterie0(g) }, func(c teintSlot) string { return c.id }, PapMidX)
	return newPapeterie0(g)
}

var papMidDone bool

func newPapeterie0(g *Game) *Place {
	W := PapW
	p := &Place{ID: "papeterie", Name: "La papeterie", W: W, H: 1800, Top: PapTop,
		g: g, rng: rand.New(rand.NewSource(557)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// la réserve : les palettes et la tannerie
	for k, c := range papMid {
		cx := PapMidX(k)
		if c.kind == Pallet {
			s := &Station{ID: c.id, Name: c.name, Kind: Pallet, Item: c.out, PileMax: 40, Unlock: c.unlock, Team: c.team}
			s.Body = Rect{cx - 80, PapResY + 40, 160, 90}
			s.Zone = Rect{cx - 85, PapResY + 178, 170, 90}
			p.Stations = append(p.Stations, s)
			continue
		}
		m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.t, Yield: 3, PileMax: 24, BufMax: 10, Unlock: c.unlock, Team: c.team, Shared: true}
		m.Body = Rect{cx - 130, PapResY, 260, 160}
		m.Zone = Rect{cx - 135, PapResY + 178, 130, 90}
		m.OutZone = Rect{cx + 5, PapResY + 178, 130, 90}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une machine par produit
	for k, t := range papTables {
		cx := PapTableX(k)
		mw := 260 + 40*math.Max(0, float64(len(t.in)-2))
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: "atelier"}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
	}
	// les vitrines, réparties sur toute la boutique (le rayon en vrac : les magasiniers)
	for k, it := range PapSold {
		cx := PapVitX(k)
		unl, team := "", "atelier"
		for _, t := range papTables {
			if t.out == it {
				unl = t.id
			}
		}
		if id, ok := papVracID[it]; ok {
			unl, team = id, "reserve"
		}
		s := &Station{ID: "etal_" + itoa(int(it)), Name: "Vitrine : " + Items[it].Name, Kind: Shelf, Item: it, StockMax: 12, Unlock: unl, Team: team}
		if team == "reserve" {
			s.Name = tr.F("Rayon en vrac : {p}", "p", lowerFirst(Items[it].Name))
		}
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
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{W - 160, 925, 84, 76}
	trash.Zone = Rect{W - 180, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)

	// --- déblocages, dans l'ordre : de 5 000 à 500 000 (avant le coefficient du lieu)
	for i, u := range papUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == u.id && (s.Kind == Machine || (s.Kind == Shelf && s.Team == "reserve")) {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Shelf { // (le rayon en vrac : l'achat se fait devant sa palette, dans la réserve)
					for _, q := range p.Stations {
						if q.Kind == Pallet && q.Unlock == u.id {
							qc := q.Body.C()
							at = Rect{qc.X - 90, qc.Y - 65, 180, 130}
						}
					}
				}
				break
			}
		}
		cost := niceRound(5000 * math.Pow(500000.0/5000, float64(i)/float64(len(papUnlocks)-1)))
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: papHint(u.id)}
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
	// les embauches : à gauche de la réserve (magasiniers) et de l'atelier (papetiers), hors des chemins
	for _, z := range papZones {
		z := z
		y := 110.0
		label, done := "Magasinier", "Magasinier +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Papetier", "Papetier +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{PapX0 - 280, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// PapShowcase : une papeterie toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les palettes venues
// d'ailleurs sont pleines.
func (g *Game) PapShowcase(n int) {
	p := g.Place("papeterie")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range papZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	g.Levels[p.key("caissiere")] = 1
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// WhoRentree : la rentrée des classes de l'école (23/12 : ses commandes à la papeterie, une fourniture par élève
// selon sa classe, une ramette par adulte).
const WhoRentree = "la rentrée des classes (école)"

// WhoClasses : (25/12) l'école ouvre de nouvelles classes : ses commandes au magasin de meubles.
const WhoClasses = "les nouvelles classes de l'école"

// papOrder : un particulier commande des fournitures (nil : moins de deux vitrines), même celles que la papeterie
// ne fait pas encore (pour amener à les ouvrir) ; une fois sur cinq, un grand-parent gâte ses petits-enfants (un
// livre relié, des jouets en bois, des cahiers de dessin).
func (g *Game) papOrder() *Order {
	p := g.Place("papeterie")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("papeterie"), At: "papeterie", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.2 {
		o.Lines = []OrderLine{{It: LivreRelie, N: 1 + g.rng.Intn(2)}, {It: JouetBois, N: 2 + g.rng.Intn(3)}, {It: CahierDessin, N: 2 + g.rng.Intn(3)}}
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
