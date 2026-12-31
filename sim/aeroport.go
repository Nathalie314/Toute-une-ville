package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// L'AÉROPORT (30/12, le dernier lieu de la rangée du haut ; ses choix : « Un lieu comme le parc aquatique qui ne
// demande rien. Par contre, incendie et voleurs. », « Drugstore fourni », les passagers qui tentent de passer des
// choses « mais pas des terroristes non plus. Cela doit rester un jeu bon enfant. », « Super les cars »).
//
// Un terminal vu de dessus. En bas, l'entrée : la navette dépose les passagers devant la porte. Le hall : six
// comptoirs d'enregistrement (on y paie son billet, on y laisse sa valise ; un agent chacun, le joueur peut tenir
// le premier). Au milieu, le mur de la sûreté et ses cinq portiques (un agent chacun) : de temps en temps, un
// passager tente de passer quelque chose d'amusant (une meule de fromage, un pot de miel géant…) ; c'est saisi, il
// paie une amende et repart, penaud. En haut, la salle d'embarquement : six portes (un agent chacune), leurs
// sièges, et à droite le drugstore (huit rayons, une caisse), fourni par la camionnette de l'aéroport qui achète
// ses produits aux commerces de la ville (comme l'hôtel). Derrière le mur du haut, les avions : chacun atterrit,
// se gare à sa porte, débarque ses passagers (des touristes : si l'hôtel est ouvert, une partie y va), embarque
// les siens, repousse, roule et décolle. Un avion plus grand (par porte) emmène plus de monde.
//
// Les voleurs (les caisses de l'enregistrement et du drugstore) et l'incendie (le kérosène : une zone chaude par
// porte) ; pas de commandes ; il n'est ouvert que quand tu joues.

const (
	AirDesks   = 6 // les comptoirs d'enregistrement
	AirScans   = 5 // les portiques de la sûreté
	AirGates   = 6 // les portes d'embarquement
	AirShelves = 8 // les rayons du drugstore
	AirPlaneLv = 4 // un avion plus grand : 4 fois (20, 40, 60, 80, 100 places)
	AirSeats   = 16

	AirW     = 5400.0
	AirTop   = -3000.0
	AirX0    = 150.0
	AirX1    = AirW - 150
	AirY0    = -400.0 // le mur du haut du terminal (les portes)
	AirY1    = 1500.0 // le mur du bas (l'entrée)
	AirSecY  = 520.0  // le mur de la sûreté
	AirDeskY = 860.0  // les comptoirs
	AirDoorX = 2740.0 // la porte d'entrée
	AirExitX = 1530.0 // la sortie des arrivées (dans le mur de la sûreté)
	AirRwY   = -2300.0
	AirRwH   = 260.0
	AirTwY   = -1880.0
	AirParkY = -660.0 // le nez d'un avion garé
	AirShopX = 4660.0 // le drugstore

	AirWalk     = 290.0
	AirCheckT   = 1.5  // l'enregistrement
	AirScanT    = 1.2  // le portique
	AirCaughtT  = 7.0  // une saisie
	AirBoardT   = 0.6  // la carte d'embarquement
	AirPayT     = 0.8  // la caisse du drugstore
	AirSmugP    = 0.06 // un passager sur 16 tente de passer quelque chose
	AirAwayT    = 40.0 // un avion en voyage
	AirInT      = 14.0 // atterrir et rouler jusqu'à la porte
	AirUnloadT  = 6.0
	AirBoardMax = 50.0 // il part au plus tard (s'il a au moins un passager)
	AirOutT     = 16.0 // repousser, rouler, décoller
	AirBusEvery = 5.0  // la navette
	AirShopP    = 0.45 // passe au drugstore
	AirStockMin = 10   // par rayon, +5 par niveau de réserve
	AirSupplyT  = 4.0
	AirShopMult = 3.0 // le drugstore revend 3 fois ce qu'il achète
	AirFineMult = 2.0 // l'amende : deux billets
	AirTicket   = 0.85e11
)

// AirShop : les produits du drugstore (un rayon chacun, dans l'ordre d'achat), tous fabriqués en ville.
var AirShop = []Item{Magazine, CGMenthe, BonbonMiel, JouetBois, Truffes, ParfClairbourg, LivreRelie, Whisky}

// AirSmuggle : ce que les passagers tentent de passer (bon enfant : de la nourriture, trop de tout).
var AirSmuggle = []Item{Fromage, Miel, Saucisse, ConfFraise, Croissant, Whisky, Truffes, Pomme}

// AirSmugNames : la phrase du portique.
var AirSmugNames = map[Item]string{Fromage: "Une meule de fromage entière !", Miel: "Un pot de miel géant !",
	Saucisse: "Trois kilos de saucisses !", ConfFraise: "Douze pots de confiture !", Croissant: "Quarante croissants !",
	Whisky: "Six bouteilles de whisky !", Truffes: "Deux kilos de chocolats !", Pomme: "Un cageot de pommes !"}

// ---------------------------------------------------------------- géométrie

func AirDeskX(k int) float64 {
	if k < 3 {
		return 450 + float64(k)*330
	}
	return 3920 + float64(k-3)*330
}
func AirDesk(k int) Rect     { return Rect{AirDeskX(k) - 100, AirDeskY, 200, 70} }
func AirDeskBack(k int) V    { return V{AirDeskX(k), AirDeskY - 40} }
func AirDeskFront(k int) V   { return V{AirDeskX(k), AirDeskY + 130} }
func AirDeskQ(k, i int) V    { return V{AirDeskX(k), AirDeskY + 190 + float64(i)*56} }
func AirScanX(k int) float64 { return 1950 + float64(k)*400 }
func AirScan(k int) Rect     { return Rect{AirScanX(k) - 50, AirSecY - 40, 100, 80} }
func AirScanAgent(k int) V   { return V{AirScanX(k) + 110, AirSecY + 70} }
func AirScanQ(k, i int) V    { return V{AirScanX(k), AirSecY + 110 + float64(i)*56} }
func AirGateX(k int) float64 { return 650 + float64(k)*740 }
func AirGateDoor(k int) V    { return V{AirGateX(k), AirY0 + 10} }
func AirGateDesk(k int) Rect { return Rect{AirGateX(k) + 70, AirY0 + 90, 170, 60} }
func AirGateBack(k int) V    { return V{AirGateX(k) + 155, AirY0 + 55} }
func AirGateQ(k, i int) V    { return V{AirGateX(k) + 155, AirY0 + 230 + float64(i)*52} }
func AirSeat(k, i int) V {
	return V{AirGateX(k) - 330 + float64(i%4)*90, AirY0 + 230 + float64(i/4)*105}
}
func AirShelf(i int) Rect {
	return Rect{AirShopX + 60 + float64(i%2)*270, AirY0 + 110 + float64(i/2)*140, 200, 64}
}
func AirShelfAt(i int) V  { r := AirShelf(i); return V{r.C().X, r.Y + r.H + 50} }
func AirReg() Rect        { return Rect{AirShopX + 200, AirY0 + 720, 220, 56} }
func AirRegBack() V       { return V{AirShopX + 310, AirY0 + 690} }
func AirRegFront(i int) V { return V{AirShopX + 310 - float64(i)*56, AirY0 + 840} }
func AirBusStop() float64 { return AirDoorX + 420 }
func AirCurb(i int) V     { return V{AirBusStop() - 220 + float64(i%10)*48, roadY - 70 - float64(i/10)*40} }

// AirClaim : le tapis de retrait des bagages (30/12, remarque d'un testeur : offert et décoratif), dans le hall après
// la sortie des arrivées ; AirClaimR : ses demi-axes.
func AirClaim() V { return V{AirExitX, 1060} }

const AirClaimRX, AirClaimRY = 190.0, 110.0

// airClaimSpot : où un passager attend sa valise (autour du tapis).
func (p *Place) airClaimSpot() V {
	a := math.Pi * (-0.1 + 1.2*p.rand()) // (du côté bas et sur les côtés : la sortie est en bas)
	c := AirClaim()
	return V{c.X + (AirClaimRX+50)*math.Cos(a), c.Y + (AirClaimRY+50)*math.Sin(a)}
}

func AirPlaneSpot(k int) Rect { return Rect{AirGateX(k) - 330, AirY0 + 600, 160, 120} } // (la case d'un avion plus grand)

// ---------------------------------------------------------------- l'état

// Airport : les passagers, les avions, la navette.
type Airport struct {
	Pax    []*AirPax
	Planes [AirGates]*AirPlane
	Bus    AirBus
	Van    float64 // (dessin) la camionnette est là
	vanT   float64
	deskQ  [AirDesks][]*AirPax
	scanQ  [AirScans][]*AirPax
	gateQ  [AirGates][]*AirPax
	payQ   []*AirPax
	seat   [AirGates][AirSeats]*AirPax
	Desk   [AirDesks]float64      // (dessin) un comptoir travaille : sa valise part sur le tapis
	Belt   []AirBag               // les valises sur le tapis
	Breaks []*AirBreak            // les pannes en cours (aeroport_fix.go)
	Fixers []*AqFixer             // les réparateurs
	Fret   [FretPlanes]*FretPlane // les avions de fret (aeroport_fret.go)
}

// AirBag : une valise sur le tapis des bagages (X : où elle en est).
type AirBag struct {
	X float64
	C uint32
}

// états d'un passager
const (
	apBus    = iota // dans la navette
	apIn            // il entre et va au comptoir
	apDesk          // dans la file du comptoir
	apToScan        // vers la sûreté
	apScan          // dans la file du portique
	apCaught        // une saisie : il attend, penaud
	apShop          // au drugstore : vers un rayon
	apPay           // dans la file de la caisse
	apToSeat        // vers sa porte
	apSeat          // assis (ou debout) près de sa porte
	apBoard         // dans la file d'embarquement
	apOut           // il sort (arrivée, ou fuite) : vers le trottoir
	apCurb          // il attend la navette
	apGone
	apClaim // (30/12) une arrivée : au tapis des bagages, il attend sa valise (après apGone : les sauvegardes d'avant gardent leurs numéros)
)

// AirPax : un passager.
type AirPax struct {
	A       *Agent
	Woman   bool
	Bag     uint32 // la couleur de sa valise (0 : déposée)
	State   int
	T       float64
	Desk    int
	Scan    int
	Gate    int
	Seat    int
	Smug    Item // ce qu'il a tenté de passer (saisi)
	Caught  bool
	Arrival bool // il arrive (il débarque d'un avion)
	Flee    bool
	Want    []int // les rayons du drugstore
	Got     []Item
	path    []V
	wait    float64
}

func (c *AirPax) Visible() bool { return c.State != apBus && c.State != apGone }

// Sitting : assis sur un siège de sa porte.
func (c *AirPax) Sitting() bool { return c.State == apSeat && c.Seat >= 0 && !c.A.Moving }

// Shown : ce qu'il montre au-dessus de lui (la saisie).
func (c *AirPax) Shown() Item {
	if c.State == apCaught {
		return c.Smug
	}
	return -1
}

// états d'un avion
const (
	plAway = iota
	plIn
	plUnload
	plBoard
	plOut
)

// AirPlane : l'avion d'une porte.
type AirPlane struct {
	State   int
	T       float64 // le temps dans l'état
	Cap     int
	Boarded int
	Look    int
}

// Prog : l'avancement dans l'état (0 à 1).
func (pl *AirPlane) Prog() float64 {
	d := 1.0
	switch pl.State {
	case plIn:
		d = AirInT
	case plOut:
		d = AirOutT
	case plUnload:
		d = AirUnloadT
	}
	return math.Max(0, math.Min(1, pl.T/d))
}

// AirBus : la navette (State 0 : partie ; 1 : elle arrive ; 2 : à l'arrêt ; 3 : elle repart).
type AirBus struct {
	State int
	X     float64
	T     float64
}

// ---------------------------------------------------------------- les achats

func AirDeskID(k int) string  { return "comptoir_" + itoa(k+1) }
func AirScanID(k int) string  { return "portique_" + itoa(k+1) }
func AirGateID(k int) string  { return "porte_" + itoa(k+1) }
func AirShelfID(i int) string { return "rayon_" + itoa(i+1) }

func (p *Place) AirHasDesk(k int) bool  { return p.unlockDone(AirDeskID(k)) }
func (p *Place) AirHasScan(k int) bool  { return p.unlockDone(AirScanID(k)) }
func (p *Place) AirHasGate(k int) bool  { return p.unlockDone(AirGateID(k)) }
func (p *Place) AirHasShelf(i int) bool { return p.unlockDone(AirShelfID(i)) }
func (p *Place) AirHasReg() bool        { return p.unlockDone("caisse_drug") }

func (p *Place) airLv(id string) int { return p.g.Levels[p.key(id)] }

// les employés (un par comptoir, portique, porte ; la vendeuse du drugstore)
func (p *Place) AirDeskHired(k int) bool { return p.airLv("agents_enreg") > k }
func (p *Place) AirScanHired(k int) bool { return p.airLv("agents_surete") > k }
func (p *Place) AirGateHired(k int) bool { return p.airLv("agents_embarq") > k }
func (p *Place) AirShopHired() bool      { return p.airLv("vendeuse") > 0 }

func (p *Place) airPlayerAt(at V) bool {
	pl := p.g.Player
	return pl != nil && p.g.Cur == p && pl.Pos.Dist(at) < 90
}

// AirDeskStaffed, AirScanStaffed, AirGateStaffed, AirRegStaffed : quelqu'un y travaille (l'agent ; au premier,
// le joueur peut le remplacer).
func (p *Place) AirDeskStaffed(k int) bool {
	return p.AirHasDesk(k) && (p.AirDeskHired(k) || (k == 0 && p.airPlayerAt(AirDeskBack(0))))
}
func (p *Place) AirScanStaffed(k int) bool {
	return p.AirHasScan(k) && (p.AirScanHired(k) || (k == 0 && p.airPlayerAt(AirScanAgent(0))))
}
func (p *Place) AirGateStaffed(k int) bool {
	return p.AirHasGate(k) && (p.AirGateHired(k) || (k == 0 && p.airPlayerAt(AirGateBack(0))))
}
func (p *Place) AirRegStaffed() bool {
	return p.AirHasReg() && (p.AirShopHired() || p.airPlayerAt(AirRegBack()))
}

// AirCap : les places de l'avion de la porte k.
func (p *Place) AirCap(k int) int { return 20 + 20*p.airLv("avion_"+itoa(k+1)) }

// AirStock : le stock d'un produit du drugstore.
func (p *Place) AirStock(it Item) int { return p.g.Levels[p.key("s_"+itoa(int(it)))] }
func (p *Place) airAddStock(it Item, d int) {
	p.g.Levels[p.key("s_"+itoa(int(it)))] = max(0, p.AirStock(it)+d)
}
func (p *Place) AirStockMax() int { return AirStockMin + 5*p.airLv("reserve") }

// AirHot : les zones chaudes (une par porte : le kérosène).
func (p *Place) AirHot() int {
	n := 0
	for k := 0; k < AirGates; k++ {
		if p.AirHasGate(k) {
			n++
		}
	}
	return n
}

// AirSupplier : le commerce qui fournit ce produit au drugstore.
func (g *Game) AirSupplier(it Item) string { return g.SourceOf(it) }

func newAeroport(g *Game) *Place {
	p := &Place{ID: "aeroport", Name: "L'aéroport", W: AirFullW, H: ParkH, Top: AirTop, g: g, rng: rand.New(rand.NewSource(907)),
		Rep: 1, SellMult: 1}
	a := &Airport{}
	p.Air = a
	p.Gate = V{AirDoorX, roadY + 40}
	p.SpawnL = V{-250, laneE}
	p.SpawnR = V{AirFullW + 250, laneW}
	p.Inside = V{AirDoorX, AirY1 - 100}
	p.RestSpot = V{AirDoorX, AirY1 - 100}
	a.Bus = AirBus{State: 0, X: AirFullW + 400, T: 2}
	k := p.key
	prev := func(id func(int) string, n int) func() bool {
		if n == 0 {
			return nil
		}
		return func() bool { return p.unlockDone(id(n - 1)) }
	}
	for n := 0; n < AirDesks; n++ {
		d := AirDesk(n)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: AirDeskID(n), Name: tr.F("Comptoir d'enregistrement {n}", "n", itoa(n+1)),
			Cost: niceRound(6000 * math.Pow(1.5, float64(n))), Zone: Rect{d.X + 10, d.Y + 85, 180, 110}, Requires: prev(AirDeskID, n),
			Hint: "Les passagers y achètent leur billet et y laissent leur valise. Un agent d'enregistrement le tient (le premier, tu peux le tenir toi-même)."})
	}
	for n := 0; n < AirScans; n++ {
		s := AirScan(n)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: AirScanID(n), Name: tr.F("Portique de sûreté {n}", "n", itoa(n+1)),
			Cost: niceRound(9000 * math.Pow(1.5, float64(n))), Zone: Rect{s.X - 40, s.Y + 100, 180, 110}, Requires: prev(AirScanID, n),
			Hint: "Chaque passager y passe avant d'embarquer. Certains tentent de passer des choses amusantes : c'est saisi, et ils paient une amende."})
	}
	for n := 0; n < AirGates; n++ {
		gd := AirGateDesk(n)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: AirGateID(n), Name: tr.F("Porte d'embarquement {n}", "n", itoa(n+1)),
			Cost: niceRound(15000 * math.Pow(1.6, float64(n))), Zone: Rect{gd.X - 10, gd.Y + 80, 180, 110}, Requires: prev(AirGateID, n),
			Hint: "Une porte, sa passerelle et son avion (20 places ; plus grand ensuite). Un agent d'embarquement y contrôle les cartes."})
	}
	for n, it := range AirShop {
		r := AirShelf(n)
		u := &Unlock{ID: AirShelfID(n), Name: tr.F("Rayon : {p}", "p", Items[it].Name), Cost: niceRound(5000 * math.Pow(1.35, float64(n))),
			Zone: Rect{r.X + 10, r.Y + r.H + 6, 180, 70}, Requires: prev(AirShelfID, n),
			Hint: tr.F("La camionnette de l'aéroport l'achète à {lieu}.", "lieu", placeName(g.AirSupplier(it)))}
		p.Unlocks = append(p.Unlocks, u)
	}
	rg := AirReg()
	p.Unlocks = append(p.Unlocks, &Unlock{ID: "caisse_drug", Name: "Caisse du drugstore", Cost: 7000,
		Zone: Rect{rg.X + 20, rg.Y + 70, 180, 90}, Requires: func() bool { return p.unlockDone(AirShelfID(0)) },
		Hint: "Les passagers paient leurs achats du drugstore (la vendeuse, ou toi derrière la caisse)."})
	// les caisses (pour les voleurs : l'enregistrement, le drugstore)
	off := Rect{-1000, -1000, 0, 0}
	reg := &Station{ID: "caisse", Name: "Enregistrement", Kind: Register, Built: true, Body: AirDesk(0), Zone: off}
	reg.Spot = AirDeskBack(0)
	p.Stations = append(p.Stations, reg)
	reg2 := &Station{ID: "caisse_drug", Name: "Caisse du drugstore", Kind: Register, Unlock: "caisse_drug", Body: AirReg(), Zone: off}
	reg2.Spot = AirRegBack()
	p.Stations = append(p.Stations, reg2)
	// les embauches et les améliorations
	p.ups = []*Upgrade{
		{Key: k("agents_enreg"), Name: "Agent d'enregistrement", Max: AirDesks, Base: 4000, Mult: 2.2,
			Desc: func(l int) string { return tr.F("Il tient le comptoir {n} : billets et valises.", "n", itoa(l+1)) }},
		{Key: k("agents_surete"), Name: "Agent de sûreté", Max: AirScans, Base: 6000, Mult: 2.2,
			Desc: func(l int) string { return tr.F("Il surveille le portique {n}.", "n", itoa(l+1)) }},
		{Key: k("agents_embarq"), Name: "Agent d'embarquement", Max: AirGates, Base: 8000, Mult: 2.2,
			Desc: func(l int) string { return tr.F("Il fait embarquer les passagers de la porte {n}.", "n", itoa(l+1)) }},
		{Key: k("vendeuse"), Name: "Vendeuse du drugstore", Max: 1, Costs: []float64{9000},
			Desc: func(l int) string { return "Elle tient la caisse du drugstore." }},
		{Key: k("reparateurs"), Name: "Réparateur", Max: AirFixMax, Base: 10000, Mult: 1.8, Desc: func(l int) string {
			return "Quand un comptoir, un portique ou une passerelle tombe en panne, il part le réparer."
		}},
		{Key: k("reserve"), Name: "Rayons plus grands", Max: 8, Base: 12000, Mult: 1.7, Desc: func(l int) string {
			return tr.F("Chaque rayon du drugstore garde {n} produits.", "n", itoa(AirStockMin+5*l))
		}},
	}
	for n := 0; n < AirGates; n++ {
		n := n
		p.ups = append(p.ups, &Upgrade{Key: k("avion_" + itoa(n+1)), Name: "Avion plus grand", Max: AirPlaneLv,
			Base: 20000 * math.Pow(1.6, float64(n)), Mult: 2.5, Desc: func(l int) string {
				return tr.F("L'avion de la porte {p} emmène {n} passagers.", "p", itoa(n+1), "n", itoa(40+20*l))
			}})
		p.Spots = append(p.Spots, &Spot{ID: "avion_" + itoa(n+1), Label: tr.F("Avion {n} plus grand", "n", itoa(n+1)), Zone: AirPlaneSpot(n),
			Done: func(l int) string {
				return tr.F("Avion de la porte {p} : {n} places !", "p", itoa(n+1), "n", itoa(20+20*l))
			}})
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "agents_enreg", Label: "Agent d'enregistrement", Zone: Rect{AirDoorX - 560, AirDeskY - 40, 170, 130},
			Done: func(l int) string { return tr.F("Comptoir {n} : agent d'enregistrement embauché !", "n", itoa(l)) }},
		&Spot{ID: "agents_surete", Label: "Agent de sûreté", Zone: Rect{AirScanX(0) - 330, AirSecY + 120, 170, 130},
			Done: func(l int) string { return tr.F("Portique {n} : agent de sûreté embauché !", "n", itoa(l)) }},
		&Spot{ID: "agents_embarq", Label: "Agent d'embarquement", Zone: Rect{AirX0 + 40, AirY0 + 640, 170, 130},
			Done: func(l int) string { return tr.F("Porte {n} : agent d'embarquement embauché !", "n", itoa(l)) }},
		&Spot{ID: "vendeuse", Label: "Vendeuse", Zone: Rect{AirShopX + 30, AirY0 + 820, 160, 120},
			Done: func(l int) string { return "Vendeuse du drugstore embauchée !" }},
		&Spot{ID: "reparateurs", Label: "Réparateur +1", Zone: AirFixSpotRect(),
			Done: func(int) string { return "Nouveau réparateur !" }},
		&Spot{ID: "reserve", Label: "Rayons +", Zone: Rect{AirShopX + 440, AirY0 + 820, 150, 120},
			Done: func(l int) string { return tr.F("Rayons agrandis : {n} produits !", "n", itoa(AirStockMin+5*l)) }})
	for n := 0; n < AirGates; n++ {
		a.Planes[n] = &AirPlane{State: plAway, T: 3 + 9*float64(n), Look: n} // (décalés : ils ne se suivent pas tous)
	}
	p.fretSetup()
	p.setupYardH(900, AirTop+100) // (au-dessus de la piste)
	return p
}

// airSpotVisible : un employé par comptoir, portique, porte achetés ; l'avion plus grand d'une porte achetée.
func (p *Place) airSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	l := p.g.Levels[u.Key]
	count := func(has func(int) bool, n int) int {
		c := 0
		for i := 0; i < n; i++ {
			if has(i) {
				c++
			}
		}
		return c
	}
	switch sp.ID {
	case "agents_enreg":
		return l < count(p.AirHasDesk, AirDesks)
	case "agents_surete":
		return l < count(p.AirHasScan, AirScans)
	case "agents_embarq":
		return l < count(p.AirHasGate, AirGates)
	case "vendeuse":
		return p.AirHasReg()
	case "reserve":
		return p.AirHasShelf(0)
	case "reparateurs":
		return p.AirOpen()
	case "manutention", "avions_fret":
		return p.fretSpotVisible(sp.ID)
	}
	for n := 0; n < AirGates; n++ {
		if sp.ID == "avion_"+itoa(n+1) {
			return p.AirHasGate(n)
		}
	}
	return true
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepAeroport(dt float64, active bool) {
	a := p.Air
	stop := p.robbed()
	if !stop {
		p.airSupply(dt)
		p.airStepFix(dt)
	}
	p.airBus(dt, stop)
	for k := 0; k < AirGates; k++ {
		p.airPlane(k, dt, stop)
	}
	p.fretStep(dt, stop)
	for _, c := range a.Pax {
		p.airPaxStep(c, dt, stop)
	}
	alive := a.Pax[:0]
	for _, c := range a.Pax {
		if c.State != apGone {
			alive = append(alive, c)
		}
	}
	a.Pax = alive
	for k := range a.Desk {
		a.Desk[k] = math.Max(0, a.Desk[k]-dt)
	}
	belt := a.Belt[:0]
	for _, b := range a.Belt {
		b.X += 180 * dt
		if b.X < AirW {
			belt = append(belt, b)
		}
	}
	a.Belt = belt
	if a.Van > 0 {
		a.Van -= dt
	}
	if active && p.g.Player != nil {
		p.interact(p.g.Player, dt)
	}
}

// airSupply : la camionnette achète aux commerces de la ville ce qui manque aux rayons (un de chaque, toutes les 4 s).
func (p *Place) airSupply(dt float64) {
	a := p.Air
	a.vanT -= dt
	if a.vanT > 0 {
		return
	}
	a.vanT = AirSupplyT
	got := false
	for i, it := range AirShop {
		if !p.AirHasShelf(i) || p.AirStock(it) >= p.AirStockMax() {
			continue
		}
		if p.airBuy(it) {
			p.airAddStock(it, 1)
			got = true
		}
	}
	if got {
		a.Van = 2.5
	}
}

// airBuy : prend un produit à son commerce (comme l'hôtel : une vitrine, une réserve, la sortie d'une machine).
func (p *Place) airBuy(it Item) bool {
	q := p.g.Place(p.g.AirSupplier(it))
	if q == nil || !q.Owned || q.robbed() {
		return false
	}
	for pass := 0; pass < 3; pass++ {
		for _, s := range q.Stations {
			if !s.Built || s.Item != it {
				continue
			}
			ok := false
			if pass == 2 && s.Kind == Field { // (31/12, testeur : les graines de tournesol et de lin ne vont que du champ à la presse : le camion cueille une plante mûre)
				for i := range s.Plants {
					if s.Plants[i].G >= 1 && s.Plants[i].Young <= 0 {
						s.Plants[i].G = 0
						ok = true
						break
					}
				}
			}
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

// airBus : la navette dépose les nouveaux passagers et emmène ceux qui attendent sur le trottoir.
func (p *Place) airBus(dt float64, stop bool) {
	a := p.Air
	b := &a.Bus
	const v = 520.0
	stopX := AirBusStop()
	switch b.State {
	case 0:
		b.T -= dt
		if b.T <= 0 && !stop {
			b.State, b.X = 1, AirFullW+400
		}
	case 1:
		b.X -= v * dt
		if b.X <= stopX {
			b.X, b.State, b.T = stopX, 2, 3.5
			p.airDrop()
			for _, c := range a.Pax {
				if c.State == apCurb {
					c.State = apGone
				}
			}
		}
	case 2:
		b.T -= dt
		if b.T <= 0 {
			b.State = 3
		}
	case 3:
		b.X -= v * dt
		if b.X < -500 {
			b.State, b.T = 0, AirBusEvery
		}
	}
}

// AirOpen : l'aéroport peut accueillir des passagers (un comptoir, un portique, une porte).
func (p *Place) AirOpen() bool { return p.AirHasDesk(0) && p.AirHasScan(0) && p.AirHasGate(0) }

// airRoom : combien de passagers l'aéroport peut accueillir de plus (les places des avions, un peu plus).
func (p *Place) airRoom() int {
	cap := 0
	for k := 0; k < AirGates; k++ {
		if p.AirHasGate(k) {
			cap += p.AirCap(k)
		}
	}
	n := 0
	for _, c := range p.Air.Pax {
		if !c.Arrival && !c.Flee && c.State != apGone {
			n++
		}
	}
	return cap/3 + 30 - n
}

// airDrop : les passagers descendent de la navette.
func (p *Place) airDrop() {
	if !p.AirOpen() || p.robbed() {
		return
	}
	desks := 0
	for k := 0; k < AirDesks; k++ {
		if p.AirHasDesk(k) {
			desks++
		}
	}
	n := min(p.airRoom(), 8+10*desks+p.rng.Intn(4))
	for i := 0; i < n; i++ {
		look := p.rng.Intn(1 << 20)
		c := &AirPax{A: &Agent{Kind: WorkerAgent, Pos: V{AirBusStop() - 100 + float64(i%8)*30, roadY - 50}, Face: V{0, -1}, Look: look},
			Woman: look%2 == 0, Bag: airBagCols[p.rng.Intn(len(airBagCols))], State: apIn, Desk: -1, Scan: -1, Gate: -1, Seat: -1, Smug: -1}
		c.wait = -float64(i) * 0.35 // (ils descendent l'un après l'autre)
		c.path = []V{{AirDoorX + float64(i%5-2)*30, roadY - 120}, {AirDoorX, AirY1 + 40}, {AirDoorX, AirY1 - 60}}
		p.Air.Pax = append(p.Air.Pax, c)
	}
}

var airBagCols = []uint32{0xd23a3a, 0x2f6fd0, 0x2a8a3a, 0x7a4aa0, 0xf0a030, 0x3a3a44, 0xe05a9a, 0x1fa8a0}

// ---------------------------------------------------------------- les avions

func (p *Place) airPlane(k int, dt float64, stop bool) {
	pl := p.Air.Planes[k]
	if !p.AirHasGate(k) {
		pl.State, pl.T, pl.Boarded = plAway, 3+9*float64(k), 0
		return
	}
	switch pl.State {
	case plAway:
		pl.T -= dt
		if pl.T <= 0 {
			pl.State, pl.T, pl.Cap = plIn, 0, p.AirCap(k)
		}
	case plIn:
		pl.T += dt
		if pl.T >= AirInT {
			pl.State, pl.T = plUnload, 0
			p.airArrivals(k)
		}
	case plUnload:
		pl.T += dt
		if pl.T >= AirUnloadT {
			pl.State, pl.T, pl.Boarded = plBoard, 0, 0
		}
	case plBoard:
		if !stop {
			pl.T += dt
		}
		pl.Cap = max(pl.Cap, p.AirCap(k))
		q := len(p.Air.gateQ[k])
		if pl.Boarded >= pl.Cap || (pl.Boarded > 0 && q == 0 && pl.T >= AirBoardMax/(1+p.ptsF("pts_embarq"))) {
			pl.State, pl.T = plOut, 0
		}
	case plOut:
		pl.T += dt
		if pl.T >= AirOutT {
			pl.State, pl.T = plAway, AirAwayT/(1+p.ptsF("pts_embarq"))
			p.g.Levels[p.key("vols")]++
			pl.Boarded = 0
		}
	}
}

// airArrivals : l'avion débarque ses passagers ; une partie sont des touristes qui vont à l'hôtel (s'il est ouvert).
func (p *Place) airArrivals(k int) {
	pl := p.Air.Planes[k]
	n := pl.Cap/2 + p.rng.Intn(pl.Cap/2+1)
	n = min(n, 30) // (les autres prennent le couloir des correspondances)
	for i := 0; i < n; i++ {
		look := p.rng.Intn(1 << 20)
		c := &AirPax{A: &Agent{Kind: WorkerAgent, Pos: AirGateDoor(k), Face: V{0, 1}, Look: look}, Woman: look%2 == 0,
			State: apClaim, Desk: -1, Scan: -1, Gate: -1, Seat: -1, Smug: -1, Arrival: true}
		c.wait = -float64(i) * 0.25
		j := (p.rand() - 0.5) * 80
		c.path = []V{{AirExitX + j, AirSecY - 90}, {AirExitX + j, AirSecY + 120}, p.airClaimSpot()} // (sa valise d'abord, au tapis)
		p.Air.Pax = append(p.Air.Pax, c)
	}
	if h := p.g.Place("hotel"); h != nil && h.Owned && h.Hot != nil {
		h.Hot.Tourists += pl.Cap / 4
	}
}

// AirPlanePos : où est l'avion (le centre), sa direction, son altitude (0 au sol, 1 en vol).
func AirPlanePos(k int, pl *AirPlane) (pos, dir V, alt float64) {
	gx := AirGateX(k)
	park := V{gx, AirParkY - 260}
	mid := AirW * 0.55
	seg := func(t, t0, t1 float64, a, b V) (V, bool) {
		if t < t0 || t > t1 {
			return V{}, false
		}
		u := (t - t0) / (t1 - t0)
		return V{a.X + (b.X-a.X)*u, a.Y + (b.Y-a.Y)*u}, true
	}
	switch pl.State {
	case plIn:
		t := pl.Prog()
		if q, ok := seg(t, 0, 0.35, V{-900, AirRwY}, V{mid, AirRwY}); ok {
			return q, V{1, 0}, math.Max(0, 1-t/0.18)
		}
		if q, ok := seg(t, 0.35, 0.5, V{mid, AirRwY}, V{mid, AirTwY}); ok {
			return q, V{0, 1}, 0
		}
		if q, ok := seg(t, 0.5, 0.8, V{mid, AirTwY}, V{gx, AirTwY}); ok {
			d := V{1, 0}
			if gx < mid {
				d = V{-1, 0}
			}
			return q, d, 0
		}
		q, _ := seg(t, 0.8, 1, V{gx, AirTwY}, park)
		return q, V{0, 1}, 0
	case plUnload, plBoard:
		return park, V{0, 1}, 0
	case plOut:
		t := pl.Prog()
		if q, ok := seg(t, 0, 0.15, park, V{gx, AirTwY}); ok {
			return q, V{0, 1}, 0 // (il recule)
		}
		if q, ok := seg(t, 0.15, 0.4, V{gx, AirTwY}, V{300, AirTwY}); ok {
			return q, V{-1, 0}, 0
		}
		if q, ok := seg(t, 0.4, 0.5, V{300, AirTwY}, V{300, AirRwY}); ok {
			return q, V{0, -1}, 0
		}
		q, _ := seg(t, 0.5, 1, V{300, AirRwY}, V{AirFullW + 900, AirRwY})
		return q, V{1, 0}, math.Max(0, (t-0.72)/0.28)
	}
	return V{-5000, -5000}, V{1, 0}, 1
}

// ---------------------------------------------------------------- les passagers

// airWalk : avance le long du chemin (vrai : arrivé).
func airWalk(a *Agent, path *[]V, v, dt float64) bool {
	a.Moving = false
	for len(*path) > 0 {
		to := (*path)[0]
		d := to.Sub(a.Pos)
		l := d.Len()
		if l < 2 {
			a.Pos = to
			*path = (*path)[1:]
			continue
		}
		step := v * dt
		if step >= l {
			a.Pos = to
			*path = (*path)[1:]
		} else {
			a.Pos = a.Pos.Add(d.Mul(step / l))
		}
		a.Face = d.Mul(1 / l)
		a.Moving = true
		a.WalkT += dt
		return false
	}
	return true
}

func qRemove(q []*AirPax, c *AirPax) []*AirPax {
	out := q[:0]
	for _, o := range q {
		if o != c {
			out = append(out, o)
		}
	}
	return out
}

func qIndex(q []*AirPax, c *AirPax) int {
	for i, o := range q {
		if o == c {
			return i
		}
	}
	return -1
}

// airQueue : avance dans une file vers sa place (vrai : il est en tête, arrivé).
func airQueue(c *AirPax, i int, at func(int) V, head V, dt float64) bool {
	to := head
	if i > 0 {
		to = at(i - 1)
	}
	if len(c.path) == 0 || c.path[len(c.path)-1] != to {
		if len(c.path) == 0 {
			c.path = []V{to}
		} else {
			c.path[len(c.path)-1] = to
		}
	}
	if !airWalk(c.A, &c.path, AirWalk, dt) {
		return false
	}
	return i == 0
}

// airPickDesk : le comptoir ouvert le moins chargé (sinon le premier).
func (p *Place) airPickDesk() int {
	best, bl := 0, 1<<30
	for k := 0; k < AirDesks; k++ {
		if !p.AirHasDesk(k) || (k > 0 && !p.AirDeskHired(k)) || p.AirBroken(AirBrDesk, k) {
			continue
		}
		if l := len(p.Air.deskQ[k]); l < bl {
			best, bl = k, l
		}
	}
	return best
}

func (p *Place) airPickScan() int {
	best, bl := 0, 1<<30
	for k := 0; k < AirScans; k++ {
		if !p.AirHasScan(k) || (k > 0 && !p.AirScanHired(k)) || p.AirBroken(AirBrScan, k) {
			continue
		}
		if l := len(p.Air.scanQ[k]); l < bl {
			best, bl = k, l
		}
	}
	return best
}

// airPickGate : la porte ouverte qui a encore des places (la moins remplie), -1 : aucune.
func (p *Place) airPickGate() int {
	n := [AirGates]int{}
	for _, c := range p.Air.Pax {
		if c.Gate >= 0 && !c.Arrival && !c.Flee && c.State != apGone {
			n[c.Gate]++
		}
	}
	best, bf := -1, 2.0
	for k := 0; k < AirGates; k++ {
		if !p.AirHasGate(k) || (k > 0 && !p.AirGateHired(k)) || p.AirBroken(AirBrGate, k) {
			continue
		}
		pl := p.Air.Planes[k]
		free := p.AirCap(k) - n[k]
		if pl.State == plBoard {
			free -= pl.Boarded
		}
		if free <= 0 {
			continue
		}
		if f := float64(n[k]) / float64(p.AirCap(k)); f < bf {
			best, bf = k, f
		}
	}
	return best
}

// airExitPath : de la salle d'embarquement jusqu'au trottoir (par la sortie des arrivées).
func (p *Place) airExitPath(from V) []V {
	path := []V{}
	j := (p.rand() - 0.5) * 80 // (ils ne marchent pas tous à la queue leu leu)
	if from.Y < AirSecY {
		path = append(path, V{AirExitX + j, AirSecY - 90}, V{AirExitX + j, AirSecY + 120})
	}
	jx := 200 + p.rand()*900
	return append(path, V{AirExitX + jx, AirSecY + 520 + p.rand()*300}, V{AirDoorX - 100 + p.rand()*80, AirY1 - 60}, V{AirDoorX - 60, AirY1 + 60},
		AirCurb(p.rng.Intn(30)))
}

// airLeave : il s'en va (fuite pendant un vol, ou fâché).
func (p *Place) airLeave(c *AirPax) {
	p.airDequeue(c)
	c.Flee = true
	c.State = apOut
	c.path = p.airExitPath(c.A.Pos)
}

func (p *Place) airDequeue(c *AirPax) {
	a := p.Air
	if c.Desk >= 0 {
		a.deskQ[c.Desk] = qRemove(a.deskQ[c.Desk], c)
	}
	if c.Scan >= 0 {
		a.scanQ[c.Scan] = qRemove(a.scanQ[c.Scan], c)
	}
	if c.Gate >= 0 {
		a.gateQ[c.Gate] = qRemove(a.gateQ[c.Gate], c)
		if c.Seat >= 0 && a.seat[c.Gate][c.Seat] == c {
			a.seat[c.Gate][c.Seat] = nil
		}
	}
	a.payQ = qRemove(a.payQ, c)
	c.Seat = -1
}

// airFlee : des voleurs : tous les passagers qui n'ont pas embarqué s'en vont (sans rien acheter de plus).
func (p *Place) airFlee() {
	for _, c := range p.Air.Pax {
		switch c.State {
		case apIn, apDesk, apToScan, apScan, apCaught, apShop, apPay, apToSeat, apSeat, apBoard:
			p.airLeave(c)
		}
	}
}

func (p *Place) airPaxStep(c *AirPax, dt float64, stop bool) {
	a := p.Air
	if c.wait < 0 {
		c.wait += dt
		return
	}
	switch c.State {
	case apIn:
		if airWalk(c.A, &c.path, AirWalk, dt) {
			c.Desk = p.airPickDesk()
			a.deskQ[c.Desk] = append(a.deskQ[c.Desk], c)
			c.State = apDesk
			x := AirDeskX(c.Desk)
			c.path = []V{{x, AirY1 - 60}, AirDeskQ(c.Desk, len(a.deskQ[c.Desk])-1)}
		}
	case apDesk:
		k := c.Desk
		i := qIndex(a.deskQ[k], c)
		if !airQueue(c, i, func(j int) V { return AirDeskQ(k, j) }, AirDeskFront(k), dt) {
			return
		}
		c.A.Face = V{0, -1}
		if stop || !p.AirDeskStaffed(k) || p.AirBroken(AirBrDesk, k) {
			return
		}
		gate := p.airPickGate()
		if gate < 0 {
			return // (tous les avions sont pleins : il attend)
		}
		c.T += dt * (1 + 2*p.ptsF("pts_caisse"))
		if c.T < AirCheckT {
			return
		}
		c.T = 0
		a.deskQ[k] = qRemove(a.deskQ[k], c)
		c.Desk = -1
		c.Gate = gate
		a.Belt = append(a.Belt, AirBag{X: AirDeskX(k), C: c.Bag})
		c.Bag = 0
		a.Desk[k] = 0.8
		p.g.earn(AirTicket*p.g.priceMult(p)*p.SellMult, AirDeskBack(k).Add(V{Y: -60}), p.ID)
		p.Served++
		p.g.Stats.Served++
		c.State = apToScan
		sk := p.airPickScan()
		c.Scan = sk
		a.scanQ[sk] = append(a.scanQ[sk], c)
		c.path = []V{{AirDeskX(k), AirDeskY + 240}, {AirScanX(sk), AirDeskY + 240}}
	case apToScan:
		if airWalk(c.A, &c.path, AirWalk, dt) {
			c.State = apScan
		}
	case apScan:
		k := c.Scan
		i := qIndex(a.scanQ[k], c)
		if !airQueue(c, i, func(j int) V { return AirScanQ(k, j) }, V{AirScanX(k), AirSecY + 70}, dt) {
			return
		}
		c.A.Face = V{0, -1}
		if stop || !p.AirScanStaffed(k) || p.AirBroken(AirBrScan, k) {
			return
		}
		c.T += dt * (1 + 2*p.ptsF("pts_surete"))
		if c.T < AirScanT {
			return
		}
		c.T = 0
		c.A.Pos = V{AirScanX(k), AirSecY - 60}
		c.path = nil
		if !c.Caught && p.rng.Float64() < AirSmugP {
			c.Caught = true
			c.Smug = AirSmuggle[p.rng.Intn(len(AirSmuggle))]
			c.State = apCaught
			return
		}
		a.scanQ[k] = qRemove(a.scanQ[k], c)
		c.Scan = -1
		p.airAfterScan(c)
	case apCaught: // (il reste au portique : la file attend derrière lui)
		c.A.Face = V{0, 1}
		c.T += dt
		if c.T < AirCaughtT {
			return
		}
		c.T = 0
		fine := AirTicket * AirFineMult * p.g.priceMult(p) * p.SellMult
		p.g.earn(fine, c.A.Pos.Add(V{Y: -100}), p.ID)
		p.g.Levels[p.key("saisies")]++
		a.scanQ[c.Scan] = qRemove(a.scanQ[c.Scan], c)
		c.Scan = -1
		p.airAfterScan(c)
	case apShop:
		if !airWalk(c.A, &c.path, AirWalk, dt) {
			return
		}
		if len(c.Want) > 0 {
			i := c.Want[0]
			it := AirShop[i]
			c.A.Face = V{0, -1}
			c.T += dt
			if c.T < 0.6 {
				return
			}
			c.T = 0
			c.Want = c.Want[1:]
			if p.AirStock(it) > 0 && !stop {
				p.airAddStock(it, -1)
				c.Got = append(c.Got, it)
			}
			if len(c.Want) > 0 {
				c.path = []V{AirShelfAt(c.Want[0])}
				return
			}
		}
		if len(c.Got) == 0 || !p.AirRegStaffed() {
			p.airToSeat(c)
			return
		}
		c.State = apPay
		a.payQ = append(a.payQ, c)
		c.path = []V{AirRegFront(len(a.payQ) - 1)}
	case apPay:
		i := qIndex(a.payQ, c)
		if !airQueue(c, i, AirRegFront, AirRegFront(0), dt) {
			return
		}
		c.A.Face = V{0, -1}
		if stop || !p.AirRegStaffed() {
			return
		}
		c.T += dt * (1 + 2*p.ptsF("pts_caisse"))
		if c.T < AirPayT {
			return
		}
		c.T = 0
		bill := 0.0
		for _, it := range c.Got {
			bill += Items[it].Price * AirShopMult
		}
		p.g.earn(bill*p.g.priceMult(p)*p.SellMult, AirRegBack().Add(V{Y: -60}), p.ID)
		p.g.Levels[p.key("achats")] += len(c.Got)
		a.payQ = qRemove(a.payQ, c)
		p.airToSeat(c)
	case apToSeat:
		if airWalk(c.A, &c.path, AirWalk, dt) {
			c.State = apSeat
			if c.Seat >= 0 {
				c.A.Face = V{0, 1}
			}
		}
	case apSeat:
		airWalk(c.A, &c.path, AirWalk, dt)
		pl := a.Planes[c.Gate]
		if pl.State == plBoard && !stop {
			if c.Seat >= 0 {
				a.seat[c.Gate][c.Seat] = nil
				c.Seat = -1
			}
			c.State = apBoard
			a.gateQ[c.Gate] = append(a.gateQ[c.Gate], c)
			c.path = []V{AirGateQ(c.Gate, len(a.gateQ[c.Gate])-1)}
		}
	case apBoard:
		k := c.Gate
		i := qIndex(a.gateQ[k], c)
		pl := a.Planes[k]
		head := V{AirGateX(k) + 50, AirY0 + 150}
		if !airQueue(c, i, func(j int) V { return AirGateQ(k, j) }, head, dt) {
			return
		}
		if pl.State != plBoard || pl.Boarded >= pl.Cap { // (l'avion est parti : il retourne s'asseoir)
			a.gateQ[k] = qRemove(a.gateQ[k], c)
			p.airToSeat(c)
			return
		}
		c.A.Face = V{0, -1}
		if stop || !p.AirGateStaffed(k) || p.AirBroken(AirBrGate, k) {
			return
		}
		c.T += dt * (1 + p.ptsF("pts_embarq"))
		if c.T < AirBoardT {
			return
		}
		c.T = 0
		a.gateQ[k] = qRemove(a.gateQ[k], c)
		pl.Boarded++
		p.g.Levels[p.key("passagers")]++
		c.State = apGone
	case apOut:
		if airWalk(c.A, &c.path, AirWalk, dt) {
			c.State = apCurb
			c.A.Face = V{0, 1}
		}
	case apCurb:
	case apClaim:
		if !airWalk(c.A, &c.path, AirWalk, dt) {
			return
		}
		c.A.Face = V{AirClaim().X - c.A.Pos.X, AirClaim().Y - c.A.Pos.Y}.Norm()
		c.T += dt
		if c.T >= 2+3*float64(c.A.Look%7)/6 { // (2 à 5 s : sa valise arrive)
			c.T = 0
			c.Bag = airBagCols[c.A.Look%len(airBagCols)]
			c.State = apOut
			c.path = append([]V{{c.A.Pos.X, AirClaim().Y + AirClaimRY + 80}}, p.airExitPath(c.A.Pos)...) // (il contourne le tapis)
		}
	}
}

// airAfterScan : après le portique, le drugstore (s'il est ouvert) ou sa porte.
func (p *Place) airAfterScan(c *AirPax) {
	if p.AirHasReg() && p.rng.Float64() < AirShopP {
		var open []int
		for i := range AirShop {
			if p.AirHasShelf(i) && p.AirStock(AirShop[i]) > 0 {
				open = append(open, i)
			}
		}
		if len(open) > 0 {
			p.rng.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
			c.Want = open[:min(len(open), 1+p.rng.Intn(2))]
			c.State = apShop
			c.path = []V{AirShelfAt(c.Want[0])}
			return
		}
	}
	p.airToSeat(c)
}

// airToSeat : il va s'asseoir près de sa porte (un siège libre, sinon debout à côté).
func (p *Place) airToSeat(c *AirPax) {
	a := p.Air
	c.State = apToSeat
	k := c.Gate
	if k < 0 {
		p.airLeave(c)
		return
	}
	c.Seat = -1
	for i := 0; i < AirSeats; i++ {
		if a.seat[k][i] == nil {
			a.seat[k][i] = c
			c.Seat = i
			c.path = []V{AirSeat(k, i)}
			return
		}
	}
	c.path = []V{{AirGateX(k) - 380 + p.rand()*600, AirY0 + 730 + p.rand()*140}}
}

// AirShowcase : (captures, tests) un aéroport tout équipé (mode 2 : tout juste acheté ; 3 : le premier de chaque).
func (g *Game) AirShowcase(mode int) {
	p := g.Place("aeroport")
	p.Owned = true
	if mode == 2 {
		return
	}
	for _, u := range p.Unlocks {
		if mode == 3 && u.ID != AirDeskID(0) && u.ID != AirScanID(0) && u.ID != AirGateID(0) && u.ID != AirShelfID(0) && u.ID != "caisse_drug" {
			continue
		}
		u.Done, u.Paid = true, u.Cost // (payé : la sauvegarde le garde)
	}
	for _, s := range p.Stations {
		if s.Unlock == "" || p.unlockDone(s.Unlock) {
			s.Built = true
		}
	}
	if mode == 3 {
		return
	}
	for _, u := range p.PlaceUpgrades() {
		g.Levels[u.Key] = u.Max
	}
	for _, it := range AirShop {
		p.airAddStock(it, p.AirStockMax())
	}
	p.Air.Breaks = append(p.Air.Breaks, &AirBreak{Kind: AirBrScan, K: 1, Fix: 60}) // (pour les captures : une panne en cours)
}

// airPointKinds : les points d'école de l'aéroport.
func (p *Place) airPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x2 := func(n int) string { return pctVal(2 * n) }
	add("pts_caisse", "ouvrier", "Enregistrement", "Comptoirs", "On enregistre les passagers et on encaisse plus vite au drugstore (+2 % par point).", x2)
	add("pts_surete", "ouvrier", "Sûreté", "Portiques", "Les passagers passent les portiques plus vite (+2 % par point).", x2)
	add("pts_embarq", "ouvrier", "Embarquement", "Escales", "On embarque plus vite, et les avions reviennent plus tôt (+1 % par point).", pctVal)
	add("pts_fret_cap", "ouvrier", "Fret", "Chargement", "Les avions de fret emportent plus de marchandises (+1 % par point).", pctVal)
	add("pts_fret_vit", "ouvrier", "Fret", "Rotations", "Les avions de fret chargent plus vite et reviennent plus tôt de voyage (+1 % par point).", pctVal)
	add("pts_repar", "ouvrier", "Réparateurs", "Réparations", "Les réparateurs réparent les pannes plus vite (+1 % par point).", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les billets rapportent plus (+1 % par point).", pctVal)
}
