package sim

import (
	"math"

	"ville/tr"
)

// Les pannes de l'aéroport (31/12 : « Ajouter les pannes », comme au centre aquatique) : un comptoir, un portique ou
// une passerelle qui sert peut tomber en panne. Un comptoir ou un portique en panne ne sert plus (sa file va à un
// autre, s'il y en a un d'ouvert) ; une passerelle en panne arrête l'embarquement de sa porte (l'avion attend). Un
// réparateur, parti de l'atelier de maintenance (en bas à droite du hall), va la réparer : 5 minutes au départ ;
// plus vite avec les points d'école « Réparateurs », deux fois plus vite quand le joueur se tient à côté de lui.
// Les pannes ne sont pas gardées dans la sauvegarde (l'aéroport n'est ouvert que quand on joue).

const (
	AirFixMax    = 5      // réparateurs au plus
	airFixTime   = 300.0  // durée d'une réparation (secondes)
	airBreakMean = 2400.0 // une installation qui sert tombe en panne en moyenne toutes les 40 minutes
	airFixWalk   = 200.0

	AirBrDesk = 0 // un comptoir
	AirBrScan = 1 // un portique
	AirBrGate = 2 // une passerelle
)

// AirShopRoom : l'atelier de maintenance (en bas à droite du hall) ; sa porte donne à gauche.
func AirFixRoom() Rect         { return Rect{4780, 1060, 470, 440} }
func AirFixDoor() V            { return V{4760, 1280} }
func AirFixRest(i int) V       { return V{4850 + float64(i)*90, 1250} }
func AirFixSpotRect() Rect     { return Rect{4930, 1320, 160, 120} }
func (p *Place) airFixLv() int { return min(AirFixMax, p.airLv("reparateurs")) }

// AirBreak : une panne en cours.
type AirBreak struct {
	Kind, K int
	Fix     float64 // la réparation déjà faite (secondes)
	Fixer   *AqFixer
}

// AirFixPos : où le réparateur travaille.
func AirFixPos(kind, k int) V {
	switch kind {
	case AirBrDesk:
		return V{AirDeskX(k) + 135, AirDeskY + 40}
	case AirBrScan:
		return V{AirScanX(k) - 110, AirSecY + 60}
	}
	return V{AirGateX(k) - 80, AirY0 + 40}
}

// AirBroken : cette installation est en panne.
func (p *Place) AirBroken(kind, k int) bool { return p.airBreak(kind, k) != nil }

func (p *Place) airBreak(kind, k int) *AirBreak {
	for _, b := range p.Air.Breaks {
		if b.Kind == kind && b.K == k {
			return b
		}
	}
	return nil
}

// AirFixF : où en est la réparation (0 à 1 ; −1 : pas en panne).
func (p *Place) AirFixF(kind, k int) float64 {
	if b := p.airBreak(kind, k); b != nil {
		return math.Min(1, b.Fix/airFixTime)
	}
	return -1
}

// AirFixers : les réparateurs embauchés.
func (p *Place) AirFixers() []*AqFixer { return p.Air.Fixers }

// AirFixerHelped : le joueur se tient à côté de ce réparateur au travail (il va deux fois plus vite).
func (p *Place) AirFixerHelped(f *AqFixer) bool {
	pl := p.g.Player
	return f.Working && p.g.Cur == p && pl != nil && pl.Pos.Dist(f.Pos) < HelpDist
}

// AirBreakName : le nom de l'installation en panne.
func AirBreakName(kind, k int) string {
	switch kind {
	case AirBrDesk:
		return tr.F("Comptoir {n}", "n", itoa(k+1))
	case AirBrScan:
		return tr.F("Portique {n}", "n", itoa(k+1))
	}
	return tr.F("Passerelle {n}", "n", itoa(k+1))
}

// airFixRoute : un chemin de from à to ; il passe par la sortie des arrivées pour franchir le mur de la sûreté.
func airFixRoute(from, to V) []V {
	var path []V
	if (from.Y < AirSecY) != (to.Y < AirSecY) {
		a, b := V{AirExitX, AirSecY + 110}, V{AirExitX, AirSecY - 90}
		if from.Y < AirSecY {
			a, b = b, a
		}
		path = append(path, a, b)
	}
	return append(path, to)
}

// airStepFix : les pannes et les réparateurs.
func (p *Place) airStepFix(dt float64) {
	a := p.Air
	g := p.g
	for len(a.Fixers) < p.airFixLv() {
		i := len(a.Fixers)
		f := &AqFixer{I: i, Z: -1, Pos: AirFixRest(i), Face: V{0, 1}}
		a.Fixers = append(a.Fixers, f)
		g.emit(Event{Kind: EvHire, Pos: f.Pos})
	}
	// les pannes : une installation qui sert
	try := func(kind, k int, busy bool) {
		if !busy || p.AirBroken(kind, k) || p.rand() >= dt/airBreakMean {
			return
		}
		a.Breaks = append(a.Breaks, &AirBreak{Kind: kind, K: k})
		p.airBreakReroute(kind, k)
		name := AirBreakName(kind, k)
		txt := tr.F("Panne : « {zone} » ne marche plus le temps de la réparation.", "zone", name)
		if p.airFixLv() == 0 {
			txt = tr.F("Panne : « {zone} » ne marche plus. Embauche un réparateur (atelier de maintenance) !", "zone", name)
		}
		g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: AirFixPos(kind, k), Text: txt})
	}
	for k := 0; k < AirDesks; k++ {
		try(AirBrDesk, k, p.AirDeskStaffed(k) && len(a.deskQ[k]) > 0)
	}
	for k := 0; k < AirScans; k++ {
		try(AirBrScan, k, p.AirScanStaffed(k) && len(a.scanQ[k]) > 0)
	}
	for k := 0; k < AirGates; k++ {
		try(AirBrGate, k, p.AirGateStaffed(k) && a.Planes[k].State == plBoard)
	}
	// les réparateurs
	for _, f := range a.Fixers {
		if f.Z < 0 && len(f.path) == 0 {
			if b := p.airFixPick(f); b != nil {
				f.path = airFixRoute(f.Pos, AirFixPos(b.Kind, b.K))
				if f.Pos.X > AirFixDoor().X { // (il sort de l'atelier)
					f.path = append([]V{AirFixDoor()}, f.path...)
				}
			}
		}
		if len(f.path) > 0 {
			f.Working = false
			airFixWalkStep(f, dt)
			continue
		}
		b := p.airFixerBreak(f)
		if b == nil {
			f.Working, f.Moving = false, false
			f.Face = V{0, 1}
			f.Z = -1
			continue
		}
		f.Working = true
		f.Face = V{0, -1}
		sp := 1 + p.ptsF("pts_repar")
		if p.AirFixerHelped(f) {
			sp *= 2
		}
		b.Fix += dt * sp
		if b.Fix < airFixTime {
			continue
		}
		p.airRemoveBreak(b)
		g.Levels[p.key("reparations")]++
		g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: f.Pos, Text: tr.F("« {zone} » est réparé !", "zone", AirBreakName(b.Kind, b.K))})
		f.Z, f.Working = -1, false
		if nb := p.airFixPick(f); nb != nil { // une autre panne : il y va directement
			f.path = airFixRoute(f.Pos, AirFixPos(nb.Kind, nb.K))
		} else {
			f.path = append(airFixRoute(f.Pos, AirFixDoor()), AirFixRest(f.I))
		}
	}
}

func (p *Place) airFixerBreak(f *AqFixer) *AirBreak {
	for _, b := range p.Air.Breaks {
		if b.Fixer == f {
			return b
		}
	}
	return nil
}

func (p *Place) airRemoveBreak(b *AirBreak) {
	a := p.Air
	out := a.Breaks[:0]
	for _, x := range a.Breaks {
		if x != b {
			out = append(out, x)
		}
	}
	a.Breaks = out
}

// airFixPick : la panne la plus proche que personne ne répare (nil : aucune) ; il la prend.
func (p *Place) airFixPick(f *AqFixer) *AirBreak {
	var best *AirBreak
	bd := math.Inf(1)
	for _, b := range p.Air.Breaks {
		if b.Fixer == nil {
			if d := f.Pos.Dist(AirFixPos(b.Kind, b.K)); d < bd {
				best, bd = b, d
			}
		}
	}
	if best != nil {
		best.Fixer = f
		f.Z = 1
	}
	return best
}

func airFixWalkStep(f *AqFixer, dt float64) {
	for len(f.path) > 0 {
		d := f.path[0].Sub(f.Pos)
		step := airFixWalk * dt
		if d.Len() <= step {
			f.Pos = f.path[0]
			f.path = f.path[1:]
			dt -= d.Len() / airFixWalk
			if dt <= 0 {
				break
			}
			continue
		}
		f.Face = d.Norm()
		f.Pos = f.Pos.Add(f.Face.Mul(step))
		f.Moving = true
		f.WalkT += dt
		return
	}
	f.Moving = false
}

// airBreakReroute : un comptoir ou un portique tombe en panne : sa file part vers un autre qui marche (s'il y en a un).
func (p *Place) airBreakReroute(kind, k int) {
	a := p.Air
	switch kind {
	case AirBrDesk:
		nk := p.airPickDesk()
		if nk == k {
			return
		}
		for _, c := range a.deskQ[k] {
			c.T = 0
			c.Desk = nk
			a.deskQ[nk] = append(a.deskQ[nk], c)
			c.path = []V{{c.A.Pos.X, AirDeskY + 240}, {AirDeskX(nk), AirDeskY + 240}, AirDeskQ(nk, len(a.deskQ[nk])-1)}
		}
		a.deskQ[k] = nil
	case AirBrScan:
		nk := p.airPickScan()
		if nk == k {
			return
		}
		var keep []*AirPax
		for _, c := range a.scanQ[k] {
			if c.State == apCaught { // (une saisie en cours : il reste)
				keep = append(keep, c)
				continue
			}
			c.T = 0
			c.Scan = nk
			a.scanQ[nk] = append(a.scanQ[nk], c)
			c.State = apToScan
			c.path = []V{{c.A.Pos.X, AirDeskY + 240}, {AirScanX(nk), AirDeskY + 240}}
		}
		a.scanQ[k] = keep
	}
}
