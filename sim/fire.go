package sim

import (
	"math"
	"math/rand"
	"sort"
	"strings"

	"ville/tr"
)

// LES INCENDIES (événements, dès la boulangerie). Un lieu qui a des « zones chaudes » (fours,
// plaques de cuisson ; seulement celles qui sont achetées) peut prendre feu : 10 points par
// zone chaude dans le tirage du groupe. Le feu prend selon la prévention du lieu (100 % de
// risque ; −1 % par PPI ; 10 % au moins). Sinon : « un début d'incendie… ».
//
// Un incendie dure 10 secondes par zone chaude, 1 minute au moins (FireTimeOf ; comme un vol : tout le monde fuit, le joueur court à sa zone). Les
// camions de pompiers (avec leur pompier) sauvent chacun 1 élément (+1 tous les 1 000 points du
// primaire) : la caissière, puis les employés, puis les objets du plus cher au moins cher. Le
// reste est détruit : le lieu revient à son point de départ (il reste acheté ; ses points
// d'école restent ; ses étals, ses drones, ses stocks reviennent à zéro).
//
// LA CASERNE DE POMPIERS (rangée du bas, offerte avec la boulangerie) : le commandant (50 points
// d'université) ; à gauche la prévention (6 bureaux, leurs chargés de prévention : points du
// lycée ; chacun rapporte 1 PPI toutes les 2 heures, +1 % de vitesse par point d'université placé
// sur la caserne), à droite l'action (5 camions, leurs pompiers : points du collège).

// FireTime : la durée d'un incendie : 10 secondes par zone chaude, 1 minute au moins (13/12 ;
// avant : toujours 1 minute). Le Palais des Douceurs (54 zones) brûle 9 minutes.
const FireTime = 60.0

// FireTimeOf : la durée d'un incendie dans ce lieu.
func (g *Game) FireTimeOf(id string) float64 {
	return math.Max(FireTime, 10*float64(g.HotZones(id)))
}

// hotIDs : les zones chaudes de chaque lieu (nil : toutes ses machines).
var hotIDs = map[string][]string{
	"boulangerie": nil,
	"patisserie":  nil,
	"creperie":    nil,
	"pizzeria":    {"four"}, // (le four seulement)
	"boucherie":   {"rotisserie", "foie_gras", "jambon", "pate"},
	"domaine":     {"whisky", "vodka", "alcool_poire", "rhum"},
	"palais":      nil,                                                                                                  // (9/12, demande : toutes les machines)
	"herbo":       {"alambic_lavande", "alambic_euca", "alambic_romarin"},                                               // (14/12 : les alambics chauffent)
	"sauciere":    {"ketchup", "sauce_tomate", "sauce_poivre", "hollandaise", "bearnaise", "barbecue"},                  // (26/12 : les sauces qui cuisent)
	"sylvi":       {"charbon"},                                                                                          // (22/12 : la meule à charbon)
	"mer":         {"mer_brandade", "mer_stjacques", "mer_moules", "mer_pave"},                                          // (21/12 : les plats chauds ; les huîtres, les salades, le tartare et les rillettes sont froids)
	"grand":       {"gr_steak", "gr_cabillaud", "gr_homard", "gr_filet", "gr_meringue", "gr_millefeuille"},              // (29/12 : les plats chauds, la friteuse, les fours de la meringue et du feuilletage)
	"italien":     {"it_bolo", "it_carbo", "it_arrabbiata", "it_macaronis", "it_saumon", "it_palourdes", "it_lasagnes"}, // (30/12 : les sauces qui mijotent, le gratin, le four des lasagnes)
	"aeroport":    {},                                                                                                   // (30/12 : le kérosène, une zone par porte : AirHot)
	"japon":       {},                                                                                                   // (13/12 : le cuiseur, le distilleur, les grillades : JapHot)
	"mine":        {"fonderie_fer", "fonderie_cuivre", "fonderie_argent", "fonderie_or"},                                // (les fours ; la laverie, c'est de l'eau)
}

// HotZones : les zones chaudes achetées de ce lieu.
func (g *Game) HotZones(id string) int {
	ids, ok := hotIDs[id]
	p := g.Place(id)
	if !ok || p == nil || !p.Owned {
		return 0
	}
	if p.Jap != nil {
		return p.JapHot()
	}
	if p.Air != nil {
		return p.AirHot()
	}
	n := 0
	for _, s := range p.Stations {
		if (s.Kind != Machine && s.Kind != Oven) || !s.Built {
			continue
		}
		if ids == nil {
			n++
			continue
		}
		for _, h := range ids {
			if s.ID == h {
				n++
			}
		}
	}
	return n
}

// HotPlaces : les lieux qui peuvent brûler (dans l'ordre de la carte).
func HotPlaces() []string {
	var out []string
	for _, id := range TopRow() {
		if _, ok := hotIDs[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// firesActive : les incendies arrivent dès que la boulangerie est ouverte (19/12, demande : ou un lieu qui vient
// après elle sur la carte, pour qui n'achète jamais la boulangerie).
func (g *Game) firesActive() bool { return g.reached("boulangerie") }

// reached : le joueur a-t-il acheté ce lieu, ou un lieu qui vient après lui dans la rangée du haut de la carte ?
// (19/12 : on peut sauter un lieu ; les événements qui naissent avec lui arrivent quand même)
func (g *Game) reached(id string) bool {
	seen := false
	for _, m := range TopRow() {
		seen = seen || m == id
		if q := g.Place(m); seen && q != nil && q.Owned {
			return true
		}
	}
	return false
}

// Burning : ce lieu est en feu.
func (p *Place) Burning() bool {
	th := p.g.TheftAt(p.ID)
	return th != nil && th.Fire
}

// L'ASSURANCE INCENDIE (30/11, demande ; à la place de « Négociation » pour les lieux qui
// peuvent brûler). Des points du lycée placés dans le lieu (pts_assurance, 90 au plus) : racheter
// ce qui a brûlé coûte 1 % de moins par point. À l'incendie, on note ce qui est perdu, dans Levels
// (sauvegardé) : « assur.<clé> » = le niveau qu'avait l'amélioration (employés, étals, drones,
// niveaux et stocks des machines…), « assurm.<lieu>.<déblocage> » = 1 pour une machine détruite.
// La réduction s'applique au rachat de ces niveaux-là (Upgrade.Cost) ; pour une machine, l'assurance
// en paie d'avance une part (Paid), même si les points sont placés après l'incendie.
const InsureMax = 90

// Insurance : la réduction de l'assurance incendie dans ce lieu (0 à 0,9).
func (g *Game) Insurance(id string) float64 {
	return float64(min(g.Levels[id+".pts_assurance"], InsureMax)) / 100
}

// insureMult : le prix d'un niveau d'amélioration, s'il a brûlé (assurance incendie).
func (g *Game) insureMult(key string, lvl int) float64 {
	if lvl < g.Levels["assur."+key] {
		id, _, _ := strings.Cut(key, ".")
		return 1 - g.Insurance(id)
	}
	return 1
}

// insureLost : note ce que l'incendie fait perdre (avant de l'effacer).
func (g *Game) insureLost(key string, before int) {
	if before > g.Levels["assur."+key] {
		g.Levels["assur."+key] = before
	}
}

// stepInsurance : les machines détruites : l'assurance en paie d'avance sa part (et on oublie
// celles qui sont rachetées).
func (p *Place) stepInsurance() {
	g := p.g
	f := g.Insurance(p.ID)
	for _, u := range p.Unlocks {
		k := "assurm." + p.ID + "." + u.ID
		if g.Levels[k] == 0 {
			continue
		}
		if u.Done {
			delete(g.Levels, k)
			continue
		}
		u.Paid = math.Max(u.Paid, math.Round(u.Cost*f))
	}
}

// PPIOf : la prévention placée sur ce lieu.
func (g *Game) PPIOf(id string) int { return g.Levels["caserne.ppi_"+id] }

// FireRisk : la chance que le feu prenne vraiment (1 ; −1 % par PPI ; 0,1 au moins).
// (22/12, demande : « les PPI ne servent à rien, mon lieu le mieux protégé était à 80 % » : 1 PPI = 1 %,
// au lieu de 10 PPI pour 1 %)
func (g *Game) FireRisk(id string) float64 {
	return math.Max(0.1, 1-float64(g.PPIOf(id))/100)
}

// PPIMax : les PPI au plus sur un lieu (le risque ne descend pas sous 10 %).
const PPIMax = 90

// tryFire : le groupe « incendie » est tiré : le feu prend-il ?
func (g *Game) tryFire(id string) {
	p := g.Place(id)
	if p == nil {
		return
	}
	if g.rng.Float64() >= g.FireRisk(id) {
		g.Levels["caserne.evites"]++
		txt := tr.F("Un début d'incendie s'est déclaré {alieu}, mais la prévention incendie a permis d'éviter le pire.", "alieu", placeAt(id), "lieu", theName(id))
		g.emit(Event{Kind: EvLevel, Place: id, Pos: p.Gate, Text: txt})
		g.hist(id, 1, txt)
		g.orderT = g.eventGap()
		return
	}
	g.startFire(id)
}

// startFire : le feu prend.
func (g *Game) startFire(id string) {
	p := g.Place(id)
	d := g.FireTimeOf(id)
	g.Theft = &Theft{Place: id, Left: d, Total: d, Fire: true, robbed: map[int]bool{}}
	p.theftFlee()
	if g.Cur == p && p.Yard.W > 0 && !p.Yard.Has(g.Player.Pos) {
		g.Theft.Scared = true
	}
	txt := tr.F("Au feu ! {lieu} brûle !", "lieu", theName(id))
	if n := g.TrucksReady(); n > 0 {
		txt += " " + tr.F("Les pompiers arrivent ({n} camion(s)).", "n", itoa(n))
	} else {
		txt += " " + tr.T("Aucun camion de pompiers ne peut venir.")
	}
	g.emit(Event{Kind: EvLevel, Place: id, Pos: p.Gate, Text: txt})
	g.emit(Event{Kind: EvAngry, Place: id, Pos: p.Gate})
}

// FireAt : un incendie en cours dans ce lieu ?
func (g *Game) FireAt(id string) bool { return g.Theft != nil && g.Theft.Fire && g.Theft.Place == id }

// TrucksReady : les camions de pompiers qui partent (achetés, avec leur pompier, et le commandant).
func (g *Game) TrucksReady() int {
	if g.Levels["caserne.commandant"] == 0 {
		return 0
	}
	n := 0
	for k := 1; k <= CasTruckN; k++ {
		if g.TruckReady(k) {
			n++
		}
	}
	return n
}

// TruckReady : le camion n° k part-il ?
func (g *Game) TruckReady(k int) bool {
	return g.Levels["caserne.camion_"+itoa(k)] > 0 && g.Levels["caserne.pompier_"+itoa(k)] > 0
}

// TruckSaves : les éléments que sauve le camion n° k (1, +1 tous les 1 000 points du primaire).
func (g *Game) TruckSaves(k int) int { return 1 + g.Levels["caserne.camion_niv_"+itoa(k)] }

// SaveCapacity : tout ce que sauvent les camions.
func (g *Game) SaveCapacity() int {
	if g.Levels["caserne.commandant"] == 0 {
		return 0
	}
	n := 0
	for k := 1; k <= CasTruckN; k++ {
		if g.TruckReady(k) {
			n += g.TruckSaves(k)
		}
	}
	return n
}

// fireElem : un élément à sauver.
type fireElem struct {
	key  string   // le niveau (caissière, employés) ; "" pour un objet
	all  []string // sauvé, il garde tous ces niveaux (les drones d'un étal, la vitrine, l'entrepôt, une machine de départ)
	u    *Unlock  // l'objet (four, table…)
	cost float64
}

// stationUps1 : les améliorations d'une machine (son niveau, son stock agrandi).
func (p *Place) stationUps1(s *Station) []*Upgrade {
	var out []*Upgrade
	if s.Upgradable() {
		out = append(out, p.StationUpgrade(s))
	}
	if s.Stockable() {
		out = append(out, p.StockUpgrade(s))
	}
	return out
}

// stationUps : les améliorations des machines du déblocage id ("" : les machines de départ).
// (Celles d'une machine achetée suivent la machine : sauvée, elle les garde.)
func (p *Place) stationUps(id string) []*Upgrade {
	var out []*Upgrade
	for _, s := range p.Stations {
		if s.Unlock == id {
			out = append(out, p.stationUps1(s)...)
		}
	}
	return out
}

// baseStations : les machines de départ qui ont quelque chose à améliorer (un élément chacune).
func (p *Place) baseStations() int {
	n := 0
	for _, s := range p.Stations {
		if s.Unlock == "" && len(p.stationUps1(s)) > 0 {
			n++
		}
	}
	return n
}

// spent : ce qu'ont coûté les niveaux achetés de cette amélioration (pour l'ordre de sauvetage :
// du plus cher au moins cher, selon ce que le joueur a amélioré).
func (g *Game) spent(u *Upgrade) float64 {
	c := 0.0
	for i := 0; i < g.Levels[u.Key]; i++ {
		c += u.Cost(i)
	}
	return c
}

// perLevel : chaque niveau de la case est un élément (une caissière, un employé) ; les autres
// cases (les drones d'un étal, la vitrine, l'entrepôt…) font un seul élément, sauvé en entier.
func perLevel(sp *Spot) bool { return staffKey(sp.ID) }

// fireSpot : une case qu'un incendie détruit (tout sauf le parking, dehors).
func fireSpot(sp *Spot) bool { return sp.ID != "parking" }

// staffKey : une case d'embauche (caissière, employés, serveurs) ?
func staffKey(id string) bool {
	return strings.HasPrefix(id, "caissiere") || id == "ouvriers" || strings.HasPrefix(id, "ouvriers_") || id == "serveurs"
}

// fireElems : ce qu'il y a à sauver, dans l'ordre : la caissière, les employés, puis du plus cher
// au moins cher les objets et les autres cases (les drones d'un étal, la vitrine, l'entrepôt : un
// élément chacune, qui garde tous ses niveaux ; « 2 drones au même étal : sauver l'élément, c'est
// sauver les deux »). (6/12, signalé : les drones n'étaient pas comptés et
// brûlaient toujours, même « 15 sur 15 » ; « 7 drones, la vitrine et l'entrepôt : 9 éléments ».)
func (p *Place) fireElems() []fireElem {
	g := p.g
	var cash, staff, objs []fireElem
	for _, sp := range p.Spots {
		u := p.SpotUpgrade(sp)
		if u == nil || !fireSpot(sp) {
			continue
		}
		lv := g.Levels[u.Key]
		if !perLevel(sp) {
			if lv > 0 {
				objs = append(objs, fireElem{all: []string{u.Key}, cost: g.spent(u)})
			}
			continue
		}
		for i := 0; i < lv; i++ {
			e := fireElem{key: u.Key}
			switch {
			case strings.HasPrefix(sp.ID, "caissiere"):
				cash = append(cash, e)
			case staffKey(sp.ID):
				staff = append(staff, e)
			default:
				e.cost = u.Cost(i)
				objs = append(objs, e)
			}
		}
	}
	for _, u := range p.Unlocks {
		if u.Done && !outdoor(u) {
			c := u.Cost // (une machine vaut son prix et celui de ses niveaux, de son stock agrandi)
			for _, su := range p.stationUps(u.ID) {
				c += g.spent(su)
			}
			objs = append(objs, fireElem{u: u, cost: c})
		}
	}
	for _, s := range p.Stations { // (le niveau, le stock agrandi d'une machine de départ : un élément)
		if s.Unlock != "" {
			continue
		}
		e := fireElem{}
		for _, su := range p.stationUps1(s) {
			if g.Levels[su.Key] > 0 {
				e.all = append(e.all, su.Key)
				e.cost += g.spent(su)
			}
		}
		if len(e.all) > 0 {
			objs = append(objs, e)
		}
	}
	sort.SliceStable(objs, func(i, j int) bool { return objs[i].cost > objs[j].cost })
	return append(append(cash, staff...), objs...)
}

// MaxFireElems : le plus d'éléments qu'un lieu à risque peut avoir (tout acheté) : de quoi fixer
// le plafond des améliorations des camions (5 camions doivent pouvoir sauver tout un lieu).
func (g *Game) MaxFireElems() int {
	best := 0
	for _, id := range HotPlaces() {
		best = max(best, g.FireElemsMax(id))
	}
	return best
}

// FireElemsMax : les éléments d'un lieu quand tout y est acheté (employés et déblocages).
func (g *Game) FireElemsMax(id string) int {
	p := g.Place(id)
	if p == nil {
		return 0
	}
	n := 0
	for _, u := range p.Unlocks {
		if !outdoor(u) {
			n++
		}
	}
	for _, sp := range p.Spots {
		if u := p.SpotUpgrade(sp); u != nil && fireSpot(sp) {
			if sp.Shelf != nil && g.Levels[u.Key] == 0 && !p.dockEver(sp.Shelf) {
				continue // (31/12 : le drone d'un produit qu'aucun quai n'emportera jamais : sa case n'apparaît pas, on ne peut pas l'acheter)
			}
			if perLevel(sp) {
				n += u.Max
			} else if u.Max > 0 {
				n++
			}
		}
	}
	return n + p.baseStations()
}

// FireElems : les éléments qu'un lieu a aujourd'hui (ce qu'un incendie détruirait, ce que les
// camions peuvent sauver : caissière, employés, puis objets du plus cher au moins cher).
func (g *Game) FireElems(id string) int {
	if p := g.Place(id); p != nil {
		return len(p.fireElems())
	}
	return 0
}

// TruckLvlMax : les améliorations au plus d'un camion.
func (g *Game) TruckLvlMax() int { return max(0, (g.MaxFireElems()+CasTruckN-1)/CasTruckN-1) }

// TruckUpCost : 1 000 points du primaire pour +1 élément.
const TruckUpCost = 1000

// BuyTruckUp : un élément de plus pour le camion n° k.
func (g *Game) BuyTruckUp(k int) bool {
	key := "caserne.camion_niv_" + itoa(k)
	if g.Levels["caserne.camion_"+itoa(k)] == 0 || g.Levels[key] >= g.TruckLvlMax() || g.Points("ouvrier") < TruckUpCost {
		return false
	}
	g.Levels["pts.ouvrier"] -= TruckUpCost
	g.Levels[key]++
	return true
}

// burn : la fin de l'incendie : ce qui n'est pas sauvé est détruit, le lieu revient à son point
// de départ.
// outdoor : un achat dehors, que le feu ne touche pas (les scooters de la pizzeria).
// (À la mine, les sources : de la roche, qui ne brûle pas ; foreuses et wagonnets, eux, brûlent.)
func outdoor(u *Unlock) bool {
	return strings.HasPrefix(u.ID, "scooter_") || strings.HasPrefix(u.ID, "src_")
}

func (g *Game) burn(p *Place) {
	elems := p.fireElems()
	cap := min(g.SaveCapacity(), len(elems))
	g.Levels["caserne.sauves"] += cap
	keepLvl := map[string]int{}
	keepObj := map[*Unlock]bool{}
	for _, e := range elems[:cap] {
		switch {
		case e.u != nil:
			keepObj[e.u] = true
		case len(e.all) > 0:
			for _, k := range e.all {
				keepLvl[k] = g.Levels[k]
			}
		default:
			keepLvl[e.key]++
		}
	}
	// les cases : ce qui est sauvé reste (employés, drones, étals…) ; le reste revient à zéro
	for _, sp := range p.Spots {
		u := p.SpotUpgrade(sp)
		if u == nil || !fireSpot(sp) {
			continue // (2/12, demande : le parking, dehors, ne brûle pas)
		}
		g.insureLost(u.Key, g.Levels[u.Key])
		g.Levels[u.Key] = keepLvl[u.Key]
		if g.Levels[u.Key] == 0 {
			delete(g.Levels, u.Key)
		}
		sp.Paid = 0
	}
	// les objets : détruits s'ils ne sont pas sauvés
	gone := map[string]bool{}
	for _, u := range p.Unlocks {
		if u.Done && !keepObj[u] && !outdoor(u) {
			u.Done, u.Paid = false, 0
			gone[u.ID] = true
			g.Levels["assurm."+p.ID+"."+u.ID] = 1
		}
	}
	for _, s := range p.Stations {
		if s.Unlock != "" && gone[s.Unlock] {
			s.Built = false
			if s.Kind == Field && len(s.Slots) > 0 { // (le champ, ou la colonne d'arbres, repart de rien)
				pl := Plant{P: s.Slots[0]}
				if s.Column {
					pl.Young = 1
				}
				s.Plants = []Plant{pl}
			}
		}
		if s.Unlock == "" || gone[s.Unlock] { // (et son niveau, son stock agrandi : sauvés ou non)
			var ks []string
			if s.Upgradable() {
				ks = append(ks, p.StationUpgrade(s).Key)
			}
			if s.Stockable() {
				ks = append(ks, p.StockUpgrade(s).Key)
			}
			for _, k := range ks {
				g.insureLost(k, g.Levels[k])
				g.Levels[k] = keepLvl[k]
				if g.Levels[k] == 0 {
					delete(g.Levels, k)
				}
			}
			s.LvlPaid, s.StkPaid = 0, 0
		}
		// tous les stocks brûlent
		s.Pile, s.Pile2, s.Stock = 0, 0, 0
		s.Buf = [NItems]int{}
		s.claim = [NItems]int{} // (les livraisons promises par les employés partis : plus personne ne les fera)
		s.Drones = nil
	}
	if p.Jap != nil {
		p.japBurn()
	}
	if p.Tap != nil { // (le tapis de l'atelier se vide)
		p.Tap.Items = nil
	}
	if m := p.Mine; m != nil { // (les wagonnets brûlés disparaissent ; les tapis se vident)
		m.Wagons = nil
		m.Belts = map[string][]float64{}
	}
	// les employés partent, traumatisés (ceux qui sont sauvés reviennent)
	p.Workers = nil
	for _, r := range p.Stations { // (toutes les caisses, même brûlées : 12/12, signalé au Palais des Douceurs — la
		if r.Kind == Register { // caissière sauvée d'une caisse brûlée restait cachée au vestiaire, et la caisse
			r.Cashier = nil // rachetée encaissait toute seule, sans personne)
		}
	}
	if cp := p.Crep; cp != nil {
		if len(cp.Waiters) > g.Levels[p.key("serveurs")] {
			cp.Waiters = cp.Waiters[:g.Levels[p.key("serveurs")]]
		}
		for i, w := range cp.Waiters { // (les serveurs sauvés sortent du vestiaire et reprennent leur place)
			w.A.Hidden, w.A.Moving = false, false
			w.A.Pos = p.crepWaiterRest(i)
		}
	}
	if g.Player != nil && g.Cur == p {
		g.Player.Carry = nil
	}
	p.applyCaps()
	p.syncStaff()
	txt := tr.F("L'incendie {delieu} est éteint : les pompiers ont sauvé {n} élément(s) sur {m}. Tout le reste est détruit.", "delieu", placeOf(p.ID), "lieu", theName(p.ID), "n", itoa(cap), "m", itoa(len(elems)))
	if cap == len(elems) { // (10/12, signalé : « il n'y a pas de reste puisque tout a été sauvé »)
		txt = tr.F("L'incendie {delieu} est éteint : les pompiers ont tout sauvé ({n} élément(s)). Rien n'est détruit.", "delieu", placeOf(p.ID), "lieu", theName(p.ID), "n", itoa(cap))
	}
	g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: p.Gate, Text: txt})
	g.hist(p.ID, -1, txt)
}

// ---------------------------------------------------------------- la caserne

const (
	CasOffN    = 6 // les bureaux de prévention
	CasTruckN  = 5 // les camions
	CasBldY    = 480.0
	CasRoomW   = 640.0
	CasOffW    = 300.0
	CasOffH    = 330.0
	CasCorH    = 200.0
	CasOffGap  = 50.0
	CasGap     = 60.0
	CasBayW    = 280.0
	CasBayGap  = 50.0
	CasYardX   = 300.0
	CasParkY   = roadY + 240
	PPITime    = 2 * 3600.0 // un PPI toutes les 2 heures, par chargé de prévention
	casBldH    = 60 + CasOffH + CasCorH + CasOffH + 60
	casOffCols = 3
	CasPauseW  = 600.0 // la salle de pause (7/12 : à droite du garage)
)

// CasBldH : la hauteur du bâtiment.
const CasBldH = casBldH

func casLeftW() float64  { return casOffCols*(CasOffW+CasOffGap) - CasOffGap }
func casRightW() float64 { return CasTruckN*(CasBayW+CasBayGap) - CasBayGap }

// CasBldW : la largeur du bâtiment.
var CasBldW = 60 + casLeftW() + CasGap + CasRoomW + CasGap + casRightW() + CasGap + CasPauseW + 60

// CasW : la largeur de la caserne.
var CasW = math.Max(CasBldW+600, CasYardX+2150+400)

// CasBldX : le bord gauche du bâtiment.
var CasBldX = (CasW - CasBldW) / 2

func casTop() float64 { return CasBldY + 60 }

// CasChief : le bureau du commandant (au centre, en haut).
func CasChief() Rect { return Rect{CasBldX + 60 + casLeftW() + CasGap, casTop(), CasRoomW, CasOffH} }

// CasHall : le hall (sous le bureau du commandant) : les cases de la prévention et des camions.
func CasHall() Rect {
	c := CasChief()
	return Rect{c.X, c.Y + c.H + 20, c.W, CasCorH + CasOffH - 20}
}

// CasOffice : le bureau de prévention n° n (1 à 6), du centre vers la gauche, en haut puis en bas.
func CasOffice(n int) Rect {
	x1 := CasBldX + 60 + casLeftW()
	c, r := (n-1)/2, (n-1)%2
	return Rect{x1 - CasOffW - float64(c)*(CasOffW+CasOffGap), casTop() + float64(r)*(CasOffH+CasCorH), CasOffW, CasOffH}
}

// CasCorridorY : le haut du couloir de la prévention.
func CasCorridorY() float64 { return casTop() + CasOffH }

// CasGarage : le garage des camions (à droite ; ses portes donnent sur la route).
func CasGarage() Rect {
	c := CasChief()
	return Rect{c.X + c.W + CasGap, casTop(), casRightW(), CasBldH - 120}
}

// CasPause : la salle de pause (offerte), à droite du garage (sa porte donne sur l'allée des pompiers).
func CasPause() Rect {
	g := CasGarage()
	return Rect{g.X + g.W + CasGap, g.Y, CasPauseW, g.H}
}

// CasLaneY : l'allée du garage, sous les camions (les pompiers y attendent).
func CasLaneY() float64 { b := CasBay(1); return b.Y + b.H + 60 }

// CasBay : la place du camion n° k.
func CasBay(k int) Rect {
	g := CasGarage()
	return Rect{g.X + float64(k-1)*(CasBayW+CasBayGap), g.Y + 60, CasBayW, g.H - 240}
}

// CasPrevZone, CasTruckZone : les cases du hall (le menu de la prévention, celui des camions).
func CasPrevZone() Rect  { h := CasHall(); return Rect{h.X + 60, h.Y + h.H - 190, 220, 150} }
func CasTruckZone() Rect { h := CasHall(); return Rect{h.X + h.W - 280, h.Y + h.H - 190, 220, 150} }

// Caserne : ce qui vit à la caserne (le temps des PPI en cours).
type Caserne struct {
	Prog float64 // le temps accumulé vers le prochain PPI (secondes × chargés)
}

func newCaserne(g *Game) *Place {
	W := CasW
	p := &Place{ID: "caserne", Name: "La caserne de pompiers", W: W, H: CasParkY + 520, Top: CasBldY - 150, g: g,
		rng: rand.New(rand.NewSource(307)), Rep: 3, Price: 0, SellMult: 1, MaxCust: 0}
	p.Cas = &Caserne{}
	door := V{CasHall().C().X, CasBldY + CasBldH}
	p.Gate = V{door.X, roadY + 40}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 350, roadY + 40}
	p.Inside = CasHall().C()
	p.RestSpot = p.Inside
	k := p.key
	up := func(id, name string, cost float64, pts, desc string) {
		p.ups = append(p.ups, &Upgrade{Key: k(id), Name: name, Max: 1, Costs: []float64{cost}, Pts: pts,
			Desc: func(int) string { return desc }})
	}
	spot := func(id, label, needs string, z Rect, done string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Needs: needs, Zone: z, Done: func(int) string { return done }})
	}
	c := CasChief()
	up("commandant", "Commandant", 50, "formation", "Sans lui, la caserne ne fonctionne pas. Il coûte 50 points d'université (l'école).")
	spot("commandant", "Commandant", "", Rect{c.X + c.W - 180, c.Y + c.H - 150, 140, 130}, "Le commandant est arrivé : la caserne peut fonctionner !")
	for n := 1; n <= CasOffN; n++ {
		r := CasOffice(n)
		prev := "commandant"
		if n > 1 {
			prev = "bureau_" + itoa(n-1)
		}
		up("bureau_"+itoa(n), "Bureau de prévention", niceRound(1e5*math.Pow(4, float64(n-1))), "", "Un chargé de prévention y travaillera : il rapporte des points de prévention incendie (PPI).")
		spot("bureau_"+itoa(n), "Bureau", prev, Rect{r.C().X - 70, r.C().Y - 65, 140, 130}, tr.F("Bureau de prévention n° {n} !", "n", itoa(n)))
		up("charge_"+itoa(n), "Chargé de prévention", float64(20*int(math.Pow(3, float64(n-1)))), "comptable", "Formé avec des points du lycée, il rapporte 1 PPI toutes les 2 heures (plus vite avec la formation de l'université).")
		spot("charge_"+itoa(n), "Chargé de prévention", "bureau_"+itoa(n), Rect{r.C().X - 70, r.Y + r.H - 140, 140, 130}, tr.F("Chargé de prévention n° {n} formé !", "n", itoa(n)))
	}
	for n := 1; n <= CasTruckN; n++ {
		b := CasBay(n)
		prev := "commandant"
		if n > 1 {
			prev = "camion_" + itoa(n-1)
		}
		up("camion_"+itoa(n), "Camion de pompiers", niceRound(2e5*math.Pow(5, float64(n-1))), "", "Avec son pompier, il file éteindre les incendies et sauve un élément du lieu (plus avec les améliorations).")
		spot("camion_"+itoa(n), "Camion", prev, Rect{b.C().X - 70, b.C().Y - 65, 140, 130}, "Nouveau camion de pompiers !")
		up("pompier_"+itoa(n), "Pompier", float64(10*int(math.Pow(5, float64(n-1)))), "marketing", "Formé avec des points du collège, il conduit son camion.")
		spot("pompier_"+itoa(n), "Pompier", "camion_"+itoa(n), Rect{b.C().X - 70, b.Y + b.H + 20, 140, 120}, tr.F("Pompier n° {n} formé !", "n", itoa(n)))
	}
	p.setupYardH(CasYardX+650, CasParkY)
	return p
}

// HasCommander : le commandant est-il là ?
func (g *Game) HasCommander() bool { return g.Levels["caserne.commandant"] > 0 }

// PrevOfficers : les chargés de prévention au travail.
func (g *Game) PrevOfficers() int {
	if !g.HasCommander() {
		return 0
	}
	n := 0
	for k := 1; k <= CasOffN; k++ {
		if g.Levels["caserne.bureau_"+itoa(k)] > 0 && g.Levels["caserne.charge_"+itoa(k)] > 0 {
			n++
		}
	}
	return n
}

// PPIRate : la vitesse des chargés (+1 % par point d'université placé sur la caserne).
func (g *Game) PPIRate() float64 {
	return (1 + float64(g.Levels["caserne.pts_prevention"])/100) * g.ppiMult() // (et le cadeau de ses commandes)
}

// PPIBonus : les points d'université placés sur les chargés de prévention (+1 % de vitesse chacun).
func (g *Game) PPIBonus() int { return g.Levels["caserne.pts_prevention"] }

// PPIGift : le cadeau (×2, ×4) ou la pénalité (0,5) des commandes de la caserne (1 : rien).
func (g *Game) PPIGift() float64 { return g.ppiMult() }

// PPIEvery : le temps pour gagner 1 PPI avec n chargés et b points d'université (0 : jamais).
func (g *Game) PPIEvery(n, b int) float64 {
	if n <= 0 {
		return 0
	}
	return PPITime / (float64(n) * (1 + float64(b)/100) * g.ppiMult())
}

// PPI : les points de prévention incendie à répartir.
func (g *Game) PPI() int { return g.Levels["pts.ppi"] }

// PPINext : le temps avant le prochain PPI (0 : aucun chargé).
func (g *Game) PPINext() float64 {
	n := g.PrevOfficers()
	p := g.Place("caserne")
	if n == 0 || p == nil {
		return 0
	}
	return (PPITime - p.Cas.Prog) / (float64(n) * g.PPIRate())
}

// SpendPPI : n PPI sur ce lieu (90 au plus).
func (g *Game) SpendPPI(id string, n int) bool {
	n = min(n, PPIMax-g.PPIOf(id), g.PPI())
	if n <= 0 {
		return false
	}
	g.Levels["pts.ppi"] -= n
	g.Levels["caserne.ppi_"+id] += n
	return true
}

// openCaserne : la caserne s'ouvre (offerte) avec la boulangerie.
func (g *Game) openCaserne() {
	p := g.Place("caserne")
	if p == nil || p.Owned || !g.firesActive() {
		return
	}
	p.Owned = true
	g.emit(Event{Kind: EvLevel, Text: "La caserne de pompiers ouvre (offerte) ! Il lui faut un commandant."})
}

func (p *Place) stepCaserne(dt float64, active bool) {
	g := p.g
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
	if p.Cas.Prog == 0 && g.Levels["caserne.ppi_prog"] > 0 {
		p.Cas.Prog = float64(g.Levels["caserne.ppi_prog"]) // (une partie rechargée)
	}
	if n := g.PrevOfficers(); n > 0 {
		p.Cas.Prog += dt * float64(n) * g.PPIRate()
		for p.Cas.Prog >= PPITime {
			p.Cas.Prog -= PPITime
			g.Levels["pts.ppi"]++
			g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: CasHall().C(), Text: "+1 point de prévention incendie (PPI) !"})
		}
	}
	g.Levels["caserne.ppi_prog"] = int(p.Cas.Prog)
}

// StartFire : un incendie tout de suite dans ce lieu (captures d'écran, essais).
func (g *Game) StartFire(id string) {
	if g.Theft == nil && g.HotZones(id) > 0 {
		g.Order = nil
		g.startFire(id)
	}
}
