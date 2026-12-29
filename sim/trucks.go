package sim

import (
	"math"
	"slices"
)

// Camions : chaque quai d'expédition a son camion, qui emmène ce qu'il y a sur
// le quai vers les palettes de la réserve du lieu de destination.

// Les camions d'un lieu s'améliorent avec les points « mécaniciens » de ce lieu
// (il n'y a plus d'amélioration du camion à la mairie).

// TruckInterval : secondes entre deux voyages (+1 % de départs par point).
func TruckInterval(pts int) float64 { return math.Round(250/(1+float64(pts)/100)) / 10 }

// TruckCap : nombre de produits par voyage (+2 par point).
func TruckCap(pts int) int { return 60 + 2*pts }

// DockSize : places du quai, par produit (+1 tous les 2 points de mécaniciens,
// +2 par niveau de soute des drones : le drone a toujours de quoi déposer).
func DockSize(pts, soute int) int { return 20 + pts/2 + 2*soute }

// meca : points « mécaniciens » du lieu d'un quai.
func (g *Game) meca(dock *Station) int { return g.Levels[dock.place+".pts_cam_vit"] }

// DockEvery : secondes entre deux camions de ce quai.
func (g *Game) DockEvery(dock *Station) float64 { return TruckInterval(g.meca(dock)) }

// pallet : palette d'un produit dans la réserve d'un lieu (seulement si elle est
// construite : au domaine, chaque palette s'achète).
func (p *Place) pallet(it Item) *Station {
	if p.Zoo != nil && it == Boeuf { // (au zoo, la carcasse va sur la palette de viande : 50 morceaux)
		it = ViandeZoo
	}
	if p.ID == "palais" {
		return p.palaisPallet(it) // (chaque espace a ses palettes : la moins remplie d'abord)
	}
	if p.ID == "grand" && it == Poivre {
		return p.grandPallet(it) // (29/12 : le poivre de la réserve et celui de la desserte)
	}
	for _, s := range p.byItem(it) {
		if s.Kind == Pallet && s.Built {
			return s
		}
	}
	return nil
}

// byItem : les palettes et les étals du lieu pour ce produit (index refait si la liste des
// stations change : on ne parcourt plus tout le lieu à chaque question).
func (p *Place) byItem(it Item) []*Station {
	if p.itemIdxN != len(p.Stations) || p.itemIdx == nil {
		p.itemIdx = map[Item][]*Station{}
		for _, s := range p.Stations {
			if s.Kind == Pallet || s.Kind == Shelf {
				p.itemIdx[s.Item] = append(p.itemIdx[s.Item], s)
			}
		}
		p.itemIdxN = len(p.Stations)
	}
	return p.itemIdx[it]
}

// palletItems : les produits qui ont une palette dans ce lieu (au zoo, le bœuf : sa carcasse
// va sur la palette de viande), dans l'ordre des produits
func (p *Place) palletItems() []Item {
	p.byItem(0) // (refait l'index si besoin)
	if p.palItemsN != p.itemIdxN || p.palItems == nil {
		p.palItems = p.palItems[:0]
		for it := Item(0); it < NItems; it++ {
			has := p.Zoo != nil && it == Boeuf && len(p.itemIdx[ViandeZoo]) > 0
			for _, s := range p.itemIdx[it] {
				has = has || s.Kind == Pallet
			}
			if has {
				p.palItems = append(p.palItems, it)
			}
		}
		p.palItemsN = p.itemIdxN
	}
	return p.palItems
}

// usesInput : une machine construite du lieu a besoin de ce produit.
func (p *Place) usesInput(it Item) bool {
	for _, s := range p.Stations {
		if s.Kind == Machine && s.Built {
			for _, in := range s.Inputs {
				if in == it {
					return true
				}
			}
		}
	}
	return false
}

// dockAccepts : ce quai prend-il ce produit ?
// Vers le supermarché : s'il y a un rayon ouvert pour lui ;
// vers un atelier (boulangerie, glacier) : si une de ses machines s'en sert.
func (g *Game) dockAccepts(dock *Station, it Item) bool {
	// (22/12, « lenteur, image saccadée » sur iPad) : la réponse ne change pas pendant un pas de jeu ;
	// les ouvriers la redemandaient pour chaque produit, à chaque quai, plusieurs fois par pas
	if dock.acc == nil || dock.accT != g.T {
		if dock.acc == nil {
			dock.acc = make([]int8, NItems)
		} else {
			clear(dock.acc)
		}
		dock.accT = g.T
	}
	if v := dock.acc[it]; v != 0 {
		return v == 1
	}
	ok := g.dockAcceptsNow(dock, it)
	dock.acc[it] = 2
	if ok {
		dock.acc[it] = 1
	}
	return ok
}

// dockAcceptList : tous les produits que ce quai accepte en ce moment (une fois par pas de jeu)
func (g *Game) dockAcceptList(dock *Station) []Item {
	if dock.accList == nil || dock.accListT != g.T {
		dock.accListT = g.T
		dock.accList = dock.accList[:0]
		if to := g.Place(dock.To); to != nil && to.Owned {
			// (seuls les produits qui ont une palette là-bas peuvent être acceptés : on ne teste qu'eux)
			for _, it := range to.palletItems() {
				if g.dockAccepts(dock, it) {
					dock.accList = append(dock.accList, it)
				}
			}
		}
	}
	return dock.accList
}

func (g *Game) dockAcceptsNow(dock *Station, it Item) bool {
	to := g.Place(dock.To)
	if to == nil || !to.Owned || to.pallet(it) == nil {
		return false
	}
	if len(dock.Only) > 0 && !slices.Contains(dock.Only, it) {
		return false
	}
	if !g.palletRoom(to, it) {
		return false // la réserve est pleine : on dit « stop » à l'expéditeur
	}
	if to.ID == "super" {
		return to.shelfFor(it) != nil
	}
	if to.Zoo != nil {
		return to.zooNeeds(it) // (le foin, les carcasses, les sardines : si un enclos ouvert les mange)
	}
	if to.Bij != nil {
		return true // (19/12 : les perles du port, sur la palette de la zone des perles)
	}
	if to.Jap != nil {
		return to.japUses(it) // (le restaurant japonais : un chef embauché, le cuiseur ou le distilleur s'en sert)
	}
	if to.Crep != nil && to.Crep.isFridge(it) {
		return true // (les frigos du cidre et des salades de la crêperie : les serveurs s'y servent)
	}
	if to.ID == "papeterie" { // (23/12 : le rayon en vrac revend tels quels les bols, les jouets et les crayons)
		for _, s := range to.byItem(it) {
			if s.Kind == Shelf && s.Built {
				return true
			}
		}
	}
	return to.usesInput(it)
}

// palletRoom : la palette de destination a-t-elle encore de la place, en comptant
// ce qui attend déjà sur les quais (et ce que les drones apportent) ?
func (g *Game) palletRoom(to *Place, it Item) bool {
	pal := to.pallet(it)
	mult := DockMultFor(to, it)
	return pal.Pile+(g.coming(to.ID)[it]+1)*mult <= pal.PileMax
}

// coming : ce qui attend sur les quais vers ce lieu (et ce que les drones y apportent), produit
// par produit. Calculé une fois par pas de jeu (avant : à chaque question d'un drone ou d'un
// ouvrier, en parcourant tous les quais de tous les lieux, ce qui faisait ramer le jeu).
func (g *Game) coming(to string) *[NItems]int {
	// (22/12) tous les lieux d'un coup, en un seul passage sur les quais, et sans refaire les tableaux
	if g.comingT != g.T || g.comingTo == nil {
		g.comingT = g.T
		if g.comingTo == nil {
			g.comingTo = map[string]*[NItems]int{}
		}
		for _, c := range g.comingTo {
			*c = [NItems]int{}
		}
		for _, from := range g.Places {
			for _, q := range from.Stations {
				if q.Kind != Dock {
					continue
				}
				c := g.comingTo[q.To]
				if c == nil {
					c = &[NItems]int{}
					g.comingTo[q.To] = c
				}
				for i := range c {
					c[i] += q.Buf[i] + q.claim[i]
				}
			}
		}
	}
	if c, ok := g.comingTo[to]; ok {
		return c
	}
	c := &[NItems]int{}
	g.comingTo[to] = c
	return c
}

// TruckLeft : secondes avant le prochain départ du camion d'un quai.
func (g *Game) TruckLeft(dock *Station) float64 {
	return math.Max(0, g.DockEvery(dock)-g.TruckT[dock.ID+"@"+dock.place])
}

// DockActive : le quai sert-il (son lieu de destination est acheté) ?
func (g *Game) DockActive(dock *Station) bool {
	to := g.Place(dock.To)
	if to == nil || !to.Owned {
		return false
	}
	// au supermarché : il faut au moins un rayon ouvert pour un produit de ce lieu
	// (sinon le camion de la boulangerie tournait à vide)
	if to.ID == "super" {
		from := g.Place(dock.place)
		if from == nil {
			return true
		}
		for _, s := range from.Stations {
			if s.Kind == Shelf && to.shelfFor(s.Item) != nil {
				return true
			}
		}
		return false
	}
	return true
}

// DockMult : au supermarché, chaque produit livré en devient 3
// (il achète en gros : sinon ses rayons se vident bien plus vite qu'on ne les remplit).
func DockMult(to *Place) int {
	if to != nil && to.ID == "super" {
		return 3 // (4.1 : 1 objet livré = 3 en réserve ; avant : 2, et au tout début 10)
	}
	return 1
}

// DockMultFor : comme DockMult, objet par objet. À la pizzeria, un gâteau de la pâtisserie
// donne PizzaParts parts de dessert dans le frigo.
func DockMultFor(to *Place, it Item) int {
	if to != nil && to.ID == "pizzeria" && isPizzaDessert(it) {
		return PizzaParts
	}
	if to != nil && to.Zoo != nil && it == Boeuf {
		return ZooMeatPerC
	}
	return DockMult(to)
}

func isPizzaDessert(it Item) bool {
	for _, d := range PizzaDesserts {
		if d == it {
			return true
		}
	}
	return false
}

func (g *Game) stepTrucks(dt float64) {
	if g.TruckT == nil {
		g.TruckT = map[string]float64{}
	}
	for _, from := range g.Places {
		if !from.Owned {
			continue
		}
		pv, pc := g.Levels[from.key("pts_cam_vit")], g.Levels[from.key("pts_cam_cap")]
		every, capa := TruckInterval(pv), TruckCap(pc)
		for _, dock := range from.Stations {
			if dock.Kind != Dock {
				continue
			}
			dock.BufMax = DockSize(pc, 0)
			if !g.DockActive(dock) {
				continue
			}
			if g.TheftAt(from.ID) != nil || g.TheftAt(dock.To) != nil {
				continue // (des voleurs : plus aucun camion ne bouge, au départ comme à l'arrivée)
			}
			key := dock.ID + "@" + dock.place
			rate := g.boostF("garage", "") // (cadeau du garagiste)
			if dock.To == "veto" {         // (31/12 : les points « Livraisons : vitesse » de la clinique, qui n'a plus son camion)
				if v := g.Place("veto"); v != nil {
					rate *= 1 + 3*v.ptsF("pts_livr_vit")
				}
			}
			g.TruckT[key] += dt * rate
			if g.TruckT[key] < every {
				continue
			}
			g.TruckT[key] = 0
			to := g.Place(dock.To)
			mult := DockMult(to) // au supermarché : 1 objet livré = 10 en réserve
			moved := 0
			for moved < capa {
				any := false
				for it := Item(0); it < NItems && moved < capa; it++ {
					pal := to.pallet(it)
					mult := DockMultFor(to, it)
					if dock.Buf[it] > 0 && pal != nil && pal.Pile+mult <= pal.PileMax { // rien ne se perd
						dock.Buf[it]--
						pal.Pile += mult
						moved++
						any = true
					}
				}
				if !any {
					break
				}
			}
			dock.lastFull = moved >= capa
			if moved > 0 {
				g.Stats.Delivered += moved * mult
				g.emit(Event{Kind: EvTruck, Amount: float64(moved), Text: to.ID})
				if to.Vet != nil {
					to.Vet.Truck = 6 // (31/12 : on voit le camion décharger à la clinique, comme avant)
				}
			}
		}
	}
}

// PalletMax : contenu d'une palette de réserve, selon le niveau de l'entrepôt
// (ateliers : 40 → 100 par 5 ; supermarché : 300 → 600 par 25).
func PalletMax(place string, l int) int {
	if place == "super" {
		return 300 + 25*l
	}
	if place == "zoo" { // (des centaines d'animaux mangent une fois par minute)
		return 200 + 40*l
	}
	return 40 + 5*l
}

// syncPallets : applique le niveau de l'entrepôt aux palettes.
func (g *Game) syncPallets() {
	for _, p := range g.Places {
		if !p.Owned {
			continue
		}
		m := PalletMax(p.ID, g.Levels[p.key("entrepot")])
		for _, s := range p.Stations {
			if s.Kind == Pallet {
				s.PileMax = m
			}
		}
	}
}
