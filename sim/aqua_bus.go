package sim

import "ville/tr"

// Les cars du centre aquatique : un événement (tiré au sort comme une commande) fait venir
// 20 personnes d'un lieu qu'on possède : les élèves de l'école (avec leurs professeurs), les
// pompiers, les policiers ou les surveillants de la prison. Ils ne vont qu'au grand bassin,
// passent devant les autres visiteurs, ne comptent pas dans le maximum, et paient l'entrée.
// Grand bassin fermé (ou en panne) : pas de car.

const (
	AqBusN      = 20 // personnes par car
	aqBusLaps   = 4  // longueurs de bassin chacun
	AqBusSchool = 1
	AqBusFire   = 2
	AqBusPolice = 3
	AqBusGuards = 4
)

// aqBusFrom : le lieu d'où vient chaque car.
var aqBusFrom = map[int]string{AqBusSchool: "ecole", AqBusFire: "caserne", AqBusPolice: "commissariat", AqBusGuards: "prison"}

// aqBusKinds : les cars possibles (le lieu d'où ils viennent est acheté).
func (g *Game) aqBusKinds() []int {
	var ks []int
	for k := AqBusSchool; k <= AqBusGuards; k++ {
		if q := g.Place(aqBusFrom[k]); q != nil && q.Owned {
			ks = append(ks, k)
		}
	}
	return ks
}

// aqBusEvent : l'événement du centre aquatique (nil : pas de car possible).
func (g *Game) aqBusEvent() []eventGroup {
	p := g.Place("aqua")
	if p == nil || !p.Owned || !p.AqOpen(AqGrand) || p.AqVests() == 0 || p.aqFreeBay() == nil {
		return nil
	}
	// (30/12, demande : chaque car est un évènement à part, de poids 50, comme une commande de son lieu)
	var gs []eventGroup
	for _, k := range g.aqBusKinds() {
		gs = append(gs, eventGroup{poids: poidsGroupe, act: func() { p.aqBusArrive(k) }})
	}
	return gs
}

func (p *Place) aqFreeBay() *PSpot {
	for _, b := range p.Aq.Bays {
		if !b.used {
			return b
		}
	}
	return nil
}

// aqBusArrive : le car arrive à l'aire des cars.
func (p *Place) aqBusArrive(kind int) {
	a := p.Aq
	bay := p.aqFreeBay()
	if bay == nil {
		return
	}
	bay.used = true
	a.Buses++
	p.g.Levels["aqua.car_"+itoa(kind)]++
	veh := &Vehicle{Kind: VBus, Look: p.rng.Intn(1 << 20), Rider: true, spot: bay, speed: 260}
	veh.Pos = V{-450, laneE}
	veh.path = []V{{bay.Pos.X - 420, laneE}, {bay.Pos.X - 120, ParcBusY}, bay.Pos}
	veh.Dir = V{1, 0}
	p.Vehicles = append(p.Vehicles, veh)
	a.cars[veh] = AqBusN
	for i := 0; i < AqBusN; i++ {
		age := AqAdult
		if kind == AqBusSchool {
			age = AqKid
			if i%3 == 0 {
				age = AqTeen
			}
		}
		b := &Bather{Pos: bay.Pos, Look: p.rng.Intn(1 << 20), Age: age, State: bCar, veh: veh, Z: -1, Bus: kind}
		b.exitT = 0.4 + float64(i)*0.35
		a.Bathers = append(a.Bathers, b)
	}
	who := map[int]string{
		AqBusSchool: "Un car de l'école arrive au centre aquatique : 20 élèves et leurs professeurs pour le grand bassin !",
		AqBusFire:   "Un car de pompiers arrive au centre aquatique : 20 nageurs pour le grand bassin !",
		AqBusPolice: "Un car de policiers arrive au centre aquatique : 20 nageurs pour le grand bassin !",
		AqBusGuards: "Un car de surveillants de la prison arrive au centre aquatique : 20 nageurs pour le grand bassin !",
	}[kind]
	p.g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: bay.Pos, Text: tr.T(who)})
}

// AqSchoolSwim : des élèves (venus en car) nagent dans le grand bassin : leurs professeurs
// sont dans l'eau avec eux (pour le dessin ; ils ne prennent pas de place).
func (p *Place) AqSchoolSwim() bool {
	for _, l := range p.Aq.Zones[AqGrand].Lanes {
		for _, b := range l.Occ {
			if b.Bus == AqBusSchool {
				return true
			}
		}
	}
	return false
}
