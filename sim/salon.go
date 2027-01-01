package sim

import (
	"math"
	"math/rand"
	"strings"
)

// LE SALON DE COIFFURE (17e lieu, après la pizzeria ; 5/12, demande).
//
// Quatre zones côte à côte, chacune avec son style et ses clients : les hommes, les femmes,
// les garçons, les filles (les enfants viennent avec un parent, qui les suit debout de poste
// en poste). Seule la zone des hommes est ouverte à l'achat du salon, et vide : les autres
// s'achètent, vides aussi. Dans chaque zone :
//   - jusqu'à 5 bacs à shampoing et 5 postes de coiffure (une chaise devant un miroir, un
//     sèche-cheveux à côté), achetés un par un ;
//   - une caisse (offerte avec la zone) ; une salle d'attente ;
//   - des employés à tout faire (autant que de bacs et de postes, plus un pour la caisse) : ils
//     encaissent, font les shampoings, les coupes, et nettoient le poste après la coupe ;
//   - des étagères d'objets (shampoing, après-shampoing, sérum de brillance, puis les outils des
//     coupes), des formations (10 coupes par zone, la première offerte) et un robot de nettoyage
//     viendront aux étapes 2 et 3 (leurs achats existent déjà, cachés : le coefficient du lieu
//     ne bougera pas).
//
// Un client sait quelle coupe il veut (une des 10). S'il y a une place, il va au bac, puis au
// poste de coiffure, puis à la caisse. Chaque action (shampoing, coupe) est faite de petites
// étapes de 30 secondes ; une étape qui demande un objet absent est sautée. À la fin, elle
// réussit avec une chance de 10 % plus les points des objets utilisés (90 points en tout pour
// les objets de l'action). Réussie, la zone gagne une étoile ; ratée, elle en perd une et le
// client va payer, puis repart (sans pourboire). Les étoiles (0 à 5) fixent combien de clients
// la zone reçoit à la fois (1, 2, 3, 5, 7, 10). Le client paie à la caisse ce qu'on lui a fait,
// réussi ou non ; il laisse un pourboire sur le poste seulement s'il a eu la coupe voulue,
// réussie (seul le joueur ramasse les pourboires). Un client qui attend trop longtemps s'en va
// sans rien payer : ni étoile gagnée, ni étoile perdue. Pas de gain hors ligne. Pas d'incendie.

// SalZoneDef : une zone du salon.
type SalZoneDef struct {
	ID, Name string
	Kid      bool    // des enfants (avec un parent)
	Girl     bool    // des femmes, des filles
	Cost     float64 // coefficient des prix de la zone (achats)
	Pay      float64 // coefficient de ce que paient ses clients
	Long     float64 // part des clients aux cheveux longs (démêlage en plus)
	Objs     []Item  // les objets des coupes (une étagère chacun, après les trois du shampoing)
	Cuts     []SalCut
}

// SalCut : une coupe (son niveau : le nombre d'objets qu'elle demande, 1 à 3).
type SalCut struct {
	Name string
	Obj  []Item
}

// Level : 1 (collège), 2 (lycée) ou 3 (université).
func (c SalCut) Level() int { return len(c.Obj) }

// SalShampoo : les objets du shampoing (les trois premières étagères de chaque zone).
var SalShampoo = []Item{Shampoing, ApresShampoing, SerumBrillance}

var SalZones = []SalZoneDef{
	{ID: "hommes", Name: "Hommes", Cost: 1, Pay: 1, Long: 0.15,
		Objs: []Item{Tondeuse, Ciseaux, Rasoir, MousseRaser, Cire, Peigne, Coloration},
		Cuts: []SalCut{{"Boule à zéro", []Item{Tondeuse}}, {"Coupe classique", []Item{Ciseaux}}, {"Taille de barbe", []Item{Rasoir}},
			{"Dégradé", []Item{Tondeuse, Ciseaux}}, {"Rasage à l'ancienne", []Item{Rasoir, MousseRaser}}, {"Coupe en brosse", []Item{Tondeuse, Cire}},
			{"Dégradé à blanc", []Item{Tondeuse, Rasoir, Peigne}}, {"Banane", []Item{Ciseaux, Peigne, Cire}}, {"Motif rasé", []Item{Tondeuse, Rasoir, Cire}},
			{"Couverture des cheveux blancs", []Item{Coloration, Peigne, Ciseaux}}}},
	{ID: "femmes", Name: "Femmes", Girl: true, Cost: 1.6, Pay: 1.4, Long: 0.7,
		Objs: []Item{Ciseaux, BrosseRonde, FerLisser, FerBoucler, Laque, Coloration, PapierAlu, Bigoudis, Epingles},
		Cuts: []SalCut{{"Coupe des pointes", []Item{Ciseaux}}, {"Brushing", []Item{BrosseRonde}}, {"Lissage", []Item{FerLisser}},
			{"Carré", []Item{Ciseaux, BrosseRonde}}, {"Coupe dégradée", []Item{Ciseaux, FerLisser}}, {"Boucles", []Item{FerBoucler, Laque}},
			{"Coloration", []Item{Coloration, Ciseaux, BrosseRonde}}, {"Mèches", []Item{Coloration, PapierAlu, BrosseRonde}}, {"Permanente", []Item{Bigoudis, Ciseaux, Laque}},
			{"Chignon de mariée", []Item{Epingles, FerBoucler, Laque}}}},
	{ID: "garcons", Name: "Garçons", Kid: true, Cost: 2.4, Pay: 0.7, Long: 0.15,
		Objs: []Item{Tondeuse, Ciseaux, Gel, Peigne, Cire, Craie},
		Cuts: []SalCut{{"Coupe courte", []Item{Tondeuse}}, {"Coupe au bol", []Item{Ciseaux}}, {"Cheveux en pétard", []Item{Gel}},
			{"Dégradé", []Item{Tondeuse, Ciseaux}}, {"Crête", []Item{Tondeuse, Gel}}, {"Raie sur le côté", []Item{Ciseaux, Peigne}},
			{"Éclair rasé", []Item{Tondeuse, Ciseaux, Gel}}, {"Coupe de footballeur", []Item{Tondeuse, Peigne, Cire}}, {"Mèche de couleur", []Item{Craie, Peigne, Gel}},
			{"Pics de hérisson", []Item{Ciseaux, Cire, Craie}}}},
	{ID: "filles", Name: "Filles", Kid: true, Girl: true, Cost: 3.4, Pay: 0.8, Long: 0.75,
		Objs: []Item{Ciseaux, Elastiques, Barrettes, BrosseRonde, Bigoudis, Perles, Paillettes, Craie},
		Cuts: []SalCut{{"Coupe des pointes", []Item{Ciseaux}}, {"Couettes", []Item{Elastiques}}, {"Barrettes fantaisie", []Item{Barrettes}},
			{"Carré", []Item{Ciseaux, BrosseRonde}}, {"Tresse", []Item{BrosseRonde, Elastiques}}, {"Queue de cheval bouclée", []Item{Bigoudis, Elastiques}},
			{"Nattes à perles", []Item{BrosseRonde, Elastiques, Perles}}, {"Couronne de princesse", []Item{Elastiques, Barrettes, Paillettes}},
			{"Mèches de couleur éphémère", []Item{Craie, BrosseRonde, Barrettes}}, {"Boucles de fête", []Item{Bigoudis, BrosseRonde, Paillettes}}}},
}

// SalShelfItems : les objets des étagères d'une zone, dans l'ordre d'achat.
func SalShelfItems(z int) []Item { return append(append([]Item{}, SalShampoo...), SalZones[z].Objs...) }

// géométrie (y croît vers le bas ; la route est en roadY, sous le bâtiment)
const (
	SalZW       = 1500.0          // largeur d'une zone
	SalGap      = 80.0            // le mur entre deux zones
	SalX0       = 300.0           // le bord gauche de la première zone
	salYardY    = -1150.0 - 3*112 // la zone du joueur (six rangées de cases déplacement)
	SalTop      = 0.0             // le mur du haut (les miroirs y sont accrochés)
	SalBot      = 1500.0          // le mur du bas (la porte des clients)
	SalSinkY    = 600.0           // les bacs à shampoing
	SalRegY     = 1100.0          // le comptoir de la caisse
	SalStripY   = -560.0          // les cases des formations, au-dessus de chaque zone (deux lignes de 5)
	SalShelfMax = 6               // objets par étagère
	salRefill   = 20.0            // secondes pour qu'un objet apparaisse sur son étagère (fournisseurs)
	SalSeats    = 5               // bacs, postes : au plus
	SalStaffCap = 5               // coiffeurs par zone : au plus (7/12, demande ; 11 avant)
	SalWaitN    = 8               // chaises de la salle d'attente
	SalStep     = 30.0            // durée d'une étape (shampoing, coupe) au départ
	SalPatience = 180.0           // attente au-delà de laquelle un client s'en va
	salCorrA    = 300.0           // couloir sous les postes de coiffure
	salCorrB    = 540.0           // couloir au-dessus des bacs
	salCorrC    = 900.0           // couloir sous les bacs
)

// les étagères : deux rangées entre les postes et les bacs, avec un passage au milieu (en face
// de la 3e colonne). La rangée du haut se sert depuis le couloir des postes, celle du bas
// depuis le couloir des bacs.
const (
	salShelfYA = 322.0 // haut du meuble, rangée du haut
	salShelfYB = 425.0 // haut du meuble, rangée du bas
	salShelfH  = 56.0
)

// salShelfRC : la rangée (0 en haut, 1 en bas), la place dans la rangée et le nombre d'étagères
// de cette rangée.
func salShelfRC(z, j int) (row, k, m int) {
	n := len(SalShelfItems(z))
	nA := (n + 1) / 2
	if j < nA {
		return 0, j, nA
	}
	return 1, j - nA, n - nA
}

// salRowXs : les centres des étagères d'une rangée de m (m+1 places régulières, moins celle du passage).
func salRowXs(z, m int) []float64 {
	zx := SalZoneX(z)
	var xs []float64
	drop, bd := 0, 1e9
	for i := 0; i <= m; i++ {
		x := zx + 95 + float64(i)*1265/float64(m)
		if d := math.Abs(x - SalColX(z, 2)); d < bd {
			drop, bd = i, d
		}
		xs = append(xs, x)
	}
	return append(xs[:drop], xs[drop+1:]...)
}

// SalShelfX : le centre de l'étagère n° j de la zone.
func SalShelfX(z, j int) float64 {
	_, k, m := salShelfRC(z, j)
	return salRowXs(z, m)[k]
}

// SalShelfW : la largeur d'une étagère.
func SalShelfW(z int) float64 {
	_, _, m := salShelfRC(z, 0)
	return math.Min(150, 1265/float64(m)-30)
}

// salShelfBody : le meuble de l'étagère n° j.
func salShelfBody(z, j int) Rect {
	row, _, _ := salShelfRC(z, j)
	x, w := SalShelfX(z, j), SalShelfW(z)
	y := salShelfYA
	if row == 1 {
		y = salShelfYB
	}
	return Rect{x - w/2 + 6, y, w - 12, salShelfH}
}

// salShelfBox : la case d'achat de l'étagère n° j.
func salShelfBox(z, j int) Rect {
	row, _, _ := salShelfRC(z, j)
	x, w := SalShelfX(z, j), SalShelfW(z)
	if row == 0 {
		return Rect{x - w/2, 250, w, 145}
	}
	return Rect{x - w/2, 403, w, 150}
}

// salShelfAt : là où un coiffeur prend un objet sur l'étagère.
func salShelfAt(z, j int) V {
	row, _, _ := salShelfRC(z, j)
	if row == 0 {
		return V{SalShelfX(z, j), salCorrA}
	}
	return V{SalShelfX(z, j), salShelfYB + salShelfH + 38}
}

// SalCutSlot : la case de la formation n° c, au-dessus de la zone.
func SalCutSlot(z, c int) Rect {
	return Rect{SalZoneX(z) + 75 + float64(c%5)*280, SalStripY + float64(c/5)*190, 130, 130}
}

// SalCutPts : le prix d'une formation, en points d'école (type, nombre) ; la première est offerte.
func SalCutPts(c int) (string, float64) {
	switch {
	case c < 3:
		return "marketing", float64(20 + 10*c)
	case c < 6:
		return "comptable", float64(20 + 10*(c-3))
	}
	return "formation", float64(20 + 10*(c-6))
}

// LES PRIX DES FORMATIONS S'ADAPTENT À LA JOUEUSE (26/12, sa demande : « Quand on a fait le cirque, le prix en
// point école des numéros dépendait des gains actuels du joueur. Peut-on faire la même chose au salon de coiffure »,
// puis « Oui comme ça ») : comme au cirque (cirqSchoolRates), mais chaque zone fixe ses prix quand elle est achetée
// (la zone Hommes avec le salon) : ce que l'école et la bibliothèque rapportent en une heure, gardé dans la
// sauvegarde (« salon.tarif_<zone>_<sorte> »). La 2e coupe vaut 1 h de ces revenus, la dernière 3 h. Jamais moins
// que le prix plancher (SalCutPts). Les parties d'avant : fixés au premier lancement, pour les zones déjà ouvertes.

// SalCutHours : les heures de revenus que vaut la formation n° c (1 à 9 ; la n° 0 est offerte).
func SalCutHours(c int) float64 { return 1 + 2*float64(c-1)/8 }

// salPrice : fixe (une fois, à l'achat de la zone) les revenus de référence, puis le prix de ses formations.
func (p *Place) salPrice(z int) {
	g := p.g
	zd := SalZones[z]
	fixed := "salon.tarif_fixe_" + zd.ID
	if g.Levels[fixed] == 0 {
		r := g.cirqSchoolRates()
		for _, t := range PointTypes {
			g.Levels["salon.tarif_"+zd.ID+"_"+t] = max(1, int(math.Round(r[t])))
		}
		g.Levels[fixed] = 1
	}
	for c := 1; c < len(zd.Cuts); c++ {
		u := p.upgrade(p.key("coupe_" + zd.ID + "_" + itoa(c+1)))
		if u == nil {
			continue
		}
		t, floor := SalCutPts(c)
		u.Costs = []float64{math.Max(floor, niceRound(float64(g.Levels["salon.tarif_"+zd.ID+"_"+t])*SalCutHours(c)))}
	}
	p.Salon.priced[z] = true
}

// SalW : la largeur du lieu.
var SalW = 2*SalX0 + 4*SalZW + 3*SalGap

// SalZoneX : le bord gauche de la zone n° z.
func SalZoneX(z int) float64 { return SalX0 + float64(z)*(SalZW+SalGap) }

// SalColX : le milieu de la colonne n° i (bac et poste de coiffure) de la zone z.
func SalColX(z, i int) float64 { return SalZoneX(z) + 172 + float64(i)*264 }

// SalAisleX : l'allée de service, le long du mur de droite de la zone (on y passe d'une rangée à l'autre).
func SalAisleX(z int) float64 { return SalZoneX(z) + 1440 }

// SalDoorX : la porte des clients (au milieu du mur du bas).
func SalDoorX(z int) float64 { return SalZoneX(z) + 700 }

// SalRegBody : le comptoir de la caisse.
func SalRegBody(z int) Rect { return Rect{SalZoneX(z) + 900, SalRegY, 300, 70} }

// SalCashierAt : la place de l'employé (ou du joueur) qui encaisse, derrière le comptoir.
func SalCashierAt(z int) V { return V{SalZoneX(z) + 1050, SalRegY - 40} }

// SalCashZone : la zone où le joueur encaisse lui-même.
func SalCashZone(z int) Rect { c := SalCashierAt(z); return Rect{c.X - 110, c.Y - 70, 220, 100} }

// SalPayAt : la place du client n° k de la file de la caisse.
func SalPayAt(z, k int) V {
	return V{SalZoneX(z) + 1050 + float64(k%4)*85, SalRegY + 140 + float64(k/4)*80}
}

// SalWaitAt : la chaise n° k de la salle d'attente.
func SalWaitAt(z, k int) V {
	return V{SalZoneX(z) + 100 + float64(k%4)*110, 1030 + float64(k/4)*200}
}

// SalHireZone : la case d'embauche des employés de la zone.
func SalHireZone(z int) Rect { return Rect{SalZoneX(z) + 1230, 920, 140, 124} }

// SalRestAt : où attendent les employés sans travail (derrière le comptoir).
func SalRestAt(z, i int) V {
	return V{SalZoneX(z) + 920 + float64(i%6)*52, 1000 - float64(i/6)*50}
}

// SalSignY : l'enseigne de la zone (son nom, ses étoiles), au-dessus des cases des formations.
const SalSignY = -680.0

// ---------------------------------------------------------------- l'état du salon

// Salon : ce qui vit au salon.
type Salon struct {
	Zones  [4]*SalZone
	payT   [4]float64 // le joueur encaisse lui-même
	priced [4]bool    // les prix des formations de la zone sont posés (salPrice)
}

// SalZone : une zone (ses bacs, ses postes, ses clients, ses employés).
type SalZone struct {
	Idx     int
	Bacs    [SalSeats]*SalSeat
	Stands  [SalSeats]*SalSeat
	Clients []*SalClient
	Staff   []*SalWorker
	Reg     *Station
	Shelves []*Station // les étagères (Item : leur objet ; Stock : combien)
	shelfT  []float64
	res     map[*Station]int // objets réservés par un coiffeur en route
	Robot   *SalRobot
	cmdT    float64 // la prochaine arrivée d'un client de la commande
	spawnT  float64
	seq     int
}

// SalSeat : un bac à shampoing ou un poste de coiffure.
type SalSeat struct {
	Z, I   int
	Bac    bool
	St     *Station
	Cl     *SalClient // le client qui l'occupe (ou qui y va)
	Dirty  bool       // poste : des cheveux par terre, à nettoyer avant le client suivant
	Tips   float64    // poste : pourboires laissés (seul le joueur les ramasse)
	by     *SalWorker
	CleanT float64
}

// Built : acheté.
func (s *SalSeat) Built() bool { return s.St != nil && s.St.Built }

// SeatAt : la place du client.
func (s *SalSeat) SeatAt() V {
	x := SalColX(s.Z, s.I)
	if s.Bac {
		return V{x, SalSinkY + 140}
	}
	return V{x, SalTop + 190}
}

// WorkAt : la place de l'employé.
func (s *SalSeat) WorkAt() V {
	x := SalColX(s.Z, s.I)
	if s.Bac {
		return V{x + 88, SalSinkY + 80}
	}
	return V{x + 72, SalTop + 215}
}

// ParentAt : la place du parent qui accompagne un enfant (debout).
func (s *SalSeat) ParentAt() V {
	x := SalColX(s.Z, s.I)
	if s.Bac {
		return V{x - 92, SalSinkY + 190}
	}
	return V{x - 70, SalTop + 290}
}

// Zone : la case du joueur (ramasser les pourboires du poste).
func (s *SalSeat) Zone() Rect {
	x := SalColX(s.Z, s.I)
	if s.Bac {
		return Rect{x - 110, SalSinkY - 20, 220, 220}
	}
	return Rect{x - 120, SalTop + 90, 240, 200}
}

// états d'un client
const (
	slCar     = iota // dans la voiture
	slWalk           // vers la porte
	slEnter          // entre (vers une chaise, un bac ou un poste)
	slWait           // salle d'attente
	slToBac          // vers le bac
	slBac            // au bac
	slToStand        // vers le poste de coiffure
	slStand          // au poste
	slToReg          // vers la caisse
	slReg            // à la caisse
	slLeave          // repart
	slGone
)

// SalClient : un client du salon (un enfant a son parent).
type SalClient struct {
	Z         int
	Pos, Face V
	WalkT     float64
	Moving    bool
	Look      int
	Kid       bool
	Long      bool   // cheveux longs : démêlage en plus au shampoing
	Parent    *Diner // l'adulte qui accompagne l'enfant (debout)
	Want      int    // la coupe voulue (0 à 9)
	Cut       int    // la coupe faite (-1 : aucune)
	Shampoo   int    // 0 pas encore, 1 réussi, 2 raté
	CutRes    int    // 0 pas encore, 1 réussie, 2 ratée
	Bill      float64
	Angry     bool
	Done      bool // fini (il ne reviendra pas au bac ou au poste)
	Cmd       int  // client d'une commande (photo de classe, mariage) : 1 + zone×10 + coupe ; 0 sinon
	State     int
	T         float64
	wait      float64
	seq       int
	seat      *SalSeat
	wseat     int // chaise de la salle d'attente (-1 : aucune)
	Act       *SalAct
	path      []V
	veh       *Vehicle
}

// SalAct : une action en cours (shampoing ou coupe), étape par étape.
type SalAct struct {
	Cut    bool       // une coupe (sinon un shampoing)
	Steps  []salStep  // les étapes (celles sans leur objet sont déjà retirées)
	K      int        // l'étape en cours
	T      float64    // temps passé dans l'étape
	Chance float64    // chance de réussite (10 % + les objets)
	W      *SalWorker // l'employé qui la fait
}

type salStep struct {
	Name string
	Obj  Item // 0 : aucun objet
}

// StepName : l'étape en cours (bulle).
func (a *SalAct) StepName() string {
	if a == nil || a.K >= len(a.Steps) {
		return ""
	}
	return a.Steps[a.K].Name
}

// Prog : avancement de l'action (0 à 1).
func (a *SalAct) Prog(stepT float64) float64 {
	if a == nil || len(a.Steps) == 0 {
		return 0
	}
	return math.Min(1, (float64(a.K)+math.Min(1, a.T/stepT))/float64(len(a.Steps)))
}

// SalRobot : le robot de nettoyage d'une zone (il nettoie les postes à la place des coiffeurs).
type SalRobot struct {
	Pos, Face V
	Moving    bool
	Cleaning  bool
	seat      *SalSeat
	path      []V
	t         float64
}

// SalRobotDock : la base du robot (à droite des postes de coiffure).
func SalRobotDock(z int) V { return V{SalZoneX(z) + 1385, 210} }

// SalWorker : un employé (il fait tout : caisse, shampoing, coupe, nettoyage).
type SalWorker struct {
	A     *Agent
	Z     int
	Task  int // 0 rien, 1 caisse, 2 shampoing, 3 coupe, 4 nettoyage
	seat  *SalSeat
	path  []V
	t     float64
	fetch []*Station // les étagères où il passe prendre ses objets avant l'action
	own   *SalSeat   // le poste où il vient de coiffer : il le nettoie avant de prendre un nouveau client
}

// ---------------------------------------------------------------- construction

// coûts (avant le coefficient du lieu, prices.go : la règle des paliers fixe le total)
const (
	salZoneCost  = 120.0
	salBacCost   = 6.0
	salStandCost = 9.0
	salShelfCost = 3.0
	salRobotCost = 30.0
	salHireCost  = 4.0
)

func newSalon(g *Game) *Place {
	W := SalW
	p := &Place{ID: "salon", Name: "Le salon de coiffure", W: W, H: ParkH, Top: salYardY - 100, g: g, rng: rand.New(rand.NewSource(131)),
		Rep: 3, SellMult: 1}
	p.Salon = &Salon{}
	p.Gate = V{W / 2, roadY + 40}
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Inside = V{SalDoorX(0), SalBot - 80}
	p.RestSpot = SalRestAt(0, 0)
	k := p.key
	wall := func(id string, r Rect) {
		w := &Station{ID: "mur_" + id, Name: "Mur", Kind: Trash, Built: true, Body: r, Zone: Rect{-1000, -1000, 0, 0}}
		p.Stations = append(p.Stations, w)
	}
	x1 := SalZoneX(3) + SalZW // le mur de droite
	wall("gauche", Rect{SalX0 - 30, SalTop - 30, 30, SalBot - SalTop + 56})
	wall("droite", Rect{x1, SalTop - 30, 30, SalBot - SalTop + 56})
	for z := range SalZones {
		zx := SalZoneX(z)
		// le haut (plus de porte : le joueur traverse les murs, 7/12)
		wall("haut_"+itoa(z), Rect{zx - 30, SalTop - 30, SalZW + SalGap + 30, 30})
		// le bas (la porte des clients)
		wall("bas_"+itoa(z), Rect{zx - 30, SalBot, 630, 26})
		wall("bas2_"+itoa(z), Rect{zx + 800, SalBot, SalZW - 800 + SalGap, 26})
		if z < 3 {
			wall("entre_"+itoa(z), Rect{zx + SalZW, SalTop, SalGap, SalBot - SalTop})
		}
	}
	for z, zd := range SalZones {
		z, zd := z, zd
		sz := &SalZone{Idx: z}
		p.Salon.Zones[z] = sz
		zx := SalZoneX(z)
		zu := ""
		zoneOpen := func() bool { return true }
		if z > 0 {
			zu = "zone_" + zd.ID
			p.Unlocks = append(p.Unlocks, &Unlock{ID: zu, Name: "Zone " + zd.Name, Cost: salZoneCost * zd.Cost,
				Zone: Rect{zx + 660, 640, 180, 130},
				Hint: "Une nouvelle zone, vide : bacs, postes de coiffure, employés s'y achètent. Sa caisse et sa première coupe sont offertes."})
			zoneOpen = func() bool { u := p.unlock(zu); return u != nil && u.Done }
		}
		// la caisse (offerte avec la zone)
		reg := &Station{ID: "caisse_" + zd.ID, Name: "Caisse", Kind: Trash, Unlock: zu, Body: SalRegBody(z), Zone: Rect{-1000, -1000, 0, 0}}
		p.Stations = append(p.Stations, reg)
		sz.Reg = reg
		// les bacs, puis les postes de coiffure (un par un, chacun après le précédent)
		for i := 0; i < SalSeats; i++ {
			i := i
			cx := SalColX(z, i)
			b := &SalSeat{Z: z, I: i, Bac: true}
			b.St = &Station{ID: "bac_" + zd.ID + "_" + itoa(i+1), Name: "Bac à shampoing", Kind: Trash, Unlock: "bac_" + zd.ID + "_" + itoa(i+1),
				Body: Rect{cx - 65, SalSinkY, 130, 60}, Zone: Rect{-1000, -1000, 0, 0}}
			sz.Bacs[i] = b
			st := &SalSeat{Z: z, I: i}
			st.St = &Station{ID: "poste_" + zd.ID + "_" + itoa(i+1), Name: "Poste de coiffure", Kind: Trash, Unlock: "poste_" + zd.ID + "_" + itoa(i+1),
				Body: Rect{cx - 90, SalTop + 12, 180, 70}, Zone: Rect{-1000, -1000, 0, 0}}
			sz.Stands[i] = st
			p.Stations = append(p.Stations, b.St, st.St)
			mult := math.Pow(1.5, float64(i)) * zd.Cost
			prevB, prevS := "", ""
			if i > 0 {
				prevB, prevS = "bac_"+zd.ID+"_"+itoa(i), "poste_"+zd.ID+"_"+itoa(i)
			}
			chain := func(prev string) func() bool {
				return func() bool {
					if !zoneOpen() {
						return false
					}
					u := p.unlock(prev)
					return prev == "" || (u != nil && u.Done)
				}
			}
			p.Unlocks = append(p.Unlocks,
				&Unlock{ID: b.St.ID, Name: "Bac à shampoing", Cost: salBacCost * mult, Zone: Rect{cx - 90, SalSinkY - 10, 180, 130},
					Hint: "Les employés y lavent les cheveux des clients.", Requires: chain(prevB), Secret: true},
				&Unlock{ID: st.St.ID, Name: "Poste de coiffure", Cost: salStandCost * mult, Zone: Rect{cx - 90, SalTop + 110, 180, 130},
					Hint: "Une chaise, un miroir, un sèche-cheveux : les employés y font les coupes.", Requires: chain(prevS), Secret: true})
		}
		// les étagères des objets (dans n'importe quel ordre ; les objets y apparaissent tout seuls)
		sz.res = map[*Station]int{}
		for j, it := range SalShelfItems(z) {
			id := "etagere_" + zd.ID + "_" + itoa(j+1)
			sh := &Station{ID: id, Name: Items[it].Name, Kind: Trash, Unlock: id, Item: it, StockMax: SalShelfMax,
				Body: salShelfBody(z, j), Zone: Rect{-1000, -1000, 0, 0}}
			p.Stations = append(p.Stations, sh)
			sz.Shelves = append(sz.Shelves, sh)
			sz.shelfT = append(sz.shelfT, 0)
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: Items[it].Name, Cost: salShelfCost * math.Pow(1.3, float64(j)) * zd.Cost,
				Zone: salShelfBox(z, j), Requires: zoneOpen, Secret: true,
				Hint: "Une étagère : son objet y apparaît tout seul, les coiffeurs viennent l'y prendre (chaque shampoing, chaque coupe en use un)."})
		}
		firstStand := "poste_" + zd.ID + "_1"
		p.Unlocks = append(p.Unlocks, &Unlock{ID: "robot_" + zd.ID, Name: "Robot de nettoyage", Cost: salRobotCost * zd.Cost,
			Zone: Rect{SalRobotDock(z).X - 55, SalRobotDock(z).Y - 95, 110, 130}, Secret: true,
			Requires: func() bool { u := p.unlock(firstStand); return zoneOpen() && u != nil && u.Done },
			Hint:     "Un robot rond qui nettoie les postes de coiffure après chaque coupe, à la place des coiffeurs."})
		sz.Robot = &SalRobot{Pos: SalRobotDock(z), Face: V{0, 1}}
		// les employés : autant que de bacs et de postes, plus un pour la caisse (5 au plus)
		var hc []float64
		for l := 0; l < SalStaffCap; l++ {
			hc = append(hc, salHireCost*math.Pow(1.35, float64(l))*zd.Cost)
		}
		p.ups = append(p.ups, &Upgrade{Key: k(teamKey(zd.ID)), Name: "Coiffeur", Max: SalStaffCap, Costs: hc, Now: true,
			Desc: func(l int) string {
				return "Ils encaissent, lavent et coupent les cheveux, puis nettoient le poste. Embauchés : " + itoa(l) + "."
			}})
		p.Spots = append(p.Spots, &Spot{ID: teamKey(zd.ID), Label: "Coiffeur", Team: zd.ID, Zone: SalHireZone(z),
			Done: func(int) string { return "Nouveau coiffeur : +1 !" }})
		// les formations : une coupe chacune (la première est offerte avec la zone)
		for c := 1; c < len(zd.Cuts); c++ {
			pt, n := SalCutPts(c)
			id := "coupe_" + zd.ID + "_" + itoa(c+1)
			p.ups = append(p.ups, &Upgrade{Key: k(id), Name: zd.Cuts[c].Name, Max: 1, Costs: []float64{n}, Pts: pt,
				Desc: func(int) string { return "Une formation : les coiffeurs de la zone apprennent cette coupe." }})
			p.Spots = append(p.Spots, &Spot{ID: id, Label: zd.Cuts[c].Name, Zone: SalCutSlot(z, c),
				Done: func(int) string { return "Nouvelle coupe apprise !" }})
		}
		_ = zx
	}
	// le parking : sous la route, une partie devant chaque zone (on traverse en face de sa porte)
	p.parkHalf = W/2 - 60
	for z := range SalZones {
		zx := SalZoneX(z)
		for x := zx + 120; x <= zx+SalZW-100; x += 80 {
			if math.Abs(x-SalDoorX(z)) < 90 {
				continue
			}
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}}, &PSpot{Pos: V{x, ParkRow2}})
		}
	}
	p.setupYardH(W/2-1075+650, salYardY) // (01/01 : remontée de trois rangées : toutes les cases déplacement au-dessus des bandeaux)
	// la caisse des commandes (photo de classe, mariage), dans la zone du joueur
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true, yard: true}
	cmd.Body = Rect{W/2 - 1075 + 650 + 1030, salYardY + 160, 180, 60} // (01/01, demande : il était sur les cases déplacement ; à droite d'elles, au-dessus du vestiaire)
	cmd.Zone = Rect{-1000, -1000, 0, 0}                               // (rien à y déposer : les clients viennent se faire coiffer)
	p.Stations = append(p.Stations, cmd)
	return p
}

// SalZoneOpen : la zone n° z est-elle achetée (la première : avec le salon) ?
func (p *Place) SalZoneOpen(z int) bool {
	if z == 0 {
		return true
	}
	u := p.unlock("zone_" + SalZones[z].ID)
	return u != nil && u.Done
}

// salZoneAt : la zone d'un point (d'après x).
func salZoneAt(x float64) int {
	for z := 3; z >= 0; z-- {
		if x >= SalZoneX(z)-SalGap/2 {
			return z
		}
	}
	return 0
}

// SalStars : les étoiles de la zone (0 à 5).
func (p *Place) SalStars(z int) int {
	return max(0, min(5, p.g.Levels[p.key("etoiles_"+SalZones[z].ID)]))
}

func (p *Place) salStar(z, d int, at V) {
	g := p.g
	k := p.key("etoiles_" + SalZones[z].ID)
	n := max(0, min(5, g.Levels[k]+d))
	if n == g.Levels[k] {
		return
	}
	g.Levels[k] = n
}

// SalMaxClients : les clients qu'une zone reçoit à la fois, selon ses étoiles.
var SalMaxClients = [6]int{1, 2, 3, 5, 7, 10}

// SalBacs, SalStands : les bacs et les postes achetés de la zone.
func (p *Place) SalBacs(z int) int   { return salBuilt(p.Salon.Zones[z].Bacs) }
func (p *Place) SalStands(z int) int { return salBuilt(p.Salon.Zones[z].Stands) }

func salBuilt(ss [SalSeats]*SalSeat) int {
	n := 0
	for _, s := range ss {
		if s.Built() {
			n++
		}
	}
	return n
}

// salClampStaff : (au chargement) plus de 5 coiffeurs par zone ; ceux en trop sont remboursés.
func (g *Game) salClampStaff() {
	p := g.Place("salon")
	if p == nil {
		return
	}
	for _, zd := range SalZones {
		k := p.key(teamKey(zd.ID))
		n := g.Levels[k]
		if n <= SalStaffCap {
			continue
		}
		cost := salHireCost * zd.Cost
		for _, u := range p.ups {
			if u.Key == k {
				cost = u.Cost(SalStaffCap-1) / math.Pow(1.35, float64(SalStaffCap-1)) // (le prix de base, après les paliers)
			}
		}
		for l := SalStaffCap; l < n; l++ {
			g.Money += cost * math.Pow(1.35, float64(l))
		}
		g.Levels[k] = SalStaffCap
	}
}

// SalStaffMax : les employés permis dans la zone (bacs + postes + 1 pour la caisse ; 5 au plus).
func (p *Place) SalStaffMax(z int) int {
	if !p.SalZoneOpen(z) {
		return 0
	}
	return min(SalStaffCap, p.SalBacs(z)+p.SalStands(z)+1)
}

// SalKnows : la zone sait-elle faire la coupe n° c ? (la première est offerte avec la zone)
func (p *Place) SalKnows(z, c int) bool {
	if c == 0 {
		return p.SalZoneOpen(z)
	}
	return p.g.Levels[p.key("coupe_"+SalZones[z].ID+"_"+itoa(c+1))] > 0
}

// salNearest : la coupe apprise la plus proche de celle voulue (à égalité : la plus simple).
func (p *Place) salNearest(z, want int) int {
	best, bd := -1, 99
	for c := range SalZones[z].Cuts {
		if !p.SalKnows(z, c) {
			continue
		}
		d := c - want
		if d < 0 {
			d = -d
		}
		if d < bd {
			best, bd = c, d
		}
	}
	return best
}

// prix payés (avant le coefficient de la zone, × la comptabilité)
const (
	SalShampooPrice = 150000.0
	SalCutPrice     = 600000.0 // niveau 1 ; ×2 par niveau (5/12 : ×15, équilibrage de l'étape 3)
)

// SalCutPay : le prix de la coupe n° c dans la zone z.
func SalCutPay(z, c int) float64 {
	return SalCutPrice * math.Pow(2, float64(SalZones[z].Cuts[c].Level()-1)) * SalZones[z].Pay
}

// SalTipRate : la part de l'addition laissée en pourboire (les parents sont généreux).
func (p *Place) SalTipRate(z int) float64 {
	r := 0.10
	if SalZones[z].Kid {
		r = 0.25
	}
	return r * (1 + p.ptsF("pts_pourboire"))
}

// ---------------------------------------------------------------- vitesses (points d'école)

// salPts : les points d'école primaire d'une zone (7/12, demande : chaque zone a les siens).
func (p *Place) salPts(z int, key string) float64 { return p.ptsF(key + "_" + SalZones[z].ID) }

func (p *Place) salWalk(z int) float64 { return 200 * (1 + p.salPts(z, "pts_ent_vit")) }
func (p *Place) SalStepT(z int, cut bool) float64 {
	f := 1 + p.salPts(z, "pts_geste") // (les gestes des employés)
	if cut {
		f *= 1 + p.salPts(z, "pts_poste_vit") // (de meilleurs postes de coiffure)
	} else {
		f *= 1 + p.salPts(z, "pts_bac_vit") // (de meilleurs bacs)
	}
	return SalStep / f
}

// SalCleanT : le nettoyage d'un poste (coiffeur ou robot) au départ.
const SalCleanT = 20.0

func (p *Place) salCleanT(z int) float64 { return SalCleanT / (1 + p.salPts(z, "pts_geste")) }
func (p *Place) salPayT(z int) float64   { return 5 / (1 + p.salPts(z, "pts_geste")) }

// salPtsKeys : les points primaire de chaque zone (avant le 7/12 : les mêmes pour tout le salon).
var salPtsKeys = []string{"pts_ent_vit", "pts_geste", "pts_robot_vit", "pts_bac_vit", "pts_poste_vit"}

// salSplitPts : (au chargement, une fois) les points d'avant valent pour chaque zone.
func (g *Game) salSplitPts() {
	if g.Levels["migr.salpts"] > 0 {
		return
	}
	g.Levels["migr.salpts"] = 1
	for _, k := range salPtsKeys {
		if n := g.Levels["salon."+k]; n > 0 {
			for _, zd := range SalZones {
				g.Levels["salon."+k+"_"+zd.ID] = n
			}
		}
	}
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepSalon(dt float64, active bool) {
	g := p.g
	sa := p.Salon
	if p.Owned {
		for z := range SalZones {
			if !sa.priced[z] && p.SalZoneOpen(z) {
				p.salPrice(z) // (les prix des formations, à l'achat de la zone ; au chargement, relus)
			}
		}
	}
	robbed := p.robbed()
	stars := 0.0
	open := 0
	for z, sz := range sa.Zones {
		if !p.SalZoneOpen(z) {
			continue
		}
		open++
		stars += float64(p.SalStars(z))
		p.salSyncStaff(z)
		p.salRefill(z, dt)
		// un nouveau client (s'il y a de quoi l'accueillir)
		sz.spawnT -= dt
		if robbed {
			sz.spawnT = math.Max(sz.spawnT, 1)
		}
		if sz.spawnT <= 0 {
			sz.spawnT = 6 + 8*p.rand()
			n := 0
			for _, c := range sz.Clients {
				if c.State != slGone {
					n++
				}
			}
			if n < SalMaxClients[p.SalStars(z)] && (p.SalBacs(z)+p.SalStands(z) > 0) {
				p.salSpawn(z)
			}
		}
		for _, c := range sz.Clients {
			p.salClientStep(c, dt)
		}
		alive := sz.Clients[:0]
		for _, c := range sz.Clients {
			if c.State != slGone {
				alive = append(alive, c)
			}
		}
		sz.Clients = alive
		for _, w := range sz.Staff {
			if robbed {
				w.A.Moving = false
				continue
			}
			p.salWorkerStep(w, dt)
		}
		if p.SalRobot(z) && !robbed {
			p.salRobotStep(z, dt)
		}
		if !robbed {
			p.salOrderSpawn(z, dt)
		}
	}
	if open > 0 {
		p.Rep = math.Max(1, stars/float64(open))
	}
	p.stepVehicles(dt)
	if active && g.Player != nil {
		p.salPlayer(g.Player, dt)
		p.interact(g.Player, dt)
	}
}

// salRefill : les objets apparaissent sur les étagères achetées (plus vite avec les fournisseurs).
func (p *Place) salRefill(z int, dt float64) {
	sz := p.Salon.Zones[z]
	t := p.SalRefillT()
	for j, sh := range sz.Shelves {
		if !sh.Built || sh.Stock >= sh.StockMax {
			sz.shelfT[j] = 0
			continue
		}
		sz.shelfT[j] += dt
		if sz.shelfT[j] >= t {
			sz.shelfT[j] = 0
			sh.Stock++
		}
	}
}

// SalRefillT : le temps d'apparition d'un objet sur son étagère.
func (p *Place) SalRefillT() float64 { return salRefill / (1 + p.ptsF("pts_fournisseur")) }

// salShelf : l'étagère achetée d'un objet dans la zone (nil : aucune).
func (p *Place) salShelf(z int, it Item) *Station {
	for _, sh := range p.Salon.Zones[z].Shelves {
		if sh.Item == it && sh.Built {
			return sh
		}
	}
	return nil
}

// salNeeds : les objets d'une action (shampoing ou coupe) pour ce client.
func (p *Place) salNeeds(c *SalClient, cut bool) []Item {
	if !cut {
		out := []Item{Shampoing}
		if c.Long {
			out = append(out, ApresShampoing)
		}
		return append(out, SerumBrillance)
	}
	k := p.salNearest(c.Z, c.Want)
	if k < 0 {
		return nil
	}
	return SalZones[c.Z].Cuts[k].Obj
}

// salPlanFetch : l'employé réserve les objets disponibles et passe les prendre en allant au client.
func (p *Place) salPlanFetch(w *SalWorker, c *SalClient, cut bool) {
	sz := p.Salon.Zones[w.Z]
	w.fetch = w.fetch[:0]
	for _, it := range p.salNeeds(c, cut) {
		sh := p.salShelf(w.Z, it)
		if sh == nil || sh.Stock-sz.res[sh] <= 0 {
			continue
		}
		sz.res[sh]++
		w.fetch = append(w.fetch, sh)
	}
	// dans l'ordre de la rangée (de gauche à droite, ou l'inverse selon d'où il part)
	for i := 1; i < len(w.fetch); i++ {
		for j := i; j > 0 && w.fetch[j].Body.X < w.fetch[j-1].Body.X; j-- {
			w.fetch[j], w.fetch[j-1] = w.fetch[j-1], w.fetch[j]
		}
	}
	if len(w.fetch) > 1 && math.Abs(w.A.Pos.X-w.fetch[len(w.fetch)-1].Body.C().X) < math.Abs(w.A.Pos.X-w.fetch[0].Body.C().X) {
		for i, j := 0, len(w.fetch)-1; i < j; i, j = i+1, j-1 {
			w.fetch[i], w.fetch[j] = w.fetch[j], w.fetch[i]
		}
	}
}

// salShelfIdx : le numéro d'une étagère dans sa zone.
func (p *Place) salShelfIdx(z int, sh *Station) int {
	for j, o := range p.Salon.Zones[z].Shelves {
		if o == sh {
			return j
		}
	}
	return 0
}

// salRobotStep : le robot va nettoyer le poste sale le plus proche, puis retourne à sa base.
func (p *Place) salRobotStep(z int, dt float64) {
	r := p.Salon.Zones[z].Robot
	speed := 160 * (1 + p.salPts(z, "pts_robot_vit"))
	r.Moving = false
	for len(r.path) > 0 {
		v := r.path[0].Sub(r.Pos)
		step := speed * dt
		if v.Len() <= step {
			r.Pos = r.path[0]
			r.path = r.path[1:]
			continue
		}
		r.Pos = r.Pos.Add(v.Norm().Mul(step))
		r.Face = v.Norm()
		r.Moving = true
		return
	}
	if r.seat != nil {
		s := r.seat
		if !s.Dirty || s.Cl != nil {
			r.seat, r.Cleaning = nil, false
			return
		}
		r.Cleaning = true
		r.t += dt
		if r.t >= SalCleanT/(1+p.salPts(z, "pts_robot_vit")) {
			s.Dirty, r.t, r.seat, r.Cleaning = false, 0, nil, false
		}
		return
	}
	// le poste sale le plus proche
	var best *SalSeat
	bd := 1e9
	for _, s := range p.Salon.Zones[z].Stands {
		if s.Built() && s.Dirty && s.Cl == nil {
			if d := math.Abs(s.SeatAt().X - r.Pos.X); d < bd {
				best, bd = s, d
			}
		}
	}
	y := SalRobotDock(z).Y + 40 // (il roule sous les chaises, au ras du sol)
	if best != nil {
		r.seat = best
		to := V{best.SeatAt().X, best.SeatAt().Y + 30}
		r.path = []V{{r.Pos.X, y}, {to.X, y}, to}
		return
	}
	if d := SalRobotDock(z); r.Pos.Dist(d) > 2 {
		r.path = []V{{r.Pos.X, y}, {d.X, y}, d}
	}
}

// salOrderSpawn : les clients de la commande en cours (photo de classe, mariage) arrivent un par
// un, en plus des autres (sans compter dans la limite des étoiles), tant qu'il reste une chaise.
func (p *Place) salOrderSpawn(z int, dt float64) {
	o := p.g.Order
	if o == nil || o.At != p.ID {
		return
	}
	sz := p.Salon.Zones[z]
	sz.cmdT -= dt
	if sz.cmdT > 0 || p.SalWaitingN(z) >= SalWaitN-1 || p.SalBacs(z)+p.SalStands(z) == 0 {
		return
	}
	alive := map[int]int{}
	n := 0
	for _, c := range sz.Clients {
		if c.Cmd > 0 && c.State != slGone && c.CutRes == 0 && c.Shampoo != 2 && c.State != slLeave {
			alive[c.Cmd]++
			n++
		}
	}
	if n >= 4 {
		return
	}
	for _, l := range o.Lines {
		if l.Coupe == 0 || (l.Coupe-1)/10 != z {
			continue
		}
		if l.N-l.Got-alive[l.Coupe] > 0 {
			if c := p.salSpawn(z); c != nil {
				c.Want, c.Cmd = (l.Coupe-1)%10, l.Coupe
			}
			sz.cmdT = 5
			return
		}
	}
}

// salOrderDone : un client de la commande a eu sa coupe, réussie : elle avance.
func (p *Place) salOrderDone(c *SalClient, at V) {
	g := p.g
	o := g.Order
	if o == nil || o.At != p.ID {
		return
	}
	for i := range o.Lines {
		if o.Lines[i].Coupe == c.Cmd && o.Lines[i].Got < o.Lines[i].N {
			o.Lines[i].Got++
			if o.Done() {
				switch o.Who {
				case WhoPhoto:
					g.Levels[p.key("photos")]++
				case WhoMariage:
					g.Levels[p.key("mariages")]++
				}
				g.finishOrder(at)
			}
			return
		}
	}
}

// les deux commandes du salon, en alternance
const (
	WhoPhoto   = "la photo de classe"
	WhoMariage = "un mariage"
)

// salonOrder : la photo de classe (les élèves de l'école, zones des garçons et des filles) et le
// mariage (le marié et ses témoins chez les hommes ; la mariée et ses demoiselles d'honneur chez
// les femmes), chacune son tour. Une coupe pas encore apprise peut être demandée : c'est voulu.
func (g *Game) salonOrder() *Order {
	p := g.Place("salon")
	if p == nil || !p.Owned {
		return nil
	}
	ecole := g.Place("ecole")
	photo := ecole != nil && ecole.Owned && (p.SalZoneOpen(2) || p.SalZoneOpen(3))
	alt := p.key("commande_alt")
	if !photo {
		g.Levels[alt] = 1
	}
	n := map[int]int{}
	add := func(z, c int) { n[1+z*10+c]++ }
	o := &Order{At: "salon"}
	if g.Levels[alt]%2 == 0 {
		o.Who = WhoPhoto
		for z := 2; z <= 3; z++ {
			if p.SalZoneOpen(z) {
				for k := 3 + g.rng.Intn(3); k > 0; k-- {
					add(z, g.rng.Intn(10))
				}
			}
		}
	} else {
		o.Who = WhoMariage
		add(0, 4) // le marié : un rasage à l'ancienne
		for k := 2 + g.rng.Intn(2); k > 0; k-- {
			add(0, []int{1, 2, 3, 7}[g.rng.Intn(4)]) // les témoins
		}
		if p.SalZoneOpen(1) {
			add(1, 9) // la mariée : son chignon
			for k := 2 + g.rng.Intn(2); k > 0; k-- {
				add(1, []int{1, 5, 9}[g.rng.Intn(3)]) // les demoiselles d'honneur
			}
		}
	}
	g.Levels[alt]++
	tot := 0
	for k := 1; k <= 40; k++ {
		if n[k] > 0 {
			o.Lines = append(o.Lines, OrderLine{Coupe: k, N: n[k]})
			tot += n[k]
		}
	}
	o.Total = 600 + 150*float64(tot)
	o.Left, o.Fast = o.Total, o.Total/3
	return o
}

// SalCmdCut : la zone et la coupe d'une ligne de commande du salon.
func SalCmdCut(coupe int) (z, c int) { return (coupe - 1) / 10, (coupe - 1) % 10 }

// salSyncStaff : les employés embauchés arrivent.
func (p *Place) salSyncStaff(z int) {
	g := p.g
	sz := p.Salon.Zones[z]
	n := min(g.Levels[p.key(teamKey(SalZones[z].ID))], SalStaffCap)
	for len(sz.Staff) < n {
		i := len(sz.Staff)
		a := &Agent{Kind: WorkerAgent, Pos: SalRestAt(z, i), Face: V{0, 1}, Look: 6000 + z*100 + i*53, Team: SalZones[z].ID}
		sz.Staff = append(sz.Staff, &SalWorker{A: a, Z: z})
		g.emit(Event{Kind: EvHire, Pos: a.Pos})
	}
}

// salSpawn : une voiture arrive (un adulte seul ; un enfant et son parent).
func (p *Place) salSpawn(z int) *SalClient {
	sz := p.Salon.Zones[z]
	zd := SalZones[z]
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used && salZoneAt(s.Pos.X) == z {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return nil
	}
	s := free[p.rng.Intn(len(free))]
	s.used = true
	look := p.rng.Intn(1 << 20)
	v := &Vehicle{Kind: VCar, Look: look, Rider: true, spot: s, speed: 300}
	entry := p.ParkEntry()
	exitX := p.ParkExit()
	if s.Pos.X > p.W/2 { // (on entre par le bout le plus proche : moins de route dans le parking)
		entry = exitX
	}
	if p.rng.Intn(2) == 0 {
		v.Pos, v.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		v.Pos, v.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	v.path = append(v.path, V{entry, ParkAisle}, V{s.Pos.X, ParkAisle}, s.Pos)
	v.Dir = v.path[0].Sub(v.Pos).Norm()
	p.Vehicles = append(p.Vehicles, v)
	sz.seq++
	c := &SalClient{Z: z, Pos: s.Pos, Face: V{0, -1}, Look: look, Kid: zd.Kid, Long: p.rand() < zd.Long,
		Want: p.rng.Intn(len(zd.Cuts)), Cut: -1, State: slCar, veh: v, seq: sz.seq, wseat: -1}
	if zd.Kid {
		c.Parent = &Diner{Pos: s.Pos, Face: V{0, -1}, Look: look + 7919}
	}
	sz.Clients = append(sz.Clients, c)
	return c
}

// salRoute : d'un point à un autre dans la zone, par les couloirs et l'allée de service, en contournant le comptoir
// de la caisse (30/12, sa remarque : « les clientes traversent les comptoirs au lieu de les contourner » : la file de
// la caisse est sous le comptoir, on y descendait tout droit depuis le couloir).
func salRoute(z int, from, to V) []V {
	path := salRoute0(z, from, to)
	prev := from
	if len(path) > 1 {
		prev = path[len(path)-2]
	}
	r := SalRegBody(z)
	top, bot := r.Y-10, r.Y+r.H+10
	if (prev.Y < top && to.Y > bot) || (prev.Y > bot && to.Y < top) {
		xAt := func(y float64) float64 { return prev.X + (to.X-prev.X)*(y-prev.Y)/(to.Y-prev.Y) }
		in := func(x float64) bool { return x > r.X-25 && x < r.X+r.W+25 }
		if in(xAt(top)) || in(xAt(bot)) {
			lx := r.X - 60 // (par la gauche, du côté de la porte)
			y1, y2 := r.Y-50, r.Y+r.H+50
			if prev.Y > to.Y {
				y1, y2 = y2, y1
			}
			path = append(path[:len(path)-1], V{lx, y1}, V{lx, y2}, to)
		}
	}
	return path
}

func salRoute0(z int, from, to V) []V {
	corr := func(q V) float64 {
		switch {
		case q.Y < 360:
			return salCorrA
		case q.Y < SalSinkY+100:
			return salCorrB
		}
		return salCorrC
	}
	a, b := corr(from), corr(to)
	if a == b {
		if a == salCorrC && from.Y > salCorrC && to.Y > salCorrC {
			return []V{to} // (en bas : la salle d'attente, la caisse, la porte)
		}
		return []V{{from.X, a}, {to.X, a}, to}
	}
	x := SalAisleX(z)
	if a != salCorrC && b != salCorrC {
		x = SalColX(z, 2) // (entre les postes et les bacs : le passage au milieu des étagères)
	}
	return []V{{from.X, a}, {x, a}, {x, b}, {to.X, b}, to}
}

func (c *SalClient) walk(dt float64) bool {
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

// Visible : le client est-il dehors, hors de sa voiture ?
func (c *SalClient) Visible() bool { return c.State != slCar && c.State != slGone }

// Lying : allongé au bac (la tête dans le bac).
func (c *SalClient) Lying() bool { return c.State == slBac }

// Seated : assis (salle d'attente, poste de coiffure).
func (c *SalClient) Seated() bool {
	return (c.State == slWait && !c.Moving) || c.State == slStand
}

// Waiting : il attend qu'on s'occupe de lui (bulle de patience) ; Patience : ce qui reste (0 à 1).
func (c *SalClient) Waiting() bool {
	return (c.State == slWait || c.State == slBac || c.State == slStand || c.State == slReg) && c.Act == nil && !c.Moving
}
func (c *SalClient) Patience() float64 { return math.Max(0, 1-c.wait/SalPatience) }

// Leaving : il repart.
func (c *SalClient) Leaving() bool { return c.State == slLeave }

// InLine : à la caisse.
func (c *SalClient) InLine() bool { return c.State == slReg }

func (p *Place) salClientStep(c *SalClient, dt float64) {
	sz := p.Salon.Zones[c.Z]
	c.T += dt
	defer p.salParent(c, dt)
	switch c.State {
	case slCar:
		if c.veh != nil && c.veh.State == 1 {
			c.State, c.T = slWalk, 0
			s := c.veh.spot
			dx := SalDoorX(c.Z)
			c.Pos = s.Pos
			c.path = []V{{s.Pos.X, ParkAisle - 30}, {dx, ParkAisle - 30}, {dx, ParkTop - 20}, {dx, SalBot + 60}, {dx, SalBot - 70}}
			if c.Parent != nil {
				c.Parent.Pos = s.Pos.Add(V{30, 0})
			}
		}
	case slWalk:
		if c.walk(dt) {
			c.State, c.T = slEnter, 0
			p.salPlace(c)
		}
	case slEnter, slToBac, slToStand, slToReg:
		arrived := c.walk(dt)
		if c.State == slEnter && arrived {
			c.State, c.T = slWait, 0
			c.Face = V{0, 1}
		}
		if c.State == slToBac && arrived {
			c.State, c.T = slBac, 0
			c.Face = V{0, -1}
		}
		if c.State == slToStand && arrived {
			c.State, c.T = slStand, 0
			c.Face = V{0, -1}
		}
		if c.State == slToReg && arrived {
			c.State, c.T = slReg, 0
			c.Face = V{0, -1}
		}
		if c.State == slReg {
			c.wait = 0
		}
	case slWait:
		c.wait += dt
		if p.salFirstWaiting(c) && p.salPromote(c) {
			return
		}
		if c.wait > SalPatience { // trop long : il s'en va (rien payé, rien perdu)
			p.salLeave(c)
		}
	case slBac:
		if c.Act != nil {
			return
		}
		if c.Shampoo == 1 && !c.Done { // lavé : vers un poste propre dès qu'il y en a un
			c.wait += dt
			if st := p.salFreeStand(c.Z); st != nil {
				p.salFree(c)
				p.salGoStand(c, st)
				return
			}
			if p.SalStands(c.Z) == 0 || c.wait > SalPatience {
				p.salToReg(c) // (pas de poste, ou trop long : il paie le shampoing et s'en va)
			}
			return
		}
		c.wait += dt
		if c.wait > SalPatience {
			p.salLeave(c)
		}
	case slStand:
		if c.Act != nil {
			return
		}
		c.wait += dt
		if c.wait > SalPatience {
			if c.Shampoo != 0 {
				p.salToReg(c) // (il paie le shampoing qu'on lui a fait)
			} else {
				p.salLeave(c)
			}
		}
	case slReg:
		c.wait += dt
		k := p.salQueueIndex(c)
		to := SalPayAt(c.Z, k)
		if c.Pos.Dist(to) > 3 {
			c.path = []V{to}
			c.walk(dt)
		} else {
			c.Face = V{0, -1}
			c.Moving = false
		}
		if c.wait > SalPatience { // personne pour encaisser : il part sans payer, fâché
			c.Angry = true
			p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
			p.salLeave(c)
		}
	case slLeave:
		if c.walk(dt) {
			c.State = slGone
			if c.veh != nil {
				p.depart(c.veh)
			}
		}
	}
	_ = sz
}

// salParent : le parent suit l'enfant, puis se tient debout à côté de lui.
func (p *Place) salParent(c *SalClient, dt float64) {
	pa := c.Parent
	if pa == nil {
		return
	}
	var to V
	switch {
	case c.State == slCar:
		pa.Pos = c.Pos
		return
	case c.Moving || c.State == slLeave || c.State == slWalk:
		to = c.Pos.Add(V{-40, 8})
	case c.State == slBac || c.State == slStand:
		to = c.seat.ParentAt()
	case c.State == slWait:
		to = c.Pos.Add(V{0, 75})
	default:
		to = c.Pos.Add(V{-55, 0})
	}
	d := to.Sub(pa.Pos)
	pa.Moving = false
	if d.Len() > 3 {
		step := math.Min(d.Len(), 180*dt)
		pa.Pos = pa.Pos.Add(d.Norm().Mul(step))
		pa.Face = d.Norm()
		pa.Moving = true
		pa.WalkT += dt
	} else if c.State == slBac || c.State == slStand {
		pa.Face = V{0, -1}
	}
}

// salFreeBac, salFreeStand : un bac libre, un poste libre et propre.
func (p *Place) salFreeBac(z int) *SalSeat {
	for _, s := range p.Salon.Zones[z].Bacs {
		if s.Built() && s.Cl == nil {
			return s
		}
	}
	return nil
}

func (p *Place) salFreeStand(z int) *SalSeat {
	for _, s := range p.Salon.Zones[z].Stands {
		if s.Built() && s.Cl == nil && !s.Dirty && s.by == nil {
			return s
		}
	}
	return nil
}

// salPlace : le client entre : au bac (ou au poste, s'il n'y a pas de bac) s'il y a de la place
// et personne avant lui, sinon dans la salle d'attente ; pleine, il fait demi-tour.
func (p *Place) salPlace(c *SalClient) {
	if p.salFirstWaiting(c) && p.salPromote(c) {
		return
	}
	used := map[int]bool{}
	for _, o := range p.Salon.Zones[c.Z].Clients {
		if o.wseat >= 0 {
			used[o.wseat] = true
		}
	}
	for k := 0; k < SalWaitN; k++ {
		if !used[k] {
			c.wseat = k
			c.path = salRoute(c.Z, c.Pos, SalWaitAt(c.Z, k))
			c.State = slEnter
			return
		}
	}
	p.salLeave(c) // (la salle d'attente est pleine : il repart, sans rien perdre ni gagner)
}

// salFirstWaiting : personne n'attend depuis plus longtemps que lui.
func (p *Place) salFirstWaiting(c *SalClient) bool {
	for _, o := range p.Salon.Zones[c.Z].Clients {
		if o != c && o.seq < c.seq && (o.State == slWait || o.State == slEnter) {
			return false
		}
	}
	return true
}

// salPromote : le client va au bac (ou directement au poste, s'il n'y a aucun bac).
func (p *Place) salPromote(c *SalClient) bool {
	if p.SalBacs(c.Z) > 0 {
		if b := p.salFreeBac(c.Z); b != nil {
			c.wseat = -1
			c.seat, b.Cl = b, c
			c.State, c.T, c.wait = slToBac, 0, 0
			c.path = salRoute(c.Z, c.Pos, b.SeatAt())
			return true
		}
		return false
	}
	if st := p.salFreeStand(c.Z); st != nil {
		c.wseat = -1
		p.salGoStand(c, st)
		return true
	}
	return false
}

func (p *Place) salGoStand(c *SalClient, st *SalSeat) {
	c.seat, st.Cl = st, c
	c.State, c.T, c.wait = slToStand, 0, 0
	c.path = salRoute(c.Z, c.Pos, st.SeatAt())
}

// salFree : le client quitte son bac ou son poste.
func (p *Place) salFree(c *SalClient) {
	if s := c.seat; s != nil {
		if s.Cl == c {
			s.Cl = nil
		}
		if !s.Bac && c.State == slStand && c.Cut >= 0 {
			s.Dirty = true // (des cheveux par terre)
		}
	}
	c.seat = nil
}

// salToReg : le client va payer.
func (p *Place) salToReg(c *SalClient) {
	from := c.Pos
	p.salFree(c)
	c.Done = true
	c.State, c.T, c.wait = slToReg, 0, 0
	c.path = salRoute(c.Z, from, SalPayAt(c.Z, p.salQueueIndex(c)))
}

// salLeave : le client s'en va (vers sa voiture).
func (p *Place) salLeave(c *SalClient) {
	from := c.Pos
	p.salFree(c)
	c.wseat = -1
	c.Done = true
	dx := SalDoorX(c.Z)
	path := salRoute(c.Z, from, V{dx, SalBot - 70})
	path = append(path, V{dx, SalBot + 60}, V{dx, ParkTop - 20})
	if c.veh != nil && c.veh.spot != nil {
		s := c.veh.spot
		path = append(path, V{dx, ParkAisle - 30}, V{s.Pos.X, ParkAisle - 30}, s.Pos)
	}
	c.path = path
	c.State, c.T = slLeave, 0
	if c.veh != nil && c.veh.State == 0 { // (encore dans sa voiture : elle repart aussitôt)
		c.State = slGone
	}
}

// salQueueIndex : la place du client dans la file de la caisse.
func (p *Place) salQueueIndex(c *SalClient) int {
	k := 0
	for _, o := range p.Salon.Zones[c.Z].Clients {
		if o == c {
			return k
		}
		if o.State == slReg || o.State == slToReg {
			k++
		}
	}
	return k
}

// salFront : le premier client de la file, arrivé au comptoir (nil : personne).
func (p *Place) salFront(z int) *SalClient {
	for _, o := range p.Salon.Zones[z].Clients {
		if o.State == slReg || o.State == slToReg {
			if o.State == slReg && o.Pos.Dist(SalPayAt(z, 0)) < 6 {
				return o
			}
			return nil
		}
	}
	return nil
}

// salPay : le client paie ce qu'on lui a fait (réussi ou non), puis s'en va.
func (p *Place) salPay(c *SalClient) {
	g := p.g
	if c.Bill > 0 {
		g.earn(c.Bill*g.priceMult(p)*p.SellMult, c.Pos, p.ID)
		g.Stats.Served++
		p.Served++
		g.Levels[p.key("clients_"+SalZones[c.Z].ID)]++
		if c.CutRes == 1 && c.Cut == c.Want {
			g.Stats.Happy++
		} else {
			g.Stats.Angry++
		}
	}
	c.Bill = 0
	p.salLeave(c)
}

// ---------------------------------------------------------------- les employés

func (p *Place) salWorkerStep(w *SalWorker, dt float64) {
	sz := p.Salon.Zones[w.Z]
	a := w.A
	if w.Task == 4 && p.SalRobot(w.Z) { // (7/12 : avec le robot, les coiffeurs ne nettoient plus du tout)
		p.salDrop(w)
	}
	if w.Task == 0 {
		p.salPick(w)
		if w.Task == 0 {
			// rien à faire : il attend derrière le comptoir
			i := 0
			for k, o := range sz.Staff {
				if o == w {
					i = k
				}
			}
			rest := SalRestAt(w.Z, i)
			if a.Pos.Dist(rest) > 4 && len(w.path) == 0 {
				w.path = salRoute(w.Z, a.Pos, rest)
			}
			if p.salMove(w, dt) {
				a.Face = V{0, 1}
				a.Bored += dt
			}
			return
		}
	}
	a.Bored = 0
	if !p.salMove(w, dt) {
		return
	}
	if (w.Task == 2 || w.Task == 3) && len(w.fetch) > 0 {
		// à l'étagère : il prend l'objet, puis va à la suivante (ou au client)
		sz := p.Salon.Zones[w.Z]
		sh := w.fetch[0]
		at := salShelfAt(w.Z, p.salShelfIdx(w.Z, sh))
		if a.Pos.Dist(at) > 4 {
			w.path = salRoute(w.Z, a.Pos, at)
			return
		}
		a.Face = sh.Body.C().Sub(a.Pos).Norm()
		w.t += dt
		if w.t < 0.6/(1+p.salPts(w.Z, "pts_geste")) {
			return
		}
		w.t = 0
		sz.res[sh] = max(0, sz.res[sh]-1)
		if sh.Stock > 0 {
			sh.Stock--
			a.Carry = append(a.Carry, sh.Item)
		}
		w.fetch = w.fetch[1:]
		to := w.seat.WorkAt()
		if len(w.fetch) > 0 {
			to = salShelfAt(w.Z, p.salShelfIdx(w.Z, w.fetch[0]))
		}
		w.path = salRoute(w.Z, a.Pos, to)
		return
	}
	switch w.Task {
	case 1: // la caisse
		a.Face = V{0, 1}
		c := p.salFront(w.Z)
		if c == nil {
			w.t += dt
			if w.t > 2 || p.salHasJob(w) {
				w.Task, w.t = 0, 0
			}
			return
		}
		w.t += dt
		if w.t >= p.salPayT(w.Z) {
			w.t = 0
			p.salPay(c)
		}
	case 2, 3: // shampoing, coupe
		s := w.seat
		c := s.Cl
		if c == nil || (w.Task == 2 && c.State != slBac) || (w.Task == 3 && c.State != slStand) {
			if c == nil || c.Act == nil || c.Act.W != w {
				if c == nil || !(c.State == slToBac || c.State == slToStand) {
					p.salDrop(w)
				}
				return // (le client n'est pas encore assis)
			}
		}
		a.Face = s.SeatAt().Sub(a.Pos).Norm()
		if c.Act == nil {
			c.Act = p.salNewAct(c, w, w.Task == 3)
			c.wait = 0
		}
		p.salActStep(c, dt)
	case 4: // le nettoyage du poste
		s := w.seat
		a.Face = s.SeatAt().Sub(a.Pos).Norm()
		s.CleanT += dt
		if s.CleanT >= p.salCleanT(w.Z) {
			s.CleanT = 0
			s.Dirty = false
			p.salDrop(w)
		}
	}
}

// salMove : l'employé avance sur son chemin (vrai : arrivé).
func (p *Place) salMove(w *SalWorker, dt float64) bool {
	a := w.A
	a.Moving = false
	for len(w.path) > 0 {
		to := w.path[0]
		v := to.Sub(a.Pos)
		if v.Len() < 2 {
			a.Pos = to
			w.path = w.path[1:]
			continue
		}
		step := p.salWalk(w.Z) * dt
		if step >= v.Len() {
			a.Pos = to
			w.path = w.path[1:]
		} else {
			a.Pos = a.Pos.Add(v.Norm().Mul(step))
		}
		a.Face = v.Norm()
		a.Moving = true
		a.WalkT += dt
		return false
	}
	return true
}

func (p *Place) salDrop(w *SalWorker) {
	if w.seat != nil && w.seat.by == w {
		w.seat.by = nil
	}
	// les objets réservés ou portés retournent sur leur étagère
	sz := p.Salon.Zones[w.Z]
	for _, sh := range w.fetch {
		sz.res[sh] = max(0, sz.res[sh]-1)
	}
	w.fetch = nil
	for _, it := range w.A.Carry {
		if sh := p.salShelf(w.Z, it); sh != nil {
			sh.Stock = min(sh.StockMax, sh.Stock+1)
		}
	}
	w.A.Carry = nil
	w.Task, w.seat, w.t, w.path = 0, nil, 0, nil
}

// salCashierBusy : quelqu'un encaisse déjà (un autre employé, ou le joueur sur place).
func (p *Place) salCashierBusy(z int, except *SalWorker) bool {
	for _, o := range p.Salon.Zones[z].Staff {
		if o != except && o.Task == 1 {
			return true
		}
	}
	g := p.g
	return g.Cur == p && g.Player != nil && SalCashZone(z).Has(g.Player.Pos)
}

// salHasJob : un autre travail attend (un caissier sans client y va).
func (p *Place) salHasJob(w *SalWorker) bool {
	sz := p.Salon.Zones[w.Z]
	for _, s := range sz.Stands {
		if s.Cl != nil && s.Cl.State == slStand && s.Cl.Act == nil && s.by == nil && !s.Cl.Done {
			return true
		}
	}
	for _, s := range sz.Bacs {
		if s.Cl != nil && s.Cl.State == slBac && s.Cl.Act == nil && s.by == nil && s.Cl.Shampoo == 0 {
			return true
		}
	}
	return false
}

// salPick : le travail le plus urgent : encaisser, couper, laver, nettoyer.
func (p *Place) salPick(w *SalWorker) {
	sz := p.Salon.Zones[w.Z]
	z := w.Z
	go_ := func(task int, s *SalSeat, to V) {
		w.Task, w.seat, w.t = task, s, 0
		if s != nil {
			s.by = w
		}
		w.path = salRoute(z, w.A.Pos, to)
	}
	waiting := false
	for _, c := range sz.Clients {
		if c.State == slReg || c.State == slToReg {
			waiting = true
			break
		}
	}
	if waiting && !p.salCashierBusy(z, w) {
		go_(1, nil, SalCashierAt(z))
		return
	}
	// son poste d'abord (7/12, demande : « l'employé termine avec son client (il encaisse) puis va
	// s'occuper de nettoyer son poste (sauf si un robot est présent) puis va s'occuper d'un nouveau client »)
	if s := w.own; s != nil {
		w.own = nil
		if s.Dirty && s.Cl == nil && s.by == nil && !p.SalRobot(z) {
			go_(4, s, s.WorkAt())
			return
		}
	}
	for _, s := range sz.Stands {
		c := s.Cl
		if c != nil && (c.State == slStand || c.State == slToStand) && c.Act == nil && s.by == nil && !c.Done {
			go_(3, s, s.WorkAt())
			p.salFetchFirst(w, c, true)
			return
		}
	}
	for _, s := range sz.Bacs {
		c := s.Cl
		if c != nil && (c.State == slBac || c.State == slToBac) && c.Act == nil && s.by == nil && c.Shampoo == 0 {
			go_(2, s, s.WorkAt())
			p.salFetchFirst(w, c, false)
			return
		}
	}
	for _, s := range sz.Stands {
		if s.Built() && s.Dirty && s.Cl == nil && s.by == nil && !p.SalRobot(z) {
			go_(4, s, s.WorkAt())
			return
		}
	}
}

// salFetchFirst : il passe d'abord par les étagères.
func (p *Place) salFetchFirst(w *SalWorker, c *SalClient, cut bool) {
	p.salPlanFetch(w, c, cut)
	if len(w.fetch) > 0 {
		w.path = salRoute(w.Z, w.A.Pos, salShelfAt(w.Z, p.salShelfIdx(w.Z, w.fetch[0])))
	}
}

// SalRobot : la zone a-t-elle son robot de nettoyage ? (étape 3)
func (p *Place) SalRobot(z int) bool {
	u := p.unlock("robot_" + SalZones[z].ID)
	return u != nil && u.Done
}

// salNewAct : les étapes de l'action (celles dont l'objet manque sont sautées).
func (p *Place) salNewAct(c *SalClient, w *SalWorker, cut bool) *SalAct {
	a := &SalAct{Cut: cut, W: w, Chance: 0.10}
	var all []salStep
	if !cut {
		all = []salStep{{"Mouiller", 0}, {"Shampoing", Shampoing}, {"Rincer", 0}}
		if c.Long {
			all = append(all, salStep{"Démêler", ApresShampoing}, salStep{"Rincer", 0})
		}
		all = append(all, salStep{"Masser", SerumBrillance})
	} else {
		c.Cut = p.salNearest(c.Z, c.Want)
		all = []salStep{{"Discussion", 0}}
		if c.Cut >= 0 {
			for _, o := range SalZones[c.Z].Cuts[c.Cut].Obj {
				all = append(all, salStep{Items[o].Name, o})
			}
		}
		all = append(all, salStep{"Discussion", 0})
	}
	nobj := 0
	for _, s := range all {
		if s.Obj != 0 {
			nobj++
		}
	}
	for i, s := range all {
		if s.Obj != 0 {
			if !p.salTake(w, s.Obj) {
				if !cut && i > 0 && c.Long && s.Obj == ApresShampoing && i+1 < len(all) {
					all[i+1].Name = "" // (sans démêlage, pas de second rinçage)
				}
				continue // (l'objet manque : l'étape est sautée)
			}
			a.Chance += 0.90 / float64(nobj)
		}
		if s.Name != "" {
			a.Steps = append(a.Steps, s)
		}
	}
	return a
}

// salTake : l'employé a-t-il cet objet (pris sur l'étagère) ? Il est usé.
func (p *Place) salTake(w *SalWorker, it Item) bool { return w.A.remove(it) }

// salActStep : l'action avance ; à la fin, réussie ou ratée.
func (p *Place) salActStep(c *SalClient, dt float64) {
	a := c.Act
	stepT := p.SalStepT(c.Z, a.Cut)
	if a.K < len(a.Steps) {
		a.T += dt
		if a.T >= stepT {
			a.T = 0
			a.K++
		}
		if a.K < len(a.Steps) {
			return
		}
	}
	// fini : on tire au sort
	ok := p.rand() < a.Chance
	w := a.W
	c.Act = nil
	at := c.Pos.Add(V{0, -90})
	if ok {
		p.salStar(c.Z, 1, at)
	} else {
		p.salStar(c.Z, -1, at)
	}
	if !a.Cut {
		c.Bill += SalShampooPrice * SalZones[c.Z].Pay
		if ok {
			c.Shampoo = 1
		} else {
			c.Shampoo = 2
			p.salToReg(c)
		}
	} else {
		if c.Cut >= 0 {
			c.Bill += SalCutPay(c.Z, c.Cut)
		}
		if ok {
			c.CutRes = 1
			if c.Cut == c.Want { // la coupe voulue, réussie : un pourboire sur le poste
				c.seat.Tips += math.Round(c.Bill * p.SalTipRate(c.Z))
				if c.Cmd > 0 {
					p.salOrderDone(c, at)
				}
			}
		} else {
			c.CutRes = 2
		}
		st := c.seat
		p.salToReg(c)
		if st != nil && st.Dirty && !p.SalRobot(c.Z) {
			w.own = st // (7/12, demande : il encaisse, nettoie son poste, puis prend un nouveau client)
		}
	}
	d := -1.0
	if ok {
		d = 1
	}
	p.g.emit(Event{Kind: EvSalon, Pos: at, Place: p.ID, Amount: d})
	p.salDrop(w)
}

// ---------------------------------------------------------------- le joueur

func (p *Place) salPlayer(pl *Agent, dt float64) {
	g := p.g
	for z, sz := range p.Salon.Zones {
		if !p.SalZoneOpen(z) {
			continue
		}
		for _, s := range sz.Stands {
			if s.Tips > 0 && s.Zone().Has(pl.Pos) {
				g.earn(s.Tips, s.SeatAt(), p.ID)
				g.Stats.Tips += s.Tips
				s.Tips = 0
			}
		}
		// à la caisse : le joueur encaisse lui-même
		if SalCashZone(z).Has(pl.Pos) && !pl.Moving {
			busy := false
			for _, w := range sz.Staff {
				if w.Task == 1 {
					busy = true
				}
			}
			if c := p.salFront(z); c != nil && !busy {
				p.Salon.payT[z] += dt
				if p.Salon.payT[z] >= p.salPayT(z) {
					p.Salon.payT[z] = 0
					p.salPay(c)
				}
			}
		}
	}
}

// ---------------------------------------------------------------- sauvegarde, accès

// SalSeatsAll : tous les bacs et postes (dessin).
func (p *Place) SalSeatsAll() []*SalSeat {
	var out []*SalSeat
	for _, sz := range p.Salon.Zones {
		out = append(out, sz.Bacs[:]...)
		out = append(out, sz.Stands[:]...)
	}
	return out
}

// SalWorkers : les employés d'une zone (dessin).
func (p *Place) SalWorkers(z int) []*SalWorker { return p.Salon.Zones[z].Staff }

// SalClients : les clients d'une zone (dessin).
func (p *Place) SalClients(z int) []*SalClient { return p.Salon.Zones[z].Clients }

// SalWaitingN : les clients de la salle d'attente.
func (p *Place) SalWaitingN(z int) int {
	n := 0
	for _, c := range p.Salon.Zones[z].Clients {
		if c.State == slWait || (c.State == slEnter && c.wseat >= 0) {
			n++
		}
	}
	return n
}

// SalWorkerAt : ce que fait l'employé et où (dessin : le client qu'il coiffe).
func (w *SalWorker) Busy() bool { return w.Task != 0 }

// salTipsSave, salTipsRestore : les pourboires laissés sur les postes.
func (p *Place) salTipsSave(m map[string]float64) {
	for _, s := range p.SalSeatsAll() {
		if s.Tips > 0 {
			m[s.St.ID] = s.Tips
		}
	}
}

func (p *Place) salTipsRestore(m map[string]float64) {
	for _, s := range p.SalSeatsAll() {
		s.Tips = m[s.St.ID]
	}
}

// salSpotVisible : la case d'embauche d'une zone (autant d'employés que de bacs et de postes, plus un).
func (p *Place) salSpotVisible(sp *Spot) bool {
	for z, zd := range SalZones {
		if sp.ID == teamKey(zd.ID) {
			return p.SalZoneOpen(z) && p.g.Levels[p.key(sp.ID)] < p.SalStaffMax(z)
		}
		if strings.HasPrefix(sp.ID, "coupe_"+zd.ID+"_") {
			return p.SalZoneOpen(z) && p.g.Levels[p.key(sp.ID)] == 0
		}
	}
	return false
}

// salCrossXs : les passages piétons (un en face de chaque porte).
func salCrossXs() []float64 {
	var xs []float64
	for z := range SalZones {
		xs = append(xs, SalDoorX(z))
	}
	return xs
}

// salPointKinds : les points d'école du salon.
func (p *Place) salPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	// primaire : chaque zone a ses points (7/12, demande) ; une colonne par zone
	prim := []struct{ key, name, desc string }{
		{"pts_ent_vit", "Vitesse de marche", "Les coiffeurs marchent plus vite (+1 % par point)."},
		{"pts_geste", "Gestes", "Les coiffeurs font chaque étape plus vite : shampoing, coupe, nettoyage, caisse (+1 % par point)."},
		{"pts_robot_vit", "Robot de nettoyage", "Le robot roule et nettoie plus vite (+1 % par point)."},
		{"pts_bac_vit", "Bacs à shampoing", "De meilleurs bacs : les shampoings vont plus vite (+1 % par point)."},
		{"pts_poste_vit", "Postes de coiffure", "De meilleurs ciseaux, tondeuses et sèche-cheveux : les coupes vont plus vite (+1 % par point)."},
	}
	for _, k := range prim {
		for _, zd := range SalZones {
			add(k.key+"_"+zd.ID, "ouvrier", zd.Name, k.name, k.desc, pctVal)
		}
	}
	add("pts_fournisseur", "comptable", "Fournisseurs", "Meilleurs fournisseurs", "Les objets apparaissent plus vite sur les étagères (+1 % par point).", pctVal)
	add("pts_cadeaux", "marketing", "Réclame", "Cadeaux", "Les cadeaux des commandes du salon durent plus longtemps (+1 % par point) et les cadeaux spéciaux viennent plus souvent.", pctVal)
	add("pts_pourboire", "comptable", "Clients", "Pourboires", "Les clients contents laissent plus (+1 % par point).", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Ventes", "Les coupes et les shampoings rapportent plus (+1 % par point).", pctVal)
}
