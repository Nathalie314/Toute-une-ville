package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// L'HÔTEL (26/12, après le magasin de meubles ; plan de la conceptrice). Un grand hôtel : au rez-de-chaussée
// l'accueil (quatre guichets), le restaurant du petit-déjeuner, la réserve et la salle de pause ; quatre étages de
// dix chambres, dessinés côte à côte, reliés par l'ascenseur.
//
// Les chambres s'achètent une à une ; elles sont vides. Les hommes et femmes à tout faire (un par étage) vont
// chercher les meubles à la réserve (lit, table de chevet, armoire, chaise, table) et les montent. Chacun se forme
// sur une case de la salle de pause (niveaux 2 à 5 : 10 puis 20 points du collège, 10 puis 20 points du lycée) ; à
// son niveau, il améliore les meubles d'une chambre libre (un meuble neuf de plus : le meuble monte d'un niveau).
// Un meuble s'use : il survit à un certain nombre de clients (lit 5, table 10, armoire 3, chevet 7, chaise 20) ;
// au-delà, il perd un niveau, ou disparaît au niveau 1. Sans lit, la chambre ferme.
//
// Le personnel de ménage (un par étage) change les draps (obligatoires : sans eux, la chambre n'ouvre pas), la
// serviette, le savon, pose une feuille et un crayon sur la table et une truffe sur la table de chevet. Il porte
// un objet à la fois, plus avec les points d'école (charge).
//
// Le panneau de la porte : occupée, à faire (le ménage, et peut-être les travaux), prête, fermée (pas de lit).
// Un client arrive en taxi, prend sa clé à l'accueil, monte dormir, descend au petit-déjeuner : il veut 3 choses
// parmi les 19 possibles (même celles que l'hôtel n'a pas encore) ; il prend celles du buffet et mange à une
// table (s'il en a trouvé au moins une), puis paie à l'accueil selon le niveau de sa chambre (les niveaux des
// meubles). Il compte ce qu'il a trouvé : serviette, savon, feuille, crayon, truffe et ses trois envies, 8 en
// tout ; 0 à 3 : mécontent, la réputation baisse ; 4 à 7 : content, elle monte ; 8 : elle monte, et un pourboire.
// La réputation ouvre les étages (1 étoile : l'étage 1 ; 4 étoiles : les quatre) ; à 5 étoiles, les clients se
// succèdent plus vite.
//
// Les fournitures (meubles, linge, savon, papier, crayons, truffes, petit-déjeuner) viennent des commerces de la
// ville : la camionnette de l'hôtel les leur achète (comme l'hôpital à la pharmacie). Les voleurs, oui ;
// l'incendie, non.

const (
	Draps = HotFirst + iota
	Serviette
	hotEnd
)

func init() {
	if hotEnd != GrandFirst {
		panic("hotel.go : GrandFirst à mettre à jour (items.go)")
	}
}

// les meubles d'une chambre
const (
	HfLit = iota
	HfChevet
	HfArmoire
	HfChaise
	HfTable
	HotFurnN
)

// HotFurnItem : le meuble (du magasin de meubles) ; HotFurnLife : les clients auxquels il survit.
var (
	HotFurnItem = [HotFurnN]Item{Lit, TableChevet, Armoire, Chaise, TableManger}
	HotFurnLife = [HotFurnN]int{5, 7, 3, 20, 10}
)

// les petites attentions de la chambre (posées par le ménage), après les draps
const (
	HaServiette = iota
	HaSavon
	HaFeuille
	HaCrayon
	HaTruffe
	HotAmenN
)

// HotAmenItem : la serviette, le savon, la feuille, le crayon, la truffe.
var HotAmenItem = [HotAmenN]Item{Serviette, SavonRose, RamettePapier, CrayonPapier, Truffes}

// HotReserve : les palettes de la réserve (les meubles, les draps, les attentions), de gauche à droite.
var HotReserve = []Item{Lit, TableChevet, Armoire, Chaise, TableManger, Draps, Serviette, SavonRose, RamettePapier, CrayonPapier, Truffes}

// HotBreakfast : les 19 envies possibles du petit-déjeuner (un buffet chacune, à acheter, dans cet ordre).
var HotBreakfast = []Item{Pain, Beurre, ConfFraise, Lait, CafeMoulu, Croissant, Oeuf, Pomme, The, JusPomme, Yaourt,
	PainChoco, Banane, Fromage, Miel, JusOrange, Saucisse, ConfAbricot, PateTartiner, ConfMure}

// HotSupplier : le commerce de la ville qui vend ce produit à l'hôtel.
var HotSupplier = map[Item]string{
	Lit: "meubles", TableChevet: "meubles", Armoire: "meubles", Chaise: "meubles", TableManger: "meubles",
	Draps: "filature", Serviette: "filature", SavonRose: "parfumerie", RamettePapier: "papeterie", CrayonPapier: "papeterie",
	Truffes: "palais", ConfFraise: "palais", ConfAbricot: "palais", ConfMure: "palais", PateTartiner: "palais",
	Pain: "boulangerie", Croissant: "boulangerie", PainChoco: "boulangerie", Beurre: "cremerie", Yaourt: "cremerie",
	Fromage: "cremerie", Lait: "ferme", Oeuf: "ferme", Pomme: "ferme", Miel: "ferme", CafeMoulu: "exotique",
	The: "exotique", Banane: "exotique", JusOrange: "exotique", JusPomme: "domaine", Saucisse: "boucherie",
}

const (
	HotFloors    = 4
	HotPerFloor  = 10
	HotRooms     = HotFloors * HotPerFloor
	HotDesks     = 4    // les guichets de l'accueil
	HotWants     = 3    // les envies du petit-déjeuner
	HotSleepT    = 90.0 // la nuit d'un client (à 5 étoiles : 60 %)
	HotEatT      = 8.0
	HotDeskT     = 3.0   // la clé, ou le paiement, au guichet
	HotWaitMax   = 120.0 // sans personne au guichet, le client s'en va, fâché
	HotSupplyT   = 4.0   // la camionnette : un de chaque produit qui manque, toutes les 4 s
	HotMountT    = 5.0   // monter un meuble
	HotPlaceT    = 2.0   // poser un objet (le ménage)
	HotLiftT     = 1.2   // l'ascenseur
	HotWalk      = 320.0 // vitesse des employés (l'hôtel est grand)
	HotStockBase = 10    // par palette (et par buffet), +5 par niveau d'entrepôt
	HotSeats     = 24    // les places du restaurant (12 tables de 2)
	HotTip       = 0.2   // le pourboire (8 sur 8)
	HotCliWalk   = 260.0
)

// ---------------------------------------------------------------- géométrie

const (
	HotX0      = 200.0  // le mur gauche du rez-de-chaussée
	HotLobbyW  = 2200.0 // sa largeur
	HotY0      = -1300.0
	HotY1      = 1500.0 // le mur du bas (la porte)
	HotTop     = -1860.0
	HotAisleX  = 1350.0 // l'allée du rez-de-chaussée (du hall au restaurant)
	HotDoorX   = 700.0
	HotRestY1  = -100.0 // le bas du restaurant
	HotResY0   = 40.0   // la réserve et la salle de pause
	HotResY1   = 660.0
	HotDeskY   = 900.0  // le comptoir de l'accueil
	HotFloorX0 = 2600.0 // le premier étage
	HotFloorW  = 2280.0
	HotFloorDX = 2430.0
	HotRoomW   = 920.0 // la chambre (620) et sa salle de bain (300)
	HotBathW   = 300.0
	HotRoomH   = 500.0
	HotRoomGap = 20.0
	HotCorW    = 400.0 // le couloir d'un étage (deux voies : on s'y croise)
	HotLane    = 80.0  // l'écart d'une voie au milieu du couloir (ou de l'allée)
)

// HotW : la largeur de l'hôtel.
var HotW = HotFloorX0 + HotFloors*HotFloorDX + 200

// HotFloorX : le bord gauche de l'étage f (0 : l'étage 1).
func HotFloorX(f int) float64 { return HotFloorX0 + float64(f)*HotFloorDX }

// HotCorX : le milieu du couloir de l'étage f.
func HotCorX(f int) float64 { return HotFloorX(f) + HotFloorW/2 }

// HotRoom : la chambre n (0 à 39) ; colonne 0 à gauche du couloir (porte à droite), 1 à droite (porte à gauche).
func HotRoom(n int) Rect {
	f, k := n/HotPerFloor, n%HotPerFloor
	col, row := k/5, k%5
	x := HotFloorX(f) + 20
	if col == 1 {
		x = HotCorX(f) + HotCorW/2
	}
	return Rect{x, HotY0 + 30 + float64(row)*(HotRoomH+HotRoomGap), HotRoomW, HotRoomH}
}

// HotRoomCol : 0 (porte à droite) ou 1 (porte à gauche).
func HotRoomCol(n int) int { return (n % HotPerFloor) / 5 }

// HotBath : la salle de bain de la chambre n (contre le mur du fond, loin du couloir).
func HotBath(n int) Rect {
	r := HotRoom(n)
	if HotRoomCol(n) == 0 {
		return Rect{r.X, r.Y, HotBathW, r.H}
	}
	return Rect{r.X + r.W - HotBathW, r.Y, HotBathW, r.H}
}

// HotBedroom : la chambre sans sa salle de bain.
func HotBedroom(n int) Rect {
	r := HotRoom(n)
	if HotRoomCol(n) == 0 {
		return Rect{r.X + HotBathW, r.Y, r.W - HotBathW, r.H}
	}
	return Rect{r.X, r.Y, r.W - HotBathW, r.H}
}

// HotDoor : la porte de la chambre (dans le couloir).
func HotDoor(n int) V {
	r := HotRoom(n)
	if HotRoomCol(n) == 0 {
		return V{r.X + r.W + 30, r.Y + r.H/2}
	}
	return V{r.X - 30, r.Y + r.H/2}
}

// HotBedSpot : là où dort le client ; HotWorkSpot : là où l'on travaille dans la chambre.
func HotBedSpot(n int) V {
	r := HotBedroom(n)
	if HotRoomCol(n) == 0 {
		return V{r.X + 120, r.Y + 250}
	}
	return V{r.X + r.W - 120, r.Y + 250}
}
func HotWorkSpot(n int) V {
	r := HotBedroom(n)
	if HotRoomCol(n) == 0 {
		return V{r.X + r.W - 150, r.Y + 250}
	}
	return V{r.X + 150, r.Y + 250}
}

// HotLiftLobby : la porte de l'ascenseur au rez-de-chaussée ; HotLift(f) : à l'étage f.
var HotLiftLobby = V{1850, 1240}

func HotLift(f int) V { return V{HotCorX(f), HotY1 - 110} }

// HotLiftBody : la cabine (dessin) au rez-de-chaussée.
func HotLiftBody() Rect { return Rect{1650, 1000, 400, 180} }

// HotOffice : le chariot de ménage de l'étage f, au milieu du couloir, rangé contre le mur (l'homme ou la femme à
// tout faire de l'étage le remplit à la réserve) : là où le personnel de ménage se sert, et attend.
func HotOffice(f int) V { return V{HotCorX(f) + HotLane + 20, HotY0 + 30 + 2.5*(HotRoomH+HotRoomGap)} }

// HotOfficeBody : le chariot (dessin), le long du mur.
func HotOfficeBody(f int) Rect { o := HotOffice(f); return Rect{o.X + 40, o.Y - 90, 70, 150} }

// HotCartMax : le chariot garde 6 de chaque (draps, serviettes, savons, feuilles, crayons, truffes).
const HotCartMax = 6

// HotCartItems : ce que porte le chariot.
var HotCartItems = []Item{Draps, Serviette, SavonRose, RamettePapier, CrayonPapier, Truffes}

// HotCart : ce qu'il reste de ce produit dans le chariot de l'étage f.
func (p *Place) HotCart(f int, it Item) int {
	return p.g.Levels[p.key("c"+itoa(f)+"_"+itoa(int(it)))]
}
func (p *Place) addCart(f int, it Item, d int) {
	k := p.key("c" + itoa(f) + "_" + itoa(int(it)))
	p.g.Levels[k] = max(0, p.g.Levels[k]+d)
}

// HotResPal : la palette n° k de la réserve ; HotResAt : là où l'on se sert.
func HotResPal(k int) Rect {
	row, c := k/6, k%6
	return Rect{HotX0 + 40 + float64(c)*165, HotResY0 + 70 + float64(row)*270, 140, 100}
}
func HotResAt(k int) V { r := HotResPal(k); return V{r.X + r.W/2, r.Y + r.H + 50} }

// HotBuffet : le buffet n° k (le long du mur du haut du restaurant) ; HotBuffetAt : là où l'on se sert.
func HotBuffet(k int) Rect { return Rect{HotX0 + 50 + float64(k)*107, HotY0 + 40, 96, 90} }
func HotBuffetAt(k int) V  { r := HotBuffet(k); return V{r.X + r.W/2, r.Y + r.H + 60} }

// HotTable : la table n° k du restaurant (deux places, à gauche et à droite) ; HotSeat : la place n° s.
func HotTable(k int) Rect {
	row, c := k/4, k%4
	xs := []float64{470, 900, 1800, 2230}
	return Rect{xs[c] - 70, -880 + float64(row)*260, 140, 100}
}
func HotSeat(s int) V {
	t := HotTable(s / 2)
	if s%2 == 0 {
		return V{t.X - 45, t.Y + t.H/2}
	}
	return V{t.X + t.W + 45, t.Y + t.H/2}
}

// HotDeskBody : le guichet n° k ; HotDeskFront : là où se tient le client ; HotDeskBack : l'agent.
func HotDeskBody(k int) Rect { return Rect{HotX0 + 70 + float64(k)*250, HotDeskY, 190, 70} }
func HotDeskFront(k int) V   { r := HotDeskBody(k); return V{r.X + r.W/2, r.Y + r.H + 55} }
func HotDeskBack(k int) V    { r := HotDeskBody(k); return V{r.X + r.W/2, r.Y - 50} }
func HotQueueAt(k, i int) V  { f := HotDeskFront(k); return V{f.X, f.Y + 70 + float64(i)*60} }

// HotPauseSeat : la place du n-ième employé dans la salle de pause.
func HotPauseSeat(i int) V {
	return V{1560 + float64(i%4)*200, HotResY0 + 130 + float64(i/4)*150}
}

// HotFormZone : la case de formation de l'homme ou la femme à tout faire de l'étage f.
func HotFormZone(f int) Rect { return Rect{1500 + float64(f)*215, HotResY1 - 230, 200, 120} }

// HotCurb : le trottoir devant l'hôtel (le client attend son taxi).
var HotCurb = V{HotDoorX + 140, roadY - 60}

// ---------------------------------------------------------------- l'état

// Hotel : l'état propre à l'hôtel (le reste est dans g.Levels : les meubles, le ménage, les stocks).
type Hotel struct {
	Clients  []*HotClient
	Handy    [HotFloors]*HotStaff
	Clean    [HotFloors]*HotStaff
	Desk     [HotDesks]*Agent
	Taxis    []*HotTaxi
	Occ      [HotRooms]*HotClient // le client de chaque chambre (réservée ou occupée)
	Work     [HotRooms]bool       // un homme ou une femme à tout faire y travaille
	Seat     [HotSeats]*HotClient
	VanT     float64 // la camionnette : avant le prochain passage
	Van      float64 // (dessin) la camionnette est là (secondes restantes)
	spawnT   float64
	queue    [HotDesks][]*HotClient
	lastRoom int
	tourT    float64
	Tourists int // (30/12) les touristes arrivés à l'aéroport qui viennent à l'hôtel (des taxis en plus)
}

// HotStaff : un homme ou une femme à tout faire, ou de ménage.
type HotStaff struct {
	A       *Agent
	Woman   bool
	Floor   int
	Clean   bool // le ménage
	State   int  // 0 au repos, 1 va à la réserve, 2 monte à la chambre, 3 travaille, 4 redescend
	T       float64
	Room    int
	Furn    []int // les meubles qu'il monte
	Load    []int // (le chariot de ménage) ce qu'il y monte, dans l'ordre de HotCartItems
	path    []hstep
	liftT   float64
	Working bool // (dessin) il monte un meuble, ou pose un objet
}

// hstep : un pas du chemin (Jump : l'ascenseur, on réapparaît là).
type hstep struct {
	P    V
	Jump bool
}

// états d'un client
const (
	hcTaxi  = iota // dans le taxi
	hcIn           // vers le guichet
	hcKey          // au guichet (sa clé)
	hcUp           // vers sa chambre
	hcSleep        // il dort
	hcDown         // vers le buffet
	hcEat          // vers sa table, puis il mange
	hcPay          // vers le guichet, puis il paie
	hcOut          // vers le trottoir
	hcCab          // il attend son taxi
	hcGone
)

// HotClient : un client.
type HotClient struct {
	A      *Agent
	Woman  bool
	State  int
	Room   int
	T      float64
	Wants  []Item
	Found  int     // ce qu'il a trouvé (sur 8)
	Level  float64 // le niveau de sa chambre (ce qu'il paiera)
	Ate    []Item
	Desk   int
	Seat   int
	Angry  bool
	Happy  int // (dessin) 0 rien, 1 content, 2 mécontent, 3 pourboire
	wait   float64
	path   []hstep
	liftT  float64
	stops  []int // les buffets où il se sert
	taxi   *HotTaxi
	paying bool
}

// Visible : hors du taxi.
func (c *HotClient) Visible() bool { return c.State != hcTaxi && c.State != hcGone && c.liftT <= 0 }

// Sleeping : il dort (dessin).
func (c *HotClient) Sleeping() bool { return c.State == hcSleep }

// Eating : il mange, assis (dessin) ; Breakfast : il est au petit-déjeuner (ses envies, au-dessus de lui).
func (c *HotClient) Eating() bool    { return c.State == hcEat && c.T > 0 && c.Seat >= 0 }
func (c *HotClient) Breakfast() bool { return c.State == hcDown || c.State == hcEat }

// Leaving : il s'en va (son visage : content, mécontent, ravi).
func (c *HotClient) Leaving() bool { return c.State == hcOut || c.State == hcCab }

// Got : il a trouvé ce produit au buffet.
func (c *HotClient) Got(it Item) bool {
	for _, a := range c.Ate {
		if a == it {
			return true
		}
	}
	return false
}

// Waiting : il attend au guichet (sa patience, 1 → 0).
func (c *HotClient) Waiting() (bool, float64) {
	if c.Desk < 0 || (c.State != hcIn && c.State != hcPay) {
		return false, 0
	}
	return true, max(0, 1-c.wait/HotWaitMax)
}

// HotTaxi : un taxi (il dépose ou emmène un client).
type HotTaxi struct {
	Pos    V
	Dir    float64 // -1 vers la gauche
	State  int     // 0 arrive, 1 arrêté, 2 repart
	T      float64
	Rider  bool
	Moving bool
	pick   *HotClient // il vient chercher ce client
}

// ---------------------------------------------------------------- les chambres (g.Levels)

func (p *Place) hk(s string, n int) string { return p.key(s + itoa(n)) }

// HotFurn : le niveau (0 : pas de meuble) et la vie qui reste au meuble f de la chambre n.
func (p *Place) HotFurn(n, f int) (lvl, life int) {
	v := p.g.Levels[p.key("m"+itoa(n)+"_"+itoa(f))]
	return v / 100, v % 100
}

func (p *Place) setFurn(n, f, lvl, life int) {
	p.g.Levels[p.key("m"+itoa(n)+"_"+itoa(f))] = lvl*100 + life
}

// le ménage de la chambre : bit 0 les draps, bits 1 à 5 les attentions, bit 6 fini, bit 7 amélioré
const (
	hrDrap  = 1
	hrAmen0 = 2
	hrDone  = 64
	hrUpg   = 128 // un meuble déjà amélioré depuis le départ du dernier client
)

func (p *Place) hotBits(n int) int        { return p.g.Levels[p.hk("r", n)] }
func (p *Place) setBits(n, b int)         { p.g.Levels[p.hk("r", n)] = b }
func (p *Place) HotHasAmen(n, a int) bool { return p.hotBits(n)&(hrAmen0<<a) != 0 }
func (p *Place) HotHasDrap(n int) bool    { return p.hotBits(n)&hrDrap != 0 }

// HotOwned : la chambre n est-elle achetée ?
func (p *Place) HotOwned(n int) bool { return p.unlockDone(HotRoomID(n)) }

// HotRoomID : le déblocage de la chambre n.
func HotRoomID(n int) string { return "chambre_" + itoa(n+1) }

// HotBuffetID : le déblocage du buffet n° k.
func HotBuffetID(k int) string { return "buffet_" + itoa(k+1) }

// HotHasBuffet : le buffet n° k est-il acheté ?
func (p *Place) HotHasBuffet(k int) bool { return p.unlockDone(HotBuffetID(k)) }

// états d'une chambre (le panneau de la porte)
const (
	HrNone   = iota // pas achetée
	HrClosed        // fermée : pas de lit
	HrToDo          // à faire : le ménage, des travaux
	HrReady         // prête
	HrBusy          // occupée (ou réservée)
)

// HotState : le panneau de la porte de la chambre n.
func (p *Place) HotState(n int) int {
	if !p.HotOwned(n) {
		return HrNone
	}
	if p.Hot.Occ[n] != nil {
		return HrBusy
	}
	if l, _ := p.HotFurn(n, HfLit); l == 0 {
		return HrClosed
	}
	if p.hotBits(n)&hrDone == 0 || p.Hot.Work[n] {
		return HrToDo
	}
	return HrReady
}

// HotRoomLevel : le niveau de la chambre (la moyenne des niveaux de ses meubles, 0 à 5).
func (p *Place) HotRoomLevel(n int) float64 {
	s := 0
	for f := 0; f < HotFurnN; f++ {
		l, _ := p.HotFurn(n, f)
		s += l
	}
	return float64(s) / HotFurnN
}

// HotPrice : ce que paie un client pour une nuit dans la chambre n (avant les gains).
func (p *Place) HotPrice(n int) float64 { return niceRound(HotBase * p.HotRoomLevel(n)) }

// HotBase : une nuit dans une chambre aux meubles de niveau 1 (un lieu après le magasin de meubles).
const HotBase = 5.5e11

// HotStars : les étoiles (1 à 5).
func (p *Place) HotStars() int { return max(1, min(5, int(math.Floor(p.Rep+1e-9)))) }

// HotFloorsOpen : les étages qui reçoivent des clients (un par étoile, quatre au plus).
func (p *Place) HotFloorsOpen() int { return min(HotFloors, p.HotStars()) }

// HotStock : ce qu'il reste de ce produit (réserve ou buffet) ; HotStockMax : la place.
func (p *Place) HotStock(it Item) int { return p.g.Levels[p.key("s_"+itoa(int(it)))] }
func (p *Place) addStock(it Item, d int) {
	p.g.Levels[p.key("s_"+itoa(int(it)))] = max(0, p.HotStock(it)+d)
}
func (p *Place) HotStockMax() int { return HotStockBase + 5*p.g.Levels[p.key("entrepot")] }

// HotHandyLevel : le niveau de l'homme ou la femme à tout faire de l'étage f (0 : pas embauché).
func (p *Place) HotHandyLevel(f int) int {
	if p.g.Levels[p.key("bricoleurs")] <= f {
		return 0
	}
	l := 1
	for k := 2; k <= 5; k++ {
		if p.g.Levels[p.key(hotFormKey(f, k))] > 0 {
			l = k
		}
	}
	return l
}

// hotFormKey : la formation de l'étage f au niveau l (2 à 5).
func hotFormKey(f, l int) string { return "form_" + itoa(f+1) + "_" + itoa(l) }

// HotFormCost : la formation au niveau l (2 à 5) : 10 puis 20 points du collège, 10 puis 20 points du lycée.
func HotFormCost(l int) (string, float64) {
	switch l {
	case 2:
		return "marketing", 10
	case 3:
		return "marketing", 20
	case 4:
		return "comptable", 10
	}
	return "comptable", 20
}

// HotCleanCap : les objets que porte le personnel de ménage (1, +1 tous les 5 points du primaire ; 6 au plus :
// toute une chambre).
func (p *Place) HotCleanCap() int { return min(1+HotAmenN, 1+p.g.Levels[p.key("pts_menage_cap")]/5) }

func (p *Place) hotHandyWalk() float64 { return HotWalk * (1 + p.ptsF("pts_marche")) }
func (p *Place) hotCleanWalk() float64 { return HotWalk * (1 + p.ptsF("pts_menage_vit")) }
func (p *Place) HotMountT() float64    { return HotMountT / (1 + 3*p.ptsF("pts_montage")) }
func (p *Place) hotPlaceT() float64    { return HotPlaceT / (1 + 3*p.ptsF("pts_menage_vit")) }
func (p *Place) hotDeskT() float64     { return HotDeskT / (1 + 2*p.ptsF("pts_caisse")) }

// HotSleep : la nuit d'un client (plus courte à 5 étoiles).
func (p *Place) HotSleep() float64 {
	if p.HotStars() >= 5 {
		return HotSleepT * 0.6
	}
	return HotSleepT
}

// hotSpawnEvery : un taxi toutes les … secondes (plus souvent à 5 étoiles).
func (p *Place) hotSpawnEvery() float64 {
	if p.HotStars() >= 5 {
		return 3
	}
	return 6
}

// ---------------------------------------------------------------- construction

func newHotel(g *Game) *Place {
	W := HotW
	p := &Place{ID: "hotel", Name: "L'hôtel", W: W, H: ParkH, Top: HotTop, g: g, rng: rand.New(rand.NewSource(653)),
		Rep: 1, SellMult: 1}
	h := &Hotel{lastRoom: -1}
	p.Hot = h
	p.Gate = V{HotDoorX, roadY + 40}
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Inside = V{HotDoorX, HotY1 - 100}
	p.RestSpot = V{HotDoorX, HotY1 - 100}
	off := Rect{-1000, -1000, 0, 0}
	// les déblocages : les chambres, et les buffets du petit-déjeuner (chacun après le précédent)
	k := p.key
	prevRoom := func(n int) func() bool {
		if n == 0 {
			return nil
		}
		return func() bool { return p.unlockDone(HotRoomID(n - 1)) }
	}
	for n := 0; n < HotRooms; n++ {
		r := HotRoom(n)
		c := r.C()
		p.Unlocks = append(p.Unlocks, &Unlock{ID: HotRoomID(n), Name: tr.F("Chambre {n}", "n", itoa(n+1)), Cost: niceRound(8000 * math.Pow(1.13, float64(n))),
			Zone: Rect{c.X - 90, c.Y - 65, 180, 130}, Requires: prevRoom(n),
			Hint: "Une chambre vide : un homme ou une femme à tout faire y monte les meubles (le lit d'abord), puis le ménage y met les draps."})
	}
	for i, it := range HotBreakfast {
		i := i
		b := HotBuffet(i)
		u := &Unlock{ID: HotBuffetID(i), Name: tr.F("Buffet : {p}", "p", Items[it].Name), Cost: niceRound(15000 * math.Pow(1.2, float64(i))),
			Zone: Rect{b.X - 40, b.Y + b.H + 10, 176, 120},
			Hint: tr.F("La camionnette de l'hôtel l'achète à {lieu}.", "lieu", placeName(HotSupplier[it]))}
		if i > 0 {
			u.Requires = func() bool { return p.unlockDone(HotBuffetID(i - 1)) }
		}
		p.Unlocks = append(p.Unlocks, u)
	}
	// la caisse (pour la sauvegarde des gains) et les guichets (décor : HotDeskBody)
	reg := &Station{ID: "caisse", Name: "Accueil", Kind: Register, Built: true, Body: HotDeskBody(0), Zone: off}
	reg.Spot = HotDeskBack(0)
	p.Stations = append(p.Stations, reg)
	// les améliorations
	p.ups = []*Upgrade{
		{Key: k("accueil"), Name: "Agent d'accueil", Max: HotDesks, Costs: []float64{3000, 30000, 150000, 600000},
			Desc: func(l int) string { return "Un guichet de plus : il donne leur clé aux clients, puis les fait payer." }},
		{Key: k("bricoleurs"), Name: "Homme ou femme à tout faire", Max: HotFloors, Costs: []float64{5000, 60000, 300000, 1.2e6},
			Desc: func(l int) string {
				return tr.F("Pour l'étage {n} : il monte les meubles livrés et, une fois formé, les améliore.", "n", itoa(l+1))
			}},
		{Key: k("menage"), Name: "Personnel de ménage", Max: HotFloors, Costs: []float64{4000, 50000, 250000, 1e6},
			Desc: func(l int) string {
				return tr.F("Pour l'étage {n} : il change les draps, la serviette, le savon et pose les attentions.", "n", itoa(l+1))
			}},
		{Key: k("entrepot"), Name: "Réserve plus grande", Max: 8, Base: 20000, Mult: 1.7, Desc: func(l int) string {
			return tr.F("Chaque palette de la réserve, chaque buffet garde {n} produits.", "n", itoa(HotStockBase+5*l))
		}},
	}
	for f := 0; f < HotFloors; f++ {
		for l := 2; l <= 5; l++ {
			pt, c := HotFormCost(l)
			f, l := f, l
			p.ups = append(p.ups, &Upgrade{Key: k(hotFormKey(f, l)), Name: tr.F("Formation : niveau {n}", "n", itoa(l)), Max: 1,
				Costs: []float64{c}, Pts: pt, Desc: func(int) string {
					return tr.F("L'homme ou la femme à tout faire de l'étage {e} passe au niveau {n} : il améliore les meubles jusqu'au niveau {n}.", "e", itoa(f+1), "n", itoa(l))
				}})
			p.Spots = append(p.Spots, &Spot{ID: hotFormKey(f, l), Label: tr.F("Formation étage {n}", "n", itoa(f+1)), Zone: HotFormZone(f),
				Done: func(int) string { return tr.F("Étage {e} : niveau {n} !", "e", itoa(f+1), "n", itoa(l)) }})
		}
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "accueil", Label: "Agent d'accueil", Zone: Rect{HotX0 + 1060, HotDeskY - 20, 150, 130}, Done: func(l int) string { return "Agent d'accueil embauché !" }},
		&Spot{ID: "bricoleurs", Label: "À tout faire", Zone: Rect{1500, HotResY0 + 40, 200, 120}, Done: func(l int) string {
			return tr.F("Étage {n} : homme ou femme à tout faire embauché !", "n", itoa(l))
		}},
		&Spot{ID: "menage", Label: "Ménage", Zone: Rect{1720, HotResY0 + 40, 200, 120}, Done: func(l int) string {
			return tr.F("Étage {n} : personnel de ménage embauché !", "n", itoa(l))
		}},
		&Spot{ID: "entrepot", Label: "Réserve +", Zone: Rect{HotX0 + 1040, HotResY0 + 380, 160, 120}, Done: func(l int) string {
			return tr.F("Réserve agrandie : {n} par palette !", "n", itoa(HotStockBase+5*l))
		}})
	// le personnel
	for f := 0; f < HotFloors; f++ {
		h.Handy[f] = &HotStaff{Floor: f, A: &Agent{Kind: WorkerAgent, Pos: HotPauseSeat(f), Face: V{0, 1}, Look: 41000 + f*37}, Woman: f%2 == 1}
		h.Clean[f] = &HotStaff{Floor: f, Clean: true, A: &Agent{Kind: WorkerAgent, Pos: HotOffice(f), Face: V{0, 1}, Look: 42000 + f*53}, Woman: f%2 == 0}
	}
	for d := 0; d < HotDesks; d++ {
		h.Desk[d] = &Agent{Kind: WorkerAgent, Pos: HotDeskBack(d), Face: V{0, 1}, Look: 43000 + d*29}
	}
	p.setupYardH(HotX0+650, HotTop+100) // (au-dessus du rez-de-chaussée)
	return p
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepHotel(dt float64, active bool) {
	h := p.Hot
	stop := p.robbed()
	if !stop {
		p.hotSupply(dt)
		for f := 0; f < HotFloors; f++ {
			if p.HotHandyLevel(f) > 0 {
				p.hotHandyStep(h.Handy[f], dt)
			}
			if p.g.Levels[p.key("menage")] > f {
				p.hotCleanStep(h.Clean[f], dt)
			}
		}
		h.spawnT -= dt
		if h.spawnT <= 0 {
			h.spawnT = p.hotSpawnEvery() * (0.7 + 0.6*p.rand())
			p.hotSpawn()
		}
		h.Tourists = min(h.Tourists, 40)
		if h.Tourists > 0 { // (les touristes de l'aéroport : un taxi de plus toutes les 2 s, s'il y a une chambre prête)
			h.tourT -= dt
			if h.tourT <= 0 {
				h.tourT = 2
				if p.hotSpawn() {
					h.Tourists--
					p.g.Levels["aeroport.touristes"]++
				}
			}
		}
	}
	for _, c := range h.Clients {
		p.hotClientStep(c, dt, stop)
	}
	alive := h.Clients[:0]
	for _, c := range h.Clients {
		if c.State != hcGone {
			alive = append(alive, c)
		}
	}
	h.Clients = alive
	p.hotTaxis(dt)
	if h.Van > 0 {
		h.Van -= dt
	}
	if active && p.g.Player != nil {
		p.interact(p.g.Player, dt)
	}
}

// hotSupply : la camionnette achète aux commerces de la ville ce qui manque (un de chaque, toutes les 4 s).
func (p *Place) hotSupply(dt float64) {
	h := p.Hot
	h.VanT -= dt
	if h.VanT > 0 {
		return
	}
	h.VanT = HotSupplyT
	need := append([]Item{}, HotReserve...)
	for i, it := range HotBreakfast {
		if p.HotHasBuffet(i) {
			need = append(need, it)
		}
	}
	got := false
	for _, it := range need {
		if p.HotStock(it) >= p.HotStockMax() {
			continue
		}
		if p.hotBuy(it) {
			p.addStock(it, 1)
			got = true
		}
	}
	if got {
		h.Van = 2.5
	}
}

// hotBuy : prend un produit à son commerce (une vitrine, une réserve, la sortie d'une machine) ; le commerce
// est payé.
func (p *Place) hotBuy(it Item) bool {
	q := p.g.Place(HotSupplier[it])
	if q == nil || !q.Owned || q.robbed() {
		return false
	}
	for pass := 0; pass < 2; pass++ {
		for _, s := range q.Stations {
			if !s.Built || s.Item != it {
				continue
			}
			ok := false
			switch {
			case pass == 0 && (s.Kind == Shelf || s.Kind == Store) && s.Stock > 0:
				s.Stock--
				ok = true
			case pass == 1 && (s.Kind == Pallet || s.Kind == Machine) && s.Pile > 0:
				s.Pile--
				ok = true
			}
			if ok {
				p.g.earn(Items[it].Price*p.g.priceMult(q)*q.SellMult, s.Body.C(), q.ID)
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------- les chemins

// hotLoc : un endroit de l'hôtel (étage -1 : le rez-de-chaussée).
type hotLoc struct {
	F int
	P V
}

// hotRoute : de a à b, par l'allée du rez-de-chaussée, les couloirs et l'ascenseur.
func hotRoute(a, b hotLoc) []hstep {
	var out []hstep
	walk := func(q V) { out = append(out, hstep{P: q}) }
	// (dans l'allée et les couloirs, on tient sa droite : ceux qui montent à gauche du milieu, ceux qui descendent à
	// droite ; on se croise sans se marcher dessus)
	lane := func(cx, y0, y1 float64) float64 {
		if y1 < y0 {
			return cx - HotLane
		}
		return cx + HotLane
	}
	seg := func(cx, y0, y1 float64) {
		x := lane(cx, y0, y1)
		walk(V{x, y0})
		walk(V{x, y1})
	}
	if a.F == b.F {
		cx := HotAisleX
		if a.F >= 0 {
			cx = HotCorX(a.F)
		}
		seg(cx, a.P.Y, b.P.Y)
		walk(b.P)
		return out
	}
	// vers l'ascenseur de son étage
	if a.F < 0 {
		seg(HotAisleX, a.P.Y, HotLiftLobby.Y)
		walk(HotLiftLobby)
	} else {
		seg(HotCorX(a.F), a.P.Y, HotLift(a.F).Y)
		walk(HotLift(a.F))
	}
	// l'ascenseur
	if b.F < 0 {
		out = append(out, hstep{P: HotLiftLobby, Jump: true})
		seg(HotAisleX, HotLiftLobby.Y, b.P.Y)
	} else {
		out = append(out, hstep{P: HotLift(b.F), Jump: true})
		seg(HotCorX(b.F), HotLift(b.F).Y, b.P.Y)
	}
	walk(b.P)
	return out
}

// hotWalk : avance sur le chemin (vrai : arrivé) ; liftT : le temps dans l'ascenseur.
func hotWalk(a *Agent, path *[]hstep, liftT *float64, v, dt float64) bool {
	a.Moving = false
	if *liftT > 0 {
		*liftT -= dt
		return false
	}
	for len(*path) > 0 {
		st := (*path)[0]
		if st.Jump {
			a.Pos = st.P
			*path = (*path)[1:]
			*liftT = HotLiftT
			return false
		}
		d := st.P.Sub(a.Pos)
		if d.Len() < 2 {
			a.Pos = st.P
			*path = (*path)[1:]
			continue
		}
		step := v * dt
		if step >= d.Len() {
			a.Pos = st.P
			*path = (*path)[1:]
		} else {
			a.Pos = a.Pos.Add(d.Norm().Mul(step))
		}
		a.Face = d.Norm()
		a.Moving = true
		a.WalkT += dt
		return false
	}
	return true
}

// hotFloorOf : l'étage d'un point (-1 : le rez-de-chaussée).
func hotFloorOf(q V) int {
	if q.X < HotFloorX0-50 {
		return -1
	}
	return min(HotFloors-1, max(0, int((q.X-HotFloorX0+75)/HotFloorDX)))
}

func (s *HotStaff) go2(to hotLoc) {
	s.path = hotRoute(hotLoc{hotFloorOf(s.A.Pos), s.A.Pos}, to)
}

// ---------------------------------------------------------------- les hommes et femmes à tout faire

// hotHandyNeed : ce qu'il y a à monter dans la chambre n pour un employé de ce niveau (et qu'il y a à la
// réserve) : tous les meubles qui manquent (le lit d'abord) ; et, une fois par départ de client, un meuble de
// plus pour monter d'un niveau le meuble le plus bas (sous le niveau de l'employé).
func (p *Place) hotHandyNeed(n, lvl int) []int {
	var out []int
	up, ul := -1, 99
	stock := map[Item]int{}
	for f := 0; f < HotFurnN; f++ {
		it := HotFurnItem[f]
		l, _ := p.HotFurn(n, f)
		if p.HotStock(it)-stock[it] <= 0 {
			continue
		}
		if l == 0 {
			out = append(out, f)
			stock[it]++
		} else if l < lvl && l < ul {
			up, ul = f, l
		}
	}
	if up >= 0 && p.hotBits(n)&hrUpg == 0 {
		out = append(out, up)
	}
	return out
}

func (p *Place) hotHandyStep(s *HotStaff, dt float64) {
	h := p.Hot
	s.Working = false
	switch s.State {
	case 0: // au repos : une chambre libre de son étage où il y a à faire ? (d'abord les meubles qui manquent)
		if s.liftT > 0 { // (dans l'ascenseur)
			hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt)
			return
		}
		lvl := p.HotHandyLevel(s.Floor)
		if p.hotCartLow(s.Floor, true) { // (plus de draps dans le chariot : aucune chambre ne rouvre, c'est urgent)
			s.State = 5
			s.go2(hotLoc{-1, HotResAt(hotResK(Draps))})
			return
		}
		for pass := 0; pass < 2; pass++ {
			for k := 0; k < HotPerFloor; k++ {
				n := s.Floor*HotPerFloor + k
				st := p.HotState(n)
				if st != HrClosed && st != HrToDo {
					continue // (jamais dans une chambre prête ou occupée)
				}
				need := p.hotHandyNeed(n, lvl)
				if len(need) == 0 {
					continue
				}
				if l, _ := p.HotFurn(n, need[0]); pass == 0 && l > 0 {
					continue
				}
				h.Work[n] = true
				s.Room, s.Furn, s.State = n, need, 1
				s.go2(hotLoc{-1, HotResAt(hotResK(HotFurnItem[need[0]]))})
				return
			}
		}
		if p.hotCartLow(s.Floor, false) { // (pas de meuble à monter : il remplit le chariot de ménage)
			s.State = 5
			s.go2(hotLoc{-1, HotResAt(hotResK(Draps))})
			return
		}
		if len(s.path) == 0 && s.A.Pos.Dist(HotPauseSeat(s.Floor)) > 5 {
			s.go2(hotLoc{-1, HotPauseSeat(s.Floor)})
		}
		hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt)
	case 5: // à la réserve : le linge, le savon, le papier, les crayons, les truffes pour le chariot de son étage
		if !hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt) {
			return
		}
		s.Load = make([]int, len(HotCartItems))
		s.A.Carry = nil
		got := 0
		for i, it := range HotCartItems {
			n := min(HotCartMax-p.HotCart(s.Floor, it), p.HotStock(it))
			if n > 0 {
				p.addStock(it, -n)
				s.Load[i] = n
				got += n
				s.A.Carry = append(s.A.Carry, it)
			}
		}
		if got == 0 {
			s.State = 0
			return
		}
		s.State = 6
		s.go2(hotLoc{s.Floor, HotOffice(s.Floor)})
	case 6:
		if hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt) {
			s.State, s.T = 7, 0
		}
	case 7: // il range tout dans le chariot
		s.Working = true
		s.T += dt
		if s.T < HotPlaceT {
			return
		}
		for i, it := range HotCartItems {
			p.addCart(s.Floor, it, s.Load[i])
		}
		s.Load, s.A.Carry = nil, nil
		s.State = 0
	case 1: // à la réserve : il charge les meubles sur son chariot
		if !hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt) {
			return
		}
		var got []int
		s.A.Carry = nil
		for _, f := range s.Furn {
			if it := HotFurnItem[f]; p.HotStock(it) > 0 {
				p.addStock(it, -1)
				got = append(got, f)
				s.A.Carry = append(s.A.Carry, it)
			}
		}
		s.Furn = got
		if len(got) == 0 {
			h.Work[s.Room] = false
			s.State = 0
			return
		}
		s.State = 2
		s.go2(hotLoc{s.Floor, HotWorkSpot(s.Room)})
	case 2:
		if hotWalk(s.A, &s.path, &s.liftT, p.hotHandyWalk(), dt) {
			s.State, s.T = 3, 0
		}
	case 3: // il monte les meubles, l'un après l'autre
		s.Working = true
		s.T += dt
		if s.T < p.HotMountT() {
			return
		}
		s.T = 0
		f := s.Furn[0]
		s.Furn = s.Furn[1:]
		s.A.Carry = s.A.Carry[1:]
		l, _ := p.HotFurn(s.Room, f)
		if l > 0 {
			p.setBits(s.Room, p.hotBits(s.Room)|hrUpg) // (une amélioration par départ)
		}
		p.setFurn(s.Room, f, min(5, l+1), HotFurnLife[f])
		p.g.Levels[p.key("meubles_montes")]++
		if len(s.Furn) > 0 {
			return
		}
		h.Work[s.Room] = false
		s.A.Carry = nil
		s.State = 0
		s.go2(hotLoc{-1, HotPauseSeat(s.Floor)})
	}
}

// hotCartLow : le chariot de ménage de l'étage f a besoin d'être rempli (urgent : plus de draps), et la réserve en a.
func (p *Place) hotCartLow(f int, urgent bool) bool {
	for _, it := range HotCartItems {
		c := p.HotCart(f, it)
		if p.HotStock(it) <= 0 {
			continue
		}
		if urgent && it == Draps && c == 0 {
			return true
		}
		if !urgent && c <= HotCartMax/2 {
			return true
		}
	}
	return false
}

// hotResK : la palette de ce produit dans la réserve.
func hotResK(it Item) int {
	for k, r := range HotReserve {
		if r == it {
			return k
		}
	}
	return 0
}

// ---------------------------------------------------------------- le ménage

// hotCleanNeeds : ce qui manque dans la chambre n et qu'il y a dans le chariot de l'étage (les draps d'abord ; -1 : les
// draps, 0 à 4 : les attentions) ; drapsOK : les draps sont posés, ou il y en a à la réserve.
func (p *Place) hotCleanNeeds(n int) (needs []int, drapsOK bool) {
	b := p.hotBits(n)
	f := n / HotPerFloor
	drapsOK = b&hrDrap != 0
	if b&hrDrap == 0 && p.HotCart(f, Draps) > 0 {
		needs = append(needs, -1)
		drapsOK = true
	}
	for a := 0; a < HotAmenN; a++ {
		if b&(hrAmen0<<a) == 0 && p.HotCart(f, HotAmenItem[a]) > 0 {
			needs = append(needs, a)
		}
	}
	return
}

func hotNeedItem(a int) Item {
	if a < 0 {
		return Draps
	}
	return HotAmenItem[a]
}

func (p *Place) hotCleanStep(s *HotStaff, dt float64) {
	s.Working = false
	switch s.State {
	case 0: // une chambre de son étage à faire (avec un lit) ?
		if s.liftT > 0 {
			hotWalk(s.A, &s.path, &s.liftT, p.hotCleanWalk(), dt)
			return
		}
		for k := 0; k < HotPerFloor; k++ { // (chacune son tour, après la dernière faite : aucune n'attend toujours)
			n := s.Floor*HotPerFloor + (s.Room+1+k)%HotPerFloor
			if p.HotState(n) != HrToDo || p.hotBits(n)&hrDone != 0 {
				continue
			}
			needs, ok := p.hotCleanNeeds(n)
			if !ok {
				continue // (pas de draps à la réserve : on attend)
			}
			if len(needs) == 0 { // (tout est posé, ou plus rien à la réserve : la chambre est faite)
				p.setBits(n, p.hotBits(n)|hrDone)
				continue
			}
			s.Room, s.State = n, 1
			s.go2(hotLoc{s.Floor, HotOffice(s.Floor)})
			return
		}
		if len(s.path) == 0 && s.A.Pos.Dist(HotOffice(s.Floor)) > 5 {
			s.go2(hotLoc{s.Floor, HotOffice(s.Floor)})
		}
		hotWalk(s.A, &s.path, &s.liftT, p.hotCleanWalk(), dt)
	case 1: // à l'office : il prend ce qu'il peut porter
		if !hotWalk(s.A, &s.path, &s.liftT, p.hotCleanWalk(), dt) {
			return
		}
		needs, _ := p.hotCleanNeeds(s.Room)
		s.A.Carry = nil
		for _, a := range needs {
			if len(s.A.Carry) >= p.HotCleanCap() {
				break
			}
			it := hotNeedItem(a)
			p.addCart(s.Floor, it, -1)
			s.A.Carry = append(s.A.Carry, it)
		}
		if len(s.A.Carry) == 0 {
			s.State = 0
			return
		}
		s.State = 2
		s.go2(hotLoc{s.Floor, HotWorkSpot(s.Room)})
	case 2:
		if hotWalk(s.A, &s.path, &s.liftT, p.hotCleanWalk(), dt) {
			s.State, s.T = 3, 0
		}
	case 3: // il pose un objet après l'autre
		s.Working = true
		s.T += dt
		if s.T < p.hotPlaceT() || len(s.A.Carry) == 0 {
			if len(s.A.Carry) > 0 {
				return
			}
		} else {
			it := s.A.Carry[0]
			s.A.Carry = s.A.Carry[1:]
			s.T = 0
			b := p.hotBits(s.Room)
			if it == Draps {
				b |= hrDrap
			} else {
				for a := 0; a < HotAmenN; a++ {
					if HotAmenItem[a] == it {
						b |= hrAmen0 << a
					}
				}
			}
			p.setBits(s.Room, b)
			if len(s.A.Carry) > 0 {
				return
			}
		}
		// tout posé : encore quelque chose à aller chercher ?
		needs, _ := p.hotCleanNeeds(s.Room)
		if len(needs) > 0 && p.HotHasDrap(s.Room) {
			s.State = 1
			s.go2(hotLoc{s.Floor, HotOffice(s.Floor)})
			return
		}
		if p.HotHasDrap(s.Room) {
			p.setBits(s.Room, p.hotBits(s.Room)|hrDone)
			p.g.Levels[p.key("chambres_faites")]++
		}
		s.State = 0
		s.go2(hotLoc{s.Floor, HotOffice(s.Floor)})
	}
}

// ---------------------------------------------------------------- les clients

// hotFreeRoom : une chambre prête, sans client, sur un étage ouvert (-1 : aucune).
func (p *Place) hotFreeRoom() int {
	var free []int
	for n := 0; n < p.HotFloorsOpen()*HotPerFloor; n++ {
		if p.HotState(n) == HrReady {
			free = append(free, n)
		}
	}
	if len(free) == 0 {
		return -1
	}
	return free[p.rng.Intn(len(free))]
}

// hotSpawn : un taxi dépose un client (s'il y a une chambre prête).
func (p *Place) hotSpawn() bool {
	h := p.Hot
	n := p.hotFreeRoom()
	if n < 0 {
		return false
	}
	look := p.rng.Intn(1 << 20)
	c := &HotClient{A: &Agent{Kind: WorkerAgent, Pos: V{HotDoorX, roadY}, Face: V{0, -1}, Look: look}, Woman: look%2 == 0,
		State: hcTaxi, Room: n, Desk: -1, Seat: -1}
	h.Occ[n] = c
	t := &HotTaxi{Pos: V{p.W + 300, laneW}, Dir: -1, Rider: true}
	c.taxi = t
	h.Taxis = append(h.Taxis, t)
	h.Clients = append(h.Clients, c)
	return true
}

// hotDesk : le guichet où aller (le moins chargé de ceux qui ont un agent ; sinon le premier).
func (p *Place) hotDesk() int {
	n := p.g.Levels[p.key("accueil")]
	best, bl := 0, 1<<30
	for d := 0; d < max(1, n); d++ {
		if l := len(p.Hot.queue[d]); l < bl {
			best, bl = d, l
		}
	}
	return best
}

// HotDeskHired : un agent d'accueil au guichet d.
func (p *Place) HotDeskHired(d int) bool { return p.g.Levels[p.key("accueil")] > d }

// HotCleanHired : le personnel de ménage de l'étage f est embauché.
func (p *Place) HotCleanHired(f int) bool { return p.g.Levels[p.key("menage")] > f }

// HotDeskStaffed : quelqu'un au guichet d (l'agent, ou le joueur derrière le premier).
func (p *Place) HotDeskStaffed(d int) bool {
	if p.g.Levels[p.key("accueil")] > d {
		return true
	}
	pl := p.g.Player
	return d == 0 && pl != nil && p.g.Cur == p && pl.Pos.Dist(HotDeskBack(0)) < 90
}

func (p *Place) hotQueuePos(c *HotClient) int {
	for i, q := range p.Hot.queue[c.Desk] {
		if q == c {
			return i
		}
	}
	return -1
}

func (p *Place) hotLeaveQueue(c *HotClient) {
	if c.Desk < 0 {
		return
	}
	q := p.Hot.queue[c.Desk][:0]
	for _, o := range p.Hot.queue[c.Desk] {
		if o != c {
			q = append(q, o)
		}
	}
	p.Hot.queue[c.Desk] = q
	c.Desk = -1
}

func (p *Place) hotJoinQueue(c *HotClient) {
	c.Desk = p.hotDesk()
	p.Hot.queue[c.Desk] = append(p.Hot.queue[c.Desk], c)
	c.wait = 0
	c.path = hotRoute(hotLoc{hotFloorOf(c.A.Pos), c.A.Pos}, hotLoc{-1, HotQueueAt(c.Desk, len(p.Hot.queue[c.Desk])-1)})
}

// hotAtDesk : le client attend dans la file du guichet (vrai : il a été servi).
func (p *Place) hotAtDesk(c *HotClient, dt float64) bool {
	i := p.hotQueuePos(c)
	if i < 0 {
		return false
	}
	to := HotQueueAt(c.Desk, i-1)
	if i == 0 {
		to = HotDeskFront(c.Desk)
	}
	if len(c.path) == 0 && c.A.Pos.Dist(to) > 3 {
		c.path = []hstep{{P: to}}
	}
	if !hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
		return false
	}
	c.A.Face = V{0, -1}
	if i > 0 {
		c.wait += dt * 0.25 // (dans la file : il patiente)
		return false
	}
	if !p.HotDeskStaffed(c.Desk) {
		c.wait += dt
		return false
	}
	c.T += dt
	if c.T < p.hotDeskT() {
		return false
	}
	c.T = 0
	p.hotLeaveQueue(c)
	return true
}

func (p *Place) hotClientStep(c *HotClient, dt float64, stop bool) {
	h := p.Hot
	switch c.State {
	case hcTaxi:
		return // (le taxi le dépose : hotTaxis)
	case hcIn:
		if c.Desk < 0 {
			if !hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
				return
			}
			p.hotJoinQueue(c)
			return
		}
		if stop {
			return
		}
		if p.hotAtDesk(c, dt) {
			c.State = hcUp
			c.path = hotRoute(hotLoc{-1, c.A.Pos}, hotLoc{c.Room / HotPerFloor, HotDoor(c.Room)})
			c.path = append(c.path, hstep{P: HotBedSpot(c.Room)})
			return
		}
		if c.wait > HotWaitMax { // personne au guichet : il repart, fâché
			p.hotAngry(c)
		}
	case hcUp:
		if hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
			c.State, c.T = hcSleep, 0
			for a := 0; a < HotAmenN; a++ { // (ce qu'il trouve dans sa chambre)
				if p.HotHasAmen(c.Room, a) {
					c.Found++
				}
			}
			c.Wants = nil
			perm := p.rng.Perm(len(HotBreakfast))
			for _, i := range perm[:HotWants] {
				c.Wants = append(c.Wants, HotBreakfast[i])
			}
		}
	case hcSleep:
		c.T += dt
		if c.T < p.HotSleep() {
			return
		}
		// il se lève : il descend au buffet (il prend ce qu'il y a parmi ses envies)
		c.State = hcDown
		c.stops = nil
		for i, it := range HotBreakfast {
			for _, w := range c.Wants {
				if w == it && p.HotHasBuffet(i) && p.HotStock(it) > 0 {
					c.stops = append(c.stops, i)
				}
			}
		}
		p.hotRoomLeft(c) // (sa chambre est libre : le ménage peut venir)
		if len(c.stops) == 0 {
			c.State = hcPay
			p.hotGoPay(c)
			return
		}
		c.path = hotRoute(hotLoc{c.Room / HotPerFloor, c.A.Pos}, hotLoc{-1, HotBuffetAt(c.stops[0])})
	case hcDown: // de buffet en buffet
		if stop || !hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
			return
		}
		i := c.stops[0]
		c.stops = c.stops[1:]
		if it := HotBreakfast[i]; p.HotStock(it) > 0 {
			p.addStock(it, -1)
			c.Ate = append(c.Ate, it)
			c.Found++
		}
		if len(c.stops) > 0 {
			c.path = []hstep{{P: HotBuffetAt(c.stops[0])}}
			return
		}
		if len(c.Ate) == 0 { // (plus rien : il n'a rien trouvé)
			c.State = hcPay
			p.hotGoPay(c)
			return
		}
		c.State, c.T = hcEat, 0
		c.Seat = -1
		for s := range h.Seat {
			if h.Seat[s] == nil {
				h.Seat[s] = c
				c.Seat = s
				break
			}
		}
		if c.Seat >= 0 {
			c.path = []hstep{{P: V{HotSeat(c.Seat).X, HotBuffetAt(0).Y + 40}}, {P: HotSeat(c.Seat)}}
		}
	case hcEat:
		if !hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) || stop {
			return
		}
		if c.Seat >= 0 {
			c.A.Face = V{float64(1 - 2*(c.Seat%2)), 0}
		}
		c.T += dt
		if c.T < HotEatT {
			return
		}
		if c.Seat >= 0 {
			h.Seat[c.Seat] = nil
			c.Seat = -1
		}
		c.A.Carry = nil
		c.State = hcPay
		p.hotGoPay(c)
	case hcPay:
		if c.Desk < 0 {
			if !hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
				return
			}
			p.hotJoinQueue(c)
			return
		}
		if stop {
			return
		}
		if p.hotAtDesk(c, dt) {
			p.hotPaid(c)
			return
		}
		if c.wait > HotWaitMax { // personne pour encaisser : il s'en va sans payer, fâché
			p.hotAngry(c)
		}
	case hcOut:
		if hotWalk(c.A, &c.path, &c.liftT, HotCliWalk, dt) {
			c.State = hcCab
			t := &HotTaxi{Pos: V{p.W + 300, laneW}, Dir: -1, pick: c}
			c.taxi = t
			h.Taxis = append(h.Taxis, t)
		}
	case hcCab:
		c.A.Face = V{0, 1}
	}
}

// hotGoPay : il descend (ou va) au guichet.
func (p *Place) hotGoPay(c *HotClient) {
	c.Desk = -1
	c.path = hotRoute(hotLoc{hotFloorOf(c.A.Pos), c.A.Pos}, hotLoc{-1, V{HotAisleX, HotDeskY + 200}})
}

// hotRoomLeft : le client quitte sa chambre : les meubles s'usent, la chambre est à faire.
func (p *Place) hotRoomLeft(c *HotClient) {
	n := c.Room
	if n < 0 || p.Hot.Occ[n] != c {
		return
	}
	p.Hot.Occ[n] = nil
	p.Hot.lastRoom = n
	c.Level = p.HotRoomLevel(n)
	for f := 0; f < HotFurnN; f++ {
		l, life := p.HotFurn(n, f)
		if l == 0 {
			continue
		}
		life--
		if life <= 0 {
			l--
			life = HotFurnLife[f]
			if l == 0 {
				life = 0
			}
		}
		p.setFurn(n, f, l, life)
	}
	p.setBits(n, 0)
}

// hotPaid : il paie sa nuit (selon le niveau de sa chambre) ; ce qu'il a trouvé fait la réputation.
func (p *Place) hotPaid(c *HotClient) {
	g := p.g
	bill := niceRound(HotBase*c.Level) * g.priceMult(p) * p.SellMult
	switch {
	case c.Found >= HotAmenN+HotWants: // tout : il est ravi, et laisse un pourboire
		c.Happy = 3
		bill *= 1 + HotTip
		p.reputation(0.08)
		g.Levels[p.key("pourboires")]++
	case c.Found >= 4:
		c.Happy = 1
		p.reputation(0.05)
	default:
		c.Happy = 2
		p.reputation(-0.08)
		g.emit(Event{Kind: EvAngry, Pos: c.A.Pos, Place: p.ID})
	}
	if bill > 0 {
		g.earn(bill, c.A.Pos.Add(V{Y: -80}), p.ID)
	}
	p.Served++
	g.Stats.Served++
	g.Levels[p.key("nuits")]++
	p.hotExit(c)
}

// hotRelease : un client qui n'a pas dormi rend sa chambre (elle reste prête).
func (p *Place) hotRelease(c *HotClient) {
	if c.Room >= 0 && p.Hot.Occ[c.Room] == c {
		p.Hot.Occ[c.Room] = nil
	}
}

// hotFlee : des voleurs : les clients du rez-de-chaussée s'en vont sans payer (ceux qui dorment restent).
func (p *Place) hotFlee() {
	for _, c := range p.Hot.Clients {
		switch c.State {
		case hcIn, hcDown, hcEat, hcPay:
			p.hotLeaveQueue(c)
			p.hotRelease(c)
			p.hotExit(c)
		}
	}
}

// hotAngry : il repart fâché (sans payer).
func (p *Place) hotAngry(c *HotClient) {
	p.hotLeaveQueue(c)
	p.hotRelease(c)
	c.Angry = true
	c.Happy = 2
	p.reputation(-0.15)
	p.g.emit(Event{Kind: EvAngry, Pos: c.A.Pos, Place: p.ID})
	p.hotExit(c)
}

// hotExit : vers le trottoir, où il attend un taxi.
func (p *Place) hotExit(c *HotClient) {
	if c.Seat >= 0 {
		p.Hot.Seat[c.Seat] = nil
		c.Seat = -1
	}
	c.State = hcOut
	c.path = hotRoute(hotLoc{hotFloorOf(c.A.Pos), c.A.Pos}, hotLoc{-1, V{HotDoorX, HotY1 - 60}})
	c.path = append(c.path, hstep{P: V{HotDoorX, HotY1 + 60}}, hstep{P: HotCurb.Add(V{X: float64(len(p.Hot.Taxis)%4) * 50})})
}

// hotTaxis : les taxis (ils déposent les clients à la porte, ou viennent les chercher).
func (p *Place) hotTaxis(dt float64) {
	h := p.Hot
	keep := h.Taxis[:0]
	for _, t := range h.Taxis {
		t.Moving = false
		switch t.State {
		case 0: // il arrive devant l'hôtel
			stopX := HotCurb.X
			if t.pick != nil {
				stopX = t.pick.A.Pos.X
			}
			if hotMoveX(t, stopX, dt) {
				t.State, t.T = 1, 1.2
			}
		case 1:
			t.T -= dt
			if t.T > 0 {
				break
			}
			if t.pick != nil { // il emmène son client
				t.pick.State = hcGone
				t.Rider = true
			} else { // il dépose son client
				for _, c := range h.Clients {
					if c.taxi == t && c.State == hcTaxi {
						c.State = hcIn
						c.A.Pos = V{t.Pos.X, roadY - 40}
						c.path = []hstep{{P: V{HotDoorX, roadY - 40}}, {P: V{HotDoorX, HotY1 - 60}}, {P: V{HotAisleX, HotDeskY + 200}}}
						c.taxi = nil
					}
				}
				t.Rider = false
			}
			t.State = 2
		case 2:
			if hotMoveX(t, -400, dt) {
				continue
			}
		}
		keep = append(keep, t)
	}
	h.Taxis = keep
}

func hotMoveX(t *HotTaxi, x, dt float64) bool {
	d := x - t.Pos.X
	step := 320 * dt
	t.Moving = true
	if math.Abs(d) <= step {
		t.Pos.X = x
		return true
	}
	t.Pos.X += math.Copysign(step, d)
	return false
}

// ---------------------------------------------------------------- cases, points d'école

// hotSpotVisible : une case tant qu'il reste à acheter ; une formation : une fois l'employé embauché et la
// précédente faite (les quatre d'un étage sont sur la même case).
func (p *Place) hotSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	var f, l int
	if n, _ := fmtSscan2(sp.ID, &f, &l); n == 2 {
		f--
		return p.g.Levels[p.key("bricoleurs")] > f && (l == 2 || p.g.Levels[p.key(hotFormKey(f, l-1))] > 0)
	}
	return true
}

// fmtSscan2 : « form_<f>_<l> » → f, l.
func fmtSscan2(id string, f, l *int) (int, error) {
	if len(id) < 8 || id[:5] != "form_" {
		return 0, nil
	}
	a, b := 0, 0
	i := 5
	for i < len(id) && id[i] >= '0' && id[i] <= '9' {
		a = a*10 + int(id[i]-'0')
		i++
	}
	if i >= len(id) || id[i] != '_' {
		return 0, nil
	}
	i++
	for i < len(id) && id[i] >= '0' && id[i] <= '9' {
		b = b*10 + int(id[i]-'0')
		i++
	}
	*f, *l = a, b
	return 2, nil
}

// hotPointKinds : au primaire, la marche et le montage des hommes et femmes à tout faire, la vitesse du ménage,
// l'accueil, la charge du ménage ; au lycée, les gains.
func (p *Place) hotPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x3 := func(n int) string { return pctVal(3 * n) }
	add("pts_marche", "ouvrier", "À tout faire", "Vitesse de marche", "Les hommes et femmes à tout faire marchent plus vite (+1 % par point).", pctVal)
	add("pts_montage", "ouvrier", "À tout faire", "Montage", "Ils montent les meubles plus vite (+3 % par point).", x3)
	add("pts_menage_vit", "ouvrier", "Ménage", "Vitesse", "Le personnel de ménage marche et pose les objets plus vite (+1 % et +3 % par point).", pctVal)
	add("pts_caisse", "ouvrier", "Accueil", "Guichets", "On donne les clés et on encaisse plus vite à l'accueil (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	add("pts_menage_cap", "ouvrier", "Ménage", "Charge", "Le personnel de ménage porte un objet de plus tous les 5 points (6 au plus : toute une chambre).",
		func(n int) string { return tr.F("{n} objet(s)", "n", itoa(min(1+HotAmenN, 1+n/5))) })
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les nuits rapportent plus (+1 % par point).", pctVal)
}

// HotShowcase : (captures, tests) un hôtel tout équipé (mode 2 : tout juste acheté ; 3 : quelques chambres) ; la
// réserve et les buffets sont pleins.
func (g *Game) HotShowcase(mode int) {
	p := g.Place("hotel")
	p.Owned = true
	if mode == 2 {
		return
	}
	for _, u := range p.Unlocks {
		if mode == 3 && u.ID != HotRoomID(0) && u.ID != HotRoomID(1) && u.ID != HotRoomID(2) && u.ID != HotBuffetID(0) && u.ID != HotBuffetID(1) {
			continue
		}
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		if u.Pts == "" && mode != 3 {
			g.Levels[u.Key] = u.Max
		}
	}
	if mode == 3 {
		g.Levels[p.key("accueil")] = 1
		g.Levels[p.key("bricoleurs")] = 1
		g.Levels[p.key("menage")] = 1
	} else {
		for f := 0; f < HotFloors; f++ {
			for l := 2; l <= 2+f; l++ {
				g.Levels[p.key(hotFormKey(f, l))] = 1
			}
		}
		p.Rep = 4.6
	}
	fill := func() {
		for _, it := range HotReserve {
			p.addStock(it, p.HotStockMax()-p.HotStock(it))
		}
		for i, it := range HotBreakfast {
			if p.HotHasBuffet(i) {
				p.addStock(it, p.HotStockMax()-p.HotStock(it))
			}
		}
	}
	steps := 30 * 240
	if mode == 1 {
		steps = 30 * 900 // (tout l'hôtel meublé)
	}
	for i := 0; i < steps; i++ {
		if i%300 == 0 {
			fill()
		}
		p.step(1.0/30, false)
	}
	fill()
}

// hotSuite : une chambre dont tous les meubles sont au niveau 5 (badge).
func hotSuite(g *Game) bool {
	p := g.Place("hotel")
	if p == nil || !p.Owned {
		return false
	}
	for n := 0; n < HotRooms; n++ {
		if p.HotRoomLevel(n) >= 5 {
			return true
		}
	}
	return false
}
