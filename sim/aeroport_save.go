package sim

// La sauvegarde de l'aéroport (31/12, demande : « comme le centre aquatique, le zoo, le parc d'attractions : rien
// hors ligne. On revient et c'est comme c'était quand on était parti ») : les passagers (où ils en sont, leur file,
// leur siège, leur valise, leurs achats), les avions, la navette, les valises sur le tapis, les pannes et les
// réparateurs. Rien n'avance jeu fermé.

// AirSave : l'aéroport figé.
type AirSave struct {
	Pax    []AirPaxSave `json:",omitempty"`
	DeskQ  [][]int      `json:",omitempty"` // les files (des numéros de passagers, dans l'ordre)
	ScanQ  [][]int      `json:",omitempty"`
	GateQ  [][]int      `json:",omitempty"`
	PayQ   []int        `json:",omitempty"`
	Planes []AirPlane   `json:",omitempty"`
	Bus    AirBus
	Belt   []AirBag       `json:",omitempty"`
	Breaks []AirBreakSave `json:",omitempty"`
	Fixers []AirFixerSave `json:",omitempty"`
	Fret   []FretPlane    `json:",omitempty"` // (30/12) les avions de fret
}

// AirPaxSave : un passager.
type AirPaxSave struct {
	Look    int
	Pos     V
	Face    V       `json:",omitempty"`
	Bag     uint32  `json:",omitempty"`
	State   int     `json:",omitempty"`
	T       float64 `json:",omitempty"`
	Desk    int
	Scan    int
	Gate    int
	Seat    int
	Smug    Item
	Caught  bool    `json:",omitempty"`
	Arrival bool    `json:",omitempty"`
	Flee    bool    `json:",omitempty"`
	Want    []int   `json:",omitempty"`
	Got     []Item  `json:",omitempty"`
	Path    []V     `json:",omitempty"`
	Wait    float64 `json:",omitempty"`
}

// AirBreakSave : une panne (Fixer : le numéro de son réparateur, −1 : personne).
type AirBreakSave struct {
	Kind, K int
	Fix     float64
	Fixer   int
}

// AirFixerSave : un réparateur.
type AirFixerSave struct {
	Pos, Face V
	Z         int
	Working   bool `json:",omitempty"`
	Path      []V  `json:",omitempty"`
}

func (p *Place) airSave() *AirSave {
	a := p.Air
	s := &AirSave{Bus: a.Bus, Belt: a.Belt}
	idx := map[*AirPax]int{}
	for _, c := range a.Pax {
		if c.State == apGone {
			continue
		}
		idx[c] = len(s.Pax)
		s.Pax = append(s.Pax, AirPaxSave{Look: c.A.Look, Pos: c.A.Pos, Face: c.A.Face, Bag: c.Bag, State: c.State, T: c.T,
			Desk: c.Desk, Scan: c.Scan, Gate: c.Gate, Seat: c.Seat, Smug: c.Smug, Caught: c.Caught, Arrival: c.Arrival,
			Flee: c.Flee, Want: c.Want, Got: c.Got, Path: c.path, Wait: c.wait})
	}
	q := func(l []*AirPax) []int {
		out := []int{}
		for _, c := range l {
			if i, ok := idx[c]; ok {
				out = append(out, i)
			}
		}
		return out
	}
	for k := range a.deskQ {
		s.DeskQ = append(s.DeskQ, q(a.deskQ[k]))
	}
	for k := range a.scanQ {
		s.ScanQ = append(s.ScanQ, q(a.scanQ[k]))
	}
	for k := range a.gateQ {
		s.GateQ = append(s.GateQ, q(a.gateQ[k]))
	}
	s.PayQ = q(a.payQ)
	for _, pl := range a.Planes {
		s.Planes = append(s.Planes, *pl)
	}
	for _, pl := range a.Fret {
		s.Fret = append(s.Fret, *pl)
	}
	fx := map[*AqFixer]int{}
	for i, f := range a.Fixers {
		fx[f] = i
		s.Fixers = append(s.Fixers, AirFixerSave{Pos: f.Pos, Face: f.Face, Z: f.Z, Working: f.Working, Path: f.path})
	}
	for _, b := range a.Breaks {
		n := -1
		if b.Fixer != nil {
			n = fx[b.Fixer]
		}
		s.Breaks = append(s.Breaks, AirBreakSave{Kind: b.Kind, K: b.K, Fix: b.Fix, Fixer: n})
	}
	return s
}

// airRestore : à ton retour, tout est comme tu l'as laissé.
func (p *Place) airRestore(s *AirSave) {
	if s == nil {
		return
	}
	a := p.Air
	a.Pax = nil
	a.payQ = nil
	a.deskQ = [AirDesks][]*AirPax{}
	a.scanQ = [AirScans][]*AirPax{}
	a.gateQ = [AirGates][]*AirPax{}
	a.seat = [AirGates][AirSeats]*AirPax{}
	in := func(v, n int) int { // (un numéro hors des bornes : aucun)
		if v < 0 || v >= n {
			return -1
		}
		return v
	}
	for _, c := range s.Pax {
		x := &AirPax{A: &Agent{Kind: WorkerAgent, Pos: c.Pos, Face: c.Face, Look: c.Look}, Woman: c.Look%2 == 0, Bag: c.Bag,
			State: c.State, T: c.T, Desk: in(c.Desk, AirDesks), Scan: in(c.Scan, AirScans), Gate: in(c.Gate, AirGates),
			Seat: in(c.Seat, AirSeats), Smug: c.Smug, Caught: c.Caught, Arrival: c.Arrival, Flee: c.Flee, Got: c.Got,
			path: c.Path, wait: c.Wait}
		for _, w := range c.Want {
			if w >= 0 && w < AirShelves {
				x.Want = append(x.Want, w)
			}
		}
		if x.State < apBus || (x.State >= apGone && x.State != apClaim) {
			x.State = apGone
		}
		if x.Gate >= 0 && x.Seat >= 0 && a.seat[x.Gate][x.Seat] == nil {
			a.seat[x.Gate][x.Seat] = x
		} else {
			x.Seat = -1
		}
		a.Pax = append(a.Pax, x)
	}
	q := func(l []int) []*AirPax {
		var out []*AirPax
		for _, i := range l {
			if i >= 0 && i < len(a.Pax) {
				out = append(out, a.Pax[i])
			}
		}
		return out
	}
	for k := 0; k < len(s.DeskQ) && k < AirDesks; k++ {
		a.deskQ[k] = q(s.DeskQ[k])
	}
	for k := 0; k < len(s.ScanQ) && k < AirScans; k++ {
		a.scanQ[k] = q(s.ScanQ[k])
	}
	for k := 0; k < len(s.GateQ) && k < AirGates; k++ {
		a.gateQ[k] = q(s.GateQ[k])
	}
	a.payQ = q(s.PayQ)
	// un passager qui attend dans une file absente de la sauvegarde (abîmée) : il repart, pour ne pas rester bloqué
	for _, c := range a.Pax {
		lost := (c.State == apDesk && (c.Desk < 0 || qIndex(a.deskQ[c.Desk], c) < 0)) ||
			((c.State == apScan || c.State == apToScan || c.State == apCaught) && (c.Scan < 0 || qIndex(a.scanQ[c.Scan], c) < 0)) ||
			(c.State == apBoard && (c.Gate < 0 || qIndex(a.gateQ[c.Gate], c) < 0)) ||
			(c.State == apPay && qIndex(a.payQ, c) < 0)
		if lost {
			p.airLeave(c)
		}
	}
	for k := 0; k < len(s.Fret) && k < FretPlanes; k++ {
		pl := s.Fret[k]
		if pl.State < frPark || pl.State > frIn {
			pl.State, pl.T = frPark, 0
		}
		*a.Fret[k] = pl
	}
	for k := 0; k < len(s.Planes) && k < AirGates; k++ {
		pl := s.Planes[k]
		*a.Planes[k] = pl
	}
	a.Bus = s.Bus
	a.Belt = s.Belt
	a.Fixers = nil
	for i, f := range s.Fixers {
		if i >= p.airFixLv() {
			break
		}
		a.Fixers = append(a.Fixers, &AqFixer{I: i, Pos: f.Pos, Face: f.Face, Z: f.Z, Working: f.Working, path: f.Path})
	}
	a.Breaks = nil
	for _, b := range s.Breaks {
		if b.K < 0 || (b.Kind == AirBrDesk && b.K >= AirDesks) || (b.Kind == AirBrScan && b.K >= AirScans) || (b.Kind == AirBrGate && b.K >= AirGates) {
			continue
		}
		nb := &AirBreak{Kind: b.Kind, K: b.K, Fix: b.Fix}
		if b.Fixer >= 0 && b.Fixer < len(a.Fixers) {
			nb.Fixer = a.Fixers[b.Fixer]
		}
		a.Breaks = append(a.Breaks, nb)
	}
	for _, f := range a.Fixers { // (un réparateur sans panne : il rentre à l'atelier)
		if f.Z >= 0 && p.airFixerBreak(f) == nil && len(f.path) == 0 {
			f.Z = -1
			f.Working = false
			f.path = append(airFixRoute(f.Pos, AirFixDoor()), AirFixRest(f.I))
		}
	}
}
