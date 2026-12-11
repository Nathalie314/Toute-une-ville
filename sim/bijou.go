package sim

import (
	"math"
	"math/rand"
	"strings"
)

// LA BIJOUTERIE (22e lieu de la carte, après la mine ; demande du 11/12).
//
// Cinq zones côte à côte, une par matière : l'or, le jade, l'émeraude, le rubis, le diamant.
// Seule la zone de l'or est ouverte à l'achat de la bijouterie, et vide ; les autres s'achètent
// l'une après l'autre. Chaque zone a :
//   - en haut, son arrière-boutique (l'atelier) : dix établis, un par bijou, et la réserve (une
//     palette de lingots d'or et, sauf dans la zone de l'or, une palette de sa pierre) ;
//   - en bas, la boutique : dix vitrines (une par bijou), une caisse, une salle d'attente ;
//   - son parking, devant sa porte.
//
// Les dix bijoux d'une zone (bague, boucles d'oreilles, pendentif, bracelet, chaîne de cheville,
// broche, collier, montre, diadème, parure) s'ouvrent un par un : acheter le bijoutier d'un bijou
// installe son établi et sa vitrine. Le bijoutier prend à la réserve l'or (et les pierres) qu'il
// lui faut, fabrique le bijou à son établi, puis va le poser dans sa vitrine (5 au plus).
//
// Les lingots d'or et les pierres pures viennent de l'entrepôt de la mine, par camion.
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
	Gem      Item    // la pierre de la zone (-1 : la zone de l'or)
	Adj      string  // le nom des bijoux de la zone (« en or », « jade »…)
	Cost     float64 // coefficient des prix de la zone (achats)
	Locked   string  // tant que la zone d'avant n'est pas achetée
}

var BijZones = []BijZoneDef{
	{ID: "or", Name: "Or", Gem: -1, Adj: "en or", Cost: 1},
	{ID: "jade", Name: "Jade", Gem: Jade, Adj: "jade", Cost: 2.5},
	{ID: "emeraude", Name: "Émeraude", Gem: Emeraude, Adj: "émeraude", Cost: 6, Locked: "D'abord la zone du jade"},
	{ID: "rubis", Name: "Rubis", Gem: Rubis, Adj: "rubis", Cost: 15, Locked: "D'abord la zone des émeraudes"},
	{ID: "diamant", Name: "Diamant", Gem: Diamant, Adj: "diamant", Cost: 40, Locked: "D'abord la zone des rubis"},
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
func BijItem(z, k int) Item { return BijFirst + Item(z*len(BijKinds)+k) }

// BijGold, BijGems : ce que demande le bijou n° k de la zone z (la zone de l'or : pas de pierre).
func BijGold(k int) int { return BijKinds[k].Gold }
func BijGems(z, k int) int {
	if BijZones[z].Gem < 0 {
		return 0
	}
	return BijKinds[k].Gems
}

// bijMarkup : le prix d'un bijou, par rapport à ce qu'il contient (plus pour les beaux bijoux).
func bijMarkup(k int) float64 { return 3 * (1 + 0.06*float64(k)) }

func init() {
	for z, zd := range BijZones {
		for k, kd := range BijKinds {
			// (mineItems et non Items : l'init de mine.go passe après celui-ci)
			mat := float64(kd.Gold) * mineItems[LingotOr].Price
			if zd.Gem >= 0 {
				mat += float64(kd.Gems) * mineItems[zd.Gem].Price
			}
			Items[BijItem(z, k)] = ItemInfo{kd.Name + " " + zd.Adj, math.Round(mat * bijMarkup(k))}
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
	BijWaitN    = 6      // chaises de la salle d'attente (6 clients au plus)
	BijShow     = 4.0    // secondes pour présenter un bijou
	BijPatience = 180.0  // attente au-delà de laquelle un client s'en va
	BijPayT     = 5.0    // l'encaissement, au départ
	bijCorrAt   = -100.0 // le couloir de l'arrière-boutique (entre les deux rangées d'établis)
	bijCorr1    = 270.0  // derrière les vitrines du haut
	bijCorr2    = 540.0  // entre les deux rangées de vitrines
	bijCorr3    = 820.0  // sous les vitrines du bas
)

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

// BijPallet : la palette d'or (gem faux) ou de pierres de la réserve de la zone.
func BijPallet(z int, gem bool) Rect {
	if gem {
		return Rect{BijZoneX(z) + 1480, -60, 240, 150}
	}
	return Rect{BijZoneX(z) + 1480, -320, 240, 150}
}

// BijTakeAt : où le bijoutier se sert à la réserve (entre les deux palettes).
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
	Zones  [5]*BijZone
	truckT float64 // le prochain camion de la mine
	Truck  float64 // (dessin) depuis combien de temps le dernier camion est arrivé
}

// BijZone : une zone (ses bijoutiers, ses vendeurs, ses clients).
type BijZone struct {
	Idx     int
	Smiths  [10]*BijSmith
	Vit     [10]*Station
	Gold    *Station // la palette d'or de la réserve
	Gem     *Station // la palette de pierres (nil : la zone de l'or)
	Reg     *Station
	Staff   []*BijSeller
	Clients []*BijClient
	spawnT  float64
	seq     int
}

// BijSmith : le bijoutier d'un bijou (il vient avec son établi et sa vitrine).
type BijSmith struct {
	A     *Agent
	Z, K  int
	State int // 0 à son établi, 1 vers la réserve, 2 retour, 3 fabrique, 4 vers la vitrine, 5 retour
	T     float64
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
	p := &Place{ID: "bijouterie", Name: "La bijouterie", W: W, H: ParkH, Top: -1250, g: g, rng: rand.New(rand.NewSource(223)),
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
		bz.Gold = &Station{ID: "reserve_or_" + zd.ID, Name: Items[LingotOr].Name, Kind: Pallet, Item: LingotOr, Unlock: zu, Built: built,
			Body: BijPallet(z, false), Zone: off, PileMax: 40}
		p.Stations = append(p.Stations, bz.Reg, bz.Gold)
		if zd.Gem >= 0 {
			bz.Gem = &Station{ID: "reserve_" + zd.ID, Name: Items[zd.Gem].Name, Kind: Pallet, Item: zd.Gem, Unlock: zu, Built: built,
				Body: BijPallet(z, true), Zone: off, PileMax: 40}
			p.Stations = append(p.Stations, bz.Gem)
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
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: Items[it].Name, Cost: bijSmithCost * math.Pow(1.5, float64(kk)) * zd.Cost,
				Zone: Rect{db.X - 10, ty, 180, 130}, Secret: true,
				Requires: func() bool { return zoneOpen() && (prev == "" || p.unlockDone(prev)) },
				Hint:     "Un bijoutier et son établi : il fabrique ce bijou avec l'or et les pierres de la réserve, puis le pose dans sa vitrine."})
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
	}
	// le parking : sous la route, une partie devant chaque zone (on traverse en face de sa porte)
	p.parkHalf = W/2 - 60
	for z := range BijZones {
		zx := BijZoneX(z)
		for x := zx + 120; x <= zx+BijZW-100; x += 80 {
			if math.Abs(x-BijAisleX(z)) < 90 {
				continue
			}
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}}, &PSpot{Pos: V{x, ParkRow2}})
		}
	}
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

// BijVit : la vitrine du bijou n° k ; BijReserve : les palettes de la réserve (pierres : nil dans la zone de l'or).
func (p *Place) BijVit(z, k int) *Station { return p.Bij.Zones[z].Vit[k] }
func (p *Place) BijReserve(z int) (gold, gem *Station) {
	return p.Bij.Zones[z].Gold, p.Bij.Zones[z].Gem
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
	p.bijTruck(dt)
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

// bijTruck : le camion de la mine apporte l'or et les pierres de son entrepôt aux réserves
// (la moins remplie d'abord).
func (p *Place) bijTruck(dt float64) {
	g := p.g
	b := p.Bij
	b.Truck += dt
	mine := g.Place("mine")
	if mine == nil || !mine.Owned || g.TheftAt(p.ID) != nil {
		return
	}
	b.truckT += dt * g.boostF("garage", "")
	if b.truckT < BijTruckEvery(g) {
		return
	}
	b.truckT = 0
	capa := TruckCap(g.Levels[p.key("pts_cam_cap")])
	moved := 0
	for moved < capa {
		any := false
		for i := range MineOres {
			o := &MineOres[i]
			if o.Out != LingotOr && o.Kind != mineGem {
				continue
			}
			sto := mine.Station(MineStoreID(i))
			if sto == nil || !sto.Built || sto.Stock == 0 || moved >= capa {
				continue
			}
			var best *Station
			for z, bz := range b.Zones {
				if !p.BijZoneOpen(z) {
					continue
				}
				for _, pal := range []*Station{bz.Gold, bz.Gem} {
					if pal != nil && pal.Item == o.Out && pal.Pile < pal.PileMax && (best == nil || pal.Pile < best.Pile) {
						best = pal
					}
				}
			}
			if best != nil {
				sto.Stock--
				best.Pile++
				moved++
				any = true
			}
		}
		if !any {
			break
		}
	}
	if moved > 0 {
		b.Truck = 0
		g.Stats.Delivered += moved
		g.emit(Event{Kind: EvTruck, Amount: float64(moved), Text: p.ID})
	}
}

// BijTruckEvery : secondes entre deux camions de la mine (les mécaniciens de la bijouterie).
func BijTruckEvery(g *Game) float64 { return TruckInterval(g.Levels["bijouterie.pts_cam_vit"]) }

// BijTruckLeft : secondes avant le prochain camion de la mine.
func (p *Place) BijTruckLeft() float64 { return math.Max(0, BijTruckEvery(p.g)-p.Bij.truckT) }

// bijSyncStaff : les vendeurs embauchés arrivent.
func (p *Place) bijSyncStaff(z int) {
	g := p.g
	bz := p.Bij.Zones[z]
	n := min(g.Levels[p.key(teamKey(BijZones[z].ID))], BijVendCap)
	for len(bz.Staff) < n {
		i := len(bz.Staff)
		a := &Agent{Kind: WorkerAgent, Pos: BijRestAt(z, i), Face: V{0, 1}, Look: 7500 + z*100 + i*13, Team: BijZones[z].ID}
		bz.Staff = append(bz.Staff, &BijSeller{A: a, Z: z, I: i, K: -1})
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
	gold, gem := p.BijReserve(z)
	seat := BijSeatAt(z, k)
	switch s.State {
	case 0: // à son établi : de quoi faire un bijou, et de la place dans la vitrine ?
		s.A.Face = V{0, -1}
		if k >= 5 {
			s.A.Face = V{0, 1}
		}
		s.A.Moving = false
		if vit.Stock < vit.StockMax && p.bijEnough(z, k) {
			s.State, s.path = 1, bijRoute(z, s.A.Pos, BijTakeAt(z))
		}
	case 1: // vers la réserve
		if !p.bijMove(s.A, &s.path, dt) {
			return
		}
		if !p.bijEnough(z, k) { // (un autre a été plus rapide)
			s.State, s.path = 5, bijRoute(z, s.A.Pos, seat)
			return
		}
		// rentabilité (collège) : de temps en temps, rien n'est pris à la réserve
		if p.rand() >= RentSave(p.g.Levels[p.key("pts_"+BijZones[z].ID+"_rent")]) {
			gold.Pile -= BijGold(k)
			if n := BijGems(z, k); n > 0 {
				gem.Pile -= n
			}
		}
		s.A.Carry = []Item{LingotOr}
		if gem != nil && BijGems(z, k) > 0 {
			s.A.Carry = append(s.A.Carry, gem.Item)
		}
		s.State, s.path = 2, bijRoute(z, s.A.Pos, seat)
	case 2: // retour à l'établi
		if p.bijMove(s.A, &s.path, dt) {
			s.State, s.T = 3, 0
			s.A.Carry = nil
		}
	case 3: // fabrique
		s.T += dt
		if s.T >= p.BijCraftT(z, k) {
			p.g.made(vit.Item)
			s.A.Carry = []Item{vit.Item}
			s.State, s.path = 4, bijRoute(z, s.A.Pos, BijVitBack(z, k))
		}
	case 4: // vers la vitrine
		if p.bijMove(s.A, &s.path, dt) {
			vit.Stock = min(vit.StockMax, vit.Stock+1)
			s.A.Carry = nil
			s.State, s.path = 5, bijRoute(z, s.A.Pos, seat)
		}
	case 5: // retour à l'établi
		if p.bijMove(s.A, &s.path, dt) {
			s.State = 0
		}
	}
}

// bijEnough : la réserve a-t-elle de quoi faire le bijou n° k ?
func (p *Place) bijEnough(z, k int) bool {
	gold, gem := p.BijReserve(z)
	if gold.Pile < BijGold(k) {
		return false
	}
	n := BijGems(z, k)
	return n == 0 || (gem != nil && gem.Pile >= n)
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
	entry := p.ParkEntry()
	if s.Pos.X > p.W/2 { // (on entre par le bout le plus proche : moins de route dans le parking)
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
			c.path = []V{{s.Pos.X, ParkAisle - 30}, {dx, ParkAisle - 30}, {dx, ParkTop - 20}, {dx, BijBot + 60}, {dx, BijBot - 80}}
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
		path = append(path, V{dx, ParkAisle - 30}, V{s.Pos.X, ParkAisle - 30}, s.Pos)
	}
	c.path = path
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
		if sp.ID == teamKey(zd.ID) {
			u := p.SpotUpgrade(sp)
			return p.BijZoneOpen(z) && p.BijHas(z, 0) && u != nil && p.g.Levels[u.Key] < u.Max
		}
	}
	return false
}

// BijVenteMax : les points du lycée d'une zone (10 % + 90 points : le client achète tout).
const BijVenteMax = 90

// bijPointKinds : au primaire, la caisse de chaque zone, l'arrière-boutique et les camions de la
// mine ; au collège, les bijoutiers de chaque zone (vitesse, rentabilité) ; au lycée, les
// vendeurs de chaque zone.
func (p *Place) bijPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	for _, zd := range BijZones {
		add("pts_caisse_"+zd.ID, "ouvrier", zd.Name, "Caisse", "Les vendeurs encaissent plus vite à la caisse de la zone (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	}
	add("pts_arriere", "ouvrier", "Arrière-boutique", "Vitesse de marche", "Bijoutiers et vendeurs marchent plus vite, dans toute la bijouterie (+1 % par point).", pctVal)
	add("pts_cam_vit", "ouvrier", "Mécaniciens", "Camions : départs", "Les camions de la mine partent plus souvent (+1 % par point).", pctVal)
	add("pts_cam_cap", "ouvrier", "Mécaniciens", "Camions : charge", "+2 produits par voyage par point.", func(n int) string { return "+" + itoa(2*n) })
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
