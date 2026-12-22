package sim

import (
	"math"
	"math/rand"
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

// Bois : les cinq bois de la forêt, dans l'ordre des parcelles.
var Bois = []Item{BoisChataignier, BoisHetre, BoisCharme, BoisChene, BoisFrene}

// sylCol : une parcelle de la forêt (et son tas au parc à grumes).
type sylCol struct {
	id, name string
	it       Item
	t        float64
}

var sylCols = []sylCol{
	{"chataigniers", "Châtaigniers", BoisChataignier, 9}, {"hetres", "Hêtres", BoisHetre, 10}, {"charmes", "Charmes", BoisCharme, 10.5},
	{"chenes", "Chênes", BoisChene, 12}, {"frenes", "Frênes", BoisFrene, 11},
}

// sylTable : une machine de l'atelier.
type sylTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
}

// sylTables : dans l'ordre de l'atelier (de gauche à droite), qui est celui des vitrines et des achats.
var sylTables = []sylTable{
	{"buches_chataignier", "Fendeuse : châtaignier", BuchesChataignier, []Item{BoisChataignier}, 4},
	{"buches_hetre", "Fendeuse : hêtre", BuchesHetre, []Item{BoisHetre}, 4},
	{"petit_bois", "Scie à petit bois", PetitBois, []Item{BoisCharme}, 4.5},
	{"buches_chene", "Fendeuse : chêne", BuchesChene, []Item{BoisChene}, 5},
	{"buches_frene", "Fendeuse : frêne", BuchesFrene, []Item{BoisFrene}, 5},
	{"granules", "Broyeur à granulés", Granules, []Item{BoisHetre, BoisFrene}, 6},
	{"briquettes", "Presse à briquettes", Briquettes, []Item{BoisChataignier, BoisCharme}, 6},
	{"charbon", "Meule à charbon", CharbonBois, []Item{BoisChene, BoisHetre}, 7},
	{"panier", "Paniers de bûches", PanierBuches, []Item{BoisChene, BoisHetre, BoisCharme}, 8},
}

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
	if sylEnd != NItems {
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

// SylW : la largeur du lieu.
var SylW = SylX0 + float64(len(sylTables))*SylTableW + 900

// SylColW : d'une parcelle à la suivante.
var SylColW = float64(len(sylTables)) * SylTableW / float64(len(sylCols))

// SylColX : le milieu de la parcelle (et du tas) n° k ; SylTableX : le milieu de la machine n° k.
func SylColX(k int) float64   { return SylX0 + (float64(k)+0.5)*SylColW }
func SylTableX(k int) float64 { return SylX0 + (float64(k)+0.5)*SylTableW }

// les deux espaces (pour les embauches et le repos) : un bûcheron par parcelle, un artisan par machine
var sylZones = func() []*ShopZone {
	x1 := SylX0 + float64(len(sylTables))*SylTableW
	fc, ac := make([]float64, len(sylCols)), make([]float64, len(sylTables))
	for k := range fc {
		fc[k] = math.Round(5000*math.Pow(1.6, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(7000*math.Pow(1.45, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "foret", Name: "Forêt", X0: SylX0, X1: x1, RestY: SylParcY - 55, Costs: fc},
		{ID: "atelier", Name: "Atelier", X0: SylX0, X1: x1, RestY: 975, Costs: ac},
	}
}()

// sylUnlocks : les déblocages, dans l'ordre (prix de base, avant le coefficient du lieu).
var sylUnlocks = []string{
	"chataigniers", "buches_chataignier", "hetres", "buches_hetre", "charmes", "petit_bois",
	"chenes", "buches_chene", "frenes", "buches_frene", "granules", "briquettes", "charbon", "panier",
}

// sylHint : l'explication d'un déblocage.
func sylHint(id string) string {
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
		cx := SylColX(k)
		fw := 40 + sylStepX*sylCols5
		fx := cx - fw/2
		s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.it, Time: c.t, Unlock: c.id, Team: "foret"}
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
			Time: 0.3, PileMax: 40, BufMax: 12, Unlock: c.id, Team: "foret", Shared: true}
		m.Body = Rect{cx - 130, SylParcY, 260, 160}
		m.Zone = Rect{cx - 135, SylParcY + 178, 130, 90}
		m.OutZone = Rect{cx + 5, SylParcY + 178, 130, 90}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une machine par produit, sa vitrine dessous
	for k, t := range sylTables {
		cx := SylTableX(k)
		mw := 260 + 50*math.Max(0, float64(len(t.in)-1))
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
		cost := niceRound(5000 * math.Pow(500000.0/5000, float64(i)/float64(len(sylUnlocks)-1)))
		p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: name, Cost: cost, Zone: at, Hint: sylHint(id)})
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
	// les embauches : à gauche de la forêt (bûcherons) et de l'atelier (artisans), hors des chemins
	for _, z := range sylZones {
		z := z
		y := -480.0
		label, done := "Bûcheron", "Bûcheron +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Artisan", "Artisan +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{SylX0 - 280, y, 220, 110},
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
		p.complete(u)
	}
	for _, z := range sylZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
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
