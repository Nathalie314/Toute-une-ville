package sim

import (
	"math"
	"math/rand"
	"slices"
	"strings"
)

// ---------------------------------------------------------------- stations

type Kind int

const (
	Field    Kind = iota // champ : on marche dedans pour récolter
	Animal               // animaux : produisent tout seuls, on ramasse
	Machine              // transformation : on dépose à gauche, on ramasse à droite
	Shelf                // étal : on dépose la marchandise, les clients se servent
	Register             // caisse
	Trash                // poubelle
	Pallet               // palette de la réserve (remplie par le camion)
	Dock                 // quai d'expédition vers le supermarché
	OrderBox             // caisse des commandes spéciales
	Store                // réserve (ex. : les fleurs, en attendant le fleuriste)
	Oven                 // le four de la pizzeria : les pizzas crues entrent à gauche (Zone), cuites sortent à droite (OutZone)
)

type Plant struct {
	P     V
	G     float64 // croissance : 1 = mûr ; -1 = case vide, à replanter (serre)
	Young float64 // verger : l'arbre pousse encore (1 : case toute neuve ; 0 : arbre adulte, il fait des fruits)
}

// TreeTime : un arbre (ou un arbuste) du verger met ce multiple d'une pousse de fruits à grandir.
const TreeTime = 1.5

// Empty : la case attend des graines.
func (pl Plant) Empty() bool { return pl.G < 0 }

type Station struct {
	lvKey string // (28/12) la clé de son niveau (« lieu.id »), faite une fois pour toutes (voir Level)
	// (22/12, lenteur sur iPad) : ce que ce quai accepte, retenu le temps d'un pas de jeu (dockAccepts)
	accT, accListT               float64
	acc                          []int8 // 0 : pas encore demandé, 1 : oui, 2 : non
	accList                      []Item
	ID, Name                     string
	Kind                         Kind
	Body                         Rect // emprise du bâtiment (solide, sauf les champs)
	Zone                         Rect // zone principale : récolte, dépôt, ramassage
	OutZone                      Rect // machines : zone de sortie
	Item                         Item // ce qui est produit / vendu
	Inputs                       []Item
	Buf                          [NItems]int
	BufMax                       int
	Pile                         int
	PileMax                      int
	Timer                        float64
	Time                         float64 // durée d'un cycle au niveau 1
	Yield                        int     // produits par cycle (machines ; 0 = 1)
	Plants                       []Plant // pousses plantées
	Market                       bool    // étal du petit marché (sous la serre et le verger)
	Shared                       bool    // machine d'un espace où les ouvriers des autres espaces peuvent se servir
	NoSale                       bool    // étal où aucun client ne se sert (grange à foin, frigos)
	Team                         string  // espace de l'atelier (boucherie, ferme d'élevage) : ses employés seulement
	Two                          bool    // deux sorties (un pré : vaches et veaux…) : Item2, Pile2, OutZone2
	Item2                        Item
	Pile2                        int
	OutZone2                     Rect
	Both                         bool // (19/12, la Mode) les deux sorties à chaque fabrication (un abattoir : la carcasse, et la peau dès que la Mode est achetée)
	flip                         bool
	Column                       bool // colonne de la serre ou du verger : cases achetées vers le haut, plus chères
	Replant                      bool // après la récolte, la case est vide : il faut replanter (graines : Seed) — plus utilisé
	Serre                        bool // une colonne de la serre (légumes)
	Dredged                      bool // parc du port : seule la drague récolte (personne ne va dans l'eau)
	Seed                         Item
	Slots                        []V     // emplacements possibles (dans l'ordre d'achat)
	PlantPaid                    float64 // argent déjà versé pour la prochaine pousse
	LvlPaid                      float64 // argent déjà versé pour le prochain niveau
	StkPaid                      float64 // argent déjà versé pour le prochain agrandissement du stock
	baseBuf, basePile, baseStock int
	Stock                        int
	StockMax                     int
	Spot                         V // étal : place du client ; caisse : place du caissier
	Built                        bool
	BaseCost                     float64          // sert à calculer le prix des améliorations
	Working                      bool             // pour l'animation
	diag                         [NBlocks]float64 // rayon du supermarché : temps passé presque vide, par cause (30 dernières secondes environ)
	lastFull                     bool             // quai : le dernier camion est parti plein
	Unlock                       string           // déblocage qui construit cette station

	QueueHead V       // caisse : début de la file
	QueueDown int     // caisse : places vers le bas avant de tourner
	QueueLane bool    // caisse : la file serpente dans son couloir (supermarché, caisses serrées)
	Cashier   *Agent  // caisse : caissière embauchée
	HireKey   string  // caisse : amélioration qui embauche sa caissière
	To        string  // quai : lieu de destination du camion
	Only      []Item  // quai : s'il y en a, il n'emporte que ces produits (29/12 : l'eucalyptus de l'herboristerie a son propre quai du Palais)
	North     bool    // quai de ma ferme sur la route du nord (19/12)
	place     string  // lieu où se trouve la station
	scale     float64 // coefficient des prix du lieu (pousses) ; 0 : 1
	Pad       Rect    // (si W > 0) la base du drone, ailleurs que sous l'étal
	PadOff    float64 // étal : distance entre l'étal et la base de son drone (0 : 140)
	yard      bool    // ferme : dans la cour à gauche (ne se décale pas)
	UpMult    float64 // multiplicateur du prix des niveaux (0 : normal)

	cooks  []cookSlot  // four : les pizzas qui cuisent (Buf compte les crues et les cuites)
	claim  [NItems]int // quantités promises par des employés en route
	booked int         // étal : articles réservés par des clients en route
	Drones []*Drone    // étal : ses drones (un ; à la ferme, jusqu'à 3 si son produit part vers plusieurs lieux)
}

func (s *Station) Solid() bool { return s.Kind != Field }

// Wall : un mur (crêperie, pizzeria, salon, école) : le joueur passe au travers (7/12, demande :
// ses déplacements restent fluides) ; les employés et les clients, eux, passent par les portes.
// Les clôtures du zoo aussi (8/12, demande : le joueur entre en voiturette dans les enclos).
func (s *Station) Wall() bool { return s.Name == "Mur" || s.Name == "Clôture" }

// PickZone : sous un étal, à côté de la place du client : là, le joueur arrêté reprend
// les produits que la commande en cours demande.
func (s *Station) PickZone() Rect { return Rect{s.Spot.X + 30, s.Spot.Y - 18, 64, 60} }

// PickWanted : la commande en cours, dans ce lieu, demande-t-elle encore le produit de
// cet étal (en comptant ce que le joueur porte déjà) ?
func (p *Place) PickWanted(s *Station) bool {
	o := p.g.Order
	if s.Kind != Shelf || p.g.Player == nil { // (01/01, demande : aussi les étaux qui ne vendent pas aux clients : le frigo des carcasses, la grange à foin, pour les commandes du zoo)
		return false
	}
	need := 0
	if o != nil && o.Place() == p.ID {
		need = o.Need(s.Item)
	}
	if p.Pha != nil && p.Pha.Taken != nil { // (la pharmacie : la commande prise au comptoir, en plus)
		need += countItem(p.Pha.Taken.Wants, s.Item)
	}
	return need > p.g.Player.count(s.Item)
}

// PlaceID : le lieu de la station.
func (s *Station) PlaceID() string { return s.place }

// ---------------------------------------------------------------- personnages

type AgentKind int

const (
	PlayerAgent AgentKind = iota
	WorkerAgent
	CashierAgent
	StudentAgent // élève de l'école
)

type Agent struct {
	labWork bool // (pharmacie) sa paillasse fabrique : il y travaille (dessin)
	Kind    AgentKind
	Pos     V
	Face    V
	Moving  bool
	WalkT   float64
	holdT   float64 // joueur : depuis combien de temps il avance sans s'arrêter
	Carry   []Item
	Look    int
	Team    string // ouvrier de la ferme : sa zone
	// ennui : temps passé sans rien à faire ; une fois installé (Bored > BoredAfter
	// et arrivé à sa place), l'ouvrier s'assoit, bâille ou siffle (Mood 0, 1, 2)
	Bored   float64
	Mood    int
	Settled bool
	Hidden  bool // réfugié au vestiaire pendant un vol

	tick   float64
	target V
	hasT   bool
	// employé
	job     *job
	idleT   float64
	stuckT  float64
	lastPos V
	sideT   float64
	sideDir V
	noDestT float64
	wanderT float64
	route   []V // points de passage pour contourner les bâtiments
	routeTo V
	routeT  float64
}

type job struct {
	src, dst *Station
	it       Item
	want     int
	got      int
	phase    int  // 0 vers la source, 1 vers la destination
	seeded   bool // serre : il a déjà pris ses sachets de graines
	waitT    float64
}

// load : ce qu'il a dans les bras (les sachets de graines ne prennent pas de place).
func (a *Agent) load() int {
	n := 0
	for _, it := range a.Carry {
		if !IsSeed(it) {
			n++
		}
	}
	return n
}

// Count : combien d'objets de ce type il porte.
func (a *Agent) Count(it Item) int { return a.count(it) }

func (a *Agent) count(it Item) int {
	n := 0
	for _, c := range a.Carry {
		if c == it {
			n++
		}
	}
	return n
}

func (a *Agent) remove(it Item) bool {
	for i := len(a.Carry) - 1; i >= 0; i-- {
		if a.Carry[i] == it {
			a.Carry = append(a.Carry[:i], a.Carry[i+1:]...)
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- clients

type cState int

const (
	cEnter cState = iota
	cShop
	cQueue
	cLeave
	cGone
)

type Want struct {
	It     Item
	N      int
	Got    int
	Booked int // articles réservés en rayon (le reste : « en plus », s'il en reste à son passage)
}

type Customer struct {
	Pos      V
	Face     V
	Moving   bool
	WalkT    float64
	Look     int
	Wants    []Want
	State    cState
	idx      int
	path     []V
	Wait     float64 // temps d'attente au rayon ou dans la file
	Mood     int     // 0 content, 1 impatient, 2 fâché
	Paid     float64
	tick     float64
	Carry    []Item
	CheckN   float64 // objets à passer en caisse (0 : pas encore en caisse)
	CheckT   float64 // objets restant à passer
	slot     int
	reg      *Station
	ticket   int      // numéro d'arrivée dans la file
	veh      *Vehicle // venu en voiture, à vélo… (nil : à pied)
	toCar    bool     // retourne à son véhicule
	cartRes  bool     // un caddie lui est réservé (supermarché)
	Cart     bool     // pousse un caddie
	cartBack bool     // le caddie est (ou va être) rendu
	route    []V
	routeTo  V
	routeT   float64
	zone     int       // (la Mode) sa maison + 1 (0 : ailleurs)
	tried    bool      // (la Mode) il a déjà décidé d'essayer ou non
	pauses   []float64 // (la Mode) une pause à chaque point de son chemin (cabine, miroir)
	pause    float64   // (la Mode) secondes d'arrêt qui restent
	pauseK   int       // (la Mode) 0 : la cabine (le banc) ; 1 : le miroir
}

// ---------------------------------------------------------------- déblocages

type Unlock struct {
	ID, Name string
	Cost     float64
	Paid     float64
	Zone     Rect
	Done     bool
	Hint     string
	Requires func() bool // condition (ex. produit débloqué à la ferme)
	Locked   string      // texte quand la condition manque
	Secret   bool        // pas montré (même verrouillé) tant que la condition manque
	ShowIf   func() bool // (28/12/2026) un déblocage secret montré verrouillé (avec Locked) quand ceci est vrai
	// Avec : (29/12, demande : « le joueur ne doit pas douter ») les lieux dont il dépend (l'un d'eux suffit) ; tant
	// qu'aucun n'est acheté, il est montré verrouillé, même secret : « Se débloquera avec … » (AvecText)
	Avec     []string
	AvecText string
	Need     string // (needsMet) ce qu'il faut ailleurs, « lieu:poste,… » : les lieux pas encore achetés s'affichent
}

// MissingPlaces : les lieux dont il a besoin (Need) et qui ne sont pas encore achetés (29/12, demande : « Se
// débloquera avec la ferme exotique » sous les croissants d'une boulangerie ouverte avant elle).
func (p *Place) MissingPlaces(u *Unlock) []string {
	var ids []string
	if u.Need == "" || u.Done {
		return nil
	}
	for _, n := range strings.Split(u.Need, ",") {
		id, _, _ := strings.Cut(n, ":")
		if id != p.ID && !p.g.Owns(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// PlaceTheName : le nom d'un lieu avec son article (« la ferme exotique »).
func PlaceTheName(id string) string { return placeName(id) }

// waitFor : le déblocage attend l'un de ces lieux ; son texte vient de Locked (« Il faut la filature » →
// « Se débloquera avec la filature »).
func (u *Unlock) waitFor(ids ...string) *Unlock {
	u.Avec = ids
	u.AvecText = "Se débloquera avec " + strings.TrimPrefix(u.Locked, "Il faut ")
	return u
}

// AvecWaiting : attend-il encore un autre lieu (aucun des siens n'est acheté) ?
func (p *Place) AvecWaiting(u *Unlock) bool {
	if len(u.Avec) == 0 || u.Done {
		return false
	}
	for _, id := range u.Avec {
		if p.g.Owns(id) {
			return false
		}
	}
	return true
}

// LockedText : la raison affichée sur un déblocage verrouillé.
func (p *Place) LockedText(u *Unlock) string {
	if p.AvecWaiting(u) {
		return u.AvecText
	}
	return u.Locked
}

// ShowLocked : montrer ce déblocage verrouillé (avec la raison) ?
func (p *Place) ShowLocked(u *Unlock) bool {
	if p.AvecWaiting(u) {
		return true
	}
	if u.Done || u.Requires == nil || u.Requires() {
		return false
	}
	if u.Secret {
		return u.ShowIf != nil && u.ShowIf()
	}
	if p.Crep != nil {
		return p.crepPrevDone(u) // (un poste n'est montré verrouillé qu'une fois le précédent acheté)
	}
	if p.ID == "palais" {
		return p.palaisVisible(u) || (p.Station(u.ID) != nil && p.Station(u.ID).Kind == Machine && p.firstInZone(u))
	}
	return p.ID != "boucherie" || p.firstInZone(u)
}

// ---------------------------------------------------------------- lieu

type Place struct {
	bgT         float64 // (28/12) le temps pas encore avancé d'un lieu qu'on ne regarde pas (voir Game.Step)
	expTick     float64 // école : rythme des paiements de la formation express
	yardH       bool    // zone du joueur à l'horizontale (supermarché)
	yardOff     float64 // (zone à l'horizontale : hélico et téléporteurs descendus d'autant, une ligne au-dessus d'eux)
	ID, Name    string
	W, H        float64
	Stations    []*Station
	Unlocks     []*Unlock
	Lift        float64 // atelier agrandi vers le haut (crèmerie) : son intérieur est monté d'autant
	Workers     []*Agent
	Customers   []*Customer
	Spots       []*Spot // améliorations achetées au sol (personnel, ventes)
	Rep         float64 // réputation, de 1 à 5 étoiles
	Owned       bool    // lieu acheté
	Price       float64 // prix d'achat sur la carte
	Scale       float64 // coefficient de tous les prix du lieu (rang sur la carte, prices.go) ; 0 : 1
	Served      int     // clients servis ici
	Welcomed    int     // école : élèves inscrits à l'accueil depuis le lancement (tutoriel)
	SellMult    float64 // multiplicateur des prix de vente
	SpawnBase   float64 // temps moyen entre deux clients (1 produit)
	WantMax     int     // nombre maximum de produits différents par client
	MaxCust     int
	RepGain     float64 // réputation gagnée par client content
	OnlyStocked bool    // les clients ne viennent chercher que ce qui est en rayon
	LeaveOff    V
	ups         []*Upgrade
	Rooms       []*Room    // école : salles de classe
	Students    []*Student // école : élèves
	regT        float64
	survJobs    map[*Agent]*survJob

	SpawnL, SpawnR V          // bouts de la route
	Parks          []*PSpot   // parking
	parkHalf       float64    // demi-largeur du parking (580 par défaut)
	Vehicles       []*Vehicle // voitures, vélos… des clients et de passage
	passT          float64
	cartSpot       V   // caddies : où on les prend et les rend (supermarché)
	cartsOut       int // caddies réservés par des clients
	Refused        int // clients repartis faute de place ou de caddie
	RefusedPark    int
	RefusedCart    int
	Gate           V // portail
	Inside         V // juste après le portail
	Exit           V
	RestSpot       V
	Start          V
	Yard           Rect    // zone du joueur (dalle de béton)
	Top            float64 // haut du terrain (négatif : la ferme monte au-dessus des champs)
	DecoTop        float64 // haut du décor que la caméra peut montrer (0 : Top)
	Water          []Rect  // l'eau (port) : personne n'y marche
	NoCust         []Rect  // interdit aux clients (l'entrepôt du supermarché)
	navC           *navGrid
	Boats          []*Boat // port : les bateaux de pêche
	dredges        []*Dredge
	solid          *solidIdx           // (solidAt)
	itemIdx        map[Item][]*Station // (byItem)
	itemIdxN       int
	palItems       []Item // (palletItems : les produits qui ont une palette ici)
	palItemsN      int
	salt           *Dredge // le râteau du marais salant (port)
	boatsInit      bool
	Vestiaire      Rect       // porte du vestiaire : on s'y arrête pour ouvrir la page « Personnage »
	Kiosque        Rect       // devant le kiosque à journaux : on s'y arrête pour ouvrir l'historique
	Parc           *Parc      // parc d'attractions : attractions, caisses, visiteurs
	Crep           *Creperie  // crêperie : tables, clients, serveurs
	Pol            *Police    // commissariat : commissaire, lieutenants
	Pris           *Prison    // prison : détenus, fourgons
	Cas            *Caserne   // caserne de pompiers : la prévention
	Bib            *Biblio    // bibliothèque : les livres en cours
	Mus            *Musee     // le musée : ses visiteurs
	Salon          *Salon     // salon de coiffure : zones, clients, coiffeurs
	Zoo            *Zoo       // zoo : enclos, animaux, auges, soigneurs
	Aq             *Aqua      // centre aquatique : zones, visiteurs, vestiaire
	Mine           *Mine      // la mine : wagonnets, tapis, train de la ville
	Bij            *Bijou     // la bijouterie : zones, bijoutiers, vendeurs, clients
	Jap            *Japon     // le restaurant japonais : chefs, tapis roulant, clients
	Hot            *Hotel     // (26/12) l'hôtel : chambres, personnel, clients
	Air            *Airport   // (30/12) l'aéroport : passagers, avions, drugstore
	Vet            *Veto      // (31/12) la clinique vétérinaire : clients et animaux, salles, toilettage
	Cirq           *Cirque    // (31/12) le cirque : séances, familles d'artistes, stands
	Tap            *Tapis     // (19/12) la teinturerie, la parfumerie : le tapis roulant de l'atelier
	Pha            *Pharma    // la pharmacie : patients, pharmaciens, explorateurs
	Hop            *Hopital   // l'hôpital : patients, infirmiers, salles
	Mode           *ModeState // (19/12) la Maison de la Mode : les défilés
	Brico          *Brico     // (24/12) le bricolage : son train, les voitures de la cour des matériaux
	Meub           *Meub      // (25/12) le magasin de meubles : les livraisons, les camions
	Anim           *Anim      // (31/12) l'animalerie : les enclos, le camion

	spawnT   float64
	queueSeq int
	nav      *navGrid
	rng      *rand.Rand
	g        *Game
}

func (p *Place) Station(id string) *Station {
	for _, s := range p.Stations {
		if s.ID == id {
			return s
		}
	}
	return nil
}

func (p *Place) Register() *Station {
	for _, s := range p.Stations {
		if s.Kind == Register {
			return s
		}
	}
	return nil
}

// Registers : caisses construites.
func (p *Place) Registers() []*Station {
	var r []*Station
	for _, s := range p.Stations {
		if s.Kind == Register && s.Built {
			r = append(r, s)
		}
	}
	return r
}

// HasCashier : au moins une caissière embauchée.
func (p *Place) HasCashier() bool {
	if p.Crep != nil {
		return p.g.Levels[p.key("serveurs")] > 0 // (pas de caisse : un serveur suffit)
	}
	if p.Parc != nil {
		for _, r := range p.Parc.Regs {
			if p.g.Levels[p.key("caissiere"+itoa(r.N))] > 0 {
				return true
			}
		}
		return false
	}
	for _, r := range p.Registers() {
		if r.Cashier != nil {
			return true
		}
	}
	return false
}

// manned : quelqu'un encaisse à cette caisse.
func (p *Place) manned(r *Station) bool {
	if r.Cashier != nil {
		return true
	}
	g := p.g
	return g.Cur == p && g.Player != nil && r.Zone.Has(g.Player.Pos)
}

// QueueAt : nombre de clients dans la file d'une caisse.
func (p *Place) QueueAt(r *Station) int {
	n := 0
	for _, c := range p.Customers {
		if c.State == cQueue && c.reg == r {
			n++
		}
	}
	return n
}

func (p *Place) key(s string) string { return p.ID + "." + s }

// Level renvoie le niveau d'une station (1 au départ).
func (p *Place) Level(s *Station) int {
	if s.lvKey == "" || s.lvKey[:len(p.ID)] != p.ID { // (28/12 : sans recoller la clé à chaque appel)
		s.lvKey = p.key(s.ID)
	}
	return 1 + p.g.Levels[s.lvKey]
}

func lvlFactor(l int) float64 { return 1 + 0.35*float64(l-1) }

// shelfFor renvoie l'étal construit qui vend un produit.
func (p *Place) shelfFor(it Item) *Station {
	for _, s := range p.byItem(it) {
		if s.Kind == Shelf && s.Built {
			return s
		}
	}
	return nil
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) step(dt float64, active bool) {
	g := p.g
	if p.ID == "ecole" {
		p.stepSchool(dt, active)
		return
	}
	if p.ID == "parc" {
		p.stepParc(dt, active)
		return
	}
	if p.Pol != nil {
		p.stepPolice(dt, active)
		return
	}
	if p.Pris != nil {
		p.stepPrison(dt, active)
		return
	}
	if p.Cas != nil {
		p.stepCaserne(dt, active)
		return
	}
	if p.Bib != nil {
		p.stepBiblio(dt, active)
		return
	}
	if p.Mus != nil {
		p.stepMusee(dt, active)
		return
	}
	if p.Hop != nil {
		p.stepHopital(dt, active)
		return
	}
	if p.Zoo != nil {
		p.stepZoo(dt, active)
		return
	}
	if p.Aq != nil {
		p.stepAqua(dt, active)
		return
	}
	if p.Mine != nil {
		p.stepMine(dt, active)
		return
	}
	if p.Bij != nil {
		p.stepBijou(dt, active)
		return
	}
	if p.Jap != nil {
		p.stepJapon(dt, active)
		return
	}
	if p.Hot != nil {
		p.stepHotel(dt, active)
		return
	}
	if p.Air != nil {
		p.stepAeroport(dt, active)
		return
	}
	if p.Salon != nil {
		p.stepSalon(dt, active)
		return
	}
	if p.Crep != nil {
		defer p.stepCreperie(dt, active) // (la cuisine comme un atelier, puis la salle)
	}
	if p.Pha != nil {
		defer p.stepPharma(dt, active) // (les laboratoires comme un atelier, puis la boutique)
	}
	if p.Brico != nil {
		defer p.stepBrico(dt, active) // (24/12 : la boutique, puis le train et la cour des matériaux)
	}
	if p.Meub != nil {
		defer p.stepMeub(dt, active) // (25/12 : la boutique, puis les camions de livraison)
	}
	if p.Anim != nil {
		defer p.stepAnim(dt, active) // (31/12 : la boutique, puis les enclos et le camion)
	}
	if p.Vet != nil {
		defer p.stepVeto(dt, active) // (31/12 : le laboratoire comme un atelier, puis les clients et leurs animaux)
	}
	if p.Cirq != nil {
		defer p.stepCirque(dt, active) // (31/12 : les séances, les spectateurs, le camion)
	}
	// une caissière sans client s'ennuie (elle sifflote : dessin)
	// (un incendie : elle fuit au vestiaire, comme les autres employés ; devant des voleurs, elle
	// reste et lève les bras)
	burning := p.Burning()
	if _, hot := hotIDs[p.ID]; hot {
		p.stepInsurance() // (l'assurance incendie paie d'avance sa part des machines détruites)
	}
	for _, r := range p.Registers() {
		if c := r.Cashier; c != nil && burning {
			p.hideWorker(c, dt)
		} else if c != nil {
			if p.QueueAt(r) == 0 {
				c.Bored += dt
			} else {
				c.Bored = 0
			}
		}
	}
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		// vitesse : niveau du bâtiment × points de l'école (agronomes pour les champs,
		// soigneurs pour les animaux, mécaniciens pour les machines de la ferme, chefs ailleurs)
		f, rent := p.speedOf(s)
		if active && s.Kind == Machine {
			f *= p.toqueBoost(s) // toque de chef
		}
		switch s.Kind {
		case Field:
			for i := range s.Plants {
				if s.Plants[i].Young > 0 {
					// verger : l'arbre grandit d'abord (petit, moyen, grand), les fruits viendront ensuite
					s.Plants[i].Young = math.Max(0, s.Plants[i].Young-dt*f*p.waterBoost(s.Plants[i].P)/(TreeTime*s.GrowTime()))
					continue
				}
				if s.Plants[i].G >= 0 && s.Plants[i].G < 1 {
					s.Plants[i].G = math.Min(1, s.Plants[i].G+dt*f*p.waterBoost(s.Plants[i].P)/s.GrowTime())
				}
			}
		case Animal:
			if s.Item == SeveSapo {
				s.Time = p.seveTime() // (17/12 : selon les sapotilliers adultes)
			}
			if s.Item == BrouNoix {
				s.Time = p.brouTime() // (19/12 : selon les noyers adultes)
			}
			if s.Item == FeuilleMurier {
				s.Time = p.feuilleTime() // (19/12 : selon les mûriers adultes)
			}
			s.Working = s.Pile < s.PileMax
			if s.Working {
				s.Timer += dt * f
				if s.Timer >= s.Time {
					s.Timer = 0
					s.Pile++
					g.made(s.Item)
				}
			}
		case Oven:
			p.stepOven(s, dt)
		case Machine:
			ok := s.Pile+max(1, s.Yield) <= s.PileMax // (15/12 : une fabrication qui donne 10 boîtes attend la place pour les 10)
			if ok && p.Crep != nil && s.Item != p.Crep.cfg.base && p.crepDemand(s.Item) <= 0 {
				ok = false // (crêperie : les crêpes garnies seulement sur commande)
			}
			if s.Two && !s.Both {
				ok = s.Pile < s.PileMax || s.Pile2 < s.PileMax
			}
			for _, in := range s.Inputs {
				if s.Buf[in] == 0 {
					ok = false
				}
			}
			s.Working = ok
			if ok {
				s.Timer += dt * f
				if s.Timer >= s.Time {
					s.Timer = 0
					// rentabilité : un tirage par fabrication ; réussi, elle ne consomme rien
					if rent <= 0 || p.rand() >= rent {
						for _, in := range s.Inputs {
							s.Buf[in]--
						}
					}
					n := max(1, s.Yield)
					out, oz := s.Item, s.OutZone
					// deux sorties : chacune son tour (sauf si l'une est pleine)
					if s.Both { // (la carcasse ; la peau en plus, si elle a la place : sinon elle part au compost)
						if s.Pile2 < s.PileMax && g.Owns("mode") {
							s.Pile2++
							g.made(s.Item2)
						}
						s.Pile = min(s.PileMax, s.Pile+n)
					} else if s.Two && ((s.flip && s.Pile2 < s.PileMax) || s.Pile >= s.PileMax) {
						s.Pile2 = min(s.PileMax, s.Pile2+n)
						out, oz = s.Item2, s.OutZone2
					} else {
						s.Pile = min(s.PileMax, s.Pile+n)
					}
					s.flip = !s.flip
					for k := 0; k < n; k++ {
						g.made(out)
					}
					g.emit(Event{Kind: EvMade, Pos: oz.C(), It: out})
				}
			} else {
				s.Timer = math.Min(s.Timer, s.Time*0.999)
			}
		}
	}

	if p.hasDrones() {
		p.stepDrones(dt)
	}
	if p.ID == "port" {
		p.stepPort(dt)
	}
	if p.Tap != nil {
		p.stepTapis(dt)
	}
	if p.Mode != nil {
		p.stepMode(dt)
	}
	// joueur
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
	// employés (pendant un vol : ils se réfugient au vestiaire)
	p.syncStaff()
	robbed := p.robbed()
	for _, w := range p.Workers {
		if robbed {
			p.hideWorker(w, dt)
			continue
		}
		p.workerAI(w, dt)
		p.interact(w, dt)
	}
	// clients (pas de nouveaux pendant un vol)
	p.spawnT -= dt
	if robbed {
		p.spawnT = math.Max(p.spawnT, 1)
	}
	if p.ID == "super" {
		p.syncBarriers()
		if p.spawnT <= 0 {
			// la demande : de quoi remplir le magasin (les visites durent quelques minutes)
			m := p.SuperMaxCust()
			p.spawnT = 100 / float64(max(1, m)) / p.RepFactor() / p.megaBoost() * (0.6 + 0.8*p.rng.Float64())
			if len(p.Customers) < m {
				p.superSpawn()
			}
		}
	} else if p.spawnT <= 0 && p.Crep == nil && p.Pha == nil && p.Vet == nil && p.Cirq == nil {
		p.spawnT = p.spawnInterval() * (0.6 + 0.8*p.rng.Float64())
		n := 0
		for _, s := range p.Stations {
			if s.Kind == Shelf && s.Built {
				n++
			}
		}
		// (28/12, elle : « par moment, comme si les gens venaient tous en même temps et repartaient tous en même temps,
		// puis plus rien. Ça ne fait pas très réaliste ») ceux qui arrivent en voiture comptent déjà : sinon, une
		// voiture mettant une vingtaine de secondes à se garer, une vingtaine partaient d'un coup avant que le premier
		// soit entré, faisaient leurs courses ensemble, passaient en caisse ensemble… et ainsi de suite ; seuls ceux qui
		// retournent à leur voiture (ils ont fini) ne comptent plus
		here := 0
		for _, c := range p.Customers {
			if !c.toCar && c.State != cLeave {
				here++
			}
		}
		// (×1,4 : ceux qui arrivent en voiture comptent maintenant ; autant de clients servis qu'avant)
		lim := min(p.ShopMaxCust(), 3+2*n) * 7 / 5
		if p.ID == "palais" { // (comme au supermarché : tous comptent, jusque dans leur voiture ; ShopMaxCust suit les étals)
			here, lim = len(p.Customers), p.ShopMaxCust()
		}
		if here < lim && !p.meubFull() { // (25/12 : les meubles : pas de client de plus si les camions ne suivent pas)
			p.spawnCustomer()
		}
	}
	for _, c := range p.Customers {
		p.customerStep(c, dt)
	}
	p.stepVehicles(dt)
	alive := p.Customers[:0]
	for _, c := range p.Customers {
		if c.State != cGone {
			alive = append(alive, c)
		} else {
			c.Cart = false
			p.releaseCart(c) // (filet de sécurité : le caddie retourne dans sa colonne)
		}
	}
	p.Customers = alive
}

// NoRep : pas de réputation ici (pas de clients : la ferme d'élevage ; un restaurant,
// où la jauge de bonheur décide des pourboires : la crêperie ; le zoo, où elle ne servait à rien).
func (p *Place) NoRep() bool {
	return p.Crep != nil || p.Salon != nil || p.Bij != nil || p.Zoo != nil || p.Mine != nil || p.ID == "elevage" || p.ID == "huilerie" || p.Pol != nil || p.Pris != nil || p.Cas != nil || p.Hop != nil || p.Bib != nil || p.Mus != nil || p.Air != nil
}

// ShopMaxCust : dans un petit magasin, 10 clients au plus en même temps
// (+1 tous les 10 % de marketing).
func (p *Place) ShopMaxCust() int {
	if p.ID == "palais" { // (13/12, demande : comme au supermarché, la limite suit les étals ouverts ; au plus, le parking)
		n := 0
		for _, s := range p.Stations {
			if s.Kind == Shelf && s.Built {
				n++
			}
		}
		return max(10, min(palaisParkMax, int(float64(PalaisCustPerShelf*n)*(1+p.ptsF("pts_marketing")))))
	}
	if p.Mode != nil { // (19/12 : la Maison de la Mode, quatre boutiques : 10 clients par maison ouverte)
		n := 0
		for m := range ModeMaisons {
			if p.ModeMaisonOpen(m) {
				n++
			}
		}
		return max(1, n) * (10 + p.g.Levels[p.key("pts_marketing")]/10)
	}
	return 10 + p.g.Levels[p.key("pts_marketing")]/10
}

// spawnInterval : temps moyen entre deux clients.
func (p *Place) spawnInterval() float64 {
	n := 0
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			n++
		}
	}
	// plus il y a de produits, plus la ferme attire du monde ;
	// la réputation joue aussi (3 étoiles : normal)
	base := p.SpawnBase / (1 + 0.1*float64(n-1)) / p.RepFactor()
	f := (1 + p.ptsF("pts_marketing")) * p.megaBoost()
	if p.Mode != nil && p.Mode.DefileT > 0 {
		f *= modeDefFx // (un défilé : trois fois plus de monde)
	}
	return base / f
}

// ---------------------------------------------------------------- interactions

func (p *Place) carryCap(a *Agent) int {
	g := p.g
	if a.Kind == PlayerAgent {
		c := 6 + g.playerCapBonus()
		if c < 2 {
			c = 2
		}
		return c
	}
	// (4.1 : plus de brouettes ni de plateaux : seulement l'entraînement de l'école)
	c := 4 + g.Levels[p.key("capacite")] + g.Levels[p.key("pts_ent_cap")]/5
	if (p.ID == "ferme" && isColumnTeam(a.Team)) || (p.ID == "exotique" && a.Team == "fruits") || (p.ID == "huilerie" && huilTreeTeam(a.Team)) {
		c = max(c, ColumnMax) // serre et verger : une cagette, pour emporter toute la colonne
		if p.ID == "ferme" {
			c = max(c, 2*ColumnMax) // (récolte double : la cagette en tient deux fois plus)
		}
	}
	return c
}

// isColumnTeam : une équipe de la serre ou du verger.
func isColumnTeam(id string) bool { return id == "serre" || id == "verger" }

func (p *Place) agentSpeed(a *Agent) float64 {
	g := p.g
	if a.Kind == PlayerAgent {
		if p.ID == "parc" || p.ID == "zoo" { // (au zoo : la voiturette, comme celles des golfs)
			if p.onBuyZone(a.Pos) {
				return 250 * g.playerSpeedF() // (2/12, demande : il freine sur une case d'achat, qu'on visait mal à pleine vitesse)
			}
			return 600 * g.playerSpeedF() // (au parc, immense, le joueur roule en trottinette)
		}
		return 300 * g.playerSpeedF()
	}
	return 170 * (1 + 0.15*float64(g.Levels[p.key("vitesse")])) * (1 + p.ptsF("pts_ent_vit")) * p.whistleBoost(a)
}

// onBuyZone : le point est sur une case d'achat visible (amélioration ou déblocage pas encore fini).
func (p *Place) onBuyZone(at V) bool {
	for _, sp := range p.Spots {
		if sp.Zone.Has(at) && p.SpotVisible(sp) {
			return true
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done && u.Zone.Has(at) && p.Visible(u) {
			return true
		}
	}
	return false
}

// interact fait un échange (au plus) toutes les quelques fractions de seconde.
func (p *Place) interact(a *Agent, dt float64) {
	g := p.g
	a.tick -= dt
	if a.tick > 0 {
		return
	}
	period := 0.09
	if a.Kind == WorkerAgent {
		period = 0.16 / (1 + p.ptsF("pts_mains")) // (points « mains expertes » de l'école)
	}
	capa := p.carryCap(a)
	// nouvelles pousses (joueur seulement)
	// (on ne paie que si l'on s'arrête sur la zone : traverser ne coûte rien)
	if a.Kind == PlayerAgent && !a.Moving && g.Money >= 1 {
		for _, s := range p.Stations {
			if !s.Built || s.Kind != Field || s.Dredged || len(s.Plants) >= len(s.Slots) || !s.PlantZone().Has(a.Pos) {
				continue
			}
			cost := s.PlantCost()
			step := math.Max(1, math.Ceil(cost/25))
			pay := math.Min(step, math.Min(g.Money, cost-s.PlantPaid))
			g.Money -= pay
			s.PlantPaid += pay
			a.tick = 0.05
			g.emit(Event{Kind: EvPay, Pos: s.PlantZone().C()})
			if s.PlantPaid >= cost-1e-6 {
				s.PlantPaid = 0
				pos := s.Slots[len(s.Plants)]
				pl := Plant{P: pos}
				if s.Column && !s.Serre {
					pl.Young = 1 // verger : une case vide, où un arbre va pousser
				}
				s.Plants = append(s.Plants, pl)
				g.emit(Event{Kind: EvPlant, Pos: pos, It: s.Item, Text: "achat"}) // (une nouvelle case achetée)
			}
			return
		}
	}
	// améliorations posées à côté des champs et bâtiments (joueur arrêté)
	if a.Kind == PlayerAgent && !a.Moving && g.Money >= 1 {
		for _, s := range p.Stations {
			if !s.Built || !s.Upgradable() || !s.LevelZone().Has(a.Pos) {
				continue
			}
			u := p.StationUpgrade(s)
			l := g.Levels[u.Key]
			if l >= u.Max {
				continue
			}
			cost := u.Cost(l)
			step := math.Max(1, math.Ceil(cost/30))
			pay := math.Min(step, math.Min(g.Money, cost-s.LvlPaid))
			g.Money -= pay
			s.LvlPaid += pay
			a.tick = 0.05
			g.emit(Event{Kind: EvPay, Pos: s.LevelZone().C()})
			if s.LvlPaid >= cost-1e-6 {
				s.LvlPaid = 0
				g.Levels[u.Key] = l + 1
				g.emit(Event{Kind: EvLevel, Pos: s.LevelZone().C(), Text: s.Name + " : niveau " + itoa(l+2) + " !"})
			}
			return
		}
	}
	// agrandissement des stocks des bâtiments (joueur arrêté)
	if a.Kind == PlayerAgent && !a.Moving && g.Money >= 1 {
		for _, s := range p.Stations {
			if !s.Built || !s.Stockable() || !s.StockZone().Has(a.Pos) {
				continue
			}
			u := p.StockUpgrade(s)
			l := g.Levels[u.Key]
			if l >= u.Max {
				continue
			}
			cost := u.Cost(l)
			step := math.Max(1, math.Ceil(cost/30))
			pay := math.Min(step, math.Min(g.Money, cost-s.StkPaid))
			g.Money -= pay
			s.StkPaid += pay
			a.tick = 0.05
			g.emit(Event{Kind: EvPay, Pos: s.StockZone().C()})
			if s.StkPaid >= cost-1e-6 {
				s.StkPaid = 0
				g.Levels[u.Key] = l + 1
				p.applyCaps()
				g.emit(Event{Kind: EvLevel, Pos: s.StockZone().C(), Text: s.Name + " : stock agrandi !"})
			}
			return
		}
	}
	// améliorations payées en points d'école (commissariat) : d'un coup, si on les a
	if a.Kind == PlayerAgent && !a.Moving {
		for _, sp := range p.Spots {
			if !sp.Zone.Has(a.Pos) { // (28/12 : d'abord la case où l'on est, le reste coûte cher à chaque pas)
				continue
			}
			u := p.SpotUpgrade(sp)
			if u == nil || u.Pts == "" || !p.SpotVisible(sp) {
				continue
			}
			l := g.Levels[u.Key]
			if l < u.Max && g.Buy(u) {
				a.tick = 0.6
				p.applyCaps()
				g.emit(Event{Kind: EvLevel, Pos: sp.Zone.C(), Text: sp.Done(l + 1)})
				return
			}
		}
	}
	// améliorations du lieu posées au sol (caissière, hangar, bord de route)
	if a.Kind == PlayerAgent && !a.Moving && g.Money >= 1 {
		for _, sp := range p.Spots {
			if !sp.Zone.Has(a.Pos) {
				continue
			}
			u := p.SpotUpgrade(sp)
			l := g.Levels[u.Key]
			if u.Pts != "" || l >= u.Max || (sp.Shelf != nil && l >= p.DroneMax(sp.Shelf)) || !p.SpotVisible(sp) {
				continue
			}
			cost := u.Cost(l)
			step := math.Max(1, math.Ceil(cost/30))
			pay := math.Min(step, math.Min(g.Money, cost-sp.Paid))
			g.Money -= pay
			sp.Paid += pay
			a.tick = 0.05
			g.emit(Event{Kind: EvPay, Pos: sp.Zone.C()})
			if sp.Paid >= cost-1e-6 {
				sp.Paid = 0
				g.Levels[u.Key] = l + 1
				g.syncFarmTotal()
				p.applyCaps()
				g.emit(Event{Kind: EvLevel, Pos: sp.Zone.C(), Text: sp.Done(l + 1)})
			}
			return
		}
	}
	// déblocages (joueur seulement, arrêté)
	if a.Kind == PlayerAgent && !a.Moving {
		for _, u := range p.Unlocks {
			if u.Done || !p.Visible(u) || !u.Zone.Has(a.Pos) || g.Money < 1 {
				continue
			}
			step := math.Max(1, math.Ceil(u.Cost/45))
			pay := math.Min(step, math.Min(g.Money, u.Cost-u.Paid))
			g.Money -= pay
			u.Paid += pay
			a.tick = 0.05
			g.emit(Event{Kind: EvPay, Pos: u.Zone.C()})
			if u.Paid >= u.Cost-1e-6 {
				p.complete(u)
			}
			return
		}
	}
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		switch s.Kind {
		case Field:
			// on replante les cases vides avec les graines que l'on porte
			if s.Replant && s.Zone.Has(a.Pos) && a.count(s.Seed) > 0 {
				r := 80.0
				if a.Kind == WorkerAgent {
					r = 45
				}
				best, bd := -1, r
				for i, pl := range s.Plants {
					if pl.Empty() {
						if d := pl.P.Dist(a.Pos); d < bd {
							best, bd = i, d
						}
					}
				}
				if best >= 0 {
					s.Plants[best].G = 0
					g.Stats.Replanted++
					a.remove(s.Seed)
					a.tick = period
					who := ""
					if a.Kind == WorkerAgent {
						who = "ouvrier" // (les ouvriers replantent sans bruit)
					}
					g.emit(Event{Kind: EvPlant, Pos: s.Plants[best].P, It: s.Item, Text: who})
					return
				}
			}
			if !s.Zone.Has(a.Pos) || a.load() >= capa {
				continue
			}
			if a.Kind == WorkerAgent && (a.job == nil || a.job.phase != 0 || a.job.src != s) {
				continue
			}
			// on ne ramasse pas ce qui ne sert à rien (ex. du blé sans moulin ni étable)
			if a.Kind == PlayerAgent && !p.useful(s.Item) {
				continue
			}
			r := 80.0
			if a.Kind == WorkerAgent {
				r = 45
			}
			best, bd := -1, r
			for i, pl := range s.Plants {
				if pl.G >= 1 {
					if d := pl.P.Dist(a.Pos); d < bd {
						best, bd = i, d
					}
				}
			}
			if best >= 0 {
				s.Plants[best].G = 0
				if s.Replant {
					s.Plants[best].G = -1 // il faudra replanter
				}
				n := min(p.fieldYield(s), capa-a.load())
				if a.job != nil {
					n = max(1, min(n, a.job.want-a.job.got)) // un ouvrier ne prend que ce qu'il lui faut
				}
				for k := 0; k < n; k++ {
					a.Carry = append(a.Carry, s.Item)
				}
				a.tick = period
				g.Stats.Harvested += n
				g.emit(Event{Kind: EvHarvest, Pos: s.Plants[best].P, It: s.Item})
				if a.job != nil {
					a.job.got += n
				}
				return
			}
		case Animal, Machine, Pallet:
			out := s.Zone
			if s.Kind == Machine {
				out = s.OutZone
			}
			if p.ID == "ecole" && a.Kind == PlayerAgent && a.count(s.Item) >= p.wanted(s.Item) {
				continue // à l'école, on ne prend que le matériel demandé
			}
			if IsSeed(s.Item) && a.Kind == PlayerAgent && a.count(s.Item) >= p.Empties(s.Item) {
				continue // on ne prend que les graines qu'on va planter
			}
			if s.Two && s.OutZone2.Has(a.Pos) && s.Pile2 > 0 && a.load() < capa && (a.Kind == PlayerAgent && p.useful(s.Item2) || (a.job != nil && a.job.phase == 0 && a.job.src == s && a.job.it == s.Item2)) {
				s.Pile2--
				a.Carry = append(a.Carry, s.Item2)
				a.tick = period
				g.emit(Event{Kind: EvTake, Pos: s.OutZone2.C(), It: s.Item2})
				if a.job != nil {
					a.job.got++
				}
				return
			}
			if out.Has(a.Pos) && s.Pile > 0 && (a.load() < capa || IsSeed(s.Item)) && (a.Kind == PlayerAgent || (a.job != nil && a.job.phase == 0 && a.job.src == s && a.job.it == s.Item)) {
				if !IsSeed(s.Item) {
					s.Pile-- // (les sachets de graines ne s'épuisent pas)
				}
				a.Carry = append(a.Carry, s.Item)
				a.tick = period
				g.emit(Event{Kind: EvTake, Pos: out.C(), It: s.Item})
				if a.job != nil {
					a.job.got++
				}
				return
			}
			if s.Kind == Machine && s.Zone.Has(a.Pos) {
				if p.Crep != nil && a.Kind == WorkerAgent && (a.job == nil || a.job.dst != s) {
					break // (crêperie : le commis ne dépose qu'au poste où il va, pas en passant)
				}
				for _, in := range s.Inputs {
					if s.Buf[in] < s.BufMax && a.count(in) > 0 {
						a.remove(in)
						s.Buf[in]++
						a.tick = period
						g.emit(Event{Kind: EvDrop, Pos: s.Zone.C(), It: in})
						return
					}
				}
			}
		case Oven:
			// à droite, les pizzas cuites ; à gauche, on enfourne les crues
			if s.OutZone.Has(a.Pos) && a.load() < capa {
				for _, it := range Pizzas {
					if s.Buf[it] > 0 && ((a.Kind == PlayerAgent && p.useful(it)) || (a.job != nil && a.job.phase == 0 && a.job.src == s && a.job.it == it)) {
						s.Buf[it]--
						a.Carry = append(a.Carry, it)
						a.tick = period
						g.emit(Event{Kind: EvTake, Pos: s.OutZone.C(), It: it})
						if a.job != nil {
							a.job.got++
						}
						return
					}
				}
			}
			if s.Zone.Has(a.Pos) && (a.Kind == PlayerAgent || (a.job != nil && a.job.dst == s)) && ovenLoad(s) < s.BufMax {
				for _, it := range a.Carry {
					if _, ok := CookedPizza(it); ok {
						a.remove(it)
						s.ovenPut(it)
						a.tick = period
						g.emit(Event{Kind: EvDrop, Pos: s.Zone.C(), It: it})
						return
					}
				}
			}
		case Shelf:
			// le joueur arrêté sous l'étal (sa case, à côté de la place du client) reprend
			// ce que la commande en cours demande ici, et seulement ce qui manque
			if a.Kind == PlayerAgent && !a.Moving && s.Stock > 0 && a.load() < capa && p.PickWanted(s) && s.PickZone().Has(a.Pos) {
				s.Stock--
				s.booked = min(s.booked, s.Stock)
				a.Carry = append(a.Carry, s.Item)
				a.tick = period
				g.emit(Event{Kind: EvTake, Pos: s.Body.C(), It: s.Item})
				return
			}
			if s.Zone.Has(a.Pos) && s.Stock < s.StockMax && a.count(s.Item) > 0 {
				a.remove(s.Item)
				s.Stock++
				a.tick = period
				g.emit(Event{Kind: EvDrop, Pos: s.Body.C(), It: s.Item})
				return
			}
		case Store:
			// on y dépose ; l'ouvrier seulement si c'est son travail (le surplus)
			if s.Zone.Has(a.Pos) && s.Stock < s.StockMax && a.count(s.Item) > 0 &&
				(a.Kind == PlayerAgent || (a.job != nil && a.job.dst == s)) {
				a.remove(s.Item)
				s.Stock++
				a.tick = period
				g.emit(Event{Kind: EvDrop, Pos: s.Body.C(), It: s.Item})
				return
			}
		case OrderBox:
			if a.Kind == PlayerAgent && s.Zone.Has(a.Pos) && g.Order != nil && g.Order.Place() == p.ID {
				for _, it := range a.Carry {
					if g.Order.Need(it) > 0 {
						a.remove(it)
						g.Order.add(it)
						a.tick = period
						g.emit(Event{Kind: EvDrop, Pos: s.Body.C(), It: it})
						if g.Order.Done() {
							g.finishOrder(s.Body.C())
						}
						return
					}
				}
			}
		case Dock:
			if s.Zone.Has(a.Pos) {
				for _, it := range a.Carry {
					if p.need(s, it)+s.claim[it] > 0 || (a.Kind == PlayerAgent && p.g.dockAccepts(s, it) && s.Buf[it] < s.BufMax) {
						a.remove(it)
						s.Buf[it]++
						a.tick = period
						g.emit(Event{Kind: EvDrop, Pos: s.Body.C(), It: it})
						return
					}
				}
			}
		case Trash:
			// on ne jette que volontairement : le joueur s'arrête dessus,
			// l'ouvrier y vient exprès (il n'a trouvé aucune livraison)
			wants := (a.Kind == PlayerAgent && !a.Moving) || (a.Kind == WorkerAgent && a.job == nil && a.noDestT >= 4)
			if wants && s.Zone.Has(a.Pos) && len(a.Carry) > 0 {
				a.Carry = a.Carry[:len(a.Carry)-1]
				a.tick = period
				g.emit(Event{Kind: EvTrash, Pos: s.Body.C()})
				return
			}
		}
	}
	a.tick = 0.03
}

// Visible : on ne montre que les deux prochains déblocages.
func (p *Place) Visible(u *Unlock) bool {
	if p.ID == "super" || p.ID == "ecole" || p.ID == "parc" || p.Crep != nil || p.Salon != nil || p.Aq != nil || p.Zoo != nil || p.Mine != nil || p.Bij != nil || p.Jap != nil || p.Hot != nil || p.Air != nil {
		return !u.Done && (u.Requires == nil || u.Requires())
	}
	if p.ID == "boucherie" {
		return !u.Done && (u.Requires == nil || u.Requires()) && p.firstInZone(u)
	}
	if p.ID == "palais" {
		return p.palaisVisible(u)
	}
	if u.Requires != nil && !u.Requires() {
		return false // (montré verrouillé, avec la raison)
	}
	shown := 0
	for _, v := range p.Unlocks {
		if v.Done || (v.Requires != nil && !v.Requires()) {
			continue
		}
		if v == u {
			return shown < 2
		}
		shown++
	}
	return false
}

func (p *Place) complete(u *Unlock) {
	u.Done = true
	u.Paid = u.Cost
	for _, s := range p.Stations {
		if s.Unlock == u.ID {
			s.Built = true
		}
	}
	p.g.emit(Event{Kind: EvUnlock, Pos: u.Zone.C(), Text: u.Name})
	// un client vient tout de suite
	p.spawnT = math.Min(p.spawnT, 1)
}

// ---------------------------------------------------------------- déplacement

func (p *Place) solidAt(q V, r float64) bool { return p.solidFor(q, r, false) }

// solidFor : player : le joueur, qui traverse les murs.
func (p *Place) solidFor(q V, r float64, player bool) bool {
	if q.X < p.MinX()+20 || q.Y < p.Top+20 || q.X > p.MaxX()-20 || q.Y > p.H-20 {
		return true
	}
	if r > solidMaxR {
		return p.solidAtSlow(q, r)
	}
	ix := p.solidIndex()
	k := solidKey(q)
	for _, s := range ix.st[k] {
		if player && s.Wall() {
			continue
		}
		if s.Body.Grow(r).Has(q) {
			return true
		}
	}
	for _, w := range ix.water[k] {
		if w.Grow(r).Has(q) {
			return true
		}
	}
	return false
}

// L'index des obstacles d'un lieu : les bâtiments (et l'eau) rangés par carrés de 256 de côté.
// solidAt ne regarde plus que ceux du carré où il se trouve (avant : tous les bâtiments du lieu,
// à chaque point de chaque trajet ; au supermarché, cela faisait des pics de 30 ms).
// Il est refait quand le nombre de bâtiments construits change (vérifié une fois par pas).
const (
	solidCell = 256.0
	solidMaxR = 24.0 // les obstacles sont rangés avec cette marge
)

type solidIdx struct {
	t     float64
	built int
	st    map[[2]int][]*Station
	water map[[2]int][]Rect
}

func solidKey(q V) [2]int {
	return [2]int{int(math.Floor(q.X / solidCell)), int(math.Floor(q.Y / solidCell))}
}

func (p *Place) solidIndex() *solidIdx {
	if p.solid != nil && p.solid.t == p.g.T {
		return p.solid
	}
	ix := p.solid
	if ix == nil {
		ix = &solidIdx{built: -1}
		p.solid = ix
	}
	ix.t = p.g.T
	if n := p.builtCount(); n != ix.built {
		ix.built = n
	} else {
		return ix // (rien de neuf : une fois par pas, on compte seulement les bâtiments construits)
	}
	ix.st = map[[2]int][]*Station{}
	ix.water = map[[2]int][]Rect{}
	each := func(r Rect, fn func(k [2]int)) {
		g := r.Grow(solidMaxR)
		a, b := solidKey(V{g.X, g.Y}), solidKey(V{g.X + g.W, g.Y + g.H})
		for x := a[0]; x <= b[0]; x++ {
			for y := a[1]; y <= b[1]; y++ {
				fn([2]int{x, y})
			}
		}
	}
	for _, s := range p.Stations {
		if s.Built && s.Solid() {
			s := s
			each(s.Body, func(k [2]int) { ix.st[k] = append(ix.st[k], s) })
		}
	}
	for _, w := range p.Water {
		w := w
		each(w, func(k [2]int) { ix.water[k] = append(ix.water[k], w) })
	}
	return ix
}

// solidAtSlow : l'ancienne façon (pour une marge plus grande que celle de l'index).
func (p *Place) solidAtSlow(q V, r float64) bool {
	for _, s := range p.Stations {
		if !s.Built || !s.Solid() {
			continue
		}
		if s.Body.Grow(r).Has(q) {
			return true
		}
	}
	for _, w := range p.Water {
		if w.Grow(r).Has(q) {
			return true
		}
	}
	return false
}

// moveAgent déplace dans la direction voulue en glissant le long des murs.
func (p *Place) moveAgent(pos *V, dir V, dist float64) bool { return p.moveFor(pos, dir, dist, false) }

// moveFor : player : le joueur (il traverse les murs).
func (p *Place) moveFor(pos *V, dir V, dist float64, player bool) bool {
	if dir.Len() < 1e-6 || dist <= 0 {
		return false
	}
	d := dir.Norm().Mul(dist)
	const r = 16.0
	solidAt := func(q V, r float64) bool { return p.solidFor(q, r, player) }
	if solidAt(*pos, r) {
		// coincé dans un bâtiment qui vient d'apparaître : on en sort librement
		*pos = pos.Add(d)
		return true
	}
	moved := false
	nx := V{pos.X + d.X, pos.Y}
	if !solidAt(nx, r) {
		*pos = nx
		moved = true
	}
	ny := V{pos.X, pos.Y + d.Y}
	if !solidAt(ny, r) {
		*pos = ny
		moved = true
	}
	return moved
}

// MovePlayer applique la direction choisie au clavier (longueur ≤ 1).
func (g *Game) MovePlayer(dir V, dt float64) {
	pl := g.Player
	p := g.Cur
	if p == nil || pl == nil {
		return
	}
	if th := g.Theft; th != nil && th.Scared && th.Place == p.ID {
		return // (terrorisé par les voleurs : il ne répond plus avant d'être dans sa zone)
	}
	pl.Moving = dir.Len() > 0.05
	if !pl.Moving {
		pl.holdT = 0
		return
	}
	// il démarre doucement, puis prend toute sa vitesse : une petite pression sur une
	// flèche ne fait qu'un petit pas (à grande vitesse, on peut se placer précisément)
	pl.holdT += dt
	ramp := 0.25 + 0.75*math.Min(1, pl.holdT/0.45)
	pl.Face = dir.Norm()
	was := pl.Pos
	p.moveFor(&pl.Pos, dir, p.agentSpeed(pl)*ramp*math.Min(1, dir.Len())*dt, true)
	if p.robbed() && p.Yard.W > 0 && !p.Yard.Has(pl.Pos) { // (pendant un vol, on ne sort pas de sa zone)
		x, y := V{pl.Pos.X, was.Y}, V{was.X, pl.Pos.Y} // (on glisse le long du bord)
		switch {
		case p.Yard.Has(x):
			pl.Pos = x
		case p.Yard.Has(y):
			pl.Pos = y
		default:
			pl.Pos = was
		}
		if !p.Yard.Has(pl.Pos) {
			g.Theft.Scared = true
		}
	}
	pl.WalkT += dt
}

// walk rapproche un PNJ de sa cible, en contournant les obstacles s'il bloque.
func (p *Place) walk(a *Agent, to V, speed, dt float64) bool {
	d := to.Sub(a.Pos)
	if d.Len() < 8 {
		a.Moving = false
		return true
	}
	a.Moving = true
	a.WalkT += dt
	// un bâtiment entre nous et la cible ? on calcule un chemin qui le contourne
	a.routeT -= dt
	if a.routeTo.Dist(to) > 20 || a.routeT <= 0 {
		a.route = nil
		a.routeTo = to
		a.routeT = 1.5
		if !p.clear(a.Pos, to) {
			a.route = p.route(a.Pos, to)
		}
	}
	for len(a.route) > 1 && a.Pos.Dist(a.route[0]) < 14 {
		a.route = a.route[1:]
	}
	next := to
	if len(a.route) > 0 {
		next = a.route[0]
	}
	nd := next.Sub(a.Pos)
	step := math.Min(nd.Len(), speed*dt)
	dir := nd.Norm()
	if a.sideT > 0 {
		a.sideT -= dt
		dir = a.sideDir.Add(dir.Mul(0.3)).Norm()
	}
	a.Face = dir
	p.moveAgent(&a.Pos, dir, step)
	// coincé ?
	a.stuckT += dt
	if a.stuckT > 0.4 {
		if a.Pos.Dist(a.lastPos) < speed*0.4*0.25 {
			// on fait un petit pas de côté (par rapport au prochain point du chemin),
			// court même quand on va vite, puis on recalcule le chemin
			side := V{-nd.Y, nd.X}.Norm()
			if p.rng.Intn(2) == 0 {
				side = side.Mul(-1)
			}
			a.sideDir = side
			a.sideT = (0.3 + 0.3*p.rng.Float64()) * 170 / math.Max(170, speed)
			a.routeT = 0
		}
		a.stuckT = 0
		a.lastPos = a.Pos
	}
	return false
}

func (p *Place) rand() float64 { return p.rng.Float64() }

// PlantCost : prix de la prochaine pousse d'un champ (de plus en plus cher).
// (une case de serre ou de verger : bien plus chère qu'une pousse de maïs ;
// les lieux loin sur la carte : tout est plus cher, prices.go)
func (s *Station) PlantCost() float64 {
	c := s.rawPlantCost(len(s.Plants))
	if s.scale > 0 && s.scale != 1 {
		c = niceRound(c * s.scale)
	}
	return c
}

// Empties : cases vides (à replanter) de la colonne qui utilise ces graines.
func (p *Place) Empties(seed Item) int {
	n := 0
	for _, s := range p.Stations {
		if s.Built && s.Replant && s.Seed == seed {
			for _, pl := range s.Plants {
				if pl.Empty() {
					n++
				}
			}
		}
	}
	return n
}

// PlantZone : case où l'on se place pour acheter la prochaine pousse.
func (s *Station) PlantZone() Rect {
	if len(s.Plants) >= len(s.Slots) {
		return Rect{}
	}
	c := s.Slots[len(s.Plants)]
	return Rect{c.X - 38, c.Y - 40, 76, 76}
}

// Upgradable : champs, animaux et machines ont des niveaux.
func (s *Station) Upgradable() bool {
	if s.place == "ecole" {
		return false // les étagères de fournitures n'ont pas de niveaux
	}
	// (4.1 : plus de niveaux du tout : seuls les points de l'école font aller plus vite
	// les champs, les animaux et les machines ; il reste l'augmentation des stocks)
	return false
}

// LevelZone : case d'amélioration, à côté du champ ou du bâtiment.
func (s *Station) LevelZone() Rect {
	b := s.Body
	if s.Kind == Field {
		return Rect{b.X + b.W - 104, b.Y + b.H + 14, 100, 84}
	}
	return Rect{b.X + b.W + 14, b.Y + 40, 104, 104}
}

// Spot : case au sol pour une amélioration du lieu.
type Spot struct {
	ID         string // suffixe de la clé d'amélioration (caissiere, ouvriers…)
	Label      string
	Zone       Rect
	Paid       float64
	Done       func(lvl int) string // message une fois acheté
	Needs      string               // n'apparaît qu'une fois cette amélioration achetée
	Team       string               // embauche d'un ouvrier de cette zone (ferme)
	Shelf      *Station             // achat du drone de cet étal (ferme)
	NeedsBuilt string               // n'apparaît qu'une fois cette station construite (port), tant qu'il reste à acheter
	Room       *Room                // école : table ou prof de cette salle
}

func (p *Place) SpotUpgrade(sp *Spot) *Upgrade {
	key := p.key(sp.ID)
	for _, u := range p.PlaceUpgrades() {
		if u.Key == key {
			if sp.Shelf != nil && u.Max > 1 {
				// drones de la ferme : un 2e et un 3e seulement si le produit part vers plusieurs lieux
				c := *u
				c.Max = min(u.Max, max(p.DroneMax(sp.Shelf), p.g.Levels[u.Key]))
				return &c
			}
			if p.Parc != nil {
				return p.parcSpotMax(sp, u)
			}
			if p.Zoo != nil {
				return p.zooSpotMax(sp, u)
			}
			if p.Aq != nil {
				return p.aqSpotMax(sp, u)
			}
			return u
		}
	}
	return nil
}

func (p *Place) SpotVisible(sp *Spot) bool {
	if p.spotHidden(sp) {
		return false
	}
	if sp.Room != nil {
		u := p.SpotUpgrade(sp)
		return sp.Room.built && p.g.Levels[u.Key] < u.Max
	}
	if p.Bib != nil {
		u := p.SpotUpgrade(sp)
		return u != nil && p.g.Levels[u.Key] < u.Max && p.bibSpotOK(sp.ID)
	}
	if p.Pris != nil { // (à la prison : tant qu'il reste à acheter, une fois ce qui précède acheté)
		u := p.SpotUpgrade(sp)
		return u != nil && p.g.Levels[u.Key] < u.Max && p.prisSpotOK(sp.ID)
	}
	if p.Pol != nil || p.Cas != nil || p.Hop != nil { // (au commissariat, à la caserne : tant qu'il reste à acheter, une fois le précédent acheté)
		u := p.SpotUpgrade(sp)
		return u != nil && p.g.Levels[u.Key] < u.Max && (sp.Needs == "" || p.g.Levels[p.key(sp.Needs)] > 0)
	}
	if p.Salon != nil {
		return p.salSpotVisible(sp)
	}
	if p.Aq != nil {
		return p.aqSpotVisible(sp)
	}
	if p.Mine != nil {
		return p.mineSpotVisible(sp)
	}
	if p.Bij != nil {
		return p.bijSpotVisible(sp)
	}
	if p.Jap != nil {
		return p.japSpotVisible(sp)
	}
	if p.Hot != nil {
		return p.hotSpotVisible(sp)
	}
	if p.Air != nil {
		return p.airSpotVisible(sp)
	}
	if p.Pha != nil {
		return p.phaSpotVisible(sp)
	}
	if p.Vet != nil {
		return p.vetSpotVisible(sp)
	}
	if p.Cirq != nil {
		return p.cirqSpotVisible(sp)
	}
	if p.Crep != nil {
		l := p.g.Levels[p.key(sp.ID)]
		switch sp.ID {
		case "serveurs":
			return l < len(p.CrepTablesBuilt()) // (autant que de tables)
		case "ouvriers":
			n := p.crepPostes() // (autant que de postes)
			if p.Station("four") != nil && p.crepPostes() == len(p.Crep.cfg.recipes) {
				n++ // (pizzeria : un de plus pour le four, une fois toutes les pizzas achetées ; 10/12, signalé : jamais proposé)
			}
			return l < n
		case "parking":
			return p.CrepParkN(l) < len(p.CrepTablesBuilt())+5 && l < p.SpotUpgrade(sp).Max
		}
	}
	if sp.Shelf != nil {
		return p.g.Levels[p.key(sp.ID)] > 0 || (sp.Shelf.Built && p.dockEver(sp.Shelf)) // (18/12 : le drone, dès l'étal construit ; 31/12 : si un quai pourra emporter son produit)
	}
	if sp.Team != "" && p.ID == "super" {
		z := superZone(sp.Team)
		u := p.SpotUpgrade(sp)
		return z != nil && z.Open(p.g) && u != nil && p.g.Levels[u.Key] < u.Max
	}
	if sp.Team != "" && teamZonesOf(p.ID) != nil {
		u := p.SpotUpgrade(sp)
		return p.ZoneOpen(sp.Team) && u != nil && p.g.Levels[u.Key] < u.Max
	}
	if sp.Team != "" {
		// dès que la zone existe, tant qu'il reste des ouvriers à embaucher
		// (les prix guident vers l'ordre maïs, blé, maïs, blé…)
		f := p.Station(teamAnchor(sp.Team))
		u := p.SpotUpgrade(sp)
		if isColumnTeam(sp.Team) && p.g.Levels[u.Key] >= p.columnHires(sp.Team) {
			return false // (un ouvrier par colonne ouverte)
		}
		return f != nil && f.Built && p.g.Levels[u.Key] < u.Max
	}
	if sp.NeedsBuilt != "" {
		st := p.Station(sp.NeedsBuilt)
		u := p.SpotUpgrade(sp)
		return st != nil && st.Built && u != nil && p.g.Levels[u.Key] < u.Max
	}
	return sp.Needs == "" || p.g.Levels[p.key(sp.Needs)] > 0
}

// RepFactor : effet de la réputation sur la fréquentation (×0,67 à ×1,33).
func (p *Place) RepFactor() float64 { return 0.5 + p.Rep/6 }

// reputation fait évoluer la réputation après le passage d'un client.
func (p *Place) reputation(d float64) {
	p.Rep = math.Max(1, math.Min(5, p.Rep+d))
}

// ---------------------------------------------------------------- stocks

// Stockable : bâtiments dont on peut agrandir le stock (entrée et sortie).
func (s *Station) Stockable() bool {
	if s.place == "mine" {
		return strings.HasPrefix(s.ID, "fonderie_") // (la mine : seulement les fonderies, 12/12)
	}
	if s.place == "elevage" {
		return elevageAnimals[s.ID] || strings.HasPrefix(s.ID, "abattoir_") // (bâtiments d'animaux et abattoirs)
	}
	if s.IsCasier() {
		return false // (le fleuriste : les casiers de la chambre froide ont déjà 40 places)
	}
	if (s.place == "teinturerie" || s.place == "parfumerie" || s.place == "filature" || s.place == "mode") && s.Body.Y < 400 {
		return false // (la teinturerie : les cuves et la réserve de gomme, sans case « Stock + » : la rangée reste aérée)
	}
	if s.ID == "seve" || s.ID == "brou" || s.ID == "cire" || s.ID == "feuilles" {
		return false // (le tonneau de sève du sapotillier : pas de place pour la case, il se vide vite)
	}
	return (s.Kind == Machine || s.Kind == Animal) && s.place != "ecole"
}

// StockZone : case « stock », sous la case de niveau, à droite du bâtiment.
func (s *Station) StockZone() Rect {
	b := s.Body
	return Rect{b.X + b.W + 14, b.Y + 40, 104, 104} // (à la place de l'ancienne case « Niveau »)
}

// StockUpgrade : agrandir le stock d'un bâtiment.
func (p *Place) StockUpgrade(s *Station) *Upgrade {
	return &Upgrade{Key: p.key(s.ID + "_stock"), Name: s.Name + " : stock", Max: 5, Base: math.Max(60, s.BaseCost*0.5), Mult: 2.2,
		Desc: func(l int) string { return "Stock du bâtiment agrandi (niveau " + itoa(l) + ")." }}
}

// applyCaps recalcule les capacités selon les améliorations achetées.
func (p *Place) applyCaps() {
	g := p.g
	for _, s := range p.Stations {
		if s.baseBuf == 0 && s.basePile == 0 && s.baseStock == 0 {
			s.baseBuf, s.basePile, s.baseStock = s.BufMax, s.PileMax, s.StockMax
		}
		if s.Stockable() {
			l := g.Levels[p.key(s.ID+"_stock")]
			s.BufMax = s.baseBuf + 5*l
			s.PileMax = s.basePile + 6*l
			if p.Mine != nil {
				s.BufMax = s.baseBuf + 20*l // (les fonderies de la mine : 20 minerais et 20 charbons de plus par niveau)
			}
			if p.Crep != nil && s.Kind == Machine && s.Item != p.Crep.cfg.base {
				s.PileMax = 1 // (crêperie : un plat à la fois ; « Stock + » n'agrandit que ses ingrédients)
			}
		}
		if s.Kind == Shelf {
			s.StockMax = shelfN(s.baseStock, g.Levels[p.key("etals")])
		}
		if p.Mine != nil && s.Kind == Store && strings.HasPrefix(s.ID, "stock_") {
			// (l'entrepôt de la mine : sa taille dès le chargement, sinon ses cases étaient coupées à 40)
			s.StockMax = MineStoreMax(g.Levels[p.key("entrepot")])
		}
	}
}

// useful : ce produit peut-il aller quelque part dans ce lieu (étal, machine, quai) ?
func (p *Place) useful(it Item) bool {
	if IsSeed(it) {
		return p.Empties(it) > 0
	}
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		switch s.Kind {
		case Shelf:
			if s.Item == it {
				return true
			}
		case Machine:
			for _, in := range s.Inputs {
				if in == it {
					return true
				}
			}
		case Dock:
			if p.g.dockAccepts(s, it) {
				return true
			}
		case Oven:
			if _, ok := CookedPizza(it); ok {
				return true
			}
		}
	}
	return false
}

// FieldTimeMult : durée de pousse d'un champ complet, par rapport à une seule pousse.
var FieldTimeMult = 6.0

// GrowTime : durée de pousse au niveau 1. Les premières pousses d'un champ
// poussent vite (bon départ) ; un grand champ pousse plus lentement, pour que
// les améliorations de vitesse servent vraiment.
func (s *Station) GrowTime() float64 {
	if s.Column {
		return s.Time * (1 + 0.25*float64(len(s.Plants)-1)) // 8 cases : ×2,75
	}
	k := math.Min(1, float64(len(s.Plants)-1)/10)
	return s.Time * (1 + (FieldTimeMult-1)*k)
}

// FieldYield : récoltes par pousse mûre selon le niveau du champ.
// fieldYield : ce que donne une case mûre de ce champ (serre et verger de ma ferme : récolte
// double, pour que les ouvriers suivent la pousse rapide des agronomes).
func (p *Place) fieldYield(s *Station) int {
	y := FieldYield(p.Level(s))
	if p.ID == "ferme" && s.Column {
		y *= 2
	}
	return y
}

func FieldYield(level int) int {
	switch {
	case level >= 9:
		return 3
	case level >= 5:
		return 2
	}
	return 1
}

// CashTime : secondes par objet passé en caisse (caissière ; le joueur va plus vite).
// Le joueur à côté d'une caissière l'aide : leurs vitesses s'additionnent.
func (p *Place) CashTime(r *Station) float64 {
	if r.Cashier == nil {
		return CashPlayer // le joueur
	}
	t := CashBase / (1 + 2*p.ptsF("pts_caisse")) // (4.1 : seulement les points « Caisses » de l'école)
	if p.ID == "super" {
		t = CashPlayer / (1 + 2*p.ptsF("pts_caisse")) // caisses à scanner
	}
	if p.PlayerHelps(r) {
		t = 1 / (1/t + 1/CashPlayer)
	}
	return t
}

// HelpDist : distance à la caissière en deçà de laquelle le joueur l'aide.
const HelpDist = 170.0

// PlayerHelps : le joueur est-il à côté de la caissière de cette caisse ?
func (p *Place) PlayerHelps(r *Station) bool {
	g := p.g
	return r.Cashier != nil && p.ID != "ecole" && g.Cur == p && g.Player != nil && g.Player.Pos.Sub(r.Spot).Len() < HelpDist // (l'accueil de l'école : pas de caisse)
}

// cashUpgrade : vitesse d'encaissement des caissières d'un lieu.
func (p *Place) cashUpgrade(name string, base float64) *Upgrade {
	return &Upgrade{Key: p.key("encaisse"), Name: name, Max: 8, Base: base, Mult: 2.1,
		Desc: func(l int) string {
			t := CashBase / (1 + 0.5*float64(l))
			return "Une caissière passe un objet en " + ftoa1(t) + " s (toi : " + ftoa1(CashPlayer) + " s)."
		}}
}

func ftoa1(v float64) string {
	n := int(math.Round(v * 10))
	if n%10 == 0 {
		return itoa(n / 10)
	}
	return itoa(n/10) + "," + itoa(n%10)
}

// temps d'encaissement d'un objet (secondes)
var CashBase, CashPlayer = 1.2, 0.5

// speedOf : vitesse d'une station (niveau × points de l'école) et chance de ne
// pas consommer un ingrédient (rentabilité).
func (p *Place) speedOf(s *Station) (f, rent float64) {
	f, rent = p.speedOf0(s)
	if (p.ID == "elevage" && elevageAnimals[s.ID]) || (p.ID == "ferme" && animalIDs[s.ID]) {
		f *= p.g.boostF("veto", "") // cadeau du vétérinaire : animaux (et abeilles) ×2
	}
	return
}

func (p *Place) speedOf0(s *Station) (f, rent float64) {
	g := p.g
	switch {
	case s.Kind == Field && (p.ID == "huilerie" || p.ID == "exotique") && s.Column: // (10/12 : les arbres fruitiers de la ferme exotique aussi)
		return 1 + p.ptsF("pts_arbres"), 0 // (l'huilerie : les arbres ont leurs propres points)
	case s.Kind == Field && p.ID == "ferme" && s.Column && s.Serre: // (7/12, demande : la serre et le verger ont leurs propres points)
		return 1 + p.ptsF("pts_serre"), 0
	case s.Kind == Field && p.ID == "ferme" && s.Column:
		return 1 + p.ptsF("pts_verger"), 0
	case s.Kind == Field:
		return 1 + p.ptsF("pts_agro"), 0
	// (plus de niveaux : +3 % par point de soigneur, de mécanicien ou de chef)
	case p.ID == "elevage" && elevageAnimals[s.ID]:
		return 1 + 3*p.ptsF("pts_soin"), RentSave(g.Levels[p.key("pts_soin_rent")])
	case p.ID == "elevage" && s.Kind == Machine:
		return 1 + 3*p.ptsF("pts_mac_vit"), RentSave(g.Levels[p.key("pts_mac_rent")])
	case p.ID == "port" && s.Kind == Machine: // (le séchoir à algues : vitesse seulement)
		return 1 + 3*p.ptsF("pts_mac_vit"), 0
	case p.ID == "filature" && filAnimals[s.ID]: // (19/12 : les moutons, les chèvres, les lapins, les vers à soie)
		return 1 + 3*p.ptsF("pts_soin"), RentSave(g.Levels[p.key("pts_soin_rent")])
	case s.IsSylTas(): // (le sylviculteur : un tas du parc à grumes range les troncs, sans plus)
		return 1, 0
	case s.IsCasier(): // (le fleuriste : un casier de la chambre froide range les fleurs, sans plus)
		return 1, 0
	case (p.ID == "exotique" || p.ID == "domaine" || p.ID == "huilerie" || p.ID == "herbo" || p.ID == "pharma" || p.ID == "fleuriste" || p.ID == "teinturerie" || p.ID == "parfumerie" || p.ID == "filature" || p.ID == "mode" || p.ID == "sylvi" || p.ID == "papeterie" || p.ID == "bricolage" || p.ID == "meubles" || p.ID == "animalerie") && s.Kind == Machine:
		return 1 + 3*p.ptsF("pts_mac_vit"), RentSave(g.Levels[p.key("pts_mac_rent")])
	case p.ID == "ferme" && animalIDs[s.ID]:
		return 1 + 3*p.ptsF("pts_soin"), RentSave(g.Levels[p.key("pts_soin_rent")]) // (sélection génétique)
	case p.ID == "ferme" && s.Kind == Machine:
		return 1 + 3*p.ptsF("pts_mac_vit"), RentSave(g.Levels[p.key("pts_mac_rent")])
	case p.Crep != nil && s.Kind == Machine:
		k := "suc"
		switch {
		case s.Item == p.Crep.cfg.base:
			k = "nat"
		case isSalee(s.Item) || p.ID == "pizzeria": // (à la pizzeria : tous les chefs des pizzas)
			k = "sal"
		}
		if p.ID == "mer" { // (la mer : « sal » pour les plats, « suc » pour les entrées)
			k = "suc"
			if IsMerMain(s.Item) {
				k = "sal"
			}
		}
		if p.ID == "italien" { // (30/12 : un seul groupe de chefs)
			k = "sal"
		}
		if p.ID == "grand" { // (29/12 : « suc » les entrées, « sal » les plats, « nat » les desserts)
			k = []string{"suc", "sal", "nat"}[max(0, GrandCourse(s.Item))]
		}
		return 1 + 3*p.ptsF("pts_chef_"+k+"_vit"), RentSave(g.Levels[p.key("pts_chef_"+k+"_rent")])
	case p.ID == "palais" && s.Kind == Machine && s.Item == Pectine: // (le chaudron à pectine : ses propres points)
		return 1 + 3*p.ptsF("pts_pectine_vit"), RentSave(g.Levels[p.key("pts_pectine_rent")])
	case p.ID == "palais" && s.Kind == Machine && s.Item == Chicle: // (le four à chiclé aussi, 17/12)
		return 1 + 3*p.ptsF("pts_chicle_vit"), RentSave(g.Levels[p.key("pts_chicle_rent")])
	case p.ID == "palais" && s.Kind == Machine: // (les points de l'espace de la machine)
		return 1 + 3*p.ptsF("pts_"+s.Team+"_vit"), RentSave(g.Levels[p.key("pts_"+s.Team+"_rent")])
	case p.cooks() && s.Kind == Machine:
		return 1 + 3*p.ptsF("pts_chef_vit"), RentSave(g.Levels[p.key("pts_chef_rent")])
	case p.ID == "pates" && s.Kind == Machine && s.Item == Semoule: // (30/12, demande : le moulin à semoule a ses propres points)
		return 1 + 3*p.ptsF("pts_moulin_vit"), RentSave(g.Levels[p.key("pts_moulin_rent")])
	case p.ID == "sauciere" && s.Kind == Machine: // (25/12)
		return 1 + 3*p.ptsF("pts_mac_vit"), RentSave(g.Levels[p.key("pts_mac_rent")])
	case p.ID == "pates" && s.Kind == Machine:
		return 1 + 3*p.ptsF("pts_mac_vit"), RentSave(g.Levels[p.key("pts_mac_rent")])
	}
	return lvlFactor(p.Level(s)), 0
}

// UnlockNow : débloque tout de suite (captures d'écran).
func (p *Place) UnlockNow(id string) {
	for _, u := range p.Unlocks {
		if u.ID == id && !u.Done {
			p.complete(u)
		}
	}
}
