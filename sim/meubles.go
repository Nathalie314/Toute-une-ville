package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LE MAGASIN DE MEUBLES (25/12, après le bricolage). Demande : « un magasin de meubles, avec du bois et du métal
// pour les poignées et accessoires », « jusqu'à des bois rares comme l'ébène ». Ses réponses : les bois rares
// (teck, acajou, ébène) poussent au sylviculteur ; la particularité du lieu, « c'est super » : une **salle
// d'exposition en pièces meublées** (salle à manger, chambre, salon, bureau, galerie des bois rares) et des
// **camions de livraison** : le client choisit, paie à la caisse et repart les mains vides ; un camion lui livre
// ses meubles, et l'argent arrive quand il revient. Plus il y a de camions, plus il y a de clients servis.
//
//   la réserve : les palettes (les bois du sylviculteur, le fer, le cuivre et l'or du train du bricolage, qui
//                continue jusqu'ici ; la toile de lin de la filature ; l'huile de lin de l'huilerie)
//   l'atelier  : une machine par meuble (l'ébénisterie ; à droite, l'atelier des bois rares)
//
// En bas, la salle d'exposition (un meuble de chaque, dans sa pièce : ce sont les vitrines) ; à droite, le quai
// de livraison et ses camions. Les commandes des particuliers (un couple qui s'installe), de l'hôpital (des
// lits), de l'école (chaises et bureaux), du commissariat, de la prison ; les voleurs ; l'incendie (le vernis).

const (
	Teck = MeubFirst + iota
	Acajou
	Ebene
	Chaise
	TableManger
	Etagere
	TableChevet
	Buffet
	Fauteuil
	Lit
	Commode
	Canape
	Armoire
	Bureau
	Coffre
	Horloge
	TableTeck
	CommodeAcajou
	CabinetEbene
	meubEnd
)

// meubTable : une machine de l'atelier (un meuble), et la pièce où il est exposé.
type meubTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
	room     int
}

// MeubRooms : les pièces de la salle d'exposition, de gauche à droite.
var MeubRooms = []string{"Salle à manger", "Chambre à coucher", "Salon", "Coin bureau", "Galerie des bois rares"}

// de gauche à droite, pièce par pièce (c'est l'ordre de l'atelier et des meubles exposés)
var meubTables = []meubTable{
	{"chaise", "Atelier : chaises", Chaise, []Item{BoisHetre}, 4, 0},
	{"table", "Atelier : tables", TableManger, []Item{BoisChene}, 5, 0},
	{"buffet", "Atelier : buffets", Buffet, []Item{BoisChene, LingotFer, HuileLin}, 6, 0},
	{"chevet", "Atelier : tables de chevet", TableChevet, []Item{BoisFrene, LingotFer}, 5, 1},
	{"lit", "Atelier : lits", Lit, []Item{BoisHetre, ToileLin}, 6, 1},
	{"commode", "Atelier : commodes", Commode, []Item{BoisChene, LingotFer}, 6, 1},
	{"armoire", "Atelier : armoires", Armoire, []Item{BoisFrene, LingotFer}, 7, 1},
	{"etagere", "Atelier : étagères", Etagere, []Item{BoisPin}, 4.5, 2},
	{"fauteuil", "Atelier : fauteuils", Fauteuil, []Item{BoisHetre, ToileLin}, 5.5, 2},
	{"canape", "Atelier : canapés", Canape, []Item{BoisPin, ToileLin}, 6.5, 2},
	{"bureau", "Atelier : bureaux", Bureau, []Item{BoisChataignier, LingotCuivre}, 6, 3},
	{"coffre", "Atelier : coffres", Coffre, []Item{BoisChataignier, LingotCuivre}, 6, 3},
	{"horloge", "Atelier : horloges", Horloge, []Item{BoisChene, LingotCuivre}, 8, 3},
	{"table_teck", "Bois rares : tables en teck", TableTeck, []Item{Teck, HuileLin}, 7, 4},
	{"commode_acajou", "Bois rares : commodes en acajou", CommodeAcajou, []Item{Acajou, LingotOr}, 8, 4},
	{"cabinet_ebene", "Bois rares : cabinets en ébène", CabinetEbene, []Item{Ebene, LingotOr}, 9, 4},
}

// meubUnlocks : les déblocages, dans l'ordre (rien n'est offert) ; à côté, ce qu'il faut ailleurs.
var meubUnlocks = []struct{ id, needs string }{
	{"chaise", "sylvi:bois_oeuvre"}, {"table", ""}, {"etagere", ""}, {"chevet", "mine:fonderie_fer"},
	{"buffet", "huilerie:presse_lin"}, {"fauteuil", "filature:res_mode_tissus"}, {"lit", ""}, {"commode", ""},
	{"canape", ""}, {"armoire", ""}, {"bureau", "mine:fonderie_cuivre"}, {"coffre", ""}, {"horloge", ""},
	{"table_teck", "sylvi:teck"}, {"commode_acajou", "sylvi:acajou,mine:fonderie_or"}, {"cabinet_ebene", "sylvi:ebene"},
}

// MeubSold : les meubles, dans l'ordre des achats (celui des prix).
var MeubSold = func() []Item {
	var out []Item
	for _, u := range meubUnlocks {
		for _, t := range meubTables {
			if t.id == u.id {
				out = append(out, t.out)
			}
		}
	}
	return out
}()

// MeubMetals : ce que le train du bricolage apporte au magasin de meubles.
var MeubMetals = []Item{LingotFer, LingotCuivre, LingotOr}

// MeubBase : le prix du premier meuble (les autres : +12 % chacun) : un peu plus que le plus cher du bricolage (la
// hache). Tout équipé, le magasin rapporte environ deux fois plus que le bricolage (TestMeubles).
const MeubBase = 5e10

func init() {
	if meubEnd != HotFirst {
		panic("meubles.go : HotFirst à mettre à jour (items.go)")
	}
	Items[Teck] = ItemInfo{"Bois de teck", 300}
	Items[Acajou] = ItemInfo{"Bois d'acajou", 320}
	Items[Ebene] = ItemInfo{"Bois d'ébène", 340}
	names := map[Item]string{Chaise: "Chaise", TableManger: "Table de salle à manger", Etagere: "Étagère à livres",
		TableChevet: "Table de chevet", Buffet: "Buffet", Fauteuil: "Fauteuil", Lit: "Lit", Commode: "Commode",
		Canape: "Canapé", Armoire: "Armoire", Bureau: "Bureau", Coffre: "Coffre", Horloge: "Horloge comtoise",
		TableTeck: "Table en teck", CommodeAcajou: "Commode en acajou", CabinetEbene: "Cabinet en ébène"}
	for k, it := range MeubSold {
		Items[it] = ItemInfo{names[it], niceRound(MeubBase * math.Pow(1.12, float64(k)))}
	}
	hotIDs["meubles"] = []string{"buffet", "table_teck"} // (le vernis à l'huile de lin)
}

// Géométrie : comme le bricolage (la voie du train derrière la réserve) ; le quai de livraison à droite.
const (
	MeubX0     = 700.0
	MeubTableW = 520.0
	MeubTop    = -900.0
	MeubResY   = 90.0
	MeubTrainY = -640.0
	// le quai de livraison : six places de camion, face à la route
	MeubTruckY = 1230.0 // le haut d'un camion garé
	MeubTruckH = 230.0
	MeubSlotW  = 230.0
	MeubTrucks = 6
)

var meubSpan = float64(len(meubTables)) * MeubTableW

// MeubQX0 : le bord gauche du quai de livraison.
var MeubQX0 = MeubX0 + meubSpan + 200

// MeubW : la largeur du lieu.
var MeubW = MeubQX0 + MeubTrucks*MeubSlotW + 600

// MeubTableX : le milieu d'une machine (et du meuble exposé dessous).
func MeubTableX(k int) float64 { return MeubX0 + (float64(k)+0.5)*MeubTableW }

// MeubSlotX : le milieu de la place n° k du quai de livraison.
func MeubSlotX(k int) float64 { return MeubQX0 + 250 + (float64(k)+0.5)*MeubSlotW }

// MeubRoomX : les bords d'une pièce de la salle d'exposition.
func MeubRoomX(r int) (x0, x1 float64) {
	first, last := -1, -1
	for k, t := range meubTables {
		if t.room == r {
			if first < 0 {
				first = k
			}
			last = k
		}
	}
	return MeubX0 + float64(first)*MeubTableW + 20, MeubX0 + float64(last+1)*MeubTableW - 20
}

// meubMid : les palettes de la réserve, de gauche à droite (et ce qui les ouvre).
type meubSlot struct {
	it     Item
	unlock string
}

var meubMid = []meubSlot{
	{BoisHetre, "chaise"}, {BoisChene, "table"}, {HuileLin, "buffet"}, {LingotFer, "chevet"}, {BoisFrene, "chevet"},
	{ToileLin, "fauteuil"}, {BoisPin, "etagere"}, {BoisChataignier, "bureau"}, {LingotCuivre, "bureau"},
	{Teck, "table_teck"}, {Acajou, "commode_acajou"}, {LingotOr, "commode_acajou"}, {Ebene, "cabinet_ebene"},
}

// MeubMidX : le milieu d'une palette de la réserve.
func MeubMidX(k int) float64 { return MeubX0 + (float64(k)+0.5)*meubSpan/float64(len(meubMid)) }

// MeubPalX : le milieu de la palette de ce produit (0 : aucune).
func MeubPalX(it Item) float64 {
	for k, c := range meubMid {
		if c.it == it {
			return MeubMidX(k)
		}
	}
	return 0
}

// les deux espaces : l'ébénisterie et l'atelier des bois rares (un ébéniste par machine ; il pose le meuble fini
// dans sa pièce de la salle d'exposition)
var meubZones = func() []*ShopZone {
	n := 0
	for _, t := range meubTables {
		if t.room < 4 {
			n++
		}
	}
	ac, rc := make([]float64, n), make([]float64, len(meubTables)-n)
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.4, float64(k))/100) * 100
	}
	for k := range rc {
		rc[k] = math.Round(60000*math.Pow(1.5, float64(k))/100) * 100
	}
	x1 := MeubX0 + float64(n)*MeubTableW
	return []*ShopZone{
		{ID: "ebenisterie", Name: "Ébénisterie", X0: MeubX0, X1: x1, RestY: 975, Costs: ac},
		{ID: "rares", Name: "Bois rares", X0: x1, X1: MeubX0 + meubSpan, RestY: 975, Costs: rc},
	}
}()

// meubHint : l'explication d'un déblocage.
func meubHint(id string) string {
	switch id {
	case "chevet", "commode", "armoire", "buffet":
		return "Un meuble en bois avec ses poignées en fer : le fer arrive de la mine par le train du bricolage, qui continue jusqu'ici."
	case "bureau", "coffre", "horloge":
		return "Un meuble de bureau en bois, avec ses ferrures en cuivre (le train du bricolage)."
	case "fauteuil", "lit", "canape":
		return "Un meuble en bois garni de toile de lin, qui arrive de la filature en camion."
	case "table_teck", "commode_acajou", "cabinet_ebene":
		return "Un meuble en bois rare du sylviculteur ; l'acajou et l'ébène ont des poignées en or (le train du bricolage)."
	}
	return "Un meuble en bois du sylviculteur, qui arrive en camion."
}

// Meub : l'état propre au magasin de meubles (les livraisons à faire, les camions).
type Meub struct {
	Orders []*MeubOrder // les achats payés, pas encore livrés
	Trucks []*MeubTruck
}

// MeubOrder : les meubles d'un client, à lui livrer ; Value : ce qu'il a payé (gagné à la livraison).
type MeubOrder struct {
	Items []Item
	Value float64
}

// MeubTruck : un camion de livraison.
type MeubTruck struct {
	Pos    V
	Slot   int
	State  int // 0 garé ; 1 chargement ; 2 vers la route ; 3 s'en va ; 4 en livraison ; 5 revient ; 6 se gare
	T      float64
	Load   []*MeubOrder
	Moving bool
}

// LoadItems : ce que porte le camion (dessin).
func (t *MeubTruck) LoadItems() []Item {
	var its []Item
	for _, o := range t.Load {
		its = append(its, o.Items...)
	}
	return its
}

// newMeubles : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») les palettes de la réserve
// rangées dans l'ordre des machines qui s'en servent (reorderMid) ; le train décharge toujours devant la sienne.
func newMeubles(g *Game) *Place {
	reorderMid(&meubMidDone, meubMid, func() *Place { return newMeubles0(g) }, func(c meubSlot) string { return "pal_" + itoa(int(c.it)) }, MeubMidX)
	return newMeubles0(g)
}

var meubMidDone bool

func newMeubles0(g *Game) *Place {
	W := MeubW
	p := &Place{ID: "meubles", Name: "Le magasin de meubles", W: W, H: 1800, Top: MeubTop,
		g: g, rng: rand.New(rand.NewSource(587)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 2, MaxCust: 24, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.Meub = &Meub{}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{MeubQX0 - 200, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{MeubQX0 - 150, 1440}

	// la réserve : les palettes (celles des métaux, plus grandes : le train y décharge tout un wagon)
	for k, c := range meubMid {
		cx := MeubMidX(k)
		s := &Station{ID: "pal_" + itoa(int(c.it)), Name: tr.F("Palette : {p}", "p", lowerFirst(Items[c.it].Name)), Kind: Pallet, Item: c.it, PileMax: 40, Unlock: c.unlock}
		for _, m := range MeubMetals {
			if m == c.it {
				s.PileMax = 120
			}
		}
		s.Body = Rect{cx - 80, MeubResY + 40, 160, 90}
		s.Zone = Rect{cx - 85, MeubResY + 178, 170, 90}
		p.Stations = append(p.Stations, s)
	}
	// l'atelier : une machine par meuble ; dessous, le meuble exposé dans sa pièce
	for k, t := range meubTables {
		cx := MeubTableX(k)
		mw := 260.0
		team := "ebenisterie"
		if t.room == 4 {
			team = "rares"
		}
		m := &Station{ID: t.id, Name: t.name, Kind: Machine, Item: t.out, Inputs: t.in, Time: t.t, PileMax: 8, BufMax: 10, Unlock: t.id, Team: team}
		m.Body = Rect{cx - mw/2 - 40, bldY, mw, bldH}
		m.Zone = Rect{cx - mw/2 - 50, bldY + bldH + 18, mw/2 + 5, 90}
		m.OutZone = Rect{cx - 35, bldY + bldH + 18, 130, 90}
		p.Stations = append(p.Stations, m)
		s := &Station{ID: "expo_" + t.id, Name: tr.F("Exposé : {p}", "p", lowerFirst(Items[t.out].Name)), Kind: Shelf, Item: t.out, StockMax: 6, Unlock: t.id, Team: team}
		s.Body = Rect{cx - 120, shelfY - 20, 240, shelfH + 20}
		s.Zone = Rect{cx - 118, shelfY - 115, 236, 92}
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
	trash.Body = Rect{MeubQX0 - 30, 925, 84, 76}
	trash.Zone = Rect{MeubQX0 - 50, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)

	// --- déblocages, dans l'ordre : de 5 000 à 500 000 (avant le coefficient du lieu)
	for i, u := range meubUnlocks {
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
		cost := niceRound(5000 * math.Pow(500000.0/5000, float64(i)/float64(len(meubUnlocks)-1)))
		un := &Unlock{ID: u.id, Name: name, Cost: cost, Zone: at, Hint: meubHint(u.id)}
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
		{Key: k("etals"), Name: "Salle d'exposition plus grande", Max: 6, Base: 3000, Mult: 2.3, Desc: func(l int) string {
			return "Chaque coin de la salle d'exposition garde " + itoa(shelfN(6, l)) + " meubles."
		}},
		{Key: k("camions"), Name: "Camion de livraison", Max: MeubTrucks, Costs: []float64{3000, 9000, 25000, 70000, 180000, 450000}, Desc: func(l int) string {
			return "Un camion de plus, avec son livreur : ils livrent les meubles que les clients ont payés."
		}},
	}
	shelvesTo100(p.ups[1])
	p.ups = append(p.ups, p.teamUpgrades("Ébéniste", "Il ne travaille que dans son espace.")...)
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Exposition +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Salle d'exposition agrandie : niveau " + itoa(l) + " !" }},
		&Spot{ID: "camions", Label: "Camion +", Zone: Rect{MeubQX0 + 20, 1260, 150, 130}, Done: func(l int) string { return "Camion de livraison acheté !" }})
	for _, z := range meubZones {
		z := z
		x, label := MeubX0-280, "Ébéniste"
		if z.ID == "rares" {
			x, label = z.X0-250, "Bois rares"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{x, 640, 220, 110},
			Done: func(l int) string { return "Ébéniste +1 !" }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// ---------------------------------------------------------------- les livraisons

// MeubTruckCap : les meubles qu'un camion emporte en un voyage (points du primaire : +1 tous les 2 points).
func (p *Place) MeubTruckCap() int { return 4 + p.g.Levels[p.key("pts_livr_cap")]/2 }

// meubTrip : la durée d'une tournée (points du primaire : +3 % de vitesse par point ; le cadeau du garagiste).
func (p *Place) meubTrip() float64 {
	return 40 / (1 + 3*p.ptsF("pts_livr_vit")) / p.g.boostF("garage", "")
}

// MeubPending : les meubles payés qui attendent un camion.
func (p *Place) MeubPending() int {
	n := 0
	for _, o := range p.Meub.Orders {
		n += len(o.Items)
	}
	return n
}

// meubFull : trop de meubles attendent leur livraison : les clients ne viennent plus (il faut des camions).
func (p *Place) meubFull() bool {
	return p.Meub != nil && p.MeubPending() >= 4+p.MeubTruckCap()*p.g.Levels[p.key("camions")]
}

// meubPaid : un client a payé à la caisse : ses meubles attendent un camion (il repart les mains vides).
func (p *Place) meubPaid(c *Customer, total float64) {
	o := &MeubOrder{Value: total}
	for _, w := range c.Wants {
		for k := 0; k < w.Got; k++ {
			o.Items = append(o.Items, w.It)
		}
	}
	if len(o.Items) > 0 {
		p.Meub.Orders = append(p.Meub.Orders, o)
	}
	c.Carry = nil
}

// MeubParked : (dessin) la position d'un camion garé à sa place.
func MeubParked(k int) V { return V{MeubSlotX(k), MeubTruckY + MeubTruckH/2} }

const meubTruckV = 300.0

// meubLaneOut, meubLaneIn : les deux voies de la route (vers la droite en partant, vers la gauche en revenant).
const (
	meubLaneOut = roadY + 30
	meubLaneIn  = roadY - 30
)

func (p *Place) stepMeub(dt float64, active bool) {
	m := p.Meub
	n := p.g.Levels[p.key("camions")]
	for len(m.Trucks) < n {
		k := len(m.Trucks)
		m.Trucks = append(m.Trucks, &MeubTruck{Pos: MeubParked(k), Slot: k})
	}
	move := func(t *MeubTruck, to V, v float64) bool {
		d := to.Sub(t.Pos)
		l := d.Len()
		step := v * dt
		t.Moving = true
		if l <= step {
			t.Pos = to
			return true
		}
		t.Pos = t.Pos.Add(d.Mul(step / l))
		return false
	}
	capa := p.MeubTruckCap()
	for _, t := range m.Trucks {
		t.Moving = false
		switch t.State {
		case 0: // garé : il charge les commandes qui attendent (pas pendant un vol, ni un incendie)
			if len(m.Orders) == 0 || p.robbed() || p.Burning() {
				break
			}
			load := 0
			for len(m.Orders) > 0 && (load == 0 || load+len(m.Orders[0].Items) <= capa) {
				o := m.Orders[0]
				m.Orders = m.Orders[1:]
				t.Load = append(t.Load, o)
				load += len(o.Items)
			}
			t.State, t.T = 1, 1.5+0.6*float64(load) // (le livreur monte les meubles dans le camion)
		case 1:
			t.T -= dt
			if t.T <= 0 {
				t.State = 2
			}
		case 2: // il descend vers la route
			if move(t, V{MeubSlotX(t.Slot), meubLaneOut}, meubTruckV*0.6) {
				t.State = 3
			}
		case 3:
			if move(t, V{MeubW + 500, meubLaneOut}, meubTruckV) {
				t.State, t.T = 4, p.meubTrip()
			}
		case 4: // en livraison : à son retour, l'argent des meubles livrés
			t.T -= dt
			if t.T <= 0 {
				total := 0.0
				for _, o := range t.Load {
					total += o.Value
					p.g.Stats.Delivered += len(o.Items)
				}
				p.g.earn(total, V{MeubSlotX(t.Slot), MeubTruckY}, p.ID)
				t.Load = nil
				t.State, t.Pos = 5, V{MeubW + 500, meubLaneIn}
			}
		case 5:
			if move(t, V{MeubSlotX(t.Slot), meubLaneIn}, meubTruckV) {
				t.State = 6
			}
		case 6:
			if move(t, MeubParked(t.Slot), meubTruckV*0.6) {
				t.State = 0
			}
		}
	}
}

// meubFlush : avant d'écrire la sauvegarde, ce qui n'est pas encore livré (les commandes en attente, ce que
// portent les camions).
func (p *Place) meubFlush() []*MeubOrder {
	out := append([]*MeubOrder{}, p.Meub.Orders...)
	for _, t := range p.Meub.Trucks {
		out = append(out, t.Load...)
	}
	return out
}

// meubRestore : au chargement, les livraisons attendent les camions.
func (p *Place) meubRestore(os []*MeubOrder) {
	for _, o := range os {
		if o != nil && len(o.Items) > 0 {
			p.Meub.Orders = append(p.Meub.Orders, o)
		}
	}
}

// MeubShowcase : un magasin de meubles tout équipé (captures, tests) ; n = 2 : tout juste acheté. Les palettes
// venues d'ailleurs sont pleines.
func (g *Game) MeubShowcase(n int) {
	p := g.Place("meubles")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range meubZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	g.Levels[p.key("caissiere")] = 1
	g.Levels[p.key("camions")] = MeubTrucks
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

// WhoCouple : un jeune couple qui s'installe (25/12 : il meuble toute une pièce).
const WhoCouple = "un jeune couple qui s'installe"

// meubOrder : un particulier commande des meubles (nil : moins de deux meubles exposés), même ceux que le magasin ne
// fait pas encore ; une fois sur quatre, un jeune couple qui meuble toute une pièce.
func (g *Game) meubOrder() *Order {
	p := g.Place("meubles")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("meubles"), At: "meubles", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 0.25 {
		o.Who = WhoCouple
		switch g.rng.Intn(3) {
		case 0: // la salle à manger
			o.Lines = []OrderLine{{It: Chaise, N: 4 + 2*g.rng.Intn(2)}, {It: TableManger, N: 1}, {It: Buffet, N: 1}}
		case 1: // la chambre
			o.Lines = []OrderLine{{It: Lit, N: 1}, {It: TableChevet, N: 2}, {It: Armoire, N: 1}}
		default: // le salon
			o.Lines = []OrderLine{{It: Canape, N: 1}, {It: Fauteuil, N: 2}, {It: Etagere, N: 1}}
		}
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
			o.Lines = append(o.Lines, OrderLine{It: it, N: 1 + g.rng.Intn(3)})
		}
	}
	value := 0.0
	for _, l := range o.Lines {
		value += Items[l.It].Price * float64(l.N)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}
