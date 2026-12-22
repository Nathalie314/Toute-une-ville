package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le nom des marchandises (26/12, demande d'une testeuse : « j'ai parfois du mal à repérer quel est l'élément
// d'après son seul logo »). Deux façons de le voir :
//   - la souris posée sur un étal ou un stock : une étiquette à côté d'elle (pas au doigt : il n'y a pas de survol) ;
//   - le personnage arrêté quelques secondes près d'un étal ou d'un stock : une bulle de pensée au-dessus de lui
//     (au clavier, à la souris et au doigt, sur l'iPad aussi).
// Elles sont dessinées par-dessus le monde, à la taille de l'interface : lisibles même de loin.

const nameIdle = 1.5 // secondes à l'arrêt avant la bulle

// nameStation : un étal ou un stock qui montre une marchandise.
func nameStation(s *sim.Station) bool {
	return s.Built && (s.Kind == sim.Shelf || s.Kind == sim.Pallet)
}

// stationAt : l'étal ou le stock sous ce point du monde (son dessin ou sa case).
func stationAt(p *sim.Place, at sim.V) *sim.Station {
	for _, s := range p.Stations {
		if nameStation(s) && (s.Body.Has(at) || s.Zone.Has(at)) {
			return s
		}
	}
	return nil
}

// stationNear : l'étal ou le stock le plus proche du personnage (sur sa case, ou tout contre son dessin).
func stationNear(p *sim.Place, at sim.V) *sim.Station {
	var best *sim.Station
	bd := 1e18
	for _, s := range p.Stations {
		if !nameStation(s) {
			continue
		}
		if s.Zone.Has(at) {
			return s
		}
		b := s.Body
		dx := math.Max(0, math.Max(b.X-at.X, at.X-(b.X+b.W)))
		dy := math.Max(0, math.Max(b.Y-at.Y, at.Y-(b.Y+b.H)))
		if d := math.Hypot(dx, dy); d < 90 && d < bd {
			best, bd = s, d
		}
	}
	return best
}

func (g *game) drawItemNames(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || g.scene != scenePlace || g.panel != panelNone {
		return
	}
	wv := g.worldView(1)
	toUI := func(w sim.V) (float64, float64) {
		x, y := wv.P(w.X, w.Y)
		return float64(x) / scr.S, float64(y) / scr.S
	}
	// la souris sur un étal (pas au doigt)
	if len(touchIDs) == 0 {
		mx, my := pointerPos()
		if s := stationAt(p, wv.toLogical(float64(mx), float64(my))); s != nil {
			x, y := float64(mx)/scr.S, float64(my)/scr.S
			nameTag(dst, s.Item, x+24, y+30, false)
		}
	}
	// le personnage arrêté près d'un étal : une bulle de pensée
	if g.idleT < nameIdle {
		return
	}
	pl := g.sim.Player.Pos
	s := stationNear(p, pl)
	if s == nil {
		return
	}
	x, y := toUI(pl)
	head := y - 95*g.zoom // (le haut de la tête : le personnage mesure environ 90 de haut)
	a := math.Min(1, (g.idleT-nameIdle)*4)
	for k, r := range []float64{4, 6.5, 9} { // (les petits ronds de la pensée, de plus en plus gros)
		cx, cy := x+8+float64(k)*9, head-4-float64(k)*15
		circle(dst, cx, cy, r+1.5, rgba(0x8a6a3a, 0.6*a))
		circle(dst, cx, cy, r, rgba(0xffffff, a))
	}
	nameTag(dst, s.Item, x+16, head-72, true)
}

// nameTag : une étiquette (ou une bulle) avec le dessin et le nom de la marchandise ; (x, y) : son coin gauche,
// au milieu de sa hauteur.
func nameTag(dst *ebiten.Image, it sim.Item, x, y float64, bubble bool) {
	name := sim.Items[it].Name
	tw := textWidthRaw(tr.T(name), 22, true)
	w, h := tw+76, 52.0
	if x+w > scr.VW-10 {
		x = scr.VW - 10 - w
	}
	x = math.Max(10, x)
	y = math.Max(h/2+10, math.Min(scr.VH-h/2-10, y))
	if bubble {
		roundRect(dst, x-2, y-h/2-2, w+4, h+4, h/2+2, rgba(0x8a6a3a, 0.6))
		roundRect(dst, x, y-h/2, w, h, h/2, rgb(0xffffff))
	} else {
		roundRect(dst, x+3, y-h/2+4, w, h, 12, rgba(0x000000, 0.25))
		roundRect(dst, x, y-h/2, w, h, 12, rgb(0xfff8e6))
	}
	drawItem(dst, it, x+32, y, 17)
	say(dst, name, x+56, y, 22, true, -1, rgb(0x3b2a10))
}
