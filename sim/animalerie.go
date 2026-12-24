package sim

import (
	"math"
	"math/rand"
	"slices"
	"strings"

	"ville/tr"
)

// L'ANIMALERIE (31/12, après l'aéroport). Demande : « J'aimerais bien l'animalerie ». Ses réponses : « Des
// accessoires et des animaux, mais qui ne sont ni nourris, ni reproduits (ce ne sont pas des éleveurs. Juste des
// vendeurs). Les animaux apparaissent "par miracle" » ; « Ceux qui n'existent pas sont produits sur place. Ceux qui
// existent (comme les selles de cheval, les colliers et les laisses) sont livrés par camion » ; des commandes des
// habitants ; « Très bien pour l'animalerie » (la proposition : trois zones).
//
//   à gauche, le hall des animaux : neuf enclos et aquariums (poissons rouges… chiots), achetés un par un ; de
//            nouveaux pensionnaires y arrivent tout seuls ; un vendeur par enclos attrape l'animal et le tend au
//            client dans sa boîte (sans vendeur, l'enclos ne vend rien) ;
//   à droite, l'atelier : la réserve (les ingrédients, achetés en ville par le camion de l'animalerie), douze
//            machines (croquettes, pâtée, friandises, graines, granulés, paillettes, litière, balles, cages,
//            paniers, arbres à chat), un ouvrier par machine, et leurs vitrines ;
//   au bout de la rangée des vitrines, les huit rayons des accessoires qui existent déjà (la Maison de la Mode,
//            le sylviculteur), achetés en ville par le même camion et revendus trois fois leur prix.
//
// Les animaux ne mangent pas : pas de « Sélection génétique » ici. Caisse, caissière, commandes, voleurs,
// incendie (le four à friandises) : comme ailleurs.

const (
	CroqChien = AnimFirst + iota
	CroqChat
	PateeChat
	FriandChien
	GrainesOiseaux
	GranulesLapin
	NourPoisson
	Litiere
	BalleChien
	CageOiseaux
	PanierChien
	ArbreChat
	PoissonRouge
	Hamster
	CochonInde
	LapinNain
	Perruche
	Canari
	Tortue
	Chaton
	Chiot
	animEnd
)

// AnimPets : les animaux, dans l'ordre des enclos (de gauche à droite, de haut en bas).
var AnimPets = []Item{PoissonRouge, Hamster, CochonInde, LapinNain, Perruche, Canari, Tortue, Chaton, Chiot}

// animMachine : une machine de l'atelier.
type animMachine struct {
	id, name string
	out      Item
	in       []Item
	t        float64
	needs    string
	hint     string
}

var animMachines = []animMachine{
	{"croq_chien", "Machine à croquettes pour chien", CroqChien, []Item{SteakHache, Mais}, 4, "boucherie:hache", "Du steak haché de la boucherie et du maïs de ma ferme."},
	{"croq_chat", "Machine à croquettes pour chat", CroqChat, []Item{Sardine, Mais}, 4, "port", "Des sardines du port et du maïs de ma ferme."},
	{"patee", "Machine à pâtée pour chat", PateeChat, []Item{Thon}, 4.5, "port:thon", "Du thon du port."},
	{"friandises", "Four à friandises", FriandChien, []Item{Pate, Farine}, 4.5, "boucherie:pate,ferme:moulin", "Du pâté de la boucherie et de la farine de blé (ma ferme), cuits au four."},
	{"graines", "Mélangeur de graines", GrainesOiseaux, []Item{Tournesol, Lin}, 4, "huilerie:tournesol,huilerie:lin", "Des graines de tournesol et de lin de l'huilerie."},
	{"granules", "Presse à granulés pour lapin", GranulesLapin, []Item{Carotte, Farine}, 4.5, "ferme:carotte,ferme:moulin", "Des carottes et de la farine de blé (ma ferme)."},
	{"paillettes", "Sécheur de paillettes", NourPoisson, []Item{AlgueFraiche}, 4, "port:crabes", "Des algues fraîches du port, séchées en paillettes."},
	{"litiere", "Broyeur à litière", Litiere, []Item{Granules}, 4, "sylvi:granules", "Des granulés de bois du sylviculteur."},
	{"balles", "Moule à balles", BalleChien, []Item{Latex}, 4.5, "exotique:hevea", "Du latex des hévéas de la ferme exotique."},
	{"cages", "Atelier des cages", CageOiseaux, []Item{LingotCuivre}, 5.5, "mine:fonderie_cuivre", "Des barreaux en cuivre de la mine."},
	{"paniers", "Atelier des paniers", PanierChien, []Item{BoisChataignier, ToileCoton}, 6, "sylvi:chataigniers,filature:toile_coton", "Du bois de châtaignier (sylviculteur) et un coussin en toile de coton (filature)."},
	{"arbres", "Atelier des arbres à chat", ArbreChat, []Item{BoisPin, Corde, TapisChanvre}, 7, "sylvi:bois_oeuvre,filature:corderie,filature:tapis_chanvre", "Du bois de pin (sylviculteur), de la corde et un tapis de chanvre (filature)."},
}

// AnimMade : les produits de l'atelier, dans l'ordre des machines.
var AnimMade = func() []Item {
	var out []Item
	for _, m := range animMachines {
		out = append(out, m.out)
	}
	return out
}()

// AnimAcc : les accessoires qui existent déjà, achetés en ville par le camion (un rayon chacun).
var AnimAcc = []Item{ModeProdItem(2, 6), ModeProdItem(2, 7), ModeProdItem(2, 8), BolBois, JouetBois, ModeProdItem(2, 13), ModeProdItem(2, 16), ModeProdItem(2, 18)}

// AnimInputs : les palettes de la réserve, dans l'ordre des machines (sans doublon).
var AnimInputs = func() []Item {
	var out []Item
	seen := map[Item]bool{}
	for _, m := range animMachines {
		for _, in := range m.in {
			if !seen[in] {
				seen[in] = true
				out = append(out, in)
			}
		}
	}
	return out
}()

// les prix : toute équipée, l'animalerie rapporte à peu près deux fois l'aéroport (TestAnimalerie) ; +12 % d'un produit au suivant ; un animal,
// presque trois fois le premier produit (+15 % de l'un au suivant)
const (
	AnimBase    = 8.5e10
	AnimPetBase = 20 * AnimBase // (31/12, demande : « un animal coûte très cher » : comme 20 produits de l'atelier)
	AnimResale  = 3.0           // les accessoires : revendus trois fois ce que le camion les paie
)

func init() {
	if animEnd != VetFirst {
		panic("animalerie.go : VetFirst à mettre à jour (items.go)")
	}
	names := []string{"Croquettes pour chien", "Croquettes pour chat", "Pâtée pour chat", "Friandises pour chien",
		"Graines pour oiseaux", "Granulés pour lapin", "Nourriture pour poissons", "Litière pour chat", "Balle pour chien",
		"Cage à oiseaux", "Panier pour chien", "Arbre à chat"}
	for k, it := range AnimMade {
		Items[it] = ItemInfo{names[k], niceRound(AnimBase * math.Pow(1.12, float64(k)))}
	}
	pets := []string{"Poisson rouge", "Hamster", "Cochon d'Inde", "Lapin nain", "Perruche", "Canari", "Tortue", "Chaton", "Chiot"}
	for k, it := range AnimPets {
		Items[it] = ItemInfo{pets[k], niceRound(AnimPetBase * math.Pow(1.15, float64(k)))}
	}
	hotIDs["animalerie"] = []string{"friandises"} // (le four à friandises)
}

// IsPet : un animal de l'animalerie ?
func IsPet(it Item) bool { return it >= PoissonRouge && it <= Chiot }

// isAnimAcc : un accessoire acheté en ville (revendu trois fois son prix) ?
func isAnimAcc(it Item) bool {
	for _, a := range AnimAcc {
		if a == it {
			return true
		}
	}
	return false
}

// Géométrie : le hall des animaux à gauche (la porte des clients y donne), l'atelier à droite ; une seule rangée de
// vitrines et de rayons, en bas de l'atelier.
const (
	AnimHallX0 = 700.0
	AnimHallX1 = 3250.0 // la cloison entre le hall et l'atelier
	AnimShopX0 = 3400.0
	AnimEnclW  = 440.0
	AnimEnclH  = 180.0
	AnimShelfY = shelfY + 120 // (comme les ateliers)
	AnimShelfS = 270.0        // d'une vitrine à la suivante
	AnimMacS   = 900.0        // d'une machine à la suivante (six par rangée)
	AnimW      = 9800.0
	// (31/12, demande : deux zones « comme la coiffure », chacune avec sa porte, son parking et sa caissière)
	AnimAccRegX  = 6700.0 // la caisse des accessoires, entre les vitrines et les rayons
	AnimAccDoorX = 7150.0 // la porte des accessoires
	AnimAccX0    = 7400.0 // le premier rayon des accessoires
	// le camion de l'animalerie : une tournée toutes les 20 s
	AnimTruckT = 20.0
	// un nouvel animal dans chaque enclos toutes les 2 minutes (sans points d'école)
	AnimArriveT = 120.0
)

// AnimEncl : l'enclos n° k (trois rangées de trois).
func AnimEncl(k int) Rect {
	return Rect{AnimHallX0 + 180 + float64(k%3)*780, 230 + float64(k/3)*320, AnimEnclW, AnimEnclH}
}

// AnimSeller : la place du vendeur de l'enclos k (à droite de l'enclos).
func AnimSeller(k int) V {
	r := AnimEncl(k)
	return V{r.X + r.W + 48, r.Y + r.H*0.55}
}

// AnimShelfX : le bord gauche de la vitrine n° k (les douze vitrines, puis, après un pas, les huit rayons).
func AnimShelfX(k int) float64 {
	if k >= len(animMachines) {
		return AnimAccX0 + float64(k-len(animMachines))*AnimShelfS
	}
	return AnimShopX0 + 60 + float64(k)*AnimShelfS
}

// AnimDoorX : la porte de la zone z (1 : les animaux ; 2 : les accessoires).
func AnimDoorX(z int) float64 {
	if z == 2 {
		return AnimAccDoorX
	}
	return 1250
}

// animRegID : la caisse de la zone z.
func animRegID(z int) string {
	if z == 2 {
		return "caisse_acc"
	}
	return "caisse"
}

// animParkBlocks : un parking devant chaque porte.
func animParkBlocks() []ParkBlock {
	var out []ParkBlock
	for z := 1; z <= 2; z++ {
		gx := AnimDoorX(z)
		out = append(out, ParkBlock{gx - 760, gx + 760, gx})
	}
	return out
}

// animSetupParking : les places des deux parkings (et leur coin des deux-roues).
func (p *Place) animSetupParking() {
	p.H = ParkH
	for _, b := range animParkBlocks() {
		b0, b1 := b.Gx+60, b.Gx+250
		for x := b.X0 + 140; x <= b.X1-130; x += 80 {
			if math.Abs(x-b.Gx) < 80 || (x > b0 && x < b1) {
				continue
			}
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}}, &PSpot{Pos: V{x, ParkRow2}})
		}
		for x := b0 + 20; x < b1-10; x += 32 {
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}, Bike: true})
		}
	}
}

// animShelves : (ai.go) un client choisit sa zone : les animaux (un vendeur, un animal en enclos) ou les accessoires
// (les vitrines de l'atelier et les rayons) ; il ne garde que les rayons de cette zone.
func (p *Place) animShelves(c *Customer, shelves []*Station) []*Station {
	var pets, acc []*Station
	for _, s := range shelves {
		if IsPet(s.Item) {
			pets = append(pets, s)
		} else {
			acc = append(acc, s)
		}
	}
	out := acc
	c.zone = 2
	if len(pets) > 0 && (len(acc) == 0 || p.rand()*float64(len(pets)+len(acc)) < float64(len(pets))) {
		out, c.zone = pets, 1
	}
	if len(out) == 0 {
		return nil
	}
	door := AnimDoorX(c.zone)
	c.Pos = V{math.Max(100, math.Min(p.W-100, door+(p.rand()-0.5)*3000)), roadY + 40}
	return out
}

// AnimMacX : le bord gauche de la machine n° k ; AnimMacY : son haut.
func AnimMacX(k int) float64 { return AnimShopX0 + 80 + float64(k%6)*AnimMacS }
func AnimMacY(k int) float64 { return workshopRow0 + float64(k/6)*workshopRowG }

// AnimPalX : le bord gauche de la palette de cet ingrédient : au-dessus de la colonne de la première machine qui
// en a besoin (comme à la fabrique de pâtes : moins de pas pour les ouvriers), l'une à côté de l'autre.
func AnimPalX(it Item) float64 {
	n := [6]int{}
	for _, in := range AnimInputs {
		c := 0
		for k, m := range animMachines {
			if slices.Contains(m.in, in) {
				c = k % 6
				break
			}
		}
		if in == it {
			return AnimMacX(c) + float64(n[c])*205
		}
		n[c]++
	}
	return AnimShopX0
}

// animUnlocks : les achats, dans l'ordre (rien n'est offert) : une machine, un rayon, un enclos, et ainsi de suite.
var animUnlocks = func() []string {
	var out []string
	m, a, e := 0, 0, 0
	for m < len(animMachines) || a < len(AnimAcc) || e < len(AnimPets) {
		if m < len(animMachines) {
			out = append(out, animMachines[m].id)
			m++
		}
		if a < len(AnimAcc) && (m%3 != 0 || m == len(animMachines)) {
			out = append(out, "acc_"+itoa(int(AnimAcc[a])))
			a++
		}
		if e < len(AnimPets) && (m%4 != 2 || m == len(animMachines)) {
			out = append(out, AnimEnclID(e))
			e++
		}
	}
	return out
}()

// AnimEnclID : le déblocage (et la station) de l'enclos k.
func AnimEnclID(k int) string { return "enclos_" + itoa(k) }

// Anim : l'état propre à l'animalerie.
type Anim struct {
	Arrive [9]float64 // le temps depuis le dernier pensionnaire arrivé, par enclos
	TruckT float64    // avant la prochaine tournée du camion
	Truck  float64    // (dessin) le camion décharge encore pendant ce temps
	Catch  [9]float64 // (dessin) le vendeur attrape un animal
}

func newAnimalerie(g *Game) *Place {
	W := AnimW
	p := &Place{ID: "animalerie", Name: "L'animalerie", W: W, H: 1800, g: g, rng: rand.New(rand.NewSource(613)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 4, WantMax: 3, MaxCust: 26, LeaveOff: V{170, 60}, OnlyStocked: true, RepGain: 0.01}
	p.Anim = &Anim{TruckT: 3}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{AnimShopX0 + 250, 1000}
	sy := AnimShelfY

	// la réserve
	for _, it := range AnimInputs {
		x := AnimPalX(it)
		unl := ""
		for _, m := range animMachines {
			for _, in := range m.in {
				if in == it && unl == "" {
					unl = m.id
				}
			}
		}
		s := &Station{ID: "palette_" + itoa(int(it)), Name: tr.F("Palette : {p}", "p", lowerFirst(Items[it].Name)), Kind: Pallet, Item: it, PileMax: 40, Unlock: unl}
		s.Body = Rect{x, 170, 160, 90}
		s.Zone = Rect{x - 5, 280, 170, 90}
		p.Stations = append(p.Stations, s)
	}
	// l'atelier : deux rangées de six machines ; leurs vitrines en bas
	for k, m := range animMachines {
		x, y := AnimMacX(k), AnimMacY(k)
		mw := 260.0 + 70*float64(max(0, len(m.in)-1))
		s := &Station{ID: m.id, Name: m.name, Kind: Machine, Item: m.out, Inputs: m.in, Time: m.t, PileMax: 12, BufMax: 10, Unlock: m.id}
		s.Body = Rect{x, y, mw, 150}
		s.Zone = Rect{x - 10, y + 168, mw - 130, 90}
		s.OutZone = Rect{x + mw - 120, y + 168, 130, 90}
		p.Stations = append(p.Stations, s)
		sx := AnimShelfX(k)
		sh := &Station{ID: "etal_" + itoa(int(m.out)), Name: tr.F("Vitrine : {p}", "p", lowerFirst(Items[m.out].Name)), Kind: Shelf, Item: m.out, StockMax: 12, Unlock: m.id}
		sh.Body = Rect{sx, sy, 150, shelfH}
		sh.Zone = Rect{sx - 10, sy - 95, 170, 92}
		sh.Spot = V{sx + 75, sy + shelfH + 38}
		p.Stations = append(p.Stations, sh)
	}
	// les rayons des accessoires (le camion les remplit)
	for j, it := range AnimAcc {
		sx := AnimShelfX(len(animMachines) + j)
		id := "acc_" + itoa(int(it))
		sh := &Station{ID: id, Name: tr.F("Rayon : {p}", "p", lowerFirst(Items[it].Name)), Kind: Shelf, Item: it, StockMax: 12, Unlock: id}
		sh.Body = Rect{sx, sy, 150, shelfH}
		sh.Zone = Rect{-1000, -1000, 0, 0} // (personne ne les garnit à la main)
		sh.Spot = V{sx + 75, sy + shelfH + 38}
		p.Stations = append(p.Stations, sh)
	}
	// les enclos (des rayons d'un genre particulier : un animal à la fois, tendu par le vendeur)
	for k, it := range AnimPets {
		r := AnimEncl(k)
		id := AnimEnclID(k)
		sh := &Station{ID: id, Name: tr.F("Enclos : {p}", "p", lowerFirst(Items[it].Name)), Kind: Shelf, Item: it, StockMax: 3, Unlock: id}
		sh.Body = r
		sh.Zone = Rect{-1000, -1000, 0, 0}
		sh.Spot = V{r.X + r.W/2, r.Y + r.H + 48}
		p.Stations = append(p.Stations, sh)
	}
	reg := &Station{ID: "caisse", Name: "Caisse des animaux", Kind: Register, HireKey: "caissiere", QueueDown: 4}
	reg.Body = Rect{180, sy, 210, shelfH}
	reg.Spot = V{285, sy - 40}
	reg.Zone = Rect{200, sy - 100, 170, 96}
	reg.QueueHead = V{285, sy + shelfH + 40}
	p.Stations = append(p.Stations, reg)
	reg2 := &Station{ID: "caisse_acc", Name: "Caisse des accessoires", Kind: Register, HireKey: "caissiere_acc", QueueDown: 4}
	reg2.Body = Rect{AnimAccRegX, sy, 210, shelfH}
	reg2.Spot = V{AnimAccRegX + 105, sy - 40}
	reg2.Zone = Rect{AnimAccRegX + 20, sy - 100, 170, 96}
	reg2.QueueHead = V{AnimAccRegX + 105, sy + shelfH + 40}
	p.Stations = append(p.Stations, reg2)
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{W - 250, workshopRow0 + 40, 70, 70}
	trash.Zone = Rect{W - 270, workshopRow0, 110, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	cmd.Body = Rect{AnimHallX0 + 40, 1300, 180, 60}
	cmd.Zone = Rect{AnimHallX0 + 30, 1372, 200, 96}
	p.Stations = append(p.Stations, cmd)

	// les achats, de 5 000 à 500 000 (avant le coefficient du lieu)
	n := len(animUnlocks)
	for i, id := range animUnlocks {
		cost := niceRound(5000 * math.Pow(100, float64(i)/float64(n-1)))
		u := &Unlock{ID: id, Cost: cost}
		s := p.Station(id)
		switch {
		case strings.HasPrefix(id, "acc_"):
			c := s.Body.C()
			u.Name = s.Name
			u.Zone = Rect{c.X - 90, s.Body.Y + s.Body.H + 8, 180, 80}
			u.Hint = tr.F("Le camion de l'animalerie l'achète à {lieu} et le revend ici trois fois son prix.", "lieu", placeName(g.SourceOf(s.Item)))
			need := ""
			for _, q := range []string{"mode", "sylvi"} {
				if g.SourceOf(s.Item) == q {
					st := ""
					for _, x := range g.Place(q).Stations {
						if x.Item == s.Item && x.Kind == Machine {
							st = x.Unlock
						}
					}
					need = q + ":" + st
				}
			}
			if need != "" {
				u.Requires = func() bool { return g.needsMet(need) }
				u.Locked, u.Need = needsText(need), need
			}
		case strings.HasPrefix(id, "enclos_"):
			c := s.Body.C()
			u.Name = s.Name
			u.Zone = Rect{c.X - 90, c.Y - 55, 180, 110}
			u.Hint = "De nouveaux pensionnaires y arrivent tout seuls. Il faut un vendeur pour chaque enclos : il attrape l'animal et le tend au client dans sa boîte."
		default:
			var m animMachine
			for _, x := range animMachines {
				if x.id == id {
					m = x
				}
			}
			c := s.Body.C()
			u.Name = m.name
			u.Zone = Rect{c.X - 90, c.Y - 65, 180, 130}
			u.Hint = m.hint
			if need := m.needs; need != "" {
				u.Requires = func() bool { return g.needsMet(need) }
				u.Locked, u.Need = needsText(need), need
			}
		}
		p.Unlocks = append(p.Unlocks, u)
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// les améliorations
	k := p.key
	var staff, sellers []float64
	for i := range animMachines {
		staff = append(staff, niceRound(2000*math.Pow(1.25, float64(i))))
	}
	for i := range AnimPets {
		sellers = append(sellers, niceRound(2500*math.Pow(1.3, float64(i))))
	}
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière des animaux", Max: 1, Costs: []float64{9000}, Desc: func(int) string { return "Elle encaisse à ta place." }},
		{Key: k("caissiere_acc"), Name: "Caissière des accessoires", Max: 1, Costs: []float64{9000}, Desc: func(int) string { return "Elle encaisse à ta place." }},
		{Key: k("ouvriers"), Name: "Ouvriers", Max: len(staff), Now: true, Costs: staff, // (un par machine)
			Desc: func(l int) string {
				return tr.F("Ils portent les ingrédients aux machines et garnissent les vitrines. Embauchés : {n}.", "n", itoa(l))
			}},
		{Key: k("vendeurs"), Name: "Vendeurs", Max: len(sellers), Costs: sellers, // (un par enclos)
			Desc: func(l int) string {
				return tr.F("Un vendeur par enclos : il attrape l'animal et le tend au client dans sa boîte. Embauchés : {n}.", "n", itoa(l))
			}},
		{Key: k("etals"), Name: "Vitrines plus grandes", Max: 6, Base: 7000, Mult: 2.3, Desc: func(l int) string {
			return tr.F("Chaque vitrine et chaque rayon contient {n} produits.", "n", itoa(shelfN(12, l)))
		}},
		{Key: k("entrepot"), Name: "Entrepôt", Max: 12, Base: 5000, Mult: 1.6, Desc: func(l int) string {
			return tr.F("Chaque palette de la réserve contient {n} produits.", "n", itoa(PalletMax(p.ID, l)))
		}},
		{Key: k("camion"), Name: "Camion plus grand", Max: 8, Base: 6000, Mult: 1.9, Desc: func(l int) string {
			return tr.F("À chaque tournée, le camion rapporte jusqu'à {n} produits de chaque sorte.", "n", itoa(AnimTruckCap(l)))
		}},
		{Key: k("enclos"), Name: "Enclos plus grands", Max: 6, Base: 8000, Mult: 2.2, Desc: func(l int) string {
			return tr.F("Chaque enclos accueille {n} animaux.", "n", itoa(AnimPetMax(l)))
		}},
	}
	shelvesTo100(p.ups[4])
	spot := func(id, label string, z Rect, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: done})
	}
	spot("caissiere", "Caissière", Rect{40, 960, 145, 130}, func(int) string { return "Caissière embauchée !" })
	spot("caissiere_acc", "Caissière", Rect{AnimAccRegX - 100, 960, 145, 130}, func(int) string { return "Caissière embauchée !" })
	spot("etals", "Vitrines +", Rect{40, 1105, 130, 120}, func(l int) string { return "Vitrines agrandies : niveau " + itoa(l) + " !" })
	spot("entrepot", "Entrepôt", Rect{AnimShopX0 - 120, 150, 130, 124}, func(l int) string {
		return "Entrepôt agrandi : " + itoa(PalletMax(p.ID, l)) + " par palette !"
	})
	spot("ouvriers", "Ouvriers", Rect{W - 420, 290, 140, 124}, func(l int) string { return "Nouvel employé : +1 !" })
	spot("vendeurs", "Vendeurs", Rect{AnimHallX1 - 330, 1290, 130, 124}, func(l int) string { return "Nouveau vendeur : +1 !" })
	spot("camion", "Camion +", Rect{W - 420, 150, 140, 124}, func(l int) string { return "Le camion grandit : niveau " + itoa(l) + " !" })
	spot("enclos", "Enclos +", Rect{AnimHallX1 - 190, 1290, 130, 124}, func(l int) string { return "Enclos agrandis : niveau " + itoa(l) + " !" })
	p.setupYard(-620)
	p.animSetupParking()
	p.spawnT = 1
	return p
}

// AnimTruckCap : les produits de chaque sorte que le camion rapporte en une tournée.
func AnimTruckCap(l int) int { return 8 + 4*l }

// AnimPetMax : les animaux d'un enclos.
func AnimPetMax(l int) int { return 3 + 2*l }

// animArriveT : le temps entre deux pensionnaires d'un enclos : 2 minutes (31/12, demande : « la vitesse d'arrivée
// d'un animal est lente, à moins de mettre des points marketing ») ; +2 % de vitesse par point du collège.
func (p *Place) animArriveT() float64 {
	return AnimArriveT / (1 + 2*p.ptsF("pts_arrivee"))
}

// AnimSellerOf : le vendeur de l'enclos k est-il là ? (les vendeurs prennent les enclos achetés, dans l'ordre)
func (p *Place) AnimSellerOf(k int) bool {
	n := p.g.Levels[p.key("vendeurs")]
	for j := 0; j <= k; j++ {
		if p.unlockDone(AnimEnclID(j)) {
			if j == k {
				return n > 0
			}
			n--
		}
	}
	return false
}

// AnimEnclStation : la station de l'enclos k.
func (p *Place) AnimEnclStation(k int) *Station { return p.Station(AnimEnclID(k)) }

// animEnclOf : l'enclos de cette station (-1 : ce n'en est pas un).
func animEnclOf(s *Station) int {
	if s == nil || !strings.HasPrefix(s.ID, "enclos_") {
		return -1
	}
	for k := range AnimPets {
		if s.ID == AnimEnclID(k) {
			return k
		}
	}
	return -1
}

// stepAnim : les pensionnaires qui arrivent, les vendeurs, le camion.
func (p *Place) stepAnim(dt float64, active bool) {
	a := p.Anim
	g := p.g
	pmax := AnimPetMax(g.Levels[p.key("enclos")])
	every := p.animArriveT()
	for k := range AnimPets {
		s := p.AnimEnclStation(k)
		if a.Catch[k] > 0 {
			a.Catch[k] -= dt
		}
		if !s.Built {
			continue
		}
		s.StockMax = pmax
		s.NoSale = !p.AnimSellerOf(k)
		if s.Stock >= pmax {
			a.Arrive[k] = 0
			continue
		}
		a.Arrive[k] += dt
		if a.Arrive[k] >= every {
			a.Arrive[k] = 0
			s.Stock++
			g.emit(Event{Kind: EvMade, Pos: s.Body.C(), It: s.Item})
		}
	}
	if a.Truck > 0 {
		a.Truck -= dt
	}
	a.TruckT -= dt
	if a.TruckT > 0 {
		return
	}
	a.TruckT = AnimTruckT / (1 + 3*p.ptsF("pts_livr_vit"))
	if p.robbed() || p.Burning() {
		return
	}
	capa := AnimTruckCap(g.Levels[p.key("camion")])
	got := false
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		switch {
		case s.Kind == Pallet:
			for n := 0; n < capa && s.Pile < s.PileMax; n++ {
				if !p.airBuy(s.Item) {
					break
				}
				s.Pile++
				got = true
			}
		case s.Kind == Shelf && strings.HasPrefix(s.ID, "acc_"):
			for n := 0; n < capa && s.Stock < s.StockMax; n++ {
				if !p.airBuy(s.Item) {
					break
				}
				s.Stock++
				got = true
			}
		}
	}
	if got {
		a.Truck = 6
	}
}

// animTake : (ai.go) un client est devant un rayon de l'animalerie ; vrai : il attend encore (le vendeur attrape
// l'animal ; 2 s).
func (p *Place) animTake(c *Customer, s *Station, dt float64) bool {
	k := animEnclOf(s)
	if k < 0 || s.Stock <= 0 || s.NoSale {
		return false
	}
	if c.Wait < 2 {
		c.Wait += dt
		p.Anim.Catch[k] = 0.5
		return true
	}
	return false
}

// animSold : (ai.go) un animal est parti avec son client.
func (p *Place) animSold(it Item) {
	if IsPet(it) {
		p.g.Levels["animalerie.vendus"]++
	}
}

// animResale : (ai.go) le prix de vente d'un produit : trois fois son prix pour un accessoire acheté en ville.
func (p *Place) animResale(it Item) float64 {
	if p.Anim != nil && isAnimAcc(it) {
		return AnimResale
	}
	return 1
}

// animSpawned : (ai.go) un client vient d'entrer : un animal à la fois.
func (p *Place) animSpawned(c *Customer) {
	for i := range c.Wants {
		w := &c.Wants[i]
		if !IsPet(w.It) || w.N <= 1 {
			continue
		}
		if s := p.shelfFor(w.It); s != nil && w.Booked > 1 {
			s.booked -= w.Booked - 1
			w.Booked = 1
		}
		w.N = 1
	}
}

// AnimShowcase : une animalerie toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les lieux qui la
// fournissent sont achetés et équipés de ce qu'il faut.
func (g *Game) AnimShowcase(n int) {
	p := g.Place("animalerie")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, id := range []string{"boucherie", "port", "huilerie", "sylvi", "exotique", "mine", "filature", "mode"} {
		g.Place(id).Owned = true
	}
	for _, u := range p.Unlocks {
		if u.Need != "" {
			for _, nd := range strings.Split(u.Need, ",") {
				id, st, _ := strings.Cut(nd, ":")
				if q := g.Place(id); q != nil && st != "" {
					q.UnlockNow(st)
				}
			}
		}
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
		if s.Kind == Shelf && (strings.HasPrefix(s.ID, "acc_") || strings.HasPrefix(s.ID, "enclos_")) {
			s.Stock = 4
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// WhoBirthday : la commande d'un animal et de ce qui va avec.
const WhoBirthday = "un papa pour l'anniversaire de sa fille"

// animPairs : un animal et ce qui va avec (les commandes d'anniversaire).
var animPairs = [][]Item{
	{PoissonRouge, NourPoisson}, {Hamster, Litiere}, {CochonInde, GranulesLapin}, {LapinNain, GranulesLapin},
	{Perruche, CageOiseaux, GrainesOiseaux}, {Canari, CageOiseaux, GrainesOiseaux}, {Chaton, ArbreChat, CroqChat},
	{Chiot, PanierChien, CroqChien},
}

// animOrder : un habitant commande à l'animalerie (même ce qu'elle ne fait pas encore) ; une fois sur trois, un
// animal et ce qui va avec, pour un anniversaire.
func (g *Game) animOrder() *Order {
	p := g.Place("animalerie")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("animalerie"), At: "animalerie", Left: orderTime, Total: orderTime, Fast: 60}
	if g.rng.Float64() < 1.0/3 {
		o.Who = WhoBirthday
		pr := animPairs[g.rng.Intn(len(animPairs))]
		o.Lines = append(o.Lines, OrderLine{It: pr[0], N: 1})
		for _, it := range pr[1:] {
			o.Lines = append(o.Lines, OrderLine{It: it, N: 1 + g.rng.Intn(2)})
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
			nb := 1 + g.rng.Intn(3)
			if IsPet(it) {
				nb = 1
			}
			o.Lines = append(o.Lines, OrderLine{It: it, N: nb})
		}
	}
	value := 0.0
	for _, l := range o.Lines {
		value += Items[l.It].Price * float64(l.N)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}
