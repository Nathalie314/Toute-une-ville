package sim

import (
	"math"
	"math/rand"
	"sort"
	"strings"

	"ville/tr"
)

// LA PHARMACIE (15/12, après le parc d'attractions ; plan de la conceptrice).
//
// En haut, les laboratoires de l'arrière-boutique : dix paillasses, chacune avec son laborantin, sa
// réserve de plantes et son armoire dans la boutique. La première (offerte, avec son laborantin) fait
// le Sérénix avec la passiflore et la verveine de l'herboristerie (en camion). Les neuf autres
// s'achètent (argent ; leur laborantin : des points d'université) et transforment une plante rare en
// médicament : une plante toutes les 5 minutes, qui donne 10 boîtes.
//
// Les plantes rares, ce sont les explorateurs qui les rapportent (points du collège : 500 le premier,
// 500 de plus pour chacun, 10 au plus) : 10 minutes par voyage, 30 secondes de moins par tranche de
// 100 points du collège (1 minute au moins). Chacun rapporte la plante qui manque le plus.
//
// En bas, la boutique : pas d'étal, mais des armoires (une par médicament), deux comptoirs. Le
// pharmacien et la pharmacienne (10 et 20 points d'université) y servent ; sans eux, c'est le joueur,
// derrière le comptoir. Chaque patient demande 1 à 5 médicaments dont il a besoin, parmi les dix (sans
// regarder ce que la pharmacie a ou sait faire : demande) ; s'il en manque, il paie ce qu'il a eu et
// repart mécontent. La réputation fixe le nombre de patients.

// les plantes rares et les médicaments
const (
	OrchideeBrumes = PharFirst + iota
	MousseArgent
	RacineDragon
	FleurGivre
	LysCimes
	FougereSolaire
	ChampAmbre
	LotusAzur
	BaieNacre
	Serenix
	Brumaline
	Argentol
	Dragonine
	Givrex
	Cimalgine
	Solaris
	Ambrazol
	Azurol
	Nacrelle
	pharEnd
)

// PharN : les paillasses (et les médicaments).
const PharN = 10

// PharMed : le médicament de la paillasse n° k (0 à 9) ; PharPlant : sa plante rare (k ≥ 1).
func PharMed(k int) Item   { return Serenix + Item(k) }
func PharPlant(k int) Item { return OrchideeBrumes + Item(k-1) }

// PharMedK : le n° du médicament (-1 : ce n'en est pas un).
func PharMedK(it Item) int {
	if it >= Serenix && it < Serenix+PharN {
		return int(it - Serenix)
	}
	return -1
}

// PharUse : à quoi sert chaque médicament (aide, fiches).
var PharUse = []string{"Comprimés calmants", "Sirop contre la toux", "Pommade cicatrisante", "Fortifiant", "Contre la fièvre",
	"Contre les maux de tête", "Vitamines", "Pour la digestion", "Gouttes pour les yeux", "Pour la chimiothérapie"} // (18/12, demande : le 10e sert à la chimiothérapie de l'hôpital)

func init() {
	if pharEnd != SapoFirst {
		panic("pharma.go : NItems à mettre à jour (items.go)")
	}
	for i, n := range []string{"Orchidée des brumes", "Mousse d'argent", "Racine de dragon", "Fleur de givre", "Lys des cimes",
		"Fougère solaire", "Champignon d'ambre", "Lotus azur", "Baie de nacre"} {
		Items[OrchideeBrumes+Item(i)] = ItemInfo{n, 500}
	}
	for k, n := range []string{"Sérénix", "Brumaline", "Argentol", "Dragonine", "Givrex", "Cimalgine", "Solaris", "Ambrazol", "Azurol", "Nacrelle"} {
		pr := 15000.0
		if k > 0 {
			pr = niceRound(60000 * math.Pow(1.35, float64(k-1)))
		}
		Items[PharMed(k)] = ItemInfo{n, pr}
	}
}

// ---------------------------------------------------------------- géométrie

const (
	PharW       = 4500.0
	PharTop     = -780.0
	PharWallY   = 760.0  // le mur entre les laboratoires et la boutique
	PharArmY    = 830.0  // le haut des armoires
	PharTakeY   = 945.0  // où l'on se sert dans une armoire
	PharCountY  = 1080.0 // le haut des comptoirs
	PharStandY  = 1035.0 // la place du pharmacien
	PharFrontY  = 1210.0 // le patient servi
	PharQueueDY = 50.0
	PharQueueN  = 6 // patients au plus par comptoir (le servi et cinq derrière)
	PharDoorX   = 2600.0
	PharDoorY   = 1490.0
	PharTrip    = 600.0 // le voyage d'un explorateur : 10 minutes…
	PharTripMin = 60.0  // … 1 minute au moins
	PharTripPts = 100   // points du collège pour 30 secondes de moins
	PharPatient = 150.0 // secondes dans la file avant de repartir fâché
)

// PharColX : le milieu de la colonne n° c (0 à 4) des laboratoires.
func PharColX(c int) float64 { return 1350 + 700*float64(c) }

// PharMachBody : la paillasse n° k (deux rangées de cinq).
func PharMachBody(k int) Rect {
	y := -300.0
	if k >= 5 {
		y = 330
	}
	return Rect{PharColX(k%5) - 130, y, 260, 170}
}

// PharPalBody : la réserve de plantes de la paillasse n° k (au-dessus d'elle ; la première en a deux).
func PharPalBody(k, j int) Rect {
	m := PharMachBody(k)
	x := m.C().X - 75
	if k == 0 {
		x = m.C().X - 165 + float64(j)*180
	}
	return Rect{x, m.Y - 245, 150, 90}
}

// PharArmX : le milieu de l'armoire n° k (dans la boutique, contre le mur).
func PharArmX(k int) float64 { return 1060 + 345*float64(k) }

// PharCounterX : le milieu du comptoir n° i (deux).
func PharCounterX(i int) float64 { return []float64{1900, 3300}[i] }

// PharCounterBody, PharStand (le pharmacien), PharPlayerZone (le joueur qui sert).
func PharCounterBody(i int) Rect { return Rect{PharCounterX(i) - 190, PharCountY, 380, 70} }
func PharStand(i int) V          { return V{PharCounterX(i), PharStandY} }
func PharPlayerZone(i int) Rect  { return Rect{PharCounterX(i) - 95, 975, 190, 90} }

// PharQueueAt : la place n° j de la file du comptoir i (0 : le patient servi).
func PharQueueAt(i, j int) V { return V{PharCounterX(i), PharFrontY + PharQueueDY*float64(j)} }

// PharCamp : le camp des explorateurs (en haut à gauche) ; PharCampAt : la place de l'explorateur n° i.
func PharCamp() Rect          { return Rect{140, -620, 640, 760} }
func PharCampAt(i int) V      { return V{250 + float64(i%5)*100, 20 + float64(i/5)*75} }
func PharTrailEnds() (V, V)   { return V{460, -560}, V{460, PharTop - 120} } // (le sentier vers la forêt)
func PharExplHire() Rect      { return Rect{180, 190, 140, 124} }
func PharExplSpeedSpot() Rect { return Rect{380, 190, 140, 124} } // (30/12 : écartée, les prix en points ne se chevauchent plus)

// pharmaZones : une équipe par paillasse (son laborantin).
var pharmaZones = func() []*ShopZone {
	var zs []*ShopZone
	for k := 0; k < PharN; k++ {
		m := PharMachBody(k)
		ry := m.Y + 6 // (30/12, demande : il attend derrière sa paillasse, pas devant à siffloter)
		zs = append(zs, &ShopZone{ID: "labo_" + itoa(k+1), Name: tr.F("Paillasse {n}", "n", itoa(k+1)), X0: m.C().X - 330, X1: m.C().X + 330, RestY: ry, Costs: []float64{1}})
	}
	return zs
}()

// ---------------------------------------------------------------- l'état

// Pharma : ce qui vit à la pharmacie.
type Pharma struct {
	Patients []*PhaPatient
	Queues   [2][]*PhaPatient
	Servers  [2]*PhaServer // le pharmacien (comptoir 1) et la pharmacienne (comptoir 2), une fois formés
	Expl     []*PhaExplorer
	spawnT   float64
	// (30/12, demande : le joueur n'avait même pas besoin d'aller chercher les boîtes) le patient dont le joueur a
	// pris la commande au comptoir : il va chercher ses boîtes sous les armoires (« Prendre ») et les lui rapporte
	Taken *PhaPatient
	trip0 float64 // (la durée d'un voyage au dernier pas : voir pharExplorers)
}

// PhaServer : un pharmacien.
type PhaServer struct {
	A     *Agent
	State int // 0 au comptoir, 1 va aux armoires, 2 revient, 3 encaisse
	T     float64
	path  []V
	todo  []Item // ce qu'il reste à prendre (une armoire après l'autre)
	cur   *PhaPatient
}

// Busy : il sert un patient (dessin).
func (s *PhaServer) Busy() bool { return s.State != 0 }

// PhaExplorer : un explorateur (T : ce qu'il reste de son voyage ; Wait : il attend au camp).
type PhaExplorer struct {
	T    float64
	Wait bool
	// (30/12, demande : on ne le voyait pas déposer sa plante) au retour, il la porte jusqu'à sa réserve, dans le
	// laboratoire, puis revient au camp ; deliv : 1 il y va, 2 il revient (pas sauvegardé : au chargement, il
	// repart de son camp)
	deliv int
	pos   V
	face  V
	path  []V
	plant Item
	said  float64 // (sa phrase, « J'ai ramené… », pendant quelques secondes)
}

// états d'un patient
const (
	pcCar = iota
	pcWalk
	pcQueue
	pcLeave
	pcGone
)

// PhaPatient : un patient.
type PhaPatient struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	Look      int
	Woman     bool
	State     int
	Wants     []Item // ce dont il a besoin
	Got       []Item // ce qu'on lui a donné
	Done      int    // médicaments déjà cherchés
	Angry     bool
	Counter   int
	serving   bool // quelqu'un s'occupe de lui (sa patience ne baisse pas)
	wait      float64
	pT        float64
	path      []V
	veh       *Vehicle
}

// Visible : hors de sa voiture.
func (c *PhaPatient) Visible() bool { return c.State != pcCar && c.State != pcGone }

// Patience : avant de repartir fâché (1 → 0).
func (c *PhaPatient) Patience(p *Place) float64 { return math.Max(0, 1-c.wait/p.pharPatience()) }

// ---------------------------------------------------------------- construction

// pharUnlockCost : la paillasse n° k (k ≥ 1), avant le coefficient du lieu (règle des paliers).
func pharUnlockCost(k int) float64 { return 20000 * math.Pow(1.6, float64(k-1)) }

// PharLabID : l'achat de la paillasse n° k (k ≥ 1 ; la première est offerte).
func PharLabID(k int) string { return "paillasse_" + itoa(k+1) }

func newPharma(g *Game) *Place {
	W := PharW
	p := &Place{ID: "pharma", Name: "La pharmacie", W: W, H: 1800, Top: PharTop, g: g, rng: rand.New(rand.NewSource(97)),
		Rep: 3, Price: 1, SellMult: 1, RepGain: 0.03}
	p.Pha = &Pharma{spawnT: 3}
	p.Gate = V{PharDoorX, roadY + 40}
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Inside = V{PharDoorX, PharDoorY - 60}
	p.RestSpot = V{W - 300, 1300}
	off := Rect{-1000, -1000, 0, 0}
	for k := 0; k < PharN; k++ {
		team := "labo_" + itoa(k+1)
		unl := ""
		if k > 0 {
			unl = PharLabID(k)
		}
		ins := []Item{Passiflore, Verveine}
		if k > 0 {
			ins = []Item{PharPlant(k)}
		}
		for j, it := range ins {
			b := PharPalBody(k, j)
			s := &Station{ID: "palette_" + itoa(int(it)), Name: "Réserve : " + Items[it].Name, Kind: Pallet, Item: it, PileMax: 40, Unlock: unl, Team: team}
			if k > 0 {
				s.PileMax = 20
			}
			s.Body = b
			s.Zone = Rect{b.X - 5, b.Y + b.H + 12, b.W + 10, 80}
			p.Stations = append(p.Stations, s)
		}
		mb := PharMachBody(k)
		cx := mb.C().X
		m := &Station{ID: "paillasse_" + itoa(k+1), Name: tr.F("Paillasse : {med}", "med", Items[PharMed(k)].Name), Kind: Machine, Item: PharMed(k), Inputs: ins,
			Time: 20, PileMax: 12, BufMax: 10, Unlock: unl, Team: team}
		if k > 0 { // une plante rare : 5 minutes de travail, 10 boîtes
			m.Time, m.Yield, m.BufMax, m.PileMax = 300, 10, 3, 20
		}
		m.Body = mb
		m.Zone = Rect{cx - 140, mb.Y + mb.H + 18, 130, 90}
		m.OutZone = Rect{cx + 10, mb.Y + mb.H + 18, 130, 90}
		p.Stations = append(p.Stations, m)
		ax := PharArmX(k)
		a := &Station{ID: "armoire_" + itoa(k+1), Name: tr.F("Armoire : {med}", "med", Items[PharMed(k)].Name), Kind: Shelf, Item: PharMed(k), StockMax: 20, Unlock: unl, Team: team}
		a.Body = Rect{ax - 120, PharArmY, 240, 80}
		a.Zone = Rect{ax - 115, 625, 230, 75} // (remplie par derrière, depuis le laboratoire)
		a.Spot = V{ax, PharTakeY}
		a.Pad = Rect{ax - 60, 1300, 120, 104} // (31/12 : la base de son drone, en bas de la boutique, sous les comptoirs)
		p.Stations = append(p.Stations, a)
	}
	for i := 0; i < 2; i++ {
		p.Stations = append(p.Stations, &Station{ID: "comptoir_" + itoa(i+1), Name: "Comptoir", Kind: Trash, Built: true, Body: PharCounterBody(i), Zone: off})
	}
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{640, 470, 84, 76} // (30/12, demande : dans l'herbe, entre la zone du joueur et la pharmacie)
	trash.Zone = Rect{620, 425, 124, 150}
	p.Stations = append(p.Stations, trash)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)
	for k := 1; k < PharN; k++ {
		mb := PharMachBody(k)
		c := mb.C()
		p.Unlocks = append(p.Unlocks, &Unlock{ID: PharLabID(k), Name: tr.F("Paillasse : {med}", "med", Items[PharMed(k)].Name), Cost: pharUnlockCost(k),
			Zone: Rect{c.X - 90, c.Y - 65, 180, 130},
			Hint: tr.F("Elle transforme la {plante} (rapportée par les explorateurs) en {med} : une plante toutes les 5 minutes, 10 boîtes. Son laborantin se forme avec des points d'université.",
				"plante", lowerFirst(Items[PharPlant(k)].Name), "med", Items[PharMed(k)].Name)})
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}
	// --- améliorations
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("etals"), Name: "Armoires plus grandes", Max: 6, Base: 4000, Mult: 2.3, Desc: func(l int) string {
			return tr.F("Chaque armoire contient {n} boîtes.", "n", itoa(shelfN(20, l)))
		}},
	}
	shelvesTo100From(p.ups[0], 20)
	for i := 1; i < PharN; i++ {
		p.ups = append(p.ups, &Upgrade{Key: k(teamKey("labo_" + itoa(i+1))), Name: tr.F("Laborantin : {med}", "med", Items[PharMed(i)].Name), Max: 1,
			Costs: []float64{10 * float64(i)}, Pts: "formation",
			Desc: func(int) string {
				return "Il fait tourner sa paillasse : il y porte les plantes rares, puis range les boîtes dans l'armoire."
			}})
	}
	p.ups = append(p.ups,
		&Upgrade{Key: k("pharmacien"), Name: "Pharmacien", Max: 1, Costs: []float64{10}, Pts: "formation",
			Desc: func(int) string {
				return "Il sert les patients au premier comptoir : il va chercher leurs médicaments dans les armoires."
			}},
		&Upgrade{Key: k("pharmacienne"), Name: "Pharmacienne", Max: 1, Costs: []float64{20}, Pts: "formation",
			Desc: func(int) string {
				return "Elle sert les patients au second comptoir : elle va chercher leurs médicaments dans les armoires."
			}})
	var ex []float64
	for i := 1; i <= 10; i++ {
		ex = append(ex, float64(500*i))
	}
	var sp []float64
	for i := 0; i < (PharTrip-PharTripMin)/30; i++ {
		sp = append(sp, PharTripPts)
	}
	p.ups = append(p.ups,
		&Upgrade{Key: k("explorateurs"), Name: "Explorateur", Max: 10, Costs: ex, Pts: "marketing",
			Desc: func(int) string {
				return "Il part chercher les plantes rares des paillasses et rapporte celle qui manque le plus."
			}},
		&Upgrade{Key: k("explo_vit"), Name: "Explorateurs plus rapides", Max: len(sp), Costs: sp, Pts: "marketing",
			Desc: func(l int) string {
				return tr.F("Un voyage dure {t}.", "t", pharDur(pharTripT(l)))
			}})
	// --- les cases au sol
	p.Spots = append(p.Spots,
		&Spot{ID: "etals", Label: "Armoires +", Zone: Rect{830, PharArmY - 10, 110, 124}, Done: func(l int) string {
			return tr.F("Armoires agrandies : {n} boîtes !", "n", itoa(shelfN(20, l)))
		}},
		&Spot{ID: "pharmacien", Label: "Pharmacien", Zone: Rect{PharCounterX(0) - 360, 975, 140, 124}, Done: func(int) string { return "Le pharmacien est arrivé !" }},
		&Spot{ID: "pharmacienne", Label: "Pharmacienne", Zone: Rect{PharCounterX(1) - 360, 975, 140, 124}, Done: func(int) string { return "La pharmacienne est arrivée !" }},
		&Spot{ID: "explorateurs", Label: "Explorateur", Zone: PharExplHire(), Done: func(l int) string {
			return tr.F("{n} explorateur(s) !", "n", itoa(l))
		}},
		&Spot{ID: "explo_vit", Label: "Voyages plus courts", Zone: PharExplSpeedSpot(), Done: func(l int) string {
			return tr.F("Un voyage dure maintenant {t} !", "t", pharDur(pharTripT(l)))
		}})
	for i := 1; i < PharN; i++ {
		pb := PharPalBody(i, 0)
		team := "labo_" + itoa(i+1)
		p.Spots = append(p.Spots, &Spot{ID: teamKey(team), Label: "Laborantin", Team: team, Zone: Rect{pb.X + pb.W + 30, pb.Y - 15, 140, 124},
			Done: func(int) string { return "Laborantin formé !" }})
	}
	// (31/12, demande : les remèdes de la clinique vétérinaire — Givrex, Cimalgine, Ambrazol — partent comme partout :
	// un drone par armoire, le quai entre la boutique et la route, à droite de l'entrée)
	p.dock("quai_veto", "veto", PharDoorX+400)
	p.ups = append(p.ups, p.droneUpgrades(2)...)
	for _, st := range p.Stations {
		if st.Kind == Shelf {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return "Drone acheté pour l'armoire « " + Items[it].Name + " » !" }})
		}
	}
	p.setupYard(-620)
	p.setupParking()
	return p
}

// pharTripT : la durée d'un voyage avec ce niveau d'« explorateurs plus rapides ».
func pharTripT(l int) float64 { return math.Max(PharTripMin, PharTrip-30*float64(l)) }

// PharTripNow : la durée d'un voyage maintenant.
func (p *Place) PharTripNow() float64 { return pharTripT(p.g.Levels[p.key("explo_vit")]) }

// pharDur : « 9 min 30 s ».
func pharDur(t float64) string {
	m, s := int(t)/60, int(t)%60
	if s == 0 {
		return tr.F("{m} min", "m", itoa(m))
	}
	return tr.F("{m} min {s} s", "m", itoa(m), "s", itoa(s))
}

// phaSpotVisible : tant qu'il reste à acheter ; un laborantin, une fois sa paillasse achetée ; les
// voyages plus courts, une fois le premier explorateur parti.
func (p *Place) phaSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	if sp.Team != "" {
		return p.ZoneOpen(sp.Team)
	}
	if sp.ID == "explo_vit" {
		return p.g.Levels[p.key("explorateurs")] > 0
	}
	if sp.Shelf != nil { // (le drone d'une armoire : si la clinique vétérinaire peut un jour prendre ce remède)
		return p.g.Levels[u.Key] > 0 || (sp.Shelf.Built && p.dockEver(sp.Shelf))
	}
	return true
}

// PharHas : la paillasse n° k est-elle achetée ?
func (p *Place) PharHas(k int) bool { return k == 0 || p.unlockDone(PharLabID(k)) }

// PharStars : les étoiles (1 à 5).
func (p *Place) PharStars() int { return max(1, min(5, int(math.Floor(p.Rep+1e-9)))) }

// PharMaxPatients : 2 + 2 par étoile (12 au plus : les deux files).
func (p *Place) PharMaxPatients() int { return min(2*PharQueueN, 2+2*p.PharStars()) }

func (p *Place) pharPatience() float64 { return PharPatient * (1 + p.ptsF("pts_patience")) }
func (p *Place) pharWalk() float64     { return 210 * (1 + p.ptsF("pts_ent_vit")) }
func (p *Place) pharTakeT() float64    { return 0.6 / (1 + 2*p.ptsF("pts_caisse")) }

// PharServerHired : le pharmacien (0) ou la pharmacienne (1) est-il formé ?
func (p *Place) PharServerHired(i int) bool {
	return p.g.Levels[p.key([]string{"pharmacien", "pharmacienne"}[i])] > 0
}

// PharArmoire : l'armoire du médicament n° k.
func (p *Place) PharArmoire(k int) *Station { return p.Station("armoire_" + itoa(k+1)) }

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepPharma(dt float64, active bool) {
	g := p.g
	ph := p.Pha
	if !p.Owned {
		return
	}
	if g.Levels[p.key(teamKey("labo_1"))] < 1 { // (le premier laborantin est offert)
		g.Levels[p.key(teamKey("labo_1"))] = 1
	}
	p.pharExplorers(dt)
	for _, w := range p.Workers { // (30/12, demande : derrière sa paillasse, il travaille pendant qu'elle fabrique)
		w.labWork = false
		if strings.HasPrefix(w.Team, "labo_") {
			if m := p.Station("paillasse_" + w.Team[5:]); m != nil && m.Built && m.Timer > 0 {
				w.labWork = true
			}
		}
	}
	// les pharmaciens
	for i := 0; i < 2; i++ {
		if p.PharServerHired(i) && ph.Servers[i] == nil {
			look := 52000 + i*7
			if i == 1 {
				look = 52001 // (une pharmacienne)
			}
			ph.Servers[i] = &PhaServer{A: &Agent{Kind: WorkerAgent, Pos: PharStand(i), Face: V{0, 1}, Look: look}}
			g.emit(Event{Kind: EvHire, Pos: PharStand(i)})
		}
	}
	robbed := p.robbed() // (des voleurs : personne n'arrive, les pharmaciens lèvent les bras)
	// un nouveau patient
	ph.spawnT -= dt
	if ph.spawnT <= 0 && !robbed {
		ph.spawnT = (5 + 5*p.rand()) / p.RepFactor()
		n := 0
		for _, c := range ph.Patients {
			if c.State != pcGone {
				n++
			}
		}
		if n < p.PharMaxPatients() {
			p.pharSpawn()
		}
	}
	for _, c := range ph.Patients {
		c.serving = false
	}
	for i := 0; i < 2 && !robbed; i++ {
		p.pharCounter(i, dt, active)
	}
	for _, c := range ph.Patients {
		p.pharPatientStep(c, dt)
	}
	alive := ph.Patients[:0]
	for _, c := range ph.Patients {
		if c.State != pcGone {
			alive = append(alive, c)
		}
	}
	ph.Patients = alive
}

// pharSpawn : une voiture arrive (comme au restaurant japonais).
func (p *Place) pharSpawn() {
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used && !s.Bike {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return
	}
	s := free[p.rng.Intn(len(free))]
	s.used = true
	look := p.rng.Intn(1 << 20)
	v := &Vehicle{Kind: VCar, Look: look, Rider: true, spot: s, speed: 300}
	entry := p.ParkEntry()
	if s.Pos.X > p.W/2 {
		entry = p.ParkExit()
	}
	if p.rng.Intn(2) == 0 {
		v.Pos, v.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		v.Pos, v.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	v.path = append(v.path, V{entry, ParkAisle}, V{s.Pos.X, ParkAisle}, s.Pos)
	v.Dir = v.path[0].Sub(v.Pos).Norm()
	p.Vehicles = append(p.Vehicles, v)
	c := &PhaPatient{Pos: s.Pos, Face: V{0, -1}, Look: look, Woman: look%3 != 0, State: pcCar, veh: v, Counter: -1}
	n := 1 + p.rng.Intn(5) // (1 à 5 médicaments, parmi les dix : ce dont il a besoin)
	for i := 0; i < n; i++ {
		c.Wants = append(c.Wants, PharMed(p.rng.Intn(PharN)))
	}
	sort.Slice(c.Wants, func(a, b int) bool { return c.Wants[a] < c.Wants[b] })
	p.Pha.Patients = append(p.Pha.Patients, c)
}

func (c *PhaPatient) walk(dt float64) bool {
	c.Moving = false
	for len(c.path) > 0 {
		to := c.path[0]
		v := to.Sub(c.Pos)
		if v.Len() < 2 {
			c.Pos = to
			c.path = c.path[1:]
			continue
		}
		step := 150 * dt
		if step >= v.Len() {
			c.Pos = to
			c.path = c.path[1:]
		} else {
			c.Pos = c.Pos.Add(v.Norm().Mul(step))
		}
		c.Face = v.Norm()
		c.Moving = true
		c.WalkT += dt
		return false
	}
	return true
}

// pharQueueIdx : sa place dans la file de son comptoir (-1 : pas dans une file).
func (p *Place) pharQueueIdx(c *PhaPatient) int {
	if c.Counter < 0 {
		return -1
	}
	for j, q := range p.Pha.Queues[c.Counter] {
		if q == c {
			return j
		}
	}
	return -1
}

func (p *Place) pharPatientStep(c *PhaPatient, dt float64) {
	ph := p.Pha
	_, _, gx := p.ParkX()
	switch c.State {
	case pcCar:
		if c.veh != nil && c.veh.State == 1 {
			// le comptoir où la file est la plus courte (s'il y a de la place)
			best := -1
			for i := 0; i < 2; i++ {
				if len(ph.Queues[i]) < PharQueueN && (best < 0 || len(ph.Queues[i]) < len(ph.Queues[best])) {
					best = i
				}
			}
			if best < 0 {
				c.State = pcGone
				p.depart(c.veh)
				return
			}
			c.Counter = best
			j := len(ph.Queues[best])
			ph.Queues[best] = append(ph.Queues[best], c)
			s := c.veh.spot
			c.Pos = s.Pos
			to := PharQueueAt(best, j)
			c.path = []V{{s.Pos.X, ParkAisle - 30}, {gx, ParkAisle - 30}, {gx, ParkTop - 20}, {gx, PharDoorY + 40}, {gx, PharDoorY - 40}, {to.X + 120, PharDoorY - 40}, {to.X + 120, to.Y}, to}
			c.State = pcWalk
		}
	case pcWalk:
		if c.walk(dt) {
			c.State = pcQueue
			c.Face = V{0, -1}
		}
	case pcQueue:
		j := p.pharQueueIdx(c)
		to := PharQueueAt(c.Counter, j)
		if len(c.path) == 0 && c.Pos.Sub(to).Len() > 2 {
			c.path = []V{to}
		}
		if c.walk(dt) {
			c.Face = V{0, -1}
		}
		if !c.serving {
			c.wait += dt
			if c.wait > p.pharPatience() { // personne pour le servir : il s'en va, fâché, sans rien
				c.Angry = true
				p.reputation(-0.1)
				p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
				p.pharLeave(c)
			}
		}
	case pcLeave:
		if c.walk(dt) {
			c.State = pcGone
			if c.veh != nil {
				p.depart(c.veh)
			}
		}
	}
}

// pharFlee : des voleurs : les patients s'en vont sans rien payer (sans toucher à la réputation).
func (p *Place) pharFlee() {
	for _, c := range p.Pha.Patients {
		if c.State == pcWalk || c.State == pcQueue {
			c.Got, c.Wants = nil, nil
			p.pharLeave(c)
		}
	}
	for _, s := range p.Pha.Servers {
		if s != nil {
			s.A.Moving = false
		}
	}
}

// pharLeave : il quitte la file et repart vers sa voiture.
func (p *Place) pharLeave(c *PhaPatient) {
	ph := p.Pha
	if c.Counter >= 0 {
		q := ph.Queues[c.Counter][:0]
		for _, o := range ph.Queues[c.Counter] {
			if o != c {
				q = append(q, o)
			}
		}
		ph.Queues[c.Counter] = q
	}
	if c.State == pcCar || c.State == pcGone {
		return
	}
	_, _, gx := p.ParkX()
	side := c.Pos.X - 120
	c.State = pcLeave
	c.path = []V{{side, c.Pos.Y}, {side, PharDoorY - 40}, {gx, PharDoorY - 40}, {gx, PharDoorY + 40}, {gx, ParkTop - 20}}
	if c.veh != nil {
		s := c.veh.spot
		c.path = append(c.path, V{gx, ParkAisle - 30}, V{s.Pos.X, ParkAisle - 30}, s.Pos)
	}
}

// pharFront : le patient arrivé au comptoir i (nil : personne).
func (p *Place) pharFront(i int) *PhaPatient {
	q := p.Pha.Queues[i]
	if len(q) == 0 {
		return nil
	}
	c := q[0]
	if c.State != pcQueue || len(c.path) > 0 || c.Pos.Sub(PharQueueAt(i, 0)).Len() > 3 {
		return nil
	}
	return c
}

// PharWaiting : un patient attend-il au comptoir i ? (l'aide)
func (p *Place) PharWaiting(i int) bool { return p.Pha != nil && p.pharFront(i) != nil }

// pharCounter : le comptoir i : son pharmacien, ou le joueur derrière lui.
func (p *Place) pharCounter(i int, dt float64, active bool) {
	g := p.g
	if s := p.Pha.Servers[i]; s != nil {
		p.pharServerStep(s, i, dt)
		return
	}
	ph := p.Pha
	if ph.Taken != nil && (ph.Taken.State != pcQueue || ph.Taken.Counter == i && ph.Servers[i] != nil) {
		ph.Taken = nil // (il est parti, ou le pharmacien de ce comptoir est arrivé)
	}
	pl := g.Player
	if !active || pl == nil || pl.Moving || !PharPlayerZone(i).Has(pl.Pos) {
		return
	}
	if c := ph.Taken; c != nil && c.Counter == i {
		// de retour au comptoir : il donne ce qu'il rapporte (tout ou en partie) ; s'il n'y a plus rien à aller
		// chercher, le patient paie ce qu'il a eu
		got := false
		for _, it := range c.Wants {
			if pl.count(it) > 0 && countItem(c.Got, it) < countItem(c.Wants, it) {
				got = true
			}
		}
		if !got && p.pharCanFetch(c) {
			return
		}
		var order []Item
		for _, it := range c.Wants { // (dans l'ordre de sa liste : les coches au-dessus de sa tête)
			if pl.remove(it) {
				order = append(order, it)
			}
		}
		c.Got, c.Done = order, len(c.Wants)
		ph.Taken = nil
		p.pharPay(c)
		return
	}
	if ph.Taken != nil {
		return // (une commande à la fois)
	}
	c := p.pharFront(i)
	if c == nil {
		return
	}
	c.serving = true // (il prend sa commande : le patient attend sans s'impatienter)
	ph.Taken = c
	p.pharSortWants(c, PharCounterX(i))
}

// pharWantsTaken : combien de boîtes de ce médicament le joueur doit encore aller chercher pour la commande prise au
// comptoir (en comptant ce qu'il porte déjà).
func (p *Place) pharWantsTaken(it Item) int {
	c := p.Pha.Taken
	if c == nil || p.g.Player == nil {
		return 0
	}
	return countItem(c.Wants, it) - p.g.Player.count(it)
}

// pharCanFetch : reste-t-il, dans les armoires, une boîte qu'il demande et que le joueur n'a pas encore ?
func (p *Place) pharCanFetch(c *PhaPatient) bool {
	for _, it := range c.Wants {
		if p.pharWantsTaken(it) > 0 && p.pharHas(it) {
			return true
		}
	}
	return false
}

func countItem(l []Item, it Item) int {
	n := 0
	for _, x := range l {
		if x == it {
			n++
		}
	}
	return n
}

// pharServerStep : le pharmacien prend le patient du comptoir, va aux armoires, revient, encaisse.
func (p *Place) pharServerStep(s *PhaServer, i int, dt float64) {
	a := s.A
	move := func() bool {
		a.Moving = false
		for len(s.path) > 0 {
			v := s.path[0].Sub(a.Pos)
			if v.Len() < 2 {
				a.Pos = s.path[0]
				s.path = s.path[1:]
				continue
			}
			st := p.pharWalk() * dt
			if st >= v.Len() {
				a.Pos = s.path[0]
				s.path = s.path[1:]
			} else {
				a.Pos = a.Pos.Add(v.Norm().Mul(st))
			}
			a.Face = v.Norm()
			a.Moving = true
			a.WalkT += dt
			return false
		}
		return true
	}
	next := func() { // vers l'armoire suivante, ou de retour au comptoir
		for len(s.todo) > 0 && !p.pharHas(s.todo[0]) { // (30/12 : une armoire pas construite ou vide, il n'y va pas : il sait qu'il n'en a pas)
			s.todo = s.todo[1:]
			s.cur.Done++
		}
		if len(s.todo) > 0 {
			x := PharArmX(PharMedK(s.todo[0]))
			s.path = []V{{a.Pos.X, PharTakeY}, {x, PharTakeY}}
			s.State = 1
		} else {
			s.path = []V{{a.Pos.X, PharTakeY}, {PharCounterX(i), PharTakeY}, PharStand(i)}
			s.State = 2
		}
	}
	if s.cur != nil && s.cur.State != pcQueue { // (il est parti)
		s.cur = nil
		a.Carry = nil
		s.todo = nil
		s.State = 2
		s.path = []V{{a.Pos.X, PharTakeY}, {PharCounterX(i), PharTakeY}, PharStand(i)}
	}
	if s.cur != nil {
		s.cur.serving = true
	}
	switch s.State {
	case 0:
		if move() {
			a.Face = V{0, 1}
		}
		c := p.pharFront(i)
		if c == nil {
			return
		}
		s.cur = c
		c.serving = true
		p.pharSortWants(c, PharCounterX(i))
		s.todo = append([]Item(nil), c.Wants...)
		next()
	case 1:
		if !move() {
			return
		}
		a.Face = V{0, -1}
		s.T += dt
		if s.T < p.pharTakeT() {
			return
		}
		s.T = 0
		it := s.todo[0]
		s.todo = s.todo[1:]
		if ar := p.PharArmoire(PharMedK(it)); ar != nil && ar.Built && ar.Stock > 0 {
			ar.Stock--
			s.cur.Got = append(s.cur.Got, it)
			a.Carry = append(a.Carry, it)
			p.g.emit(Event{Kind: EvTake, Pos: ar.Spot, It: it})
		}
		s.cur.Done++
		if len(s.todo) > 0 && s.todo[0] == it {
			return // (encore une boîte dans la même armoire)
		}
		next()
	case 2:
		if !move() {
			return
		}
		a.Face = V{0, 1}
		if s.cur == nil {
			s.State = 0
			return
		}
		s.State, s.T = 3, 0
	case 3:
		s.T += dt
		if s.T >= 3*p.pharTakeT() {
			p.pharPay(s.cur)
			s.cur = nil
			a.Carry = nil
			s.State = 0
		}
	}
}

// pharHas : l'armoire de ce médicament est construite et en a.
func (p *Place) pharHas(it Item) bool {
	ar := p.PharArmoire(PharMedK(it))
	return ar != nil && ar.Built && ar.Stock > 0
}

// pharSortWants : (30/12, demande : il allait d'une armoire à l'autre, de gauche à droite, au hasard de la liste) les
// médicaments du patient, rangés dans l'ordre du chemin : d'abord le bout le plus proche du comptoir (cx), puis
// l'autre. Seules comptent les armoires où il ira.
func (p *Place) pharSortWants(c *PhaPatient, cx float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, it := range c.Wants {
		if p.pharHas(it) {
			x := PharArmX(PharMedK(it))
			lo, hi = math.Min(lo, x), math.Max(hi, x)
		}
	}
	up := math.IsInf(lo, 1) || math.Abs(cx-lo) <= math.Abs(cx-hi)
	sort.SliceStable(c.Wants, func(a, b int) bool {
		xa, xb := PharArmX(PharMedK(c.Wants[a])), PharArmX(PharMedK(c.Wants[b]))
		if up {
			return xa < xb
		}
		return xa > xb
	})
}

// pharPay : il paie ce qu'il a eu ; content s'il a tout, sinon fâché.
func (p *Place) pharPay(c *PhaPatient) {
	g := p.g
	bill := 0.0
	for _, it := range c.Got {
		bill += Items[it].Price
	}
	if bill > 0 {
		g.earn(bill*g.priceMult(p)*p.SellMult, c.Pos.Add(V{Y: -80}), p.ID)
	}
	p.Served++
	if len(c.Got) >= len(c.Wants) {
		p.reputation(p.RepGain)
		g.Stats.Happy++
	} else {
		c.Angry = true
		p.reputation(-0.06)
		g.Stats.Angry++
		g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
	}
	p.pharLeave(c)
}

// ---------------------------------------------------------------- les explorateurs

// pharRareBuilt : une paillasse à plante rare est-elle achetée ?
func (p *Place) pharRareBuilt() bool {
	for k := 1; k < PharN; k++ {
		if p.PharHas(k) {
			return true
		}
	}
	return false
}

// pharDeliver : un explorateur rapporte la plante rare qui manque le plus (faux : toutes les réserves sont pleines).
func (p *Place) pharDeliver() bool {
	best := p.pharNeediest()
	if best == nil {
		return false
	}
	best.Pile++
	p.g.made(best.Item)
	return true
}

// PharExplPlant : (30/12) la plante qu'un explorateur rapporterait s'il arrivait maintenant (celle qui manque le
// plus ; -1 : aucune), pour la dessiner dans ses bras sur le chemin du retour.
func (p *Place) PharExplPlant() Item {
	if s := p.pharNeediest(); s != nil {
		return s.Item
	}
	return -1
}

// pharNeediest : la réserve de plante rare la moins remplie (nil : toutes pleines, ou aucune paillasse achetée).
func (p *Place) pharNeediest() *Station {
	var best *Station
	for k := 1; k < PharN; k++ {
		if !p.PharHas(k) {
			continue
		}
		s := p.pallet(PharPlant(k))
		if s == nil || s.Pile >= s.PileMax {
			continue
		}
		if best == nil || float64(s.Pile)/float64(s.PileMax) < float64(best.Pile)/float64(best.PileMax) {
			best = s
		}
	}
	return best
}

func (p *Place) pharExplorers(dt float64) {
	ph := p.Pha
	n := min(10, p.g.Levels[p.key("explorateurs")])
	trip := p.PharTripNow()
	for len(ph.Expl) < n {
		ph.Expl = append(ph.Expl, &PhaExplorer{T: trip})
		p.g.emit(Event{Kind: EvHire, Pos: PharCampAt(len(ph.Expl) - 1)})
	}
	rare := p.pharRareBuilt()
	if ph.trip0 > 0 && trip != ph.trip0 { // (30/12 : des voyages plus courts achetés : chacun garde où il en est de son
		for _, e := range ph.Expl { // voyage, au lieu de réapparaître au camp comme un nouvel explorateur)
			if !e.Wait {
				e.T *= trip / ph.trip0
			}
		}
	}
	ph.trip0 = trip
	for i, e := range ph.Expl {
		e.T = math.Min(e.T, trip)
		if !rare {
			e.T, e.Wait = trip, true // (rien à chercher : il attend au camp)
			continue
		}
		if e.Wait && e.T >= trip { // (il repart)
			e.Wait = false
		}
		e.said = math.Max(0, e.said-dt)
		if e.deliv > 0 {
			p.pharExplWalk(i, e, dt, trip)
			continue
		}
		if e.Wait {
			if p.pharNeediest() != nil {
				e.Wait = false
				p.pharExplGo(i, e)
			}
			continue
		}
		e.T -= dt
		if e.T <= 0 {
			if p.pharNeediest() != nil {
				p.pharExplGo(i, e)
			} else {
				e.T, e.Wait = 0, true // (les réserves sont pleines : il attend au camp)
			}
		}
	}
}

// LabWork : (pharmacie) sa paillasse fabrique, il y travaille.
func (a *Agent) LabWork() bool { return a.labWork }

// PharExplDoor : la porte du laboratoire, côté camp (le mur de gauche, entre les deux rangées de paillasses).
func PharExplDoor() V { return V{960, 35} }

// pharExplGo : il part du camp porter sa plante à la réserve qui en manque le plus.
func (p *Place) pharExplGo(i int, e *PhaExplorer) {
	pal := p.pharNeediest()
	e.T, e.deliv, e.plant, e.pos = 0, 1, pal.Item, PharCampAt(i)
	b := pal.Body
	ax, ay := b.C().X, b.Y+b.H+40
	gx := math.Max(1000, ax-350) // (par l'allée entre deux paillasses)
	d := PharExplDoor()
	e.path = []V{{d.X - 60, d.Y}, {d.X + 30, d.Y}, {gx, d.Y}, {gx, ay}, {ax, ay}}
}

// pharExplWalk : il marche vers la réserve (il y dépose sa plante et le dit), puis revient au camp.
func (p *Place) pharExplWalk(i int, e *PhaExplorer, dt, trip float64) {
	moving := false
	var wt float64
	if !walkPath(&e.pos, &e.face, &moving, &wt, &e.path, 170, dt) {
		return
	}
	if e.deliv == 1 {
		pal := p.pallet(e.plant)
		if pal == nil || pal.Pile >= pal.PileMax {
			pal = p.pharNeediest() // (pleine entre-temps : une autre réserve)
		}
		if pal != nil {
			pal.Pile++
			p.g.made(pal.Item)
			e.plant = pal.Item
			e.said = 4
			p.g.emit(Event{Kind: EvDrop, Pos: pal.Body.C(), It: pal.Item})
		}
		e.deliv = 2
		d := PharExplDoor()
		e.path = []V{{e.pos.X, e.pos.Y}, {math.Max(1000, e.pos.X-350), e.pos.Y}, {math.Max(1000, e.pos.X-350), d.Y}, {d.X + 30, d.Y}, {d.X - 60, d.Y}, PharCampAt(i)}
		if p.pallet(e.plant) != nil {
			b := p.pallet(e.plant).Body
			gx := math.Max(1000, b.C().X-350)
			e.path = []V{{gx, e.pos.Y}, {gx, d.Y}, {d.X + 30, d.Y}, {d.X - 60, d.Y}, PharCampAt(i)}
		}
		return
	}
	e.deliv, e.T, e.face = 0, trip, V{0, 1} // (de retour au camp : il repart)
}

// PharExplWalking : où en est-il de sa livraison (0 : il n'en fait pas ; 1 : il porte sa plante à la réserve ;
// 2 : il revient au camp), sa position, sa direction.
func (p *Place) PharExplWalking(i int) (int, V, V) {
	e := p.Pha.Expl[i]
	return e.deliv, e.pos, e.face
}

// PharExplCarry : la plante qu'il a dans les bras (-1 : aucune).
func (p *Place) PharExplCarry(i int) Item {
	e := p.Pha.Expl[i]
	switch {
	case e.deliv == 1:
		return e.plant
	case e.deliv == 0 && !e.Wait:
		if _, _, back := p.PharExplorerAt(i); back {
			return p.PharExplPlant()
		}
	}
	return -1
}

// PharExplSays : sa phrase en déposant sa plante (« » : il ne dit rien).
func (p *Place) PharExplSays(i int) string {
	e := p.Pha.Expl[i]
	if e.said <= 0 || PharRareK(e.plant) < 0 {
		return ""
	}
	return []string{"J'ai ramené une orchidée des brumes !", "J'ai ramené de la mousse d'argent !", "J'ai ramené une racine de dragon !",
		"J'ai ramené une fleur de givre !", "J'ai ramené un lys des cimes !", "J'ai ramené une fougère solaire !",
		"J'ai ramené un champignon d'ambre !", "J'ai ramené un lotus azur !", "J'ai ramené une baie de nacre !"}[PharRareK(e.plant)]
}

// PharRareK : le n° (0 à 8) de cette plante rare (-1 : ce n'en est pas une).
func PharRareK(it Item) int {
	if it >= OrchideeBrumes && it < OrchideeBrumes+9 {
		return int(it - OrchideeBrumes)
	}
	return -1
}

// PharExplLeft : (30/12, demande) le temps avant le retour de l'explorateur n° i (0 : il est au camp).
func (p *Place) PharExplLeft(i int) float64 {
	e := p.Pha.Expl[i]
	if e.deliv > 0 || e.Wait || e.T >= p.PharTripNow()-0.01 {
		return 0
	}
	return e.T
}

// PharExplWhy : pourquoi l'explorateur n° i attend au camp (30/12, demande : on ne comprenait pas qu'il ne fasse
// rien) : 0 il n'attend pas ; 1 aucune paillasse à plante rare n'est achetée ; 2 les réserves sont pleines.
func (p *Place) PharExplWhy(i int) int {
	e := p.Pha.Expl[i]
	switch {
	case !p.pharRareBuilt():
		return 1
	case e.Wait && e.T < p.PharTripNow():
		return 2
	}
	return 0
}

// PharExplorerAt : où dessiner l'explorateur n° i (vis : visible ; back : il revient avec sa plante).
func (p *Place) PharExplorerAt(i int) (pos V, vis, back bool) {
	e := p.Pha.Expl[i]
	if e.deliv > 0 {
		return e.pos, true, false
	}
	trip := p.PharTripNow()
	home := PharCampAt(i)
	if e.Wait || e.T >= trip-0.01 {
		return home, true, false
	}
	a, b := PharTrailEnds()
	const walk = 12.0 // (12 secondes de marche à l'aller et au retour)
	gone := trip - e.T
	switch {
	case gone < walk:
		f := gone / walk
		if f < 0.3 {
			return home.Add(a.Sub(home).Mul(f / 0.3)), true, false
		}
		return a.Add(b.Sub(a).Mul((f - 0.3) / 0.7)), true, false
	case e.T < walk:
		f := 1 - e.T/walk
		if f < 0.7 {
			return b.Add(a.Sub(b).Mul(f / 0.7)), true, true
		}
		return a.Add(home.Sub(a).Mul((f - 0.7) / 0.3)), true, true
	}
	return V{}, false, false
}

// PharOffline : en ton absence, les explorateurs ont continué leurs voyages.
func (p *Place) PharOffline(secs float64) {
	if !p.Owned || !p.pharRareBuilt() {
		return
	}
	n := int(secs/p.PharTripNow()) * min(10, p.g.Levels[p.key("explorateurs")])
	for i := 0; i < n && p.pharDeliver(); i++ {
	}
}

// ---------------------------------------------------------------- points d'école

func (p *Place) pharPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x3 := func(n int) string { return pctVal(3 * n) }
	add("pts_mac_vit", "ouvrier", "Laborantins", "Paillasses : vitesse", "Les paillasses travaillent plus vite (+3 % par point ; elles consomment autant).", x3)
	add("pts_mac_rent", "ouvrier", "Laborantins", "Paillasses : rentabilité", "Chaque fabrication peut être gratuite : elle ne consomme alors aucune plante.", rentVal)
	add("pts_ent_vit", "ouvrier", "Entraînement", "Vitesse de marche", "Les laborantins, le pharmacien et la pharmacienne marchent plus vite (+1 % par point).", pctVal)
	add("pts_mains", "ouvrier", "Entraînement", "Mains expertes", "Les laborantins prennent et posent plus vite (+1 % par point).", pctVal)
	add("pts_caisse", "ouvrier", "Comptoirs", "Service", "On prend les médicaments dans les armoires et on encaisse plus vite (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	add("pts_patience", "marketing", "Patients", "Patience", "Les patients attendent plus longtemps dans la file (+1 % par point).", pctVal)
	add("pts_fidele", "marketing", "Clients fidèles", "Absences", "Tes gains pendant ton absence augmentent (+1 % par point, moyenne de tes lieux).", pctVal)
	add("pts_reclame", "marketing", "Réclame", "Cadeaux", "Les cadeaux des commandes de ce lieu durent plus longtemps (+1 % par point) et les cadeaux spéciaux viennent plus souvent.", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les médicaments rapportent plus (+1 % par point).", pctVal)
	add("pts_logist", "comptable", "Logistique", "Commandes", "Plus de temps pour livrer les commandes (+1 % par point).", pctVal)
}

// PharShowcase : (captures) une pharmacie toute équipée (mode 2 : tout juste achetée).
func (g *Game) PharShowcase(mode int) {
	p := g.Place("pharma")
	p.Owned = true
	if mode == 2 {
		return
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		if u.Key != p.key("etals") && !strings.HasPrefix(u.Key, p.key("drone_")) {
			g.Levels[u.Key] = u.Max
		}
	}
	for _, sp := range p.Spots { // (les drones : seulement ceux des remèdes de la clinique vétérinaire)
		if sp.Shelf != nil && p.dockEver(sp.Shelf) {
			g.Levels[p.key(sp.ID)] = 1
		}
	}
	g.Levels[p.key("explo_vit")] = 10
	p.Rep = 4.2
	p.syncStaff()
	for i := 0; i < 30*600; i++ {
		for _, st := range p.Stations {
			if st.Kind == Pallet {
				st.Pile = st.PileMax
			}
		}
		p.step(1.0/30, false)
	}
}
