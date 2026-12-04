package sim

import "math"

// LES SCOOTERS DE LA PIZZERIA (étape 3, 5/12, demande). Ils s'achètent un par un, garés sur le
// trottoir devant la pizzeria, chacun avec son livreur. Seuls les livreurs reçoivent les commandes
// par téléphone (une bulle au-dessus d'eux), jamais deux à la fois : un scooter libre reçoit un
// appel 1 à 3 minutes après son retour. Une commande : 1 à 10 pizzas. Les serveurs (ou le joueur)
// les apportent du comptoir au scooter, comme à une table. Chargé, il part : la livraison prend
// la moitié du trajet (5 minutes aller-retour au départ ; les points d'école l'accéléreront). Le
// client paie tout si sa commande arrive au plus 8 minutes après son appel, rien après 20 minutes
// (entre les deux, de moins en moins).

const (
	ScWaitCall = iota // attend un appel
	ScWaitFood        // commande reçue : on charge le coffre
	ScAway            // en livraison
)

const (
	scooterTripBase = 300.0  // aller-retour, en secondes
	ScooterFull     = 480.0  // payée entière jusqu'à 8 minutes après l'appel
	ScooterZero     = 1200.0 // plus rien à partir de 20 minutes
	ScooterMax      = 8      // scooters au plus
	scooterCallA    = 60.0   // un appel 1 à 3 minutes après le retour
	scooterCallB    = 180.0
)

// scooterCosts : les scooters, de plus en plus chers (avant le coefficient du lieu).
var scooterCosts = []float64{15000, 22000, 32000, 45000, 65000, 90000, 125000, 175000}

// Scooter : un scooter, son livreur et sa commande.
type Scooter struct {
	Idx   int
	St    *Station // son achat (Unlock « scooter_i »)
	Bay   V        // sa place sur le trottoir
	State int
	T     float64 // ScWaitCall : temps avant l'appel ; ScWaitFood : depuis l'appel ; ScAway : depuis le départ
	Call  float64 // ScAway : temps entre l'appel et le départ
	Wants []Item  // ce qu'il reste à charger
	Got   []Item  // ce qui est dans le coffre
	Paid  bool    // ScAway : la livraison est faite (payée)
}

// ServeAt : là où le serveur se tient pour charger le coffre (à gauche du scooter).
func (sc *Scooter) ServeAt() V { return V{sc.Bay.X - 70, sc.Bay.Y} }

// Zone : là où le joueur arrêté charge le coffre.
func (sc *Scooter) Zone() Rect { return Rect{sc.Bay.X - 110, sc.Bay.Y - 60, 220, 120} }

// Built : le scooter est acheté.
func (sc *Scooter) Built() bool { return sc.St != nil && sc.St.Built }

// ScooterTrip : la durée d'un aller-retour (+3 % de vitesse par point « Scooters : vitesse »).
func (p *Place) ScooterTrip() float64 { return scooterTripBase / (1 + 3*p.ptsF("pts_scoot_vit")) }

// Elapsed : le temps écoulé depuis l'appel (pour la bulle et le paiement).
func (sc *Scooter) Elapsed() float64 {
	switch sc.State {
	case ScWaitFood:
		return sc.T
	case ScAway:
		return sc.Call + sc.T
	}
	return 0
}

// ScooterPay : la part du prix payée pour une commande livrée tant de secondes après l'appel.
func ScooterPay(el float64) float64 {
	return math.Max(0, math.Min(1, (ScooterZero-el)/(ScooterZero-ScooterFull)))
}

// AwayProgress : avancement de la livraison (0 au départ, 1 au retour).
func (p *Place) AwayProgress(sc *Scooter) float64 { return math.Min(1, sc.T/p.ScooterTrip()) }

// addScooters : les places et les achats des scooters (sur le trottoir, de part et d'autre de la porte).
func addScooters(p *Place) {
	cp := p.Crep
	for i := 0; i < ScooterMax; i++ {
		x := CrepDoorX - 340 - float64(i/2)*240
		if i%2 == 1 {
			x = CrepDoorX + 340 + float64(i/2)*240
		}
		id := "scooter_" + itoa(i+1)
		bay := V{x, CrepBotY + 80}
		st := &Station{ID: id, Name: "Scooter", Kind: Trash, Unlock: id}
		st.Body = Rect{x - 70, bay.Y - 30, 140, 60}
		st.Zone = Rect{-1000, -1000, 0, 0}
		p.Stations = append(p.Stations, st)
		sc := &Scooter{Idx: i, St: st, Bay: bay, T: -1} // (T < 0 : le premier appel sera tiré au sort)
		cp.Scooters = append(cp.Scooters, sc)
		u := &Unlock{ID: id, Name: "Scooter " + itoa(i+1), Cost: scooterCosts[i], Zone: Rect{x - 90, bay.Y - 55, 180, 110},
			Hint: "Un livreur et son scooter : il reçoit des commandes par téléphone et les livre."}
		if i > 0 {
			prev := "scooter_" + itoa(i)
			u.Requires = func() bool { v := p.unlock(prev); return v != nil && v.Done }
		} else {
			u.Requires = func() bool { return p.crepPostes() > 0 } // (une première pizza d'abord)
		}
		p.Unlocks = append(p.Unlocks, u)
	}
}

// stepScooters : les appels, les départs, les livraisons, les retours.
func (p *Place) stepScooters(dt float64, robbed bool) {
	g := p.g
	for _, sc := range p.Crep.Scooters {
		if !sc.Built() {
			continue
		}
		switch sc.State {
		case ScWaitCall:
			if robbed || p.Burning() {
				continue // (pendant un vol ou un incendie, le téléphone ne sonne pas)
			}
			if sc.T < 0 {
				sc.T = scooterCallA + (scooterCallB-scooterCallA)*p.rand()
			}
			sc.T -= dt
			if sc.T <= 0 {
				var menu []Item
				for _, it := range Pizzas {
					if p.crepMade(it) {
						menu = append(menu, it)
					}
				}
				if len(menu) == 0 {
					sc.T = 10
					continue
				}
				n := 1 + p.rng.Intn(10)
				sc.Wants, sc.Got = nil, nil
				for k := 0; k < n; k++ {
					sc.Wants = append(sc.Wants, menu[p.rng.Intn(len(menu))])
				}
				sc.State, sc.T = ScWaitFood, 0
				g.emit(Event{Kind: EvLevel, Pos: sc.Bay, Place: p.ID})
			}
		case ScWaitFood:
			sc.T += dt
			if len(sc.Wants) == 0 {
				sc.State, sc.Call, sc.T, sc.Paid = ScAway, sc.T, 0, false
			}
		case ScAway:
			sc.T += dt
			trip := p.ScooterTrip()
			if !sc.Paid && sc.T >= trip/2 {
				sc.Paid = true
				p.scooterDeliver(sc)
			}
			if sc.T >= trip {
				sc.State, sc.Got = ScWaitCall, nil
				sc.T = scooterCallA + (scooterCallB-scooterCallA)*p.rand()
			}
		}
	}
}

// scooterDeliver : la commande arrive chez le client : il paie selon le temps d'attente.
func (p *Place) scooterDeliver(sc *Scooter) {
	g := p.g
	total := 0.0
	for _, it := range sc.Got {
		total += Items[it].Price
	}
	f := ScooterPay(sc.Elapsed())
	total *= g.priceMult(p) * p.SellMult * f
	g.Stats.Served++
	p.Served++
	g.Levels[p.key("livrees")]++ // (le badge des livraisons)
	if total > 0 {
		g.earn(total, sc.Bay, p.ID)
	} else {
		g.emit(Event{Kind: EvAngry, Pos: sc.Bay, Place: p.ID})
	}
}

// scooterLoad : on charge le coffre avec ce qu'on porte (ce que la commande attend) ; renvoie le reste.
func (p *Place) scooterLoad(sc *Scooter, carry []Item) []Item {
	var keep []Item
	for _, it := range carry {
		done := false
		for i, w := range sc.Wants {
			if w == it {
				sc.Wants = append(sc.Wants[:i], sc.Wants[i+1:]...)
				sc.Got = append(sc.Got, it)
				done = true
				break
			}
		}
		if !done {
			keep = append(keep, it)
		}
	}
	return keep
}

// scooterStillNeeded : ce que le scooter attend encore, moins ce que des serveurs lui apportent.
func (p *Place) scooterStillNeeded(sc *Scooter) []Item {
	coming := map[Item]int{}
	for _, w := range p.Crep.Waiters {
		if w.task != 4 || w.sc != sc {
			continue
		}
		for _, st := range w.stops {
			coming[st.it]++
		}
		for _, it := range w.A.Carry {
			coming[it]++
		}
	}
	var need []Item
	for _, it := range sc.Wants {
		if coming[it] > 0 {
			coming[it]--
			continue
		}
		need = append(need, it)
	}
	return need
}

// scooterToServe : le scooter qui attend depuis le plus longtemps quelque chose de prêt au comptoir.
func (p *Place) scooterToServe() (*Scooter, []Item) {
	var best *Scooter
	var bestNeed []Item
	for _, sc := range p.Crep.Scooters {
		if !sc.Built() || sc.State != ScWaitFood {
			continue
		}
		need := p.scooterStillNeeded(sc)
		for _, it := range need {
			if n, _ := p.crepAvail(it); n > 0 {
				if best == nil || sc.T > best.T {
					best, bestNeed = sc, need
				}
				break
			}
		}
	}
	return best, bestNeed
}

// scooterPlayer : le joueur arrêté près d'un scooter y charge ce qu'il porte.
func (p *Place) scooterPlayer(pl *Agent) {
	for _, sc := range p.Crep.Scooters {
		if sc.Built() && sc.State == ScWaitFood && len(pl.Carry) > 0 && sc.Zone().Has(pl.Pos) {
			pl.Carry = p.scooterLoad(sc, pl.Carry)
		}
	}
}

// ScooterSave : un scooter dans la sauvegarde.
type ScooterSave struct {
	I     int
	State int
	T     float64
	Call  float64 `json:",omitempty"`
	Wants []Item  `json:",omitempty"`
	Got   []Item  `json:",omitempty"`
	Paid  bool    `json:",omitempty"`
}

func (p *Place) saveScooters() []ScooterSave {
	var out []ScooterSave
	for _, sc := range p.Crep.Scooters {
		if sc.Built() {
			out = append(out, ScooterSave{I: sc.Idx, State: sc.State, T: sc.T, Call: sc.Call, Wants: sc.Wants, Got: sc.Got, Paid: sc.Paid})
		}
	}
	return out
}

func (p *Place) restoreScooters(ss []ScooterSave) {
	for _, s := range ss {
		if s.I < 0 || s.I >= len(p.Crep.Scooters) {
			continue
		}
		sc := p.Crep.Scooters[s.I]
		sc.State, sc.T, sc.Call, sc.Wants, sc.Got, sc.Paid = s.State, s.T, s.Call, s.Wants, s.Got, s.Paid
	}
}
