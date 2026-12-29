package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LA MINE (21e lieu de la carte, après le Palais des Douceurs ; demande du 11/12).
//
// Sa particularité : aucun être humain. Ni employé, ni client : tout est automatique.
//
// En haut, une falaise et neuf grottes, une par minerai : charbon, fer, cuivre, argent (12/12), or,
// saphir, émeraude, rubis, diamant. Chaque grotte a trois sources (la première source de charbon est
// offerte, tout le reste s'achète). Sur chaque source, une foreuse (à acheter, même la
// première) creuse et remplit un tas ; un wagonnet (à acheter aussi) vient s'y charger.
//
// Les voies sont doubles : on descend à gauche, on remonte à droite ; les voies des trois
// sources se rejoignent par des aiguillages. Les wagonnets d'une même grotte se suivent sur la
// voie commune sans se rentrer dedans (mineMain).
//
//   - Le fer, le cuivre, l'argent, l'or et le platine (28/12/2026) descendent chacun à sa fonderie ; il faut aussi du charbon :
//     1 minerai + 1 charbon = 1 lingot.
//   - Le charbon ne se vend pas : son wagonnet longe les trois fonderies (ligne du charbon, sous
//     des ponts) et décharge dans chacune (12/12 : quatre fonderies) ce dont elle a besoin. Ce qui reste à l'aller se vide
//     au retour ; un wagonnet vide rentre sans s'arrêter.
//   - Les pierres (saphir, émeraude, rubis, diamant) vont à la laverie : une machine par pierre
//     lave et tamise les pierres brutes. Il en faut 2 de saphir, 4 d'émeraude, 6 de rubis,
//     10 de diamant pour une pierre pure (moins avec les points de rentabilité de la machine).
//
// Un tapis roulant porte lingots et pierres pures à l'entrepôt. Les lingots de fer et de cuivre
// partent par le train de la ville (l'État les achète : câbles électriques, poutres) ; l'or et
// les pierres attendront le bijoutier (prochain lieu). Pas de vol à la mine ; des incendies,
// oui (étape 3). Rien ne se vend au supermarché.

// ---------------------------------------------------------------- géométrie

const (
	MineW       = 14200.0 // (9800 avant l'argent, 10 900 avant le topaze et l'obsidienne, 13 100 avant le platine)
	MineTop     = -2050.0
	MineGX0     = 1200.0  // l'axe de la première grotte (le charbon)
	MineGDX     = 1100.0  // d'une grotte à la suivante
	MineCaveY0  = -1720.0 // l'entrée des grottes (haut)
	MineCaveY1  = -1110.0 // (bas)
	MineSrcY    = -1420.0 // les foreuses
	MineSrcDX   = 300.0   // d'une source à l'autre
	MineLoadY   = -960.0  // là où le wagonnet se charge
	mineSpurY   = -860.0  // fin de la voie propre à chaque source
	MineJoinY   = -720.0  // les aiguillages : les voies des sources se rejoignent
	MineEndY    = -40.0   // le bout des voies, au-dessus des fonderies et de la laverie
	MineLaneDX  = 30.0    // demi-écart des deux voies (aller à gauche, retour à droite)
	MineCoalA   = -250.0  // la ligne du charbon : l'aller (en bas)
	MineCoalR   = -330.0  // (le retour, au-dessus)
	MineCoalEnd = 6600.0  // le bout de la ligne du charbon (avant les voies du platine ; 5500, avant celles de l'or, jusqu'au 28/12/2026)
	MineCoalDX  = 200.0   // la trémie à charbon : à gauche de l'axe de la fonderie
	MineBldY    = 20.0    // les fonderies et les machines de la laverie
	MineBldH    = 380.0
	MineStoreY  = 760.0 // l'entrepôt
	MineStoreH  = 300.0
	MineGareY   = 1500.0 // le quai de la gare
	MineTrainY  = 1625.0 // la voie du train de la ville
	mineGap     = 150.0  // écart entre deux wagonnets sur la voie commune
)

// Le chemin de terre des pompiers (12/12 : « puisqu'il n'y a pas de route à la mine, par où arrivent les camions
// de pompiers ? » — « un chemin de terre réservé aux pompiers ») : il vient d'en bas à gauche, traverse les deux voies
// et finit sur une aire où les camions se garent pour arroser.
var (
	MineFireLane = Rect{330, 1160, 110, 940}    // la montée, à travers les voies
	MineFireBot  = Rect{-3000, 1990, 3440, 110} // le chemin, en bas
	MineFirePad  = Rect{330, 1160, 1560, 150}   // l'aire des camions
)

// MineGX : l'axe de la grotte n° i.
func MineGX(i int) float64 { return MineGX0 + float64(i)*MineGDX }

// MineSrcX : la source n° k (0 à 2) de la grotte n° i.
func MineSrcX(i, k int) float64 { return MineGX(i) + float64(k-1)*MineSrcDX }

// MineCave : l'entrée de la grotte n° i.
func MineCave(i int) Rect {
	return Rect{MineGX(i) - 490, MineCaveY0, 980, MineCaveY1 - MineCaveY0}
}

// MineLaverie : le bâtiment de la laverie (les quatre machines des pierres).
func MineLaverie() Rect {
	return Rect{MineGX(MineGem0) - 380, MineBldY - 60, MineGX(len(MineOres)-1) - MineGX(MineGem0) + 760, MineBldH + 120}
}

// MineTrainStop : où s'arrête l'avant du train (le quai, sous les entrepôts du fer et du cuivre).
func MineTrainStop() float64 { return MineGX(2) + 520 }

// ---------------------------------------------------------------- minerais

const (
	mineCoal  = iota // le charbon : pour les fonderies
	mineSmelt        // fer, cuivre, argent, or : une fonderie
	mineGem          // les pierres : une machine de la laverie
)

// MineOre : un minerai, sa grotte et sa machine.
type MineOre struct {
	ID, Name  string
	Raw, Out  Item // ce que creuse la foreuse ; ce qui arrive à l'entrepôt (rien pour le charbon)
	Kind      int
	Ratio     int     // pierres : pierres brutes pour une pierre pure, au départ
	Drill     float64 // secondes pour un minerai (une foreuse)
	Cost      float64 // la 1re source (la 2e : ×1,8 ; la 3e : ×3)
	MCost     float64 // la fonderie ou la machine
	Mach      string  // la fonderie ou la machine de la laverie
	MachName  string
	SrcName   [3]string // les trois sources (déblocages)
	Locked    string    // tant que la grotte attend
	DrillName string
}

// MineOres : les neuf grottes, de gauche à droite (et dans l'ordre d'achat).
var MineOres = []MineOre{
	{ID: "charbon", Name: "Charbon", Raw: Charbon, Out: -1, Kind: mineCoal, Drill: 2.2, Cost: 2000,
		SrcName: [3]string{"Source de charbon", "2e source de charbon", "3e source de charbon"}},
	{ID: "fer", Name: "Fer", Raw: MineraiFer, Out: LingotFer, Kind: mineSmelt, Drill: 4, Cost: 6000, MCost: 9000,
		Mach: "fonderie_fer", MachName: "Fonderie de fer",
		SrcName: [3]string{"Source de fer", "2e source de fer", "3e source de fer"}},
	{ID: "cuivre", Name: "Cuivre", Raw: MineraiCuivre, Out: LingotCuivre, Kind: mineSmelt, Drill: 4.5, Cost: 15000, MCost: 22000,
		Mach: "fonderie_cuivre", MachName: "Fonderie de cuivre", Locked: "D'abord la fonderie de fer",
		SrcName: [3]string{"Source de cuivre", "2e source de cuivre", "3e source de cuivre"}},
	{ID: "argent", Name: "Argent", Raw: MineraiArgent, Out: LingotArgent, Kind: mineSmelt, Drill: 5, Cost: 25000, MCost: 38000,
		Mach: "fonderie_argent", MachName: "Fonderie d'argent", Locked: "D'abord la fonderie de cuivre",
		SrcName: [3]string{"Source d'argent", "2e source d'argent", "3e source d'argent"}},
	{ID: "or", Name: "Or", Raw: MineraiOr, Out: LingotOr, Kind: mineSmelt, Drill: 6, Cost: 40000, MCost: 60000,
		Mach: "fonderie_or", MachName: "Fonderie d'or", Locked: "D'abord la fonderie d'argent",
		SrcName: [3]string{"Source d'or", "2e source d'or", "3e source d'or"}},
	// (28/12/2026, son testeur : « après l'or à la mine, rajouter le platine » ; elle : « Je mettrai bien le platine
	// après l'or à la mine (et ça demande de tout décaler) ») ; les prix des grottes suivantes ne bougent pas
	{ID: "platine", Name: "Platine", Raw: MineraiPlatine, Out: LingotPlatine, Kind: mineSmelt, Drill: 6.5, Cost: 55000, MCost: 80000,
		Mach: "fonderie_platine", MachName: "Fonderie de platine", Locked: "D'abord la fonderie d'or",
		SrcName: [3]string{"Source de platine", "2e source de platine", "3e source de platine"}},
	{ID: "topaze", Name: "Topaze", Raw: TopazeBrut, Out: Topaze, Kind: mineGem, Ratio: 2, Drill: 5.5, Cost: 70000, MCost: 100000, // (13/12)
		Mach: "laverie_topaze", MachName: "Laverie : topazes", Locked: "D'abord la fonderie de platine",
		SrcName: [3]string{"Source de topaze", "2e source de topaze", "3e source de topaze"}},
	{ID: "jade", Name: "Saphir", Raw: SaphirBrut, Out: Saphir, // (12/12 : le saphir remplace le jade ; l'identifiant reste « jade », pour les sauvegardes)
		Kind: mineGem, Ratio: 3, Drill: 6, Cost: 100000, MCost: 140000, // (13/12 : trois pour un)
		Mach: "laverie_jade", MachName: "Laverie : saphirs", Locked: "D'abord la laverie des topazes",
		SrcName: [3]string{"Source de saphir", "2e source de saphir", "3e source de saphir"}},
	{ID: "emeraude", Name: "Émeraude", Raw: EmeraudeBrute, Out: Emeraude, Kind: mineGem, Ratio: 4, Drill: 7, Cost: 220000, MCost: 300000,
		Mach: "laverie_emeraude", MachName: "Laverie : émeraudes", Locked: "D'abord la laverie des saphirs",
		SrcName: [3]string{"Source d'émeraudes", "2e source d'émeraudes", "3e source d'émeraudes"}},
	{ID: "rubis", Name: "Rubis", Raw: RubisBrut, Out: Rubis, Kind: mineGem, Ratio: 6, Drill: 8, Cost: 450000, MCost: 600000,
		Mach: "laverie_rubis", MachName: "Laverie : rubis", Locked: "D'abord la laverie des émeraudes",
		SrcName: [3]string{"Source de rubis", "2e source de rubis", "3e source de rubis"}},
	{ID: "obsidienne", Name: "Obsidienne", Raw: ObsidienneBrute, Out: Obsidienne, Kind: mineGem, Ratio: 8, Drill: 8.5, Cost: 650000, MCost: 900000, // (13/12)
		Mach: "laverie_obsidienne", MachName: "Laverie : obsidiennes", Locked: "D'abord la laverie des rubis",
		SrcName: [3]string{"Source d'obsidienne", "2e source d'obsidienne", "3e source d'obsidienne"}},
	{ID: "diamant", Name: "Diamant", Raw: DiamantBrut, Out: Diamant, Kind: mineGem, Ratio: 10, Drill: 9, Cost: 900000, MCost: 1200000,
		Mach: "laverie_diamant", MachName: "Laverie : diamants", Locked: "D'abord la laverie des obsidiennes",
		SrcName: [3]string{"Source de diamants", "2e source de diamants", "3e source de diamants"}},
}

var mineSrcMult = [3]float64{1, 1.8, 3}

// MineSilver, MineGold, MinePlat, MineGem0 : la grotte de l'argent, celle de l'or, celle du platine (la dernière
// fonderie), la première des pierres.
const (
	MineSilver = 3
	MineGold   = 4
	MinePlat   = 5 // (28/12/2026)
	MineGem0   = 6 // (le topaze, depuis le 13/12 ; après le platine, depuis le 28/12/2026)
)

// mineSmelters : les grottes qui ont une fonderie (fer, cuivre, argent, or).
func mineSmelters() []int {
	var r []int
	for i, o := range MineOres {
		if o.Kind == mineSmelt {
			r = append(r, i)
		}
	}
	return r
}

// mineItems : les minerais, les lingots, les pierres (prix de vente : seuls les lingots de fer et
// de cuivre se vendent, à la ville ; l'or et les pierres serviront au bijoutier).
var mineItems = map[Item]ItemInfo{
	Charbon: {"Charbon", 60000}, MineraiFer: {"Minerai de fer", 300000}, MineraiCuivre: {"Minerai de cuivre", 400000},
	MineraiOr: {"Minerai d'or", 800000}, LingotFer: {"Lingot de fer", 2500000}, LingotCuivre: {"Lingot de cuivre", 3200000},
	LingotOr: {"Lingot d'or", 6000000}, SaphirBrut: {"Saphir brut", 1000000}, Saphir: {"Saphir", 5000000},
	EmeraudeBrute: {"Émeraude brute", 1500000}, Emeraude: {"Émeraude", 9000000}, RubisBrut: {"Rubis brut", 1800000},
	Rubis: {"Rubis", 14000000}, DiamantBrut: {"Diamant brut", 2000000}, Diamant: {"Diamant", 25000000},
	MineraiArgent: {"Minerai d'argent", 550000}, LingotArgent: {"Lingot d'argent", 4300000},
	MineraiPlatine: {"Minerai de platine", 900000}, LingotPlatine: {"Lingot de platine", 7000000}, // (28/12/2026)
	TopazeBrut: {"Topaze brute", 800000}, Topaze: {"Topaze", 3500000}, ObsidienneBrute: {"Obsidienne brute", 1900000}, Obsidienne: {"Obsidienne", 19000000},
}

func init() {
	for it, info := range mineItems {
		Items[it] = info
	}
}

// MineCitySold : ce que le train de la ville achète.
var MineCitySold = []Item{LingotFer, LingotCuivre}

// ---------------------------------------------------------------- état

// Mine : les wagonnets, les tapis, le train.
type Mine struct {
	Wagons []*Wagon
	Drones []*MineDrone         // les drones de l'entrepôt, vers le train des bijoux (bijtrain.go)
	Belts  map[string][]float64 // par machine : la position des objets sur le tapis (0 : sortie de la machine)
	Train  MineTrain
	Sold   int // lingots vendus à la ville
	routes map[[2]int]*mineRoute
}

// Wagon : un wagonnet (un par source).
type Wagon struct {
	Ore, K int
	S      float64 // distance parcourue depuis la source
	Cargo  int
	Phase  int // 0 : à la source (chargement) ; 1 : roule ; 2 : décharge
	next   int // prochain arrêt
	waitT  float64
	moveT  float64
	quota  int // charbon, à l'aller : sa part pour cette fonderie (-1 : tout ce qu'elle veut)
	Pos    V
	Dir    V
}

// MineTrain : le train de livraison de la ville.
type MineTrain struct {
	X     float64 // l'avant de la locomotive
	State int     // 0 : ailleurs ; 1 : arrive ; 2 : charge ; 3 : repart
	T     float64
	Load  int
	idle  float64
	speed float64
}

// mineRoute : le trajet d'un wagonnet, en boucle (sa voie, la voie commune, sa voie de retour).
type mineRoute struct {
	pts   []V
	cum   []float64
	la    float64 // longueur de sa voie propre jusqu'à l'aiguillage
	lm    float64 // longueur de la voie commune (de l'aiguillage d'aller à celui du retour)
	total float64
	stops []mineStop
}

type mineStop struct {
	m  float64 // position sur la voie commune
	st string  // la machine où décharger
}

// MineRouteMain : la voie commune d'une grotte (de l'aiguillage d'aller à celui du retour)
// et ses arrêts. Elle sert aussi au dessin des rails.
func MineRouteMain(i int) ([]V, []V) {
	gx := MineGX(i)
	o := &MineOres[i]
	if o.Kind == mineCoal {
		pts := []V{{gx - MineLaneDX, MineJoinY}, {gx - MineLaneDX, MineCoalA}}
		var stops []V
		sm := mineSmelters()
		for _, j := range sm {
			q := V{MineGX(j) - MineCoalDX, MineCoalA}
			pts = append(pts, q)
			stops = append(stops, q)
		}
		pts = append(pts, V{MineCoalEnd, MineCoalA}, V{MineCoalEnd, MineCoalR})
		for n := len(sm) - 1; n >= 0; n-- {
			j := sm[n]
			q := V{MineGX(j) - MineCoalDX, MineCoalR}
			pts = append(pts, q)
			stops = append(stops, q)
		}
		pts = append(pts, V{gx + MineLaneDX, MineCoalR}, V{gx + MineLaneDX, MineJoinY})
		return pts, stops
	}
	end := V{gx - MineLaneDX, MineEndY}
	return []V{{gx - MineLaneDX, MineJoinY}, end, {gx + MineLaneDX, MineEndY}, {gx + MineLaneDX, MineJoinY}}, []V{end}
}

// MineSpur : la voie propre d'une source (aller, puis retour).
func MineSpur(i, k int) (aller, retour []V) {
	gx, sx := MineGX(i), MineSrcX(i, k)
	aller = []V{{sx - 22, MineLoadY}, {sx - 22, mineSpurY}, {gx - MineLaneDX, MineJoinY}}
	retour = []V{{gx + MineLaneDX, MineJoinY}, {sx + 22, mineSpurY}, {sx + 22, MineLoadY}}
	return
}

func polyLen(pts []V) float64 {
	l := 0.0
	for i := 1; i < len(pts); i++ {
		l += pts[i].Sub(pts[i-1]).Len()
	}
	return l
}

func (m *Mine) route(i, k int) *mineRoute {
	key := [2]int{i, k}
	if r := m.routes[key]; r != nil {
		return r
	}
	a, b := MineSpur(i, k)
	main, stops := MineRouteMain(i)
	r := &mineRoute{la: polyLen(a), lm: polyLen(main)}
	r.pts = append(append(append([]V{}, a...), main[1:]...), b[1:]...)
	r.pts = append(r.pts, a[0]) // (le petit saut d'une voie à l'autre, devant la source)
	r.cum = make([]float64, len(r.pts))
	for j := 1; j < len(r.pts); j++ {
		r.cum[j] = r.cum[j-1] + r.pts[j].Sub(r.pts[j-1]).Len()
	}
	r.total = r.cum[len(r.cum)-1]
	// les arrêts : leur position sur la voie commune
	d := 0.0
	for j := 1; j < len(main); j++ {
		seg := main[j].Sub(main[j-1]).Len()
		for _, q := range stops {
			if q == main[j] {
				st := MineOres[i].Mach
				if MineOres[i].Kind == mineCoal {
					st = MineOres[coalStopOre(q)].Mach
				}
				r.stops = append(r.stops, mineStop{m: d + seg, st: st})
			}
		}
		d += seg
	}
	m.routes[key] = r
	return r
}

// coalStopOre : la fonderie desservie par cet arrêt de la ligne du charbon.
func coalStopOre(q V) int {
	for _, j := range mineSmelters() {
		if math.Abs(q.X-(MineGX(j)-MineCoalDX)) < 1 {
			return j
		}
	}
	return 1
}

// at : la position et la direction à la distance s du départ.
func (r *mineRoute) at(s float64) (V, V) {
	s = math.Max(0, math.Min(r.total, s))
	for j := 1; j < len(r.pts); j++ {
		if s <= r.cum[j] || j == len(r.pts)-1 {
			seg := r.cum[j] - r.cum[j-1]
			d := r.pts[j].Sub(r.pts[j-1])
			if seg < 1e-6 {
				return r.pts[j], V{0, 1}
			}
			t := (s - r.cum[j-1]) / seg
			return r.pts[j-1].Add(d.Mul(t)), d.Mul(1 / seg)
		}
	}
	return r.pts[0], V{0, 1}
}

// ---------------------------------------------------------------- le lieu

func mineSrcID(i, k int) string { return "src_" + MineOres[i].ID + "_" + itoa(k+1) }

// MineDrillKey, MineWagonKey : les achats de la foreuse et du wagonnet d'une source.
func MineDrillKey(i, k int) string { return "foreuse_" + MineOres[i].ID + "_" + itoa(k+1) }
func MineWagonKey(i, k int) string { return "wagonnet_" + MineOres[i].ID + "_" + itoa(k+1) }

// MineStoreID : la case de l'entrepôt d'un minerai (rien pour le charbon).
func MineStoreID(i int) string { return "stock_" + MineOres[i].ID }

func newMine(g *Game) *Place {
	p := &Place{ID: "mine", Name: "La mine", W: MineW, H: ParkH, Top: MineTop, g: g, rng: rand.New(rand.NewSource(211)), Rep: 3, Price: 1, SellMult: 1}
	p.Mine = &Mine{Belts: map[string][]float64{}, routes: map[[2]int]*mineRoute{}}
	p.SpawnL, p.SpawnR = V{-250, laneE}, V{MineW + 250, laneW}
	p.Gate = V{MineGX(1), roadY + 40}
	k := p.key
	spot := func(id, label string, z Rect, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: done})
	}
	for i := range MineOres {
		i := i
		o := &MineOres[i]
		for s := 0; s < 3; s++ {
			s := s
			id := mineSrcID(i, s)
			sx := MineSrcX(i, s)
			cost := math.Round(o.Cost * mineSrcMult[s])
			u := &Unlock{ID: id, Name: o.SrcName[s], Cost: cost, Zone: Rect{sx - 80, MineSrcY - 75, 160, 130},
				Hint: "Une source à creuser : achète ensuite sa foreuse et son wagonnet."}
			switch {
			case s > 0:
				prev := mineSrcID(i, s-1)
				u.Requires = func() bool { return p.unlockDone(prev) }
				u.Secret = true
			case i >= 2:
				m := MineOres[i-1].Mach
				u.Requires = func() bool { st := p.Station(m); return st != nil && st.Built }
				u.Locked = o.Locked
			}
			p.Unlocks = append(p.Unlocks, u)
			st := &Station{ID: id, Name: o.SrcName[s], Kind: Store, Item: o.Raw, PileMax: 20, Unlock: id}
			st.Body = Rect{sx - 1, MineCaveY0 + 40, 2, 2} // (rien de solide : la foreuse est dessinée à part)
			st.Zone = Rect{-1000, -1000, 0, 0}
			p.Stations = append(p.Stations, st)
			dk, wk := MineDrillKey(i, s), MineWagonKey(i, s)
			p.ups = append(p.ups,
				&Upgrade{Key: k(dk), Name: "Foreuse", Max: 1, Costs: []float64{math.Round(cost * 0.6)},
					Desc: func(int) string { return "Elle creuse la source sans s'arrêter, tant que son tas n'est pas plein." }},
				&Upgrade{Key: k(wk), Name: "Wagonnet", Max: 1, Costs: []float64{math.Round(cost * 0.5)},
					Desc: func(int) string { return "Il se charge au pied de la foreuse et descend vider son minerai." }})
			spot(dk, "Foreuse", Rect{sx - 65, MineSrcY - 70, 130, 124}, func(int) string { return "La foreuse se met à creuser !" })
			spot(wk, "Wagonnet", Rect{sx - 65, MineLoadY - 158, 130, 124}, func(int) string { return "Nouveau wagonnet !" })
		}
		if o.Kind == mineCoal {
			continue
		}
		// la fonderie ou la machine de la laverie, puis sa case à l'entrepôt
		gx := MineGX(i)
		u := &Unlock{ID: o.Mach, Name: o.MachName, Cost: o.MCost, Zone: Rect{gx - 90, MineBldY + 130, 180, 130},
			Requires: func() bool { return p.unlockDone(mineSrcID(i, 0)) }, Locked: "Achète d'abord la source, en haut"} // (29/12 : un testeur cherchait à acheter la fonderie avant la source)
		m := &Station{ID: o.Mach, Name: o.MachName, Kind: Machine, Item: o.Out, Inputs: []Item{o.Raw}, BufMax: 40, PileMax: 6, Unlock: o.Mach}
		if o.Kind == mineSmelt {
			u.Hint = "Elle fond le minerai avec du charbon : un minerai et un charbon pour un lingot."
			m.Inputs = append(m.Inputs, Charbon)
			m.BaseCost = o.MCost // (le prix de sa case « Stock »)
			m.Time = 2.5
			m.Body = Rect{gx - 280, MineBldY, 560, MineBldH}
		} else {
			u.Hint = "Elle lave et tamise les pierres brutes : il en faut " + itoa(o.Ratio) + " pour une pierre pure."
			m.Time = 2
			m.Body = Rect{gx - 230, MineBldY + 40, 460, MineBldH - 80}
		}
		m.Zone = Rect{-1000, -1000, 0, 0}
		p.Unlocks = append(p.Unlocks, u)
		p.Stations = append(p.Stations, m)
		sto := &Station{ID: MineStoreID(i), Name: "Entrepôt : " + Items[o.Out].Name, Kind: Store, Item: o.Out, StockMax: 40, Unlock: o.Mach}
		sto.Body = Rect{gx - 250, MineStoreY, 500, MineStoreH}
		sto.Zone = Rect{-1000, -1000, 0, 0}
		p.Stations = append(p.Stations, sto)
		if MineHasDrone(i) { // son drone, vers le train des bijoux ou celui de la ville (12/12)
			dk := MineDroneKey(i)
			city := MineToCity(i)
			p.ups = append(p.ups, &Upgrade{Key: k(dk), Name: "Drone", Max: 1, Costs: []float64{math.Round(o.MCost * 0.5)},
				Desc: func(int) string {
					if city {
						return tr.F("Quand le train de la ville est à quai, il prend à l'entrepôt des « {produit} » et les charge dans un wagon.", "produit", tr.T(Items[o.Out].Name))
					}
					return tr.F("Quand le train des bijoux est à quai, il prend à l'entrepôt des « {produit} » et les charge dans un wagon.", "produit", tr.T(Items[o.Out].Name))
				}})
			pad := MineDronePad(i)
			spot(dk, "Drone", Rect{pad.X - 5, pad.Y - 10, 130, 124}, func(int) string {
				if city {
					return "Nouveau drone : il chargera le train de la ville !"
				}
				return "Nouveau drone : il chargera le train des bijoux !"
			})
		}
	}
	// la première source de charbon est offerte
	first := p.Unlocks[0]
	first.Cost, first.Done = 0, true
	p.Stations[0].Built = true
	// l'entrepôt et le train
	p.ups = append(p.ups,
		&Upgrade{Key: k("entrepot"), Name: "Entrepôt", Max: 10, Base: 30000, Mult: 1.7,
			Desc: func(l int) string {
				return "Chaque case de l'entrepôt contient " + itoa(MineStoreMax(l)) + " lingots ou pierres."
			}},
		&Upgrade{Key: k("train"), Name: "Train de la ville : wagon", Max: TrainWagonsMax - 1, Base: 20000, Mult: 1.8,
			Desc: func(l int) string {
				return tr.F("Le train de la ville a {n} wagon(s) (5 au plus) : il emporte {m} lingots à chaque passage.",
					"n", itoa(TrainCars(l)), "m", itoa(TrainCars(l)*p.MineWagonTrainCap()))
			}},
		// (12/12 : « c'est plus logique de l'agrandir là-bas » : la case était à la bijouterie)
		&Upgrade{Key: k("train_bijoux"), Name: "Train des bijoux : wagon", Max: BijTrainWagonsMax - 1, Base: 14000, Mult: 1.8,
			Desc: func(l int) string {
				return tr.F("Le train des bijoux a {n} wagon(s) (6 au plus) : il apporte {m} lingots ou pierres à chaque voyage.",
					"n", itoa(BijTrainCarsAt(l)), "m", itoa(BijTrainCarsAt(l)*p.MineWagonTrainCap()))
			}},
		// (24/12) le train du bricolage : ses wagons à lui, ses points à lui
		&Upgrade{Key: k("train_brico"), Name: "Train du bricolage : wagon", Max: TrainWagonsMax - 1, Base: 18000, Mult: 1.8,
			Desc: func(l int) string {
				return tr.F("Le train du bricolage a {n} wagon(s) (5 au plus) : il apporte {m} lingots de fer à chaque voyage.",
					"n", itoa(TrainCars(l)), "m", itoa(TrainCars(l)*p.g.BricoWagonCap()))
			}})
	spot("entrepot", "Entrepôt +", Rect{MineGX(0) - 140, MineStoreY + 40, 130, 124}, func(l int) string {
		return "Entrepôt agrandi : " + itoa(MineStoreMax(l)) + " par case !"
	})
	spot("train", "Train de la ville : wagon +1", Rect{MineGX(0) + 10, MineStoreY + 40, 130, 124}, func(l int) string { return "Un wagon de plus au train de la ville !" })
	spot("train_bijoux", "Train des bijoux : wagon +1", Rect{MineGX(0) + 10, MineStoreY + 184, 130, 124}, func(l int) string { return "Un wagon de plus au train des bijoux !" })
	spot("train_brico", "Train du bricolage : wagon +1", Rect{MineGX(0) + 10, MineStoreY + 328, 130, 124}, func(l int) string { return "Un wagon de plus au train du bricolage !" })
	p.setupYard(-620)
	// la caisse des commandes de la ville : à la gare (c'est le train qui livre ; rien à y déposer)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	cmd.Body = Rect{MineGX(1) - 100, MineGareY - 160, 200, 140}
	cmd.Zone = Rect{-1000, -1000, 0, 0}
	p.Stations = append(p.Stations, cmd)
	p.Mine.Train.T = 8
	return p
}

// unlockDone : ce déblocage est-il acheté ?
func (p *Place) unlockDone(id string) bool {
	for _, u := range p.Unlocks {
		if u.ID == id {
			return u.Done
		}
	}
	return false
}

// MineStoreMax : une case de l'entrepôt au niveau l.
func MineStoreMax(l int) int { return 40 + 20*l }

// LES TRAINS (12/12) : le train de la ville et celui de la bijouterie ont d'abord un seul wagon,
// cinq au plus (une case par wagon) ; des points du primaire agrandissent la contenance de chaque
// wagon et la vitesse du train.
const TrainWagonsMax = 5

// TrainCars : les wagons d'un train dont la case « wagon » est au niveau l.
func TrainCars(l int) int { return 1 + max(0, min(l, TrainWagonsMax-1)) }

// BijTrainWagonsMax : (28/12/2026, demande : « vu le nombre de zones à la bijouterie, faudrait-il proposer l'achat d'un
// wagon supplémentaire au train pour tout transporter ? » ; « oui ») le train des bijoux a un 6e wagon.
const BijTrainWagonsMax = 6

func BijTrainCarsAt(l int) int { return 1 + max(0, min(l, BijTrainWagonsMax-1)) }

// TrainWagonCapAt : la contenance d'un wagon avec n points (30, +1 par point).
func TrainWagonCapAt(n int) int { return 30 + n }

// TrainSpeedAt : la vitesse d'un train avec n points (+3 % par point).
func TrainSpeedAt(n int) float64 { return 1 + 0.03*float64(n) }

// MineWagonTrainCap : la contenance d'un wagon du train de la ville.
func (p *Place) MineWagonTrainCap() int { return TrainWagonCapAt(p.g.Levels[p.key("pts_train_cap")]) }

// MineTrainCap : ce qu'emporte le train de la ville.
func (p *Place) MineTrainCap() int { return p.MineTrainCars() * p.MineWagonTrainCap() }

// MineTrainSpeed : la vitesse du train de la ville (points du primaire).
func (p *Place) MineTrainSpeed() float64 {
	return TrainSpeedAt(p.g.Levels[p.key("pts_train_vit")]) * p.g.boostF("garage", "") // (13/12 : cadeau du garagiste)
}

// MineTrainCars : les wagons du train de la ville.
func (p *Place) MineTrainCars() int { return TrainCars(p.g.Levels[p.key("train")]) }

func (p *Place) mineLv(id string) int { return p.g.Levels[p.key(id)] }

// MineDrillOn, MineWagonOn : la foreuse, le wagonnet de cette source sont-ils achetés ?
func (p *Place) MineDrillOn(i, k int) bool { return p.mineLv(MineDrillKey(i, k)) > 0 }
func (p *Place) MineWagonOn(i, k int) bool { return p.mineLv(MineWagonKey(i, k)) > 0 }

// MineSrcOpen : la source est-elle achetée ?
func (p *Place) MineSrcOpen(i, k int) bool {
	st := p.Station(mineSrcID(i, k))
	return st != nil && st.Built
}

// MineSource : la station d'une source (son tas de minerai : Pile).
func (p *Place) MineSource(i, k int) *Station { return p.Station(mineSrcID(i, k)) }

// mineSpotVisible : la foreuse une fois la source achetée, le wagonnet une fois la foreuse achetée.
func (p *Place) mineSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	if u == nil || p.g.Levels[u.Key] >= u.Max {
		return false
	}
	for i := range MineOres {
		if MineHasDrone(i) && sp.ID == MineDroneKey(i) { // (le drone : dès la machine construite, même sans la bijouterie, 18/12)
			return p.stationBuilt(MineOres[i].Mach)
		}
		for k := 0; k < 3; k++ {
			switch sp.ID {
			case MineDrillKey(i, k):
				return p.MineSrcOpen(i, k)
			case MineWagonKey(i, k):
				return p.MineDrillOn(i, k)
			}
		}
	}
	for i := 1; i < len(MineOres); i++ {
		if st := p.Station(MineOres[i].Mach); st != nil && st.Built {
			if sp.ID == "train" {
				return p.mineCityOpen()
			}
			if sp.ID == "train_bijoux" { // (une fois la bijouterie achetée)
				return p.mineBij() != nil
			}
			if sp.ID == "train_brico" { // (24/12 : une fois le bricolage acheté)
				return p.mineBrico() != nil
			}
			return true
		}
	}
	return false
}

// mineCityOpen : une fonderie de fer ou de cuivre : le train de la ville passe.
func (p *Place) mineCityOpen() bool {
	for _, id := range []string{"fonderie_fer", "fonderie_cuivre"} {
		if st := p.Station(id); st != nil && st.Built {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- vitesses (points de l'école)

// MineDrillSpeed : la vitesse des foreuses d'une grotte (+3 % par point).
func (p *Place) MineDrillSpeed(i int) float64 {
	return 1 + 3*p.ptsF("pts_"+MineOres[i].ID+"_for")
}

// MineWagonSpeed : la vitesse des wagonnets d'une grotte (+3 % par point), en pixels par seconde.
func (p *Place) MineWagonSpeed(i int) float64 {
	return 240 * (1 + 3*p.ptsF("pts_"+MineOres[i].ID+"_wag"))
}

// MineWagonCap : la charge d'un wagonnet (10, +1 tous les 2 points).
func (p *Place) MineWagonCap(i int) int {
	return MineWagonCapAt(p.g.Levels[p.key("pts_"+MineOres[i].ID+"_cap")])
}

// MineWagonCapAt : la charge d'un wagonnet avec n points.
func MineWagonCapAt(n int) int { return 10 + n/2 }

// MineRatio : pierres brutes pour une pierre pure (de Ratio au départ à 1 avec tous les points).
func (p *Place) MineRatio(i int) float64 {
	return MineRatioAt(i, p.g.Levels[p.key("pts_"+MineOres[i].ID+"_tri")])
}

// MineRatioAt : la même chose avec n points de rentabilité.
func MineRatioAt(i, n int) float64 {
	// (13/12, demande : « le but est que ça soit cher : 10 points = 0,1 plus rentable, quelle que soit la pierre »,
	// jusqu'à 1 pour 1 : MineTriMaxOf)
	return float64(MineOres[i].Ratio) - 0.01*float64(max(0, min(n, MineTriMaxOf(i)))) // (pts_<pierre>_tri)
}

func (p *Place) mineMachSpeed(o *MineOre) (float64, float64) {
	if o.Kind == mineSmelt {
		return 1 + 3*p.ptsF("pts_fonte_vit"), RentSave(p.g.Levels[p.key("pts_fonte_rent")])
	}
	return 1 + 3*p.ptsF("pts_lave_vit"), 0
}

// ---------------------------------------------------------------- simulation

func (p *Place) stepMine(dt float64, active bool) {
	g := p.g
	m := p.Mine
	if active && g.Player != nil {
		p.interact(g.Player, dt) // (achats au sol)
	}
	if p.Burning() {
		return // (tout s'arrête pendant l'incendie)
	}
	m.syncWagons(p)
	// les foreuses
	for i := range MineOres {
		f := p.MineDrillSpeed(i)
		for k := 0; k < 3; k++ {
			src := p.MineSource(i, k)
			if src == nil || !src.Built || !p.MineDrillOn(i, k) {
				continue
			}
			src.Working = src.Pile < src.PileMax
			if !src.Working {
				continue
			}
			src.Timer += dt * f
			if src.Timer >= MineOres[i].Drill {
				src.Timer = 0
				src.Pile++
				g.made(MineOres[i].Raw)
			}
		}
	}
	// les wagonnets (dans l'ordre : ceux de devant d'abord, pour qu'on les suive bien)
	for _, w := range m.Wagons {
		p.stepWagon(w, dt)
	}
	// les machines, les tapis, l'entrepôt
	sm := p.g.Levels[p.key("entrepot")]
	for i := range MineOres {
		o := &MineOres[i]
		if o.Kind == mineCoal {
			continue
		}
		mc := p.Station(o.Mach)
		sto := p.Station(MineStoreID(i))
		if mc == nil || !mc.Built {
			continue
		}
		sto.StockMax = MineStoreMax(sm)
		p.stepMineMachine(i, mc, dt)
		spd, _ := p.mineMachSpeed(o) // (13/12, demande : le tapis accélère avec sa machine)
		p.stepBelt(mc, sto, dt*spd)
	}
	p.stepTrain(dt)
	p.stepMineDrones(dt)
}

// syncWagons : un wagonnet par source dont le wagonnet est acheté (achat, sauvegarde).
func (m *Mine) syncWagons(p *Place) {
	have := map[[2]int]bool{}
	for _, w := range m.Wagons {
		have[[2]int{w.Ore, w.K}] = true
	}
	for i := range MineOres {
		for k := 0; k < 3; k++ {
			if have[[2]int{i, k}] || !p.MineWagonOn(i, k) || !p.MineSrcOpen(i, k) {
				continue
			}
			w := &Wagon{Ore: i, K: k}
			w.Pos, w.Dir = m.route(i, k).at(0)
			m.Wagons = append(m.Wagons, w)
		}
	}
}

// mineDestOK : la machine où va ce wagonnet existe-t-elle (le charbon : au moins une fonderie) ?
func (p *Place) mineDestOK(i int) bool {
	if MineOres[i].Kind == mineCoal {
		for _, j := range mineSmelters() {
			if st := p.Station(MineOres[j].Mach); st != nil && st.Built {
				return true
			}
		}
		return false
	}
	st := p.Station(MineOres[i].Mach)
	return st != nil && st.Built
}

func (p *Place) stepWagon(w *Wagon, dt float64) {
	m := p.Mine
	r := m.route(w.Ore, w.K)
	o := &MineOres[w.Ore]
	src := p.MineSource(w.Ore, w.K)
	capa := p.MineWagonCap(w.Ore)
	switch w.Phase {
	case 0: // à la source : il se charge
		w.waitT += dt
		w.moveT += dt
		for w.moveT >= 0.12 && w.Cargo < capa && src.Pile > 0 {
			w.moveT -= 0.12
			src.Pile--
			w.Cargo++
		}
		w.moveT = math.Min(w.moveT, 0.12)
		if p.mineDestOK(w.Ore) && (w.Cargo >= capa || (w.Cargo > 0 && src.Pile == 0 && w.waitT >= 15)) {
			w.Phase, w.next, w.waitT = 1, 0, 0
		}
	case 1: // il roule
		target := w.S + p.MineWagonSpeed(w.Ore)*dt
		stopAt := -1.0
		for w.next < len(r.stops) {
			sp := r.stops[w.next]
			if w.Cargo == 0 || !p.stationBuilt(sp.st) {
				w.next++ // (vide : il rentre sans s'arrêter ; une fonderie pas encore achetée)
				continue
			}
			if o.Kind == mineCoal && !p.coalWanted(sp.st) && r.la+sp.m > w.S+1 {
				w.next++ // (la fonderie a assez de charbon : il passe)
				continue
			}
			stopAt = r.la + sp.m
			break
		}
		if stopAt >= 0 && target >= stopAt {
			target = stopAt
		}
		target = p.mineClamp(w, r, target)
		w.S = math.Max(w.S, target)
		if stopAt >= 0 && w.S >= stopAt-0.01 {
			w.Phase, w.moveT, w.quota = 2, 0, -1
			if na := len(r.stops) / 2; o.Kind == mineCoal && w.next < na { // (les arrêts de l'aller : un par fonderie)
				// à l'aller, chaque fonderie reçoit sa part (l'or n'attend pas que le fer soit plein) ;
				// au retour, ce qui reste va à qui en veut
				n := 0
				for j := w.next; j < na; j++ {
					if p.coalWanted(r.stops[j].st) {
						n++
					}
				}
				w.quota = (w.Cargo + max(n, 1) - 1) / max(n, 1)
			}
		}
		if w.S >= r.total-0.01 {
			w.S, w.Phase, w.waitT, w.next = 0, 0, 0, 0
		}
	case 2: // il décharge
		sp := r.stops[w.next]
		st := p.Station(sp.st)
		w.moveT += dt
		for w.moveT >= 0.1 && w.Cargo > 0 && st.Buf[o.Raw] < st.BufMax && w.quota != 0 {
			w.moveT -= 0.1
			st.Buf[o.Raw]++
			w.Cargo--
			if w.quota > 0 {
				w.quota--
			}
		}
		w.moveT = math.Min(w.moveT, 0.1)
		full := st.Buf[o.Raw] >= st.BufMax
		if w.Cargo == 0 || (o.Kind == mineCoal && (full || w.quota == 0)) {
			w.next++
			w.Phase = 1
		}
	}
	w.Pos, w.Dir = r.at(w.S)
}

func (p *Place) stationBuilt(id string) bool {
	st := p.Station(id)
	return st != nil && st.Built
}

// coalWanted : la fonderie peut-elle prendre du charbon ?
func (p *Place) coalWanted(id string) bool {
	st := p.Station(id)
	return st != nil && st.Built && st.Buf[Charbon] < st.BufMax
}

// mineClamp : sur la voie commune, un wagonnet reste à mineGap derrière celui qui le précède
// (et n'y entre pas tant que l'entrée est occupée).
func (p *Place) mineClamp(w *Wagon, r *mineRoute, target float64) float64 {
	mi := w.S - r.la
	mt := target - r.la
	if mt < 0 || mi > r.lm {
		return target // (sur sa voie propre : personne d'autre)
	}
	for _, o := range p.Mine.Wagons {
		if o == w || o.Ore != w.Ore {
			continue
		}
		ro := p.Mine.route(o.Ore, o.K)
		mo := o.S - ro.la
		if mo < 0 || mo > ro.lm {
			continue // (pas sur la voie commune)
		}
		if o.Phase == 0 {
			continue
		}
		ahead := mo > mi || (mo == mi && p.mineIdx(o) < p.mineIdx(w))
		if !ahead {
			continue
		}
		if lim := mo - mineGap; mt > lim {
			mt = lim
		}
	}
	if mi < 0 && mt < 0 {
		return math.Max(w.S, r.la-1) // (il attend à l'aiguillage)
	}
	return math.Max(w.S, mt+r.la)
}

func (p *Place) mineIdx(w *Wagon) int {
	for i, o := range p.Mine.Wagons {
		if o == w {
			return i
		}
	}
	return 0
}

// stepMineMachine : la fonderie (1 minerai + 1 charbon) ou la machine de la laverie (des
// pierres brutes pour une pierre pure).
func (p *Place) stepMineMachine(i int, s *Station, dt float64) {
	o := &MineOres[i]
	f, rent := p.mineMachSpeed(o)
	need := 1
	if o.Kind == mineGem {
		need = int(math.Ceil(p.MineRatio(i) - 1e-9))
	}
	ok := s.Pile < s.PileMax && s.Buf[o.Raw] >= need
	if o.Kind == mineSmelt && s.Buf[Charbon] == 0 {
		ok = false
	}
	s.Working = ok
	if !ok {
		return
	}
	s.Timer += dt * f
	if s.Timer < s.Time {
		return
	}
	s.Timer = 0
	if o.Kind == mineGem {
		r := p.MineRatio(i)
		n := int(math.Floor(r))
		if p.rand() < r-float64(n) {
			n++
		}
		s.Buf[o.Raw] -= min(s.Buf[o.Raw], max(1, n))
	} else if p.rand() >= rent {
		s.Buf[o.Raw]--
		s.Buf[Charbon]--
	}
	s.Pile++
	p.g.made(o.Out)
}

// MineBeltLen : la longueur du tapis (de la machine à l'entrepôt).
func MineBeltLen() float64 { return MineStoreY - (MineBldY + MineBldH) }

const mineBeltV, mineBeltGap = 110.0, 46.0

// stepBelt : le tapis roulant porte ce qui sort de la machine jusqu'à l'entrepôt (dt : multiplié par la vitesse
// de la machine, points « Fonte : vitesse » ou « Lavage : vitesse »).
func (p *Place) stepBelt(s, sto *Station, dt float64) {
	b := p.Mine.Belts[s.ID]
	L := MineBeltLen()
	// les objets avancent ; le premier entre à l'entrepôt s'il y a de la place
	for j := range b {
		lim := L
		if j > 0 {
			lim = b[j-1] - mineBeltGap
		}
		b[j] = math.Min(lim, b[j]+mineBeltV*dt)
	}
	if len(b) > 0 && b[0] >= L-0.01 && sto.Stock < sto.StockMax {
		sto.Stock++
		b = b[1:]
	}
	if s.Pile > 0 && (len(b) == 0 || b[len(b)-1] >= mineBeltGap) {
		s.Pile--
		b = append(b, 0)
	}
	p.Mine.Belts[s.ID] = b
}

// ---------------------------------------------------------------- le train de la ville

const (
	mineTrainEvery = 50.0
	mineTrainV     = 700.0
)

// MineTrainStart : l'avant du train, quand il arrive (hors de l'écran, à gauche).
func (p *Place) MineTrainStart() float64 { return p.MinX() - 400 }

func (p *Place) stepTrain(dt float64) {
	t := &p.Mine.Train
	if !p.mineCityOpen() {
		t.State = 0
		return
	}
	switch t.State {
	case 0:
		t.T -= dt * p.MineTrainSpeed() // (plus rapide : il revient plus tôt)
		if t.T <= 0 {
			t.State, t.X, t.Load, t.idle, t.speed = 1, p.MineTrainStart(), 0, 0, mineTrainV*p.MineTrainSpeed()
		}
	case 1:
		left := MineTrainStop() - t.X
		t.speed = math.Min(mineTrainV*p.MineTrainSpeed(), 40+math.Sqrt(2*260*math.Max(0, left)))
		t.X = math.Min(MineTrainStop(), t.X+t.speed*dt)
		if t.X >= MineTrainStop()-0.5 {
			t.State, t.T, t.speed = 2, 0, 0
		}
	case 2: // à quai : les drones de l'entrepôt le chargent (12/12 : stepMineDrones, mineCityLoad)
		t.T += dt
		t.idle += dt
		if t.Load >= p.MineTrainCap() || (t.T >= TrainDwell && t.idle >= 3) {
			t.State, t.speed = 3, 60
		}
	case 3:
		t.speed = math.Min(mineTrainV*p.MineTrainSpeed(), t.speed+300*dt)
		t.X += t.speed * dt
		if t.X > p.MaxX()+400+p.MineTrainLen() {
			t.State, t.T = 0, mineTrainEvery
		}
	}
}

// MineTrainLen : la longueur du train (locomotive et wagons).
func (p *Place) MineTrainLen() float64 { return 300 + 230*float64(p.MineTrainCars()) }

// mineCityLoad : un drone pose un lingot dans le train de la ville : d'abord pour sa commande spéciale, sinon
// la ville l'achète.
func (p *Place) mineCityLoad(it Item) {
	t := &p.Mine.Train
	t.Load++
	at := V{MineTrainStop() - 300, MineTrainY - 120}
	if o := p.mineOrder(); o != nil && o.Need(it) > 0 { // (pour la commande spéciale de la ville)
		o.add(it)
		if o.Done() {
			p.g.Levels[p.key("commandes")]++ // (le badge « Au service de la ville »)
			p.g.finishOrder(at)
		}
		return
	}
	p.Mine.Sold++
	price := Items[it].Price * p.g.priceMult(p) * p.SellMult
	p.g.earn(price, at, p.ID)
}

// WhoVille : la ville, qui passe à la mine ses commandes spéciales de lingots (livrées par le train).
const WhoVille = "la ville de Clairbourg"

// mineOrder : la commande spéciale de la ville en cours (nil s'il n'y en a pas).
func (p *Place) mineOrder() *Order {
	if o := p.g.Order; o != nil && o.At == p.ID {
		return o
	}
	return nil
}

// cityOrder : une commande spéciale de la ville : des lingots de fer (et de cuivre, si la fonderie
// est achetée), de 30 à 70 % d'un train plein de chaque (10 au moins), à charger en 10 minutes.
func (g *Game) cityOrder() *Order {
	p := g.Place("mine")
	if p == nil || !p.Owned || !p.stationBuilt("fonderie_fer") {
		return nil
	}
	capa := p.MineTrainCap()
	n := func() int { return max(10, int(float64(capa)*(0.3+0.4*g.rng.Float64())/5)*5) }
	o := &Order{Who: WhoVille, At: "mine", Left: schoolTime, Total: schoolTime, Fast: 180,
		Lines: []OrderLine{{It: LingotFer, N: n()}}}
	if p.stationBuilt("fonderie_cuivre") {
		o.Lines = append(o.Lines, OrderLine{It: LingotCuivre, N: n()})
	}
	return o
}

// MineBelt : les objets sur le tapis d'une machine (positions de 0 à MineBeltLen).
func (p *Place) MineBelt(id string) []float64 { return p.Mine.Belts[id] }

// ---------------------------------------------------------------- sauvegarde

// mineFlush : avant d'écrire la sauvegarde, le chargement des wagonnets retourne au tas de sa
// source et ce qui roule sur les tapis à la machine (rien ne se perd).
func (p *Place) mineFlush(ps *PlaceSave) {
	p.mineDroneFlush(ps)
	for _, w := range p.Mine.Wagons {
		if w.Cargo > 0 {
			ps.Pile[mineSrcID(w.Ore, w.K)] += w.Cargo
		}
	}
	for id, b := range p.Mine.Belts {
		if len(b) > 0 {
			ps.Pile[id] += len(b)
		}
	}
}

// ---------------------------------------------------------------- points de l'école

// MineTriMaxOf : les points de rentabilité de la machine de la grotte i, au plus : de quoi descendre à 1 pour 1
// (0,01 par point : 100 pour le topaze, 200 pour le saphir… 900 pour le diamant).
func MineTriMaxOf(i int) int { return 100 * max(0, MineOres[i].Ratio-1) }

// MineTriMaxKey : la même chose pour la clé d'un point (pts_<pierre>_tri ; 0 : ce n'en est pas un).
func MineTriMaxKey(key string) int {
	for i, o := range MineOres {
		if key == "pts_"+o.ID+"_tri" {
			return MineTriMaxOf(i)
		}
	}
	return 0
}

// minePointKinds : tout est au primaire (il n'y a personne à former) : par grotte, la vitesse
// des foreuses, celle des wagonnets et leur charge ; la fonte (vitesse, rentabilité) ; le lavage
// (vitesse de toutes les machines) et la rentabilité de chaque machine de la laverie.
func (p *Place) minePointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	pct3 := func(n int) string { return pctVal(3 * n) }
	for _, o := range MineOres {
		add("pts_"+o.ID+"_for", "ouvrier", o.Name, "Foreuses : vitesse", "Les foreuses de cette grotte creusent plus vite (+3 % par point).", pct3)
		add("pts_"+o.ID+"_wag", "ouvrier", o.Name, "Wagonnets : vitesse", "Les wagonnets de cette grotte roulent plus vite (+3 % par point).", pct3)
		add("pts_"+o.ID+"_cap", "ouvrier", o.Name, "Wagonnets : charge", "Un minerai de plus par wagonnet tous les 2 points (10 au départ).",
			func(n int) string { return itoa(MineWagonCapAt(n)) + " par voyage" })
	}
	add("pts_train_vit", "ouvrier", "Trains", "Trains : vitesse", "Les deux trains (celui de la ville et celui des bijoux) roulent plus vite et reviennent plus tôt (+3 % par point).", pct3)
	add("pts_train_cap", "ouvrier", "Trains", "Trains : wagons", "Chaque wagon des deux trains (celui de la ville et celui des bijoux) emporte un lingot ou une pierre de plus par point (30 au départ).",
		func(n int) string { return tr.F("{n} par wagon", "n", itoa(TrainWagonCapAt(n))) })
	// (24/12) le train du bricolage : ses points à lui (« mettre des points primaire pour améliorer les wagons »)
	add("pts_train3_vit", "ouvrier", "Train du bricolage", "Train du bricolage : vitesse", "Le train du bricolage roule plus vite et revient plus tôt (+3 % par point).", pct3)
	add("pts_train3_cap", "ouvrier", "Train du bricolage", "Train du bricolage : wagons", "Chaque wagon du train du bricolage emporte un lingot de fer de plus par point (30 au départ).",
		func(n int) string { return tr.F("{n} par wagon", "n", itoa(TrainWagonCapAt(n))) })
	add("pts_dr_vit", "ouvrier", "Drones", "Drones : vitesse", "Les drones de l'entrepôt volent plus vite (+3 % par point).", pct3)
	add("pts_dr_cap", "ouvrier", "Drones", "Drones : charge", "Chaque drone de l'entrepôt emporte un lingot ou une pierre de plus par point (10 au départ).",
		func(n int) string { return tr.F("{n} par voyage", "n", itoa(MineDroneCapAt(n))) })
	add("pts_fonte_vit", "ouvrier", "Fonderies", "Fonte : vitesse", "Les fonderies fondent plus vite, et leurs tapis roulants vont plus vite (+3 % par point ; elles consomment autant).", pct3)
	add("pts_fonte_rent", "ouvrier", "Fonderies", "Fonte : rentabilité", "Chaque lingot peut être gratuit : il ne consomme alors ni minerai ni charbon.", rentVal)
	add("pts_lave_vit", "ouvrier", "Laverie", "Lavage : vitesse", "Toutes les machines de la laverie lavent et tamisent plus vite, et leurs tapis roulants vont plus vite (+3 % par point).", pct3)
	names := map[string]string{"topaze": "Topazes : rentabilité", "jade": "Saphirs : rentabilité", "emeraude": "Émeraudes : rentabilité",
		"rubis": "Rubis : rentabilité", "obsidienne": "Obsidiennes : rentabilité", "diamant": "Diamants : rentabilité"}
	for i, o := range MineOres {
		if o.Kind != mineGem {
			continue
		}
		i := i
		add("pts_"+o.ID+"_tri", "ouvrier", "Laverie", names[o.ID],
			tr.F("Il faut moins de pierres brutes pour une pierre pure : 0,1 de moins tous les 10 points ({n} au départ, 1 avec tous les points).", "n", itoa(o.Ratio)),
			func(n int) string { return mineDec(MineRatioAt(i, n)) + " pour 1" })
	}
	add("pts_comptable", "comptable", "Comptables", "Vente à la ville", "La ville paie les lingots de fer et de cuivre plus cher (+1 % par point).", pctVal)
}

// mineDec : un nombre avec au plus un chiffre après la virgule (1,5).
func mineDec(v float64) string {
	t := int(math.Round(v * 10))
	if t%10 == 0 {
		return itoa(t / 10)
	}
	return itoa(t/10) + "," + itoa(t%10)
}

// MineAnyGem : une machine de la laverie est-elle achetée (le bâtiment apparaît) ?
func (p *Place) MineAnyGem() bool {
	for _, o := range MineOres {
		if o.Kind == mineGem && p.stationBuilt(o.Mach) {
			return true
		}
	}
	return false
}

// MineTrainLvl : le niveau de l'amélioration « Train de la ville : wagon ».
func (p *Place) MineTrainLvl() int { return p.mineLv("train") }

// MineShowcase : une mine pour les captures d'écran : 1 toute équipée, 2 tout juste achetée,
// 3 équipée avec une commande de la ville, 4 équipée et en feu.
func (g *Game) MineShowcase(mode int) {
	p := g.Place("mine")
	p.Owned = true
	if mode == 2 {
		return
	}
	defer func() {
		switch mode {
		case 3:
			g.Theft, g.Boost = nil, nil
			o := g.cityOrder()
			o.Gift = giftOf(o.Who)
			g.Order = o
		case 4:
			g.Order = nil
			g.startFire("mine")
		}
	}()
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	if mode == 5 { // (5 : sans les drones, ni l'entrepôt ni les wagons : leurs cases)
		for i := range MineOres {
			g.Levels[p.key(MineDroneKey(i))] = 0
		}
		g.Levels[p.key("entrepot")], g.Levels[p.key("train")] = 2, 1
	}
	for i := 0; i < 30*60*4; i++ {
		p.step(1.0/30, false)
	}
}
