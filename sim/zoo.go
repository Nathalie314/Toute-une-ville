package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// Le zoo (17e lieu, après le salon de coiffure).
//
// Sa particularité : il ne vend aucune marchandise, mais il en consomme énormément. Le foin
// vient du grenier à foin de la ferme (herbivores), les carcasses de bœuf de l'abattoir de la
// ferme d'élevage (carnivores : une carcasse donne 50 morceaux à l'entrepôt), les sardines du
// port (piscivores). Les camions déchargent tout à l'entrepôt, en bas à gauche.
//
// Quatorze enclos autour d'une grande allée qui fait le tour du parc ; au centre, la zone de
// restauration (étape 2), reliée à l'allée par des passages. Chaque enclos : ses auges (une au
// départ, 20 au plus, un seul animal à la fois), ses soigneurs (20 au plus, pas plus que
// d'auges) qui vont chercher la nourriture à l'entrepôt en voiturette et remplissent les auges.
//
// Un animal mange une fois par minute. Bébé, il lui faut 10 repas pour devenir adulte (sans
// repas, il stagne). Adulte, chaque repas remplit sa jauge de bonheur (50 repas : pleine). Deux
// adultes de la même espèce, de sexes opposés, jauges pleines, qui se croisent : un bébé (s'il
// reste de la place), et leurs jauges retombent à zéro. Quand il a faim et qu'il n'y a plus rien
// dans les auges, il perd 5 minutes de vie. Il vit 4 heures (de jeu ouvert : le zoo est en pause
// jeu fermé, comme le parc d'attractions).

// ---------------------------------------------------------------- géométrie

const (
	ZooW      = 20200.0 // (19 200 avant le 8/12 : des bandes pour les bâtiments uniques le long des allées de côté, plus de place au centre)
	ZooTop    = -6500.0
	ZooPathW  = 400.0
	ZooRingL  = 2400.0  // allée de gauche (bord gauche)
	ZooRingR  = 17400.0 // allée de droite (bord gauche)
	ZooPathT  = -4300.0 // allée du haut (bord haut)
	ZooPathB  = -100.0  // allée du bas (bord haut)
	ZooPassY  = -2200.0 // les passages vers le centre (bord haut)
	ZooCourtL = 9700.0  // le centre : juste l'avenue (et ses bords ; la grande place est retirée le 8/12)
	ZooCourtR = 10500.0
	ZooAvX    = 10100.0 // l'avenue de l'entrée (milieu)
	// les deux zones de restauration (entre le grand tour et les enclos du milieu)
	ZooFoodLX = 4200.0
	ZooFoodRX = 13600.0
	ZooFoodW  = 2400.0
	ZooMargin = 200.0 // entre la clôture et l'allée (le chemin des soigneurs)
	// l'entrepôt (en bas à gauche, sous l'allée)
	ZooStoreX = 400.0
	ZooStoreY = 680.0
	ZooStoreW = 1700.0
	ZooStoreH = 640.0
	ZooLoadY  = 470.0 // devant l'entrepôt : les palettes, où l'on charge
)

// ZooTopStep : d'un enclos du haut au suivant (six enclos de 2 600 répartis sur la largeur : entre
// eux, la place d'un stand de coin ou d'un bâtiment unique).
const ZooTopStep = (ZooW - 400 - 2600) / 5

// ZooPathC : le milieu de l'allée du haut, du bas, de gauche, de droite, des passages.
const (
	zooTopC  = ZooPathT + ZooPathW/2
	zooBotC  = ZooPathB + ZooPathW/2
	zooLeftC = ZooRingL + ZooPathW/2
	zooRgtC  = ZooRingR + ZooPathW/2
	zooPassC = ZooPassY + ZooPathW/2
)

// ---------------------------------------------------------------- espèces et enclos

const (
	ZooHerb = iota // herbivore : foin
	ZooCarn        // carnivore : viande (carcasses de bœuf)
	ZooFish        // piscivore : sardines
)

// ZooFood : ce que mange un régime.
func ZooFood(diet int) Item {
	switch diet {
	case ZooCarn:
		return ViandeZoo
	case ZooFish:
		return Sardine
	}
	return Foin
}

// ZooSpecies : une espèce.
type ZooSpecies struct {
	ID, Name string
	Size     float64 // taille du dessin (1 : un zèbre)
	Speed    float64 // en marchant
	Dimorph  bool    // le mâle et la femelle ne se ressemblent pas (crinière, bois, défenses…)
	Swim     bool    // dans l'eau (dauphins, orques)
	Enc      int     // son enclos
	Rank     int     // son rang dans l'enclos (0 : la première, offerte en couple avec l'enclos)
}

// ZooEncKind : un enclos.
type ZooEncKind struct {
	ID, Name string
	Biome    string // savane, prairie, montagne, desert, froid, amazonie, eau
	Diet     int
	Species  []int
	Cost     float64 // prix (avant le coefficient du lieu)
	R        Rect    // la clôture
	Front    int     // côté de l'allée : 0 haut, 1 droite, 2 bas, 3 gauche
}

// ZooSpecs : toutes les espèces (remplies avec ZooEncs).
var ZooSpecs []ZooSpecies

// ZooEncs : les enclos, du moins cher au plus cher.
var ZooEncs = func() []*ZooEncKind {
	top := func(i int) Rect { return Rect{200 + float64(i)*ZooTopStep, -6300, 2600, 1800} }
	left := func(i int) Rect { return Rect{200, -3700 + float64(i)*1800, 2000, 1600} }
	right := func(i int) Rect { return Rect{ZooRingR + ZooPathW + 200, -3700 + float64(i)*1800, 2000, 1600} }
	inL := func(i int) Rect { return Rect{ZooCourtL - 2900, -3700 + float64(i)*2000, 2700, 1500} }
	inR := func(i int) Rect { return Rect{ZooCourtR + 200, -3700 + float64(i)*2000, 2700, 1500} }
	// (enclos du milieu : leur allée est en haut pour la première rangée, en bas pour la seconde ;
	// sur les côtés, ce sont les zones de restauration)
	inF := func(i int) int { return []int{0, 2}[i] }
	type sp struct {
		id, name  string
		size, spd float64
		dim, swim bool
	}
	type ek struct {
		id, name, biome string
		diet            int
		r               Rect
		front           int
		sps             []sp
	}
	defs := []ek{
		{"savane", "Savane des herbivores", "savane", ZooHerb, inL(1), inF(1), []sp{
			{"zebre", "Zèbre", 1, 70, false, false}, {"antilope", "Antilope", 0.85, 85, true, false},
			{"girafe", "Girafe", 1.5, 55, false, false}, {"elephant", "Éléphant", 1.8, 40, true, false},
			{"rhinoceros", "Rhinocéros", 1.4, 45, false, false}}},
		{"savane_c", "Savane des carnivores", "savane", ZooCarn, inL(0), inF(0), []sp{{"lion", "Lion", 1.1, 60, true, false}}},
		{"prairie", "Prairie des herbivores", "prairie", ZooHerb, left(0), 1, []sp{
			{"bison", "Bison", 1.3, 50, false, false}, {"cerf", "Cerf", 1, 75, true, false},
			{"przewalski", "Cheval de Przewalski", 1.05, 80, false, false}}},
		{"prairie_c", "Prairie des carnivores", "prairie", ZooCarn, left(1), 1, []sp{{"loup", "Loup", 0.8, 80, false, false}}},
		{"montagne", "Montagne des herbivores", "montagne", ZooHerb, top(0), 2, []sp{
			{"bouquetin", "Bouquetin", 0.8, 65, true, false}, {"yak", "Yak", 1.2, 45, false, false},
			{"chamois", "Chamois", 0.75, 75, false, false}}},
		{"montagne_c", "Montagne des carnivores", "montagne", ZooCarn, top(1), 2, []sp{{"panthere_neiges", "Panthère des neiges", 0.95, 65, false, false}}},
		{"desert", "Désert des herbivores", "desert", ZooHerb, top(4), 2, []sp{
			{"dromadaire", "Dromadaire", 1.35, 50, false, false}, {"chameau", "Chameau", 1.35, 50, false, false},
			{"oryx", "Oryx algazelle", 0.9, 75, false, false}}},
		{"desert_c", "Désert des carnivores", "desert", ZooCarn, top(5), 2, []sp{{"caracal", "Caracal", 0.7, 75, false, false}}},
		{"froid", "Grand froid des herbivores", "froid", ZooHerb, top(2), 2, []sp{
			{"caribou", "Caribou", 1.05, 65, true, false}, {"boeuf_musque", "Bœuf musqué", 1.15, 45, false, false},
			{"mammouth", "Mammouth", 2, 35, false, false}}},
		{"froid_p", "Banquise des manchots", "froid", ZooFish, top(3), 2, []sp{{"manchot", "Manchot empereur", 0.6, 35, false, false}}},
		{"amazonie", "Forêt amazonienne des herbivores", "amazonie", ZooHerb, right(0), 3, []sp{
			{"tapir", "Tapir", 0.95, 50, false, false}, {"capybara", "Capybara", 0.65, 50, false, false},
			{"paresseux", "Paresseux", 0.6, 12, false, false}}},
		{"amazonie_c", "Forêt amazonienne des carnivores", "amazonie", ZooCarn, right(1), 3, []sp{{"panthere_noire", "Panthère noire", 0.95, 70, false, false}}},
		{"dauphins", "Bassin des dauphins", "eau", ZooFish, inR(1), inF(1), []sp{{"dauphin", "Dauphin", 1.1, 110, false, true}}},
		{"orques", "Bassin des orques", "eau", ZooFish, inR(0), inF(0), []sp{{"orque", "Orque", 1.7, 90, true, true}}},
	}
	var es []*ZooEncKind
	cost := 400000.0
	for i, d := range defs {
		e := &ZooEncKind{ID: d.id, Name: d.name, Biome: d.biome, Diet: d.diet, Cost: math.Round(cost), R: d.r, Front: d.front}
		for j, s := range d.sps {
			e.Species = append(e.Species, len(ZooSpecs))
			ZooSpecs = append(ZooSpecs, ZooSpecies{ID: s.id, Name: s.name, Size: s.size, Speed: s.spd, Dimorph: s.dim, Swim: s.swim, Enc: i, Rank: j})
		}
		es = append(es, e)
		cost *= 1.42
	}
	return es
}()

// ZooSpecMax : animaux au plus par espèce (bébés compris). ZooBuyMax : on en achète 6 au plus
// (vivants) ; les suivants naissent au zoo (9/12, demande : un testeur avait acheté les 10
// d'un coup, ses animaux n'ont jamais pu faire de petits et sont tous morts en même temps).
const (
	ZooSpecMax = 10
	ZooBuyMax  = 6
)

// ZooLifeVar : la durée de vie varie d'un animal à l'autre (± 10 minutes), tirée à son arrivée.
const ZooLifeVar = 600.0

// ZooNewsMax : les nouvelles gardées par enclos (le pupitre devant l'enclos).
const ZooNewsMax = 10

// Les nouvelles d'un enclos.
const (
	ZooNewsBorn   = 1 // une naissance
	ZooNewsBought = 2 // un achat
	ZooNewsGift   = 3 // le couple offert avec l'enclos
	ZooNewsOld    = 4 // mort de vieillesse
	ZooNewsHunger = 5 // mort de faim
)

// ZooNews : une nouvelle (le plus récent en premier). Sp : l'espèce (son identifiant) ;
// Kids : ses petits (à sa mort).
type ZooNews struct {
	Unix int64
	K    int
	Sp   string
	M    bool `json:",omitempty"`
	Kids int  `json:",omitempty"`
}

// ZooTroughMax, ZooKeeperMax : par enclos.
const (
	ZooTroughMax = 4  // (20 et 20 avant le 8/12 : « beaucoup trop, la plupart du temps ils ne font rien » ;
	ZooKeeperMax = 3  // mesuré : 2 auges et 1 soigneur suffisent à un enclos plein, sans points d'école)
	ZooTroughCap = 10 // portions dans une auge
)

// durées (secondes de jeu ouvert)
const (
	ZooLife     = 4 * 3600.0 // espérance de vie
	ZooMealGap  = 60.0       // un repas par minute
	ZooStarve   = 300.0      // vie perdue quand il a faim et que les auges sont vides
	ZooGrowN    = 10         // repas pour devenir adulte
	ZooJoyN     = 50         // repas pour une jauge de bonheur pleine
	zooEatTime  = 3.0        // le temps de manger
	ZooMeatPerC = 50         // morceaux de viande par carcasse (livrée au zoo)
)

// ---------------------------------------------------------------- dans la partie

// ZooTrough : une auge (dedans, contre la clôture de l'allée).
type ZooTrough struct {
	Pos   V // où mange l'animal
	Out   V // où se tient le soigneur (de l'autre côté de la clôture)
	Food  int
	user  *ZooAnimal
	claim int // portions qu'un soigneur apporte
}

// ZooAnimal : un animal.
type ZooAnimal struct {
	Sp     int // dans ZooSpecs
	Male   bool
	Grow   int     // repas de bébé (ZooGrowN : adulte)
	Joy    int     // jauge de bonheur (repas d'adulte, ZooJoyN au plus)
	Life   float64 // secondes à vivre
	Span   float64 // sa durée de vie (tirée à son arrivée)
	Kids   int     // ses petits
	Native bool    // né au zoo (sinon acheté, ou offert avec l'enclos)
	starve bool    // il vient de perdre sa dernière vie faute de nourriture
	EatT   float64 // avant d'avoir faim
	Pos    V
	Face   V
	Moving bool
	WalkT  float64
	State  int
	Sad    float64 // il a eu faim devant des auges vides (une bulle, quelques secondes)
	Love   float64 // un bébé vient de naître (des cœurs, quelques secondes)
	target V
	tr     *ZooTrough
	waitT  float64
	eatT   float64
	ID     int
}

// Adult : il a fini de grandir.
func (a *ZooAnimal) Adult() bool { return a.Grow >= ZooGrowN }

const (
	zaWander = iota
	zaToTrough
	zaEat
	zaToMate
)

// ZooKeeper : un soigneur et sa voiturette.
type ZooKeeper struct {
	A      *Agent
	E      int
	N      int // son numéro dans l'enclos
	State  int
	Cart   V // la voiturette (garée, ou sous lui quand il roule)
	CartF  V // vers où elle est tournée
	InCart bool
	Load   int // portions dans la soute
	Hand   int // portions dans les bras
	route  []V
	tr     *ZooTrough
	waitT  float64
}

const (
	zkHome = iota
	zkToStore
	zkLoad
	zkBack
	zkToTrough
	zkToCart
)

// ZooEnc : un enclos dans la partie.
type ZooEnc struct {
	K       *ZooEncKind
	Idx     int
	Troughs []*ZooTrough // toutes les places (ZooTroughMax) ; les premières sont achetées
	Animals []*ZooAnimal
	Keepers []*ZooKeeper
	Born    int // bébés nés ici (badges)
	News    []ZooNews
}

// zooNews : une nouvelle de l'enclos.
func (e *ZooEnc) zooNews(k int, a *ZooAnimal) {
	n := ZooNews{Unix: histNow(), K: k, Sp: ZooSpecs[a.Sp].ID, M: a.Male}
	if k == ZooNewsOld || k == ZooNewsHunger {
		n.Kids = a.Kids
	}
	e.News = append([]ZooNews{n}, e.News...)
	if len(e.News) > ZooNewsMax {
		e.News = e.News[:ZooNewsMax]
	}
}

// ZooAge : l'âge d'un animal (0 : il arrive ; 1 : la fin de sa vie).
func (a *ZooAnimal) ZooAge() float64 {
	if a.Span <= 0 {
		return 0
	}
	return math.Max(0, math.Min(1, 1-a.Life/a.Span))
}

// ZooHungry : il a faim (il va à l'auge, ou il attend qu'on la remplisse).
func (a *ZooAnimal) ZooHungry() bool { return a.State == zaToTrough || a.Sad > 0 || a.EatT <= 0 }

// ZooEating : il mange.
func (a *ZooAnimal) ZooEating() bool { return a.State == zaEat }

// Zoo : ce qui est propre au zoo.
type Zoo struct {
	Encs   []*ZooEnc
	nextID int
	Born   int            // bébés nés (badges, statistiques)
	Dead   int            // morts (de vieillesse ou de faim)
	Bought map[string]int // achats déjà transformés en animaux (clé : espèce ; « enc_ » + enclos : le couple offert)
	// les visiteurs (étape 2)
	Regs     []*ParcReg
	Visitors []*Visitor
	Courts   [2]*ZooCourt
	Bays     []*PSpot // les aires des autocars
	Buses    int      // autocars arrivés
	Refused  int      // voitures reparties faute de place
	Sales    int      // articles vendus aux stands
	// étape 3
	Corners []*ZooCorner // les stands des coins
	cars    map[*Vehicle]int
	byID    map[int]*ZooAnimal
	encOf   map[int]*ZooEnc
}

// ---------------------------------------------------------------- création

// zooEncCost : prix d'un enclos (avant le coefficient).
func zooSpecCost(s *ZooSpecies) float64 {
	e := ZooEncs[s.Enc]
	return math.Round(e.Cost * 0.12 * (1 + 0.5*float64(s.Rank)))
}

func newZoo(g *Game) *Place {
	p := &Place{ID: "zoo", Name: "Le zoo", W: ZooW, H: ParcH, Top: ZooTop, g: g, rng: rand.New(rand.NewSource(149)), Rep: 3, SellMult: 1}
	z := &Zoo{Bought: map[string]int{}}
	p.Zoo = z
	p.Gate = V{ZooAvX, roadY + 40}
	p.SpawnL, p.SpawnR = V{-250, laneE}, V{ZooW + 250, laneW}
	k := p.key
	fence := func(id, unlock string, r Rect) {
		st := &Station{ID: id, Name: "Clôture", Kind: Trash, Unlock: unlock, Body: r, Zone: Rect{-9000, -9000, 0, 0}}
		p.Stations = append(p.Stations, st)
	}
	for i, ek := range ZooEncs {
		i, ek := i, ek
		e := &ZooEnc{K: ek, Idx: i}
		z.Encs = append(z.Encs, e)
		u := "enclos_" + ek.ID
		r := ek.R
		const t = 16.0
		fence("cl_"+ek.ID+"_h", u, Rect{r.X - t/2, r.Y - t/2, r.W + t, t})
		fence("cl_"+ek.ID+"_b", u, Rect{r.X - t/2, r.Y + r.H - t/2, r.W + t, t})
		fence("cl_"+ek.ID+"_g", u, Rect{r.X - t/2, r.Y, t, r.H})
		fence("cl_"+ek.ID+"_d", u, Rect{r.X + r.W - t/2, r.Y, t, r.H})
		// les auges, contre la clôture de l'allée
		for n := 0; n < ZooTroughMax; n++ {
			e.Troughs = append(e.Troughs, &ZooTrough{Pos: zooFrontAt(ek, n, -46), Out: zooFrontAt(ek, n, 70)})
		}
		pad := zooPadAt(ek, 0)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: u, Name: ek.Name, Cost: ek.Cost, Zone: Rect{pad.X - 30, pad.Y - 5, 190, 134},
			Hint: "Un enclos, avec un couple d'animaux et une auge : achète d'autres animaux, des auges, des soigneurs."})
		// ses cases : les espèces, les auges, les soigneurs (sur l'allée, devant la clôture)
		c := 0
		for _, si := range ek.Species {
			s := &ZooSpecs[si]
			p.ups = append(p.ups, &Upgrade{Key: k("animal_" + s.ID), Name: s.Name, Max: 1 << 20, Costs: []float64{zooSpecCost(s)},
				Desc: func(int) string { return "Un animal de plus (mâle ou femelle : ce qui manque à son espèce)." }})
			sid := s.ID
			p.Spots = append(p.Spots, &Spot{ID: "animal_" + sid, Label: s.Name, Zone: zooPadAt(ek, c), NeedsBuilt: "cl_" + ek.ID + "_h",
				Done: func(int) string {
					return tr.F("Un animal de plus : {nom} !", "nom", tr.T(ZooSpecs[zooSpecIdx(sid)].Name))
				}})
			c++
		}
		p.ups = append(p.ups,
			&Upgrade{Key: k("auges_" + ek.ID), Name: "Auge +1 (" + ek.Name + ")", Max: ZooTroughMax - 1, Base: math.Round(ek.Cost * 0.03), Mult: 1.17,
				Desc: func(l int) string {
					return tr.F("{n} auges : un seul animal mange à la fois dans chacune.", "n", itoa(l+1))
				}, Now: true},
			&Upgrade{Key: k("soigneurs_" + ek.ID), Name: "Soigneur (" + ek.Name + ")", Max: ZooKeeperMax, Base: math.Round(ek.Cost * 0.05), Mult: 1.14,
				Desc: func(l int) string {
					return "Il va chercher la nourriture à l'entrepôt en voiturette et remplit les auges (pas plus de soigneurs que d'auges)."
				}},
		)
		p.Spots = append(p.Spots,
			&Spot{ID: "auges_" + ek.ID, Label: "Auge +1", Zone: zooPadAt(ek, c), NeedsBuilt: "cl_" + ek.ID + "_h",
				Done: func(l int) string { return tr.F("{n} auges !", "n", itoa(l+1)) }},
			&Spot{ID: "soigneurs_" + ek.ID, Label: "Soigneur +1", Zone: zooPadAt(ek, c+1), NeedsBuilt: "cl_" + ek.ID + "_h",
				Done: func(l int) string { return "Nouveau soigneur : +1 !" }},
		)
	}
	// l'entrepôt : le bâtiment et ses trois palettes devant (foin, viande, sardines) ; une carcasse
	// livrée donne aussitôt 50 morceaux de viande (comme au supermarché, sans que le joueur le voie)
	st := &Station{ID: "entrepot_zoo", Name: "Entrepôt", Kind: Trash, Built: true, Body: Rect{ZooStoreX, ZooStoreY, ZooStoreW, ZooStoreH}, Zone: Rect{-9000, -9000, 0, 0}}
	p.Stations = append(p.Stations, st)
	for i, it := range []Item{Foin, ViandeZoo, Sardine} {
		id := []string{"pal_foin", "pal_viande", "pal_sardine"}[i]
		x := ZooStoreX + 190 + float64(i)*480
		pal := &Station{ID: id, Name: "Palette", Kind: Pallet, Item: it, Built: true, PileMax: PalletMax("zoo", 0)}
		pal.Body = Rect{x, ZooStoreY - 150, 230, 110}
		pal.Zone = Rect{x - 10, ZooLoadY - 150, 250, 105}
		p.Stations = append(p.Stations, pal)
	}
	p.ups = append(p.ups, &Upgrade{Key: k("entrepot"), Name: "Entrepôt", Max: 12, Base: math.Round(ZooEncs[0].Cost * 0.05), Mult: 1.6, Desc: func(l int) string {
		return tr.F("{n} par palette.", "n", itoa(PalletMax("zoo", l)))
	}, Now: true})
	p.Spots = append(p.Spots, &Spot{ID: "entrepot", Label: "Entrepôt", Zone: Rect{ZooStoreX + ZooStoreW + 60, ZooStoreY + 100, 130, 124},
		Done: func(l int) string {
			return tr.F("Entrepôt agrandi : {n} par palette !", "n", itoa(PalletMax("zoo", l)))
		}})
	p.newZooVisits()
	p.newZooCorners()
	p.newZooBuilds()
	p.setupYard(-620)
	p.Start = V{p.Yard.X + 150, 520} // (sous l'hélico, comme ailleurs, mais un peu plus bas : la voiturette est haute ; pas sur un téléporteur)
	return p
}

// ZooSpecByID : le numéro d'une espèce.
func ZooSpecByID(id string) int { return zooSpecIdx(id) }

// zooSpecIdx : le numéro d'une espèce.
func zooSpecIdx(id string) int {
	for i := range ZooSpecs {
		if ZooSpecs[i].ID == id {
			return i
		}
	}
	return 0
}

// zooFrontAt : la place n° n le long de la clôture de l'allée ; off < 0 : dedans, > 0 : dehors.
func zooFrontAt(ek *ZooEncKind, n int, off float64) V {
	r := ek.R
	vert := ek.Front == 1 || ek.Front == 3
	l := r.W
	if vert {
		l = r.H
	}
	step := math.Min(300, (l-240)/float64(ZooTroughMax-1)) // (peu d'auges : bien écartées)
	s := (l-step*float64(ZooTroughMax-1))/2 + float64(n)*step
	switch ek.Front {
	case 0:
		return V{r.X + s, r.Y - off}
	case 1:
		return V{r.X + r.W + off, r.Y + s}
	case 2:
		return V{r.X + s, r.Y + r.H + off}
	}
	return V{r.X - off, r.Y + s}
}

// zooPadAt : la case n° c d'un enclos, sur l'allée, contre son bord (côté de l'enclos).
func zooPadAt(ek *ZooEncKind, c int) Rect {
	r := ek.R
	d := float64(c) * 150
	switch ek.Front {
	case 0:
		return Rect{r.X + 60 + d, r.Y - ZooMargin - 130, 130, 124}
	case 1:
		return Rect{r.X + r.W + ZooMargin + 6, r.Y + 60 + d, 130, 124}
	case 2:
		return Rect{r.X + 60 + d, r.Y + r.H + ZooMargin + 6, 130, 124}
	}
	return Rect{r.X - ZooMargin - 136, r.Y + 60 + d, 130, 124}
}

// ZooParkAt : où le soigneur n° n gare sa voiturette (sur le chemin des soigneurs, du milieu
// vers les bords, une place tous les 85 au plus).
func ZooParkAt(ek *ZooEncKind, n int) V {
	r := ek.R
	l := r.W
	if ek.Front == 1 || ek.Front == 3 {
		l = r.H
	}
	step := math.Min(160, (l-120)/float64(ZooKeeperMax))
	k := float64((n+1)/2) * step
	if n%2 == 1 {
		k = -k
	}
	s := l/2 + k
	off := ZooMargin - 70
	switch ek.Front {
	case 0:
		return V{r.X + s, r.Y - off}
	case 1:
		return V{r.X + r.W + off, r.Y + s}
	case 2:
		return V{r.X + s, r.Y + r.H + off}
	}
	return V{r.X - off, r.Y + s}
}

// ---------------------------------------------------------------- questions

// ZooEncOpen : l'enclos est acheté.
func (p *Place) ZooEncOpen(e *ZooEnc) bool {
	u := p.unlock("enclos_" + e.K.ID)
	return u != nil && u.Done
}

// ZooTroughs : auges achetées dans cet enclos.
func (p *Place) ZooTroughs(e *ZooEnc) int {
	return min(ZooTroughMax, 1+p.g.Levels[p.key("auges_"+e.K.ID)])
}

// ZooKeepersN : soigneurs embauchés (pas plus que d'auges).
func (p *Place) ZooKeepersN(e *ZooEnc) int {
	return min(p.ZooTroughs(e), p.g.Levels[p.key("soigneurs_"+e.K.ID)])
}

// ZooCount : animaux de cette espèce (bébés compris).
func (p *Place) ZooCount(sp int) int {
	n := 0
	for _, a := range p.Zoo.Encs[ZooSpecs[sp].Enc].Animals {
		if a.Sp == sp {
			n++
		}
	}
	return n
}

// ZooAnimals : tous les animaux du zoo.
func (p *Place) ZooAnimals() int {
	n := 0
	for _, e := range p.Zoo.Encs {
		n += len(e.Animals)
	}
	return n
}

// ZooSpecPrice : prix d'un animal de cette espèce (sans coefficient) : +25 % par animal déjà là.
func (p *Place) zooSpecRaw(sp int) float64 {
	return math.Round(zooSpecCost(&ZooSpecs[sp]) * (1 + 0.25*float64(p.ZooCount(sp))))
}

// zooSpotMax : la case d'une espèce (son prix suit le nombre d'animaux ; pleine à 10) ;
// celle des soigneurs (pas plus que d'auges).
func (p *Place) zooSpotMax(sp *Spot, u *Upgrade) *Upgrade {
	l := p.g.Levels[u.Key]
	c := *u
	switch {
	case len(sp.ID) > 7 && sp.ID[:7] == "animal_":
		si := zooSpecIdx(sp.ID[7:])
		costs := make([]float64, l+1)
		for i := range costs {
			costs[i] = p.zooSpecRaw(si)
		}
		c.Costs = costs
		c.Max = l + 1
		if p.ZooCount(si) >= ZooBuyMax {
			c.Max = l
		}
	case len(sp.ID) > 10 && sp.ID[:10] == "soigneurs_":
		for _, e := range p.Zoo.Encs {
			if "soigneurs_"+e.K.ID == sp.ID {
				c.Max = min(u.Max, max(l, p.ZooTroughs(e)))
			}
		}
	}
	return &c
}

// zooNeeds : le zoo prend-il ce produit en camion (un enclos ouvert le mange) ?
func (p *Place) zooNeeds(it Item) bool {
	if p.zooCourtNeeds(it) {
		return true // (une zone de restauration : son stand est ouvert)
	}
	for _, e := range p.Zoo.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		f := ZooFood(e.K.Diet)
		if f == it || (f == ViandeZoo && it == Boeuf) {
			return true
		}
	}
	return false
}

// zooCalm : la chance qu'un animal de cet enclos n'ait pas besoin de manger pour sa jauge
// (points « faim apaisée », 1 % par point, 90 % au plus).
func (p *Place) zooCalm(e *ZooEnc) float64 { return math.Min(0.9, p.ptsF("pts_faim_"+e.K.ID)) }

// ZooJoyNeed : repas d'adulte qu'il faut pour avoir envie d'un petit (ZooJoyN ; points d'université
// « Vétérinaire » de l'enclos : -1 % par point, -90 % au plus ; 9/12, demande).
func (p *Place) ZooJoyNeed(e *ZooEnc) int {
	return zooJoyNeedAt(p.g.Levels[p.key("pts_veto_"+e.K.ID)])
}

func zooJoyNeedAt(pts int) int {
	return max(1, int(math.Round(ZooJoyN*(1-math.Min(0.9, float64(pts)/100)))))
}

// ZooEncOf : l'enclos d'un animal.
func (p *Place) ZooEncOf(a *ZooAnimal) *ZooEnc {
	for _, e := range p.Zoo.Encs {
		for _, b := range e.Animals {
			if b == a {
				return e
			}
		}
	}
	return nil
}

// zooKeeperSpeed, zooCartSpeed, zooCartCap, zooCarry : les soigneurs (points de l'école).
func (p *Place) zooKeeperSpeed() float64 { return 170 * (1 + p.ptsF("pts_zoo_marche")) }
func (p *Place) zooCartSpeed() float64   { return 520 * (1 + p.ptsF("pts_zoo_voiture")) }
func (p *Place) zooCartCap() int         { return 20 + p.g.Levels[p.key("pts_zoo_soute")]/2 }
func (p *Place) zooCarry() int           { return 4 + p.g.Levels[p.key("pts_zoo_bras")]/5 }

// ---------------------------------------------------------------- simulation

func (p *Place) stepZoo(dt float64, active bool) {
	g := p.g
	z := p.Zoo
	if active && g.Player != nil {
		p.interact(g.Player, dt) // (achats au sol, palettes de l'entrepôt)
		p.zooPlayer(g.Player, dt)
	}
	p.zooBuy()
	for _, e := range z.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		p.zooSyncKeepers(e)
		for _, a := range e.Animals {
			p.zooAnimalStep(e, a, dt)
		}
		p.zooMate(e)
		alive := e.Animals[:0]
		for _, a := range e.Animals {
			if a.Life > 0 {
				alive = append(alive, a)
				continue
			}
			z.Dead++
			if a.starve {
				e.zooNews(ZooNewsHunger, a)
			} else {
				e.zooNews(ZooNewsOld, a)
			}
			if a.tr != nil && a.tr.user == a {
				a.tr.user = nil
			}
			g.emit(Event{Kind: EvZoo, Pos: a.Pos, Amount: -1, Place: p.ID, Text: ZooSpecs[a.Sp].Name})
		}
		e.Animals = alive
		for _, kp := range e.Keepers {
			p.zooKeeperStep(e, kp, dt)
		}
	}
	p.stepZooVisits(dt)
}

// zooBuy : les achats (cases des espèces, enclos) deviennent des animaux.
func (p *Place) zooBuy() {
	z := p.Zoo
	for _, e := range z.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		key := "enc_" + e.K.ID
		if z.Bought[key] == 0 { // le couple offert avec l'enclos (et une auge pleine)
			z.Bought[key] = 1
			sp := e.K.Species[0]
			e.zooNews(ZooNewsGift, p.zooSpawn(e, sp, true, ZooGrowN))
			e.zooNews(ZooNewsGift, p.zooSpawn(e, sp, false, ZooGrowN))
			e.Troughs[0].Food = ZooTroughCap
		}
		for _, sp := range e.K.Species {
			id := ZooSpecs[sp].ID
			for z.Bought[id] < p.g.Levels[p.key("animal_"+id)] {
				z.Bought[id]++
				e.zooNews(ZooNewsBought, p.zooSpawn(e, sp, p.zooNextMale(sp), ZooGrowN))
			}
		}
	}
}

// zooNextMale : le sexe d'un animal acheté : celui qui manque à son espèce (bébés compris) ;
// à égalité, l'inverse du dernier arrivé.
func (p *Place) zooNextMale(sp int) bool {
	m, f, last := p.zooSexes(sp)
	if m != f {
		return m < f
	}
	return last == nil || !last.Male
}

// zooSexes : mâles et femelles d'une espèce (bébés compris), et le dernier arrivé.
func (p *Place) zooSexes(sp int) (m, f int, last *ZooAnimal) {
	for _, a := range p.Zoo.Encs[ZooSpecs[sp].Enc].Animals {
		if a.Sp != sp {
			continue
		}
		if a.Male {
			m++
		} else {
			f++
		}
		if last == nil || a.ID > last.ID {
			last = a
		}
	}
	return
}

// zooSpawn : un animal arrive (acheté : adulte ; né : bébé).
func (p *Place) zooSpawn(e *ZooEnc, sp int, male bool, grow int) *ZooAnimal {
	z := p.Zoo
	z.nextID++
	in := zooInside(e.K)
	span := ZooLife + (2*p.rand()-1)*ZooLifeVar
	a := &ZooAnimal{Sp: sp, Male: male, Grow: grow, Life: span, Span: span, EatT: ZooMealGap * p.rand(), ID: z.nextID,
		Pos: V{in.X + p.rand()*in.W, in.Y + p.rand()*in.H}, Face: V{1, 0}}
	if p.rand() < 0.5 {
		a.Face = V{-1, 0}
	}
	a.target = a.Pos
	e.Animals = append(e.Animals, a)
	return a
}

// zooInside : où les animaux se promènent (l'enclos, sans ses bords).
func zooInside(ek *ZooEncKind) Rect {
	r := ek.R
	in := Rect{r.X + 70, r.Y + 90, r.W - 140, r.H - 150}
	switch ek.Front { // (pas sur les auges)
	case 0:
		in.Y += 60
		in.H -= 60
	case 1:
		in.W -= 70
	case 2:
		in.H -= 70
	case 3:
		in.X += 70
		in.W -= 70
	}
	return in
}

// zooAnimalStep : un animal vit, se promène, a faim, mange.
func (p *Place) zooAnimalStep(e *ZooEnc, a *ZooAnimal, dt float64) {
	s := &ZooSpecs[a.Sp]
	a.Life -= dt
	a.Sad = math.Max(0, a.Sad-dt)
	a.Love = math.Max(0, a.Love-dt)
	speed := s.Speed
	if !a.Adult() {
		speed *= 0.8
	}
	switch a.State {
	case zaWander, zaToMate:
		a.EatT -= dt
		if a.EatT <= 0 {
			a.EatT = ZooMealGap
			p.zooHungry(e, a)
			if a.State == zaToTrough {
				break
			}
		}
		if a.State == zaToMate || p.zooMove(a, a.target, speed, dt) {
			if a.State == zaToMate {
				break
			}
			if a.waitT -= dt; a.waitT <= 0 {
				in := zooInside(e.K)
				r := 220 + 200*s.Size
				t := V{a.Pos.X + (p.rand()*2-1)*r, a.Pos.Y + (p.rand()*2-1)*r*0.6}
				a.target = V{math.Max(in.X, math.Min(in.X+in.W, t.X)), math.Max(in.Y, math.Min(in.Y+in.H, t.Y))}
				a.waitT = 2 + 5*p.rand()
				if s.Swim {
					a.waitT = 0.3
				}
			}
		}
	case zaToTrough:
		if a.tr == nil {
			a.State = zaWander
			break
		}
		if p.zooMove(a, a.tr.Pos, speed*1.3, dt) {
			if a.tr.Food <= 0 { // (vidée entre-temps : il cherche ailleurs, sans pénalité)
				a.tr.user = nil
				a.tr = nil
				a.State = zaWander
				a.EatT = 4
				break
			}
			a.State = zaEat
			a.eatT = zooEatTime
		}
	case zaEat:
		a.Moving = false
		a.eatT -= dt
		if a.eatT <= 0 {
			if a.tr != nil {
				if p.rand() >= RentSave(p.g.Levels[p.key("pts_soin_rent")]) { // (sélection génétique : parfois, le repas ne vide pas l'auge)
					a.tr.Food--
				}
				a.tr.user = nil
			}
			a.tr = nil
			p.zooMeal(a)
			a.State = zaWander
			a.waitT = 0
		}
	}
	// une jauge pleine : il cherche un partenaire
	if a.State == zaWander || a.State == zaToMate {
		a.State = zaWander
		if a.Adult() && a.Joy >= p.ZooJoyNeed(e) && p.ZooCount(a.Sp) < ZooSpecMax {
			if m := p.zooPartner(e, a); m != nil {
				a.State = zaToMate
				p.zooMove(a, m.Pos, speed, dt)
			}
		}
	}
}

// zooMove : un pas vers la cible ; vrai une fois arrivé.
func (p *Place) zooMove(a *ZooAnimal, to V, speed, dt float64) bool {
	d := to.Sub(a.Pos)
	if d.Len() < 6 {
		a.Moving = false
		return true
	}
	a.Moving = true
	a.WalkT += dt
	step := math.Min(d.Len(), speed*dt)
	a.Pos = a.Pos.Add(d.Norm().Mul(step))
	if math.Abs(d.X) > 2 {
		a.Face = V{math.Copysign(1, d.X), 0}
	}
	return false
}

// zooMeal : un repas (bébé : il grandit ; adulte : sa jauge monte).
func (p *Place) zooMeal(a *ZooAnimal) {
	if !a.Adult() {
		a.Grow++
		return
	}
	a.Joy = min(ZooJoyN, a.Joy+1)
}

// zooHungry : il a faim. Les points « faim apaisée » : parfois, sa jauge monte sans manger ;
// sinon il va à l'auge libre la plus proche qui a de quoi ; si les auges sont toutes vides,
// il perd de la vie.
func (p *Place) zooHungry(e *ZooEnc, a *ZooAnimal) {
	if a.Adult() && p.rand() < p.zooCalm(e) {
		a.Joy = min(ZooJoyN, a.Joy+1)
		return
	}
	n := p.ZooTroughs(e)
	var best *ZooTrough
	bd := math.Inf(1)
	any := false
	for _, t := range e.Troughs[:n] {
		if t.Food <= 0 {
			continue
		}
		any = true
		if t.user != nil {
			continue
		}
		if d := t.Pos.Dist(a.Pos); d < bd {
			best, bd = t, d
		}
	}
	switch {
	case best != nil:
		best.user = a
		a.tr = best
		a.State = zaToTrough
	case any:
		a.EatT = 5 // (toutes occupées : il réessaie bientôt, sans rien perdre)
	default:
		a.Life -= ZooStarve
		a.Sad = 4
		a.starve = a.Life <= 0
	}
}

// zooPartner : un partenaire possible (même espèce, sexe opposé, adulte, jauge pleine).
func (p *Place) zooPartner(e *ZooEnc, a *ZooAnimal) *ZooAnimal {
	var best *ZooAnimal
	bd := math.Inf(1)
	for _, b := range e.Animals {
		if b == a || b.Sp != a.Sp || b.Male == a.Male || !b.Adult() || b.Joy < p.ZooJoyNeed(e) || b.State == zaEat || b.State == zaToTrough {
			continue
		}
		if d := b.Pos.Dist(a.Pos); d < bd {
			best, bd = b, d
		}
	}
	return best
}

// zooMate : deux animaux qui se croisent, jauges pleines : un bébé (instantané).
func (p *Place) zooMate(e *ZooEnc) {
	for _, a := range e.Animals {
		need := p.ZooJoyNeed(e)
		if a.State != zaToMate || a.Joy < need {
			continue
		}
		for _, b := range e.Animals {
			if b == a || b.Sp != a.Sp || b.Male == a.Male || !b.Adult() || b.Joy < need {
				continue
			}
			if a.Pos.Dist(b.Pos) > 60+30*ZooSpecs[a.Sp].Size || p.ZooCount(a.Sp) >= ZooSpecMax {
				continue
			}
			a.Joy, b.Joy = 0, 0
			a.State, b.State = zaWander, zaWander
			a.Love, b.Love = 4, 4
			baby := p.zooSpawn(e, a.Sp, p.zooNextMale(a.Sp), 0) // (le sexe qui manque, pas au hasard)
			baby.Pos = a.Pos.Add(b.Pos).Mul(0.5)
			baby.target = baby.Pos
			baby.Native = true
			a.Kids++
			b.Kids++
			e.zooNews(ZooNewsBorn, baby)
			e.Born++
			p.Zoo.Born++
			p.g.emit(Event{Kind: EvZoo, Pos: baby.Pos, Amount: 1, Place: p.ID, Text: ZooSpecs[a.Sp].Name})
			break
		}
	}
}

// ---------------------------------------------------------------- les soigneurs

// zooSyncKeepers : autant de soigneurs que d'embauchés.
func (p *Place) zooSyncKeepers(e *ZooEnc) {
	for len(e.Keepers) < p.ZooKeepersN(e) {
		n := len(e.Keepers)
		at := ZooParkAt(e.K, n)
		kp := &ZooKeeper{E: e.Idx, N: n, Cart: at, CartF: zooAlong(e.K),
			A: &Agent{Kind: WorkerAgent, Pos: at.Add(zooOut(e.K).Mul(-40)), Face: V{0, 1}, Look: 1700 + e.Idx*53 + n*7}}
		e.Keepers = append(e.Keepers, kp)
		p.g.emit(Event{Kind: EvHire, Pos: at})
	}
}

// zooOut : vers l'allée, depuis l'enclos.
func zooOut(ek *ZooEncKind) V {
	switch ek.Front {
	case 0:
		return V{0, -1}
	case 1:
		return V{1, 0}
	case 2:
		return V{0, 1}
	}
	return V{-1, 0}
}

// zooAlong : le long de la clôture de l'allée.
func zooAlong(ek *ZooEncKind) V {
	if ek.Front == 1 || ek.Front == 3 {
		return V{0, 1}
	}
	return V{1, 0}
}

// zooDeficit : ce qui manque dans les auges achetées (sans ce qu'on apporte déjà).
func (p *Place) zooDeficit(e *ZooEnc) int {
	n := 0
	for _, t := range e.Troughs[:p.ZooTroughs(e)] {
		n += max(0, ZooTroughCap-t.Food-t.claim)
	}
	return n
}

// zooStoreOf : la palette où l'on charge la nourriture de cet enclos.
func (p *Place) zooStoreOf(e *ZooEnc) *Station {
	switch e.K.Diet {
	case ZooCarn:
		return p.Station("pal_viande")
	case ZooFish:
		return p.Station("pal_sardine")
	}
	return p.Station("pal_foin")
}

// ZooLoadAt : où la voiturette s'arrête devant la palette.
func ZooLoadAt(pal *Station) V { return V{pal.Zone.C().X, ZooLoadY - 60} }

func (p *Place) zooKeeperStep(e *ZooEnc, kp *ZooKeeper, dt float64) {
	a := kp.A
	walk := p.zooKeeperSpeed()
	drive := p.zooCartSpeed()
	follow := func(speed float64) bool { // le long de sa route ; vrai une fois au bout
		for len(kp.route) > 0 {
			to := kp.route[0]
			d := to.Sub(a.Pos)
			if d.Len() < 8 {
				kp.route = kp.route[1:]
				continue
			}
			a.Moving = true
			a.WalkT += dt
			step := math.Min(d.Len(), speed*dt)
			a.Pos = a.Pos.Add(d.Norm().Mul(step))
			a.Face = d.Norm()
			if kp.InCart {
				kp.Cart, kp.CartF = a.Pos, a.Face
			}
			return false
		}
		a.Moving = false
		return true
	}
	park := ZooParkAt(e.K, kp.N)
	switch kp.State {
	case zkHome:
		a.Moving = false
		kp.waitT -= dt
		if kp.waitT > 0 {
			break
		}
		kp.waitT = 1
		if p.zooDeficit(e) <= 0 {
			a.Bored += 1
			break
		}
		a.Bored = 0
		if kp.Load > 0 {
			kp.State = zkToCart
			kp.route = []V{park.Add(zooOut(e.K).Mul(-40))}
			break
		}
		if pal := p.zooStoreOf(e); pal != nil && pal.Pile > 0 {
			kp.InCart = true
			a.Pos = kp.Cart
			kp.State = zkToStore
			kp.route = zooRoute(a.Pos, ZooLoadAt(pal))
		}
	case zkToStore:
		if follow(drive) {
			kp.State = zkLoad
			kp.waitT = 1.2
		}
	case zkLoad:
		kp.waitT -= dt
		if kp.waitT > 0 {
			break
		}
		pal := p.zooStoreOf(e)
		if pal != nil {
			n := min(pal.Pile, p.zooCartCap()-kp.Load)
			pal.Pile -= n
			kp.Load += n
			if n > 0 {
				p.g.emit(Event{Kind: EvTake, Pos: pal.Zone.C(), It: pal.Item, Place: p.ID})
			}
		}
		kp.State = zkBack
		kp.route = zooRoute(a.Pos, park)
	case zkBack:
		if follow(drive) {
			kp.InCart = false
			kp.Cart = park
			kp.CartF = zooAlong(e.K)
			kp.State = zkToCart
			kp.route = []V{park.Add(zooOut(e.K).Mul(-40))}
		}
	case zkToCart: // à côté de sa voiturette : il prend une brassée pour l'auge qui en manque le plus
		if !follow(walk) {
			break
		}
		if kp.Load <= 0 || p.zooDeficit(e) <= 0 {
			kp.State = zkHome
			kp.waitT = 0.5
			break
		}
		var best *ZooTrough
		bn := 0
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			if n := ZooTroughCap - t.Food - t.claim; n > bn {
				best, bn = t, n
			}
		}
		if best == nil {
			kp.State = zkHome
			break
		}
		kp.Hand = min(bn, min(kp.Load, p.zooCarry()))
		kp.Load -= kp.Hand
		best.claim += kp.Hand
		kp.tr = best
		kp.State = zkToTrough
		kp.route = []V{best.Out}
	case zkToTrough:
		if !follow(walk) {
			break
		}
		if t := kp.tr; t != nil {
			t.claim -= kp.Hand
			put := min(kp.Hand, ZooTroughCap-t.Food)
			t.Food += put
			kp.Load += kp.Hand - put // (le reste retourne dans la soute)
			if put > 0 {
				p.g.emit(Event{Kind: EvDrop, Pos: t.Out, It: ZooFood(e.K.Diet), Place: p.ID})
			}
		}
		kp.Hand, kp.tr = 0, nil
		kp.State = zkToCart
		kp.route = []V{park.Add(zooOut(e.K).Mul(-40))}
	}
}

// ---------------------------------------------------------------- le joueur

// zooPlayer : le joueur remplit les auges avec ce qu'il a pris à l'entrepôt.
func (p *Place) zooPlayer(pl *Agent, dt float64) {
	if pl.Moving {
		return
	}
	pl.tick -= dt
	if pl.tick > 0 {
		return
	}
	for _, e := range p.Zoo.Encs {
		if !p.ZooEncOpen(e) {
			continue
		}
		f := ZooFood(e.K.Diet)
		if pl.count(f) == 0 {
			continue
		}
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			if t.Food+t.claim < ZooTroughCap && pl.Pos.Dist(t.Out) < 70 {
				pl.remove(f)
				t.Food++
				pl.tick = 0.12
				p.g.emit(Event{Kind: EvDrop, Pos: t.Out, It: f, Place: p.ID})
				return
			}
		}
	}
}

// ---------------------------------------------------------------- les allées

// Les allées du zoo : un petit réseau de segments (le grand tour, les passages, l'avenue,
// le chemin de l'entrepôt). Soigneurs (et visiteurs) y circulent sans se cogner aux clôtures.
type zooNode struct{ P V }

var zooNodes = []V{
	{300, zooTopC}, {zooLeftC, zooTopC}, {ZooAvX, zooTopC}, {zooRgtC, zooTopC}, {ZooW - 300, zooTopC}, // 0-4 : l'allée du haut
	{300, zooBotC}, {ZooStoreX + ZooStoreW/2, zooBotC}, {zooLeftC, zooBotC}, {ZooAvX, zooBotC}, {zooRgtC, zooBotC}, {ZooW - 300, zooBotC}, // 5-10 : l'allée du bas
	{zooLeftC, zooPassC}, {ZooAvX, zooPassC}, {zooRgtC, zooPassC}, // 11-13 : les passages et le centre
	{ZooStoreX + ZooStoreW/2, ZooLoadY - 60}, // 14 : devant l'entrepôt
	{ZooAvX, ZooRegY - 150},                  // 15 : en bas de l'avenue (au-dessus des caisses)
}

var zooEdges = [][2]int{
	{0, 1}, {1, 2}, {2, 3}, {3, 4},
	{5, 6}, {6, 7}, {7, 8}, {8, 9}, {9, 10},
	{1, 11}, {11, 7}, {3, 13}, {13, 9},
	{11, 12}, {12, 13}, {2, 12}, {12, 8},
	{6, 14}, {8, 15},
}

// zooProject : le point du réseau le plus proche (et son segment).
func zooProject(q V) (V, int) {
	best, bi, bd := V{}, -1, math.Inf(1)
	for i, ed := range zooEdges {
		a, b := zooNodes[ed[0]], zooNodes[ed[1]]
		ab := b.Sub(a)
		t := 0.0
		if l2 := ab.X*ab.X + ab.Y*ab.Y; l2 > 0 {
			t = math.Max(0, math.Min(1, (q.Sub(a).X*ab.X+q.Sub(a).Y*ab.Y)/l2))
		}
		c := a.Add(ab.Mul(t))
		if d := c.Dist(q); d < bd {
			best, bi, bd = c, i, d
		}
	}
	return best, bi
}

// zooRoute : le chemin par les allées, de from à to.
func zooRoute(from, to V) []V {
	qa, ea := zooProject(from)
	qb, eb := zooProject(to)
	if ea == eb || ea < 0 || eb < 0 {
		return []V{qa, qb, to}
	}
	n := len(zooNodes)
	dist := make([]float64, n+2)
	prev := make([]int, n+2)
	done := make([]bool, n+2)
	for i := range dist {
		dist[i], prev[i] = math.Inf(1), -1
	}
	// n : départ (sur le segment ea), n+1 : arrivée (sur le segment eb)
	adj := func(i int) []int {
		var out []int
		for k, ed := range zooEdges {
			switch {
			case i == n:
				if k == ea {
					out = append(out, ed[0], ed[1])
				}
			case ed[0] == i:
				out = append(out, ed[1])
			case ed[1] == i:
				out = append(out, ed[0])
			}
		}
		if i == zooEdges[eb][0] || i == zooEdges[eb][1] {
			out = append(out, n+1)
		}
		return out
	}
	pos := func(i int) V {
		switch i {
		case n:
			return qa
		case n + 1:
			return qb
		}
		return zooNodes[i]
	}
	dist[n] = 0
	for {
		u, ud := -1, math.Inf(1)
		for i := range dist {
			if !done[i] && dist[i] < ud {
				u, ud = i, dist[i]
			}
		}
		if u < 0 || u == n+1 {
			break
		}
		done[u] = true
		for _, v := range adj(u) {
			if d := ud + pos(u).Dist(pos(v)); d < dist[v] {
				dist[v], prev[v] = d, u
			}
		}
	}
	var rev []V
	for i := n + 1; i >= 0 && i != n; i = prev[i] {
		rev = append(rev, pos(i))
		if prev[i] < 0 {
			break
		}
	}
	out := []V{qa}
	for i := len(rev) - 1; i >= 0; i-- {
		out = append(out, rev[i])
	}
	return append(out, to)
}

// ---------------------------------------------------------------- sauvegarde

// ZooSave : les animaux et les auges (le zoo est en pause jeu fermé).
type ZooSave struct {
	Animaux []ZooAnimalSave
	Auges   map[string][]int `json:",omitempty"` // enclos → portions dans chaque auge achetée
	Achats  map[string]int   `json:",omitempty"`
	Nes     int              `json:",omitempty"`
	Morts   int              `json:",omitempty"`
	// Visiteurs : ceux qui étaient en visite (le zoo est en pause jeu fermé)
	Visiteurs []ZooVisitorSave `json:",omitempty"`
	// Nouvelles : celles de chaque enclos (le pupitre)
	Nouvelles map[string][]ZooNews `json:",omitempty"`
}

type ZooAnimalSave struct {
	E, S    int
	M       bool    `json:",omitempty"`
	G, J    int     `json:",omitempty"`
	L, X, Y float64 `json:",omitempty"`
	V       float64 `json:",omitempty"` // sa durée de vie (0, sauvegardes d'avant le 9/12 : ZooLife)
	K       int     `json:",omitempty"` // ses petits
	N       bool    `json:",omitempty"` // né au zoo
}

func (p *Place) zooSave() *ZooSave {
	z := p.Zoo
	s := &ZooSave{Auges: map[string][]int{}, Achats: map[string]int{}, Nes: z.Born, Morts: z.Dead, Visiteurs: p.zooSaveVisitors()}
	for k, v := range z.Bought {
		s.Achats[k] = v
	}
	for _, e := range z.Encs {
		for _, a := range e.Animals {
			s.Animaux = append(s.Animaux, ZooAnimalSave{E: e.Idx, S: a.Sp, M: a.Male, G: a.Grow, J: a.Joy, L: math.Round(a.Life), V: math.Round(a.Span), K: a.Kids, N: a.Native, X: math.Round(a.Pos.X), Y: math.Round(a.Pos.Y)})
		}
		var f []int
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			f = append(f, t.Food+0*t.claim)
		}
		for _, kp := range e.Keepers { // (ce que portent les soigneurs retourne dans les auges)
			if kp.tr != nil {
				for i, t := range e.Troughs[:p.ZooTroughs(e)] {
					if t == kp.tr {
						f[i] = min(ZooTroughCap, f[i]+kp.Hand)
					}
				}
			}
		}
		if p.ZooEncOpen(e) {
			s.Auges[e.K.ID] = f
		}
		if len(e.News) > 0 {
			if s.Nouvelles == nil {
				s.Nouvelles = map[string][]ZooNews{}
			}
			s.Nouvelles[e.K.ID] = e.News
		}
	}
	return s
}

func (p *Place) zooRestore(s *ZooSave) {
	z := p.Zoo
	if s == nil {
		return
	}
	z.Born, z.Dead = s.Nes, s.Morts
	for k, v := range s.Achats {
		z.Bought[k] = v
	}
	for _, as := range s.Animaux {
		if as.E < 0 || as.E >= len(z.Encs) || as.S < 0 || as.S >= len(ZooSpecs) || ZooSpecs[as.S].Enc != as.E {
			continue
		}
		e := z.Encs[as.E]
		a := p.zooSpawn(e, as.S, as.M, min(ZooGrowN, max(0, as.G)))
		a.Joy = min(ZooJoyN, max(0, as.J))
		a.Life = math.Max(1, as.L)
		a.Span = as.V
		if a.Span <= 0 {
			a.Span = ZooLife
		}
		a.Span = math.Max(a.Span, a.Life)
		a.Kids, a.Native = max(0, as.K), as.N
		in := zooInside(e.K)
		if in.Has(V{as.X, as.Y}) {
			a.Pos, a.target = V{as.X, as.Y}, V{as.X, as.Y}
		}
	}
	for _, e := range z.Encs {
		e.News = nil
		for _, n := range s.Nouvelles[e.K.ID] {
			if ZooSpecs[zooSpecIdx(n.Sp)].ID == n.Sp && len(e.News) < ZooNewsMax {
				e.News = append(e.News, n)
			}
		}
		for i, f := range s.Auges[e.K.ID] {
			if i < len(e.Troughs) {
				e.Troughs[i].Food = min(ZooTroughCap, max(0, f))
			}
		}
	}
	p.zooRestoreVisitors(s.Visiteurs)
}

// ZooShowcase : un zoo tout équipé (captures d'écran, développement) : tous les enclos, des
// animaux de chaque espèce, des auges, des soigneurs, l'entrepôt plein.
func (g *Game) ZooShowcase() {
	p := g.Place("zoo")
	p.Owned = true
	for _, e := range p.Zoo.Encs {
		if u := p.unlock("enclos_" + e.K.ID); u != nil && !u.Done {
			p.complete(u)
		}
		g.Levels[p.key("auges_"+e.K.ID)] = 9
		g.Levels[p.key("soigneurs_"+e.K.ID)] = 3
		for _, sp := range e.K.Species {
			g.Levels[p.key("animal_"+ZooSpecs[sp].ID)] = 4
		}
	}
	p.zooBuy()
	for _, e := range p.Zoo.Encs {
		for i, a := range e.Animals {
			if i%5 == 4 {
				a.Grow = 3 // (quelques bébés)
			}
		}
		for _, t := range e.Troughs[:p.ZooTroughs(e)] {
			t.Food = 3 + int(p.rand()*7)
		}
	}
	// l'entrée et les zones de restauration
	for n := 2; n <= 5; n++ {
		if u := p.unlock("caisse" + itoa(n)); u != nil && !u.Done {
			p.complete(u)
		}
	}
	for n := 1; n <= 3; n++ {
		g.Levels[p.key("caissiere"+itoa(n))] = 1
	}
	g.Levels[p.key("parking")] = 12
	for _, c := range p.Zoo.Courts {
		g.Levels[p.key("tables_"+itoa(c.Side))] = 7
		for i, st := range c.Stands {
			if u := p.unlock(st.St.ID); u != nil && !u.Done {
				p.complete(u)
			}
			st.St.Stock = 4 + (i*7)%15
			if i%3 != 2 {
				g.Levels[p.key("employe_"+itoa(int(st.It)))] = 1
			}
		}
	}
	// étape 3 : les stands des coins (l'un fermé : commande ratée) et les bâtiments uniques
	for _, c := range p.Zoo.Corners {
		if u := p.unlock(c.ID); u != nil && !u.Done {
			p.complete(u)
		}
	}
	p.Zoo.Corners[3].Closed = 200
	for _, b := range ZooBuilds {
		if u := p.unlock("zb_" + b.ID); u != nil && !u.Done {
			p.complete(u)
		}
	}
	p.applyCaps()
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax / 2
		}
	}
	// des visiteurs déjà dans les allées
	var vs []ZooVisitorSave
	for i := 0; i < 160; i++ {
		q, _ := zooProject(V{300 + p.rand()*(ZooW-600), ZooPathT + p.rand()*(ZooPathB-ZooPathT+400)})
		seen := int(p.rand() * 6)
		if i%3 == 0 {
			seen = zooHungryN
		}
		vs = append(vs, ZooVisitorSave{Car: i / 3, Look: 5000 + i*7919, Left: 20 + i%40, Seen: seen, Pos: q.Add(V{p.rand()*120 - 60, p.rand()*120 - 60})})
	}
	p.zooRestoreVisitors(vs)
}
