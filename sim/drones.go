package sim

import (
	"math"
	"slices"
)

// Drones de la ferme : un par étal. Chacun prend les produits de SON étal et
// les apporte au quai d'un camion. Les ouvriers ne s'occupent plus des quais ;
// le joueur peut toujours y déposer des produits pour aider.

// Drone : l'appareil d'un étal (pas sauvegardé : il repart de sa base).
type Drone struct {
	Pos   V
	Phase int // 0 : posé ; 1 : vers l'étal ; 2 : vers le quai (chargé) ; 3 : retour
	It    Item
	N     int // objets prévus puis transportés
	dock  *Station
	wait  float64 // petite pause sur la base
}

// FreightMult : un drone de fret (grange à foin, frigos) porte 5 fois plus.
const FreightMult = 5

func droneKey(it Item) string { return "drone_" + itoa(int(it)) }

// DroneSpeed : vitesse de vol. Au départ, un trajet base → étal → quai → base
// dure à peu près l'intervalle du camion : environ un objet par livraison.
func DroneSpeed(pts int) float64 { return 80 * (1 + 0.03*float64(pts)) }

// DroneCap : nombre d'objets portés (1 au départ, +1 tous les 2 points de mécaniciens).
func DroneCap(pts int) int { return 1 + pts/2 }

// DronePad : base du drone, sous son étal.
func (s *Station) DronePad() Rect {
	if s.Pad.W > 0 {
		return s.Pad
	}
	off := 140.0
	if s.PadOff > 0 {
		off = s.PadOff
	}
	return Rect{s.Body.X + s.Body.W/2 - 60, s.Body.Y + s.Body.H + off, 120, 104} // (centrée sous l'étal, quelle que soit sa largeur)
}

// hasDrones : lieux où les vitrines ont des drones.
func (p *Place) hasDrones() bool {
	return p.ID == "ferme" || p.ID == "exotique" || p.ID == "boulangerie" || p.ID == "cremerie" || p.ID == "glacier" || p.ID == "elevage" || p.ID == "boucherie" || p.ID == "port" || p.ID == "domaine" || p.ID == "patisserie" || p.ID == "pates" || p.ID == "huilerie" || p.ID == "herbo" || p.ID == "fleuriste" || p.ID == "teinturerie" || p.ID == "filature" || p.ID == "sylvi" || p.ID == "pharma" || p.ID == "sauciere" // (31/12 : la pharmacie, pour la clinique vétérinaire)
}

// droneDest : un camion part-il de ce lieu ? (ferme : vers un lieu acheté ;
// boulangerie et glacier : vers le supermarché)
func (p *Place) droneDest() bool {
	for _, q := range p.Stations {
		if q.Kind == Dock && p.g.DockActive(q) {
			return true
		}
	}
	return false
}

// droneOK : un drone ne s'achète que si son étal existe et qu'un camion part ;
// un 2e (et un 3e), seulement à la ferme et si le produit part vers au moins 2 lieux.
func (g *Game) droneOK(key string) bool {
	for _, p := range g.Places {
		if !p.hasDrones() {
			continue
		}
		for _, s := range p.Stations {
			if s.Kind == Shelf && key == p.key(droneKey(s.Item)) {
				if l := g.Levels[key]; l > 0 {
					return l < p.DroneMax(s)
				}
				return p.droneUseful(s)
			}
		}
	}
	return true
}

// droneBuyable : ce que le joueur peut acheter (18/12, demande : le premier drone d'un étal, dès que
// l'étal existe, même si aucun lieu ne veut encore son produit ou que son rayon n'est pas ouvert ;
// il attendra). droneOK reste le choix prudent des bots (pas de drone inutile).
func (g *Game) droneBuyable(key string) bool {
	for _, p := range g.Places {
		if !p.hasDrones() {
			continue
		}
		for _, s := range p.Stations {
			if s.Kind == Shelf && key == p.key(droneKey(s.Item)) {
				if l := g.Levels[key]; l > 0 {
					return l < p.DroneMax(s)
				}
				return s.Built && p.dockEver(s)
			}
		}
	}
	return true
}

// dockEver : un quai de ce lieu pourra-t-il un jour emporter le produit de cet étal (lieu acheté ou non) ?
// (31/12, demande : « Pourquoi tous les étals ont-ils un drone associé si la marchandise qu'il contient n'ira
// jamais nulle part ? » : sans quai possible, pas de base de drone)
func (p *Place) dockEver(s *Station) bool {
	docks := false
	for _, q := range p.Stations {
		if q.Kind != Dock {
			continue
		}
		docks = true
		to := p.g.Place(q.To)
		if to == nil {
			continue
		}
		for _, r := range to.Stations { // (une palette pour ce produit, même pas encore achetée)
			if r.Kind == Pallet && r.Item == s.Item {
				return true
			}
		}
		if to.ID == "super" {
			for _, u := range to.Unlocks {
				if u.ID == "r_"+itoa(int(s.Item)) {
					return true
				}
			}
		}
	}
	return !docks // (un lieu sans quai : la question ne se pose pas)
}

// DroneMax : drones qu'on peut avoir maintenant pour cet étal, dans tous les
// lieux : un par lieu (acheté) qui demande son produit (deux lieux : deux drones…).
// Chaque drone de plus coûte 3 fois le précédent.
func (p *Place) DroneMax(s *Station) int {
	return max(1, p.destCount(s))
}

// destCount : vers combien de lieux (achetés) le produit de cet étal peut-il partir ?
func (p *Place) destCount(s *Station) int {
	n := 0
	for _, q := range p.Stations {
		if q.Kind == Dock && p.dockServes(q, s) {
			n++
		}
	}
	return n
}

func (p *Place) droneUpgrades(scale float64) []*Upgrade {
	k := p.key
	var ups []*Upgrade
	for _, s := range p.Stations {
		if s.Kind != Shelf {
			continue
		}
		it := s.Item
		c := dronePrice[p.ID] // même prix pour tous les drones d'un lieu
		// au plus un drone par quai du lieu (un par lieu où le produit peut partir)
		docks := 0
		for _, q := range p.Stations {
			if q.Kind == Dock {
				docks++
			}
		}
		var costs []float64
		for i := 0; i < max(1, docks); i++ {
			costs = append(costs, c*math.Pow(3, float64(i)))
		}
		u := &Upgrade{Key: k(droneKey(it)), Name: "Drone : " + Items[it].Name, Max: len(costs), Costs: costs,
			Desc: func(l int) string {
				if l > 1 { // (Desc reçoit le niveau qu'on va acheter : 1 = le premier drone)
					return "Un drone de plus pour cet étal : ils se partagent les quais (le produit part vers plusieurs lieux)."
				}
				return "Il prend les produits de cette vitrine et les porte au quai du camion."
			}}
		ups = append(ups, u)
	}
	return ups
}

func (p *Place) stepDrones(dt float64) {
	g := p.g
	// (plus de soute ni d'hélices à acheter : seulement les points « mécaniciens » de l'école)
	capa := DroneCap(g.Levels[p.key("pts_dr_cap")])
	speed := DroneSpeed(g.Levels[p.key("pts_dr_vit")]) * g.boostF("garage", "") // (cadeau du garagiste)
	if p.ID == "exotique" {
		speed *= 4 // (les quais sont au bord de la rivière, loin des étals : le trajet ne doit pas durer plus)
	}
	for _, s := range p.Stations {
		if s.Kind != Shelf || !s.Built || g.Levels[p.key(droneKey(s.Item))] == 0 {
			continue
		}
		capa := capa
		if s.NoSale {
			capa *= FreightMult // grange à foin, frigos : un gros drone de fret
		}
		n := g.Levels[p.key(droneKey(s.Item))]
		for len(s.Drones) < n {
			s.Drones = append(s.Drones, &Drone{Pos: s.DronePad().C(), wait: p.rand() * 2})
		}
		for i, d := range s.Drones {
			// (plusieurs drones : côte à côte sur la base)
			pad := s.DronePad().C().Add(V{(float64(i) - float64(len(s.Drones)-1)/2) * 38, 0})
			p.stepDrone(s, d, pad, capa, speed, dt)
		}
	}
}

// stepDrone : un drone d'un étal (base → étal → quai → base).
func (p *Place) stepDrone(s *Station, d *Drone, pad V, capa int, speed, dt float64) {
	g := p.g
	if p.robbed() && (d.Phase == 1 || d.Phase == 2) {
		// des voleurs : le drone jette son chargement et rentre sur sa base, où il reste posé
		if d.dock != nil {
			d.dock.claim[d.It] = max(0, d.dock.claim[d.It]-d.N)
		}
		d.N, d.Phase = 0, 3
	}
	{
		// vol en ligne droite, à vitesse constante
		fly := func(to V) bool {
			v := to.Sub(d.Pos)
			step := speed * dt
			if v.Len() <= step {
				d.Pos = to
				return true
			}
			d.Pos = d.Pos.Add(v.Norm().Mul(step))
			return false
		}
		above := V{s.Body.C().X, s.Body.Y - 10}
		switch d.Phase {
		case 0:
			d.Pos = pad
			if d.wait > 0 {
				d.wait -= dt
				return
			}
			if p.robbed() {
				return
			}
			// (ce que les autres drones de l'étal vont déjà prendre)
			pledged := 0
			for _, o := range s.Drones {
				if o != d && o.Phase == 1 {
					pledged += o.N
				}
			}
			avail := s.Stock - s.booked - pledged
			if avail <= 0 {
				return
			}
			// le quai qui en manque le plus
			var best *Station
			room := 0
			for _, q := range p.Stations {
				if q.Kind != Dock || !g.DockActive(q) || !g.dockAccepts(q, s.Item) {
					continue
				}
				if r := q.BufMax - q.Buf[s.Item] - q.claim[s.Item]; r > room {
					best, room = q, r
				}
			}
			if best == nil {
				return
			}
			d.It, d.N, d.dock = s.Item, min(capa, room, avail), best
			best.claim[s.Item] += d.N
			d.Phase = 1
		case 1:
			// d'abord à l'étal, prendre la marchandise
			if !fly(above) {
				return
			}
			k := min(d.N, s.Stock-s.booked)
			d.dock.claim[d.It] = max(0, d.dock.claim[d.It]-(d.N-max(0, k)))
			if k <= 0 {
				d.N, d.Phase = 0, 3
				return
			}
			s.Stock -= k
			d.N = k
			g.emit(Event{Kind: EvTake, Pos: above, It: d.It})
			d.Phase = 2
		case 2:
			if !fly(d.dock.Zone.C()) {
				return
			}
			q := d.dock
			q.claim[d.It] = max(0, q.claim[d.It]-d.N)
			put := min(d.N, q.BufMax-q.Buf[d.It])
			q.Buf[d.It] += put
			s.Stock = min(s.StockMax, s.Stock+d.N-put) // le surplus revient à l'étal
			if put > 0 {
				g.emit(Event{Kind: EvDrop, Pos: q.Body.C(), It: d.It})
			}
			d.N, d.Phase = 0, 3
		case 3:
			if fly(pad) {
				d.Phase = 0
				d.wait = 0.5 + p.rand()
			}
		}
	}
}

// DroneCount : nombre de drones achetés dans ce lieu.
func (p *Place) DroneCount() int {
	n := 0
	for _, s := range p.Stations {
		if s.Kind == Shelf {
			n += p.g.Levels[p.key(droneKey(s.Item))]
		}
	}
	return n
}

// DroneCount : nombre de drones de la ferme.
func (g *Game) DroneCount() int { return g.farm().DroneCount() }

// droneUseful : le drone de cet étal aurait-il un quai où livrer ?
// (au supermarché : son rayon est ouvert ; à la boulangerie ou au glacier :
// une machine utilise ce produit). Sinon, on ne le propose pas.
func (p *Place) droneUseful(s *Station) bool {
	if !s.Built {
		return false
	}
	for _, q := range p.Stations {
		if q.Kind == Dock && p.dockServes(q, s) {
			return true
		}
	}
	return false
}

// dockServes : ce quai peut-il emporter le produit de cet étal (lieu acheté) ?
func (p *Place) dockServes(q *Station, s *Station) bool {
	to := p.g.Place(q.To)
	if to == nil || !to.Owned || len(q.Only) > 0 && !slices.Contains(q.Only, s.Item) {
		return false
	}
	if p.g.DockActive(q) && p.g.dockAccepts(q, s.Item) {
		return true
	}
	if to.ID == "super" {
		// le supermarché a un rayon pour ce produit (18/12, demande : même pas encore acheté, ni son espace ;
		// le drone attend alors que le rayon ouvre, dockAccepts)
		for _, u := range to.Unlocks {
			if u.ID == "r_"+itoa(int(s.Item)) {
				return true
			}
		}
		return false
	}
	// le lieu s'en sert (même sans la machine : ex. le beurre, dès que la boulangerie est achetée)
	return to.pallet(s.Item) != nil
}

// dronePrice : prix d'un drone, le même pour tous les étals d'un lieu.
var dronePrice = map[string]float64{"ferme": 800, "boulangerie": 2500, "cremerie": 3200, "glacier": 4000, "elevage": 5000, "boucherie": 6000, "exotique": 2500, "port": 5000, "domaine": 6000, "patisserie": 7000, "pates": 7000, "huilerie": 7000, "herbo": 7000, "fleuriste": 9000, "teinturerie": 10000, "filature": 12000, "sylvi": 14000, "pharma": 9000, "sauciere": 7500}

// StorePad : base (prévue) du drone d'une réserve, sous sa zone de dépôt.
func (s *Station) StorePad() Rect {
	return Rect{s.Zone.X + 10, s.Zone.Y + s.Zone.H + 8, s.Zone.W - 20, fieldY + fieldH - (s.Zone.Y + s.Zone.H + 8) - 4}
}
