package sim

import (
	"math"
	"sort"

	"ville/tr"
)

// Le zoo, étape 2 : les visiteurs.
//
// Ils viennent en voiture (parking sous la route, comme au parc d'attractions) ou en autocar, et
// paient l'entrée aux caisses (une au départ, dix au plus ; une caissière, ou le joueur debout
// derrière la cabine). Il en vient autant qu'il y a d'animaux au zoo. Le prix d'entrée suit la
// taille du zoo : ses enclos, ses espèces et ses animaux.
//
// Un visiteur entré note les animaux présents. Il va voir le plus proche qu'il n'a pas vu, puis le
// suivant… Tous les 10 animaux, il a faim ou soif : il va à la zone de restauration la plus proche
// (une à gauche, une à droite, jamais le même produit dans les deux), achète un article (payé tout
// de suite) et s'assoit à une table de pique-nique. Sans place, il mange debout, mécontent : il
// saute les 5 prochains animaux. Il repart quand il a vu tous les animaux notés (sauf ceux qui sont
// morts entre-temps).
//
// Les stands (un par produit) sont remplis par leurs employés, depuis la réserve de la zone, où
// les camions livrent (ferme, boulangerie, ferme exotique, domaine). Le joueur peut aussi les
// remplir.

const (
	ZooRegY      = 1200.0 // les cabines des caisses
	ZooRegGap    = 190.0
	ZooRegMax    = 10
	ZooPlazaY    = 760.0                           // haut de la place de l'entrée
	zooBusX0     = ZooAvX - 5300                   // (à gauche du parking)
	ZooTablesMax = 12                              // par zone (9/12 : 12, il y avait la place)
	zooSeats     = 4                               // places par table
	zooStandMax  = 20                              // articles sur un stand
	ZooCourtTop  = ZooPathT + ZooPathW + ZooMargin // haut des zones de restauration
	ZooCourtBot  = ZooPathB - ZooMargin            // bas
	zooHungryN   = 10                              // animaux vus entre deux repas
	zooSkipN     = 5                               // mangé debout : animaux sautés
	zooLookTime  = 1.6                             // devant un animal
	zooEatSeat   = 18.0
	zooEatStand  = 7.0
	zooStaffCap  = 10 // articles portés par un employé
)

// ZooCourtItems : ce que vend chaque zone de restauration (gauche, droite), sans doublon.
var ZooCourtItems = [2][]Item{
	{Pain, BaguetteMais, Brioche, Croissant, Lait, CafeMoulu, JusPomme},
	{PainMie, PainMele, PainChoco, LaitChevre, LaitBrebis, The, JusRaisin},
}

// ZooCourtX : le bord gauche de la zone de restauration (0 : gauche, 1 : droite).
func ZooCourtX(side int) float64 {
	if side == 1 {
		return ZooFoodRX
	}
	return ZooFoodLX
}

// ZooCourtRect : la zone de restauration.
func ZooCourtRect(side int) Rect {
	return Rect{ZooCourtX(side), ZooCourtTop, ZooFoodW, ZooCourtBot - ZooCourtTop}
}

// ZooReserve : le bâtiment de la réserve (en haut de la zone).
func ZooReserve(side int) Rect { return Rect{ZooCourtX(side) + 250, ZooCourtTop, 1900, 300} }

// ZooRegX : la cabine n° n (de 1 à 10), du centre vers les côtés.
func ZooRegX(n int) float64 {
	k := n - 1
	off := float64((k+1)/2) * ZooRegGap
	if k%2 == 1 {
		off = -off
	}
	return ZooAvX + off
}

// ZooBusBay : le centre de l'aire d'autocar n° i (à gauche du parking).
func ZooBusBay(i int) V { return V{zooBusX0 + float64(i)*ParcBusStep, ParcBusY} }

// ZooTableAt : la table n° i d'une zone (les plus proches des stands d'abord).
func ZooTableAt(side, i int) V {
	x0 := ZooCourtX(side)
	cols := []float64{550, 1200, 1850}
	rows := []float64{-1450, -950, -2550, -3000}
	return V{x0 + cols[i%3], rows[i/3]}
}

// zooSeatAt : la place k (0 à 3) autour d'une table.
func zooSeatAt(t V, k int) V {
	return V{t.X + []float64{-55, 55}[k%2], t.Y + []float64{-60, 80}[k/2]} // (sur les bancs)
}

// ZooStand : un stand (un produit) et sa palette à la réserve.
type ZooStand struct {
	It     Item
	Side   int
	N      int      // place dans la zone (0 à 6)
	St     *Station // le stand (Shelf : on y dépose)
	Pal    *Station // sa palette, devant la réserve
	Staff  *Agent
	Sold   float64 // depuis la dernière vente (dessin)
	Closed float64 // fermé encore… (secondes : commande du zoo ratée)
	state  int
	take   int
}

// Buy : où se tient le visiteur qui achète.
func (s *ZooStand) Buy() V { return V{s.St.Body.C().X, s.St.Body.Y + s.St.Body.H + 70} }

// home : la place de l'employé, derrière le stand.
func (s *ZooStand) home() V { return V{s.St.Body.C().X, s.St.Body.Y - 30} }

// ZooSeat : une place à une table de pique-nique.
type ZooSeat struct {
	Pos  V
	T    V // sa table
	user *Visitor
}

// ZooCourt : une zone de restauration.
type ZooCourt struct {
	Side   int
	Stands []*ZooStand
	Seats  []*ZooSeat // ZooTablesMax × 4 ; les premières tables sont achetées
}

// ZooVis : ce qui est propre au visiteur du zoo.
type ZooVis struct {
	todo     []int // les animaux à voir (leurs numéros)
	seen     int   // vus depuis le dernier repas
	animal   int
	look     float64
	stand    *ZooStand
	seat     *ZooSeat
	It       Item // ce qu'il mange (Eating)
	Eating   bool
	Standing bool // il mange debout (pas de place)
	eatT     float64
	Left     int // animaux qu'il lui reste à voir (dessin, aide)
	corner   *ZooCorner
	Snack    float64 // il mange en marchant (stand d'un coin) : encore…
	Inside   bool    // dans un bâtiment unique (pas dessiné)
}

// états du visiteur du zoo (après ceux du parc)
const (
	vzWalk = 20 + iota
	vzLook
	vzToStand
	vzToSeat
	vzEat
	vzToCorner
)

// ZooEatState : il mange ou boit.
func ZooEatState() int { return vzEat }

// ---------------------------------------------------------------- création

func (p *Place) newZooVisits() {
	z := p.Zoo
	k := p.key
	z.cars = map[*Vehicle]int{}
	for i := 0; i < ParcBusN; i++ {
		z.Bays = append(z.Bays, &PSpot{Pos: ZooBusBay(i), Aisle: ParcAisles[0]})
	}
	spot := func(id, label string, r Rect, built string, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: r, NeedsBuilt: built, Done: done})
	}
	// les caisses (la première est ouverte ; les suivantes s'achètent, dans l'ordre)
	for n := 1; n <= ZooRegMax; n++ {
		n := n
		reg := &ParcReg{N: n, Pos: V{ZooRegX(n), ZooRegY}}
		z.Regs = append(z.Regs, reg)
		st := &Station{ID: "caisse" + itoa(n), Name: "Caisse " + itoa(n), Kind: Trash, Built: n == 1}
		st.Body, st.Zone = Rect{-9000, -9000, 0, 0}, Rect{-9000, -9000, 0, 0}
		if n > 1 {
			st.Unlock = "caisse" + itoa(n)
			prev := p.Station("caisse" + itoa(n-1))
			p.Unlocks = append(p.Unlocks, &Unlock{ID: st.Unlock, Name: st.Name, Cost: math.Round(150000 * math.Pow(1.45, float64(n-2))),
				Zone: Rect{reg.Pos.X - 80, reg.Pos.Y - 60, 160, 120}, Requires: func() bool { return prev.Built },
				Locked: "Ouvre d'abord la caisse d'avant", Secret: true, Hint: "Une caisse de plus : l'attente à l'entrée diminue."})
		}
		p.Stations = append(p.Stations, st)
		p.ups = append(p.ups, &Upgrade{Key: k("caissiere" + itoa(n)), Name: "Caissière (caisse " + itoa(n) + ")", Max: 1,
			Costs: []float64{math.Round(70000 * (1 + 0.5*float64(n-1)))},
			Desc:  func(int) string { return "Elle encaisse les entrées à ta place." }})
		zr := reg.Zone()
		spot("caissiere"+itoa(n), "Caissière", Rect{zr.X - 5, zr.Y - 150, 130, 124}, "caisse"+itoa(n), func(int) string { return "Caissière embauchée !" })
	}
	// le parking : deux allées de deux rangées de 50 places, du centre vers les côtés
	for _, a := range ParcAisles {
		for c := 0; c < 50; c++ {
			x := ZooAvX + (float64(c)-24.5)*parcSpotW
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, a - 105}, Aisle: a}, &PSpot{Pos: V{x, a + 105}, Aisle: a})
		}
	}
	sort.SliceStable(p.Parks, func(i, j int) bool {
		a, b := p.Parks[i], p.Parks[j]
		if a.Aisle != b.Aisle {
			return a.Aisle < b.Aisle
		}
		da, db := math.Round(math.Abs(a.Pos.X-ZooAvX)), math.Round(math.Abs(b.Pos.X-ZooAvX))
		if da != db {
			return da < db
		}
		if a.Pos.X != b.Pos.X {
			return a.Pos.X < b.Pos.X
		}
		return a.Pos.Y < b.Pos.Y
	})
	p.ups = append(p.ups, &Upgrade{Key: k("parking"), Name: "Parking +10", Max: (ParcParkMax - parcParkStart) / 10, Now: true, Base: 20000, Mult: 1.13,
		Desc: func(l int) string {
			return tr.F("{n} places de parking (un visiteur sans place repart mécontent).", "n", itoa(p.ParcParkTotalAt(l)))
		}})
	spot("parking", "Parking +10", Rect{ZooAvX + 1250, ZooPlazaY + 250, 130, 124}, "", func(l int) string {
		return tr.F("{n} places de parking !", "n", itoa(p.ParcParkTotalAt(l)))
	})
	// les zones de restauration : stands (un par produit), palettes, tables
	order := 0
	for i := 0; i < len(ZooCourtItems[0]); i++ {
		for side := 0; side < 2; side++ {
			if i >= len(ZooCourtItems[side]) {
				continue
			}
			if z.Courts[side] == nil {
				z.Courts[side] = &ZooCourt{Side: side}
			}
			p.zooAddStand(z.Courts[side], i, order)
			order++
		}
	}
	for side, c := range z.Courts {
		side, c := side, c
		for t := 0; t < ZooTablesMax; t++ {
			at := ZooTableAt(side, t)
			for s := 0; s < zooSeats; s++ {
				c.Seats = append(c.Seats, &ZooSeat{Pos: zooSeatAt(at, s), T: at})
			}
		}
		id := "tables_" + itoa(side)
		first := "zstand_" + itoa(int(c.Stands[0].It))
		p.ups = append(p.ups, &Upgrade{Key: k(id), Name: "Table de pique-nique", Max: ZooTablesMax, Now: true, Base: 60000, Mult: 1.22,
			Desc: func(l int) string {
				return tr.F("{n} tables de 4 places : sans place, un visiteur mange debout et saute les 5 prochains animaux.", "n", itoa(l))
			}})
		x0 := ZooCourtX(side)
		spot(id, "Table +1", Rect{x0 + 60, -1700, 130, 124}, first, func(l int) string {
			return tr.F("{n} tables de pique-nique !", "n", itoa(l))
		})
	}
}

// zooAddStand : le stand n° i d'une zone (et sa palette, son employé), le order-ième à acheter.
func (p *Place) zooAddStand(c *ZooCourt, i, order int) {
	it := ZooCourtItems[c.Side][i]
	x0 := ZooCourtX(c.Side)
	id := "zstand_" + itoa(int(it))
	x := x0 + 130 + float64(i)*320
	st := &Station{ID: id, Name: Items[it].Name, Kind: Shelf, Item: it, StockMax: zooStandMax, Unlock: id, NoSale: true}
	st.Body = Rect{x, ZooCourtBot - 260, 200, 130}
	st.Zone = Rect{x - 5, ZooCourtBot - 128, 210, 90}
	p.Stations = append(p.Stations, st)
	px := ZooReserve(c.Side).X + 40 + float64(i)*265
	pal := &Station{ID: "zpal_" + itoa(int(it)), Name: "Palette", Kind: Pallet, Item: it, PileMax: PalletMax("zoo", 0), Unlock: id}
	pal.Body = Rect{px, ZooCourtTop + 310, 190, 80}
	pal.Zone = Rect{px - 10, ZooCourtTop + 400, 210, 95}
	p.Stations = append(p.Stations, pal)
	s := &ZooStand{It: it, Side: c.Side, N: i, St: st, Pal: pal, Sold: 99}
	c.Stands = append(c.Stands, s)
	cost := math.Round(300000 * math.Pow(1.28, float64(order)))
	p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: Items[it].Name, Cost: cost, Zone: Rect{x - 10, st.Body.Y - 10, 220, 150},
		Hint: "Un stand de la zone de restauration : les visiteurs y achètent à manger ou à boire. Les camions livrent sa palette, à la réserve."})
	p.ups = append(p.ups, &Upgrade{Key: p.key("employe_" + itoa(int(it))), Name: "Employé (stand)", Max: 1, Costs: []float64{math.Round(cost * 0.3)},
		Desc: func(int) string { return "Il remplit le stand avec la palette de la réserve." }})
	p.Spots = append(p.Spots, &Spot{ID: "employe_" + itoa(int(it)), Label: "Employé", Zone: Rect{x + 35, st.Body.Y - 170, 130, 124}, NeedsBuilt: id,
		Done: func(int) string { return "Employé embauché !" }})
}

// ---------------------------------------------------------------- questions

// ZooStandBuilt : le stand est acheté.
func (s *ZooStand) Built() bool { return s.St.Built }

// ZooTables : tables de pique-nique achetées dans une zone.
func (p *Place) ZooTables(side int) int {
	return min(ZooTablesMax, p.g.Levels[p.key("tables_"+itoa(side))])
}

// zooStaffHired : l'employé du stand est embauché.
func (p *Place) zooStaffHired(s *ZooStand) bool {
	return p.g.Levels[p.key("employe_"+itoa(int(s.It)))] > 0
}

// ZooTarget : visiteurs voulus en même temps (autant que d'animaux ; +10 par bâtiment unique).
func (p *Place) ZooTarget() int { return p.ZooAnimals() + ZooBuildVisitors*p.ZooBuildsN() }

// ZooVisitors : visiteurs au zoo (ou sur son parking).
func (p *Place) ZooVisitors() int { return len(p.Zoo.Visitors) }

// ZooFee : le prix d'entrée, selon la taille du zoo (enclos, espèces, animaux).
func (p *Place) ZooFee() float64 {
	enc, sp := 0, 0
	for _, e := range p.Zoo.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		enc++
		for _, s := range e.K.Species {
			if p.ZooCount(s) > 0 {
				sp++
			}
		}
	}
	if enc == 0 {
		return 0
	}
	n := float64(p.ZooAnimals())
	f := zooFeeBase * (1 + 0.3*float64(enc-1)) * (1 + 0.06*float64(max(0, sp-1))) * (1 + n/80)
	return math.Round(f * p.SellMult * p.g.priceMult(p))
}

// zooFeeBase : le prix d'entrée d'un petit zoo (un enclos, un couple).
var zooFeeBase = 35000.0

// ZooFoodPrice : ce que paie un visiteur pour cet article.
func (p *Place) ZooFoodPrice(it Item) float64 {
	return math.Round(zooFeeBase * 0.5 * math.Sqrt(Items[it].Price/30) * (1 + p.ptsF("pts_panier")) * p.SellMult * p.g.priceMult(p))
}

// zooPull : l'attrait du zoo : les voitures arrivent d'autant plus vite avec la réclame. (Le zoo
// n'a plus de réputation depuis le 8/12 : on garde le rythme de ses 3 étoiles de départ, ×1,5.)
func (p *Place) zooPull() float64 { return 1.5 * (1 + p.ptsF("pts_reclame")) }

// zooCourtNeeds : une zone de restauration prend-elle ce produit en camion ?
func (p *Place) zooCourtNeeds(it Item) bool {
	for _, c := range p.Zoo.Courts {
		for _, s := range c.Stands {
			if s.It == it && s.Built() {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------- simulation

// stepZooVisits : visiteurs, caisses, stands (appelé par stepZoo).
func (p *Place) stepZooVisits(dt float64) {
	z := p.Zoo
	p.stepVehicles(dt)
	z.byID = map[int]*ZooAnimal{}
	z.encOf = map[int]*ZooEnc{}
	for _, e := range z.Encs {
		for _, a := range e.Animals {
			z.byID[a.ID] = a
			z.encOf[a.ID] = e
		}
	}
	p.zooStaffSync()
	robbed := p.robbed()
	p.spawnT -= dt
	if robbed {
		p.spawnT = math.Max(p.spawnT, 1)
	}
	if p.spawnT <= 0 {
		p.spawnT = (1.2 + 1.6*p.rand()) / p.zooPull()
		if len(z.Visitors) < p.ZooTarget() {
			if !p.zooBus() {
				p.zooSpawnCar()
			}
		}
	}
	for _, r := range z.Regs {
		if !robbed {
			p.zooStepReg(r, dt)
		}
	}
	for _, c := range z.Corners {
		c.Sold += dt
		c.Closed = math.Max(0, c.Closed-dt)
	}
	for _, c := range z.Courts {
		for _, s := range c.Stands {
			s.Sold += dt
			s.Closed = math.Max(0, s.Closed-dt)
			if s.Staff != nil {
				p.zooStaffStep(s, dt)
			}
		}
	}
	alive := z.Visitors[:0]
	for _, v := range z.Visitors {
		if robbed {
			p.zooFlee(v)
		}
		p.zooVisitorStep(v, dt)
		if v.State != vGone {
			alive = append(alive, v)
		}
	}
	z.Visitors = alive
}

// zooStaffSync : les caissières et les employés des stands embauchés.
func (p *Place) zooStaffSync() {
	g := p.g
	z := p.Zoo
	for _, r := range z.Regs {
		if g.Levels[p.key("caissiere"+itoa(r.N))] > 0 && r.Cashier == nil {
			zr := r.Zone()
			r.Cashier = &Agent{Kind: CashierAgent, Pos: V{zr.C().X, zr.Y + 40}, Face: V{0, 1}, Look: 900 + r.N*37}
			g.emit(Event{Kind: EvHire, Pos: r.Cashier.Pos})
		}
	}
	for _, c := range z.Courts {
		for _, s := range c.Stands {
			if s.Staff == nil && s.Built() && p.zooStaffHired(s) {
				s.Staff = &Agent{Kind: WorkerAgent, Pos: s.home(), Face: V{0, 1}, Look: 1700 + int(s.It)*29}
				g.emit(Event{Kind: EvHire, Pos: s.home()})
			}
		}
	}
}

// zooStaffStep : l'employé d'un stand va chercher sa palette à la réserve et remplit le stand.
func (p *Place) zooStaffStep(s *ZooStand, dt float64) {
	a := s.Staff
	speed := p.zooKeeperSpeed()
	walk := func(to V) bool {
		d := to.Sub(a.Pos)
		if d.Len() < 6 {
			a.Moving = false
			return true
		}
		a.Moving = true
		a.WalkT += dt
		a.Face = d.Norm()
		a.Pos = a.Pos.Add(a.Face.Mul(math.Min(d.Len(), speed*dt)))
		return false
	}
	switch s.state {
	case 0: // à son stand : il attend qu'il se vide un peu
		if !walk(s.home()) {
			return
		}
		a.Face = V{0, 1}
		if s.St.Stock <= s.St.StockMax-zooStaffCap/2 && s.Pal.Pile > 0 {
			s.state = 1
			a.Bored = 0
		} else {
			a.Bored += dt
		}
	case 1: // vers la palette
		if walk(s.Pal.Zone.C()) {
			n := min(zooStaffCap, s.St.StockMax-s.St.Stock, s.Pal.Pile)
			s.Pal.Pile -= n
			a.Carry = a.Carry[:0]
			for k := 0; k < n; k++ {
				a.Carry = append(a.Carry, s.It)
			}
			s.state = 2
		}
	case 2: // retour au stand
		if walk(s.home()) {
			n := min(len(a.Carry), s.St.StockMax-s.St.Stock)
			s.St.Stock += n
			s.Pal.Pile = min(s.Pal.PileMax, s.Pal.Pile+len(a.Carry)-n) // (le surplus retourne à la palette)
			a.Carry = a.Carry[:0]
			if n > 0 {
				p.g.emit(Event{Kind: EvDrop, Pos: s.St.Body.C(), It: s.It})
			}
			s.state = 0
		}
	}
}

// zooBus : peut-être un autocar (20 à 40 visiteurs), s'il reste de la place et une aire libre.
func (p *Place) zooBus() bool {
	if p.rand() > 0.04*p.zooPull() {
		return false
	}
	return p.ZooBusArrive(20+p.rng.Intn(21), false)
}

// ZooBusArrive : un autocar de n visiteurs (force : même sans place, pour une commande livrée).
func (p *Place) ZooBusArrive(n int, force bool) bool {
	z := p.Zoo
	if !force && len(z.Visitors)+n > p.ZooTarget() {
		return false
	}
	var bay *PSpot
	for _, b := range z.Bays {
		if !b.used {
			bay = b
			break
		}
	}
	if bay == nil {
		return false
	}
	bay.used = true
	z.Buses++
	veh := &Vehicle{Kind: VBus, Look: p.rng.Intn(1 << 20), Rider: true, spot: bay, speed: 260}
	veh.Pos = V{-450, laneE}
	veh.path = []V{{bay.Pos.X - 420, laneE}, {bay.Pos.X - 120, ParcBusY}, bay.Pos}
	veh.Dir = V{1, 0}
	p.Vehicles = append(p.Vehicles, veh)
	z.cars[veh] = n
	for i := 0; i < n; i++ {
		v := &Visitor{Pos: bay.Pos, Look: p.rng.Intn(1 << 20), Joy: 60, State: vCar, veh: veh, Zoo: &ZooVis{}}
		v.exitT = 0.4 + float64(i)*0.35
		z.Visitors = append(z.Visitors, v)
	}
	return true
}

// zooSpawnCar : une voiture arrive (1 à 4 visiteurs) ; sans place, elle repart.
func (p *Place) zooSpawnCar() {
	z := p.Zoo
	var spot *PSpot
	for _, s := range p.Parks[:p.ParcParkTotal()] {
		if !s.used {
			spot = s
			break
		}
	}
	if spot == nil {
		if p.ParcParkTotal() < ParcParkMax {
			z.Refused++
			p.g.Stats.Missed++
			p.g.emit(Event{Kind: EvAngry, Pos: V{p.ParcAccessX(), roadY + 200}})
		}
		return
	}
	spot.used = true
	n := 1 + p.rng.Intn(4)
	veh := &Vehicle{Kind: VCar, Look: p.rng.Intn(1 << 20), Rider: true, spot: spot, speed: 320}
	if p.rng.Intn(2) == 0 {
		veh.Pos = V{ZooW + 250, laneW}
	} else {
		veh.Pos = V{-250, laneE}
	}
	ax := p.ParcAccessX()
	veh.path = []V{{ax, veh.Pos.Y}, {ax, spot.Aisle}, {spot.Pos.X, spot.Aisle}, spot.Pos}
	veh.Dir = veh.path[0].Sub(veh.Pos).Norm()
	p.Vehicles = append(p.Vehicles, veh)
	z.cars[veh] = n
	for i := 0; i < n; i++ {
		v := &Visitor{Pos: spot.Pos, Look: p.rng.Intn(1 << 20), Joy: 60, State: vCar, veh: veh, Zoo: &ZooVis{}}
		v.exitT = float64(i) * 0.5
		z.Visitors = append(z.Visitors, v)
	}
}

// zooStepReg : la caissière (ou le joueur) encaisse l'entrée du premier de la file.
func (p *Place) zooStepReg(r *ParcReg, dt float64) {
	if len(r.Queue) == 0 || !p.ParcRegManned(r) {
		r.T = 0
		return
	}
	v := r.Queue[0]
	if v.Pos.Dist(r.QueuePos(0)) > 12 {
		return
	}
	r.T += dt * (1 + p.ptsF("pts_caisse"))
	if p.ParcPlayerHelps(r) {
		r.T += dt // le joueur aide la caissière : deux fois plus vite
	}
	if r.T < 2.2 {
		return
	}
	r.T = 0
	r.Queue = r.Queue[1:]
	p.g.earn(p.ZooFee(), r.Pos, p.ID)
	// il note les animaux présents
	zv := v.Zoo
	zv.todo = zv.todo[:0]
	for _, e := range p.Zoo.Encs {
		for _, a := range e.Animals {
			zv.todo = append(zv.todo, a.ID)
		}
	}
	for i := range ZooBuilds { // (et les bâtiments uniques)
		if p.ZooBuildBuilt(i) {
			zv.todo = append(zv.todo, zooBuildID(i))
		}
	}
	v.Pos = V{r.Pos.X, r.Pos.Y - 70}
	p.zooNext(v)
}

// zooPickReg : la caisse ouverte à la file la plus courte.
func (p *Place) zooPickReg(v *Visitor) *ParcReg {
	var best *ParcReg
	bs := math.Inf(1)
	for _, r := range p.Zoo.Regs {
		if !p.ParcRegOpen(r) {
			continue
		}
		sc := float64(len(r.Queue)) + math.Abs(r.Pos.X-v.Pos.X)/400
		if !p.ParcRegManned(r) {
			sc += 8
		}
		if sc < bs {
			best, bs = r, sc
		}
	}
	return best
}

// zooViewAt : où le visiteur se tient pour voir cet animal (sur l'allée, devant la clôture).
func zooViewAt(e *ZooEnc, a *ZooAnimal, look int) V {
	r := e.K.R
	back := ZooMargin + 50 + float64(look%5)*22
	jit := float64(look%7-3) * 18
	switch e.K.Front {
	case 0:
		return V{math.Max(r.X+90, math.Min(r.X+r.W-90, a.Pos.X+jit)), r.Y - back}
	case 1:
		return V{r.X + r.W + back, math.Max(r.Y+90, math.Min(r.Y+r.H-90, a.Pos.Y+jit))}
	case 2:
		return V{math.Max(r.X+90, math.Min(r.X+r.W-90, a.Pos.X+jit)), r.Y + r.H + back}
	}
	return V{r.X - back, math.Max(r.Y+90, math.Min(r.Y+r.H-90, a.Pos.Y+jit))}
}

// zooNext : la suite de la visite (manger, l'animal le plus proche pas encore vu, ou la sortie).
func (p *Place) zooNext(v *Visitor) {
	z := p.Zoo
	zv := v.Zoo
	zv.Eating, zv.Standing, zv.stand = false, false, nil
	if zv.seen >= zooHungryN && p.zooGoEat(v) {
		return
	}
	best, found := 0, false
	var bestAt V
	bd := math.Inf(1)
	keep := zv.todo[:0]
	for _, id := range zv.todo {
		var at V
		if id < 0 { // un bâtiment unique
			at = ZooBuildDoor(-1 - id)
		} else {
			a := z.byID[id]
			if a == nil {
				continue // (mort entre-temps)
			}
			at = a.Pos
		}
		keep = append(keep, id)
		if d := v.Pos.Dist(at); d < bd {
			best, bd, found = id, d, true
			bestAt = at
		}
	}
	zv.todo = keep
	zv.Left = len(keep)
	if !found {
		p.zooLeave(v)
		return
	}
	zv.animal = best
	v.State = vzWalk
	if best < 0 {
		door := bestAt.Add(V{0, float64(v.Look%5-2) * 14})
		v.path = zooRoute(v.Pos, door)
		return
	}
	a := z.byID[best]
	v.path = zooRoute(v.Pos, zooViewAt(z.encOf[best], a, v.Look))
}

// zooGoEat : vers un stand qui a de quoi, dans la zone la plus proche (faux : rien nulle part).
func (p *Place) zooGoEat(v *Visitor) bool {
	cs := []*ZooCourt{p.Zoo.Courts[0], p.Zoo.Courts[1]}
	sort.SliceStable(cs, func(i, j int) bool {
		return v.Pos.Dist(ZooCourtRect(cs[i].Side).C()) < v.Pos.Dist(ZooCourtRect(cs[j].Side).C())
	})
	// le stand d'un coin, s'il est plus près que la zone de restauration qui a de quoi
	var corner *ZooCorner
	cd := math.Inf(1)
	for _, c := range p.Zoo.Corners {
		if c.Open() {
			if d := v.Pos.Dist(c.Buy); d < cd {
				corner, cd = c, d
			}
		}
	}
	for _, c := range cs {
		s := p.zooStandWith(c, nil)
		if s == nil {
			continue
		}
		if corner != nil && cd < v.Pos.Dist(ZooCourtRect(c.Side).C()) {
			break
		}
		v.Zoo.stand = s
		v.State = vzToStand
		v.path = zooRoute(v.Pos, s.Buy())
		return true
	}
	if corner != nil {
		v.Zoo.corner = corner
		v.State = vzToCorner
		v.path = zooRoute(v.Pos, corner.Buy.Add(V{float64(v.Look%7-3) * 16, float64(v.Look%3-1) * 14}))
		return true
	}
	v.Zoo.seen = 0 // (rien à manger : il continue sa visite)
	return false
}

// zooStandWith : un stand ouvert qui a de quoi, au hasard (sauf not).
func (p *Place) zooStandWith(c *ZooCourt, not *ZooStand) *ZooStand {
	var ok []*ZooStand
	for _, s := range c.Stands {
		if s != not && s.Built() && s.St.Stock > 0 && s.Closed <= 0 {
			ok = append(ok, s)
		}
	}
	if len(ok) == 0 {
		return nil
	}
	return ok[p.rng.Intn(len(ok))]
}

// zooLeave : vers la sortie, entre les caisses, puis sa voiture (ou son autocar).
func (p *Place) zooLeave(v *Visitor) {
	v.State = vLeave
	gapX := ZooAvX + float64(v.Look%5-2)*ZooRegGap + ZooRegGap/2
	path := zooRoute(v.Pos, V{ZooAvX, ZooRegY - 150})
	path = append(path, V{gapX, ZooRegY - 40}, V{gapX, roadY - 20}, V{ZooAvX, roadY + 180})
	if s := v.veh; s != nil && s.spot != nil {
		path = append(path, V{ZooAvX, s.spot.Aisle - 40}, V{s.spot.Pos.X, s.spot.Aisle - 40}, s.spot.Pos)
	}
	v.path = path
}

// zooFlee : des voleurs ! Le visiteur s'en va tout de suite.
func (p *Place) zooFlee(v *Visitor) {
	switch v.State {
	case vCar, vLeave, vGone:
		return
	case vRegQ:
		if v.reg != nil {
			for i, o := range v.reg.Queue {
				if o == v {
					v.reg.Queue = append(v.reg.Queue[:i], v.reg.Queue[i+1:]...)
					break
				}
			}
		}
	}
	v.Zoo.Inside, v.Zoo.corner = false, nil
	p.zooFreeSeat(v)
	p.zooLeave(v)
}

func (p *Place) zooFreeSeat(v *Visitor) {
	if s := v.Zoo.seat; s != nil && s.user == v {
		s.user = nil
	}
	v.Zoo.seat = nil
}

// zooVisitorStep : un visiteur du zoo.
func (p *Place) zooVisitorStep(v *Visitor, dt float64) {
	z := p.Zoo
	zv := v.Zoo
	if zv.Snack > 0 {
		zv.Snack = math.Max(0, zv.Snack-dt)
	}
	switch v.State {
	case vCar:
		if v.veh == nil || v.veh.State != 1 {
			return
		}
		v.exitT -= dt
		if v.exitT > 0 {
			return
		}
		s := v.veh.spot
		v.Pos = s.Pos
		v.path = []V{{s.Pos.X, s.Aisle - 40}, {ZooAvX + 40*float64(v.Look%3-1), s.Aisle - 40}, {ZooAvX, roadY + 180}, {ZooAvX, roadY - 20}}
		v.State = vToReg
	case vToReg:
		if v.follow(parcWalk, dt) {
			v.reg = p.zooPickReg(v)
			if v.reg == nil {
				p.zooLeave(v)
				return
			}
			v.reg.Queue = append(v.reg.Queue, v)
			v.State = vRegQ
		}
	case vRegQ:
		if v.reg != nil && len(v.reg.Queue) > 0 && v.reg.Queue[0] != v {
			v.Joy = math.Max(0, v.Joy-parcJoyWait*dt/60)
		}
		for i, o := range v.reg.Queue {
			if o == v {
				v.path = []V{v.reg.QueuePos(i)}
				break
			}
		}
		v.follow(parcWalk*0.8, dt)
	case vzWalk:
		if zv.animal >= 0 && z.byID[zv.animal] == nil { // (il est mort en chemin)
			p.zooNext(v)
			return
		}
		if v.follow(parcWalk, dt) {
			v.State = vzLook
			zv.look = zooLookTime
			if zv.animal < 0 { // il entre dans le bâtiment unique
				zv.look = zooBuildInside
				zv.Inside = true
				p.g.Levels[p.key("visites_uniques")]++
			} else if a := z.byID[zv.animal]; a != nil {
				v.Face = a.Pos.Sub(v.Pos).Norm()
			}
		}
	case vzLook:
		v.Moving = false
		if zv.look -= dt; zv.look > 0 {
			return
		}
		zv.Inside = false
		for i, id := range zv.todo {
			if id == zv.animal {
				zv.todo = append(zv.todo[:i], zv.todo[i+1:]...)
				break
			}
		}
		zv.seen++
		p.zooNext(v)
	case vzToStand:
		if !v.follow(parcWalk, dt) {
			return
		}
		s := zv.stand
		if s.St.Stock <= 0 || s.Closed > 0 { // (vidé entre-temps : un autre stand de la zone, ou tant pis)
			c := z.Courts[s.Side]
			if o := p.zooStandWith(c, s); o != nil {
				zv.stand = o
				v.path = []V{o.Buy()}
				return
			}
			zv.seen = 0
			p.zooNext(v)
			return
		}
		s.St.Stock--
		s.Sold = 0
		z.Sales++
		p.g.earn(p.ZooFoodPrice(s.It), s.St.Body.C().Add(V{0, -60}), p.ID)
		zv.It, zv.Eating = s.It, true
		// une place libre à une table de la zone
		c := z.Courts[s.Side]
		var seat *ZooSeat
		bd := math.Inf(1)
		for _, st := range c.Seats[:p.ZooTables(c.Side)*zooSeats] {
			if st.user == nil {
				if d := v.Pos.Dist(st.Pos); d < bd {
					seat, bd = st, d
				}
			}
		}
		if seat != nil {
			seat.user = v
			zv.seat = seat
			v.State = vzToSeat
			v.path = []V{seat.Pos}
			return
		}
		zv.Standing = true
		zv.eatT = zooEatStand
		v.State = vzEat
		v.Face = V{0, 1}
	case vzToCorner:
		if !v.follow(parcWalk, dt) {
			return
		}
		c := zv.corner
		zv.corner = nil
		zv.seen = 0
		if c != nil && c.Open() { // il achète et repart en mangeant
			its := zooCornerItems(c.K)
			it := its[p.rng.Intn(len(its))]
			c.Sold = 0
			z.Sales++
			p.g.Levels[p.key("ventes_coins")]++
			p.g.earn(p.ZooCornerPrice(it), c.St.Body.C(), p.ID)
			zv.It, zv.Snack = it, zooEatSeat
		}
		p.zooNext(v)
	case vzToSeat:
		if v.follow(parcWalk, dt) {
			zv.eatT = zooEatSeat
			v.State = vzEat
			v.Face = V{0, 1}
			if st := zv.seat; st != nil { // (face à la table)
				v.Face = V{0, math.Copysign(1, st.T.Y-st.Pos.Y)}
			}
		}
	case vzEat:
		v.Moving = false
		if zv.eatT -= dt; zv.eatT > 0 {
			return
		}
		p.zooFreeSeat(v)
		zv.seen = 0
		if zv.Standing { // mécontent : il saute les 5 animaux les plus proches
			for k := 0; k < zooSkipN && len(zv.todo) > 0; k++ {
				bi, bd := -1, math.Inf(1)
				for i, id := range zv.todo {
					if a := z.byID[id]; a != nil {
						if d := v.Pos.Dist(a.Pos); d < bd {
							bi, bd = i, d
						}
					}
				}
				if bi < 0 {
					break
				}
				zv.todo = append(zv.todo[:bi], zv.todo[bi+1:]...)
			}
		}
		p.zooNext(v)
	case vLeave:
		if v.follow(parcWalk, dt) {
			v.State = vGone
			p.Served++
			p.g.Stats.Served++
			if veh := v.veh; veh != nil {
				z.cars[veh]--
				if z.cars[veh] <= 0 {
					delete(z.cars, veh)
					p.zooDepart(veh)
				}
			}
		}
	}
}

// zooDepart : tout le monde est remonté, la voiture (ou l'autocar) repart.
func (p *Place) zooDepart(veh *Vehicle) {
	veh.State, veh.Rider = 2, true
	s := veh.spot
	if veh.Kind == VBus {
		veh.path = []V{{s.Pos.X + 160, ParcBusY}, {s.Pos.X + 460, laneE}, {ZooW + 450, laneE}}
		return
	}
	ex := p.ParcExitX()
	veh.path = []V{{s.Pos.X, s.Aisle}, {ex, s.Aisle}, {ex, laneE}, {ZooW + 300, laneE}}
}

// ---------------------------------------------------------------- sauvegarde

// ZooVisitorSave : un visiteur déjà entré (le zoo fermé, il est « en pause »).
type ZooVisitorSave struct {
	Car  int
	Look int
	Bus  bool `json:",omitempty"`
	Left int  // animaux qu'il lui reste à voir
	Seen int  `json:",omitempty"`
	Pos  V
}

func (p *Place) zooSaveVisitors() []ZooVisitorSave {
	cars := map[*Vehicle]int{}
	var out []ZooVisitorSave
	for _, v := range p.Zoo.Visitors {
		if v.State < vzWalk {
			continue
		}
		c, ok := cars[v.veh]
		if !ok {
			c = len(cars)
			cars[v.veh] = c
		}
		out = append(out, ZooVisitorSave{Car: c, Look: v.Look, Bus: v.veh != nil && v.veh.Kind == VBus, Left: len(v.Zoo.todo), Seen: v.Zoo.seen, Pos: v.Pos})
	}
	return out
}

// zooRestoreVisitors : à ton retour, les visiteurs reprennent leur visite (des animaux au
// hasard parmi ceux présents, autant qu'il leur en restait).
func (p *Place) zooRestoreVisitors(vs []ZooVisitorSave) {
	z := p.Zoo
	var ids []int
	z.byID, z.encOf = map[int]*ZooAnimal{}, map[int]*ZooEnc{}
	for _, e := range z.Encs {
		for _, a := range e.Animals {
			ids = append(ids, a.ID)
			z.byID[a.ID], z.encOf[a.ID] = a, e
		}
	}
	for i := range ZooBuilds {
		if p.ZooBuildBuilt(i) {
			ids = append(ids, zooBuildID(i))
		}
	}
	cars := map[int]*Vehicle{}
	for _, s := range vs {
		veh, ok := cars[s.Car]
		if !ok && s.Bus {
			for _, b := range z.Bays {
				if !b.used {
					b.used = true
					veh = &Vehicle{Kind: VBus, Look: s.Look, State: 1, Pos: b.Pos, Dir: V{1, 0}, spot: b, speed: 260}
					p.Vehicles = append(p.Vehicles, veh)
					break
				}
			}
			ok = veh != nil
			cars[s.Car] = veh
		}
		if !ok {
			for _, sp := range p.Parks[:p.ParcParkTotal()] {
				if !sp.used {
					sp.used = true
					veh = &Vehicle{Kind: VCar, Look: s.Look, State: 1, Pos: sp.Pos, Dir: V{0, 1}, spot: sp, speed: 320}
					p.Vehicles = append(p.Vehicles, veh)
					break
				}
			}
			cars[s.Car] = veh
		}
		if veh == nil {
			continue
		}
		z.cars[veh]++
		v := &Visitor{Pos: s.Pos, Look: s.Look, Joy: 60, veh: veh, Zoo: &ZooVis{seen: s.Seen}}
		perm := p.rng.Perm(len(ids))
		for _, i := range perm[:min(len(perm), s.Left)] {
			v.Zoo.todo = append(v.Zoo.todo, ids[i])
		}
		z.Visitors = append(z.Visitors, v)
		p.zooNext(v)
	}
}

// ZooAtTable : le visiteur mange assis à une table de pique-nique (le centre de la table).
func (v *Visitor) ZooAtTable() (V, bool) {
	if zv := v.Zoo; zv != nil && zv.Eating && zv.seat != nil && v.State == vzEat {
		return zv.seat.T, true
	}
	return V{}, false
}
