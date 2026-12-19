package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LE FLEURISTE (18/12, après le restaurant japonais). Toutes ses fleurs poussent sur place (la réserve de
// fleurs de ma ferme a disparu : les fleurs de la ferme ne servent qu'aux ruches). Trois rangées :
//
//   le jardin         : douze champs de fleurs (l'orchidée sous une petite serre chauffée), ses jardiniers
//   la chambre froide : un casier par fleur ; les jardiniers y rangent ce qu'ils cueillent
//   l'atelier         : une table de composition par produit, ses fleuristes (ils se servent dans la chambre
//                       froide, composent, garnissent les vitrines)
//
// En bas, la boutique : une seule zone, les bouquets et les compositions (aucune fleur vendue seule), une
// caisse, des clients. Les commandes des particuliers, les voleurs ; pas d'incendie, rien au supermarché.

// Les fleurs, puis les bouquets et les compositions (à la fin de la liste : sauvegardes).
const (
	Tulipe = FleurFirst + iota
	Jonquille
	Marguerite
	Jacinthe
	Oeillet
	Iris
	Pivoine
	Dahlia
	Lys
	Rose
	Jasmin
	Orchidee
	BqTulipes
	BqJonquilles
	BqMarguerites
	BqJacinthes
	BqOeillets
	BqIris
	BqPivoines
	BqDahlias
	BqLys
	BqRoses
	BqJasmin
	BqPrintanier
	BqEte
	BqRomantique
	BqMariee
	CentreTable
	Couronne
	OrchideePot
	fleurEnd
)

// Fleurs : les douze fleurs du jardin, dans l'ordre de leurs champs.
var Fleurs = []Item{Tulipe, Jonquille, Marguerite, Jacinthe, Oeillet, Iris, Pivoine, Dahlia, Lys, Rose, Jasmin, Orchidee}

// fleurCol : un champ (et son casier) : sa fleur, son nom, sa pousse.
type fleurCol struct {
	id, name string
	it       Item
	t        float64
}

var fleurCols = []fleurCol{
	{"tulipes", "Tulipes", Tulipe, 7}, {"jonquilles", "Jonquilles", Jonquille, 7}, {"marguerites", "Marguerites", Marguerite, 7.5},
	{"jacinthes", "Jacinthes", Jacinthe, 8}, {"oeillets", "Œillets", Oeillet, 8}, {"iris", "Iris", Iris, 8.5},
	{"pivoines", "Pivoines", Pivoine, 9}, {"dahlias", "Dahlias", Dahlia, 9}, {"lys", "Lys", Lys, 9.5},
	{"roses", "Rosiers", Rose, 10}, {"jasmin", "Jasmin", Jasmin, 10.5}, {"orchidees", "Orchidées (serre)", Orchidee, 12},
}

// fleurTable : une table de composition.
type fleurTable struct {
	id, name string
	out      Item
	in       []Item
	t        float64
}

// fleurTables : dans l'ordre des tables de l'atelier (de gauche à droite), qui est celui des vitrines.
var fleurTables = []fleurTable{
	{"bq_tulipes", "Bouquets de tulipes", BqTulipes, []Item{Tulipe}, 4},
	{"bq_jonquilles", "Bouquets de jonquilles", BqJonquilles, []Item{Jonquille}, 4},
	{"bq_marguerites", "Bouquets de marguerites", BqMarguerites, []Item{Marguerite}, 4},
	{"bq_jacinthes", "Bouquets de jacinthes", BqJacinthes, []Item{Jacinthe}, 4.5},
	{"bq_printanier", "Bouquets printaniers", BqPrintanier, []Item{Tulipe, Jonquille, Jacinthe}, 6},
	{"bq_oeillets", "Bouquets d'œillets", BqOeillets, []Item{Oeillet}, 4.5},
	{"bq_iris", "Bouquets d'iris", BqIris, []Item{Iris}, 4.5},
	{"bq_dahlias", "Bouquets de dahlias", BqDahlias, []Item{Dahlia}, 5},
	{"bq_ete", "Bouquets d'été", BqEte, []Item{Marguerite, Dahlia, Iris}, 6},
	{"bq_pivoines", "Bouquets de pivoines", BqPivoines, []Item{Pivoine}, 5},
	{"bq_lys", "Bouquets de lys", BqLys, []Item{Lys}, 5},
	{"bq_roses", "Bouquets de roses", BqRoses, []Item{Rose}, 5},
	{"bq_romantique", "Bouquets romantiques", BqRomantique, []Item{Rose, Pivoine}, 6},
	{"centre_table", "Centres de table", CentreTable, []Item{Oeillet, Dahlia, Lys}, 7},
	{"bq_jasmin", "Bouquets de jasmin", BqJasmin, []Item{Jasmin}, 5.5},
	{"couronne", "Couronnes de fleurs", Couronne, []Item{Marguerite, Oeillet, Jasmin}, 7},
	{"bq_mariee", "Bouquets de mariée", BqMariee, []Item{Rose, Lys, Jasmin}, 8},
	{"orchidee_pot", "Orchidées en pot", OrchideePot, []Item{Orchidee}, 8},
}

// FleurSold : ce que vendent les vitrines (dans l'ordre des tables).
var FleurSold = func() []Item {
	var out []Item
	for _, t := range fleurTables {
		out = append(out, t.out)
	}
	return out
}()

func init() {
	if fleurEnd != TeintFirst {
		panic("fleuriste.go : TeintFirst à mettre à jour (items.go)")
	}
	for i, n := range []string{"Tulipes", "Jonquilles", "Marguerites", "Jacinthes", "Œillets", "Iris", "Pivoines", "Dahlias", "Lys", "Roses", "Jasmin", "Orchidées"} {
		Items[Fleurs[i]] = ItemInfo{n, 100 + 10*float64(i)}
	}
	// les produits : un lieu qui vient après le restaurant japonais (ses plats : 12 à 80 millions) ; tout équipé,
	// il rapporte environ deux fois plus que lui
	names := map[Item]string{BqTulipes: "Bouquet de tulipes", BqJonquilles: "Bouquet de jonquilles", BqMarguerites: "Bouquet de marguerites",
		BqJacinthes: "Bouquet de jacinthes", BqPrintanier: "Bouquet printanier", BqOeillets: "Bouquet d'œillets", BqIris: "Bouquet d'iris",
		BqDahlias: "Bouquet de dahlias", BqEte: "Bouquet d'été", BqPivoines: "Bouquet de pivoines", BqLys: "Bouquet de lys", BqRoses: "Bouquet de roses",
		BqRomantique: "Bouquet romantique", CentreTable: "Centre de table", BqJasmin: "Bouquet de jasmin", Couronne: "Couronne de fleurs",
		BqMariee: "Bouquet de mariée", OrchideePot: "Orchidée en pot"}
	for k, t := range fleurTables {
		Items[t.out] = ItemInfo{names[t.out], niceRound(2e7 * math.Pow(1.12, float64(k)))}
	}
}

// Géométrie : les tables de l'atelier fixent la largeur ; les champs (et leurs casiers) se répartissent au-dessus.
const (
	FleurX0     = 700.0  // bord gauche du jardin et de l'atelier
	FleurTableW = 500.0  // d'une table à la suivante (sa case « Stock + », une allée)
	FleurTop    = -760.0 // haut du terrain (les champs montent au-dessus de la chambre froide)
	fleurFieldY = -640.0 // haut des champs
	FleurFroidY = 90.0   // haut des casiers de la chambre froide
)

// FleurW : la largeur du lieu.
var FleurW = FleurX0 + float64(len(fleurTables))*FleurTableW + 900

// FleurColW : d'un champ au suivant.
var FleurColW = float64(len(fleurTables)) * FleurTableW / float64(len(fleurCols))

// FleurColX : le milieu du champ (et du casier) n° k ; FleurTableX : le milieu de la table n° k.
func FleurColX(k int) float64   { return FleurX0 + (float64(k)+0.5)*FleurColW }
func FleurTableX(k int) float64 { return FleurX0 + (float64(k)+0.5)*FleurTableW }

// les deux espaces (pour les embauches et le repos) : un employé par champ, un par table
var fleurZones = func() []*ShopZone {
	x1 := FleurX0 + float64(len(fleurTables))*FleurTableW
	jc, ac := make([]float64, len(fleurCols)), make([]float64, len(fleurTables))
	for k := range jc {
		jc[k] = math.Round(4000*math.Pow(1.45, float64(k))/100) * 100
	}
	for k := range ac {
		ac[k] = math.Round(6000*math.Pow(1.4, float64(k))/100) * 100
	}
	return []*ShopZone{
		{ID: "jardin", Name: "Jardin", X0: FleurX0, X1: x1, RestY: FleurFroidY - 55, Costs: jc},
		{ID: "atelier", Name: "Atelier", X0: FleurX0, X1: x1, RestY: 975, Costs: ac},
	}
}()

// fleurUnlocks : les déblocages, dans l'ordre (prix de base, avant le coefficient du lieu). Les tulipes et
// leur table sont offertes avec la boutique.
var fleurUnlocks = []string{
	"jonquilles", "bq_jonquilles", "marguerites", "bq_marguerites", "jacinthes", "bq_jacinthes", "bq_printanier",
	"oeillets", "bq_oeillets", "iris", "bq_iris", "dahlias", "bq_dahlias", "bq_ete", "pivoines", "bq_pivoines",
	"lys", "bq_lys", "roses", "bq_roses", "bq_romantique", "centre_table", "jasmin", "bq_jasmin", "couronne",
	"bq_mariee", "orchidees", "orchidee_pot",
}

// fleurHint : l'explication d'un déblocage.
func fleurHint(id string) string {
	for _, c := range fleurCols {
		if c.id == id {
			return "Ses fleurs ne se vendent pas seules : les jardiniers les rangent dans la chambre froide, pour les bouquets."
		}
	}
	return "Une table de composition : un fleuriste y fait des bouquets avec les fleurs de la chambre froide."
}

// FleurTeint : les fleurs qui partent aussi ailleurs (19/12) : les dahlias à la teinturerie, les iris à la
// teinturerie et à la parfumerie, les lys, les roses et le jasmin à la parfumerie.
var FleurTeint = []Item{Dahlia, Iris, Lys, Rose, Jasmin}

// fleurRes : la réserve d'une fleur : son identifiant, son champ, son prix, les lieux qui la reçoivent.
var fleurRes = map[Item]struct {
	id, field string
	cost      float64
	to        []string
}{
	Dahlia: {"res_dahlias", "dahlias", 450000, []string{"teinturerie"}},
	Iris:   {"res_iris", "iris", 480000, []string{"teinturerie", "parfumerie"}},
	Lys:    {"res_lys", "lys", 500000, []string{"parfumerie"}},
	Rose:   {"res_roses", "roses", 520000, []string{"parfumerie"}},
	Jasmin: {"res_jasmin", "jasmin", 540000, []string{"parfumerie"}},
}

// fleurReserve : l'identifiant de la réserve d'une fleur.
func fleurReserve(it Item) string { return fleurRes[it].id }

// IsCasier : un casier de la chambre froide (les jardiniers y rangent les fleurs, les fleuristes s'y servent).
func (s *Station) IsCasier() bool {
	return (s.place == "fleuriste" || s.place == "teinturerie") && s.Kind == Machine && len(s.Inputs) == 1 && s.Inputs[0] == s.Item
}

func newFleuriste(g *Game) *Place {
	W := FleurW
	p := &Place{ID: "fleuriste", Name: "Le fleuriste", W: W, H: 1800, Top: FleurTop,
		g: g, rng: rand.New(rand.NewSource(331)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 16, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	// le jardin : un champ de trois colonnes et cinq rangées par fleur ; dessous, son casier
	for k, c := range fleurCols {
		cx := FleurColX(k)
		cols := 3
		fw := 40 + 80*float64(cols)
		fx := cx - fw/2
		s := &Station{ID: c.id, Name: c.name, Kind: Field, Item: c.it, Time: c.t, Unlock: c.id, Team: "jardin"}
		s.Body = Rect{fx, fleurFieldY, fw, 5*90 + 60}
		s.Zone = s.Body
		for kk, r := range []int{4, 3, 2, 1, 0} {
			for j := 0; j < cols; j++ {
				cc := j
				if kk%2 == 1 {
					cc = cols - 1 - j
				}
				s.Slots = append(s.Slots, V{fx + 60 + float64(cc)*80, fleurFieldY + 60 + float64(r)*90})
			}
		}
		s.Plants = []Plant{{P: s.Slots[0], G: 1}}
		p.Stations = append(p.Stations, s)
		m := &Station{ID: "casier_" + c.id, Name: "Casier : " + Items[c.it].Name, Kind: Machine, Item: c.it, Inputs: []Item{c.it},
			Time: 0.3, PileMax: 40, BufMax: 12, Unlock: c.id, Team: "jardin", Shared: true}
		m.Body = Rect{cx - 115, FleurFroidY, 230, 160}
		m.Zone = Rect{cx - 120, FleurFroidY + 178, 115, 90}
		m.OutZone = Rect{cx + 5, FleurFroidY + 178, 115, 90}
		p.Stations = append(p.Stations, m)
	}
	// l'atelier : une table par produit, sa vitrine dessous
	for k, t := range fleurTables {
		cx := FleurTableX(k)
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
	// (19/12) les réserves pour la teinturerie et la parfumerie, à droite du casier de leur fleur : les jardiniers
	// y rangent le surplus (les bouquets d'abord), un drone les porte au camion
	for _, it := range FleurTeint {
		k := 0
		for i, c := range fleurCols {
			if c.it == it {
				k = i
			}
		}
		cx := FleurColX(k)
		name := tr.F("Réserve : {fleur} (teinturerie)", "fleur", Items[it].Name)
		switch len(fleurRes[it].to) {
		case 2:
			name = tr.F("Réserve : {fleur}", "fleur", Items[it].Name)
		case 1:
			if fleurRes[it].to[0] == "parfumerie" {
				name = tr.F("Réserve : {fleur} (parfumerie)", "fleur", Items[it].Name)
			}
		}
		s := &Station{ID: fleurReserve(it), Name: name, Kind: Shelf, Item: it,
			StockMax: 30, NoSale: true, Team: "jardin", Unlock: fleurReserve(it)}
		s.Body = Rect{cx + 150, FleurFroidY + 30, 180, shelfH}
		s.Zone = Rect{cx + 140, FleurFroidY + 102, 200, 92}
		s.Spot = V{cx + 240, FleurFroidY + 200}
		s.Pad = Rect{cx + 180, FleurFroidY + 205, 120, 104}
		p.Stations = append(p.Stations, s)
	}
	p.dock("quai_teinture", "teinturerie", FleurX0+float64(len(fleurTables))*FleurTableW-400)
	p.dock("quai_parfum", "parfumerie", FleurX0+float64(len(fleurTables))*FleurTableW-50)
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

	// --- déblocages, dans l'ordre : de 4 000 à 400 000 (avant le coefficient du lieu)
	for i, id := range fleurUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == id && (s.Kind == Field || (s.Kind == Machine && !s.IsCasier())) {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Field {
					at = Rect{c.X - 90, s.Body.Y + s.Body.H - 140, 180, 130}
				}
				break
			}
		}
		cost := niceRound(4000 * math.Pow(400000.0/4000, float64(i)/float64(len(fleurUnlocks)-1)))
		p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: name, Cost: cost, Zone: at, Hint: fleurHint(id)})
	}
	for _, it := range FleurTeint { // (19/12) dès que le lieu qui la reçoit est acheté, sans se montrer avant
		r := fleurRes[it]
		id := r.id
		c := p.Station(id).Body.C()
		hint, locked := "Le surplus de fleurs part en camion à la teinturerie (les bouquets d'abord).", "Il faut la teinturerie"
		switch {
		case len(r.to) == 2:
			hint, locked = "Le surplus de fleurs part en camion à la teinturerie et à la parfumerie (les bouquets d'abord).", "Il faut la teinturerie ou la parfumerie"
		case r.to[0] == "parfumerie":
			hint, locked = "Le surplus de fleurs part en camion à la parfumerie (les bouquets d'abord).", "Il faut la parfumerie"
		}
		p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: p.Station(id).Name, Cost: r.cost, Zone: Rect{c.X - 90, c.Y - 40, 180, 130},
			Hint: hint,
			Requires: func() bool {
				if !p.builtOrUnlocked(r.field) {
					return false
				}
				for _, to := range r.to {
					if q := g.Place(to); q != nil && q.Owned {
						return true
					}
				}
				return false
			},
			Locked: locked, Secret: true})
	}
	for _, s := range p.Stations {
		if s.Unlock == "tulipes" || s.Unlock == "bq_tulipes" {
			s.Unlock = ""
		}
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
	for _, u := range p.droneUpgrades(2) { // (19/12) les drones des réserves de la teinturerie (pas des vitrines)
		for _, it := range FleurTeint {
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
	// les embauches : à gauche du jardin (jardiniers) et de l'atelier (fleuristes), hors des chemins
	for _, z := range fleurZones {
		z := z
		y := -420.0
		label, done := "Jardinier", "Jardinier +1 !"
		if z.ID == "atelier" {
			y, label, done = 640, "Fleuriste", "Fleuriste +1 !"
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: Rect{FleurX0 - 280, y, 220, 110},
			Done: func(l int) string { return done }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// FleurShowcase : un fleuriste tout équipé (captures d'écran) ; n = 2 : tout juste acheté.
func (g *Game) FleurShowcase(n int) {
	p := g.Place("fleuriste")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range fleurZones {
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
		if s.IsCasier() {
			s.Pile = 20
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// fleurOrder : un particulier commande des bouquets (nil : moins de deux vitrines). Une fois sur quatre, un
// mariage : le bouquet de la mariée, des couronnes et des centres de table, même si le fleuriste ne les fait
// pas encore (pour amener à les ouvrir).
func (g *Game) fleurOrder() *Order {
	p := g.Place("fleuriste")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("fleuriste"), At: "fleuriste", Left: orderTime, Total: orderTime, Fast: 60}
	value := 0.0
	if g.rng.Float64() < 0.25 {
		o.Lines = []OrderLine{{It: BqMariee, N: 1}, {It: Couronne, N: 4 + g.rng.Intn(4)}, {It: CentreTable, N: 6 + g.rng.Intn(6)}}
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
	for _, l := range o.Lines {
		value += Items[l.It].Price * float64(l.N)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}
