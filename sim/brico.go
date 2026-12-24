package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LE MAGASIN DE BRICOLAGE (24/12, après la papeterie). Demande : « un magasin de bricolage avec des planches, des
// linteaux, des terrasses, et des vis ou outils (marteaux, tournevis) avec le fer et le bois ». Ses réponses : le
// sylviculteur n'a qu'une parcelle de plus (les pins), le reste vient de ses bois actuels ; le fer arrive de la mine
// par **un train à lui** (« ce qui force à payer de nouveau des wagons et mettre des points primaire ») ; et **deux
// zones** : le magasin et la cour des matériaux (« ça donne une particularité à ce lieu »).
//
//   la réserve : les palettes (le fer du train, cinq bois du sylviculteur, l'huile de lin et le brou de noix de
//                l'huilerie, le pigment jaune de la teinturerie) ; derrière, la voie du train du bricolage
//   l'atelier  : la forge (clous, vis, boulons), les outils (marteau, tournevis, scie, pelle, hache : du fer et un
//                manche de frêne ou de hêtre), les finitions (lasure, peinture) ; à droite, la scierie (planches,
//                tasseaux, lames de terrasse, piquets, linteaux)
//
// En bas, à gauche, le magasin (ses vitrines, sa caisse) ; à droite, derrière une clôture, la cour des matériaux :
// les clients y entrent en voiture par le chemin d'accès, chargent leur coffre devant les racks, paient à la guérite
// et repartent. Les commandes des particuliers (une terrasse), de la caserne et de la prison ; les voleurs ;
// l'incendie (la forge).

const (
	BoisPin = BricoFirst + iota
	PlanchePin
	Tasseau
	LameTerrasse
	PiquetCloture
	Linteau
	Clous
	Vis
	Boulons
	Marteau
	Tournevis
	ScieOutil
	Pelle
	Hache
	Lasure
	PeintureMaison
	bricoEnd
)

// bricoTable : une machine de l'atelier (une vitrine, ou un rack de la cour, chacune).
type bricoTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
	cour     bool // (la scierie : son produit va dans un rack de la cour)
}

// de gauche à droite : la forge, les outils, les finitions, puis la scierie (au-dessus de la cour)
var bricoTables = []bricoTable{
	{"clous", "Forge : clous", Clous, []Item{LingotFer}, 3, false},
	{"vis", "Forge : vis", Vis, []Item{LingotFer}, 3.5, false},
	{"boulons", "Forge : boulons", Boulons, []Item{LingotFer}, 4, false},
	{"marteau", "Outils : marteaux", Marteau, []Item{LingotFer, BoisFrene}, 5, false},
	{"tournevis", "Outils : tournevis", Tournevis, []Item{LingotFer, BoisHetre}, 5, false},
	{"scie", "Outils : scies", ScieOutil, []Item{LingotFer, BoisHetre}, 5, false},
	{"pelle", "Outils : pelles", Pelle, []Item{LingotFer, BoisFrene}, 5.5, false},
	{"hache", "Outils : haches", Hache, []Item{LingotFer, BoisFrene}, 6, false},
	{"lasure", "Finitions : lasure", Lasure, []Item{HuileLin, BrouNoix}, 5, false},
	{"peinture", "Finitions : peinture", PeintureMaison, []Item{HuileLin, PigJaune}, 5.5, false},
	// (31/12, le cirque) les accessoires des artistes, après les finitions
	{"massues", "Accessoires : massues", Massues, []Item{BoisHetre, PigJaune}, 5, false},
	{"monocycle", "Accessoires : monocycles", Monocycle, []Item{LingotFer, BoisFrene}, 5.5, false},
	{"trapeze", "Accessoires : barres de trapèze", BarreTrapeze, []Item{LingotFer, BoisHetre}, 6, false},
	{"boite_magique", "Accessoires : boîtes magiques", BoiteMagique, []Item{BoisChene, BrouNoix}, 6, false},
	{"torches", "Accessoires : torches", Torches, []Item{BoisFrene, HuileLin}, 6.5, false},
	{"planches", "Scierie : planches", PlanchePin, []Item{BoisPin}, 4, true},
	{"tasseaux", "Scierie : tasseaux", Tasseau, []Item{BoisPin}, 4, true},
	{"lames", "Scierie : lames de terrasse", LameTerrasse, []Item{BoisChataignier}, 4.5, true},
	{"piquets", "Scierie : piquets", PiquetCloture, []Item{BoisChataignier}, 4.5, true},
	{"linteaux", "Scierie : linteaux", Linteau, []Item{BoisChene}, 4.5, true},
}

// bricoUnlocks : les déblocages, dans l'ordre (rien n'est offert) ; à côté, ce qu'il faut ailleurs.
var bricoUnlocks = []struct{ id, needs string }{
	{"clous", "mine:fonderie_fer"}, {"planches", "sylvi:bois_oeuvre"}, {"vis", ""}, {"tasseaux", ""},
	{"marteau", ""}, {"lames", ""}, {"tournevis", ""}, {"boulons", ""}, {"piquets", ""}, {"scie", ""},
	{"lasure", "huilerie:presse_lin,huilerie:stock_brou"}, {"pelle", ""}, {"linteaux", ""},
	{"peinture", "teinturerie:res_jaune"}, {"hache", ""},
	// (31/12, le cirque) les accessoires, plus chers que la hache (extCost, extension)
	{"massues", ""}, {"monocycle", ""}, {"trapeze", ""}, {"boite_magique", ""}, {"torches", ""},
}

// BricoSold : ce que vend le bricolage (vitrines et racks), dans l'ordre des achats.
var BricoSold = func() []Item {
	var out []Item
	for _, u := range bricoUnlocks {
		for _, t := range bricoTables {
			if t.id == u.id {
				out = append(out, t.out)
			}
		}
	}
	return out
}()

// BricoCour : les produits de la cour des matériaux (la scierie).
var BricoCour = func() []Item {
	var out []Item
	for _, t := range bricoTables {
		if t.cour {
			out = append(out, t.out)
		}
	}
	return out
}()

// BricoBase : le prix du premier produit (les autres : +12 % chacun), comme le premier de la papeterie. Tout
// équipé, le bricolage rapporte environ deux fois et demie plus qu'elle (TestBrico : la cour vend en gros).
const BricoBase = 9.5e9

func init() {
	if bricoEnd != MeubFirst {
		panic("brico.go : NItems à mettre à jour (items.go)")
	}
	Items[BoisPin] = ItemInfo{"Bois de pin", 200}
	names := map[Item]string{PlanchePin: "Planche de pin", Tasseau: "Tasseau", LameTerrasse: "Lame de terrasse",
		PiquetCloture: "Piquet de clôture", Linteau: "Linteau en chêne", Clous: "Clous", Vis: "Vis", Boulons: "Boulons",
		Marteau: "Marteau", Tournevis: "Tournevis", ScieOutil: "Scie", Pelle: "Pelle", Hache: "Hache", Lasure: "Lasure",
		PeintureMaison: "Peinture pour la maison", Massues: "Massues", Monocycle: "Monocycle", BarreTrapeze: "Barre de trapèze",
		BoiteMagique: "Boîte magique", Torches: "Torches"}
	for k, it := range BricoSold {
		Items[it] = ItemInfo{names[it], niceRound(BricoBase * math.Pow(1.12, float64(k)))}
	}
	hotIDs["bricolage"] = []string{"clous", "vis", "boulons"} // (la forge)
}

// Géométrie : comme la papeterie ; la voie du train derrière la réserve ; la cour à droite, sous la scierie.
const (
	BricoX0     = 700.0
	BricoTableW = 520.0
	BricoTop    = -900.0 // le haut du lieu (la voie du train)
	BricoResY   = 90.0   // le haut de la rangée de la réserve
	BricoTrainY = -640.0 // la voie du train du bricolage
	// la cour des matériaux : les racks (sous la scierie), deux voies (on entre par le bas, on charge en haut)
	BricoRackY  = 1080.0
	BricoRackH  = 120.0
	BricoLaneUp = 1300.0 // la voie du chargement (vers la droite), devant les racks et la guérite
	BricoLaneDn = 1420.0 // la voie d'arrivée (vers la gauche)
)

var bricoSpan = float64(len(bricoTables)) * BricoTableW

// BricoW : la largeur du lieu.
var BricoW = BricoX0 + bricoSpan + 900

// BricoTableX : le milieu d'une machine de l'atelier (et de sa vitrine ou de son rack, dessous).
func BricoTableX(k int) float64 { return BricoX0 + (float64(k)+0.5)*BricoTableW }

// BricoCourX0, BricoCourX1 : la cour des matériaux (la clôture à gauche ; à droite, le chemin d'accès).
func BricoCourX0() float64 { return BricoX0 + float64(len(bricoTables)-len(BricoCour))*BricoTableW }
func BricoCourX1() float64 { return BricoW }

// BricoGuerite : la guérite (on paie en sortant de la cour) ; BricoGueriteX : où la voiture s'arrête.
func BricoGueriteX() float64 { return BricoTableX(len(bricoTables)-1) + 420 }
func BricoGuerite() Rect     { return Rect{BricoGueriteX() - 70, BricoLaneUp - 210, 140, 120} }

// BricoGueriteZone : la case où tu te tiens pour encaisser à la guérite.
func BricoGueriteZone() Rect { return Rect{BricoGueriteX() + 80, BricoLaneUp - 220, 140, 110} }

// BricoUTurnX : le demi-tour, au bout de la cour (on remonte de la voie d'arrivée à celle du chargement).
func BricoUTurnX() float64 { return BricoCourX0() + 130 }

// bricoMid : la rangée de la réserve, de gauche à droite (une palette près de ses premières machines).
var bricoMid = []teintSlot{
	{"pal_fer", "Palette : lingots de fer", Pallet, LingotFer, nil, 0, "clous", ""},
	{"pal_frene", "Palette : bois de frêne", Pallet, BoisFrene, nil, 0, "marteau", ""},
	{"pal_hetre", "Palette : bois de hêtre", Pallet, BoisHetre, nil, 0, "tournevis", ""},
	{"pal_huile", "Palette : huile de lin", Pallet, HuileLin, nil, 0, "lasure", ""},
	{"pal_brou", "Palette : brou de noix", Pallet, BrouNoix, nil, 0, "lasure", ""},
	{"pal_jaune", "Palette : pigment jaune", Pallet, PigJaune, nil, 0, "peinture", ""},
	{"pal_pin", "Palette : bois de pin", Pallet, BoisPin, nil, 0, "planches", ""},
	{"pal_chataignier", "Palette : bois de châtaignier", Pallet, BoisChataignier, nil, 0, "lames", ""},
	{"pal_chene", "Palette : bois de chêne", Pallet, BoisChene, nil, 0, "linteaux", ""},
}

// BricoMidX : le milieu d'une palette de la réserve.
func BricoMidX(k int) float64 { return BricoX0 + (float64(k)+0.5)*bricoSpan/float64(len(bricoMid)) }

// BricoFerX : la palette du fer (le train y décharge, par sa trappe).
func BricoFerX() float64 { return BricoMidX(0) }

// les deux espaces : l'atelier (un employé par machine de la forge, des outils et des finitions ; il garnit sa
// vitrine), la scierie (un scieur par machine ; il garnit son rack de la cour)
var bricoZones = func() []*ShopZone {
	n := len(bricoTables) - len(BricoCour)
	ac, sc := make([]float64, n), make([]float64, len(BricoCour))
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.4, float64(k))/100) * 100
	}
	for k := range sc {
		sc[k] = math.Round(8000*math.Pow(1.5, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "atelier", Name: "Atelier", X0: BricoX0, X1: BricoCourX0(), RestY: 975, Costs: ac},
		{ID: "scierie", Name: "Scierie", X0: BricoCourX0(), X1: BricoX0 + bricoSpan, RestY: 975, Costs: sc},
	}
}()

// bricoHint : l'explication d'un déblocage.
func bricoHint(id string) string {
	switch id {
	case "clous", "vis", "boulons":
		return "La forge : le fer arrive de la mine par le train du bricolage (ses wagons s'achètent à la mine)."
	case "marteau", "tournevis", "scie", "pelle", "hache":
		return "Un outil : une tête en fer, un manche en bois du sylviculteur (frêne ou hêtre)."
	case "lasure":
		return "La lasure protège le bois : de l'huile de lin et du brou de noix, de l'huilerie."
	case "peinture":
		return "De la peinture pour la maison : de l'huile de lin (huilerie) et du pigment jaune (teinturerie)."
	case "planches", "tasseaux", "lames", "piquets", "linteaux":
		return "La scierie : le bois arrive du sylviculteur, en camion. Ce qu'elle scie va dans un rack de la cour des matériaux : les clients y viennent en voiture."
	}
	return ""
}

// Brico : l'état propre au bricolage (le train, les voitures de la cour).
type Brico struct {
	Train  BijTrain
	Cars   []*CourCar
	spawnT float64
}

// CourCar : une voiture dans la cour des matériaux.
type CourCar struct {
	Pos    V
	Look   int
	Wants  []Want
	State  int // 0 arrive (voie du bas, vers la gauche) ; 1 demi-tour ; 2 avance (voie du haut) ; 3 charge ; 4 à la guérite ; 5 repart
	stop   int // le rack visé (indice dans BricoCour ; len : la guérite)
	Wait   float64
	Mood   int
	LoadT  float64 // (dessin) le conducteur charge : il est dehors
	Moving bool
	Paid   bool
}

// Load : ce que la voiture a déjà chargé (dessin : le coffre).
func (c *CourCar) Load() []Item {
	var its []Item
	for _, w := range c.Wants {
		for k := 0; k < w.Got; k++ {
			its = append(its, w.It)
		}
	}
	return its
}

// newBrico : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de la rangée du
// milieu à la place la plus proche des machines qui s'en servent (reorderMid).
func newBrico(g *Game) *Place {
	reorderMid(&bricoMidDone, bricoMid, func() *Place { return newBrico0(g) }, func(c teintSlot) string { return c.id }, BricoMidX)
	return newBrico0(g)
}

var bricoMidDone bool

func newBrico0(g *Game) *Place {
	W := BricoW
	p := &Place{ID: "bricolage", Name: "Le magasin de bricolage", W: W, H: 1800, Top: BricoTop,
		g: g, rng: rand.New(rand.NewSource(569)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.Brico = &Brico{spawnT: 5}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{BricoCourX0() - 300, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{BricoCourX0() - 300, 1440}

	// la réserve : les palettes (celle du fer, plus grande : le train y décharge tout un wagon)
	for k, c := range bricoMid {
		cx := BricoMidX(k)
		s := &Station{ID: c.id, Name: c.name, Kind: Pallet, Item: c.out, PileMax: 40, Unlock: c.unlock}
		if c.out == LingotFer {
			s.PileMax = 200
		}
		s.Body = Rect{cx - 80, BricoResY + 40, 160, 90}
		s.Zone = Rect{cx - 85, BricoResY + 178, 170, 90}
		p.Stations = append(p.Stations, s)
	}
	// l'atelier : une machine par produit ; dessous, sa vitrine (le magasin) ou son rack (la cour)
	for k, t := range bricoTables {
		cx := BricoTableX(k)
		mw := 260.0
		team := "atelier"
		if t.cour {
			team = "scierie"
		}
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 12, BufMax: 10, Unlock: t.id, Team: team}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
		if t.cour { // un rack de la cour : de grandes étagères, sans clients à pied
			s := &Station{ID: "rack_" + t.id, Name: tr.F("Rack : {p}", "p", lowerFirst(Items[t.out].Name)), Kind: Shelf, Item: t.out,
				StockMax: 24, NoSale: true, Unlock: t.id, Team: team}
			s.Body = Rect{cx - 150, BricoRackY, 300, BricoRackH}
			s.Zone = Rect{cx - 150, BricoRackY - 100, 300, 96}
			s.Spot = V{cx, BricoRackY - 40}
			p.Stations = append(p.Stations, s)
			continue
		}
		s := &Station{ID: "etal_" + itoa(int(t.out)), Name: "Vitrine : " + Items[t.out].Name, Kind: Shelf, Item: t.out, StockMax: 12, Unlock: t.id, Team: team}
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
	trash.Body = Rect{BricoCourX0() - 200, 925, 84, 76}
	trash.Zone = Rect{BricoCourX0() - 220, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)

	// --- déblocages, dans l'ordre : de 5 000 à 500 000 (avant le coefficient du lieu)
	for i, u := range bricoUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == u.id && s.Kind == Machine {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				break
			}
		}
		cost := extCostStep(5000, 500000, i, len(bricoUnlocks), len(CirqAccs), 1.02)
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: bricoHint(u.id)}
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
		{Key: k("guerite"), Name: "Gardien de la guérite", Max: 1, Costs: []float64{4000}, Desc: func(int) string {
			return "Il encaisse les voitures de la cour des matériaux à ta place."
		}},
	}
	shelvesTo100(p.ups[1])
	p.ups = append(p.ups, p.teamUpgrades("Employé", "Il ne travaille que dans son espace.")...)
	gz := BricoGueriteZone()
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" }},
		&Spot{ID: "guerite", Label: "Gardien de la guérite", Zone: Rect{gz.X + 150, gz.Y - 10, 160, 130}, Done: func(int) string { return "Gardien embauché !" }})
	// les embauches : à gauche de l'atelier (employés), à gauche de la scierie (scieurs), hors des chemins
	for _, z := range bricoZones {
		z := z
		x, label, done := BricoX0-280, "Employé", "Employé +1 !"
		if z.ID == "scierie" {
			x, label, done = BricoCourX0()-250, "Scieur", "Scieur +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{x, 640, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// ---------------------------------------------------------------- la cour des matériaux

// courRacks : les racks construits de la cour, dans l'ordre de la voie (de gauche à droite).
func (p *Place) courRack(it Item) *Station {
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.NoSale && s.Item == it && s.Built {
			return s
		}
	}
	return nil
}

// CourOpen : la cour reçoit des voitures (au moins un rack).
func (p *Place) CourOpen() bool {
	for _, it := range BricoCour {
		if p.courRack(it) != nil {
			return true
		}
	}
	return false
}

// GueriteManned : quelqu'un encaisse à la guérite (son gardien, ou toi dans sa case).
func (p *Place) GueriteManned() bool {
	if p.g.Levels[p.key("guerite")] > 0 {
		return true
	}
	return p.g.Cur == p && p.g.Player != nil && BricoGueriteZone().Has(p.g.Player.Pos)
}

// courStopX : où s'arrête une voiture pour son arrêt n° k (un rack, ou la guérite).
func courStopX(k int) float64 {
	if k >= len(BricoCour) {
		return BricoGueriteX()
	}
	return BricoTableX(len(bricoTables) - len(BricoCour) + k)
}

// courMax : les voitures dans la cour en même temps (selon la réputation).
func (p *Place) courMax() int { return 2 + int(math.Round(p.Rep)) }

func (p *Place) spawnCourCar() {
	var its []Item
	for _, it := range BricoCour {
		if p.courRack(it) != nil {
			its = append(its, it)
		}
	}
	if len(its) == 0 {
		return
	}
	c := &CourCar{Pos: V{BricoW + 300, BricoLaneDn}, Look: p.rng.Intn(1 << 20), Moving: true}
	n := 1 + p.rng.Intn(min(3, len(its)))
	used := map[Item]bool{}
	for len(c.Wants) < n {
		it := its[p.rng.Intn(len(its))]
		if used[it] {
			continue
		}
		used[it] = true
		c.Wants = append(c.Wants, Want{It: it, N: 3 + p.rng.Intn(6)})
	}
	c.stop = c.nextStop(-1)
	p.Brico.Cars = append(p.Brico.Cars, c)
}

// nextStop : le prochain rack (après k) où la voiture a quelque chose à charger ; sinon la guérite.
func (c *CourCar) nextStop(k int) int {
	for j := k + 1; j < len(BricoCour); j++ {
		for _, w := range c.Wants {
			if w.It == BricoCour[j] && w.Got < w.N {
				return j
			}
		}
	}
	return len(BricoCour)
}

// courAhead : la place libre devant la voiture (la voiture la plus proche devant elle, sur la même voie).
func (p *Place) courAhead(c *CourCar) float64 {
	best := math.Inf(1)
	for _, o := range p.Brico.Cars {
		if o == c || o.State == 5 && o.Pos.X > BricoW {
			continue
		}
		if math.Abs(o.Pos.Y-c.Pos.Y) > 20 {
			continue
		}
		var d float64
		if c.Pos.Y > BricoLaneUp+20 { // (voie du bas : vers la gauche)
			d = c.Pos.X - o.Pos.X
		} else {
			d = o.Pos.X - c.Pos.X
		}
		if d > 0 && d < best {
			best = d
		}
	}
	return best
}

const courCarV = 260.0 // vitesse d'une voiture dans la cour
const courGap = 300.0  // d'une voiture à la suivante

func (p *Place) stepCour(dt float64) {
	b := p.Brico
	pat := 1 + p.ptsF("pts_patience") // patience (collège)
	if p.CourOpen() && !p.Burning() {
		b.spawnT -= dt
		if b.spawnT <= 0 {
			b.spawnT = 40 / (1 + 0.5*float64(len(p.courRacks())))
			if len(b.Cars) < p.courMax() {
				p.spawnCourCar()
			}
		}
	}
	alive := b.Cars[:0]
	for _, c := range b.Cars {
		c.Moving = false
		c.LoadT = math.Max(0, c.LoadT-dt)
		room := p.courAhead(c)
		move := func(to V) bool { // (vrai : arrivé)
			if room < courGap && c.State != 1 {
				return false
			}
			d := to.Sub(c.Pos)
			l := d.Len()
			step := courCarV * dt
			if room < math.Inf(1) {
				step = math.Min(step, math.Max(0, room-courGap+1))
			}
			c.Moving = step > 0
			if l <= step {
				c.Pos = to
				return true
			}
			c.Pos = c.Pos.Add(d.Mul(step / l))
			return false
		}
		switch c.State {
		case 0: // arrive par la voie du bas
			if move(V{BricoUTurnX(), BricoLaneDn}) {
				c.State = 1
			}
		case 1: // demi-tour (on attend que la voie du haut soit libre)
			clear := true
			for _, o := range b.Cars {
				if o != c && math.Abs(o.Pos.Y-BricoLaneUp) < 20 && o.Pos.X < BricoUTurnX()+courGap {
					clear = false
				}
			}
			if clear {
				c.Moving = true
				d := V{BricoUTurnX(), BricoLaneUp}.Sub(c.Pos)
				step := courCarV * dt
				if d.Len() <= step {
					c.Pos = V{BricoUTurnX(), BricoLaneUp}
					c.State = 2
				} else {
					c.Pos = c.Pos.Add(d.Mul(step / d.Len()))
				}
			}
		case 2: // avance jusqu'à son arrêt
			if move(V{courStopX(c.stop), BricoLaneUp}) {
				c.Wait = 0
				if c.stop >= len(BricoCour) {
					c.State = 4
				} else {
					c.State = 3
				}
			}
		case 3: // charge au rack (un objet par seconde ; le conducteur est dehors)
			it := BricoCour[c.stop]
			rack := p.courRack(it)
			c.Wait += dt
			var w *Want
			for i := range c.Wants {
				if c.Wants[i].It == it && c.Wants[i].Got < c.Wants[i].N {
					w = &c.Wants[i]
				}
			}
			if w == nil {
				c.stop = c.nextStop(c.stop)
				c.State = 2
				break
			}
			if rack != nil && rack.Stock > 0 {
				c.LoadT = 0.4
				if c.Wait >= 1 {
					c.Wait = 0
					rack.Stock--
					w.Got++
				}
				break
			}
			if c.Wait > 20*pat && c.Mood == 0 {
				c.Mood = 1
			}
			if c.Wait > 35*pat { // (rien à charger : il passe au suivant)
				c.Mood = 2
				p.g.Stats.Missed++
				w.N = w.Got
				c.stop = c.nextStop(c.stop)
				c.State = 2
			}
		case 4: // à la guérite : il paie ce qu'il a chargé
			c.Wait += dt
			if c.Wait > 25*pat && c.Mood == 0 {
				c.Mood = 1
			}
			total := 0.0
			for _, w := range c.Wants {
				total += Items[w.It].Price * float64(w.Got)
			}
			if total <= 0 { // (rien chargé : il repart, fâché)
				c.Mood = 2
				p.g.Stats.Angry++
				p.reputation(-0.12)
				p.g.emit(Event{Kind: EvAngry, Pos: c.Pos})
				c.State = 5
				break
			}
			if p.GueriteManned() && c.Wait >= 2 {
				total *= p.g.priceMult(p) * p.SellMult
				p.g.earn(total, BricoGuerite().C(), p.ID)
				p.g.Stats.Served++
				p.Served++
				switch c.Mood {
				case 0:
					p.reputation(p.RepGain)
					p.g.Stats.Happy++
				case 1:
					p.reputation(0.002)
				default:
					p.reputation(-0.02)
				}
				c.Paid = true
				c.State = 5
				break
			}
			if c.Wait > 90*pat { // personne pour encaisser : il rend tout et s'en va
				c.Mood = 2
				p.g.Stats.Missed++
				p.g.Stats.Angry++
				p.reputation(-0.15)
				p.g.emit(Event{Kind: EvAngry, Pos: c.Pos})
				c.State = 5
			}
		case 5: // repart par le chemin d'accès
			c.Moving = true
			c.Pos.X += courCarV * 1.3 * dt
			if c.Pos.X > BricoW+400 {
				continue
			}
		}
		alive = append(alive, c)
	}
	b.Cars = alive
}

// courRacks : les racks construits.
func (p *Place) courRacks() []*Station {
	var out []*Station
	for _, it := range BricoCour {
		if r := p.courRack(it); r != nil {
			out = append(out, r)
		}
	}
	return out
}

// stepBrico : après la boutique (step), le train et la cour.
func (p *Place) stepBrico(dt float64, active bool) {
	p.stepBricoTrain(dt)
	p.stepCour(dt)
}

// BricoShowcase : un bricolage tout équipé (captures, tests) ; n = 2 : tout juste acheté. Les palettes venues
// d'ailleurs sont pleines.
func (g *Game) BricoShowcase(n int) {
	p := g.Place("bricolage")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range bricoZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	g.Levels[p.key("caissiere")] = 1
	g.Levels[p.key("guerite")] = 1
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

// WhoTerrasse : un particulier qui fait sa terrasse (24/12 : ses lames, ses vis, sa lasure).
const WhoTerrasse = "un particulier qui fait sa terrasse"

// bricoOrder : un particulier commande des fournitures (nil : moins de deux vitrines ou racks), même celles que le
// bricolage ne fait pas encore ; une fois sur quatre, il fait sa terrasse.
func (g *Game) bricoOrder() *Order {
	p := g.Place("bricolage")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("bricolage"), At: "bricolage", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.25 {
		o.Who = WhoTerrasse
		o.Lines = []OrderLine{{It: LameTerrasse, N: 8 + g.rng.Intn(8)}, {It: Vis, N: 4 + g.rng.Intn(4)}, {It: Lasure, N: 2 + g.rng.Intn(3)}}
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
