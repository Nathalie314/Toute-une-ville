package sim

import (
	"math"
	"math/rand"
	"sort"
	"strings"
)

// ---------------------------------------------------------------- événements

type EvKind int

const (
	EvHarvest EvKind = iota
	EvTake
	EvDrop
	EvMade
	EvTrash
	EvPay
	EvUnlock
	EvCoin
	EvAngry
	EvHire
	EvPlant
	EvLevel
	EvBadge
	EvTruck
	EvPoint // un élève quitte l'école (Text : type de point)
	EvBoost // une classe reçoit son matériel (Text : nom de la classe)
	EvOrder // une nouvelle commande arrive (Text : le message)
	EvZoo   // zoo : un bébé est né (Amount 1) ou un animal est mort (−1) ; Text : son espèce
	EvSalon // salon de coiffure : une action réussie (Amount 1) ou ratée (−1), au-dessus du client
	EvBijou // bijouterie : un bijou acheté (It), une étoile gagnée (Amount 1) ou perdue (−1) ; Text : la raison
)

type Event struct {
	Kind   EvKind
	Pos    V
	It     Item
	Amount float64
	Text   string
	Place  string // lieu où ça se passe ("" : toute la ville)
}

// ---------------------------------------------------------------- tenues

type Outfit struct {
	ID, Name, Desc string
	Cost           float64
	Speed          float64   // multiplicateur de vitesse
	Cap            int       // objets portés en plus (ou en moins)
	ChefBoost      float64   // machines proches plus rapides
	TipBonus       float64   // pourboire quand tu encaisses toi-même
	Colors         [3]uint32 // haut, bas, chapeau
}

// Outfits : plus de tenues à acheter (4.1) ; la tenue de départ donne les couleurs du personnage.
var Outfits = []Outfit{
	{ID: "fermier", Name: "Fermier", Desc: "La tenue de départ.", Speed: 1, Colors: [3]uint32{0xd9534f, 0x3b6ea8, 0xe8c26a}},
}

func OutfitByID(id string) *Outfit {
	for i := range Outfits {
		if Outfits[i].ID == id {
			return &Outfits[i]
		}
	}
	return &Outfits[0]
}

// ---------------------------------------------------------------- améliorations

type Upgrade struct {
	Key   string // clé dans Levels
	Name  string
	Desc  func(lvl int) string
	Now   bool // la description parle du niveau actuel (et non du suivant)
	Max   int
	Costs []float64 // prix de chaque niveau (si absent : Base × Mult^niveau)
	Base  float64
	Mult  float64
	Pts   string // payé en points d'école de ce type (formation = université…), pas en argent
}

func (u *Upgrade) Cost(lvl int) float64 {
	c := 0.0
	if lvl < len(u.Costs) {
		c = u.Costs[lvl]
	} else {
		c = math.Round(u.Base * math.Pow(u.Mult, float64(lvl)))
	}
	if u.Pts != "" { // (des points : ni coefficient ni négociation ; le cadeau du commissariat)
		if PtsMult != nil {
			c = math.Ceil(c * PtsMult(u.Key))
		}
		return c
	}
	if CostScale != nil {
		if s := CostScale(u.Key); s != 1 {
			c = niceRound(c * s) // (lieu loin sur la carte : prices.go)
		}
	}
	if CostMult != nil {
		c = math.Round(c * CostMult(u.Key))
	}
	if InsureMult != nil {
		c = math.Round(c * InsureMult(u.Key, lvl))
	}
	return c
}

// InsureMult : l'assurance incendie (racheter un niveau qui a brûlé coûte moins cher) ; nil : 1.
var InsureMult func(key string, lvl int) float64

// CostScale : coefficient des prix selon le rang du lieu de l'amélioration sur la carte.
var CostScale func(key string) float64

// CostMult : réduction des prix (négociation, points de lycée), selon le lieu de l'amélioration.
var CostMult func(key string) float64

// PtsMult : un multiplicateur du prix en points d'école (le cadeau du commissariat) ; nil : 1.
var PtsMult func(key string) float64

var NightHours = []float64{1, 2, 4, 8, 12, 24}

// ---------------------------------------------------------------- partie

type Stats struct {
	Served    int
	Missed    int
	Earned    float64
	Played    float64
	Harvested int
	Replanted int            // sachets de graines plantés (serre)
	Made      map[string]int // produits fabriqués (machines et animaux), par nom
	Happy     int
	Angry     int
	Delivered int
	Orders    int     // commandes spéciales livrées
	Tips      float64 `json:",omitempty"` // pourboires ramassés (crêperie)
}

type incomeRec struct {
	t, a  float64 // a : revenu régulier, sans cadeau (gains pendant l'absence)
	real  float64 // l'argent vraiment gagné (cadeau et commandes compris)
	place string
}

type Game struct {
	fretList []FretClient            // (30/12) les clients possibles du fret (FretClients)
	Feves    *FeveSave               // (26/12) les événements du mois : fèves, décorations du musée (feves.go)
	today    string                  // la date du jour (« 2027-01-05 ») donnée par l'interface ; vide : l'horloge
	Theft    *Theft                  // le vol en cours (événements)
	History  []HistEntry             // les 10 derniers événements, le plus récent en premier (history.go)
	Custody  []*Custody              // des voleurs en garde à vue (commissariat)
	comingTo map[string]*[NItems]int // (palletRoom : ce qui arrive vers chaque lieu, recalculé à chaque pas)
	comingT  float64
	placeIdx map[string]*Place // (Place : les lieux par identifiant)
	bgN      int               // (28/12) compteur des pas, pour alterner les lieux qu'on ne regarde pas
	stepping string            // lieu en train d'avancer (pour les événements)
	Money    float64
	Places   []*Place
	Cur      *Place // lieu où se trouve le joueur (nil : carte de la ville)
	Player   *Agent
	Levels   map[string]int
	Outfit   string
	Owned    map[string]bool
	T        float64
	Stats    Stats
	Badges   map[string]bool
	badgeT   float64
	diagT    float64            // (rayons vides du supermarché)
	TruckT   map[string]float64 // chrono de chaque camion (par quai)

	Events       []Event
	Order        *Order            // commande spéciale en cours (ferme)
	Boost        *Boost            // cadeau d'une commande en cours (un seul à la fois)
	Fav          map[string]string // favoris : touche ("1" à "9", "0") → lieu
	orderT       float64           // avant la prochaine commande
	lastOrder    string            // la dernière commande (qui + quoi)
	income       []incomeRec
	sessionStart float64 // g.T à l'ouverture du jeu (l'historique des gains part de là)
	rng          *rand.Rand
	musCache     map[string]float64 // (le musée) le multiplicateur des gains de chaque lieu
	musN         int
}

// DefaultFav : les favoris au départ : les dix premiers lieux de la rangée du haut de la carte,
// dans l'ordre (30/11 : l'école, en bas, a ses lettres, E et K ; avant, elle était sur le 2).
func DefaultFav() map[string]string {
	f := map[string]string{}
	for i, id := range TopRow() {
		if i >= 10 {
			break
		}
		f[itoa((i+1)%10)] = id
	}
	return f
}

// FavKey : la touche d'un lieu ("" : pas un favori).
func (g *Game) FavKey(id string) string {
	for k, v := range g.Fav {
		if v == id {
			return k
		}
	}
	return ""
}

// SetFav : ce lieu va sur cette touche (il quitte son ancienne touche ; le lieu
// qui y était n'a plus de touche).
func (g *Game) SetFav(key, id string) {
	if BottomRow[id] {
		return // (les lieux du bas ont leurs lettres)
	}
	for k, v := range g.Fav {
		if v == id {
			delete(g.Fav, k)
		}
	}
	g.Fav[key] = id
}

func NewGame() *Game {
	resetHandPrices() // (les prix de vente repartent de ceux écrits à la main : la règle des gains les refait)
	g := &Game{Levels: map[string]int{}, Badges: map[string]bool{}, Owned: map[string]bool{"fermier": true}, Outfit: "fermier", rng: rand.New(rand.NewSource(7))}
	g.Fav = DefaultFav()
	g.Levels["migr.fav2"] = 1
	g.Levels["migr.salpts"] = 1
	g.Levels["migr.agro3"] = 1    // (une nouvelle partie : la serre et le verger ont déjà leurs points)
	g.Levels["migr.argent"] = 1   // (une nouvelle partie : la zone de l'argent d'abord, l'or s'achète)
	g.Levels["migr.bijtrain"] = 1 // (une nouvelle partie achète ses drones)
	g.Levels["migr.trainpts"] = 1
	g.Levels["migr.bijwagon"] = 1
	g.Levels["migr.japtab"] = 1
	g.Levels["migr.minetri"] = 1
	g.Levels["migr.equilibrage"] = 1 // (une nouvelle partie : pas de « Le jeu a beaucoup changé »)
	g.Places = []*Place{newFarm(g), newSuper(g), newWorkshop(g, bakerySpec), newWorkshop(g, cremerieSpec), newWorkshop(g, iceSpec), newSchool(g), newElevage(g), newBoucherie(g), newExotic(g), newPort(g), newDomaine(g), newCreperie(g), newWorkshop(g, patisserieSpec), newPates(g), newHerbo(g), newSauciere(g), newParc(g), newPharma(g), newHuilerie(g), newPizzeria(g), newSalon(g), newZoo(g), newAqua(g), newPalais(g), newMine(g), newBijou(g), newJapon(g), newFleuriste(g), newTeinture(g), newParfum(g), newFilature(g), newMode(g), newMer(g), newSylvi(g), newPapeterie(g), newBrico(g), newMeubles(g), newHotel(g), newGrand(g), newItalien(g), newAeroport(g), newAnimalerie(g), newVeto(g), newCirque(g), newPolice(g), newPrison(g), newCaserne(g), newHopital(g), newBiblio(g), newMusee(g)}
	g.sortPlaces()
	for _, p := range g.Places {
		p.arrangeDocks() // (les quais au plus près des étals qu'ils servent : quais.go)
	}
	for _, id := range []string{"commissariat", "salon"} { // (01/01 : le salon aussi)
		p := g.Place(id)
		p.fitYardTele(len(g.Places) + 1) // (30/12, demande : la zone du joueur couvre toutes les cases déplacement)
	}
	for _, p := range g.Places {
		p.applyCaps()
		for _, s := range p.Stations {
			s.place = p.ID
		}
	}
	// négociation (lycée) : les améliorations du lieu coûtent moins cher
	CostMult = func(key string) float64 {
		id, _, ok := strings.Cut(key, ".")
		if !ok {
			return 1
		}
		return 1 / (1 + float64(g.Levels[id+".pts_nego"])/100)
	}
	// les rayons du supermarché (d'après les prix de base des lieux d'origine : le
	// supermarché garde ses prix), puis les prix selon le rang du lieu sur la carte
	g.fixRayonCosts()
	InsureMult = g.insureMult
	CostScale = g.keyScale
	PtsMult = g.ptsMult
	g.applyMapPrices()
	g.superPrices()      // (rayons et magasiniers : au palier du lieu qui fournit chaque produit)
	g.policePrices()     // (au prix réel des lieux de la carte : la crèmerie ne coûte pas 0)
	g.applyTimeRule()    // (les temps de fabrication, selon le nombre d'ingrédients : temps.go)
	g.applyGainRule()    // (les prix de vente : gains.go)
	g.applyMachineRule() // (les prix des machines, selon ce qu'elles rapportent : gains.go)
	// l'école est ouverte dès le début, gratuitement, avec une table et un prof
	if sc := g.Place("ecole"); sc != nil {
		sc.Owned, sc.Price = true, 0
		g.Levels["ecole.prof_"+sc.Rooms[0].ID] = 1
	}
	g.Levels[AvocatierKey] = 1
	g.Levels[RayonsAgrumesKey] = 1
	g.Levels["migr.depart"] = 1  // (une nouvelle partie achète son premier four)
	g.Levels[AbattoirsKey] = 1   // (les abattoirs de la ferme d'élevage s'achètent à part)
	g.Levels["premier.init"] = 1 // (une nouvelle partie : les pages des premiers points s'ouvriront toutes)
	g.Player = &Agent{Kind: PlayerAgent, Face: V{0, 1}}
	g.Enter(g.Places[0])
	g.Money = 0
	return g
}

// MapOrder : les lieux dans l'ordre de la carte de la ville (ui.go, drawMap). Il
// fixe l'ordre des listes (points d'école…) ; les prix suivent PriceRank (la rangée
// du haut, sans l'école). Un nouveau lieu se met ici, à sa place sur la carte.
var MapOrder = []string{"ferme", "musee", "ecole", "biblio", "super", "cremerie", "exotique", "boulangerie", "glacier", "port", "elevage", "boucherie", "domaine", "creperie", "patisserie", "pates", "huilerie", "herbo", "sauciere", "parc", "pharma", "pizzeria", "salon", "zoo", "aqua", "italien", "palais", "mine", "bijouterie", "japon", "fleuriste", "teinturerie", "parfumerie", "filature", "mode", "mer", "sylvi", "papeterie", "bricolage", "meubles", "hotel", "grand", "aeroport", "animalerie", "veto", "cirque", "commissariat", "prison", "caserne", "hopital"}

// PriceRank : le rang du lieu dans la rangée du haut de la carte (les lieux qui rapportent ou
// produisent : 1 ma ferme, 2 le supermarché, 3 la crèmerie…) ; c'est lui qui fixe les prix.
// L'école, le commissariat, la prison, l'hôpital (rangée du bas) : 0, hors du calcul des prix.
func PriceRank(id string) int {
	for i, m := range TopRow() {
		if m == id {
			return i + 1
		}
	}
	return 0
}

// MapRank : position du lieu dans MapOrder (l'ordre des listes) ; 0 si inconnu.
func MapRank(id string) int {
	for i, m := range MapOrder {
		if m == id {
			return i + 1
		}
	}
	return 0
}

// sortPlaces : g.Places dans l'ordre de la carte (les lieux inconnus à la fin).
func (g *Game) sortPlaces() {
	sort.SliceStable(g.Places, func(i, j int) bool {
		ri, rj := MapRank(g.Places[i].ID), MapRank(g.Places[j].ID)
		if ri == 0 {
			ri = 1 << 20
		}
		if rj == 0 {
			rj = 1 << 20
		}
		return ri < rj
	})
}

func (g *Game) Place(id string) *Place {
	// (22/12) un index des lieux, refait si la liste change (appelé des millions de fois)
	if len(g.placeIdx) != len(g.Places) {
		g.placeIdx = make(map[string]*Place, len(g.Places))
		for _, p := range g.Places {
			g.placeIdx[p.ID] = p
		}
	}
	if p, ok := g.placeIdx[id]; ok {
		return p
	}
	for _, p := range g.Places {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (g *Game) Enter(p *Place) {
	g.Cur = p
	if p != nil {
		g.Player.Pos = p.Start
		g.Player.Carry = nil
	}
}

func (g *Game) outfit() *Outfit    { return OutfitByID(g.Outfit) }
func (g *Game) OutfitNow() *Outfit { return g.outfit() }

func (g *Game) emit(e Event) {
	if e.Place == "" {
		e.Place = g.stepping
	}
	g.Events = append(g.Events, e)
}

func (g *Game) earn(a float64, at V, place string) {
	a = math.Round(a * g.museeMult(place) * g.feveMult()) // (le musée : les badges font monter les gains, hors ligne aussi ;
	// les fèves du mois et leurs décorations aussi)
	pre := a
	a *= g.boostF("ventes", place) // cadeau : ventes ×2 dans ce lieu
	if place == "mine" {
		a *= g.boostF("ville", "") // commande de la ville livrée : ses lingots payés ×2
	}
	if place == "parc" {
		a *= g.boostF("parc", "") // commande du parc livrée : ses gains ×2
		if g.Boosted("parc_malus", "") {
			a /= 2 // commande du parc ratée : ses gains ÷2
		}
	}
	g.income = append(g.income, incomeRec{t: g.T, a: pre, real: a, place: place}) // (a : sans le cadeau, il ne compte pas pour les absences)
	g.Money += a
	g.Stats.Earned += a
	g.emit(Event{Kind: EvCoin, Pos: at, Amount: a, Text: place})
}

func (g *Game) priceMult(p *Place) float64 {
	return 1 + p.ptsF("pts_comptable")
}

// Rate : argent gagné par seconde sur les 5 dernières minutes.
func (g *Game) Rate() float64 { return g.rateOver(300) }

// RateLong : revenu moyen sur 15 minutes (sert aux gains pendant l'absence,
// pour qu'un pic juste avant de quitter ne compte pas trop).
func (g *Game) RateLong() float64 { return g.rateOver(900) }

// RateOffline : le revenu qui continue en ton absence (sans la crêperie ni le parc :
// ils n'ouvrent que quand tu joues, comme l'école).
func (g *Game) RateOffline() float64 {
	r := g.rateOver(900)
	crep := 0.0
	vol := ""
	if g.Theft != nil {
		vol = g.Theft.Place // (des voleurs : ce lieu rapporte seulement après leur départ, TheftSave.Taux)
	}
	for _, x := range g.income {
		if (x.place == "creperie" || x.place == "pizzeria" || x.place == "mer" || x.place == "grand" || x.place == "italien" || x.place == "aeroport" || x.place == "japon" || x.place == "salon" || x.place == "parc" || x.place == "aqua" || (vol != "" && x.place == vol)) && x.t >= g.T-900 {
			crep += x.a
		}
	}
	return math.Max(0, r-crep/math.Min(900, math.Max(60, g.T)))
}

func (g *Game) rateOver(win float64) float64 {
	k := 0
	for k < len(g.income) && g.income[k].t < g.T-900 {
		k++
	}
	g.income = g.income[k:]
	sum := 0.0
	for _, r := range g.income {
		if r.t >= g.T-win {
			sum += r.a
		}
	}
	span := math.Min(win, math.Max(60, g.T))
	return sum / span
}

// EarningsByPlace : l'argent gagné par chaque lieu sur les win dernières
// secondes de jeu (ventes, cadeaux et commandes compris), et la durée vraiment
// couverte (moins de win au début d'une séance : rien n'est compté hors ligne).
func (g *Game) EarningsByPlace(win float64) (map[string]float64, float64) {
	g.rateOver(win) // (range l'historique)
	out := map[string]float64{}
	for _, r := range g.income {
		if r.t >= g.T-win {
			out[r.place] += r.real
		}
	}
	return out, math.Min(win, math.Max(60, g.T-g.sessionStart))
}

// earnBonus : de l'argent qui ne compte pas dans le revenu régulier (commandes).
func (g *Game) earnBonus(a float64, at V, place string) {
	a = math.Round(a)
	g.income = append(g.income, incomeRec{t: g.T, real: a, place: place})
	g.Money += a
	g.Stats.Earned += a
	g.emit(Event{Kind: EvCoin, Pos: at, Amount: a, Text: place})
}

// Step fait avancer toute la ville d'un pas de temps.
func (g *Game) Step(dt float64) {
	g.T += dt
	g.Stats.Played += dt
	// (28/12, sa testeuse : « le jeu commence à avoir des "lags" qui font que parfois le temps affiché s'écoule
	// moitié moins vite que le réel ») le lieu qu'on regarde avance à chaque pas (60 par seconde, mouvements
	// fluides) ; les autres un pas sur deux, d'un pas double (30 par seconde : le rythme de tous les tests),
	// la moitié d'un côté, la moitié de l'autre : presque deux fois moins de calcul
	g.bgN++
	for i, p := range g.Places {
		if p.Owned {
			p.bgT += dt
			if p != g.Cur && dt < 1.0/45 && (g.bgN+i)%2 != 0 {
				continue
			}
			g.stepping = p.ID // (les sons ne s'entendent que dans le lieu où l'on est)
			p.step(p.bgT, p == g.Cur)
			p.bgT = 0
		}
	}
	g.stepping = ""
	g.syncPallets()
	g.stepTrucks(dt)
	g.stepRayonDiag(dt)
	g.openPolice() // (avec le supermarché)
	g.stepCustody(dt)
	g.openPrison()  // (avec la première garde à vue)
	g.openCaserne() // (avec la boulangerie)
	g.syncEpid()    // (avec le parc d'attractions)
	g.openHopital() // (avec le parc d'attractions)
	g.openBiblio()  // (avec le premier point d'université)
	g.stepOrders(dt)
	g.stepBoost(dt)
	g.badgeT += dt
	if g.badgeT > 1 {
		g.badgeT = 0
		g.checkBadges(true)
	}
}

// ---------------------------------------------------------------- personnel

func (p *Place) syncStaff() {
	g := p.g
	if p.ID == "ferme" {
		// une équipe par zone
		for _, t := range FarmTeams {
			n := min(g.Levels[p.key(teamKey(t.ID))], t.Max) // (une sauvegarde d'avant peut en avoir plus)
			have := 0
			for _, w := range p.Workers {
				if w.Team == t.ID {
					have++
				}
			}
			for ; have < n; have++ {
				pos := p.teamRest(t.ID)
				w := &Agent{Kind: WorkerAgent, Pos: pos, Look: len(p.Workers) + 1, Face: V{0, 1}, Team: t.ID}
				w.lastPos = w.Pos
				p.Workers = append(p.Workers, w)
				g.emit(Event{Kind: EvHire, Pos: w.Pos})
			}
		}
	}
	if p.ID == "super" {
		// des magasiniers par espace
		for _, z := range SuperZones {
			n := g.Levels[p.key(teamKey(z.ID))]
			have := 0
			for _, w := range p.Workers {
				if w.Team == z.ID {
					have++
				}
			}
			for ; have < n; have++ {
				w := &Agent{Kind: WorkerAgent, Pos: superRest(z.ID), Look: len(p.Workers) + 1, Face: V{0, 1}, Team: z.ID}
				w.lastPos = w.Pos
				p.Workers = append(p.Workers, w)
				g.emit(Event{Kind: EvHire, Pos: w.Pos})
			}
		}
	}
	// ferme d'élevage, boucherie : des employés par espace
	for _, z := range teamZonesOf(p.ID) {
		n := min(g.Levels[p.key(teamKey(z.ID))], z.Max()) // (au plus le maximum de l'espace)
		have := 0
		for _, w := range p.Workers {
			if w.Team == z.ID {
				have++
			}
		}
		for ; have < n; have++ {
			w := &Agent{Kind: WorkerAgent, Pos: p.zoneRest(z.ID), Look: len(p.Workers) + 1, Face: V{0, 1}, Team: z.ID}
			w.lastPos = w.Pos
			p.Workers = append(p.Workers, w)
			g.emit(Event{Kind: EvHire, Pos: w.Pos})
		}
	}
	n := g.Levels[p.key("ouvriers")]
	for p.ID != "ferme" && p.ID != "super" && teamZonesOf(p.ID) == nil && len(p.Workers) < n {
		w := &Agent{Kind: WorkerAgent, Pos: p.Inside, Look: len(p.Workers) + 1, Face: V{0, 1}}
		w.lastPos = w.Pos
		p.Workers = append(p.Workers, w)
		g.emit(Event{Kind: EvHire, Pos: w.Pos})
	}
	for i, r := range p.Registers() {
		if r.Cashier == nil && r.HireKey != "" && g.Levels[p.key(r.HireKey)] > 0 {
			r.Cashier = &Agent{Kind: CashierAgent, Pos: r.Spot, Face: V{0, 1}, Look: 99 + i*7}
			g.emit(Event{Kind: EvHire, Pos: r.Spot})
		}
	}
}

// ---------------------------------------------------------------- achats

// Buy achète un niveau d'amélioration. Renvoie faux si impossible.
func (g *Game) Buy(u *Upgrade) bool {
	l := g.Levels[u.Key]
	if l >= u.Max {
		return false
	}
	if !g.hireOK(u.Key) || !g.droneBuyable(u.Key) || !g.schoolOK(u.Key) {
		return false // les ouvriers de la ferme s'embauchent dans l'ordre
	}
	c := u.Cost(l)
	if u.Pts != "" { // (payé en points d'école)
		if g.Points(u.Pts) < int(c) {
			return false
		}
		g.Levels["pts."+u.Pts] -= int(c)
		g.Levels[u.Key] = l + 1
		return true
	}
	if g.Money < c {
		return false
	}
	g.Money -= c
	g.Levels[u.Key] = l + 1
	g.autoWear(u.Key)
	g.syncFarmTotal()
	for _, p := range g.Places {
		p.applyCaps()
	}
	return true
}

// ---------------------------------------------------------------- catalogue

func pct(v float64) string { return itoa(int(math.Round(v))) + " %" }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

// MairieUpgrades : améliorations valables pour toute la ville.
func MairieUpgrades() []*Upgrade {
	return []*Upgrade{
		{Key: "mairie.veilleur", Name: "Veilleur de nuit", Max: 5, Costs: []float64{1500, 6000, 25000, 90000, 300000},
			Desc: func(l int) string {
				return "Tes employés travaillent pendant ton absence : " + itoa(int(NightHours[l])) + " h maximum."
			}},
	}
}

// PlaceUpgrades : améliorations propres à un lieu.
func (p *Place) PlaceUpgrades() []*Upgrade {
	if p.ups != nil {
		return p.ups
	}
	k := p.key
	ups := []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{150},
			Desc: func(l int) string {
				if l > 0 {
					return "Elle encaisse les clients à ta place."
				}
				return "Encaisse les clients à ta place. Indispensable quand tu n'es pas là !"
			}},
		{Key: k("etals"), Name: "Étals plus grands", Max: 6, Base: 200, Mult: 2.3,
			Desc: func(l int) string { return "Chaque étal contient " + itoa(shelfN(12, l)) + " produits." }},
	}
	if p.ID == "ferme" {
		shelvesTo100(ups[1]) // (les étals de la ferme montent jusqu'à 100 produits)
		ups = append(ups, p.droneUpgrades(1)...)
		for _, t := range FarmTeams {
			t := t
			ups = append(ups, &Upgrade{Key: k(teamKey(t.ID)), Name: "Ouvrier " + t.Name, Max: t.Max, Now: true, Costs: teamCosts(t.ID),
				Desc: func(l int) string {
					return "Il ne travaille que dans la zone " + t.Name + " : champ, bâtiments et étals. Embauchés : " + itoa(l) + "."
				}})
		}
	}
	p.ups = ups // (gardées : avant, la ferme les refaisait à chaque image)
	return ups
}

// StationUpgrade : amélioration du niveau d'une station (vitesse, stock).
func (p *Place) StationUpgrade(s *Station) *Upgrade {
	base := math.Max(30, s.BaseCost*0.6)
	if s.UpMult > 0 {
		base = math.Max(30, base*s.UpMult)
	}
	return &Upgrade{Key: p.key(s.ID), Name: s.Name, Max: 9, Base: base, Mult: 1.9,
		Desc: func(l int) string {
			txt := "Niveau " + itoa(l+1) + " : " + pct(100*lvlFactor(l+1)-100) + " plus rapide."
			if s.Kind == Field {
				if y := FieldYield(l + 1); y > 1 {
					txt += " Chaque pousse donne " + itoa(y) + " récoltes."
				} else {
					txt += " (Au niveau 5 : 2 récoltes par pousse.)"
				}
			}
			return txt
		}}
}

// PriceMult : multiplicateur de prix de la ferme (label bio).
func (g *Game) PriceMult() float64 { return g.priceMult(g.Places[0]) }

// Shopping : le client fait ses courses dans les rayons.
func (c *Customer) Shopping() bool { return c.State == cShop && len(c.path) == 0 }

// Wanted : produit que le client cherche en ce moment (-1 si aucun).
func (c *Customer) Wanted() int {
	if c.State != cShop || c.idx >= len(c.Wants) {
		return -1
	}
	return int(c.Wants[c.idx].It)
}

// QueueLen : nombre de clients qui attendent à la caisse.
func (p *Place) QueueLen() int {
	n := 0
	for _, c := range p.Customers {
		if c.State == cQueue {
			n++
		}
	}
	return n
}

// hireOK : un ouvrier de la ferme ne s'embauche que si son champ existe.
func (g *Game) hireOK(key string) bool {
	for _, p := range g.Places {
		for _, z := range teamZonesOf(p.ID) {
			if key == p.key(teamKey(z.ID)) {
				return p.ZoneOpen(z.ID) // (ferme d'élevage, boucherie : l'espace doit exister)
			}
		}
	}
	for _, t := range FarmTeams {
		if key == "ferme."+teamKey(t.ID) {
			f := g.farm().Station(teamAnchor(t.ID))
			if isColumnTeam(t.ID) && g.Levels[key] >= g.farm().columnHires(t.ID) {
				return false // (un ouvrier par colonne ouverte)
			}
			return f != nil && f.Built
		}
	}
	return true
}

// shelvesTo100 : des étals (ou des vitrines) qui montent jusqu'à 100 produits (22 niveaux de +4,
// au lieu de 6) : les 6 premiers niveaux gardent leurs prix, les suivants augmentent plus
// doucement (×1,6). Tous les lieux (10/12, demande : « tous les étals à 100, dans tous les lieux »).
func shelvesTo100(et *Upgrade) { shelvesTo100From(et, 12) }

// ShelfCap : ce que contient au plus un étal agrandi.
const ShelfCap = 100

// etalsTo100 : « Étals plus grands » de ce lieu jusqu'à 100 (étals de départ : base produits).
func (p *Place) etalsTo100(base int) {
	for _, u := range p.ups {
		if u.Key == p.key("etals") {
			shelvesTo100From(u, base)
		}
	}
}

// shelfN : ce que contient un étal de départ base au niveau l de « Étals plus grands ».
func shelfN(base, l int) int { return min(base+4*l, max(base, ShelfCap)) }

// shelvesTo100From : de même pour des étals qui contiennent déjà base produits (les rayons du
// supermarché, les frigos de l'élevage, les réserves de l'huilerie : 30) ; le dernier niveau est
// borné à 100 (ShelfCap).
func shelvesTo100From(et *Upgrade, base int) {
	et.Max = (ShelfCap - base + 3) / 4
	et.Costs = nil
	for l := 0; l < et.Max; l++ {
		if l < 6 {
			et.Costs = append(et.Costs, math.Round(et.Base*math.Pow(et.Mult, float64(l))))
		} else {
			et.Costs = append(et.Costs, niceRound(et.Costs[l-1]*1.6))
		}
	}
}
