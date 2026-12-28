package sim

import (
	"math"
	"math/rand"
	"strings"

	"ville/tr"
)

// LA BIJOUTERIE (22e lieu de la carte, après la mine ; demande du 11/12).
//
// Six zones côte à côte, une par matière : l'argent (12/12), l'or, le saphir, l'émeraude, le rubis,
// le diamant. Seule la zone de l'argent est ouverte à l'achat de la bijouterie, et vide ; les
// autres s'achètent l'une après l'autre (les parties d'avant l'argent gardent leur zone de l'or,
// qui était offerte : migrateArgent). Chaque zone a :
//   - en haut, son arrière-boutique (l'atelier) : dix établis, un par bijou, et la réserve (une
//     palette de lingots d'argent ou d'or ; dans les zones de pierres, une palette d'or, une
//     d'argent et une de la pierre : les cinq plus beaux bijoux mêlent l'or, l'argent et la pierre) ;
//   - en bas, la boutique : dix vitrines (une par bijou), une caisse, une salle d'attente ;
//   - son parking, devant sa porte.
//
// Les dix bijoux d'une zone (bague, boucles d'oreilles, pendentif, bracelet, chaîne de cheville,
// broche, collier, montre, diadème, parure) s'ouvrent un par un : acheter le bijoutier d'un bijou
// installe son établi et sa vitrine. Le bijoutier ne quitte pas son établi : les ouvriers de l'arrière-boutique
// (5 par zone, à embaucher ; 12/12) lui apportent l'or (l'argent, les pierres) de la réserve, puis portent le
// bijou fini dans sa vitrine (5 au plus). Sans ouvrier, rien n'est fabriqué.
//
// Les lingots d'argent et d'or et les pierres pures viennent de l'entrepôt de la mine, par le train des bijoux
// (12/12 ; avant, par camion) : des drones l'y chargent, il les décharge derrière la bijouterie (bijtrain.go).
//
// Les vendeurs (5 par zone) s'occupent des clients : un vendeur libre prend le client qui attend
// depuis le plus longtemps et lui présente les bijoux des vitrines, l'un après l'autre. Pour
// chacun, le client a 10 % de chances de l'acheter (plus avec les points du lycée) ; il peut en
// prendre jusqu'à 10. S'il a acheté quelque chose, le vendeur l'encaisse à la caisse de la zone :
// la zone gagne une étoile. S'il repart les mains vides, ou s'il attend trop longtemps qu'un
// vendeur soit libre, elle en perd une. Les étoiles (0 à 5) fixent combien de clients la zone
// reçoit à la fois : 1 à 6.

// BijZoneDef : une zone de la bijouterie.
type BijZoneDef struct {
	ID, Name string
	Gem      Item    // la pierre de la zone (-1 : les zones de l'argent et de l'or)
	Metal    Item    // le métal de ses bijoux (l'or dans les zones de pierres)
	Adj      string  // le nom des bijoux de la zone (« en or », « saphir »…)
	Cost     float64 // coefficient des prix de la zone (achats)
	Locked   string  // tant que la zone d'avant n'est pas achetée
	Base     Item    // son premier bijou (l'argent, ajouté après coup, a ses numéros après les autres)
	// (28/12/2026, la zone du platine : « Les bijoux sont d'abord en platine seul, puis en diamant et platine (le joueur
	// doit attendre d'avoir les diamants pour les faire) ») une zone de métal dont les beaux bijoux (BijFine et
	// suivants) prennent aussi une pierre ; leur nom (« en platine et diamant »)
	FineGem Item
	FineAdj string
}

var BijZones = []BijZoneDef{
	{ID: "argent", Name: "Argent", Gem: -1, Metal: LingotArgent, Adj: "en argent", Cost: 0.6, Base: BijArgFirst},
	{ID: "or", Name: "Or", Gem: -1, Metal: LingotOr, Adj: "en or", Cost: 1, Base: BijFirst},
	{ID: "platine", Name: "Platine", Gem: -1, Metal: LingotPlatine, Adj: "en platine", Cost: 1.3, Base: BijPlatFirst, Locked: "D'abord la zone de l'or",
		FineGem: Diamant, FineAdj: "en platine et diamant"}, // (28/12/2026)
	{ID: "topaze", Name: "Topaze", Gem: Topaze, Metal: LingotOr, Adj: "topaze", Cost: 1.6, Base: BijTopFirst, Locked: "D'abord la zone du platine"}, // (13/12)
	{ID: "jade", Name: "Saphir", Gem: Saphir, Metal: LingotOr, Adj: "saphir", Cost: 2.5, Base: BijFirst + 10, Locked: "D'abord la zone des topazes"},
	{ID: "emeraude", Name: "Émeraude", Gem: Emeraude, Metal: LingotOr, Adj: "émeraude", Cost: 6, Locked: "D'abord la zone des saphirs", Base: BijFirst + 20},
	{ID: "rubis", Name: "Rubis", Gem: Rubis, Metal: LingotOr, Adj: "rubis", Cost: 15, Locked: "D'abord la zone des émeraudes", Base: BijFirst + 30},
	{ID: "obsidienne", Name: "Obsidienne", Gem: Obsidienne, Metal: LingotOr, Adj: "obsidienne", Cost: 25, Locked: "D'abord la zone des rubis", Base: BijObsFirst}, // (13/12)
	{ID: "diamant", Name: "Diamant", Gem: Diamant, Metal: LingotOr, Adj: "diamant", Cost: 40, Locked: "D'abord la zone des obsidiennes", Base: BijFirst + 40},
	{ID: "perle", Name: "Perle", Gem: Perle, Metal: LingotOr, Adj: "de perles", Cost: 60, Locked: "D'abord la zone des diamants", Base: BijPerleFirst}, // (19/12 : les perles du port)
}

// PerlePrice : le prix d'une perle (plus qu'un diamant : la zone des perles vient après).
const PerlePrice = 36e6

// bijMatPrice : le prix d'une matière d'un bijou (la mine ; la perle vient du port).
func bijMatPrice(it Item) float64 {
	if it == Perle {
		return PerlePrice
	}
	return mineItems[it].Price
}

// BijZoneOf : le numéro de la zone de cet id (-1 : aucune).
func BijZoneOf(id string) int {
	for z, zd := range BijZones {
		if zd.ID == id {
			return z
		}
	}
	return -1
}

// BijFine : les bijoux n° BijFine et suivants (broche, collier, montre, diadème, parure) sont de haute qualité :
// dans les zones de pierres, ils mêlent l'or, l'argent et la pierre (12/12).
const BijFine = 5

// BijZK : la zone et le numéro d'un bijou (ok faux si ce n'en est pas un).
func BijZK(it Item) (z, k int, ok bool) {
	for z, zd := range BijZones {
		if it >= zd.Base && it < zd.Base+Item(len(BijKinds)) {
			return z, int(it - zd.Base), true
		}
	}
	return 0, 0, false
}

// BijKindDef : un bijou (ce qu'il demande, le temps de sa fabrication au départ).
type BijKindDef struct {
	Name       string
	Gold, Gems int
	Time       float64
}

// BijKinds : les dix bijoux de chaque zone, dans l'ordre d'achat.
var BijKinds = []BijKindDef{
	{"Bague", 1, 1, 20}, {"Boucles d'oreilles", 1, 2, 24}, {"Pendentif", 1, 1, 22}, {"Bracelet", 2, 1, 28},
	{"Chaîne de cheville", 1, 1, 26}, {"Broche", 1, 2, 32}, {"Collier", 2, 2, 40}, {"Montre", 2, 1, 45},
	{"Diadème", 3, 3, 60}, {"Parure", 4, 5, 90},
}

// BijItem : le bijou n° k de la zone z.
func BijItem(z, k int) Item { return BijZones[z].Base + Item(k) }

// BijNeed : ce que demande le bijou n° k de la zone z, à prendre à la réserve.
type BijNeed struct {
	It Item
	N  int
}

// BijNeeds : le métal de la zone (autant de lingots que BijKinds[k].Gold) ; dans les zones de pierres, la pierre et,
// pour les beaux bijoux, autant de lingots d'argent que d'or.
func BijNeeds(z, k int) []BijNeed {
	zd, kd := &BijZones[z], &BijKinds[k]
	r := []BijNeed{{zd.Metal, kd.Gold}}
	if zd.Gem < 0 && zd.FineAdj != "" && k >= BijFine { // (le platine : ses beaux bijoux prennent un diamant)
		r = append(r, BijNeed{zd.FineGem, kd.Gems})
	}
	if zd.Gem >= 0 {
		if k >= BijFine {
			r = append(r, BijNeed{LingotArgent, kd.Gold})
		}
		r = append(r, BijNeed{zd.Gem, kd.Gems})
	}
	return r
}

// bijMarkup : le prix d'un bijou, par rapport à ce qu'il contient (plus pour les beaux bijoux).
func bijMarkup(k int) float64 { return 3 * (1 + 0.06*float64(k)) }

func init() {
	Items[Perle] = ItemInfo{"Perle", PerlePrice} // (19/12 : le parc à huîtres perlières du port)
	for z, zd := range BijZones {
		for k, kd := range BijKinds {
			// (mineItems et non Items : l'init de mine.go passe après celui-ci)
			mat := 0.0
			for _, n := range BijNeeds(z, k) {
				mat += float64(n.N) * bijMatPrice(n.It)
			}
			adj := zd.Adj
			if zd.FineAdj != "" && k >= BijFine {
				adj = zd.FineAdj
			}
			Items[BijItem(z, k)] = ItemInfo{kd.Name + " " + adj, math.Round(mat * bijMarkup(k))}
		}
	}
}

// ---------------------------------------------------------------- géométrie

// (y croît vers le bas ; la route est en roadY, sous le bâtiment)
const (
	BijZW       = 1850.0 // largeur d'une zone
	BijGap      = 80.0   // le mur entre deux zones
	BijX0       = 300.0  // le bord gauche de la première zone
	BijTop      = -400.0 // le mur du haut (l'arrière-boutique)
	BijMid      = 200.0  // le mur entre l'arrière-boutique et la boutique
	BijBot      = 1500.0 // le mur du bas (la porte des clients)
	BijDeskAY   = -300.0 // les établis du haut
	BijDeskBY   = 40.0   // les établis du bas
	BijDeskH    = 60.0
	BijVit1Y    = 330.0 // les vitrines du haut
	BijVit2Y    = 620.0 // les vitrines du bas
	BijVitH     = 70.0
	BijRegY     = 950.0  // le comptoir de la caisse
	BijWaitY    = 1200.0 // les chaises de la salle d'attente
	BijVitMax   = 5      // bijoux par vitrine
	BijVendCap  = 5      // vendeurs par zone
	BijWorkCap  = 5      // ouvriers de l'arrière-boutique par zone
	BijWaitN    = 6      // chaises de la salle d'attente (6 clients au plus)
	BijShow     = 4.0    // secondes pour présenter un bijou
	BijPatience = 180.0  // attente au-delà de laquelle un client s'en va
	BijPayT     = 5.0    // l'encaissement, au départ
	bijCorrAt   = -100.0 // le couloir de l'arrière-boutique (entre les deux rangées d'établis)
	bijCorr1    = 270.0  // derrière les vitrines du haut
	bijCorr2    = 540.0  // entre les deux rangées de vitrines
	bijCorr3    = 820.0  // sous les vitrines du bas

	// le parking (13/12) : plus haut que les autres, avec une vraie double voie au centre
	// (en haut : on repart vers la gauche ; en bas : on arrive vers la droite, comme sur la route)
	// et, pour chaque zone, sa propre sortie (à gauche) et sa propre entrée (juste à côté).
	BijRow1    = roadY + 255 // centre des places du haut
	BijLaneOut = roadY + 345 // la voie du haut : on repart (vers la gauche)
	BijLaneIn  = roadY + 425 // la voie du bas : on arrive (vers la droite)
	BijRow2    = roadY + 515 // centre des places du bas
	BijParkBot = roadY + 590 // le bas du parking
	bijWalkY   = roadY + 318 // les piétons longent les places du haut
)

// BijParkExit / BijParkEntry : la sortie et l'entrée du parking de la zone n° z.
func BijParkExit(z int) float64  { return BijZoneX(z) + 50 }
func BijParkEntry(z int) float64 { return BijZoneX(z) + 150 }

// BijW : la largeur du bâtiment (avec ses marges).
var BijW = 2*BijX0 + float64(len(BijZones))*BijZW + float64(len(BijZones)-1)*BijGap

// BijZoneX : le bord gauche de la zone n° z.
func BijZoneX(z int) float64 { return BijX0 + float64(z)*(BijZW+BijGap) }

// BijColX : la colonne de l'établi et de la vitrine du bijou n° k (deux rangées de 5).
func BijColX(z, k int) float64 { return BijZoneX(z) + 180 + float64(k%5)*240 }

// BijAisleX : l'allée de service (à droite des vitrines) ; la porte des clients est en face.
func BijAisleX(z int) float64 { return BijZoneX(z) + 1330 }

// BijDeskBody : l'établi du bijou n° k.
func BijDeskBody(z, k int) Rect {
	y := BijDeskAY
	if k >= 5 {
		y = BijDeskBY
	}
	return Rect{BijColX(z, k) - 80, y, 160, BijDeskH}
}

// BijSeatAt : la place du bijoutier (rangée du haut : sous l'établi ; du bas : au-dessus).
func BijSeatAt(z, k int) V {
	if k < 5 {
		return V{BijColX(z, k), BijDeskAY + BijDeskH + 50}
	}
	return V{BijColX(z, k), BijDeskBY - 50}
}

// BijVitBody : la vitrine du bijou n° k.
func BijVitBody(z, k int) Rect {
	y := BijVit1Y
	if k >= 5 {
		y = BijVit2Y
	}
	return Rect{BijColX(z, k) - 90, y, 180, BijVitH}
}

// BijVitBack : derrière la vitrine (le vendeur, le bijoutier qui la remplit) ; BijVitFront : devant (le client).
func BijVitBack(z, k int) V  { b := BijVitBody(z, k); return V{b.C().X, b.Y - 30} }
func BijVitFront(z, k int) V { b := BijVitBody(z, k); return V{b.C().X, b.Y + b.H + 80} }

// BijPallet : une palette de la réserve de la zone : n° 0 le métal (l'or ou l'argent), 1 l'argent des
// zones de pierres, 2 la pierre.
func BijPallet(z, slot int) Rect {
	return Rect{BijZoneX(z) + 1480, -345 + float64(slot)*145, 240, 130}
}

// BijTakeAt : où le bijoutier se sert à la réserve (devant les palettes).
func BijTakeAt(z int) V { return V{BijZoneX(z) + 1420, bijCorrAt - 15} }

// BijRegBody : le comptoir de la caisse ; BijRegBack : le vendeur ; BijRegFront : le client.
func BijRegBody(z int) Rect  { return Rect{BijZoneX(z) + 1450, BijRegY, 300, 70} }
func BijRegBack(z int) V     { return V{BijZoneX(z) + 1600, BijRegY - 35} }
func BijRegFront(z int) V    { return V{BijZoneX(z) + 1600, BijRegY + 70 + 55} }
func bijRegApproach(z int) V { return V{BijZoneX(z) + 1400, BijRegY + 70 + 55} }

// BijWaitAt : la chaise n° k de la salle d'attente.
func BijWaitAt(z, k int) V { return V{BijZoneX(z) + 200 + float64(k)*170, BijWaitY} }

// BijRestAt : où attend le vendeur n° i (à droite, entre les vitrines et la caisse).
func BijRestAt(z, i int) V { return V{BijZoneX(z) + 1500 + float64(i)*55, 700} }

// BijWorkerRest : où attend l'ouvrier n° i (dans l'arrière-boutique, à droite des établis du bas).
func BijWorkerRest(z, i int) V { return V{BijZoneX(z) + 1250 + float64(i)*38, 60} }

// BijHandAt : où l'ouvrier donne ses matières au bijoutier n° k, et reprend le bijou (à côté de lui).
func BijHandAt(z, k int) V { s := BijSeatAt(z, k); return V{s.X + 70, s.Y} }

// BijWorkerHire : la case d'embauche des ouvriers (dans l'arrière-boutique, à gauche de la réserve).
func BijWorkerHire(z int) Rect { return Rect{BijZoneX(z) + 1255, -345, 140, 124} }

// BijHireZone : la case d'embauche des vendeurs.
func BijHireZone(z int) Rect { return Rect{BijZoneX(z) + 1460, 1180, 140, 124} }

// bijCorr : le couloir d'un point (on y passe pour aller ailleurs).
func bijCorr(y float64) float64 {
	switch {
	case y < BijMid:
		return bijCorrAt
	case y < 420:
		return bijCorr1
	case y < 700:
		return bijCorr2
	}
	return bijCorr3
}

// bijRoute : d'un point à un autre de la zone, par les couloirs et l'allée de service.
func bijRoute(z int, from, to V) []V {
	a, b := bijCorr(from.Y), bijCorr(to.Y)
	if a == b {
		if a == bijCorr3 && from.Y >= bijCorr3 && to.Y >= bijCorr3 {
			return []V{to} // (en bas : la salle d'attente, la porte)
		}
		return []V{{from.X, a}, {to.X, a}, to}
	}
	x := BijAisleX(z)
	return []V{{from.X, a}, {x, a}, {x, b}, {to.X, b}, to}
}

// bijRobberRoute : le chemin d'un voleur : par la rue d'une zone à l'autre, puis par la porte, les couloirs et
// l'allée de service.
func bijRobberRoute(from, to V) []V {
	zf, zt := bijZoneAt(from.X), bijZoneAt(to.X)
	var path []V
	if from.Y > BijBot || zf != zt { // (dehors, ou dans une autre zone : il ressort par la porte)
		if from.Y <= BijBot {
			path = append(path, bijRoute(zf, from, V{BijAisleX(zf), bijCorr3 + 40})...)
			path = append(path, V{BijAisleX(zf), BijBot + 60})
		}
		y := BijBot + 60
		path = append(path, V{BijAisleX(zt), y}, V{BijAisleX(zt), bijCorr3 + 40})
		from = V{BijAisleX(zt), bijCorr3 + 40}
	}
	return append(path, bijRoute(zt, from, to)...)
}

// bijZoneAt : la zone d'un point (d'après x).
func bijZoneAt(x float64) int {
	for z := len(BijZones) - 1; z >= 0; z-- {
		if x >= BijZoneX(z)-BijGap/2 {
			return z
		}
	}
	return 0
}

// bijCrossXs : les passages piétons (un en face de chaque porte).
func bijCrossXs() []float64 {
	var xs []float64
	for z := range BijZones {
		xs = append(xs, BijAisleX(z))
	}
	return xs
}

// ---------------------------------------------------------------- l'état de la bijouterie

// Bijou : ce qui vit à la bijouterie.
type Bijou struct {
	Zones [10]*BijZone
	Train BijTrain // le train des bijoux (bijtrain.go)
}

// BijZone : une zone (ses bijoutiers, ses vendeurs, ses clients).
type BijZone struct {
	Idx     int
	Smiths  [10]*BijSmith
	Vit     [10]*Station
	Gold    *Station // la palette d'or de la réserve (nil : la zone de l'argent)
	Silver  *Station // la palette d'argent (zones de l'argent et des pierres)
	Gem     *Station // la palette de pierres (nil : zones de l'argent et de l'or)
	Reg     *Station
	Staff   []*BijSeller
	Workers []*BijWorker // les ouvriers de l'arrière-boutique (12/12)
	Clients []*BijClient
	spawnT  float64
	seq     int
}

// BijSmith : le bijoutier d'un bijou (il vient avec son établi et sa vitrine).
type BijSmith struct {
	A     *Agent
	Z, K  int
	State int // 0 attend de quoi travailler, 1 un ouvrier lui apporte l'or (et les pierres), 3 fabrique, 4 le bijou attend un ouvrier
	T     float64
	taken bool // (état 4) un ouvrier vient chercher le bijou
}

// BijWorker : un ouvrier de l'arrière-boutique (12/12) : il apporte aux bijoutiers ce qu'il leur faut, pris à la
// réserve, puis porte leurs bijoux dans les vitrines. Les bijoutiers ne quittent plus leur établi.
type BijWorker struct {
	A     *Agent
	Z, I  int
	State int // 0 libre, 1 vers la réserve, 2 vers l'établi (les matières), 3 vers l'établi (le bijou), 4 vers la vitrine
	K     int // le bijoutier servi
	path  []V
}

// Working : il fabrique (dessin : les mains qui bougent).
func (s *BijSmith) Working() bool { return s.State == 3 }

// Prog : avancement de la fabrication (0 à 1).
func (s *BijSmith) Prog(p *Place) float64 {
	if s.State != 3 {
		return 0
	}
	return math.Min(1, s.T/p.BijCraftT(s.Z, s.K))
}

// BijSeller : un vendeur.
type BijSeller struct {
	A     *Agent
	Z, I  int
	State int // 0 libre, 1 vers une vitrine, 2 présente, 3 vers la caisse, 4 encaisse
	Cl    *BijClient
	K     int // la vitrine présentée
	T     float64
	path  []V
}

// états d'un client
const (
	bcCar   = iota // dans la voiture
	bcWalk         // vers la porte
	bcEnter        // vers une chaise
	bcWait         // salle d'attente
	bcShop         // avec son vendeur, de vitrine en vitrine
	bcPay          // à la caisse
	bcLeave        // repart
	bcGone
)

// BijClient : un client de la bijouterie.
type BijClient struct {
	Z         int
	Pos, Face V
	WalkT     float64
	Moving    bool
	Look      int
	Woman     bool
	State     int
	Got       []Item // les bijoux achetés
	Bill      float64
	Angry     bool
	wait      float64
	chair     int
	vend      *BijSeller
	path      []V
	veh       *Vehicle
	seq       int
}

// Visible : le client est-il dehors, hors de sa voiture ?
func (c *BijClient) Visible() bool { return c.State != bcCar && c.State != bcGone }

// Seated : assis dans la salle d'attente.
func (c *BijClient) Seated() bool { return c.State == bcWait && !c.Moving }

// Waiting : il attend un vendeur (bulle de patience) ; Patience : ce qui reste (0 à 1).
func (c *BijClient) Waiting() bool     { return c.State == bcWait }
func (c *BijClient) Patience() float64 { return math.Max(0, 1-c.wait/BijPatience) }

// Arrived : il est à sa place (plus de chemin à faire).
func (c *BijClient) Arrived() bool { return len(c.path) == 0 }

// ---------------------------------------------------------------- construction

// coûts (avant le coefficient du lieu, prices.go : la règle des paliers fixe le total)
const (
	bijZoneCost  = 150.0
	bijSmithCost = 6.0
	bijHireCost  = 4.0
)

func newBijou(g *Game) *Place {
	W := BijW
	p := &Place{ID: "bijouterie", Name: "La bijouterie", W: W, H: BijParkBot + 50, Top: -1250, g: g, rng: rand.New(rand.NewSource(223)),
		Rep: 1, SellMult: 1}
	p.Bij = &Bijou{}
	p.Gate = V{W / 2, roadY + 40}
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Inside = V{BijAisleX(0), BijBot - 80}
	p.RestSpot = BijRestAt(0, 0)
	k := p.key
	wall := func(id string, r Rect) {
		p.Stations = append(p.Stations, &Station{ID: "mur_" + id, Name: "Mur", Kind: Trash, Built: true, Body: r, Zone: Rect{-1000, -1000, 0, 0}})
	}
	nz := len(BijZones)
	x1 := BijZoneX(nz-1) + BijZW // le mur de droite
	wall("gauche", Rect{BijX0 - 30, BijTop - 30, 30, BijBot - BijTop + 56})
	wall("droite", Rect{x1, BijTop - 30, 30, BijBot - BijTop + 56})
	for z := range BijZones {
		zx := BijZoneX(z)
		ax := BijAisleX(z)
		wall("haut_"+itoa(z), Rect{zx - 30, BijTop - 30, BijZW + BijGap + 30, 30})
		// entre l'arrière-boutique et la boutique (une porte en face de l'allée de service)
		wall("milieu_"+itoa(z), Rect{zx, BijMid, ax - 70 - zx, 26})
		wall("milieu2_"+itoa(z), Rect{ax + 70, BijMid, zx + BijZW - ax - 70, 26})
		// le bas (la porte des clients, en face de l'allée)
		wall("bas_"+itoa(z), Rect{zx - 30, BijBot, ax - 90 - zx + 30, 26})
		wall("bas2_"+itoa(z), Rect{ax + 90, BijBot, zx + BijZW + BijGap - ax - 90, 26})
		if z < nz-1 {
			wall("entre_"+itoa(z), Rect{zx + BijZW, BijTop, BijGap, BijBot - BijTop})
		}
	}
	off := Rect{-1000, -1000, 0, 0}
	for z, zd := range BijZones {
		z, zd := z, zd
		bz := &BijZone{Idx: z}
		p.Bij.Zones[z] = bz
		zx := BijZoneX(z)
		zu := ""
		zoneOpen := func() bool { return true }
		if z > 0 {
			zu = "zone_" + zd.ID
			prev := "zone_" + BijZones[z-1].ID
			u := &Unlock{ID: zu, Name: "Zone " + zd.Name, Cost: bijZoneCost * zd.Cost, Zone: Rect{zx + 760, 1250, 180, 130},
				Hint: "Une nouvelle zone, vide : ses bijoutiers et ses vendeurs s'y achètent. Sa caisse et sa réserve sont offertes.", Locked: zd.Locked}
			if z > 1 {
				u.Requires = func() bool { return p.unlockDone(prev) }
			}
			p.Unlocks = append(p.Unlocks, u)
			zoneOpen = func() bool { return p.unlockDone(zu) }
		}
		built := z == 0
		// la caisse et la réserve (offertes avec la zone)
		bz.Reg = &Station{ID: "caisse_" + zd.ID, Name: "Caisse", Kind: Trash, Unlock: zu, Built: built, Body: BijRegBody(z), Zone: off}
		p.Stations = append(p.Stations, bz.Reg)
		pal := func(id string, it Item, slot int) *Station {
			st := &Station{ID: id, Name: Items[it].Name, Kind: Pallet, Item: it, Unlock: zu, Built: built,
				Body: BijPallet(z, slot), Zone: off, PileMax: 40}
			p.Stations = append(p.Stations, st)
			return st
		}
		if zd.Metal == LingotOr {
			bz.Gold = pal("reserve_or_"+zd.ID, LingotOr, 0)
		} else if zd.Metal == LingotPlatine { // (le platine, et les diamants de ses beaux bijoux)
			bz.Gold = pal("reserve_pt_"+zd.ID, LingotPlatine, 0)
			bz.Gem = pal("reserve_"+zd.ID, zd.FineGem, 1)
		} else {
			bz.Silver = pal("reserve_ag_"+zd.ID, LingotArgent, 0)
		}
		if zd.Gem >= 0 {
			bz.Silver = pal("reserve_ag_"+zd.ID, LingotArgent, 1)
			bz.Gem = pal("reserve_"+zd.ID, zd.Gem, 2)
		}
		// les bijoutiers : un par bijou (son établi et sa vitrine), l'un après l'autre
		for kk := range BijKinds {
			kk := kk
			it := BijItem(z, kk)
			id := BijSmithID(z, kk)
			prev := ""
			if kk > 0 {
				prev = BijSmithID(z, kk-1)
			}
			desk := &Station{ID: "etabli_" + zd.ID + "_" + itoa(kk+1), Name: "Établi", Kind: Trash, Unlock: id, Body: BijDeskBody(z, kk), Zone: off}
			vit := &Station{ID: "vitrine_" + zd.ID + "_" + itoa(kk+1), Name: Items[it].Name, Kind: Trash, Unlock: id, Item: it,
				StockMax: BijVitMax, Body: BijVitBody(z, kk), Zone: off}
			bz.Vit[kk] = vit
			p.Stations = append(p.Stations, desk, vit)
			db := BijDeskBody(z, kk)
			ty := db.Y - 40
			if kk >= 5 {
				ty = db.Y - 30
			}
			u := &Unlock{ID: id, Name: Items[it].Name, Cost: bijSmithCost * math.Pow(1.5, float64(kk)) * zd.Cost,
				Zone: Rect{db.X - 10, ty, 180, 130}, Secret: true,
				Requires: func() bool { return zoneOpen() && (prev == "" || p.unlockDone(prev)) },
				Hint:     "Un bijoutier et son établi : il fabrique ce bijou avec ce que les ouvriers lui apportent de la réserve ; ils le portent ensuite dans sa vitrine."}
			if zd.FineAdj != "" && kk >= BijFine { // (le platine : ses bijoux au diamant attendent la laverie des diamants)
				before := u.Requires
				u.Requires = func() bool { return before() && p.g.needsMet("mine:laverie_diamant") }
				u.ShowIf = before
				u.Locked = "Il te faut les diamants de la mine"
			}
			p.Unlocks = append(p.Unlocks, u)
			bz.Smiths[kk] = &BijSmith{Z: z, K: kk,
				A: &Agent{Kind: WorkerAgent, Pos: BijSeatAt(z, kk), Face: V{0, -1}, Look: 7000 + z*100 + kk*37, Team: zd.ID}}
		}
		// les vendeurs (5 au plus)
		var hc []float64
		for l := 0; l < BijVendCap; l++ {
			hc = append(hc, bijHireCost*math.Pow(1.4, float64(l))*zd.Cost)
		}
		p.ups = append(p.ups, &Upgrade{Key: k(teamKey(zd.ID)), Name: "Vendeur", Max: BijVendCap, Costs: hc, Now: true,
			Desc: func(l int) string {
				return "Ils présentent les bijoux des vitrines aux clients, puis les encaissent. Embauchés : " + itoa(l) + "."
			}})
		p.Spots = append(p.Spots, &Spot{ID: teamKey(zd.ID), Label: "Vendeur", Team: zd.ID, Zone: BijHireZone(z),
			Done: func(int) string { return "Nouveau vendeur : +1 !" }})
		// les ouvriers de l'arrière-boutique (5 au plus ; 12/12)
		p.ups = append(p.ups, &Upgrade{Key: k(BijWorkerKey(z)), Name: "Ouvrier", Max: BijWorkCap, Costs: hc, Now: true,
			Desc: func(l int) string {
				return tr.F("Ils apportent aux bijoutiers l'or, l'argent et les pierres de la réserve, puis portent les bijoux dans les vitrines. Embauchés : {n}.", "n", itoa(l))
			}})
		p.Spots = append(p.Spots, &Spot{ID: BijWorkerKey(z), Label: "Ouvrier", Zone: BijWorkerHire(z),
			Done: func(int) string { return "Nouvel ouvrier : +1 !" }})
	}
	// le parking : sous la route, une partie devant chaque zone (on traverse en face de sa porte),
	// avec sa sortie et son entrée à gauche
	p.parkHalf = W/2 - 60
	for z := range BijZones {
		zx := BijZoneX(z)
		for x := zx + 250; x <= zx+BijZW-80; x += 80 {
			if math.Abs(x-BijAisleX(z)) < 90 {
				continue
			}
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, BijRow1}}, &PSpot{Pos: V{x, BijRow2}})
		}
	}
	// (le train des bijoux : sa case « wagon » est à la mine, à côté de celle du train de la ville — 12/12)
	p.setupYardH(W/2-1075+650, -1150)
	return p
}

// BijSmithID : le déblocage du bijoutier du bijou n° k de la zone z.
func BijSmithID(z, k int) string { return "bijoutier_" + BijZones[z].ID + "_" + itoa(k+1) }

// BijZoneOpen : la zone n° z est-elle achetée (la première : avec la bijouterie) ?
func (p *Place) BijZoneOpen(z int) bool {
	return z == 0 || p.unlockDone("zone_"+BijZones[z].ID)
}

// BijHas : le bijoutier du bijou n° k est-il embauché ?
func (p *Place) BijHas(z, k int) bool { return p.unlockDone(BijSmithID(z, k)) }

// BijStars : les étoiles de la zone (0 à 5).
func (p *Place) BijStars(z int) int {
	return max(0, min(5, p.g.Levels[p.key("etoiles_"+BijZones[z].ID)]))
}

func (p *Place) bijStar(z, d int) {
	k := p.key("etoiles_" + BijZones[z].ID)
	p.g.Levels[k] = max(0, min(5, p.g.Levels[k]+d))
}

// BijMaxClients : les clients que la zone reçoit à la fois (0 étoile : 1 ; 5 étoiles : 6).
func (p *Place) BijMaxClients(z int) int { return p.BijStars(z) + 1 }

// BijSellers : les vendeurs de la zone ; BijClients : ses clients.
func (p *Place) BijSellers(z int) []*BijSeller { return p.Bij.Zones[z].Staff }
func (p *Place) BijClients(z int) []*BijClient { return p.Bij.Zones[z].Clients }

// BijSmiths : les bijoutiers embauchés de la zone.
func (p *Place) BijSmiths(z int) []*BijSmith {
	var r []*BijSmith
	for k, s := range p.Bij.Zones[z].Smiths {
		if p.BijHas(z, k) {
			r = append(r, s)
		}
	}
	return r
}

// BijVit : la vitrine du bijou n° k ; BijReserve : les palettes de la réserve.
func (p *Place) BijVit(z, k int) *Station { return p.Bij.Zones[z].Vit[k] }
func (p *Place) BijReserve(z int) []*Station {
	var r []*Station
	for _, st := range []*Station{p.Bij.Zones[z].Gold, p.Bij.Zones[z].Silver, p.Bij.Zones[z].Gem} {
		if st != nil {
			r = append(r, st)
		}
	}
	return r
}

// bijPalletOf : la palette de la zone qui reçoit ce produit (nil : aucune).
func (p *Place) bijPalletOf(z int, it Item) *Station {
	for _, st := range p.BijReserve(z) {
		if st.Item == it {
			return st
		}
	}
	return nil
}

// ---------------------------------------------------------------- vitesses (points d'école)

func (p *Place) bijPts(z int, key string) float64 { return p.ptsF(key + "_" + BijZones[z].ID) }

// bijWalk : la marche des employés (l'arrière-boutique, au primaire : toute la bijouterie).
func (p *Place) bijWalk() float64 { return 200 * (1 + p.ptsF("pts_arriere")) }

// BijCraftT : la fabrication du bijou n° k (les bijoutiers de la zone, au collège).
func (p *Place) BijCraftT(z, k int) float64 {
	return BijKinds[k].Time / (1 + p.ptsF("pts_"+BijZones[z].ID+"_vit"))
}

// BijChance : la chance qu'un client achète un bijou présenté (10 % ; +1 % par point du lycée).
func (p *Place) BijChance(z int) float64 { return math.Min(1, 0.10+p.bijPts(z, "pts_vente")) }

// BijPayT : l'encaissement (la caisse de la zone, au primaire : +2 % par point).
func (p *Place) BijPayT(z int) float64 { return BijPayT / (1 + 2*p.bijPts(z, "pts_caisse")) }

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepBijou(dt float64, active bool) {
	g := p.g
	stars, open := 0.0, 0
	robbed := p.robbed()
	p.stepBijTrain(dt)
	for z, bz := range p.Bij.Zones {
		if !p.BijZoneOpen(z) {
			continue
		}
		open++
		stars += float64(p.BijStars(z))
		p.bijSyncStaff(z)
		for _, s := range p.BijSmiths(z) {
			if robbed { // (des voleurs : chacun lève les bras où il est)
				s.A.Moving = false
				continue
			}
			p.bijSmithStep(s, dt)
		}
		for _, w := range bz.Workers {
			if robbed {
				w.A.Moving = false
				continue
			}
			p.bijWorkerStep(w, dt)
		}
		// un nouveau client (s'il y a des bijoux à lui montrer)
		bz.spawnT -= dt
		if robbed {
			bz.spawnT = math.Max(bz.spawnT, 1)
		}
		if bz.spawnT <= 0 {
			bz.spawnT = 6 + 8*p.rand()
			n := 0
			for _, c := range bz.Clients {
				if c.State != bcGone {
					n++
				}
			}
			if n < p.BijMaxClients(z) && p.BijHas(z, 0) {
				p.bijSpawn(z)
			}
		}
		for _, w := range bz.Staff {
			if robbed {
				w.A.Moving = false
				continue
			}
			p.bijSellerStep(w, dt)
		}
		for _, c := range bz.Clients {
			p.bijClientStep(c, dt)
		}
		alive := bz.Clients[:0]
		for _, c := range bz.Clients {
			if c.State != bcGone {
				alive = append(alive, c)
			}
		}
		bz.Clients = alive
	}
	if open > 0 {
		p.Rep = math.Max(1, stars/float64(open))
	}
	p.stepVehicles(dt)
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
}

// BijWorkerKey : l'embauche des ouvriers de l'arrière-boutique de la zone n° z.
func BijWorkerKey(z int) string { return "arriere_" + BijZones[z].ID }

// BijWorkers : les ouvriers de l'arrière-boutique de la zone.
func (p *Place) BijWorkers(z int) []*BijWorker { return p.Bij.Zones[z].Workers }

// bijSyncStaff : les vendeurs et les ouvriers embauchés arrivent.
func (p *Place) bijSyncStaff(z int) {
	g := p.g
	bz := p.Bij.Zones[z]
	n := min(g.Levels[p.key(teamKey(BijZones[z].ID))], BijVendCap)
	for len(bz.Staff) < n {
		i := len(bz.Staff)
		a := &Agent{Kind: WorkerAgent, Pos: BijRestAt(z, i), Face: V{0, 1}, Look: 9000 + z*100 + i*13, Team: BijZones[z].ID} // (9000 : au-dessus des bijoutiers, 7000 à 7833)
		bz.Staff = append(bz.Staff, &BijSeller{A: a, Z: z, I: i, K: -1})
		g.emit(Event{Kind: EvHire, Pos: a.Pos})
	}
	n = min(g.Levels[p.key(BijWorkerKey(z))], BijWorkCap)
	for len(bz.Workers) < n {
		i := len(bz.Workers)
		a := &Agent{Kind: WorkerAgent, Pos: BijWorkerRest(z, i), Face: V{0, 1}, Look: 20000 + z*50 + i*7, Team: BijZones[z].ID} // (20000 : les ouvriers, dessinés en tenue de travail)
		bz.Workers = append(bz.Workers, &BijWorker{A: a, Z: z, I: i, K: -1})
		g.emit(Event{Kind: EvHire, Pos: a.Pos})
	}
}

// bijMove : un employé avance sur son chemin (vrai : arrivé).
func (p *Place) bijMove(a *Agent, path *[]V, dt float64) bool {
	a.Moving = false
	for len(*path) > 0 {
		to := (*path)[0]
		v := to.Sub(a.Pos)
		if v.Len() < 2 {
			a.Pos = to
			*path = (*path)[1:]
			continue
		}
		step := p.bijWalk() * dt
		if step >= v.Len() {
			a.Pos = to
			*path = (*path)[1:]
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

// ---------------------------------------------------------------- les bijoutiers

func (p *Place) bijSmithStep(s *BijSmith, dt float64) {
	z, k := s.Z, s.K
	vit := p.BijVit(z, k)
	s.A.Pos, s.A.Moving = BijSeatAt(z, k), false // (il ne quitte plus son établi : les ouvriers le servent)
	s.A.Face = V{0, -1}
	if k >= 5 {
		s.A.Face = V{0, 1}
	}
	switch s.State {
	case 2: // (ancien état : il revenait de la réserve)
		s.State, s.T = 3, 0
	case 5:
		s.State = 0
	case 3: // fabrique
		s.T += dt
		if s.T >= p.BijCraftT(z, k) {
			p.g.made(vit.Item)
			s.A.Carry = []Item{vit.Item}
			s.State, s.taken = 4, false
		}
	}
}

// bijWorkerStep : un ouvrier de l'arrière-boutique.
func (p *Place) bijWorkerStep(w *BijWorker, dt float64) {
	z := w.Z
	bz := p.Bij.Zones[z]
	switch w.State {
	case 0: // libre : un bijou à porter, ou un bijoutier à servir ? sinon, à sa place
		if p.bijWorkerJob(w) {
			return
		}
		if !p.bijMove(w.A, &w.path, dt) {
			return
		}
		if w.A.Pos.Sub(BijWorkerRest(z, w.I)).Len() > 2 {
			w.path = bijRoute(z, w.A.Pos, BijWorkerRest(z, w.I))
			return
		}
		w.A.Face = V{0, 1}
	case 1: // vers la réserve
		if !p.bijMove(w.A, &w.path, dt) {
			return
		}
		s := bz.Smiths[w.K]
		if !p.bijEnough(z, w.K) { // (il n'y a plus de quoi faire ce bijou)
			s.State, w.State, w.K = 0, 0, -1
			return
		}
		// rentabilité (collège) : de temps en temps, rien n'est pris à la réserve
		save := p.rand() < RentSave(p.g.Levels[p.key("pts_"+BijZones[z].ID+"_rent")])
		w.A.Carry = nil
		for _, n := range BijNeeds(z, w.K) {
			if !save {
				p.bijPalletOf(z, n.It).Pile -= n.N
			}
			w.A.Carry = append(w.A.Carry, n.It)
		}
		w.State, w.path = 2, bijRoute(z, w.A.Pos, BijHandAt(z, w.K))
	case 2: // vers le bijoutier, avec ses matières
		if p.bijMove(w.A, &w.path, dt) {
			s := bz.Smiths[w.K]
			s.State, s.T = 3, 0
			w.A.Carry, w.State, w.K = nil, 0, -1
		}
	case 3: // vers le bijoutier, chercher son bijou
		if p.bijMove(w.A, &w.path, dt) {
			s := bz.Smiths[w.K]
			w.A.Carry = s.A.Carry
			s.A.Carry, s.State, s.taken = nil, 0, false
			w.State, w.path = 4, bijRoute(z, w.A.Pos, BijVitBack(z, w.K))
		}
	case 4: // vers la vitrine
		if p.bijMove(w.A, &w.path, dt) {
			vit := p.BijVit(z, w.K)
			vit.Stock = min(vit.StockMax, vit.Stock+1)
			w.A.Carry, w.State, w.K = nil, 0, -1
		}
	}
}

// bijWorkerJob : (ouvrier libre) un bijou fini à porter en vitrine d'abord, sinon un bijoutier qui attend de quoi
// travailler (s'il y a de la place dans sa vitrine pour ce qu'il fera) ; le plus proche. Faux : rien à faire.
func (p *Place) bijWorkerJob(w *BijWorker) bool {
	z := w.Z
	bz := p.Bij.Zones[z]
	best, bestD, kind := -1, math.Inf(1), 0
	for _, s := range p.BijSmiths(z) {
		d := w.A.Pos.Sub(BijSeatAt(z, s.K)).Len()
		switch {
		case s.State == 4 && !s.taken:
			if kind < 2 || d < bestD {
				best, bestD, kind = s.K, d, 2
			}
		case s.State == 0 && kind < 2 && d < bestD && p.bijEnough(z, s.K) && p.bijRoom(z, s.K):
			best, bestD, kind = s.K, d, 1
		}
	}
	if best < 0 {
		return false
	}
	s := bz.Smiths[best]
	w.K = best
	if kind == 2 {
		s.taken = true
		w.State, w.path = 3, bijRoute(z, w.A.Pos, BijHandAt(z, best))
	} else {
		s.State = 1
		w.State, w.path = 1, bijRoute(z, w.A.Pos, BijTakeAt(z))
	}
	return true
}

// bijRoom : la vitrine du bijou n° k a-t-elle encore de la place, en comptant ceux qu'on y porte ?
func (p *Place) bijRoom(z, k int) bool {
	n := p.BijVit(z, k).Stock
	for _, w := range p.Bij.Zones[z].Workers {
		if w.State == 4 && w.K == k {
			n++
		}
	}
	return n < BijVitMax
}

// bijEnough : la réserve a-t-elle de quoi faire le bijou n° k ?
func (p *Place) bijEnough(z, k int) bool {
	for _, n := range BijNeeds(z, k) {
		if st := p.bijPalletOf(z, n.It); st == nil || st.Pile < n.N {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- les clients

// bijSpawn : une voiture arrive au parking de la zone.
func (p *Place) bijSpawn(z int) *BijClient {
	bz := p.Bij.Zones[z]
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used && bijZoneAt(s.Pos.X) == z {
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
	entry := BijParkEntry(z) // (chaque zone a son entrée : on ne traverse plus tout le parking)
	if p.rng.Intn(2) == 0 {
		v.Pos, v.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		v.Pos, v.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	v.path = append(v.path, V{entry, BijLaneIn}, V{s.Pos.X, BijLaneIn}, s.Pos)
	v.Dir = v.path[0].Sub(v.Pos).Norm()
	p.Vehicles = append(p.Vehicles, v)
	bz.seq++
	c := &BijClient{Z: z, Pos: s.Pos, Face: V{0, -1}, Look: look, Woman: look%3 != 0, State: bcCar, veh: v, seq: bz.seq, chair: -1}
	bz.Clients = append(bz.Clients, c)
	return c
}

func (c *BijClient) walk(dt float64) bool {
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

// bijFreeChair : une chaise libre de la salle d'attente (-1 : aucune).
func (p *Place) bijFreeChair(z int) int {
	used := map[int]bool{}
	for _, c := range p.Bij.Zones[z].Clients {
		if c.chair >= 0 {
			used[c.chair] = true
		}
	}
	for k := 0; k < BijWaitN; k++ {
		if !used[k] {
			return k
		}
	}
	return -1
}

func (p *Place) bijClientStep(c *BijClient, dt float64) {
	switch c.State {
	case bcCar:
		if c.veh != nil && c.veh.State == 1 {
			c.State = bcWalk
			s := c.veh.spot
			dx := BijAisleX(c.Z)
			c.Pos = s.Pos
			c.path = []V{{s.Pos.X, bijWalkY}, {dx, bijWalkY}, {dx, ParkTop - 20}, {dx, BijBot + 60}, {dx, BijBot - 80}}
		}
	case bcWalk:
		if c.walk(dt) {
			c.chair = p.bijFreeChair(c.Z)
			if c.chair < 0 { // (plus de chaise : il repart)
				p.bijLeave(c)
				return
			}
			c.State = bcEnter
			c.path = []V{BijWaitAt(c.Z, c.chair)}
		}
	case bcEnter:
		if c.walk(dt) {
			c.State = bcWait
			c.Face = V{0, -1}
		}
	case bcWait:
		c.wait += dt
		if c.wait > BijPatience { // personne pour s'occuper de lui : il s'en va, fâché
			c.Angry = true
			p.bijStar(c.Z, -1)
			p.g.emit(Event{Kind: EvBijou, Pos: c.Pos.Add(V{Y: -90}), Amount: -1, Text: "attente", Place: p.ID})
			p.bijLeave(c)
		}
	case bcShop, bcPay:
		c.walk(dt) // (son vendeur le mène)
	case bcLeave:
		if c.walk(dt) {
			c.State = bcGone
			if c.veh != nil {
				p.depart(c.veh)
			}
		}
	}
}

// bijLeave : le client repart vers sa voiture.
func (p *Place) bijLeave(c *BijClient) {
	if w := c.vend; w != nil {
		w.Cl, c.vend = nil, nil
		p.bijFreeSeller(w)
	}
	c.chair = -1
	c.State = bcLeave
	dx := BijAisleX(c.Z)
	var path []V
	if c.Pos.Y < bijCorr3 {
		path = bijRoute(c.Z, c.Pos, V{dx, bijCorr3 + 40})
	}
	path = append(path, V{dx, BijBot - 80}, V{dx, BijBot + 60}, V{dx, ParkTop - 20})
	if c.veh != nil {
		s := c.veh.spot
		path = append(path, V{dx, bijWalkY}, V{s.Pos.X, bijWalkY}, s.Pos)
	}
	c.path = path
}

// bijDepart : la voiture repart par la voie du haut, vers la sortie de sa zone.
func (p *Place) bijDepart(v *Vehicle) {
	v.State, v.Rider = 2, true
	exit := BijParkExit(bijZoneAt(v.spot.Pos.X))
	v.path = []V{{v.spot.Pos.X, BijLaneOut}, {exit, BijLaneOut}}
	if p.rng.Intn(2) == 0 {
		v.path = append(v.path, V{exit, laneE}, V{p.W + 300, laneE})
	} else {
		v.path = append(v.path, V{exit, laneW}, V{-300, laneW})
	}
	v.cust = nil
}

// ---------------------------------------------------------------- les vendeurs

func (p *Place) bijFreeSeller(w *BijSeller) {
	w.State, w.Cl, w.K, w.T = 0, nil, -1, 0
	w.path = bijRoute(w.Z, w.A.Pos, BijRestAt(w.Z, w.I))
}

// bijNextVit : la prochaine vitrine à présenter (après k) : un bijou embauché, pas vide (-1 : fini).
func (p *Place) bijNextVit(z, k int) int {
	for j := k + 1; j < len(BijKinds); j++ {
		if p.BijHas(z, j) && p.BijVit(z, j).Stock > 0 {
			return j
		}
	}
	return -1
}

func (p *Place) bijSellerStep(w *BijSeller, dt float64) {
	z := w.Z
	c := w.Cl
	if w.State != 0 && (c == nil || c.State == bcGone || c.State == bcLeave) {
		p.bijFreeSeller(w)
		return
	}
	switch w.State {
	case 0: // libre : le client qui attend depuis le plus longtemps
		p.bijMove(w.A, &w.path, dt)
		if !w.A.Moving {
			w.A.Face = V{0, 1}
		}
		var best *BijClient
		for _, o := range p.Bij.Zones[z].Clients {
			if o.State == bcWait && o.vend == nil && (best == nil || o.seq < best.seq) {
				best = o
			}
		}
		if best == nil || p.bijNextVit(z, -1) < 0 { // (rien en vitrine : le client attend)
			return
		}
		w.Cl, best.vend = best, w
		best.State, best.chair = bcShop, -1
		p.bijGoVit(w, -1)
	case 1: // vers la vitrine (avec son client)
		if !p.bijMove(w.A, &w.path, dt) || !c.Arrived() {
			return
		}
		w.State, w.T = 2, 0
		w.A.Face, c.Face = V{0, 1}, V{0, -1}
	case 2: // il présente le bijou
		w.T += dt
		if w.T < BijShow {
			return
		}
		vit := p.BijVit(z, w.K)
		if vit.Stock == 0 {
		}
		if vit.Stock > 0 && p.rand() < p.BijChance(z) {
			vit.Stock--
			c.Got = append(c.Got, vit.Item)
			c.Bill += Items[vit.Item].Price
			p.g.emit(Event{Kind: EvBijou, Pos: c.Pos.Add(V{Y: -90}), It: vit.Item, Text: "achat", Place: p.ID})
		}
		if len(c.Got) < 10 && p.bijNextVit(z, w.K) >= 0 {
			p.bijGoVit(w, w.K)
			return
		}
		p.bijEndShop(w)
	case 3: // vers la caisse
		if !p.bijMove(w.A, &w.path, dt) || !c.Arrived() {
			return
		}
		w.State, w.T = 4, 0
		w.A.Face, c.Face = V{0, 1}, V{0, -1}
	case 4: // il encaisse
		w.T += dt
		if w.T < p.BijPayT(z) {
			return
		}
		g := p.g
		g.earn(c.Bill*g.priceMult(p)*p.SellMult, BijRegBody(z).C(), p.ID)
		p.Served++
		p.bijStar(z, 1)
		g.emit(Event{Kind: EvBijou, Pos: c.Pos.Add(V{Y: -90}), Amount: 1, Text: "vendu", Place: p.ID})
		p.bijLeave(c)
	}
}

// bijGoVit : le vendeur et son client vont à la vitrine suivante (après k).
func (p *Place) bijGoVit(w *BijSeller, k int) {
	z, c := w.Z, w.Cl
	j := p.bijNextVit(z, k)
	if j < 0 { // (plus rien en vitrine)
		p.bijEndShop(w)
		return
	}
	w.State, w.K = 1, j
	w.path = bijRoute(z, w.A.Pos, BijVitBack(z, j))
	c.path = bijRoute(z, c.Pos, BijVitFront(z, j))
}

// bijEndShop : toutes les vitrines vues : à la caisse s'il a choisi quelque chose, sinon il repart.
func (p *Place) bijEndShop(w *BijSeller) {
	z, c := w.Z, w.Cl
	if len(c.Got) == 0 { // rien ne lui plaît : il s'en va, la zone perd une étoile
		p.bijStar(z, -1)
		p.g.emit(Event{Kind: EvBijou, Pos: c.Pos.Add(V{Y: -90}), Amount: -1, Text: "rien", Place: p.ID})
		p.bijLeave(c)
		return
	}
	// à la caisse de la zone (le client contourne le comptoir)
	w.State = 3
	w.path = bijRoute(z, w.A.Pos, BijRegBack(z))
	c.State = bcPay
	c.path = append(bijRoute(z, c.Pos, bijRegApproach(z)), BijRegFront(z))
}

// ShowProg : (dessin) où en est la présentation du bijou (0 à 1 ; -1 : il ne présente rien).
func (w *BijSeller) ShowProg() float64 {
	switch w.State {
	case 2:
		return math.Min(1, w.T/BijShow)
	}
	return -1
}

// Paying : (dessin) il encaisse.
func (w *BijSeller) Paying() bool { return w.State == 4 }

// bijSpotVisible : les cases d'embauche des vendeurs (zone achetée, tant qu'il en manque).
func (p *Place) bijSpotVisible(sp *Spot) bool {
	for z, zd := range BijZones {
		if sp.ID == teamKey(zd.ID) || sp.ID == BijWorkerKey(z) {
			u := p.SpotUpgrade(sp)
			return p.BijZoneOpen(z) && p.BijHas(z, 0) && u != nil && p.g.Levels[u.Key] < u.Max
		}
	}
	return false
}

// BijVenteMax : les points du lycée d'une zone (10 % + 90 points : le client achète tout).
const BijVenteMax = 90

// bijPointKinds : au primaire, la caisse de chaque zone et l'arrière-boutique ; au collège, les bijoutiers de chaque zone (vitesse, rentabilité) ; au lycée, les
// vendeurs de chaque zone.
func (p *Place) bijPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	for _, zd := range BijZones {
		add("pts_caisse_"+zd.ID, "ouvrier", zd.Name, "Caisse", "Les vendeurs encaissent plus vite à la caisse de la zone (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	}
	add("pts_arriere", "ouvrier", "Arrière-boutique", "Vitesse de marche", "Ouvriers et vendeurs marchent plus vite, dans toute la bijouterie (+1 % par point).", pctVal)
	// (12/12 : le train des bijoux part de la mine : ses points sont ceux des trains, à la mine — migr.trainpts)
	for _, zd := range BijZones {
		add("pts_"+zd.ID+"_vit", "marketing", zd.Name, "Bijoutiers : vitesse", "Les bijoutiers de la zone fabriquent plus vite (+1 % par point).", pctVal)
	}
	for _, zd := range BijZones {
		add("pts_"+zd.ID+"_rent", "marketing", zd.Name, "Bijoutiers : rentabilité", "Chaque bijou peut être gratuit : rien n'est pris à la réserve.", rentVal)
	}
	for _, zd := range BijZones {
		add("pts_vente_"+zd.ID, "comptable", zd.Name, "Vendeurs", "Chaque bijou présenté a plus de chances d'être acheté (+1 % par point ; 10 % au départ).", pctVal)
	}
}

// BijPointZone : la zone d'un point d'école de la bijouterie (sa clé finit par l'id de la zone, ou le contient :
// pts_<zone>_vit) ; -1 : toute la bijouterie.
func BijPointZone(key string) int {
	for z, zd := range BijZones {
		if strings.HasSuffix(key, "_"+zd.ID) || strings.HasPrefix(key, "pts_"+zd.ID+"_") {
			return z
		}
	}
	return -1
}

// BijShowcase : (captures) une bijouterie toute équipée, avec une mine qui la fournit
// (mode 2 : tout juste achetée).
func (g *Game) BijShowcase(mode int) {
	p := g.Place("bijouterie")
	p.Owned = true
	if mode == 2 {
		return
	}
	g.MineShowcase(1)
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	for z := range BijZones {
		g.Levels[p.key("etoiles_"+BijZones[z].ID)] = 3
	}
	mine := g.Place("mine")
	for i := 0; i < 30*60*12; i++ {
		mine.step(1.0/30, false)
		p.step(1.0/30, false)
	}
}
