package sim

import "strings"

// ExoShowcase : (captures) une ferme exotique toute équipée : tout débloqué, colonnes pleines,
// ouvriers embauchés.
func (g *Game) ExoShowcase() { g.Showcase("exotique") }

// Showcase : (captures) un lieu à champs tout débloqué, champs pleins, employés embauchés
// (CAPFERME=1 : ma ferme, 18/12, pour le mûrier).
func (g *Game) Showcase(id string) {
	p := g.Place(id)
	p.Owned = true
	for _, u := range p.Unlocks {
		if !u.Done && (u.Requires == nil || u.Requires()) {
			p.complete(u)
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Field && s.Built {
			s.Plants = s.Plants[:0]
			for k, sl := range s.Slots {
				s.Plants = append(s.Plants, Plant{P: sl, G: float64(k%4) / 3})
			}
		}
	}
	for _, u := range p.PlaceUpgrades() {
		if u.Key == p.key("caissiere") || len(u.Key) > 0 && strings.Contains(u.Key, "ouvriers") {
			g.Levels[u.Key] = u.Max
		}
	}
	p.syncStaff()
	for i := 0; i < 30*120; i++ {
		p.step(1.0/30, false)
	}
}

// WorkshopShowcase : (captures) un atelier tout débloqué (et les lieux de ses parfums achetés),
// palettes pleines, employés embauchés.
func (g *Game) WorkshopShowcase(id string, owns ...string) {
	for _, o := range owns {
		g.Place(o).Owned = true
	}
	g.ExoShowcase()
	p := g.Place(id)
	p.Owned = true
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.PlaceUpgrades() {
		g.Levels[u.Key] = u.Max
	}
	p.syncStaff()
	for i := 0; i < 30*90; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		p.step(1.0/30, false)
	}
}
