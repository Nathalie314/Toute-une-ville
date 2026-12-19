package sim

import (
	"math"

	"ville/tr"
)

// LE TAPIS ROULANT DES ATELIERS (19/12, demande : « un système de tapis roulant, comme à la mine ») : à la
// teinturerie et à la parfumerie, une boucle court dans l'allée entre la rangée du milieu (cuves, alambics,
// palettes) et l'atelier. Le tapis de chaque machine de l'atelier s'achète à part (une case au-dessus d'elle) ;
// une machine qui a le sien se sert toute seule au passage, et plus personne ne lui apporte ses ingrédients :
// les cuves, les alambics, les palettes (et les machines de l'atelier, pour les boîtes et les coffrets) y posent
// ce qu'attendent les machines branchées. Les employés de l'atelier n'ont plus qu'à remplir les vitrines.
// Points du primaire : « Tapis : vitesse » (+3 % par point).

// Tapis : la boucle et ce qui roule dessus.
type Tapis struct {
	X0, X1 float64   // les deux bouts (le tapis du haut va vers la droite, celui du bas revient)
	Items  []TapItem // ce qui roule
}

// TapItem : un objet sur le tapis, à la distance S du départ (en haut à gauche).
type TapItem struct {
	It Item
	S  float64
	To string // la machine pour qui il a été posé
}

const (
	TapisY   = 385.0 // le brin du haut (vers la droite)
	TapisY2  = 435.0 // le brin du bas (vers la gauche)
	tapisR   = (TapisY2 - TapisY) / 2
	tapisV   = 260.0 // vitesse de base
	tapisGap = 40.0  // écart entre deux objets
)

// Len : la longueur de la boucle.
func (t *Tapis) Len() float64 { return 2*(t.X1-t.X0) + 2*math.Pi*tapisR }

// Pos : le point du tapis à la distance s.
func (t *Tapis) Pos(s float64) V {
	L := t.X1 - t.X0
	s = math.Mod(s, t.Len())
	switch {
	case s < L:
		return V{t.X0 + s, TapisY}
	case s < L+math.Pi*tapisR:
		a := (s-L)/tapisR - math.Pi/2
		return V{t.X1 + math.Cos(a)*tapisR, TapisY + tapisR + math.Sin(a)*tapisR}
	case s < 2*L+math.Pi*tapisR:
		return V{t.X1 - (s - L - math.Pi*tapisR), TapisY2}
	}
	a := (s-2*L-math.Pi*tapisR)/tapisR + math.Pi/2
	return V{t.X0 + math.Cos(a)*tapisR, TapisY + tapisR + math.Sin(a)*tapisR}
}

// tapisKey : la clé de l'achat du tapis d'une machine.
func tapisKey(id string) string { return "tapis_" + id }

// HasTapis : cette machine de l'atelier a-t-elle son tapis ?
func (p *Place) HasTapis(s *Station) bool {
	return p.Tap != nil && s.Kind == Machine && p.g.Levels[p.key(tapisKey(s.ID))] > 0
}

// TapisSpeed : la vitesse du tapis (points du primaire).
func (p *Place) TapisSpeed() float64 {
	return tapisV * (1 + 0.03*float64(p.g.Levels[p.key("pts_tapis_vit")]))
}

// setupTapis : la boucle, et un tapis à acheter pour chaque machine de l'atelier (moitié du prix de la machine).
func (p *Place) setupTapis(x0, x1 float64, atelier func(*Station) bool) {
	p.Tap = &Tapis{X0: x0, X1: x1}
	cost := map[string]float64{}
	for _, u := range p.Unlocks {
		cost[u.ID] = u.Cost
	}
	for _, s := range p.Stations {
		if !atelier(s) {
			continue
		}
		s := s
		c := math.Max(2500, niceRound(cost[s.Unlock]/2))
		p.ups = append(p.ups, &Upgrade{Key: p.key(tapisKey(s.ID)), Name: tr.F("Tapis : {p}", "p", s.Name), Max: 1, Costs: []float64{c},
			Desc: func(int) string {
				return "La machine se sert toute seule sur le tapis roulant : plus personne n'a à lui apporter ses ingrédients."
			}})
		cx, zy := s.Body.C().X, 468.0
		if s.Body.Y+s.Body.H < TapisY { // (la Mode : une machine au-dessus du tapis, sa case au-dessus d'elle)
			zy = s.Body.Y - 115
		}
		p.Spots = append(p.Spots, &Spot{ID: tapisKey(s.ID), Label: "Tapis roulant", Zone: Rect{cx - 65, zy, 130, 100}, NeedsBuilt: s.ID,
			Done: func(int) string { return "Machine branchée sur le tapis !" }})
	}
}

// stepTapis : le tapis avance ; chaque machine branchée prend ce qu'il lui faut au passage ; les sources posent
// ce que les machines branchées attendent encore (en comptant ce qui roule déjà).
func (p *Place) stepTapis(dt float64) {
	t := p.Tap
	var mach []*Station
	for _, s := range p.Stations {
		if s.Built && p.HasTapis(s) {
			mach = append(mach, s)
		}
	}
	if len(mach) == 0 {
		return
	}
	L, ds := t.Len(), p.TapisSpeed()*dt
	top, back := t.X1-t.X0, 2*(t.X1-t.X0)+math.Pi*tapisR
	byID := map[string]*Station{}
	for _, m := range mach {
		byID[m.ID] = m
	}
	// avancer, et servir les machines au passage (au-dessus d'elles, sur l'un ou l'autre brin) : chaque objet va à
	// la machine pour laquelle il a été posé (sinon, les premières machines après la source prendraient tout) ;
	// si elle n'en veut plus, à la première qui en veut
	kept := t.Items[:0]
	for _, o := range t.Items {
		s0 := o.S
		o.S += ds
		taken := false
		for _, m := range mach {
			x := m.Body.C().X - t.X0
			if !(crossed(s0, o.S, x, L) || crossed(s0, o.S, back-x, L)) || m.Buf[o.It] >= m.BufMax || !usesIn(m, o.It) {
				continue
			}
			if to := byID[o.To]; o.To == m.ID || to == nil || to.Buf[o.It] >= to.BufMax {
				m.Buf[o.It]++
				taken = true
				break
			}
		}
		if !taken {
			o.S = math.Mod(o.S, L)
			kept = append(kept, o)
		}
	}
	t.Items = kept
	// poser : ce qu'attend chaque machine branchée, moins ce qui roule déjà vers elle
	type key struct {
		m  *Station
		it Item
	}
	need := map[key]int{}
	for _, m := range mach {
		for _, in := range m.Inputs {
			need[key{m, in}] = m.BufMax - m.Buf[in]
		}
	}
	for _, o := range t.Items {
		if m := byID[o.To]; m != nil {
			need[key{m, o.It}]--
		}
	}
	for _, src := range p.Stations {
		if !src.Built || (src.Kind != Machine && src.Kind != Pallet) || p.available(src) <= 0 {
			continue
		}
		var to *Station
		for _, m := range mach { // (celle à qui il en manque le plus)
			if n := need[key{m, src.Item}]; n > 0 && (to == nil || n > need[key{to, src.Item}]) {
				to = m
			}
		}
		if to == nil {
			continue
		}
		s := src.Body.C().X - t.X0
		if s < 0 || s > top || !t.free(s) {
			continue
		}
		src.Pile--
		need[key{to, src.Item}]--
		t.Items = append(t.Items, TapItem{It: src.Item, S: s, To: to.ID})
	}
}

// crossed : en allant de a à b (b > a, à la longueur L près), est-on passé par x ?
func crossed(a, b, x, L float64) bool {
	for _, k := range []float64{0, L} {
		if a < x+k && x+k <= b {
			return true
		}
	}
	return false
}

func usesIn(m *Station, it Item) bool {
	for _, in := range m.Inputs {
		if in == it {
			return true
		}
	}
	return false
}

// free : y a-t-il la place de poser un objet en s ?
func (t *Tapis) free(s float64) bool {
	L := t.Len()
	for _, o := range t.Items {
		d := math.Abs(o.S - s)
		if math.Min(d, L-d) < tapisGap {
			return false
		}
	}
	return true
}

// tapisFlush : avant d'écrire la sauvegarde, ce qui roule va dans la machine branchée qui l'attend (sinon sur le
// tas de ce qui le fabrique) : rien ne se perd.
func (p *Place) tapisFlush(ps *PlaceSave) {
	for _, o := range p.Tap.Items {
		done := false
		for _, m := range p.Stations {
			if b, ok := ps.Buf[m.ID]; ok && p.HasTapis(m) && usesIn(m, o.It) {
				b[o.It]++
				done = true
				break
			}
		}
		if !done {
			for _, s := range p.Stations {
				if s.Item == o.It && (s.Kind == Machine || s.Kind == Pallet) {
					ps.Pile[s.ID]++
					break
				}
			}
		}
	}
}
