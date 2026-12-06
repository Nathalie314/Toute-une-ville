package sim

import (
	"math"

	"ville/tr"
)

// Les pannes du centre aquatique : une zone qui sert peut tomber en panne ; elle ferme
// (tout le monde s'en va, plus personne ne la choisit) jusqu'à ce qu'un réparateur, parti du
// local du personnel, l'ait réparée (10 minutes au départ ; plus vite avec les points d'école
// « Réparateurs », deux fois plus vite quand le joueur se tient à côté de lui).

const (
	AqFixMax    = 5      // réparateurs au plus
	aqFixTime   = 600.0  // durée d'une réparation (secondes)
	aqBreakMean = 2700.0 // une zone occupée tombe en panne en moyenne toutes les 45 minutes
	aqFixWalk   = 150.0
)

// AqShop : le local du personnel (à gauche du sauna) ; sa porte donne sur le couloir.
func AqShop() Rect       { return Rect{300, 150, 1350, 1400} }
func AqShopDoor() V      { return V{1050, 170} }
func AqShopRest(i int) V { return V{750 + float64(i)*150, 700} }

// AqFixer : un réparateur.
type AqFixer struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	I         int
	Z         int // la zone qu'il répare (−1 : aucune)
	Working   bool
	path      []V
}

// AqBroken : la zone est en panne.
func (p *Place) AqBroken(z int) bool { return p.Aq.Zones[z].Broken }

// AqFixLeft : le temps de réparation qui reste (à vitesse normale), en secondes.
func (p *Place) AqFixLeft(z int) float64 { return math.Max(0, aqFixTime-p.Aq.Zones[z].Fix) }

// AqFixF : où en est la réparation (0 à 1).
func (p *Place) AqFixF(z int) float64 { return math.Min(1, p.Aq.Zones[z].Fix/aqFixTime) }

// AqFixers : les réparateurs embauchés.
func (p *Place) AqFixers() int { return min(AqFixMax, p.aqLv("reparateurs")) }

// AqFixPos : où le réparateur travaille, juste à l'intérieur de la zone.
func AqFixPos(z int) V {
	d := AqZoneDoor(z)
	switch {
	case z == AqExt || z == AqTransat:
		return V{d.X + 140, d.Y}
	case AqKinds[z].Row == 1:
		return V{d.X + 120, d.Y + 130}
	}
	return V{d.X + 120, d.Y - 130}
}

// aqFixRoute : du local à une zone, d'une zone à une autre, ou d'une zone au local (−2).
func aqFixRoute(from, to int) []V {
	app := func(z int) []V {
		if z == -2 {
			d := AqShopDoor()
			return []V{{d.X, aqCorC}, d}
		}
		return aqApproach(z)
	}
	out := app(from)
	var path []V
	for i := len(out) - 1; i >= 0; i-- {
		path = append(path, out[i])
	}
	return append(path, app(to)...)
}

// aqPlayerNear : le joueur se tient à côté de ce réparateur (il l'aide).
func (p *Place) aqPlayerNear(f *AqFixer) bool {
	pl := p.g.Player
	return p.g.Cur == p && pl != nil && pl.Pos.Dist(f.Pos) < HelpDist
}

// AqFixerHelped : pour le dessin (le joueur l'aide).
func (p *Place) AqFixerHelped(f *AqFixer) bool { return f.Working && p.aqPlayerNear(f) }

// aqStepFix : les pannes et les réparateurs.
func (p *Place) aqStepFix(dt float64) {
	a := p.Aq
	g := p.g
	for len(a.Fixers) < p.AqFixers() {
		i := len(a.Fixers)
		f := &AqFixer{I: i, Z: -1, Pos: AqShopRest(i), Face: V{0, 1}}
		a.Fixers = append(a.Fixers, f)
		g.emit(Event{Kind: EvHire, Pos: f.Pos})
	}
	// les pannes : une zone ouverte où il y a du monde
	for _, zn := range a.Zones {
		if zn.Broken || !p.AqOpen(zn.I) {
			continue
		}
		n := 0
		for _, l := range zn.Lanes {
			n += len(l.Occ)
		}
		if n == 0 || p.rand() >= dt/aqBreakMean {
			continue
		}
		zn.Broken, zn.Fix = true, 0
		a.Breakdowns++
		txt := tr.F("Panne : « {zone} » ferme le temps de la réparation.", "zone", tr.T(zn.K.Name))
		if p.AqFixers() == 0 {
			txt = tr.F("Panne : « {zone} » ferme. Embauche un réparateur (local du personnel) !", "zone", tr.T(zn.K.Name))
		}
		g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: AqFixPos(zn.I), Text: txt})
	}
	// les réparateurs
	for _, f := range a.Fixers {
		if f.Z < 0 && len(f.path) == 0 { // au local : la panne la plus proche
			if z := p.aqFixPick(f); z >= 0 {
				f.path = append([]V{AqShopDoor().Add(V{0, 80})}, append(aqFixRoute(-2, z), AqFixPos(z))...)
			}
		}
		if len(f.path) > 0 {
			f.Working = false
			f.walk(dt)
			continue
		}
		if f.Z < 0 {
			f.Working, f.Moving = false, false
			f.Face = V{0, 1}
			continue
		}
		zn := a.Zones[f.Z]
		f.Working = true
		f.Face = V{0, -1}
		sp := 1 + p.ptsF("pts_repar")
		if p.aqPlayerNear(f) {
			sp *= 2
		}
		zn.Fix += dt * sp
		if zn.Fix < aqFixTime {
			continue
		}
		zn.Broken, zn.Fix, zn.Fixer = false, 0, nil
		a.Repairs++
		g.Levels["aqua.reparations"]++
		g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: f.Pos, Text: tr.F("« {zone} » est réparé : la zone rouvre.", "zone", tr.T(zn.K.Name))})
		last := f.Z
		f.Z = -1
		f.Working = false
		if z := p.aqFixPick(f); z >= 0 { // une autre panne : il y va directement
			f.path = append(aqFixRoute(last, z), AqFixPos(z))
		} else {
			f.path = append(aqFixRoute(last, -2), AqShopRest(f.I))
		}
	}
}

// aqFixPick : la panne la plus proche que personne ne répare (−1 : aucune) ; il la prend.
func (p *Place) aqFixPick(f *AqFixer) int {
	a := p.Aq
	best, bd := -1, math.Inf(1)
	for _, zn := range a.Zones {
		if zn.Broken && zn.Fixer == nil {
			if d := f.Pos.Dist(AqFixPos(zn.I)); d < bd {
				best, bd = zn.I, d
			}
		}
	}
	if best >= 0 {
		f.Z = best
		a.Zones[best].Fixer = f
	}
	return best
}

func (f *AqFixer) walk(dt float64) {
	for len(f.path) > 0 {
		d := f.path[0].Sub(f.Pos)
		step := aqFixWalk * dt
		if d.Len() <= step {
			f.Pos = f.path[0]
			f.path = f.path[1:]
			dt -= d.Len() / aqFixWalk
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

// AqSave : les pannes en cours (zone → réparation déjà faite, en secondes).
type AqSave struct {
	Pannes map[string]float64 `json:",omitempty"`
}

func (p *Place) aqSave() *AqSave {
	s := &AqSave{Pannes: map[string]float64{}}
	for _, zn := range p.Aq.Zones {
		if zn.Broken {
			s.Pannes[zn.K.ID] = zn.Fix
		}
	}
	if len(s.Pannes) == 0 {
		return nil
	}
	return s
}

func (p *Place) aqRestore(s *AqSave) {
	if s == nil {
		return
	}
	for _, zn := range p.Aq.Zones {
		if v, ok := s.Pannes[zn.K.ID]; ok && p.AqZoneBuilt(zn.I) {
			zn.Broken, zn.Fix = true, math.Min(v, aqFixTime-1)
		}
	}
}
