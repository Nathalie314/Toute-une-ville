package sim

import (
	"math"
	"math/rand"
)

// Le centre aquatique (18e lieu, après le zoo).
//
// Un lieu « tranquille » : pas de marchandise qui entre ni qui sort, pas de vol, pas d'incendie.
// Les zones coûtent cher. Les visiteurs arrivent en voiture, paient l'entrée à l'accueil (une
// hôtesse, ou le joueur derrière le comptoir), se changent dans une cabine du vestiaire, posent
// leurs affaires dans un casier, puis tirent au sort 10 activités parmi les zones ouvertes de
// leur âge. Ils les regroupent par zone, vont à la zone libre la plus proche (ou attendent
// devant celle où l'attente est la plus courte) et y restent jusqu'à avoir fini ses activités.
// À la fin, retour au casier, au vestiaire, à la voiture.
//
// Pas de réputation : le centre accueille autant de monde qu'il a de places dans ses zones
// ouvertes (la sécurité : jamais plus). L'entrée dépend du nombre de zones ouvertes ; les enfants
// paient moitié prix. Les enfants se promènent seuls (les petits ont des brassards).
//
// Zones pour adultes : sauna, hammam, jacuzzis, massages, grand bassin, transats, plongeoir,
// fosse de plongée. Pour les enfants : le petit bassin. Pour tous : les toboggans, le parcours
// gonflable, le bassin extérieur.
//
// Comme le parc et le zoo, le centre est en pause quand le jeu est fermé (pas de gains hors ligne).

// ---------------------------------------------------------------- géométrie

const (
	AquaW    = 18400.0
	AquaTop  = -3100.0
	AqBX0    = 300.0 // le bâtiment
	AqBX1    = 13300.0
	AqBY0    = -2900.0
	AqBY1    = 1550.0
	AqCorY0  = -450.0 // le grand couloir
	AqCorY1  = -50.0
	aqCorC   = -250.0
	AqDoorX  = 8000.0  // l'entrée, en bas du hall
	AqLinkX  = 13500.0 // l'allée de dehors (bassin extérieur, transats)
	AqHallX0 = 6600.0
	AqHallX1 = 9400.0
	AqVestN  = 10
	aqWalk   = 120.0
)

// les âges
const (
	AqAdult = iota
	AqKid   // un petit (brassards)
	AqTeen  // un ado
)

// à qui est ouverte une zone
const (
	aqForAdults = iota
	aqForKids
	aqForAll
)

// les zones
const (
	AqPlongee = iota
	AqPlongeoir
	AqGrand
	AqToboIn
	AqGonfl
	AqPetit
	AqSauna
	AqHammam
	AqJacuzzi
	AqMassage
	AqToboOut
	AqExt
	AqTransat
	AqN
)

// AqKind : une zone.
type AqKind struct {
	ID, Name string
	R        Rect
	For      int
	Seq      bool    // à tour de rôle sur chaque voie (toboggans, gonflables, plongeoir)
	Act      float64 // durée d'une activité (secondes)
	Guard    bool    // il faut un maître nageur
	Cost     float64 // prix de la zone (avant le coefficient du lieu)
	Cost2    float64 // la 2e cabine ou le 2e bassin (sauna, hammam, jacuzzi)
	Row      int     // 0 : en haut ; 1 : en bas ; 2 : dehors
}

// AqKinds : les zones, dans l'ordre des constantes.
var AqKinds = []AqKind{
	{ID: "plongee", Name: "Fosse de plongée", R: Rect{600, -2700, 1500, 2100}, For: aqForAdults, Act: 60, Cost: 75e6},
	{ID: "plongeoir", Name: "Plongeoir", R: Rect{2400, -2700, 1400, 2100}, For: aqForAdults, Seq: true, Act: 9, Guard: true, Cost: 50e6},
	{ID: "grand", Name: "Grand bassin", R: Rect{4100, -2700, 2900, 2100}, For: aqForAdults, Act: 26, Guard: true, Cost: 36e6},
	{ID: "toboin", Name: "Toboggan intérieur", R: Rect{7300, -2700, 1500, 2100}, For: aqForAll, Seq: true, Act: 10, Cost: 22e6},
	{ID: "gonfl", Name: "Parcours gonflable", R: Rect{9100, -2700, 2000, 2100}, For: aqForAll, Seq: true, Act: 12, Guard: true, Cost: 42e6},
	{ID: "petit", Name: "Petit bassin", R: Rect{11400, -2700, 1600, 2100}, For: aqForKids, Act: 20, Guard: true, Cost: 18e6},
	{ID: "sauna", Name: "Sauna", R: Rect{1800, 150, 1200, 1250}, Row: 1, For: aqForAdults, Act: 40, Cost: 10e6, Cost2: 13e6},
	{ID: "hammam", Name: "Hammam", R: Rect{3300, 150, 1200, 1250}, Row: 1, For: aqForAdults, Act: 40, Cost: 12e6, Cost2: 16e6},
	{ID: "jacuzzi", Name: "Jacuzzi", R: Rect{4800, 150, 1500, 1250}, Row: 1, For: aqForAdults, Act: 35, Cost: 15e6, Cost2: 20e6},
	{ID: "massage", Name: "Salon de massage", R: Rect{9700, 150, 3300, 1250}, Row: 1, For: aqForAdults, Act: 45, Cost: 30e6},
	{ID: "toboout", Name: "Toboggan extérieur", R: Rect{13700, -2700, 4200, 2000}, Row: 2, For: aqForAll, Seq: true, Act: 12, Cost: 60e6},
	{ID: "ext", Name: "Bassin extérieur", R: Rect{13700, 150, 4200, 800}, Row: 2, For: aqForAll, Act: 30, Guard: true, Cost: 26e6},
	{ID: "transat", Name: "Zone transats", R: Rect{13700, 1000, 4200, 450}, Row: 2, For: aqForAdults, Act: 45, Cost: 14e6},
}

// AqZoneDoor : l'entrée d'une zone (on y attend devant quand elle est pleine).
func AqZoneDoor(z int) V {
	k := &AqKinds[z]
	r := k.R
	switch {
	case z == AqExt || z == AqTransat:
		return V{r.X + 20, r.Y + r.H/2}
	case k.Row == 1:
		return V{r.C().X, r.Y + 20}
	}
	return V{r.C().X, r.Y + r.H - 20}
}

// aqApproach : le chemin du grand couloir jusqu'à l'entrée d'une zone (−1 : le hall).
func aqApproach(z int) []V {
	if z < 0 {
		return []V{{AqDoorX, aqCorC}, AqHallDoor()}
	}
	d := AqZoneDoor(z)
	if z == AqExt || z == AqTransat {
		return []V{{AqBX1 - 150, aqCorC}, {AqLinkX, aqCorC}, {AqLinkX, d.Y}, d}
	}
	return []V{{d.X, aqCorC}, d}
}

// aqRoute : le chemin d'une zone à une autre (−1 : le hall), par le grand couloir.
func aqRoute(from, to int) []V {
	out := aqApproach(from)
	var path []V
	for i := len(out) - 1; i >= 0; i-- {
		path = append(path, out[i])
	}
	return append(path, aqApproach(to)...)
}

// AqHallDoor : le passage du hall vers le couloir (en haut du hall).
func AqHallDoor() V { return V{AqDoorX, 170} }

// AqZoneQueue : la place n° k devant une zone pleine.
func AqZoneQueue(z, k int) V {
	d := AqZoneDoor(z)
	if z == AqExt || z == AqTransat {
		return V{AqLinkX - 30 + float64(k%2)*60, d.Y - 70 - float64(k/2)*55}
	}
	y := AqCorY0 + 40.0
	if AqKinds[z].Row == 1 {
		y = AqCorY1 - 40
	}
	return V{d.X - 90 - float64(k)*52, y}
}

// l'accueil
func AqDesk() Rect     { return Rect{AqDoorX - 170, 1050, 340, 90} }
func AqDeskZone() Rect { return Rect{AqDoorX - 100, 950, 200, 95} } // derrière le comptoir (l'hôtesse, ou le joueur)
func AqHostessPos() V  { return V{AqDoorX, 1010} }
func AqEntry() V       { return V{AqDoorX, 1440} }
func aqDeskQueue(k int) V {
	if k == 0 {
		return V{AqDoorX, 1205}
	}
	return V{AqDoorX - 90 - float64(k-1)*50, 1290}
}

// AqCab : la cabine n° i du vestiaire (de 0 à 9).
func AqCab(i int) Rect { return Rect{6950 + float64(i)*210, 640, 180, 200} }

// aqVestQueue : la place n° k dans la file du vestiaire (côté entrée, ou côté bassins).
func aqVestQueue(k int, out bool) V {
	if out {
		return V{6700 + float64(k%22)*55, 560 - float64(k/22)*40}
	}
	return V{6700 + float64(k%20)*55, 930 + float64(k/20)*40}
}

// AqLockers : les deux rangées de casiers du hall.
func AqLockers() [2]Rect {
	return [2]Rect{{6700, 340, 1000, 90}, {8300, 340, 1000, 90}}
}

// aqLockerSpot : où un visiteur se tient devant son casier.
func aqLockerSpot(look int) V {
	r := AqLockers()[look%2]
	return V{r.X + 40 + float64(look/2%19)*48, r.Y + r.H + 45}
}

// ---------------------------------------------------------------- dans la partie

// les états d'un visiteur
const (
	bCar = iota
	bToDesk
	bDeskQ
	bToVest
	bVestQ
	bToCab
	bChange
	bToLocker
	bLocker
	bToZone
	bZoneQ
	bIn
	bLeave
	bGone
)

// les poses (dessin)
const (
	PoseWalk   = iota // il marche
	PoseStand         // debout, il attend
	PoseSwim          // il nage
	PoseBath          // dans l'eau jusqu'aux épaules
	PoseSit           // assis (sauna, hammam), vu de dessus
	PoseLie           // allongé (massage, transat)
	PoseSlide         // sur le toboggan
	PoseJump          // il saute (plongeoir, gonflable)
	PoseClimb         // sur le parcours gonflable
	PosePlay          // un petit qui joue
	PoseDive          // en tenue de plongée
	PoseHidden        // dans une cabine du vestiaire
)

// Bather : un visiteur du centre aquatique.
type Bather struct {
	Pos, Face V
	Look      int
	Age       int
	State     int
	WalkT     float64
	Moving    bool
	Swim      bool // en maillot de bain
	Bus       int  // venu en car (1 : école, 2 : pompiers, 3 : policiers, 4 : surveillants)
	Plan      [AqN]int
	Z         int // la zone visée, ou où il est (−1 : le hall)
	Lane, Idx int // sa voie dans la zone, et son rang sur la voie
	T         float64
	Pose      int
	Phase     float64 // avancement de l'activité (0 à 1)
	Depth     float64 // plongée : la profondeur (0 à 1)
	OK        bool    // plongée : il fait le signe « ok »
	Suit      float64 // plongée : la tenue (0 : en maillot, 1 : équipé)
	path      []V
	veh       *Vehicle
	exitT     float64
	cab       int
	out       bool // il a fini : il se rhabille
	waitT     float64
	inWater   bool // grand bassin : il est arrivé au bord, il nage jusqu'à sa voie
}

// AqLane : une voie (une cabine, un jeu, une glissade…) et ceux qui l'occupent.
type AqLane struct {
	Occ []*Bather
	T   float64 // à tour de rôle : où en est le premier
}

// AqZone : une zone dans la partie.
type AqZone struct {
	K       *AqKind
	I       int
	Lanes   []*AqLane // toutes les voies possibles ; les premières sont achetées
	Queue   []*Bather // ceux qui attendent devant
	heading int       // en route vers elle
	Done    int       // activités faites ici (badges)
	Broken  bool      // en panne : fermée jusqu'à la réparation
	Fix     float64   // réparation faite (secondes)
	Fixer   *AqFixer  // le réparateur qui s'en occupe
}

// Aqua : ce qui est propre au centre aquatique.
type Aqua struct {
	Zones               [AqN]*AqZone
	Bathers             []*Bather
	DeskQ               []*Bather
	VestQ               []*Bather
	Cabs                [AqVestN]*Bather
	deskT               float64
	cars                map[*Vehicle]int
	Hostess             *Agent
	Visits              int // visiteurs entrés (badges, statistiques)
	Fixers              []*AqFixer
	Breakdowns, Repairs int      // (badges, statistiques)
	Bays                []*PSpot // l'aire des cars
	Buses               int      // cars venus (badges)
}

func newAqua(g *Game) *Place {
	p := &Place{ID: "aqua", Name: "Le centre aquatique", W: AquaW, H: ParcH, Top: AquaTop, g: g, rng: rand.New(rand.NewSource(181)), Rep: 3, SellMult: 1}
	a := &Aqua{cars: map[*Vehicle]int{}}
	p.Aq = a
	p.Gate = V{AqDoorX, roadY + 40}
	p.SpawnL, p.SpawnR = V{-250, laneE}, V{AquaW + 250, laneW}
	k := p.key
	spot := func(id, label string, z Rect, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: done})
	}
	up := func(id, name string, max int, base, mult float64, desc func(int) string) {
		p.ups = append(p.ups, &Upgrade{Key: k(id), Name: name, Max: max, Base: math.Round(base), Mult: mult, Desc: desc})
	}
	for z := range AqKinds {
		kd := &AqKinds[z]
		zn := &AqZone{K: kd, I: z}
		a.Zones[z] = zn
		for i := 0; i < aqLaneMax(z); i++ {
			zn.Lanes = append(zn.Lanes, &AqLane{})
		}
		c := aqPad(z, 0)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: "zone_" + kd.ID, Name: kd.Name, Cost: kd.Cost, Zone: Rect{c.X - 20, c.Y, 180, 130},
			Hint: aqHint(z)})
		if z == AqTransat {
			u := p.Unlocks[len(p.Unlocks)-1]
			u.Requires = func() bool { return p.AqZoneBuilt(AqExt) }
			u.Locked = "D'abord le bassin extérieur"
		}
		if kd.Cost2 > 0 {
			id := "zone2_" + kd.ID
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: aqSecondName(z), Cost: kd.Cost2, Zone: Rect{c.X + 190, c.Y, 180, 130},
				Requires: func() bool { return p.AqZoneBuilt(z) }, Secret: true, Hint: "Une deuxième cabine : 5 places de plus."})
		}
		zid, Z := kd.ID, kd.Cost
		n := 0
		pad := func() Rect { n++; return aqPad(z, n) }
		guard := func() {
			up("mn_"+zid, "Maître nageur", 1, Z*0.25, 1, func(int) string {
				return "Sans lui, le bassin reste fermé : il surveille les nageurs."
			})
			spot("mn_"+zid, "Maître nageur", pad(), func(int) string { return "Le maître nageur est arrivé !" })
		}
		switch z {
		case AqGrand:
			up("voies", "Voie de nage", 5, Z*0.12, 1.3, func(l int) string {
				return "Chaque voie accueille deux nageurs : un dans chaque sens."
			})
			spot("voies", "Voie +1", pad(), func(l int) string { return "Nouvelle voie de nage !" })
			guard()
		case AqMassage:
			up("cabines", "Cabine de massage", 9, Z*0.06, 1.22, func(l int) string {
				return "Une cabine de plus (achète ensuite son masseur)."
			})
			spot("cabines", "Cabine +1", pad(), func(l int) string { return "Nouvelle cabine de massage !" })
			up("masseurs", "Masseur ou masseuse", 10, Z*0.04, 1.2, func(l int) string {
				return "Un masseur par cabine : il masse un client à la fois."
			})
			spot("masseurs", "Masseur", pad(), func(l int) string { return "Nouveau masseur !" })
		case AqToboIn:
			up("taille_toboin", "Toboggan intérieur : agrandir", 4, Z*0.3, 1.5, func(l int) string {
				return "Un toboggan plus haut, un plus long escalier : plus de monde peut attendre son tour."
			})
			spot("taille_toboin", "Agrandir", pad(), func(l int) string { return "Le toboggan grandit !" })
		case AqToboOut:
			up("glissades", "Glissade", 4, Z*0.35, 1.35, func(l int) string {
				return "Une glissade de plus : deux personnes, une qui glisse, une qui attend."
			})
			spot("glissades", "Glissade +1", pad(), func(l int) string { return "Nouvelle glissade !" })
		case AqGonfl:
			up("elements", "Élément gonflable", 5, Z*0.12, 1.3, func(l int) string {
				return "Deux personnes par élément : une dessus, une qui attend."
			})
			spot("elements", "Gonflable +1", pad(), func(l int) string { return "Nouvel élément gonflable !" })
			guard()
		case AqPetit:
			up("jeux", "Jeu d'eau", 10, Z*0.05, 1.2, func(l int) string {
				return "Un jeu de plus : un enfant à la fois."
			})
			spot("jeux", "Jeu +1", pad(), func(l int) string { return "Nouveau jeu d'eau !" })
			guard()
		case AqExt:
			up("taille_ext", "Bassin extérieur : agrandir", 9, Z*0.08, 1.25, func(l int) string {
				return "Le bassin s'agrandit : une place de plus."
			})
			spot("taille_ext", "Agrandir", pad(), func(l int) string { return "Le bassin extérieur s'agrandit !" })
			guard()
		case AqTransat:
			up("transats", "Transat", 9, Z*0.05, 1.15, func(l int) string { return "Un transat de plus, au soleil." })
			spot("transats", "Transat +1", pad(), func(l int) string { return "Nouveau transat !" })
		case AqPlongeoir:
			up("hauteur", "Plongeoir : plus haut", 4, Z*0.3, 1.5, func(l int) string {
				return "Un plongeoir plus haut et un bassin plus profond : une place de plus."
			})
			spot("hauteur", "Plus haut", pad(), func(l int) string { return "Le plongeoir est plus haut !" })
			guard()
		case AqPlongee:
			up("moniteurs", "Moniteur de plongée", 5, Z*0.15, 1.3, func(l int) string {
				return "Il emmène un client à la fois au fond de la fosse."
			})
			spot("moniteurs", "Moniteur", pad(), func(l int) string { return "Nouveau moniteur de plongée !" })
		}
	}
	// l'accueil et le vestiaire
	p.ups = append(p.ups, &Upgrade{Key: k("hotesse"), Name: "Hôtesse d'accueil", Max: 1, Costs: []float64{3e6},
		Desc: func(int) string { return "Elle encaisse les entrées à ta place." }})
	dz := AqDeskZone()
	spot("hotesse", "Hôtesse", Rect{dz.X + dz.W + 30, dz.Y - 40, 130, 124}, func(int) string { return "Hôtesse embauchée !" })
	up("vestiaires", "Cabine de vestiaire", AqVestN, 2e6, 1.3, func(l int) string {
		return "Une cabine pour se changer : sans vestiaire, personne n'entre."
	})
	spot("vestiaires", "Vestiaire +1", Rect{AqHallX0 + 40, 1120, 130, 124}, func(int) string { return "Nouvelle cabine de vestiaire !" })
	// les réparateurs, dans le local du personnel
	up("reparateurs", "Réparateur", AqFixMax, 4e6, 1.5, func(l int) string {
		return "Quand une zone tombe en panne, il part la réparer : elle reste fermée jusque-là."
	})
	spot("reparateurs", "Réparateur +1", Rect{AqShop().X + 100, 1180, 130, 124}, func(int) string { return "Nouveau réparateur !" })
	// le parking (toutes ses places, sans achat) et l'aire des cars
	for _, ai := range ParcAisles {
		for c := 0; c < 50; c++ {
			x := AqDoorX + (float64(c)-24.5)*parcSpotW
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ai - 105}, Aisle: ai}, &PSpot{Pos: V{x, ai + 105}, Aisle: ai})
		}
	}
	for i := 0; i < ParcBusN; i++ {
		a.Bays = append(a.Bays, &PSpot{Pos: ParcBusBay(i), Aisle: ParcAisles[0]})
	}
	p.setupYard(-620)
	return p
}

// aqLaneMax : voies au plus dans une zone.
func aqLaneMax(z int) int {
	switch z {
	case AqGrand, AqToboOut, AqGonfl, AqPlongee:
		return 5
	case AqSauna, AqHammam, AqJacuzzi:
		return 2
	case AqMassage, AqPetit, AqTransat:
		return 10
	}
	return 1
}

// aqSecondName : la 2e cabine (ou le 2e bassin).
func aqSecondName(z int) string {
	switch z {
	case AqHammam:
		return "Hammam : 2e cabine"
	case AqJacuzzi:
		return "Jacuzzi : 2e bassin"
	}
	return "Sauna : 2e cabine"
}

func aqHint(z int) string {
	switch z {
	case AqSauna, AqHammam:
		return "Une grande cabine de 5 places (pour les adultes), sans employé."
	case AqJacuzzi:
		return "Un bassin à bulles de 5 places (pour les adultes), sans employé."
	case AqMassage:
		return "Le salon avec sa première cabine : achète un masseur par cabine."
	case AqGrand:
		return "Le grand bassin : achète ensuite ses voies, puis son maître nageur."
	case AqPetit:
		return "Pour les enfants : achète ensuite ses jeux, puis son maître nageur."
	case AqGonfl:
		return "Achète ensuite ses éléments gonflables, puis son maître nageur."
	case AqToboIn:
		return "Petit au départ : une seule personne peut attendre. Il s'agrandit."
	case AqToboOut:
		return "Une première glissade : les autres s'achètent une par une."
	case AqExt:
		return "En plein soleil, pas très profond : une place au départ. Il lui faut un maître nageur."
	case AqTransat:
		return "Un premier transat au soleil, autour du bassin extérieur."
	case AqPlongeoir:
		return "Un plongeoir de 1 m : il monte jusqu'à 10 m. Il lui faut un maître nageur."
	}
	return "La fosse : achète ses moniteurs de plongée, un client chacun."
}

// aqPad : la case n° n d'une zone (0 : son achat).
func aqPad(z, n int) Rect {
	r := AqKinds[z].R
	x := r.X + 80 + float64(n)*150
	switch {
	case z == AqExt:
		return Rect{x + 120, r.Y + 20, 130, 124}
	case z == AqTransat:
		return Rect{x + 120, r.Y + 10, 130, 124}
	case AqKinds[z].Row == 1:
		return Rect{x, r.Y + r.H - 150, 130, 124}
	}
	return Rect{x, r.Y + r.H - 170, 130, 124}
}

// ---------------------------------------------------------------- questions

// AqZoneBuilt : la zone est achetée.
func (p *Place) AqZoneBuilt(z int) bool {
	u := p.unlock("zone_" + AqKinds[z].ID)
	return u != nil && u.Done
}

func (p *Place) aqLv(id string) int { return p.g.Levels[p.key(id)] }

// AqHasGuard : le maître nageur de cette zone est embauché.
func (p *Place) AqHasGuard(z int) bool { return p.aqLv("mn_"+AqKinds[z].ID) > 0 }

// AqLanes : voies achetées dans une zone.
func (p *Place) AqLanes(z int) int {
	if !p.AqZoneBuilt(z) {
		return 0
	}
	switch z {
	case AqGrand:
		return min(5, p.aqLv("voies"))
	case AqSauna, AqHammam, AqJacuzzi:
		if u := p.unlock("zone2_" + AqKinds[z].ID); u != nil && u.Done {
			return 2
		}
		return 1
	case AqMassage:
		return min(p.AqCabins(), p.aqLv("masseurs"))
	case AqToboOut:
		return min(5, 1+p.aqLv("glissades"))
	case AqGonfl:
		return min(5, p.aqLv("elements"))
	case AqPetit:
		return min(10, p.aqLv("jeux"))
	case AqTransat:
		return min(10, 1+p.aqLv("transats"))
	case AqPlongee:
		return min(5, p.aqLv("moniteurs"))
	}
	return 1
}

// AqCabins : cabines du salon de massage.
func (p *Place) AqCabins() int {
	if !p.AqZoneBuilt(AqMassage) {
		return 0
	}
	return min(10, 1+p.aqLv("cabines"))
}

// AqLaneCap : places sur une voie.
func (p *Place) AqLaneCap(z int) int {
	switch z {
	case AqGrand, AqToboOut, AqGonfl:
		return 2
	case AqSauna, AqHammam, AqJacuzzi:
		return 5
	case AqToboIn:
		return []int{1, 3, 5, 7, 10}[min(4, p.aqLv("taille_toboin"))]
	case AqExt:
		return min(10, 1+p.aqLv("taille_ext"))
	case AqPlongeoir:
		return min(5, 1+p.aqLv("hauteur"))
	}
	return 1
}

// AqOpen : la zone accueille du monde (achetée, équipée, surveillée).
func (p *Place) AqOpen(z int) bool {
	if p.AqLanes(z) == 0 || p.Aq.Zones[z].Broken {
		return false
	}
	if AqKinds[z].Guard && !p.AqHasGuard(z) {
		return false
	}
	return true
}

// AqCap : places dans une zone ouverte.
func (p *Place) AqCap(z int) int {
	if !p.AqOpen(z) {
		return 0
	}
	return p.AqLanes(z) * p.AqLaneCap(z)
}

// AqOpenN : zones ouvertes.
func (p *Place) AqOpenN() int {
	n := 0
	for z := 0; z < AqN; z++ {
		if p.AqOpen(z) {
			n++
		}
	}
	return n
}

// AqMax : visiteurs au plus (la sécurité : autant que de places dans les zones ouvertes).
func (p *Place) AqMax() int {
	n := 0
	for z := 0; z < AqN; z++ {
		n += p.AqCap(z)
	}
	return n
}

// AqVests : cabines de vestiaire achetées.
func (p *Place) AqVests() int { return min(AqVestN, p.aqLv("vestiaires")) }

// AqVisitors : visiteurs (sans ceux des cars).
func (p *Place) AqVisitors() int {
	n := 0
	for _, b := range p.Aq.Bathers {
		if b.Bus == 0 {
			n++
		}
	}
	return n
}

// aqFeeBase : l'entrée d'un adulte avec une seule zone ouverte (sans coefficient).
var aqFeeBase = 5e6

// AqFee : l'entrée d'un adulte (elle monte avec le nombre de zones ouvertes).
func (p *Place) AqFee() float64 {
	n := p.AqOpenN()
	if n == 0 {
		return 0
	}
	return math.Round(aqFeeBase * (1 + 0.3*float64(n-1)) * p.SellMult * p.g.priceMult(p))
}

// aqFeeOf : ce que paie ce visiteur (les enfants : moitié prix).
func (p *Place) aqFeeOf(b *Bather) float64 {
	f := p.AqFee()
	if b.Age != AqAdult {
		f /= 2
	}
	return math.Round(f)
}

// aqAllowed : ce visiteur peut-il aller dans cette zone (son âge) ?
func aqAllowed(b *Bather, z int) bool {
	if b.Bus != 0 {
		return z == AqGrand
	}
	switch AqKinds[z].For {
	case aqForAdults:
		return b.Age == AqAdult
	case aqForKids:
		return b.Age != AqAdult
	}
	return true
}

// AqDeskManned : quelqu'un encaisse à l'accueil.
func (p *Place) AqDeskManned() bool {
	if p.aqLv("hotesse") > 0 {
		return true
	}
	pl := p.g.Player
	return p.g.Cur == p && pl != nil && AqDeskZone().Has(pl.Pos)
}

// AqPlayerHelps : le joueur se tient près de l'hôtesse (il l'aide : deux fois plus vite).
func (p *Place) AqPlayerHelps() bool {
	pl := p.g.Player
	return p.Aq.Hostess != nil && p.g.Cur == p && pl != nil && pl.Pos.Dist(p.Aq.Hostess.Pos) < HelpDist
}

// aqSpotMax : pas plus de masseurs que de cabines.
func (p *Place) aqSpotMax(sp *Spot, u *Upgrade) *Upgrade {
	if sp.ID == "masseurs" {
		c := *u
		c.Max = min(u.Max, max(p.g.Levels[u.Key], p.AqCabins()))
		return &c
	}
	return u
}

// aqSpotVisible : une case se montre une fois sa zone achetée (le maître nageur : après la
// première voie, le premier élément, le premier jeu), tant qu'il reste à acheter.
func (p *Place) aqSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	switch sp.ID {
	case "hotesse", "vestiaires", "reparateurs":
		return true
	case "voies", "mn_grand":
		return p.AqZoneBuilt(AqGrand) && (sp.ID == "voies" || p.aqLv("voies") > 0)
	case "cabines", "masseurs":
		return p.AqZoneBuilt(AqMassage)
	case "taille_toboin":
		return p.AqZoneBuilt(AqToboIn)
	case "glissades":
		return p.AqZoneBuilt(AqToboOut)
	case "elements", "mn_gonfl":
		return p.AqZoneBuilt(AqGonfl) && (sp.ID == "elements" || p.aqLv("elements") > 0)
	case "jeux", "mn_petit":
		return p.AqZoneBuilt(AqPetit) && (sp.ID == "jeux" || p.aqLv("jeux") > 0)
	case "taille_ext", "mn_ext":
		return p.AqZoneBuilt(AqExt)
	case "transats":
		return p.AqZoneBuilt(AqTransat)
	case "hauteur", "mn_plongeoir":
		return p.AqZoneBuilt(AqPlongeoir)
	case "moniteurs":
		return p.AqZoneBuilt(AqPlongee)
	}
	return false
}

// ---------------------------------------------------------------- simulation

func (p *Place) stepAqua(dt float64, active bool) {
	g := p.g
	a := p.Aq
	if active && g.Player != nil {
		p.interact(g.Player, dt) // (achats au sol)
	}
	p.stepVehicles(dt)
	if p.aqLv("hotesse") > 0 && a.Hostess == nil {
		a.Hostess = &Agent{Kind: CashierAgent, Pos: AqHostessPos(), Face: V{0, 1}, Look: 4242}
		g.emit(Event{Kind: EvHire, Pos: a.Hostess.Pos})
	}
	p.spawnT -= dt
	if p.spawnT <= 0 {
		p.spawnT = 1.2 + 1.8*p.rand()
		if p.AqVests() > 0 && p.AqVisitors() < p.AqMax() {
			p.aqSpawn()
		}
	}
	p.aqStepFix(dt)
	p.aqStepDesk(dt)
	p.aqStepVest(dt)
	for _, zn := range a.Zones {
		p.aqStepZone(zn, dt)
	}
	alive := a.Bathers[:0]
	for _, b := range a.Bathers {
		p.aqStepBather(b, dt)
		if b.State != bGone {
			alive = append(alive, b)
		}
	}
	a.Bathers = alive
}

// aqSpawn : une voiture arrive (1 à 4 visiteurs, autant qu'il reste de places).
func (p *Place) aqSpawn() {
	a := p.Aq
	room := p.AqMax() - p.AqVisitors()
	// les âges possibles : ceux qui ont au moins une zone ouverte
	var ages []int
	for _, age := range []int{AqAdult, AqAdult, AqAdult, AqAdult, AqKid, AqTeen} {
		b := &Bather{Age: age}
		for z := 0; z < AqN; z++ {
			if p.AqOpen(z) && aqAllowed(b, z) {
				ages = append(ages, age)
				break
			}
		}
	}
	if room <= 0 || len(ages) == 0 {
		return
	}
	var spot *PSpot
	for _, s := range p.Parks {
		if !s.used {
			spot = s
			break
		}
	}
	if spot == nil {
		return
	}
	spot.used = true
	n := min(room, 1+p.rng.Intn(4))
	veh := &Vehicle{Kind: VCar, Look: p.rng.Intn(1 << 20), Rider: true, spot: spot, speed: 320}
	if p.rng.Intn(2) == 0 {
		veh.Pos = V{AquaW + 250, laneW}
	} else {
		veh.Pos = V{-250, laneE}
	}
	ax := p.ParcAccessX()
	veh.path = []V{{ax, veh.Pos.Y}, {ax, spot.Aisle}, {spot.Pos.X, spot.Aisle}, spot.Pos}
	veh.Dir = veh.path[0].Sub(veh.Pos).Norm()
	p.Vehicles = append(p.Vehicles, veh)
	a.cars[veh] = n
	for i := 0; i < n; i++ {
		b := &Bather{Pos: spot.Pos, Look: p.rng.Intn(1 << 20), Age: ages[p.rng.Intn(len(ages))], State: bCar, veh: veh, Z: -1}
		b.exitT = float64(i) * 0.5
		a.Bathers = append(a.Bathers, b)
	}
}

// follow : avance le long du chemin ; vrai une fois arrivé au bout.
func (b *Bather) follow(speed, dt float64) bool {
	for len(b.path) > 0 {
		d := b.path[0].Sub(b.Pos)
		step := speed * dt
		if d.Len() <= step {
			b.Pos = b.path[0]
			b.path = b.path[1:]
			dt -= d.Len() / speed
			if dt <= 0 {
				break
			}
			continue
		}
		b.Face = d.Norm()
		b.Pos = b.Pos.Add(b.Face.Mul(step))
		b.Moving = true
		b.WalkT += dt
		return false
	}
	b.Moving = false
	return len(b.path) == 0
}

// approach : il va vers un point (sans chemin) ; vrai une fois arrivé.
func (b *Bather) approach(to V, speed, dt float64) bool {
	d := to.Sub(b.Pos)
	if d.Len() <= speed*dt {
		b.Pos = to
		b.Moving = false
		return true
	}
	b.Face = d.Norm()
	b.Pos = b.Pos.Add(b.Face.Mul(speed * dt))
	b.Moving = true
	b.WalkT += dt
	return false
}

func (p *Place) aqWalkSpeed(b *Bather) float64 {
	if b.Age == AqKid {
		return aqWalk * 0.9
	}
	return aqWalk
}

// aqStepDesk : l'hôtesse (ou le joueur) encaisse l'entrée du premier de la file.
func (p *Place) aqStepDesk(dt float64) {
	a := p.Aq
	if len(a.DeskQ) == 0 || !p.AqDeskManned() {
		a.deskT = 0
		return
	}
	b := a.DeskQ[0]
	if b.Pos.Dist(aqDeskQueue(0)) > 12 {
		return
	}
	a.deskT += dt * (1 + p.ptsF("pts_caisse"))
	if p.AqPlayerHelps() {
		a.deskT += dt
	}
	if a.deskT < 2.2 {
		return
	}
	a.deskT = 0
	a.DeskQ = a.DeskQ[1:]
	p.g.earn(p.aqFeeOf(b), AqDesk().C(), p.ID)
	a.Visits++
	b.State = bToVest
	b.path = []V{{AqDoorX - 200, 1180}}
}

// aqStepVest : chaque cabine libre prend le premier qui attend (d'un côté ou de l'autre).
func (p *Place) aqStepVest(dt float64) {
	a := p.Aq
	for i := 0; i < p.AqVests(); i++ {
		if a.Cabs[i] != nil || len(a.VestQ) == 0 {
			continue
		}
		var b *Bather
		for k, c := range a.VestQ {
			if c.State == bVestQ {
				b = c
				a.VestQ = append(a.VestQ[:k:k], a.VestQ[k+1:]...)
				break
			}
		}
		if b == nil {
			return
		}
		a.Cabs[i] = b
		b.cab = i
		b.State = bToCab
		r := AqCab(i)
		if b.out {
			b.path = []V{{r.C().X, r.Y - 40}}
		} else {
			b.path = []V{{r.C().X, r.Y + r.H + 40}}
		}
	}
}

// aqVestPos : sa place dans la file du vestiaire (de son côté).
func (p *Place) aqVestPos(b *Bather) V {
	k := 0
	for _, c := range p.Aq.VestQ {
		if c == b {
			break
		}
		if c.out == b.out {
			k++
		}
	}
	return aqVestQueue(k, b.out)
}

// aqPlan : il tire au sort 10 activités parmi les zones ouvertes de son âge.
func (p *Place) aqPlan(b *Bather) {
	var av []int
	for z := 0; z < AqN; z++ {
		if p.AqOpen(z) && aqAllowed(b, z) {
			av = append(av, z)
		}
	}
	b.Plan = [AqN]int{}
	if len(av) == 0 {
		return
	}
	if b.Bus != 0 { // (venu en car : quelques longueurs au grand bassin)
		b.Plan[AqGrand] = aqBusLaps
		return
	}
	// (9/12, signalé : une immense file au toboggan intérieur, les autres zones presque vides) chaque
	// zone est tirée selon le monde qu'elle accueille par minute (une piste « à tour de rôle » ne
	// fait passer qu'une personne à la fois), pour que les files restent courtes partout
	w := make([]float64, len(av))
	sum := 0.0
	for i, z := range av {
		w[i] = p.aqFlow(z)
		sum += w[i]
	}
	for i := 0; i < 10; i++ {
		x := p.rng.Float64() * sum
		k := 0
		for k < len(av)-1 && x >= w[k] {
			x -= w[k]
			k++
		}
		b.Plan[av[k]]++
	}
}

// aqFlow : le monde qu'une zone accueille (activités par minute).
func (p *Place) aqFlow(z int) float64 {
	n := float64(p.AqCap(z))
	if AqKinds[z].Seq {
		n = float64(p.AqLanes(z))
	}
	if z == AqToboOut {
		n *= 0.4 // (on remonte par l'escalier, en faisant le tour du bassin : ça prend du temps)
	}
	return 60 * n / AqKinds[z].Act
}

// aqRoom : places libres dans une zone (ceux qui y sont, qui attendent, qui y vont comptent).
func (p *Place) aqRoom(z int) int {
	zn := p.Aq.Zones[z]
	n := 0
	for _, l := range zn.Lanes {
		n += len(l.Occ)
	}
	return p.AqCap(z) - n - len(zn.Queue) - zn.heading
}

// aqNext : la zone suivante (la plus proche qui a de la place ; sinon, la moins d'attente), ou
// la sortie.
func (p *Place) aqNext(b *Bather) {
	from := b.Z
	best, bestFree := -1, false
	bs := math.Inf(1)
	for z := 0; z < AqN; z++ {
		if b.Plan[z] <= 0 {
			continue
		}
		if !p.AqOpen(z) {
			b.Plan[z] = 0 // (fermée, en panne : il la raye de sa liste)
			continue
		}
		room := p.aqRoom(z)
		free := room > 0 || (b.Bus != 0 && z == AqGrand)
		d := b.Pos.Dist(AqZoneDoor(z))
		var sc float64
		if free {
			sc = d
		} else {
			zn := p.Aq.Zones[z]
			sc = 1e6 + float64(len(zn.Queue)+zn.heading)/float64(max(1, p.AqCap(z)))*1e4 + d
		}
		if bestFree && !free {
			continue
		}
		if (free && !bestFree) || sc < bs {
			best, bs, bestFree = z, sc, free
		}
	}
	var pre []V
	if from == AqToboOut { // (il redescend par l'escalier et fait le tour du bassin)
		pre = aqToboOutDown(b.Pos)
	}
	if best < 0 { // tout est fait : le casier, le vestiaire, la voiture
		b.out = true
		b.State = bToLocker
		b.path = append(append(pre, aqRoute(from, -1)...), aqLockerSpot(b.Look))
		b.Z = -1
		return
	}
	b.Z = best
	p.Aq.Zones[best].heading++
	b.State = bToZone
	b.path = append(pre, aqRoute(from, best)...)
}

// aqEnter : il entre dans la zone, sur une des voies les moins pleines, prise au hasard (les
// parcours gonflables sont indépendants : on en choisit un parmi les plus disponibles).
func (p *Place) aqEnter(b *Bather, zn *AqZone) bool {
	n := p.AqLanes(zn.I)
	c := p.AqLaneCap(zn.I)
	var cand []int
	for i := 0; i < n; i++ {
		k := len(zn.Lanes[i].Occ)
		switch {
		case k >= c:
		case len(cand) == 0 || k < len(zn.Lanes[cand[0]].Occ):
			cand = []int{i}
		case k == len(zn.Lanes[cand[0]].Occ):
			cand = append(cand, i)
		}
	}
	if len(cand) == 0 {
		return false
	}
	bi := cand[min(len(cand)-1, int(p.rand()*float64(len(cand))))]
	best := zn.Lanes[bi]
	best.Occ = append(best.Occ, b)
	b.Lane = bi
	b.State = bIn
	b.T = 0
	b.inWater = false
	return true
}

// aqLeaveZone : il a fini dans cette zone (ou elle ferme) : la suivante.
func (p *Place) aqLeaveZone(b *Bather, zn *AqZone) {
	for _, l := range zn.Lanes {
		for k, o := range l.Occ {
			if o == b {
				if k == 0 {
					l.T = 0
				}
				l.Occ = append(l.Occ[:k:k], l.Occ[k+1:]...)
				break
			}
		}
	}
	b.Plan[zn.I] = 0
	b.Pose = PoseWalk
	b.Depth, b.OK, b.Suit = 0, false, 0
	b.Pos = p.aqExitPos(zn.I, b)
	p.aqNext(b)
	if zn.I == AqGrand && b.inWater { // il sort par le bord le plus proche, puis contourne le bassin
		edge, corner := aqGrandEdge(b.Pos)
		b.path = append([]V{edge, corner}, b.path...)
	}
}

// aqExitPos : où il ressort d'une zone (la tenue de plongée enlevée, au bord du bassin…).
func (p *Place) aqExitPos(z int, b *Bather) V {
	d := AqZoneDoor(z)
	if b.Pos.Dist(d) < 900 {
		return b.Pos
	}
	return b.Pos // (il traverse la zone jusqu'à la porte : le chemin commence par elle)
}

// aqStepZone : les activités de chaque voie ; la file d'attente devant.
func (p *Place) aqStepZone(zn *AqZone, dt float64) {
	z := zn.I
	open := p.AqOpen(z)
	if !open { // fermée (en panne) : tout le monde s'en va
		for _, l := range zn.Lanes {
			for len(l.Occ) > 0 {
				p.aqLeaveZone(l.Occ[0], zn)
			}
		}
		for len(zn.Queue) > 0 {
			b := zn.Queue[0]
			zn.Queue = zn.Queue[1:]
			b.Plan[z] = 0
			p.aqNext(b)
		}
		return
	}
	act := zn.K.Act
	n := p.AqLanes(z)
	for i := 0; i < len(zn.Lanes); i++ {
		l := zn.Lanes[i]
		if i >= n && len(l.Occ) > 0 { // (une voie qui n'existe plus : rien ne s'en va jamais, mais au cas où)
			for len(l.Occ) > 0 {
				p.aqLeaveZone(l.Occ[0], zn)
			}
			continue
		}
		if zn.K.Seq {
			if len(l.Occ) == 0 {
				continue
			}
			h := l.Occ[0]
			if l.T == 0 && h.Pos.Dist(p.aqSeqStart(z, i)) > 25 {
				continue // (il n'est pas encore en haut)
			}
			l.T += dt
			if l.T >= act {
				l.T = 0
				zn.Done++
				h.Plan[z]--
				l.Occ = l.Occ[1:]
				if h.Plan[z] > 0 {
					l.Occ = append(l.Occ, h) // il refait la queue
				} else {
					l.Occ = append([]*Bather{h}, l.Occ...) // (aqLeaveZone le retire)
					p.aqLeaveZone(h, zn)
				}
			}
			continue
		}
		for k := 0; k < len(l.Occ); k++ {
			b := l.Occ[k]
			if b.T == 0 && b.Pos.Dist(p.aqSlotPos(z, i, k, 0, b)) > 30 {
				continue // (il arrive)
			}
			b.T += dt
			if b.T >= act {
				b.T = 0
				zn.Done++
				if z == AqPlongee {
					p.g.Levels["aqua.plongees"]++
				}
				b.Plan[z]--
				if b.Plan[z] <= 0 {
					p.aqLeaveZone(b, zn)
					k--
				}
			}
		}
	}
	// la file : les cars d'abord (grand bassin), puis dans l'ordre d'arrivée
	for len(zn.Queue) > 0 {
		if !p.aqEnter(zn.Queue[0], zn) {
			break
		}
		zn.Queue = zn.Queue[1:]
	}
}

// aqStepBather : un visiteur.
func (p *Place) aqStepBather(b *Bather, dt float64) {
	a := p.Aq
	sp := p.aqWalkSpeed(b)
	switch b.State {
	case bCar:
		if b.veh == nil || b.veh.State != 1 {
			return
		}
		b.exitT -= dt
		if b.exitT > 0 {
			return
		}
		s := b.veh.spot
		b.Pos = s.Pos
		gx := AqDoorX + 40*float64(b.Look%3-1)
		b.path = []V{{s.Pos.X, s.Aisle - 40}, {gx, s.Aisle - 40}, {gx, roadY + 180}, {gx, roadY - 20}, AqEntry()}
		if b.veh.Kind == VBus { // (du car : le long de l'aire, sans traverser le parking)
			b.path = []V{{s.Pos.X, roadY + 180}, {gx, roadY + 180}, {gx, roadY - 20}, AqEntry()}
		}
		b.State = bToDesk
	case bToDesk:
		if b.follow(sp, dt) {
			a.DeskQ = append(a.DeskQ, b)
			b.State = bDeskQ
		}
	case bDeskQ:
		for i, o := range a.DeskQ {
			if o == b {
				b.approach(aqDeskQueue(i), sp*0.8, dt)
				break
			}
		}
	case bToVest:
		if b.follow(sp, dt) {
			a.VestQ = append(a.VestQ, b)
			b.State = bVestQ
		}
	case bVestQ:
		b.approach(p.aqVestPos(b), sp*0.8, dt)
	case bToCab:
		if b.follow(sp, dt) {
			b.State = bChange
			b.Pose = PoseHidden
			b.T = 0
		}
	case bChange:
		b.T += dt
		if b.T < 6 {
			return
		}
		a.Cabs[b.cab] = nil
		r := AqCab(b.cab)
		b.Pose = PoseWalk
		if b.out { // rhabillé : il ressort côté entrée et rentre chez lui
			b.Swim = false
			b.Pos = V{r.C().X, r.Y + r.H + 40}
			b.State = bLeave
			b.path = []V{{r.C().X, 1000}, {AqDoorX + 230, 1180}, {AqDoorX + 230, 1380}, AqEntry(), {AqDoorX, roadY - 20}, {AqDoorX, roadY + 180}}
			if s := b.veh; s != nil && s.spot != nil {
				if s.Kind == VBus {
					b.path = append(b.path[:len(b.path)-1], V{s.spot.Pos.X, roadY + 180}, s.spot.Pos)
				} else {
					b.path = append(b.path, V{AqDoorX, s.spot.Aisle - 40}, V{s.spot.Pos.X, s.spot.Aisle - 40}, s.spot.Pos)
				}
			}
			return
		}
		b.Swim = true
		b.Pos = V{r.C().X, r.Y - 40}
		b.State = bToLocker
		b.path = []V{aqLockerSpot(b.Look)}
	case bToLocker:
		if b.follow(sp, dt) {
			b.State = bLocker
			b.T = 0
			b.Face = V{0, -1}
		}
	case bLocker:
		b.T += dt
		if b.T < 2 {
			return
		}
		if b.out {
			b.State = bVestQ
			a.VestQ = append(a.VestQ, b)
			return
		}
		p.aqPlan(b)
		b.Z = -1
		b.path = []V{{b.Pos.X, b.Pos.Y + 40}}
		p.aqNext(b)
		if b.State == bToZone {
			b.path = append([]V{{AqDoorX, 250}}, b.path...)
		}
	case bToZone:
		if b.follow(sp, dt) {
			zn := a.Zones[b.Z]
			zn.heading--
			if !p.AqOpen(b.Z) {
				b.Plan[b.Z] = 0
				p.aqNext(b)
				return
			}
			if len(zn.Queue) == 0 || b.Bus != 0 && zn.Queue[0].Bus == 0 {
				if p.aqEnter(b, zn) {
					return
				}
			}
			// il attend devant (les cars passent devant les autres au grand bassin)
			k := len(zn.Queue)
			if b.Bus != 0 {
				k = 0
				for k < len(zn.Queue) && zn.Queue[k].Bus != 0 {
					k++
				}
			}
			zn.Queue = append(zn.Queue[:k:k], append([]*Bather{b}, zn.Queue[k:]...)...)
			b.State = bZoneQ
			b.waitT = 0
		}
	case bZoneQ:
		zn := a.Zones[b.Z]
		for i, o := range zn.Queue {
			if o == b {
				b.approach(AqZoneQueue(b.Z, i), sp*0.8, dt)
				break
			}
		}
		b.waitT += dt
	case bIn:
		p.aqInZone(b, dt)
	case bLeave:
		if b.follow(sp, dt) {
			b.State = bGone
			p.Served++
			p.g.Stats.Served++
			if veh := b.veh; veh != nil {
				a.cars[veh]--
				if a.cars[veh] <= 0 {
					delete(a.cars, veh)
					p.aqDepart(veh)
				}
			}
		}
	}
}

// aqDepart : tout le monde est remonté, la voiture (ou le car) repart vers la droite.
func (p *Place) aqDepart(veh *Vehicle) {
	veh.State, veh.Rider = 2, true
	s := veh.spot
	if veh.Kind == VBus {
		veh.path = []V{{s.Pos.X + 160, ParcBusY}, {s.Pos.X + 460, laneE}, {AquaW + 450, laneE}}
		return
	}
	ex := p.ParcExitX()
	veh.path = []V{{s.Pos.X, s.Aisle}, {ex, s.Aisle}, {ex, laneE}, {AquaW + 300, laneE}}
}

// aqInZone : sa pose et sa place dans la zone (il y va en marchant, ou suit son activité).
func (p *Place) aqInZone(b *Bather, dt float64) {
	zn := p.Aq.Zones[b.Z]
	l := zn.Lanes[b.Lane]
	idx := 0
	for k, o := range l.Occ {
		if o == b {
			idx = k
		}
	}
	b.Idx = idx
	var to V
	if zn.K.Seq {
		ph := 0.0
		if idx == 0 {
			ph = l.T / zn.K.Act
		}
		to = p.aqSeqPos(b, zn.I, b.Lane, idx, ph)
	} else {
		ph := b.T / zn.K.Act
		to = p.aqSlotPos(zn.I, b.Lane, idx, ph, b)
		b.Phase = ph
		// (9/12, signalé : les clients du massage lévitaient, allongés, de l'entrée jusqu'à la
		// table) : on marche jusqu'à sa place, on ne s'allonge, s'assoit ou se baigne qu'une fois arrivé
		switch b.Pose {
		case PoseLie, PoseSit: // (une place fixe : il marche jusqu'à y être tout à fait)
			if b.Pos.Dist(to) > 2 {
				b.Pose = PoseWalk
			}
		case PoseBath, PosePlay: // (dans l'eau, sa place bouge : il n'y entre qu'en marchant)
			if b.T == 0 && b.Pos.Dist(to) > 30 {
				b.Pose = PoseWalk
			}
		}
	}
	fast := b.Pose == PoseSlide || b.Pose == PoseJump || b.Pose == PoseSwim || b.Pose == PoseDive
	speed := p.aqWalkSpeed(b)
	if fast {
		speed = 1600
	}
	if zn.I == AqGrand { // (9/12, demande : ils bondissaient de la porte jusque dans l'eau)
		if b.T == 0 && !b.inWater { // (il fait le tour du bassin par le bas, puis remonte le long du bord)
			edge, corner := aqGrandEdge(to)
			b.Pose = PoseWalk
			if math.Abs(b.Pos.X-edge.X) > 5 {
				b.approach(corner, p.aqWalkSpeed(b), dt)
			} else if b.approach(edge, p.aqWalkSpeed(b), dt) {
				b.inWater = true
			}
			return
		}
		speed = 320 // il nage
	}
	if zn.I == AqToboOut && !fast { // (9/12, demande : on monte par un escalier, jamais par les glissades)
		if w := aqToboOutWay(b.Pos, to, AqToboOutStairX(b.Lane)); w != to {
			to = w
			b.Pose = PoseWalk
			if math.Abs(b.Pos.X-w.X) < 1 && w.Y < b.Pos.Y-1 {
				b.Pose = PoseClimb
			}
		}
	}
	if b.approach(to, speed, dt) && fast {
		b.Moving = false
	}
	if b.Pose != PoseWalk && b.Pose != PoseClimb {
		b.Moving = false
	}
}

// aqGrandEdge : le bord du grand bassin le plus proche de cette place (dehors, à sa hauteur), et
// le coin du bas de ce côté (on contourne le bassin, on ne marche pas sur l'eau).
func aqGrandEdge(at V) (edge, corner V) {
	pl := AqGrandPool()
	x := pl.X - 70
	if at.X > pl.C().X {
		x = pl.X + pl.W + 70
	}
	return V{x, at.Y}, V{x, pl.Y + pl.H + 70}
}

// aqSeqStart : où se tient celui dont c'est le tour (en haut du toboggan, au bout du plongeoir…).
func (p *Place) aqSeqStart(z, lane int) V {
	return p.aqSeqPos(nil, z, lane, 0, 0)
}

// aqSeqPos : la place d'un visiteur sur une voie « à tour de rôle » (rang idx ; ph : avancement
// de celui dont c'est le tour). b peut être nil (on veut seulement la place).
func (p *Place) aqSeqPos(b *Bather, z, lane, idx int, ph float64) V {
	set := func(pose int, f float64) {
		if b != nil {
			b.Pose, b.Phase = pose, f
		}
	}
	r := AqKinds[z].R
	switch z {
	case AqToboIn:
		if idx > 0 || ph == 0 {
			set(PoseStand, 0)
			return AqToboStair(idx)
		}
		lad := AqToboInLadder()
		switch {
		case ph < 0.5:
			set(PoseSlide, ph/0.5)
			return AqToboInPath(ph/0.5, p.aqLv("taille_toboin"))
		case ph < 0.6:
			set(PoseBath, (ph-0.5)/0.1)
			return AqToboInSplash().Add(V{0, 30})
		case ph < 0.8: // il nage jusqu'à l'échelle
			f := (ph - 0.6) / 0.2
			set(PoseSwim, f)
			return AqToboInSplash().Add(V{0, 30}).Lerp(lad.Add(V{60, 0}), f)
		case ph < 0.88: // il sort par l'échelle
			set(PoseClimb, (ph-0.8)/0.08)
			return lad.Add(V{60, 0}).Lerp(lad.Add(V{-70, 0}), (ph-0.8)/0.08)
		}
		set(PoseWalk, 0)
		return AqToboStair(p.AqLaneCap(z) - 1).Add(V{60, 70})
	case AqToboOut:
		x := AqToboOutX(lane)
		if idx > 0 || ph == 0 {
			set(PoseStand, 0)
			if idx > 0 {
				return V{x + 90, r.Y + 170}
			}
			return V{x, r.Y + 260}
		}
		switch {
		case ph < 0.42:
			f := ph / 0.42
			set(PoseSlide, f)
			return AqToboOutPath(lane, f)
		case ph < 0.52:
			set(PoseBath, 0)
			return V{x, AqToboOutPool().Y + 150}
		case ph < 0.6:
			set(PoseWalk, 0)
			return V{AqToboOutStairX(lane), AqToboOutPool().Y - 30}
		}
		set(PoseClimb, 0)
		return V{AqToboOutStairX(lane), r.Y + 200}
	case AqGonfl:
		pl := AqGonflPool()
		cx := AqGonflX(lane)
		bot := V{cx, pl.Y + pl.H - 110}
		if idx > 0 {
			set(PoseBath, 0)
			return bot.Add(V{-70, 30})
		}
		if ph == 0 {
			set(PoseBath, 0)
			return bot
		}
		top := pl.Y + 230.0
		switch {
		case ph < 0.6:
			f := ph / 0.6
			set(PoseClimb, f)
			return V{cx + 18*math.Sin(f*22), bot.Y + (top-bot.Y)*f}
		case ph < 0.7:
			set(PoseJump, (ph-0.6)/0.1)
			return V{cx, top - 80}
		}
		f := (ph - 0.7) / 0.3
		set(PoseSwim, f)
		return V{cx + 135, top - 80 + (bot.Y+80-top)*f}
	case AqPlongeoir:
		pl := AqPlongPool()
		base := AqPlongTower()
		if idx > 0 {
			set(PoseStand, 0)
			return V{base.X + 120 + float64(idx)*62, base.Y + 120}
		}
		if ph == 0 {
			set(PoseStand, 0)
			return base
		}
		tip := AqPlongTip()
		switch {
		case ph < 0.22:
			f := ph / 0.22
			set(PoseWalk, f)
			return base.Lerp(tip, f)
		case ph < 0.42:
			f := (ph - 0.22) / 0.2
			set(PoseJump, f)
			return tip.Add(V{0, -140 * f})
		}
		f := (ph - 0.42) / 0.58
		ladder := V{pl.X + pl.W - 70, pl.Y + pl.H/2}
		from := tip.Add(V{0, -140})
		if f < 0.85 {
			set(PoseSwim, f)
			return from.Lerp(ladder, f/0.85)
		}
		set(PoseWalk, 0)
		return ladder.Add(V{130, 0})
	}
	return r.C()
}

// aqSlotPos : la place n° k sur la voie n° lane d'une zone « chacun à son rythme » (ph :
// avancement de son activité).
func (p *Place) aqSlotPos(z, lane, k int, ph float64, b *Bather) V {
	set := func(pose int) {
		if b != nil {
			b.Pose = pose
		}
	}
	switch z {
	case AqGrand:
		pl := AqGrandPool()
		y := AqGrandLaneY(lane) - 55
		if k == 1 {
			y += 110
		}
		f := ph
		tri := 2 * f
		if f > 0.5 {
			tri = 2 - 2*f
		}
		x0, x1 := pl.X+130, pl.X+pl.W-130
		x := x0 + (x1-x0)*tri
		if k == 1 {
			x = x1 - (x1-x0)*tri
		}
		set(PoseSwim)
		if b != nil {
			dir := 1.0
			if (f > 0.5) != (k == 1) {
				dir = -1
			}
			b.Face = V{dir, 0}
		}
		return V{x, y}
	case AqSauna, AqHammam:
		set(PoseSit)
		s, d := AqSaunaSeat(z, lane, k)
		if b != nil {
			b.Face = d
		}
		return s
	case AqJacuzzi:
		set(PoseBath)
		c := AqJacuzziC(lane)
		q := AqJacuzziSeat(k)
		if b != nil {
			b.Face = q.Mul(-1).Norm()
		}
		return c.Add(q)
	case AqMassage:
		set(PoseLie)
		r := AqMassageCab(lane)
		return r.C().Add(V{0, 40})
	case AqPetit:
		set(PosePlay)
		return AqPetitToy(lane).Add(V{0, 95})
	case AqExt:
		set(PoseBath)
		pl := p.AqExtPool()
		cols := 5
		x := pl.X + 150 + (pl.W-300)*float64(k%cols)/float64(cols-1)
		if pl.W < 900 {
			x = pl.C().X + float64(k%cols-2)*120
		}
		y := pl.Y + 170 + float64(k/cols)*190
		t := ph * 2 * math.Pi
		return V{x + 40*math.Sin(t+float64(k)), y + 25*math.Cos(t*1.3+float64(k))}
	case AqTransat:
		set(PoseLie)
		return AqTransatPos(lane)
	case AqPlongee:
		return aqDive(b, lane, ph)
	}
	return AqKinds[z].R.C()
}

// ---------------------------------------------------------------- les zones, dans le détail

// le grand bassin : cinq voies à l'horizontale
func AqGrandPool() Rect { return Rect{4300, -2500, 2500, 1350} }
func AqGrandLaneY(l int) float64 {
	pl := AqGrandPool()
	return pl.Y + 135 + float64(l)*270
}

// le sauna et le hammam : deux cabines, trois places sur le banc du fond, deux sur celui de gauche
func AqSaunaCab(z, u int) Rect {
	r := AqKinds[z].R
	return Rect{r.X + 50 + float64(u)*580, r.Y + 180, 520, 760}
}

func AqSaunaSeat(z, u, k int) (V, V) {
	c := AqSaunaCab(z, u)
	if z == AqSauna { // (d'après sa photo : deux places sur le banc du haut, trois sur les gradins de droite)
		switch k {
		case 0, 1:
			return V{c.X + 115 + float64(k)*78, c.Y + 95}, V{0, 1}
		case 2, 3:
			return V{c.X + c.W - 200, c.Y + 260 + float64(k-2)*230}, V{-1, 0}
		}
		return V{c.X + c.W - 82, c.Y + 380}, V{-1, 0}
	}
	if k < 3 {
		return V{c.X + 150 + float64(k)*150, c.Y + 110}, V{0, 1}
	}
	return V{c.X + 95, c.Y + 300 + float64(k-3)*170}, V{1, 0}
}

// le jacuzzi : deux bassins ronds
func AqJacuzziC(u int) V {
	r := AqKinds[AqJacuzzi].R
	return V{r.X + 380 + float64(u)*740, r.Y + 560}
}

const AqJacuzziR = 300.0

// AqJacuzziSeat : la place n° k dans un spa (par rapport à son centre) : les quatre coins, puis
// le milieu du côté gauche (d'après sa photo : un spa carré, un appuie-tête dans chaque coin).
func AqJacuzziSeat(k int) V {
	switch k {
	case 0:
		return V{-190, -190}
	case 1:
		return V{190, -190}
	case 2:
		return V{190, 190}
	case 3:
		return V{-190, 190}
	}
	return V{-215, 0}
}

// le salon de massage : dix cabines (deux rangées de cinq)
func AqMassageCab(i int) Rect {
	r := AqKinds[AqMassage].R
	return Rect{r.X + 60 + float64(i%5)*640, r.Y + 90 + float64(i/5)*560, 560, 500}
}

// le petit bassin et ses dix jeux
func AqPetitPool() Rect { return Rect{11450, -2450, 1500, 960} }

// AqPetitCircles : le petit bassin est un « 8 » couché : deux ronds qui se touchent.
func AqPetitCircles() (V, V, float64) {
	pl := AqPetitPool()
	r := pl.H / 2
	return V{pl.X + r, pl.Y + r}, V{pl.X + pl.W - r, pl.Y + r}, r
}

// AqPetitToy : les jeux, cinq en cercle dans chaque rond (un à gauche, un à droite…).
func AqPetitToy(i int) V {
	c1, c2, _ := AqPetitCircles()
	c := c1
	if i%2 == 1 {
		c = c2
	}
	a := -math.Pi/2 + float64(i/2)*2*math.Pi/5
	return c.Add(V{math.Cos(a) * 270, math.Sin(a)*270 - 50})
}

// le parcours gonflable : cinq éléments côte à côte
func AqGonflPool() Rect { return Rect{9250, -2500, 1700, 1350} }
func AqGonflX(i int) float64 {
	pl := AqGonflPool()
	return pl.X + 170 + float64(i)*340
}

// le toboggan intérieur : la tour (en bas à gauche), l'escalier, le tube, la réception
func AqToboTower() V     { return V{7650, -1250} }
func AqToboInPool() Rect { return Rect{8250, -1450, 450, 360} }

// AqToboStair : la marche n° k de l'escalier (0 : en haut, d'où l'on glisse).
func AqToboStair(k int) V {
	t := AqToboTower()
	if k == 0 {
		return t.Add(V{0, -60})
	}
	// l'escalier tourne autour de la tour, en descendant
	ang := -math.Pi/2 + float64(k)*0.62
	r := 150.0 + float64(k)*6
	return t.Add(V{math.Cos(ang) * r, math.Sin(ang)*r*0.8 + 40})
}

// AqToboInHub : le pilier au centre de la spirale du tube.
func AqToboInHub() V { return V{8000, -2100} }

// AqToboInPath : le tube du toboggan (f de 0 à 1), qui fait plus de tours quand il grandit.
// Il monte de la tour, tourne dans le sens des aiguilles d'une montre et quitte la spirale par
// la droite, déjà lancé vers le bassin (9/12, demande : il revenait en arrière à travers la
// spirale pour atterrir dans le bassin).
func AqToboInPath(f float64, size int) V {
	start := AqToboTower().Add(V{40, -120})
	c := AqToboInHub()
	const a0 = math.Pi * 0.8                                 // l'entrée dans la spirale (en bas à gauche)
	sweep := (1.9-0.8)*math.Pi + 2*math.Pi*float64(1+size/2) // la sortie : en haut à droite
	ell := func(ang, rad float64) V { return c.Add(V{math.Cos(ang) * rad, math.Sin(ang) * rad * 0.75}) }
	switch {
	case f < 0.1:
		return start.Lerp(ell(a0, 330), f/0.1)
	case f < 0.82:
		g := (f - 0.1) / 0.72
		return ell(a0+g*sweep, 330-g*90)
	}
	// la sortie : une courbe qui part dans le sens du tube et plonge dans le bassin
	g := (f - 0.82) / 0.18
	ae := a0 + sweep
	p0 := ell(ae, 240)
	tan := V{-math.Sin(ae), math.Cos(ae) * 0.75}.Norm()
	p1 := p0.Add(tan.Mul(420))
	p2 := AqToboInSplash()
	return p0.Lerp(p1, g).Lerp(p1.Lerp(p2, g), g)
}

// AqToboInSplash : où l'on arrive dans le bassin de réception ; AqToboInLadder : l'échelle pour
// en sortir (à gauche, côté tour : on remonte l'escalier sans faire le tour du bassin).
func AqToboInSplash() V {
	pl := AqToboInPool()
	return V{pl.X + pl.W*0.62, pl.Y + 120}
}
func AqToboInLadder() V {
	pl := AqToboInPool()
	return V{pl.X, pl.Y + pl.H - 90}
}

// le toboggan extérieur (sa photo) : jusqu'à cinq glissades droites, côte à côte en arc-en-ciel,
// qui descendent de la tour jusqu'au bassin de réception ; un escalier de chaque côté pour remonter.
func AqToboOutX(i int) float64 { return 15800 + float64(i-2)*270 }
func AqToboOutPool() Rect      { return Rect{14650, -1150, 2300, 330} }
func AqToboOutStairX(i int) float64 {
	if i < 2 {
		return AqToboOutX(0) - 280
	}
	return AqToboOutX(4) + 280
}

// aqToboOutUp : en haut, sur la tour de départ (au-dessus des glissades).
func aqToboOutUp(v V) bool { return v.Y < AqKinds[AqToboOut].R.Y+380 }

// aqToboOutSide : le côté du bassin par lequel on passe pour aller à l'escalier sx.
func aqToboOutSide(sx float64) float64 {
	pl := AqToboOutPool()
	if sx < pl.C().X {
		return pl.X - 90
	}
	return pl.X + pl.W + 90
}

// aqToboOutWay : le prochain point de son chemin vers to : pour monter en haut, il fait le tour du
// bassin, va au pied de l'escalier sx et le gravit (jamais par les glissades).
func aqToboOutWay(pos, to V, sx float64) V {
	if !aqToboOutUp(to) || aqToboOutUp(pos) {
		return to
	}
	pl := AqToboOutPool()
	foot := V{sx, pl.Y - 30}
	top := V{sx, AqKinds[AqToboOut].R.Y + 200}
	side := aqToboOutSide(sx)
	switch {
	case math.Abs(pos.X-sx) < 1 && pos.Y <= foot.Y+1: // au pied (ou sur les marches) : il monte
		return top
	case pos.Y <= foot.Y+1 || (pos.Y < pl.Y+pl.H && pos.X > pl.X && pos.X < pl.X+pl.W): // au bord, ou dans le bassin
		return foot
	case math.Abs(pos.X-side) < 1:
		return V{side, foot.Y}
	}
	return V{side, pos.Y}
}

// aqToboOutDown : pour quitter la zone, il redescend par l'escalier le plus proche et contourne le bassin.
func aqToboOutDown(pos V) []V {
	sx := AqToboOutStairX(0)
	if math.Abs(pos.X-AqToboOutStairX(4)) < math.Abs(pos.X-sx) {
		sx = AqToboOutStairX(4)
	}
	pl := AqToboOutPool()
	side := aqToboOutSide(sx)
	door := AqZoneDoor(AqToboOut)
	var out []V
	if aqToboOutUp(pos) {
		out = append(out, V{sx, AqKinds[AqToboOut].R.Y + 200}, V{sx, pl.Y - 30})
	}
	if pos.Y < pl.Y+pl.H+40 {
		out = append(out, V{side, math.Min(pos.Y, pl.Y-30)})
	}
	return append(out, V{side, door.Y - 40})
}

func AqToboOutPath(i int, f float64) V {
	r := AqKinds[AqToboOut].R
	y0, y1 := r.Y+300, AqToboOutPool().Y+60
	return V{AqToboOutX(i), y0 + (y1-y0)*f}
}

// le bassin extérieur (il s'agrandit avec ses places)
func (p *Place) AqExtPool() Rect {
	n := 1
	if p.AqZoneBuilt(AqExt) {
		n = p.AqLaneCap(AqExt)
	}
	w := 760 + 290*float64(n-1)
	r := AqKinds[AqExt].R
	return Rect{r.C().X + 150 - w/2, r.Y + 140, w, 560}
}

// les transats
func AqTransatPos(i int) V {
	r := AqKinds[AqTransat].R
	return V{r.X + 420 + float64(i)*370, r.Y + 270}
}

// le plongeoir
func AqPlongPool() Rect { return Rect{2550, -2500, 1100, 1200} }
func AqPlongTower() V   { return V{3100, -1180} }
func AqPlongTip() V     { return V{3100, -1460} }

// la fosse de plongée
func AqFosseC() V { return V{1350, -1950} }

const AqFosseR = 560.0

// AqDiveBench : le banc où l'on s'équipe avec son moniteur (voie n° i).
func AqDiveBench(i int) V {
	r := AqKinds[AqPlongee].R
	return V{r.X + 170 + float64(i)*290, r.Y + r.H - 470}
}

func aqDiveAngle(i int) float64 { return math.Pi*0.62 - float64(i)*0.31 }

// AqDive : où en est une plongée (f de 0 à 1) : la place du plongeur, sa profondeur, le signe
// « ok », sa tenue, et la place de son moniteur.
func AqDive(i int, f float64) (pos V, depth float64, ok bool, suit float64, mon V) {
	bench := AqDiveBench(i)
	c := AqFosseC()
	ang := aqDiveAngle(i)
	at := func(r float64) V { return c.Add(V{math.Cos(ang) * r, math.Sin(ang) * r}) }
	edge, mid, bot := at(AqFosseR+40), at(330), at(130)
	side := V{-math.Sin(ang), math.Cos(ang)}.Mul(60)
	t := f * 60
	switch {
	case t < 8: // il s'équipe devant le moniteur (ils discutent)
		return bench.Add(V{55, 0}), 0, false, t / 8, bench.Add(V{-45, 0})
	case t < 12: // jusqu'au bord
		g := (t - 8) / 4
		pos = bench.Add(V{55, 0}).Lerp(edge, g)
		return pos, 0, false, 1, pos.Add(side.Mul(-1.6))
	case t < 22: // il descend
		g := (t - 12) / 10
		pos = edge.Lerp(mid, g)
		return pos, 0.5 * g, false, 1, pos.Add(side.Mul(-1.4))
	case t < 25: // à mi-chemin : « ok »
		return mid, 0.5, true, 1, mid.Add(side.Mul(-1.4))
	case t < 33:
		g := (t - 25) / 8
		pos = mid.Lerp(bot, g)
		return pos, 0.5 + 0.5*g, false, 1, pos.Add(side.Mul(-1.4))
	case t < 36: // au fond : « ok »
		return bot, 1, true, 1, bot.Add(side.Mul(-1.4))
	case t < 46: // ils remontent
		g := (t - 36) / 10
		pos = bot.Lerp(edge, g)
		return pos, 1 - g, false, 1, pos.Add(side.Mul(-1.4))
	case t < 50:
		g := (t - 46) / 4
		pos = edge.Lerp(bench.Add(V{55, 0}), g)
		return pos, 0, false, 1, pos.Add(side.Mul(-1.6))
	}
	return bench.Add(V{55, 0}), 0, false, 1 - (t-50)/10, bench.Add(V{-45, 0})
}

func aqDive(b *Bather, lane int, ph float64) V {
	pos, depth, ok, suit, _ := AqDive(lane, ph)
	if b != nil {
		b.Pose = PoseDive
		b.Depth, b.OK, b.Suit = depth, ok, suit
		if suit < 0.05 && ph > 0.5 {
			b.Pose = PoseStand
		}
	}
	return pos
}

// ---------------------------------------------------------------- pour le dessin

// AqZoneOf : la zone n° z.
func (p *Place) AqZoneOf(z int) *AqZone { return p.Aq.Zones[z] }

// AqLaneBusy : quelqu'un sur cette voie.
func (p *Place) AqLaneBusy(z, lane int) bool { return len(p.Aq.Zones[z].Lanes[lane].Occ) > 0 }

// BathersState : états (dessin).
func (b *Bather) Inside() bool  { return b.State == bIn }
func (b *Bather) InCar() bool   { return b.State == bCar }
func (b *Bather) Waiting() bool { return b.State == bZoneQ || b.State == bDeskQ || b.State == bVestQ }

// AqCabUsed : quelqu'un se change dans cette cabine.
func (p *Place) AqCabUsed(i int) bool { return p.Aq.Cabs[i] != nil && p.Aq.Cabs[i].State == bChange }

// AqStaffLane : la voie n° i a son employé (masseur, moniteur).
func (p *Place) AqStaffLane(z, i int) bool { return i < p.AqLanes(z) }

// AquaShowcase : un centre aquatique tout équipé, plein de visiteurs (captures d'écran).
func (g *Game) AquaShowcase() {
	p := g.Place("aqua")
	p.Owned = true
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	for i := 0; i < 30*60*12; i++ {
		p.step(1.0/30, false)
	}
	// (pour les captures : le hammam en panne, son réparateur au travail)
	if zn := p.Aq.Zones[AqHammam]; !zn.Broken {
		zn.Broken, zn.Fix = true, 200
	}
	p.Aq.Zones[AqGrand].Broken = false
	p.aqBusArrive(AqBusSchool) // (et un car de l'école, pour voir les professeurs dans l'eau)
	for i := 0; i < 30*150; i++ {
		p.step(1.0/30, false)
	}
}
