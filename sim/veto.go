package sim

import (
	"math"
	"math/rand"
	"slices"
	"strings"

	"ville/tr"
)

// LA CLINIQUE VÉTÉRINAIRE (31/12, après l'animalerie). Ses réponses : un commerce ; des animaux de compagnie ;
// « Consultation et vaccins, Radio, échographie, bloc, Toilettage, Remèdes de la pharmacie » ; des malades « au
// hasard, en continu » ; « Un parcours selon le mal » ; le toilettage « Zone à part » ; les remèdes « Faits sur
// place » ; pas de commandes ; « Pour toiletter, il faut du savon et une serviette, qui seront livrés par camion. »
//
// Deux zones, chacune avec sa porte, son parking, sa salle d'attente et sa caisse :
//
//   la clinique (à gauche) : en haut, quatorze salles achetées une par une (six consultations, deux radios, deux
//            échographies, deux blocs opératoires, deux chenils de réveil), chacune avec son employé ; en bas,
//            l'accueil (la secrétaire encaisse), ses armoires de remèdes et sa salle d'attente, puis le
//            laboratoire : six machines (un ouvrier chacune) qui font les remèdes avec des produits de la ville
//            (herboristerie, pharmacie, ma ferme), achetés par le camion de la clinique. Chaque animal a un mal
//            (vaccin, puces, vers, peau, ventre, patte cassée, objet avalé, dents) et son parcours : consultation,
//            parfois radio, échographie, bloc et chenil ; il repart avec son remède, payé à l'accueil.
//   le toilettage (à droite) : douze postes (trois bains, trois séchages, trois tontes, trois coupes de griffes),
//            une toiletteuse chacun ; le savon (herboristerie) et les serviettes (filature) arrivent par camion.
//
// Un animal est toujours soigné (pas d'échec, comme à l'hôpital) ; une salle qui manque est sautée (pas payée).
// Les animaux ne mangent pas ici : pas de « Sélection génétique ». Voleurs, incendie (la marmite des pommades).

// les remèdes du laboratoire
const (
	VetVaccin = VetFirst + iota
	VetAntipuces
	VetVermifuge
	VetPommade
	VetDigestif
	VetAntidouleur
	vetEnd
)

// vetMachine : une machine du laboratoire.
type vetMachine struct {
	id, name string
	out      Item
	in       []Item
	t        float64
	needs    string
	hint     string
}

var vetMachines = []vetMachine{
	{"labo_vaccin", "Préparateur de vaccins", VetVaccin, []Item{Givrex}, 5, "pharma:paillasse_5", "Du Givrex de la pharmacie (contre la fièvre)."},
	{"labo_puces", "Mélangeur d'antipuces", VetAntipuces, []Item{HELavande, HEEucalyptus}, 5, "herbo:alambic_lavande,herbo:alambic_euca", "Des huiles essentielles de lavande et d'eucalyptus (herboristerie)."},
	{"labo_vers", "Presse à vermifuges", VetVermifuge, []Item{Thym, Miel}, 5, "herbo:thym,ferme:ruche", "Du thym de l'herboristerie et du miel de ma ferme."},
	{"labo_pommade", "Marmite des pommades", VetPommade, []Item{CremeSouci, CireAbeille}, 5.5, "herbo:creme_souci,ferme:stock_cire", "De la crème au souci (herboristerie) et de la cire d'abeille (ma ferme)."},
	{"labo_digestif", "Mélangeur digestif", VetDigestif, []Item{Ambrazol, Camomille}, 5.5, "pharma:paillasse_8,herbo:camomille", "De l'Ambrazol de la pharmacie et de la camomille de l'herboristerie."},
	{"labo_douleur", "Préparateur d'antidouleurs", VetAntidouleur, []Item{Cimalgine, BaumeArnica}, 6, "pharma:paillasse_6,herbo:baume_arnica", "De la Cimalgine de la pharmacie et du baume à l'arnica de l'herboristerie."},
}

// VetMeds : les remèdes, dans l'ordre des machines.
var VetMeds = []Item{VetVaccin, VetAntipuces, VetVermifuge, VetPommade, VetDigestif, VetAntidouleur}

// VetInputs : les palettes de la réserve du laboratoire (sans doublon).
var VetInputs = func() []Item {
	var out []Item
	for _, m := range vetMachines {
		for _, in := range m.in {
			if !slices.Contains(out, in) {
				out = append(out, in)
			}
		}
	}
	return out
}()

// le toilettage : le savon (herboristerie) pour les bains, les serviettes (filature) pour le séchage
const (
	VetSoap  = SavonArgan
	VetTowel = Serviette
)

// les prix : toute équipée, la clinique rapporte à peu près deux fois l'animalerie (TestVeto)
const (
	VetActBase = 1.35e12 // une consultation
	VetMedBase = 8.0e11  // le premier remède (+12 % de l'un au suivant)
)

func init() {
	if vetEnd != CirqFirst {
		panic("veto.go : CirqFirst à mettre à jour (items.go)")
	}
	names := []string{"Vaccin pour animaux", "Antipuces", "Vermifuge", "Pommade pour animaux", "Pansement digestif", "Antidouleur pour animaux"}
	for k, it := range VetMeds {
		Items[it] = ItemInfo{names[k], niceRound(VetMedBase * math.Pow(1.12, float64(k)))}
	}
	hotIDs["veto"] = []string{"labo_pommade"} // (la marmite des pommades)
}

// ---------------------------------------------------------------- les salles et les postes

// les sortes de salles (la clinique) et de postes (le toilettage)
const (
	VkConsult = iota
	VkRadio
	VkEcho
	VkBloc
	VkChenil
	VkBain
	VkSechage
	VkTonte
	VkGriffes
	vkN
)

// VetKinds : le nom, l'achat, l'employé, la durée (s), ce que paie le client (× VetActBase), la place.
var VetKinds = [vkN]struct {
	Name, Short, ID, Staff string
	T, Pay                 float64
	Cap                    int
}{
	{"Salle de consultation", "Consultation", "consult", "veterinaires", 8, 1, 1},
	{"Salle de radio", "Radio", "radio", "radiologues", 10, 1.5, 1},
	{"Salle d'échographie", "Échographie", "echo", "echographistes", 10, 1.5, 1},
	{"Bloc opératoire", "Opération", "bloc", "chirurgiens", 25, 4, 1},
	{"Chenil de réveil", "Réveil", "chenil", "soigneurs", 20, 1, 3},
	{"Bain", "Bain", "bain", "toiletteuses", 10, 0.8, 1},
	{"Séchage", "Séchage", "sechage", "toiletteuses", 8, 0.6, 1},
	{"Tonte", "Tonte", "tonte", "toiletteuses", 12, 1, 1},
	{"Coupe des griffes", "Griffes", "griffes", "toiletteuses", 6, 0.5, 1},
}

// VetRoom : une salle de la clinique ou un poste du toilettage.
type VetRoom struct {
	Kind, N int // sa sorte, son numéro (0, 1…)
	ID      string
	R       Rect
	Zone    int // 1 : la clinique ; 2 : le toilettage
}

// Géométrie
const (
	VetW       = 8100.0
	VetRoomY   = 170.0
	VetRoomW   = 300.0
	VetRoomH   = 300.0
	VetLaneY   = 560.0  // le couloir de la clinique, sous les salles
	VetAisle1  = 1840.0 // l'allée de la clinique (entre l'accueil et le laboratoire)
	VetLabX0   = 1950.0
	VetMacY    = 940.0
	VetPalY    = 700.0
	VetArmY    = 700.0
	VetWallX   = 4900.0 // la cloison entre la clinique et le toilettage
	VetGroomX0 = 5150.0
	VetAisle2  = 5050.0
	VetDoor1   = 1250.0
	VetDoor2   = 6900.0
	VetQueueN  = 6
	VetTruckT  = 20.0
	VetPatient = 240.0 // secondes d'attente avant de repartir fâché
)

// VetRooms : les quatorze salles de la clinique (de gauche à droite), puis les douze postes du toilettage.
var VetRooms = func() []VetRoom {
	var rs []VetRoom
	i := 0
	for k, n := range []int{6, 2, 2, 2, 2} {
		for j := 0; j < n; j++ {
			x := 170 + float64(i)*330
			rs = append(rs, VetRoom{Kind: k, N: j, ID: VetKinds[k].ID + "_" + itoa(j+1), R: Rect{x, VetRoomY, VetRoomW, VetRoomH}, Zone: 1})
			i++
		}
	}
	for j := 0; j < 12; j++ {
		k := VkBain + j/3
		c, row := j%6, j/6
		x := VetGroomX0 + float64(c)*440
		y := 180 + float64(row)*460
		rs = append(rs, VetRoom{Kind: k, N: j % 3, ID: VetKinds[k].ID + "_" + itoa(j%3+1), R: Rect{x, y, 300, 260}, Zone: 2})
	}
	return rs
}()

// VetLane : le passage devant la salle (là où l'on y entre).
func VetLane(r VetRoom) float64 {
	if r.Zone == 1 {
		return VetLaneY
	}
	return r.R.Y + r.R.H + 60
}

// VetRoomDoor : l'entrée de la salle (sur le passage) ; VetRoomStand : où se tient le client (n° i, au chenil) ;
// VetRoomStaff : où se tient l'employé ; VetRoomTable : la table de l'animal.
func VetRoomDoor(r VetRoom) V { return V{r.R.X + 90, VetLane(r)} }
func VetRoomStand(r VetRoom, i int) V {
	return V{r.R.X + 70 + float64(i)*80, r.R.Y + r.R.H - 70}
}
func VetRoomStaff(r VetRoom) V { return V{r.R.X + r.R.W - 60, r.R.Y + 110} }
func VetRoomTable(r VetRoom) V { return V{r.R.X + r.R.W/2 + 10, r.R.Y + r.R.H/2 - 10} }

// VetStaffZone : où le joueur se tient pour remplacer l'employé de la salle.
func VetStaffZone(r VetRoom) Rect { return Rect{r.R.X + r.R.W - 130, r.R.Y + 40, 120, 150} }

// VetChair : la chaise n° i de la salle d'attente de la zone z ; VetChairs : combien.
func VetChair(z, i int) V {
	if z == 2 {
		return V{5650 + float64(i%7)*150, 1080 + float64(i/7)*160}
	}
	return V{900 + float64(i%6)*140, 1000 + float64(i/6)*130}
}
func VetChairs(z int) int {
	if z == 2 {
		return 14
	}
	return 18
}

// VetDesk : le comptoir de la caisse de la zone z ; VetQueue : la place n° j de sa file (0 : celui qui paie).
func VetDesk(z int) Rect {
	if z == 2 {
		return Rect{7350, 1040, 320, 66}
	}
	return Rect{250, 1040, 320, 66}
}
func VetQueue(z, j int) V { d := VetDesk(z); return V{d.C().X, d.Y + d.H + 70 + float64(j)*55} }

// VetDoorX : la porte de la zone z ; VetInside : juste derrière.
func VetDoorX(z int) float64 {
	if z == 2 {
		return VetDoor2
	}
	return VetDoor1
}
func VetInside(z int) V { return V{VetDoorX(z), 1440} }

// vetAisle : l'allée de la zone z.
func vetAisle(z int) float64 {
	if z == 2 {
		return VetAisle2
	}
	return VetAisle1
}

// VetMacX : le bord gauche de la machine n° k du laboratoire ; VetPalX : la palette n° j au-dessus d'elle.
func VetMacX(k int) float64 { return VetLabX0 + 50 + float64(k)*460 }
func VetPalX(it Item) float64 {
	for k, m := range vetMachines {
		for j, in := range m.in {
			if in == it {
				return VetMacX(k) + float64(j)*190
			}
		}
	}
	return VetLabX0
}

// VetArmX : le bord gauche de l'armoire n° k (derrière l'accueil).
func VetArmX(k int) float64 { return 200 + float64(k)*250 }

// VetSupplyX : la palette n° j du toilettage (savon, serviettes).
func VetSupplyX(j int) float64 { return VetGroomX0 + float64(j)*200 }

// les maux : leur nom, leur parcours, leur remède (-1 : aucun), leur fréquence
var VetMaux = []struct {
	Name  string
	Steps []int
	Med   int
	W     float64
}{
	{"Vaccin", []int{VkConsult}, 0, 3},
	{"Puces", []int{VkConsult}, 1, 2},
	{"Vers", []int{VkConsult}, 2, 2},
	{"Maladie de peau", []int{VkConsult}, 3, 1.5},
	{"Mal au ventre", []int{VkConsult, VkEcho}, 4, 1.5},
	{"Patte cassée", []int{VkConsult, VkRadio, VkBloc, VkChenil}, 5, 1},
	{"Objet avalé", []int{VkConsult, VkRadio, VkBloc, VkChenil}, 5, 0.8},
	{"Dents", []int{VkConsult, VkBloc, VkChenil}, 5, 1},
}

// VetPets : les animaux des clients (ceux de l'animalerie) ; au toilettage, des chiens, des chats et des lapins.
var VetPets = []Item{Chiot, Chaton, LapinNain, CochonInde, Hamster, Perruche, Tortue}

// vetUnlocks : les achats, dans l'ordre (rien n'est offert).
var vetUnlocks = []string{"consult_1", "labo_vaccin", "bain_1", "consult_2", "labo_puces", "sechage_1", "radio_1", "labo_vers",
	"tonte_1", "bloc_1", "chenil_1", "labo_pommade", "griffes_1", "echo_1", "labo_digestif", "consult_3", "bain_2", "labo_douleur",
	"radio_2", "sechage_2", "consult_4", "bloc_2", "tonte_2", "echo_2", "chenil_2", "griffes_2", "consult_5", "bain_3", "sechage_3",
	"consult_6", "tonte_3", "griffes_3"}

// ---------------------------------------------------------------- l'état

// Veto : ce qui vit à la clinique.
type Veto struct {
	Clients []*VetClient
	Occ     [][]*VetClient // les clients de chaque salle
	Queues  [2][]*VetClient
	Work    []float64 // (dessin) la salle travaille
	spawnT  [2]float64
	TruckT  float64
	Truck   float64 // (dessin) le camion décharge
}

// états d'un client
const (
	vcCar = iota
	vcWalk
	vcSeat
	vcRoom
	vcQueue
	vcLeave
	vcGone
)

// VetClient : un habitant et son animal.
type VetClient struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	Look      int
	Pet       Item
	Zone      int
	Mal       int   // (la clinique) son mal
	Steps     []int // les salles ou les postes, dans l'ordre
	Idx       int
	State     int
	next      int
	Room      int // la salle où il est (-1 : aucune)
	Slot      int // sa place dans la salle (le chenil : trois cages)
	Chair     int
	T         float64
	wait      float64
	Bill      float64
	Missed    int
	Angry     bool
	Groomed   bool // (dessin) l'animal sort du bain
	path      []V
	veh       *Vehicle
}

// Visible : hors de sa voiture.
func (c *VetClient) Visible() bool { return c.State != vcCar && c.State != vcGone }

// Seated : il est assis dans la salle d'attente (dessin).
func (c *VetClient) Seated() bool { return c.State == vcSeat && len(c.path) == 0 }

// InRoom : il est dans sa salle (dessin : l'animal est sur la table).
func (c *VetClient) InRoom() bool { return c.State == vcRoom && len(c.path) == 0 }

// ---------------------------------------------------------------- construction

func newVeto(g *Game) *Place {
	W := VetW
	p := &Place{ID: "veto", Name: "La clinique vétérinaire", W: W, H: 1800, g: g, rng: rand.New(rand.NewSource(271)),
		Rep: 3, Price: 1, SellMult: 1, RepGain: 0.02}
	v := &Veto{TruckT: 3, spawnT: [2]float64{2, 4}}
	v.Occ = make([][]*VetClient, len(VetRooms))
	v.Work = make([]float64, len(VetRooms))
	p.Vet = v
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Gate = V{VetDoor1, roadY + 40}
	p.Inside = VetInside(1)
	p.RestSpot = V{VetLabX0 + 200, 1300}
	off := Rect{-1000, -1000, 0, 0}

	// la réserve du laboratoire
	for _, it := range VetInputs {
		x := VetPalX(it)
		unl := ""
		for _, m := range vetMachines {
			if slices.Contains(m.in, it) && unl == "" {
				unl = m.id
			}
		}
		s := &Station{ID: "palette_" + itoa(int(it)), Name: tr.F("Palette : {p}", "p", lowerFirst(Items[it].Name)), Kind: Pallet, Item: it, PileMax: 40, Unlock: unl}
		s.Body = Rect{x, VetPalY, 160, 90}
		s.Zone = Rect{x - 5, VetPalY + 100, 170, 80}
		p.Stations = append(p.Stations, s)
	}
	// les machines, et les armoires de l'accueil
	for k, m := range vetMachines {
		x := VetMacX(k)
		mw := 260.0 + 70*float64(max(0, len(m.in)-1))
		s := &Station{ID: m.id, Name: m.name, Kind: Machine, Item: m.out, Inputs: m.in, Time: m.t, PileMax: 12, BufMax: 10, Unlock: m.id}
		s.Body = Rect{x, VetMacY, mw, 150}
		s.Zone = Rect{x - 10, VetMacY + 168, mw - 130, 90}
		s.OutZone = Rect{x + mw - 120, VetMacY + 168, 130, 90}
		p.Stations = append(p.Stations, s)
		ax := VetArmX(k)
		a := &Station{ID: "armoire_" + itoa(k+1), Name: tr.F("Armoire : {p}", "p", lowerFirst(Items[m.out].Name)), Kind: Shelf, Item: m.out, StockMax: 12, Unlock: m.id, NoSale: true}
		a.Body = Rect{ax, VetArmY, 200, 70}
		a.Zone = Rect{ax + 5, VetArmY + 85, 190, 80}
		a.Spot = V{ax + 100, VetArmY + 120}
		p.Stations = append(p.Stations, a)
	}
	// les fournitures du toilettage (le camion les apporte)
	for j, it := range []Item{VetSoap, VetTowel} {
		x := VetSupplyX(j)
		unl := []string{"bain_1", "sechage_1"}[j]
		s := &Station{ID: "palette_" + itoa(int(it)), Name: tr.F("Réserve : {p}", "p", lowerFirst(Items[it].Name)), Kind: Pallet, Item: it, PileMax: 40, Unlock: unl}
		s.Body = Rect{x, 1050, 160, 90}
		s.Zone = off
		p.Stations = append(p.Stations, s)
	}
	for z := 1; z <= 2; z++ {
		d := VetDesk(z)
		id, key, name := "caisse", "secretaire", "Accueil de la clinique"
		if z == 2 {
			id, key, name = "caisse_toil", "caissiere_toil", "Caisse du toilettage"
		}
		r := &Station{ID: id, Name: name, Kind: Register, HireKey: key, Body: d}
		r.Spot = V{d.C().X, d.Y - 45}
		r.Zone = Rect{d.C().X - 70, d.Y - 115, 140, 96}
		r.QueueHead = VetQueue(z, 0)
		p.Stations = append(p.Stations, r)
	}
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{4700, 1300, 70, 70}
	trash.Zone = Rect{4680, 1260, 110, 150}
	p.Stations = append(p.Stations, trash)

	// les achats, de 5 000 à 500 000 (avant le coefficient du lieu)
	n := len(vetUnlocks)
	for i, id := range vetUnlocks {
		cost := niceRound(5000 * math.Pow(100, float64(i)/float64(n-1)))
		u := &Unlock{ID: id, Cost: cost}
		if r := vetRoomByID(id); r >= 0 {
			rm := VetRooms[r]
			kd := VetKinds[rm.Kind]
			u.Name = kd.Name + " n° " + itoa(rm.N+1) // (traduit grâce au modèle « {nom} n° {n} » d'en.txt)
			u.Zone = Rect{rm.R.X + 60, rm.R.Y + 80, 180, 120}
			u.Hint = vetRoomHint(rm.Kind)
			switch rm.Kind {
			case VkBain:
				u.Requires = func() bool { return g.needsMet("herbo:savonnerie") }
				u.Locked, u.Need = needsText("herbo:savonnerie"), "herbo:savonnerie"
			case VkSechage:
				u.Requires = func() bool { return g.needsMet("filature:serviettes") }
				u.Locked, u.Need = needsText("filature:serviettes"), "filature:serviettes"
			}
		} else {
			var m vetMachine
			for _, x := range vetMachines {
				if x.id == id {
					m = x
				}
			}
			s := p.Station(id)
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
	costs := func(n int, base, mult float64) []float64 {
		var out []float64
		for i := 0; i < n; i++ {
			out = append(out, niceRound(base*math.Pow(mult, float64(i))))
		}
		return out
	}
	p.ups = []*Upgrade{
		{Key: k("secretaire"), Name: "Secrétaire", Max: 1, Costs: []float64{9000}, Desc: func(int) string { return "Elle accueille les clients et encaisse les soins et les remèdes." }},
		{Key: k("caissiere_toil"), Name: "Caissière du toilettage", Max: 1, Costs: []float64{9000}, Desc: func(int) string { return "Elle encaisse à ta place." }},
		{Key: k("ouvriers"), Name: "Ouvriers", Max: len(vetMachines), Now: true, Costs: costs(len(vetMachines), 2000, 1.25),
			Desc: func(l int) string {
				return tr.F("Ils portent les ingrédients aux machines du laboratoire et rangent les remèdes dans les armoires. Embauchés : {n}.", "n", itoa(l))
			}},
		{Key: k("veterinaires"), Name: "Vétérinaires", Max: 6, Costs: costs(6, 3000, 1.35), Desc: func(l int) string {
			return tr.F("Un vétérinaire par salle de consultation. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("radiologues"), Name: "Manipulateurs radio", Max: 2, Costs: costs(2, 5000, 1.6), Desc: func(l int) string {
			return tr.F("Un par salle de radio. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("echographistes"), Name: "Échographistes", Max: 2, Costs: costs(2, 6000, 1.6), Desc: func(l int) string {
			return tr.F("Un par salle d'échographie. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("chirurgiens"), Name: "Chirurgiens", Max: 2, Costs: costs(2, 8000, 1.6), Desc: func(l int) string {
			return tr.F("Un par bloc opératoire. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("soigneurs"), Name: "Soigneurs", Max: 2, Costs: costs(2, 5000, 1.6), Desc: func(l int) string {
			return tr.F("Un par chenil de réveil : il veille les animaux qui se réveillent. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("toiletteuses"), Name: "Toiletteuses", Max: 12, Costs: costs(12, 2500, 1.25), Desc: func(l int) string {
			return tr.F("Une par poste de toilettage. Embauchées : {n}.", "n", itoa(l))
		}},
		{Key: k("etals"), Name: "Armoires plus grandes", Max: 6, Base: 7000, Mult: 2.3, Desc: func(l int) string {
			return tr.F("Chaque armoire contient {n} remèdes.", "n", itoa(shelfN(12, l)))
		}},
		{Key: k("entrepot"), Name: "Entrepôt", Max: 12, Base: 5000, Mult: 1.6, Desc: func(l int) string {
			return tr.F("Chaque palette de la réserve contient {n} produits.", "n", itoa(PalletMax(p.ID, l)))
		}},
		{Key: k("camion"), Name: "Camion plus grand", Max: 8, Base: 6000, Mult: 1.9, Desc: func(l int) string {
			return tr.F("À chaque tournée, le camion rapporte jusqu'à {n} produits de chaque sorte.", "n", itoa(AnimTruckCap(l)))
		}},
	}
	shelvesTo100(p.ups[9])
	spot := func(id, label string, z Rect, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: done})
	}
	hired := func(int) string { return "Nouvel employé : +1 !" }
	spot("secretaire", "Secrétaire", Rect{620, 940, 145, 130}, func(int) string { return "Secrétaire embauchée !" })
	spot("caissiere_toil", "Caissière", Rect{7150, 940, 145, 130}, func(int) string { return "Caissière embauchée !" })
	spot("ouvriers", "Ouvriers", Rect{4700, 940, 140, 124}, hired)
	spot("entrepot", "Entrepôt", Rect{4700, VetPalY, 140, 124}, func(l int) string {
		return tr.F("Entrepôt agrandi : {n} par palette !", "n", itoa(PalletMax(p.ID, l)))
	})
	spot("camion", "Camion +", Rect{4700, 1120, 140, 124}, func(l int) string { return "Le camion grandit : niveau " + itoa(l) + " !" })
	spot("etals", "Armoires +", Rect{160, 1370, 130, 120}, func(l int) string { return "Armoires agrandies : niveau " + itoa(l) + " !" })
	for _, kd := range []int{VkConsult, VkRadio, VkEcho, VkBloc, VkChenil} {
		r := VetRooms[vetFirstRoom(kd)]
		spot(VetKinds[kd].Staff, tr.T(vetStaffLabel(kd)), Rect{r.R.X + 150, VetLaneY - 60, 140, 120}, hired)
	}
	spot("toiletteuses", "Toiletteuses", Rect{7800, 300, 140, 124}, hired)
	p.setupYard(-620)
	p.vetSetupParking()
	return p
}

// vetStaffLabel : le nom court de l'employé d'une sorte de salle.
func vetStaffLabel(k int) string {
	return []string{"Vétérinaire", "Radio", "Échographie", "Chirurgien", "Soigneur", "Toiletteuse", "Toiletteuse", "Toiletteuse", "Toiletteuse"}[k]
}

// vetRoomHint : l'aide de l'achat d'une salle.
func vetRoomHint(k int) string {
	switch k {
	case VkConsult:
		return "Chaque animal commence par une consultation. Il faut un vétérinaire par salle."
	case VkRadio:
		return "Les pattes cassées et les objets avalés passent à la radio. Il faut un manipulateur radio."
	case VkEcho:
		return "Les maux de ventre passent à l'échographie. Il faut un échographiste."
	case VkBloc:
		return "Les pattes cassées, les objets avalés et les dents s'opèrent au bloc. Il faut un chirurgien."
	case VkChenil:
		return "Après le bloc, l'animal se réveille au chenil (trois cages). Il faut un soigneur."
	case VkBain:
		return "Le bain, au savon de l'herboristerie (livré par le camion). Il faut une toiletteuse."
	case VkSechage:
		return "Le séchage, avec une serviette de la filature (livrée par le camion). Il faut une toiletteuse."
	case VkTonte:
		return "La tonte. Il faut une toiletteuse."
	}
	return "La coupe des griffes. Il faut une toiletteuse."
}

// vetRoomByID : la salle de cet achat (-1 : ce n'en est pas une).
func vetRoomByID(id string) int {
	for i, r := range VetRooms {
		if r.ID == id {
			return i
		}
	}
	return -1
}

// vetFirstRoom : la première salle de cette sorte.
func vetFirstRoom(k int) int {
	for i, r := range VetRooms {
		if r.Kind == k {
			return i
		}
	}
	return -1
}

// vetParkBlocks : un parking devant chaque porte.
func vetParkBlocks() []ParkBlock {
	var out []ParkBlock
	for z := 1; z <= 2; z++ {
		gx := VetDoorX(z)
		out = append(out, ParkBlock{gx - 760, gx + 760, gx})
	}
	return out
}

// vetSetupParking : les places des deux parkings.
func (p *Place) vetSetupParking() {
	p.H = ParkH
	for _, b := range vetParkBlocks() {
		for x := b.X0 + 140; x <= b.X1-130; x += 80 {
			if math.Abs(x-b.Gx) < 80 {
				continue
			}
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}}, &PSpot{Pos: V{x, ParkRow2}})
		}
	}
}

// ---------------------------------------------------------------- les employés

// VetBuilt : la salle i est-elle achetée ?
func (p *Place) VetBuilt(i int) bool { return p.unlockDone(VetRooms[i].ID) }

// VetHired : la salle i a-t-elle son employé ? (les employés prennent les salles achetées, dans l'ordre)
func (p *Place) VetHired(i int) bool {
	key := VetKinds[VetRooms[i].Kind].Staff
	n := p.g.Levels[p.key(key)]
	for j := 0; j <= i; j++ {
		if VetKinds[VetRooms[j].Kind].Staff == key && p.VetBuilt(j) {
			if j == i {
				return n > 0
			}
			n--
		}
	}
	return false
}

// vetStaffed : quelqu'un y travaille (son employé, ou le joueur à sa place).
func (p *Place) vetStaffed(i int) bool {
	if p.VetHired(i) {
		return true
	}
	g := p.g
	return g.Cur == p && g.Player != nil && VetStaffZone(VetRooms[i]).Has(g.Player.Pos)
}

// vetBuiltCount : les salles achetées dont s'occupe cet employé.
func (p *Place) vetBuiltCount(staff string) int {
	n := 0
	for i, r := range VetRooms {
		if VetKinds[r.Kind].Staff == staff && p.VetBuilt(i) {
			n++
		}
	}
	return n
}

// vetSpotVisible : un employé par salle achetée ; le laboratoire une fois une machine achetée.
func (p *Place) vetSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	l := p.g.Levels[u.Key]
	macs := 0
	for _, m := range vetMachines {
		if p.unlockDone(m.id) {
			macs++
		}
	}
	switch sp.ID {
	case "secretaire":
		return true
	case "caissiere_toil":
		return p.vetBuiltCount("toiletteuses") > 0
	case "ouvriers":
		return l < macs
	case "etals", "entrepot":
		return macs > 0
	case "camion":
		return false // (31/12 : tout arrive par les quais des fournisseurs ; le camion de la clinique ne sert plus)
	}
	return l < p.vetBuiltCount(sp.ID)
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) vetSpeed() float64    { return 1 + 3*p.ptsF("pts_soin_vit") }
func (p *Place) vetPayT() float64     { return 1.5 / (1 + 2*p.ptsF("pts_caisse")) }
func (p *Place) vetPatience() float64 { return VetPatient * (1 + p.ptsF("pts_patience")) }

// vetOpen : la zone z peut-elle recevoir des clients ?
func (p *Place) vetOpen(z int) bool {
	for i, r := range VetRooms {
		if r.Zone == z && p.VetBuilt(i) && (z == 2 || r.Kind == VkConsult) {
			return true
		}
	}
	return false
}

// vetMaxClients : la zone reçoit au plus 2 clients, plus 2 par salle achetée (sans dépasser ses chaises).
func (p *Place) vetMaxClients(z int) int {
	n := 2
	for i, r := range VetRooms {
		if r.Zone == z && p.VetBuilt(i) {
			n += 2
		}
	}
	return min(n, VetChairs(z))
}

func (p *Place) stepVeto(dt float64, active bool) {
	v := p.Vet
	if !p.Owned {
		return
	}
	stop := p.robbed() || p.Burning()
	if stop {
		p.vetFlee() // (des voleurs, le feu : tout le monde s'en va)
	}
	for z := 1; z <= 2; z++ {
		v.spawnT[z-1] -= dt
		if v.spawnT[z-1] > 0 || stop || !p.vetOpen(z) {
			continue
		}
		v.spawnT[z-1] = (4 + 4*p.rand()) / p.RepFactor()
		n := 0
		for _, c := range v.Clients {
			if c.Zone == z {
				n++
			}
		}
		if n < p.vetMaxClients(z) {
			p.vetSpawn(z)
		}
	}
	for i := range v.Work {
		v.Work[i] = math.Max(0, v.Work[i]-dt)
	}
	for _, c := range v.Clients {
		p.vetClientStep(c, dt)
	}
	alive := v.Clients[:0]
	for _, c := range v.Clients {
		if c.State != vcGone {
			alive = append(alive, c)
		}
	}
	v.Clients = alive
	p.vetTruck(dt)
}

// vetTruck : le camion de la clinique achète en ville les ingrédients du laboratoire, le savon et les serviettes.
func (p *Place) vetTruck(dt float64) {
	v := p.Vet
	if v.Truck > 0 {
		v.Truck -= dt
	}
	v.TruckT -= dt
	if v.TruckT > 0 {
		return
	}
	v.TruckT = VetTruckT / (1 + 3*p.ptsF("pts_livr_vit"))
	if p.robbed() || p.Burning() {
		return
	}
	capa := AnimTruckCap(p.g.Levels[p.key("camion")])
	got := false
	for _, s := range p.Stations {
		if !s.Built || s.Kind != Pallet {
			continue
		}
		if sup := p.g.AirSupplier(s.Item); sup == "herbo" || sup == "pharma" || sup == "ferme" || sup == "filature" {
			continue // (31/12, demande : de l'herboristerie, de la pharmacie, de ma ferme et de la filature, par drones, quai et camion, comme partout)
		}
		for n := 0; n < capa && s.Pile < s.PileMax; n++ {
			if !p.airBuy(s.Item) {
				break
			}
			s.Pile++
			got = true
		}
	}
	if got {
		v.Truck = 6
	}
}

// vetSpawn : un habitant arrive en voiture, avec son animal, sur le parking de sa zone.
func (p *Place) vetSpawn(z int) {
	v := p.Vet
	b := vetParkBlocks()[z-1]
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used && !s.Bike && s.Pos.X >= b.X0 && s.Pos.X <= b.X1 {
			free = append(free, s)
		}
	}
	chair := p.vetFreeChair(z)
	if len(free) == 0 || chair < 0 {
		return
	}
	s := free[p.rng.Intn(len(free))]
	s.used = true
	look := p.rng.Intn(1 << 20)
	vh := &Vehicle{Kind: VCar, Look: look, Rider: true, spot: s, speed: 300}
	entry := b.X0 + 60
	if p.rng.Intn(2) == 0 {
		vh.Pos, vh.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		vh.Pos, vh.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	vh.path = append(vh.path, V{entry, ParkAisle}, V{s.Pos.X, ParkAisle}, s.Pos)
	vh.Dir = vh.path[0].Sub(vh.Pos).Norm()
	p.Vehicles = append(p.Vehicles, vh)
	c := &VetClient{Pos: s.Pos, Face: V{0, -1}, Look: look, Zone: z, State: vcCar, veh: vh, Room: -1, Chair: chair, Mal: -1}
	if z == 1 {
		tot := 0.0
		for _, m := range VetMaux {
			tot += m.W
		}
		r := p.rand() * tot
		for i, m := range VetMaux {
			if r -= m.W; r <= 0 || i == len(VetMaux)-1 {
				c.Mal = i
				break
			}
		}
		c.Steps = append([]int(nil), VetMaux[c.Mal].Steps...)
		c.Pet = VetPets[p.rng.Intn(len(VetPets))]
	} else {
		// 1 à 3 soins, dans l'ordre : bain, séchage, tonte, griffes
		ks := []int{VkBain, VkSechage, VkTonte, VkGriffes}
		n := 1 + p.rng.Intn(3)
		p.rng.Shuffle(len(ks), func(a, b int) { ks[a], ks[b] = ks[b], ks[a] })
		ks = ks[:n]
		slices.Sort(ks)
		c.Steps = ks
		c.Pet = []Item{Chiot, Chiot, Chaton, LapinNain}[p.rng.Intn(4)]
	}
	v.Clients = append(v.Clients, c)
}

// vetFreeChair : une chaise libre de la salle d'attente (-1 : toutes prises).
func (p *Place) vetFreeChair(z int) int {
	used := map[int]bool{}
	for _, c := range p.Vet.Clients {
		if c.Zone == z && c.Chair >= 0 {
			used[c.Chair] = true
		}
	}
	var free []int
	for i := 0; i < VetChairs(z); i++ {
		if !used[i] {
			free = append(free, i)
		}
	}
	if len(free) == 0 {
		return -1
	}
	return free[p.rng.Intn(len(free))]
}

// vetWalk : il avance sur son chemin ; vrai : arrivé.
func (p *Place) vetWalk(c *VetClient, dt float64) bool {
	c.Moving = false
	for len(c.path) > 0 {
		to := c.path[0]
		d := to.Sub(c.Pos)
		if d.Len() < 2 {
			c.Pos = to
			c.path = c.path[1:]
			continue
		}
		st := 160 * dt
		if st >= d.Len() {
			c.Pos = to
			c.path = c.path[1:]
		} else {
			c.Pos = c.Pos.Add(d.Norm().Mul(st))
		}
		c.Face = d.Norm()
		c.Moving = true
		c.WalkT += dt
		return false
	}
	return true
}

// vetRoute : d'un point de passage à un autre, par l'allée de la zone.
func (p *Place) vetRoute(z int, from, to V) []V {
	a := vetAisle(z)
	return []V{from, {a, from.Y}, {a, to.Y}, to}
}

// chairAcc : devant la chaise (où l'on passe).
func chairAcc(z, i int) V { ch := VetChair(z, i); return ch.Add(V{0, 62}) }

// vetGoChair : il retourne s'asseoir.
func (p *Place) vetGoChair(c *VetClient, from V) {
	c.path = append(p.vetRoute(c.Zone, from, chairAcc(c.Zone, c.Chair)), VetChair(c.Zone, c.Chair))
	c.State, c.next = vcWalk, vcSeat
}

// vetLeaveRoom : il libère sa salle.
func (p *Place) vetLeaveRoom(c *VetClient) {
	if c.Room < 0 {
		return
	}
	occ := p.Vet.Occ[c.Room][:0]
	for _, o := range p.Vet.Occ[c.Room] {
		if o != c {
			occ = append(occ, o)
		}
	}
	p.Vet.Occ[c.Room] = occ
	c.Room = -1
}

// vetFindRoom : une salle de cette sorte, achetée, avec quelqu'un pour y travailler, et de la place
// (-2 : aucune n'est achetée).
func (p *Place) vetFindRoom(c *VetClient, k int) int {
	any := false
	best := -1
	for i, r := range VetRooms {
		if r.Kind != k || r.Zone != c.Zone || !p.VetBuilt(i) {
			continue
		}
		any = true
		if len(p.Vet.Occ[i]) < VetKinds[k].Cap && p.vetStaffed(i) && (best < 0 || len(p.Vet.Occ[i]) < len(p.Vet.Occ[best])) {
			best = i
		}
	}
	if !any {
		return -2
	}
	return best
}

// vetFreeSlot : une place libre dans la salle (le chenil a trois cages).
func (p *Place) vetFreeSlot(i int) int {
	used := map[int]bool{}
	for _, o := range p.Vet.Occ[i] {
		used[o.Slot] = true
	}
	for s := 0; s < VetKinds[VetRooms[i].Kind].Cap; s++ {
		if !used[s] {
			return s
		}
	}
	return 0
}

// vetToDesk : il va payer à la caisse de sa zone.
func (p *Place) vetToDesk(c *VetClient, from V) {
	q := &p.Vet.Queues[c.Zone-1]
	j := len(*q)
	*q = append(*q, c)
	c.Chair = -1
	to := VetQueue(c.Zone, min(j, VetQueueN-1))
	c.path = p.vetRoute(c.Zone, from, to)
	c.State, c.next, c.wait = vcWalk, vcQueue, 0
}

// vetLeave : il repart vers sa voiture.
func (p *Place) vetLeave(c *VetClient) {
	p.vetLeaveRoom(c)
	q := p.Vet.Queues[c.Zone-1][:0]
	for _, o := range p.Vet.Queues[c.Zone-1] {
		if o != c {
			q = append(q, o)
		}
	}
	p.Vet.Queues[c.Zone-1] = q
	c.Chair = -1
	if c.State == vcCar || c.State == vcGone {
		return
	}
	from := c.Pos
	if c.Room >= 0 {
		from = VetRoomDoor(VetRooms[c.Room])
	}
	c.path = append(p.vetRoute(c.Zone, from, VetInside(c.Zone)), V{VetDoorX(c.Zone), roadY + 40})
	if c.veh != nil {
		c.path = append(c.path, p.walkToCar(c.veh.spot)[1:]...)
	}
	c.State = vcLeave
}

func (p *Place) vetClientStep(c *VetClient, dt float64) {
	v := p.Vet
	switch c.State {
	case vcCar:
		if c.veh != nil && c.veh.State == 1 {
			c.path = append(p.walkFromCar(c.veh.spot), VetInside(c.Zone))
			c.path = append(c.path, p.vetRoute(c.Zone, VetInside(c.Zone), chairAcc(c.Zone, c.Chair))...)
			c.path = append(c.path, VetChair(c.Zone, c.Chair))
			c.State, c.next = vcWalk, vcSeat
		}
	case vcWalk:
		if p.vetWalk(c, dt) {
			c.State = c.next
			c.T = 0
		}
	case vcSeat:
		c.Face = V{0, -1}
		for c.Idx < len(c.Steps) {
			k := c.Steps[c.Idx]
			i := p.vetFindRoom(c, k)
			if i == -2 { // (aucune salle de cette sorte : sautée, pas payée)
				c.Missed++
				c.Idx++
				continue
			}
			if i < 0 {
				break
			}
			if !p.vetSupplies(c, k) { // (plus de savon, plus de serviette : sauté)
				c.Missed++
				c.Idx++
				continue
			}
			r := VetRooms[i]
			c.Room, c.Slot = i, p.vetFreeSlot(i)
			v.Occ[i] = append(v.Occ[i], c)
			c.path = append(p.vetRoute(c.Zone, chairAcc(c.Zone, c.Chair), VetRoomDoor(r)), VetRoomStand(r, c.Slot))
			c.State, c.next, c.T = vcWalk, vcRoom, 0
			return
		}
		if c.Idx >= len(c.Steps) {
			p.vetToDesk(c, chairAcc(c.Zone, c.Chair))
			return
		}
		c.wait += dt
		if c.wait > p.vetPatience() { // personne pour le soigner : il va payer ce qu'on lui a fait, fâché
			c.Angry = true
			c.Missed += len(c.Steps) - c.Idx
			c.Idx = len(c.Steps)
			p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
			p.vetToDesk(c, chairAcc(c.Zone, c.Chair))
		}
	case vcRoom:
		c.Face = V{1, -0.3}.Norm()
		if c.Room < 0 {
			p.vetGoChair(c, c.Pos)
			return
		}
		if !p.vetStaffed(c.Room) {
			c.wait += dt
			return
		}
		k := VetRooms[c.Room].Kind
		c.T += dt * p.vetSpeed()
		v.Work[c.Room] = 0.3
		if c.T < VetKinds[k].T {
			return
		}
		c.Bill += VetKinds[k].Pay * VetActBase
		c.Idx++
		switch {
		case k == VkBloc:
			p.g.Levels["veto.operations"]++
		case k == VkBain:
			c.Groomed = true
		}
		door := VetRoomDoor(VetRooms[c.Room])
		p.vetLeaveRoom(c)
		c.wait = 0
		p.vetGoChair(c, door)
		c.path = append([]V{door}, c.path...)
	case vcQueue:
		q := v.Queues[c.Zone-1]
		j := slices.Index(q, c)
		if j < 0 {
			p.vetLeave(c)
			return
		}
		to := VetQueue(c.Zone, min(j, VetQueueN-1))
		if len(c.path) == 0 && c.Pos.Sub(to).Len() > 2 {
			c.path = []V{to}
		}
		if !p.vetWalk(c, dt) {
			return
		}
		c.Face = V{0, -1}
		reg := p.Station([]string{"caisse", "caisse_toil"}[c.Zone-1])
		if j == 0 && reg != nil && p.manned(reg) {
			c.T += dt
			if c.T >= p.vetPayT() {
				p.vetPay(c)
			}
			return
		}
		c.wait += dt
		if c.wait > p.vetPatience() { // personne à la caisse : il repart fâché, sans payer
			c.Angry = true
			p.reputation(-0.1)
			p.g.Stats.Angry++
			p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
			p.vetLeave(c)
		}
	case vcLeave:
		if p.vetWalk(c, dt) {
			c.State = vcGone
			if c.veh != nil {
				p.depart(c.veh)
			}
		}
	}
}

// vetSupplies : le bain prend un savon, le séchage une serviette (faux : il n'y en a plus).
func (p *Place) vetSupplies(c *VetClient, k int) bool {
	var it Item
	switch k {
	case VkBain:
		it = VetSoap
	case VkSechage:
		it = VetTowel
	default:
		return true
	}
	s := p.Station("palette_" + itoa(int(it)))
	if s == nil || s.Pile <= 0 {
		return false
	}
	s.Pile--
	return true
}

// vetPay : il paie les soins faits, et son remède s'il y en a dans l'armoire.
func (p *Place) vetPay(c *VetClient) {
	g := p.g
	if c.Zone == 1 && c.Mal >= 0 && !c.Angry {
		if m := VetMaux[c.Mal].Med; m >= 0 {
			a := p.Station("armoire_" + itoa(m+1))
			if a != nil && a.Built && a.Stock > 0 {
				a.Stock--
				c.Bill += Items[VetMeds[m]].Price
				g.emit(Event{Kind: EvTake, Pos: a.Spot, It: VetMeds[m]})
			} else {
				c.Missed++
			}
		}
	}
	if c.Bill > 0 {
		g.earn(c.Bill*g.priceMult(p)*p.SellMult, c.Pos.Add(V{Y: -80}), p.ID)
	}
	p.Served++
	if c.Missed == 0 && !c.Angry {
		p.reputation(p.RepGain)
		g.Stats.Happy++
		if c.Zone == 1 {
			g.Levels["veto.soignes"]++
		} else {
			g.Levels["veto.toilettes"]++
		}
	} else {
		c.Angry = true
		p.reputation(-0.05)
		g.Stats.Angry++
		g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
	}
	p.vetLeave(c)
}

// vetFlee : des voleurs (ou le feu) : les clients s'en vont sans payer.
func (p *Place) vetFlee() {
	for _, c := range p.Vet.Clients {
		if c.State != vcCar && c.State != vcLeave && c.State != vcGone {
			p.vetLeave(c)
		}
	}
}

// ---------------------------------------------------------------- points d'école

func (p *Place) vetPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x3 := func(n int) string { return pctVal(3 * n) }
	add("pts_soin_vit", "ouvrier", "Soins des animaux", "Soins : vitesse", "Les consultations, les examens, les opérations et le toilettage vont plus vite (+3 % par point).", x3)
	add("pts_mac_vit", "ouvrier", "Mécaniciens", "Machines : vitesse", "Les machines du laboratoire font les remèdes plus vite (+3 % par point).", x3)
	add("pts_mac_rent", "ouvrier", "Mécaniciens", "Machines : rentabilité", "Chaque fabrication peut être gratuite : elle ne consomme alors aucun ingrédient.", rentVal)
	add("pts_livr_vit", "ouvrier", "Mécaniciens", "Livraisons : vitesse", "Les camions des fournisseurs livrent la clinique plus souvent (+3 % par point).", x3)
	add("pts_ent_vit", "ouvrier", "Entraînement", "Vitesse de marche", "Les ouvriers du laboratoire marchent plus vite (+1 % par point).", pctVal)
	add("pts_caisse", "ouvrier", "Caisses", "Encaissement", "La secrétaire et la caissière encaissent plus vite (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	add("pts_patience", "marketing", "Clients", "Patience", "Les clients attendent plus longtemps leur tour (+1 % par point).", pctVal)
	add("pts_fidele", "marketing", "Clients fidèles", "Absences", "Tes gains pendant ton absence augmentent (+1 % par point, moyenne de tes lieux).", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les soins et les remèdes rapportent plus (+1 % par point).", pctVal)
}

// ---------------------------------------------------------------- captures, tests

// VetShowcase : une clinique toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les lieux qui la
// fournissent sont achetés et équipés de ce qu'il faut.
func (g *Game) VetShowcase(n int) {
	p := g.Place("veto")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, id := range []string{"herbo", "pharma", "filature"} {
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
		if s.Kind == Shelf {
			s.Stock = 6
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}
