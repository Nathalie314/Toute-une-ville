package sim

import (
	"math"
	"math/rand"
	"slices"
	"strings"

	"ville/tr"
)

// LE CIRQUE (31/12, après la clinique vétérinaire). Ses réponses : sans animaux ; des séances à heure fixe (le
// public s'assoit, le chapiteau ferme, les numéros passent l'un après l'autre, puis tout le monde sort) ; des
// billets et des stands de friandises (« livrés tout faits » : celles du Palais des Douceurs) ; « on achète un type
// d'artistes (on les recrute) contre de l'argent. Ils viennent avec un numéro de base. Et on peut acheter en points
// école de meilleurs numéros (on les forme) » ; en argent aussi les gradins, les stands, l'agrandissement du
// chapiteau ; les costumes (Maison de la Mode), le maquillage (parfumerie) et les accessoires (bricolage) arrivent
// par le camion du cirque : le maquillage sert à chaque séance, un costume ou un accessoire dix séances ; sans
// eux, la famille joue quand même, mais son numéro rapporte moitié moins.
//
//   en haut     : les roulottes des huit familles d'artistes (leurs costumes, maquillage et accessoires devant la
//                 porte ; dessous, le tableau de leurs figures)
//   au milieu   : le chapiteau, la piste au centre, douze gradins autour (six, puis six de plus quand on agrandit
//                 le chapiteau) ; l'entrée des artistes en haut, celle du public en bas
//   en bas      : la billetterie (deux guichets), les quatre stands de friandises, le parking
//
// Pas de commandes ; des voleurs ; pas d'incendie (aucune machine : le feu des cracheurs reste sur la piste).

// CirqFam : une famille d'artistes.
type CirqFam struct {
	ID, Name   string
	N          int    // ses artistes
	Base       string // son numéro de base (il vient avec le recrutement)
	Figs       [4]string
	Cost, Fard Item
	Acc        Item // (-1 : aucun accessoire)
}

// CirqFams : les huit familles, dans l'ordre des roulottes (et des recrutements).
var CirqFams = []CirqFam{
	{"clowns", "Les clowns", 2, "L'entrée des clowns", [4]string{"La tarte à la crème", "La blague de la poubelle", "Le seau de confettis", "La petite voiture"}, CostClown, FardBlanc, -1},
	{"jongleurs", "Les jongleurs", 2, "Les balles", [4]string{"Les massues", "Les anneaux", "Le diabolo", "Les échanges à deux"}, CostArlequin, FondTeint, Massues},
	{"equilibre", "L'équilibriste", 1, "Le monocycle", [4]string{"La boule", "Le rola-bola", "La pyramide de chaises", "Le fil de fer"}, Justaucorps, FondTeint, Monocycle},
	{"acrobates", "Les acrobates", 3, "Roues et saltos", [4]string{"La pyramide humaine", "Le trampoline", "Le main à main", "La bascule"}, Justaucorps, FondTeint, -1},
	{"trapeze", "Les trapézistes", 3, "Le trapèze fixe", [4]string{"Le saut périlleux", "Les sauts synchronisés", "Le triple saut", "Le grand ballant"}, JustauPaillettes, FardPaillete, BarreTrapeze},
	{"magie", "Le magicien et son assistante", 2, "Les foulards", [4]string{"La disparition", "La lévitation", "La femme coupée en deux", "Le grand final"}, HabitMagicien, FondTeint, BoiteMagique},
	{"feu", "Les cracheurs de feu", 2, "Les torches", [4]string{"Le souffle de feu", "Le bâton enflammé", "Le jonglage enflammé", "Le cerceau de feu"}, TenueFeu, FardRouge, Torches},
	{"aeriens", "Les aériens", 2, "Le tissu aérien", [4]string{"Le cerceau aérien", "La chute libre", "Le duo suspendu", "La spirale"}, JustauPaillettes, FardPaillete, -1},
}

// les sources de leurs objets (le cirque ne les recrute pas moins sans eux : le numéro rapporte moitié moins)
var cirqSource = map[Item]string{CostClown: "mode:cost_clown", CostArlequin: "mode:cost_arlequin", Justaucorps: "mode:justaucorps",
	JustauPaillettes: "mode:justau_paillettes", HabitMagicien: "mode:habit_magicien", TenueFeu: "mode:tenue_feu",
	FardBlanc: "parfumerie:fard_blanc", FardRouge: "parfumerie:fard_rouge", FardPaillete: "parfumerie:fard_paillete", FondTeint: "parfumerie:fond_teint",
	Massues: "bricolage:massues", Monocycle: "bricolage:monocycle", BarreTrapeze: "bricolage:trapeze", BoiteMagique: "bricolage:boite_magique",
	Torches: "bricolage:torches"}

// CirqTreats : les friandises des quatre stands (du Palais des Douceurs) et la machine qui les fait là-bas.
var CirqTreats = []struct {
	It   Item
	Need string
}{{BarbePapa, "palais:barbe_papa"}, {PommeAmour, "palais:pomme_amour"}, {SucetteCerise, "palais:sucette_cerise"}, {Nougat, "palais:nougat"}}

// les prix : toute équipée, le cirque rapporte à peu près deux fois la clinique (TestCirque)
const (
	CirqTicketBase = 6.5e10 // le numéro de base de la première famille (chaque famille : +25 % ; chaque figure : +50 %)
	CirqTreatBase  = 2.0e11 // la première friandise (+10 % de l'une à la suivante)
	CirqWearN      = 10     // un costume, un accessoire : dix séances
)

// Géométrie
const (
	CirqW      = 7400.0
	CirqTop    = -560.0
	CirqLogeY  = -430.0 // le haut des roulottes
	CirqLogeW  = 420.0
	CirqLogeH  = 200.0
	CirqSupY   = CirqLogeY + 215 // les objets devant la porte
	CirqWaitY  = -60.0           // les artistes qui attendent leur tour
	CirqFigY   = 10.0            // le tableau des figures
	CirqWalkY  = 195.0           // le chemin des artistes
	CirqCX     = 3700.0          // le centre de la piste
	CirqCY     = 800.0
	CirqPisteR = 200.0 // (le rayon vertical de la piste ; horizontal : × CirqSX)
	CirqSX     = 2.2   // (le chapiteau, vu d'en haut, est un ovale)
	CirqTentR0 = 400.0 // le chapiteau avant son agrandissement (rayon vertical)
	CirqTentR1 = 560.0 // agrandi
	CirqDeskY  = 1450.0
	CirqQueueY = 1590.0
	CirqStandY = 1440.0
	CirqQueueN = 12
	CirqTruckT = 20.0
	CirqOpenT  = 90.0 // l'ouverture des portes (le public arrive)
	CirqExitT  = 25.0 // la sortie
	CirqGapT   = 3.0  // entre deux numéros
)

// CirqLogeX : le bord gauche de la roulotte de la famille f.
func CirqLogeX(f int) float64 { return 700 + float64(f)*760 }

// CirqActT : la durée du numéro d'une famille qui connaît n figures.
func CirqActT(n int) float64 { return 10 + 4*float64(n) }

// CirqOval : le point de l'ovale de rayon (vertical) r à l'angle a (degrés ; 90 : en bas).
func CirqOval(r, a float64) V {
	t := a * math.Pi / 180
	return V{CirqCX + CirqSX*r*math.Cos(t), CirqCY + r*math.Sin(t)}
}

// les gradins : six au premier rang du chapiteau, six au second (après l'agrandissement) ; deux rangées de six sièges
var cirqBlockA = []float64{0, 40, 140, 180, 220, 320}

const (
	CirqBlocks    = 12
	CirqBlockRows = 2
	CirqBlockCols = 6
	CirqBlockSeat = CirqBlockRows * CirqBlockCols
)

// CirqSeat : le siège n° s (0 à 11) du gradin b.
func CirqSeat(b, s int) V {
	ring := b / 6
	r := 290 + 150*float64(ring) + 45*float64(s/CirqBlockCols)
	step := 6.0 - 1.5*float64(ring)
	a := cirqBlockA[b%6] + (float64(s%CirqBlockCols)-2.5)*step
	return CirqOval(r, a)
}

// CirqBlockC : le milieu du gradin b (sa case d'achat).
func CirqBlockC(b int) V { return CirqOval(312+150*float64(b/6), cirqBlockA[b%6]) }

// cirqAisle : l'allée entre les deux rangs de gradins (on y tourne jusqu'à son gradin).
const cirqAisleR = 390.0

// CirqDesk : le guichet n° i de la billetterie ; CirqQueue : la place n° j de sa file.
func CirqDesk(i int) Rect { return Rect{CirqCX - 520 - float64(i)*330, CirqDeskY, 200, 70} }
func CirqQueue(i, j int) V {
	d := CirqDesk(i)
	if j == 0 {
		return V{d.C().X, CirqQueueY - 50}
	}
	return V{d.C().X - 40 - float64(j)*48, CirqQueueY + 40}
}

// CirqStand : le stand n° k (à droite de l'entrée).
func CirqStand(k int) Rect { return Rect{CirqCX + 330 + float64(k)*420, CirqStandY, 260, 90} }

// CirqDoorX : l'entrée du public (en face du parking).
const CirqDoorX = CirqCX

// ---------------------------------------------------------------- l'état

// Cirque : ce qui vit au cirque.
type Cirque struct {
	Phase   int     // 0 : ouverture des portes ; 1 : spectacle ; 2 : sortie
	T       float64 // le temps passé dans la phase
	Act     int     // (spectacle) la famille en piste (-1 : entre deux numéros)
	ActT    float64 // le temps passé dans son numéro
	acts    []int   // les familles de la séance, dans l'ordre
	actIdx  int
	Specs   []*CirqSpec
	Artists []*CirqArtist
	Queues  [2][]*CirqSpec
	Wear    [8][2]int // les séances qui restent au costume et à l'accessoire de chaque famille
	Half    [8]bool   // (la séance en cours) la famille joue sans tous ses objets
	spawnT  float64
	TruckT  float64
	Truck   float64 // (dessin) le camion décharge
	Sold    [4]float64
	groups  map[*Vehicle]int
	priced  bool // les prix des figures sont posés (cirqPrice)
}

// états d'un spectateur
const (
	csCar = iota
	csWalk
	csQueue
	csStand
	csSeat
	csLeave
	csGone
)

// CirqSpec : un spectateur.
type CirqSpec struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	Look      int
	Kid       bool
	State     int
	next      int
	Desk      int
	Stand     int
	Seat      int // b*12+s (-1 : aucun)
	Treat     Item
	T         float64
	wait      float64
	Angry     bool
	path      []V
	veh       *Vehicle
}

// Visible : hors de sa voiture.
func (c *CirqSpec) Visible() bool { return c.State != csCar && c.State != csGone }

// Seated : assis à sa place (dessin).
func (c *CirqSpec) Seated() bool { return c.State == csSeat && len(c.path) == 0 }

// CirqArtist : un artiste (il vit dans sa roulotte, et entre en piste pour son numéro).
type CirqArtist struct {
	Fam, I    int
	Pos, Face V
	Moving    bool
	WalkT     float64
	OnPiste   bool
	path      []V
}

// ---------------------------------------------------------------- construction

// cirqUnlocks : les achats, dans l'ordre (rien n'est offert).
var cirqUnlocks = []string{"gradins_1", "fam_clowns", "gradins_2", "stand_1", "fam_jongleurs", "gradins_3", "fam_equilibre",
	"stand_2", "gradins_4", "guichet_2", "fam_acrobates", "gradins_5", "stand_3", "fam_trapeze", "gradins_6", "chapiteau",
	"fam_magie", "gradins_7", "stand_4", "gradins_8", "fam_feu", "gradins_9", "gradins_10", "fam_aeriens", "gradins_11", "gradins_12"}

func newCirque(g *Game) *Place {
	W := CirqW
	p := &Place{ID: "cirque", Name: "Le cirque", W: W, H: 1800, Top: CirqTop, g: g, rng: rand.New(rand.NewSource(1768)),
		Rep: 3, Price: 1, SellMult: 1, RepGain: 0.01}
	c := &Cirque{TruckT: 3, Act: -1, groups: map[*Vehicle]int{}}
	for f := range c.Wear {
		c.Wear[f] = [2]int{0, 0}
	}
	p.Cirq = c
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Gate = V{CirqDoorX, roadY + 40}
	p.Inside = V{CirqDoorX, CirqQueueY}
	p.RestSpot = V{CirqCX - 1500, 1450}
	p.parkHalf = 1500
	off := Rect{-1000, -1000, 0, 0}

	// les roulottes et leurs objets (le camion les apporte)
	for f, fm := range CirqFams {
		x := CirqLogeX(f)
		lg := &Station{ID: "loge_" + fm.ID, Name: tr.F("Roulotte : {p}", "p", lowerFirst(fm.Name)), Kind: Trash, Unlock: "fam_" + fm.ID}
		lg.Body = Rect{x, CirqLogeY, CirqLogeW, CirqLogeH}
		lg.Zone = off
		p.Stations = append(p.Stations, lg)
		for j, it := range []Item{fm.Cost, fm.Fard, fm.Acc} {
			if it < 0 {
				continue
			}
			s := &Station{ID: "loge_" + fm.ID + "_" + itoa(j), Name: tr.F("Réserve : {p}", "p", lowerFirst(Items[it].Name)), Kind: Pallet, Item: it, PileMax: 20, Unlock: "fam_" + fm.ID}
			s.Body = Rect{x + 15 + float64(j)*135, CirqSupY, 120, 70}
			s.Zone = off
			p.Stations = append(p.Stations, s)
		}
	}
	// les stands
	for k, tt := range CirqTreats {
		r := CirqStand(k)
		s := &Station{ID: "stand_" + itoa(k+1), Name: tr.F("Stand : {p}", "p", lowerFirst(Items[tt.It].Name)), Kind: Shelf, Item: tt.It, StockMax: 20, Unlock: "stand_" + itoa(k+1), NoSale: true}
		s.Body = r
		s.Zone = off
		s.Spot = V{r.C().X, r.Y + r.H + 50}
		p.Stations = append(p.Stations, s)
	}
	// la billetterie
	for i := 0; i < 2; i++ {
		d := CirqDesk(i)
		id, key, unl := "caisse", "caissiere", ""
		if i == 1 {
			id, key, unl = "caisse_2", "caissiere_2", "guichet_2"
		}
		r := &Station{ID: id, Name: "Guichet n° " + itoa(i+1), Kind: Register, HireKey: key, Body: d, Unlock: unl}
		r.Spot = V{d.C().X, d.Y - 45}
		r.Zone = Rect{d.C().X - 70, d.Y - 115, 140, 96}
		r.QueueHead = CirqQueue(i, 0)
		p.Stations = append(p.Stations, r)
	}
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{CirqCX + 2150, 1440, 70, 70}
	trash.Zone = Rect{CirqCX + 2130, 1400, 110, 150}
	p.Stations = append(p.Stations, trash)

	// les achats, de 5 000 à 500 000 (avant le coefficient du lieu)
	n := len(cirqUnlocks)
	for i, id := range cirqUnlocks {
		cost := niceRound(5000 * math.Pow(100, float64(i)/float64(n-1)))
		u := &Unlock{ID: id, Cost: cost}
		switch {
		case strings.HasPrefix(id, "gradins_"):
			b := atoiSafe(id[len("gradins_"):]) - 1
			u.Name = "Gradin n° " + itoa(b+1) // (traduit grâce au modèle « {nom} n° {n} » d'en.txt)
			ctr := CirqBlockC(b)
			u.Zone = Rect{ctr.X - 80, ctr.Y - 55, 160, 110}
			u.Hint = "Douze sièges de plus pour les spectateurs."
			if b >= 6 {
				u.Requires = func() bool { return p.unlockDone("chapiteau") }
				u.Locked = "D'abord agrandir le chapiteau"
			}
		case strings.HasPrefix(id, "fam_"):
			f := cirqFamByID(id[len("fam_"):])
			fm := CirqFams[f]
			x := CirqLogeX(f)
			u.Name = fm.Name
			u.Zone = Rect{x + 120, CirqLogeY + 40, 180, 120}
			u.Hint = cirqFamHint(f)
		case strings.HasPrefix(id, "stand_"):
			k := atoiSafe(id[len("stand_"):]) - 1
			tt := CirqTreats[k]
			r := CirqStand(k)
			u.Name = tr.F("Stand : {p}", "p", lowerFirst(Items[tt.It].Name))
			u.Zone = Rect{r.C().X - 90, r.Y - 20, 180, 130}
			u.Hint = "Le camion du cirque achète ces friandises au Palais des Douceurs ; le vendeur les vend aux spectateurs avant la séance."
			need := tt.Need
			u.Requires = func() bool { return g.needsMet(need) }
			u.Locked, u.Need = needsText(need), need
		case id == "guichet_2":
			d := CirqDesk(1)
			u.Name = "Deuxième guichet"
			u.Zone = Rect{d.C().X - 90, d.Y - 30, 180, 130}
			u.Hint = "Un second guichet à la billetterie : le public entre deux fois plus vite."
		case id == "chapiteau":
			u.Name = "Agrandir le chapiteau"
			at := CirqOval(CirqTentR0+60, 270)
			u.Zone = Rect{at.X - 90, at.Y - 65, 180, 130}
			u.Hint = "Le chapiteau s'agrandit : six gradins de plus peuvent s'y installer."
		}
		p.Unlocks = append(p.Unlocks, u)
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// les améliorations
	k := p.key
	costs := func(n int, base, mult float64) []float64 {
		var out []float64
		for i := 0; i < n; i++ {
			out = append(out, niceRound(base*math.Pow(mult, float64(i))))
		}
		return out
	}
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{9000}, Desc: func(int) string { return "Elle vend les billets au premier guichet." }},
		{Key: k("caissiere_2"), Name: "Caissière du deuxième guichet", Max: 1, Costs: []float64{20000}, Desc: func(int) string { return "Elle vend les billets au deuxième guichet." }},
		{Key: k("vendeurs"), Name: "Vendeurs", Max: len(CirqTreats), Now: true, Costs: costs(len(CirqTreats), 4000, 1.6), Desc: func(l int) string {
			return tr.F("Un vendeur par stand de friandises. Embauchés : {n}.", "n", itoa(l))
		}},
		{Key: k("etals"), Name: "Stands plus grands", Max: 6, Base: 7000, Mult: 2.3, Desc: func(l int) string {
			return tr.F("Chaque stand contient {n} friandises.", "n", itoa(shelfN(20, l)))
		}},
		{Key: k("entrepot"), Name: "Roulottes plus grandes", Max: 12, Base: 5000, Mult: 1.6, Desc: func(l int) string {
			return tr.F("Chaque réserve des roulottes contient {n} objets.", "n", itoa(PalletMax(p.ID, l)))
		}},
		{Key: k("camion"), Name: "Camion plus grand", Max: 8, Base: 6000, Mult: 1.9, Desc: func(l int) string {
			return tr.F("À chaque tournée, le camion rapporte jusqu'à {n} objets de chaque sorte.", "n", itoa(AnimTruckCap(l)))
		}},
	}
	shelvesTo100(p.ups[3])
	// les figures : des formations, en points d'école (comme les coupes du salon de coiffure)
	for f, fm := range CirqFams {
		for j := range fm.Figs {
			pt, n := CirqFigPts(f, j)
			p.ups = append(p.ups, &Upgrade{Key: k(CirqFigID(f, j)), Name: fm.Figs[j], Max: 1, Costs: []float64{n}, Pts: pt,
				Desc: func(int) string {
					return "Une formation : la famille ajoute cette figure à son numéro (plus long, plus beau, le billet coûte plus cher)."
				}})
		}
	}
	spot := func(id, label string, z Rect, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: done})
	}
	hired := func(int) string { return "Nouvel employé : +1 !" }
	d0, d1 := CirqDesk(0), CirqDesk(1)
	spot("caissiere", "Caissière", Rect{d0.X + 210, d0.Y - 70, 130, 120}, func(int) string { return "Caissière embauchée !" })
	spot("caissiere_2", "Caissière", Rect{d1.X + 210, d1.Y - 70, 110, 120}, func(int) string { return "Caissière embauchée !" })
	s0 := CirqStand(0)
	spot("vendeurs", "Vendeurs", Rect{s0.X - 160, s0.Y - 20, 140, 124}, hired)
	sl := CirqStand(len(CirqTreats) - 1)
	spot("etals", "Stands +", Rect{sl.X + sl.W + 30, sl.Y - 20, 130, 120}, func(l int) string { return "Stands agrandis : niveau " + itoa(l) + " !" })
	spot("entrepot", "Roulottes +", Rect{CirqLogeX(7) + CirqLogeW + 60, CirqLogeY + 20, 140, 124}, func(l int) string {
		return tr.F("Roulottes agrandies : {n} par réserve !", "n", itoa(PalletMax(p.ID, l)))
	})
	spot("camion", "Camion +", Rect{CirqLogeX(7) + CirqLogeW + 60, CirqLogeY + 170, 140, 124}, func(l int) string { return "Le camion grandit : niveau " + itoa(l) + " !" })
	for f, fm := range CirqFams {
		for j := range fm.Figs {
			spot(CirqFigID(f, j), fm.Figs[j], CirqFigSlot(f, j), func(int) string { return "Nouvelle figure apprise !" })
		}
	}
	// les artistes
	for f, fm := range CirqFams {
		for i := 0; i < fm.N; i++ {
			a := &CirqArtist{Fam: f, I: i, Face: V{0, 1}}
			a.Pos = CirqArtistHome(f, i)
			c.Artists = append(c.Artists, a)
		}
	}
	p.setupYard(-620)
	p.setupParking()
	return p
}

// atoiSafe : un petit nombre écrit en chiffres (0 sinon).
func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// cirqFamByID : la famille de cet identifiant (-1 : aucune).
func cirqFamByID(id string) int {
	for f, fm := range CirqFams {
		if fm.ID == id {
			return f
		}
	}
	return -1
}

// cirqFamHint : l'aide du recrutement d'une famille (ce qu'elle use, et où on le fabrique).
func cirqFamHint(f int) string {
	fm := CirqFams[f]
	if fm.Acc >= 0 {
		return tr.F("Ils arrivent avec leur numéro de base ({num}). Ils usent un costume ({c}, Maison de la Mode), du maquillage ({m}, parfumerie) et un accessoire ({a}, bricolage) : sans eux, le numéro rapporte moitié moins.",
			"num", fm.Base, "c", lowerFirst(Items[fm.Cost].Name), "m", lowerFirst(Items[fm.Fard].Name), "a", lowerFirst(Items[fm.Acc].Name))
	}
	return tr.F("Ils arrivent avec leur numéro de base ({num}). Ils usent un costume ({c}, Maison de la Mode) et du maquillage ({m}, parfumerie) : sans eux, le numéro rapporte moitié moins.",
		"num", fm.Base, "c", lowerFirst(Items[fm.Cost].Name), "m", lowerFirst(Items[fm.Fard].Name))
}

// CirqFigID : l'amélioration de la figure j de la famille f.
func CirqFigID(f, j int) string { return "fig_" + CirqFams[f].ID + "_" + itoa(j+1) }

// CirqFigPts : le prix d'une figure, en points d'école : primaire, collège, lycée, université (le prix plancher,
// avant que le cirque ne soit acheté : cirqPrice).
func CirqFigPts(f, j int) (string, float64) {
	return PointTypes[j], float64(15 + 5*f + 5*j)
}

// LES PRIX DES FIGURES S'ADAPTENT À LA JOUEUSE (31/12, demande : « Est-ce possible d'adapter les tarifs au joueur ?
// Les tarifs sont fixés au moment de l'achat du cirque et dépendent de ses revenus en points école », puis « de 1 h
// à 3 h »). À l'achat, on calcule ce que l'école (ses tables, la durée de ses formations) et la bibliothèque (ses
// tables, leurs genres) rapportent en une heure de jeu, pour chaque sorte de points, et on le garde dans la
// sauvegarde (« cirque.tarif_<sorte> ») : une figure des clowns vaut 1 h de ces revenus, une des aériens 3 h (2/7
// d'heure de plus par famille). Jamais moins que le prix plancher (CirqFigPts). Améliorer l'école après ne change rien.

// CirqFigHours : les heures de revenus que vaut une figure de la famille f.
func CirqFigHours(f int) float64 { return 1 + 2*float64(f)/float64(len(CirqFams)-1) }

// cirqSchoolRates : les points d'école que l'école et la bibliothèque rapportent en une heure de jeu, par sorte.
func (g *Game) cirqSchoolRates() map[string]float64 {
	out := g.cirqBibRates()
	if e := g.Place("ecole"); e != nil && e.Owned {
		for l, t := range PointTypes {
			if ft := g.FormationTime(l); ft > 0 {
				out[t] += float64(e.seatsOf(l)) * 3600 / ft
			}
		}
	}
	return out
}

// cirqPrice : fixe (une fois, à l'achat) les revenus de référence, puis le prix de chaque figure.
func (p *Place) cirqPrice() {
	g := p.g
	if g.Levels["cirque.tarif_fixe"] == 0 {
		r := g.cirqSchoolRates()
		for _, t := range PointTypes {
			g.Levels["cirque.tarif_"+t] = max(1, int(math.Round(r[t])))
		}
		g.Levels["cirque.tarif_fixe"] = 1
	}
	for f := range CirqFams {
		for j := range CirqFams[f].Figs {
			u := p.upgrade(p.key(CirqFigID(f, j)))
			if u == nil {
				continue
			}
			t, floor := CirqFigPts(f, j)
			c := float64(g.Levels["cirque.tarif_"+t]) * CirqFigHours(f)
			u.Costs = []float64{math.Max(floor, niceRound(c))}
		}
	}
	p.Cirq.priced = true
}

// CirqFigSlot : la case de la figure j, sous la roulotte de la famille f.
func CirqFigSlot(f, j int) Rect { return Rect{CirqLogeX(f) + float64(j)*105, CirqFigY, 100, 100} }

// CirqArtistHome : où l'artiste i de la famille f attend, devant sa roulotte.
func CirqArtistHome(f, i int) V {
	n := CirqFams[f].N
	return V{CirqLogeX(f) + CirqLogeW/2 + (float64(i)-float64(n-1)/2)*60, CirqWaitY}
}

// CirqArtistPiste : sa place sur la piste.
func CirqArtistPiste(f, i int) V {
	n := CirqFams[f].N
	return V{CirqCX + (float64(i)-float64(n-1)/2)*90, CirqCY + 20}
}

// ---------------------------------------------------------------- questions

// CirqRecruited : la famille f est-elle là ?
func (p *Place) CirqRecruited(f int) bool { return p.unlockDone("fam_" + CirqFams[f].ID) }

// CirqFigs : les figures apprises par la famille f.
func (p *Place) CirqFigs(f int) int {
	n := 0
	for j := range CirqFams[f].Figs {
		if p.g.Levels[p.key(CirqFigID(f, j))] > 0 {
			n++
		}
	}
	return n
}

// CirqLearned : la figure j de la famille f est-elle apprise ?
func (p *Place) CirqLearned(f, j int) bool { return p.g.Levels[p.key(CirqFigID(f, j))] > 0 }

// CirqBlockBuilt : le gradin b est-il acheté ?
func (p *Place) CirqBlockBuilt(b int) bool { return p.unlockDone("gradins_" + itoa(b+1)) }

// CirqDesk2 : le deuxième guichet est-il acheté ?
func (p *Place) CirqDesk2() bool { return p.unlockDone("guichet_2") }

// CirqBig : le chapiteau est-il agrandi ?
func (p *Place) CirqBig() bool { return p.unlockDone("chapiteau") }

// CirqTentR : le rayon (vertical) du chapiteau.
func (p *Place) CirqTentR() float64 {
	if p.CirqBig() {
		return CirqTentR1
	}
	return CirqTentR0
}

// CirqSeats : le nombre de sièges achetés.
func (p *Place) CirqSeats() int {
	n := 0
	for b := 0; b < CirqBlocks; b++ {
		if p.CirqBlockBuilt(b) {
			n += CirqBlockSeat
		}
	}
	return n
}

// cirqPile : la réserve de cet objet dans la roulotte de la famille f.
func (p *Place) cirqPile(f int, it Item) *Station {
	if it < 0 {
		return nil
	}
	fm := CirqFams[f]
	for j, x := range []Item{fm.Cost, fm.Fard, fm.Acc} {
		if x == it {
			return p.Station("loge_" + fm.ID + "_" + itoa(j))
		}
	}
	return nil
}

// cirqReady : la famille f a-t-elle tout pour sa prochaine séance (son maquillage, un costume et un accessoire en
// état ou en réserve) ?
func (p *Place) cirqReady(f int) bool {
	fm := CirqFams[f]
	c := p.Cirq
	if s := p.cirqPile(f, fm.Fard); s == nil || s.Pile <= 0 {
		return false
	}
	if c.Wear[f][0] <= 0 {
		if s := p.cirqPile(f, fm.Cost); s == nil || s.Pile <= 0 {
			return false
		}
	}
	if fm.Acc >= 0 && c.Wear[f][1] <= 0 {
		if s := p.cirqPile(f, fm.Acc); s == nil || s.Pile <= 0 {
			return false
		}
	}
	return true
}

// CirqActValue : ce qu'un numéro ajoute au billet.
func (p *Place) CirqActValue(f int, half bool) float64 {
	v := CirqTicketBase * math.Pow(1.25, float64(f)) * (1 + 0.5*float64(p.CirqFigs(f)))
	if half {
		v /= 2
	}
	return v
}

// CirqTicket : le prix du billet de la prochaine séance (avant le coefficient du lieu).
func (p *Place) CirqTicket() float64 {
	t := 0.0
	for f := range CirqFams {
		if p.CirqRecruited(f) {
			half := !p.cirqReady(f)
			if p.Cirq.Phase == 1 {
				half = p.Cirq.Half[f]
			}
			t += p.CirqActValue(f, half)
		}
	}
	return t
}

// CirqTreatPrice : le prix d'une friandise du stand k (avant le coefficient du lieu).
func CirqTreatPrice(k int) float64 { return CirqTreatBase * math.Pow(1.1, float64(k)) }

// CirqActFig : (dessin) la figure que joue la famille en piste (0 : le numéro de base).
func (p *Place) CirqActFig() int {
	c := p.Cirq
	if c.Act < 0 {
		return 0
	}
	n := p.CirqFigs(c.Act)
	k := int(c.ActT / CirqActT(n) * float64(n+1))
	k = min(max(k, 0), n)
	// la k-ième figure apprise
	if k == 0 {
		return 0
	}
	m := 0
	for j := range CirqFams[c.Act].Figs {
		if p.CirqLearned(c.Act, j) {
			m++
			if m == k {
				return j + 1
			}
		}
	}
	return 0
}

// CirqStandStaffed : le stand k a-t-il son vendeur (les vendeurs prennent les stands achetés, dans l'ordre), ou le
// joueur derrière ?
func (p *Place) CirqStandStaffed(k int) bool {
	return p.CirqStandHired(k) || (p.g.Cur == p && p.g.Player != nil && p.CirqStandZone(k).Has(p.g.Player.Pos))
}

// CirqStandHired : le stand k a-t-il son vendeur ?
func (p *Place) CirqStandHired(k int) bool {
	if !p.unlockDone("stand_" + itoa(k+1)) {
		return false
	}
	n := 0
	for i := 0; i <= k; i++ {
		if p.unlockDone("stand_" + itoa(i+1)) {
			n++
		}
	}
	return n <= p.g.Levels[p.key("vendeurs")]
}

// CirqStandZone : la case derrière le stand k (le joueur y vend à la place du vendeur).
func (p *Place) CirqStandZone(k int) Rect {
	r := CirqStand(k)
	return Rect{r.C().X - 60, r.Y - 100, 120, 90}
}

// cirqSpotVisible : une figure, une fois sa famille recrutée et la figure d'avant apprise ; un vendeur par stand.
func (p *Place) cirqSpotVisible(sp *Spot) bool {
	if strings.HasPrefix(sp.ID, "fig_") {
		for f := range CirqFams {
			for j := range CirqFams[f].Figs {
				if CirqFigID(f, j) == sp.ID {
					return p.CirqRecruited(f) && (j == 0 || p.CirqLearned(f, j-1))
				}
			}
		}
	}
	switch sp.ID {
	case "vendeurs":
		n := 0
		for k := range CirqTreats {
			if p.unlockDone("stand_" + itoa(k+1)) {
				n++
			}
		}
		return n > p.g.Levels[p.key("vendeurs")]
	case "caissiere_2":
		return p.unlockDone("guichet_2")
	case "etals":
		return p.unlockDone("stand_1")
	case "entrepot", "camion":
		return p.unlockDone("fam_clowns")
	}
	return true
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) cirqPayT() float64     { return 1.1 / (1 + 2*p.ptsF("pts_caisse")) }
func (p *Place) cirqSellT() float64    { return 2.0 / (1 + 2*p.ptsF("pts_vente")) }
func (p *Place) cirqPatience() float64 { return 150 * (1 + p.ptsF("pts_patience")) }

// CirqOpen : peut-on donner une séance ? (une famille et un gradin)
func (p *Place) CirqOpen() bool {
	if !p.Owned || p.CirqSeats() == 0 {
		return false
	}
	for f := range CirqFams {
		if p.CirqRecruited(f) {
			return true
		}
	}
	return false
}

func (p *Place) stepCirque(dt float64, active bool) {
	c := p.Cirq
	if !p.Owned {
		return
	}
	if !c.priced {
		p.cirqPrice() // (les prix des figures, à l'achat ; au chargement, relus)
	}
	stop := p.robbed() || p.Burning()
	if stop {
		p.cirqFlee()
	}
	c.T += dt
	switch c.Phase {
	case 0: // les portes sont ouvertes
		c.spawnT -= dt
		if c.spawnT <= 0 && !stop && p.CirqOpen() {
			c.spawnT = (0.6 + 0.8*p.rand()) / p.RepFactor()
			p.cirqSpawn()
		}
		if c.T >= CirqOpenT && p.CirqOpen() && !stop {
			p.cirqStartShow()
		}
	case 1: // le spectacle
		p.cirqStepShow(dt)
	case 2: // la sortie
		if c.T >= CirqExitT {
			c.Phase, c.T = 0, 0
		}
	}
	for _, s := range c.Specs {
		p.cirqSpecStep(s, dt)
	}
	alive := c.Specs[:0]
	for _, s := range c.Specs {
		if s.State != csGone {
			alive = append(alive, s)
		}
	}
	c.Specs = alive
	for _, a := range c.Artists {
		p.cirqArtistStep(a, dt)
	}
	p.cirqTruck(dt)
}

// cirqStartShow : le chapiteau ferme ; chaque famille se maquille et s'habille.
func (p *Place) cirqStartShow() {
	c := p.Cirq
	c.Phase, c.T, c.acts, c.actIdx, c.Act, c.ActT = 1, 0, nil, 0, -1, 0
	for f, fm := range CirqFams {
		if !p.CirqRecruited(f) {
			continue
		}
		c.acts = append(c.acts, f)
		half := false
		use := func(it Item) bool {
			s := p.cirqPile(f, it)
			if s == nil || s.Pile <= 0 {
				return false
			}
			s.Pile--
			return true
		}
		if !use(fm.Fard) {
			half = true
		}
		if c.Wear[f][0] <= 0 {
			if use(fm.Cost) {
				c.Wear[f][0] = CirqWearN
			} else {
				half = true
			}
		}
		if c.Wear[f][0] > 0 {
			c.Wear[f][0]--
		}
		if fm.Acc >= 0 {
			if c.Wear[f][1] <= 0 {
				if use(fm.Acc) {
					c.Wear[f][1] = CirqWearN
				} else {
					half = true
				}
			}
			if c.Wear[f][1] > 0 {
				c.Wear[f][1]--
			}
		}
		c.Half[f] = half
	}
	// la première famille gagne l'entrée des artistes
	if len(c.acts) > 0 {
		p.cirqCallArtists(c.acts[0])
	}
}

// cirqStepShow : les numéros, l'un après l'autre.
func (p *Place) cirqStepShow(dt float64) {
	c := p.Cirq
	if c.Act < 0 {
		// entre deux numéros : la famille suivante entre quand elle est en piste
		if c.actIdx >= len(c.acts) {
			if c.T >= CirqGapT {
				p.cirqEndShow()
			}
			return
		}
		f := c.acts[c.actIdx]
		if c.T < CirqGapT {
			return
		}
		ready, called := true, false
		for _, a := range c.Artists {
			if a.Fam == f && !a.OnPiste {
				ready = false
				if len(a.path) == 0 && a.Pos.Sub(p.CirqBackstage(a.I)).Len() < 3 {
					called = true // (arrivé derrière l'entrée des artistes)
				}
			}
		}
		if called {
			p.cirqEnterPiste(f)
		}
		if ready {
			c.Act, c.ActT = f, 0
			if c.actIdx+1 < len(c.acts) {
				p.cirqCallArtists(c.acts[c.actIdx+1]) // (la famille suivante descend de sa roulotte)
			}
		}
		return
	}
	c.ActT += dt
	if c.ActT >= CirqActT(p.CirqFigs(c.Act)) {
		// le numéro est fini : la famille repart, la suivante se prépare
		for _, a := range c.Artists {
			if a.Fam == c.Act {
				p.cirqSendHome(a)
			}
		}
		p.g.Levels["cirque.numeros"]++
		c.Act, c.T = -1, 0
		c.actIdx++
		if c.actIdx < len(c.acts) {
			p.cirqCallArtists(c.acts[c.actIdx]) // (si elle n'est pas déjà là)
		}
	}
}

// cirqEndShow : les applaudissements ; tout le monde sort.
func (p *Place) cirqEndShow() {
	c := p.Cirq
	g := p.g
	g.Levels["cirque.seances"]++
	n := 0
	for _, s := range c.Specs {
		if s.State == csSeat {
			n++
			if !s.Angry {
				p.reputation(p.RepGain / 4)
				g.Stats.Happy++
			}
			p.cirqLeave(s)
		}
	}
	if n >= p.CirqSeats() && n > 0 {
		g.Levels["cirque.complet"]++
	}
	g.Levels["cirque.spectateurs"] += n
	c.Phase, c.T, c.Act = 2, 0, -1
}

// CirqBackstage : où l'artiste i attend son tour, derrière l'entrée des artistes.
func (p *Place) CirqBackstage(i int) V {
	return V{CirqCX - 100 + float64(i)*70, CirqCY - p.CirqTentR() - 50}
}

// cirqCallArtists : la famille f descend de sa roulotte et attend son tour derrière l'entrée des artistes.
func (p *Place) cirqCallArtists(f int) {
	for _, a := range p.Cirq.Artists {
		if a.Fam != f || a.OnPiste || len(a.path) > 0 || a.Pos.Sub(p.CirqBackstage(a.I)).Len() < 3 {
			continue
		}
		home := CirqArtistHome(f, a.I)
		a.path = []V{{home.X, CirqWalkY}, {p.CirqBackstage(a.I).X, CirqWalkY}, p.CirqBackstage(a.I)}
	}
}

// cirqEnterPiste : c'est son tour : la famille entre en piste.
func (p *Place) cirqEnterPiste(f int) {
	door := V{CirqCX, CirqCY - p.CirqTentR()}
	for _, a := range p.Cirq.Artists {
		if a.Fam == f && !a.OnPiste {
			a.path = append(a.path, door, CirqArtistPiste(f, a.I))
		}
	}
}

// cirqSendHome : l'artiste remonte dans sa roulotte.
func (p *Place) cirqSendHome(a *CirqArtist) {
	door := V{CirqCX, CirqCY - p.CirqTentR()}
	home := CirqArtistHome(a.Fam, a.I)
	a.OnPiste = false
	a.path = []V{door, {CirqCX + float64(a.I)*30 - 30, CirqWalkY}, {home.X, CirqWalkY}, home}
}

func (p *Place) cirqArtistStep(a *CirqArtist, dt float64) {
	a.Moving = false
	if !p.CirqRecruited(a.Fam) {
		return
	}
	for len(a.path) > 0 {
		to := a.path[0]
		d := to.Sub(a.Pos)
		if d.Len() < 2 {
			a.Pos = to
			a.path = a.path[1:]
			continue
		}
		st := 220 * dt
		if st >= d.Len() {
			a.Pos = to
			a.path = a.path[1:]
		} else {
			a.Pos = a.Pos.Add(d.Norm().Mul(st))
		}
		a.Face = d.Norm()
		a.Moving = true
		a.WalkT += dt
		return
	}
	if !a.OnPiste && p.Cirq.Phase == 1 && a.Pos.Sub(CirqArtistPiste(a.Fam, a.I)).Len() < 3 {
		a.OnPiste = true
	}
	a.Face = V{0, 1}
}

// cirqFreeSeat : un siège acheté et libre (-1 : aucun).
func (p *Place) cirqFreeSeat() int {
	used := map[int]bool{}
	for _, s := range p.Cirq.Specs {
		if s.Seat >= 0 {
			used[s.Seat] = true
		}
	}
	var free []int
	for b := 0; b < CirqBlocks; b++ {
		if !p.CirqBlockBuilt(b) {
			continue
		}
		for s := 0; s < CirqBlockSeat; s++ {
			if !used[b*CirqBlockSeat+s] {
				free = append(free, b*CirqBlockSeat+s)
			}
		}
	}
	if len(free) == 0 {
		return -1
	}
	return free[p.rng.Intn(len(free))]
}

// cirqSpawn : une voiture arrive, avec une à trois personnes (chacune a déjà sa place réservée).
func (p *Place) cirqSpawn() {
	c := p.Cirq
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used && !s.Bike {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return
	}
	n := 1 + p.rng.Intn(3)
	var seats []int
	for len(seats) < n {
		st := p.cirqFreeSeat()
		if st < 0 {
			break
		}
		seats = append(seats, st)
		// (réservé tout de suite, pour le suivant)
		c.Specs = append(c.Specs, &CirqSpec{Seat: st, State: csCar})
	}
	if len(seats) == 0 {
		return
	}
	c.Specs = c.Specs[:len(c.Specs)-len(seats)]
	s := free[p.rng.Intn(len(free))]
	s.used = true
	look := p.rng.Intn(1 << 20)
	vh := &Vehicle{Kind: VCar, Look: look, Rider: true, spot: s, speed: 300}
	entry := p.ParkEntry()
	if p.rng.Intn(2) == 0 {
		vh.Pos, vh.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		vh.Pos, vh.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	vh.path = append(vh.path, V{entry, ParkAisle}, V{s.Pos.X, ParkAisle}, s.Pos)
	vh.Dir = vh.path[0].Sub(vh.Pos).Norm()
	p.Vehicles = append(p.Vehicles, vh)
	c.groups[vh] = len(seats)
	for i, st := range seats {
		sp := &CirqSpec{Pos: s.Pos, Face: V{0, -1}, Look: look + i*7919, Kid: i > 0 && p.rng.Intn(2) == 0, State: csCar, veh: vh, Seat: st, Desk: -1, Stand: -1, Treat: -1}
		c.Specs = append(c.Specs, sp)
	}
}

func (p *Place) cirqWalk(c *CirqSpec, dt float64) bool {
	c.Moving = false
	for len(c.path) > 0 {
		to := c.path[0]
		d := to.Sub(c.Pos)
		if d.Len() < 2 {
			c.Pos = to
			c.path = c.path[1:]
			continue
		}
		st := 170 * dt
		if st >= d.Len() {
			c.Pos = to
			c.path = c.path[1:]
		} else {
			c.Pos = c.Pos.Add(d.Norm().Mul(st))
		}
		c.Face = d.Norm()
		c.Moving = true
		c.WalkT += dt
		return false
	}
	return true
}

// cirqSeatPath : de l'entrée du public jusqu'à son siège (par l'allée entre les deux rangs de gradins).
func (p *Place) cirqSeatPath(seat int) []V {
	b, s := seat/CirqBlockSeat, seat%CirqBlockSeat
	to := CirqSeat(b, s)
	a := cirqBlockA[b%6]
	path := []V{{CirqCX, CirqCY + p.CirqTentR() + 10}, CirqOval(cirqAisleR, 90)}
	// on tourne dans l'allée, par le côté le plus court
	da := a - 90
	if da > 180 {
		da -= 360
	}
	if da < -180 {
		da += 360
	}
	for k := 1; k <= 6; k++ {
		path = append(path, CirqOval(cirqAisleR, 90+da*float64(k)/6))
	}
	return append(path, to)
}

// cirqToDesk : il va prendre son billet au guichet le moins chargé.
func (p *Place) cirqToDesk(s *CirqSpec) {
	c := p.Cirq
	best := 0
	if p.unlockDone("guichet_2") && len(c.Queues[1]) < len(c.Queues[0]) {
		best = 1
	}
	s.Desk = best
	c.Queues[best] = append(c.Queues[best], s)
	j := len(c.Queues[best]) - 1
	s.path = []V{CirqQueue(best, min(j, CirqQueueN-1))}
	s.State, s.next, s.wait = csWalk, csQueue, 0
}

// cirqLeave : il retourne à sa voiture.
func (p *Place) cirqLeave(s *CirqSpec) {
	c := p.Cirq
	if s.Desk >= 0 {
		q := c.Queues[s.Desk][:0]
		for _, o := range c.Queues[s.Desk] {
			if o != s {
				q = append(q, o)
			}
		}
		c.Queues[s.Desk] = q
	}
	if s.State == csCar || s.State == csGone || s.State == csLeave {
		return
	}
	var path []V
	if s.State == csSeat {
		path = slices.Clone(p.cirqSeatPath(s.Seat))
		slices.Reverse(path)
	}
	s.Seat = -1
	path = append(path, V{CirqDoorX, CirqQueueY + 100}, p.Gate)
	if s.veh != nil {
		path = append(path, p.walkToCar(s.veh.spot)[1:]...)
	}
	s.path = path
	s.State = csLeave
}

// cirqFlee : des voleurs, le feu : le public s'en va, les artistes remontent dans leurs roulottes.
func (p *Place) cirqFlee() {
	c := p.Cirq
	for _, s := range c.Specs {
		if s.State != csCar && s.State != csLeave && s.State != csGone {
			s.Angry = true
			p.cirqLeave(s)
		}
	}
	for _, a := range c.Artists {
		if a.OnPiste || len(a.path) > 0 {
			p.cirqSendHome(a)
		}
	}
	if c.Phase == 1 {
		c.Phase, c.T, c.Act = 2, 0, -1
	}
}

func (p *Place) cirqSpecStep(s *CirqSpec, dt float64) {
	c := p.Cirq
	g := p.g
	switch s.State {
	case csCar:
		if s.veh != nil && s.veh.State == 1 {
			s.path = p.walkFromCar(s.veh.spot)
			p.cirqToDesk(s)
			s.path = append(p.walkFromCar(s.veh.spot), s.path...)
		}
	case csWalk:
		if p.cirqWalk(s, dt) {
			s.State = s.next
			s.T = 0
		}
	case csQueue:
		q := c.Queues[s.Desk]
		j := slices.Index(q, s)
		if j < 0 {
			p.cirqLeave(s)
			return
		}
		to := CirqQueue(s.Desk, min(j, CirqQueueN-1))
		if len(s.path) == 0 && s.Pos.Sub(to).Len() > 2 {
			s.path = []V{to}
		}
		if !p.cirqWalk(s, dt) {
			return
		}
		s.Face = V{0, -1}
		reg := p.Station([]string{"caisse", "caisse_2"}[s.Desk])
		if j == 0 && reg != nil && reg.Built && p.manned(reg) {
			s.T += dt
			if s.T >= p.cirqPayT() {
				p.cirqPayTicket(s)
			}
			return
		}
		s.wait += dt
		if s.wait > p.cirqPatience() { // personne au guichet : il repart fâché
			p.cirqAngry(s)
		}
	case csStand:
		k := s.Stand
		st := p.Station("stand_" + itoa(k+1))
		if !p.cirqWalk(s, dt) {
			return
		}
		s.Face = V{0, -1}
		if st == nil || !st.Built || st.Stock <= 0 || c.Phase != 0 {
			s.Stand = -1
			p.cirqToSeat(s, s.Pos)
			return
		}
		if !p.CirqStandStaffed(k) {
			s.wait += dt
			if s.wait > 20 {
				s.Stand = -1
				p.cirqToSeat(s, s.Pos)
			}
			return
		}
		s.T += dt
		if s.T >= p.cirqSellT() {
			st.Stock--
			s.Treat = st.Item
			amt := CirqTreatPrice(k) * g.priceMult(p) * p.SellMult * (1 + p.ptsF("pts_comptable"))
			g.earn(amt, st.Spot.Add(V{Y: -80}), p.ID)
			c.Sold[k]++
			g.Levels["cirque.friandises"]++
			g.emit(Event{Kind: EvTake, Pos: st.Spot, It: st.Item})
			s.Stand = -1
			p.cirqToSeat(s, s.Pos)
		}
	case csSeat:
		if p.cirqWalk(s, dt) {
			s.Face = CirqOval(0, 0).Sub(s.Pos).Norm()
		}
	case csLeave:
		if p.cirqWalk(s, dt) {
			s.State = csGone
			if s.veh != nil {
				c.groups[s.veh]--
				if c.groups[s.veh] <= 0 {
					delete(c.groups, s.veh)
					p.depart(s.veh)
				}
			}
		}
	}
}

// cirqAngry : il repart fâché, sans voir le spectacle.
func (p *Place) cirqAngry(s *CirqSpec) {
	s.Angry = true
	p.reputation(-0.1)
	p.g.Stats.Angry++
	p.g.emit(Event{Kind: EvAngry, Pos: s.Pos, Place: p.ID})
	p.cirqLeave(s)
}

// cirqPayTicket : il paie son billet, puis va (une fois sur deux) au stand, ou à sa place.
func (p *Place) cirqPayTicket(s *CirqSpec) {
	g := p.g
	c := p.Cirq
	amt := p.CirqTicket() * g.priceMult(p) * p.SellMult * (1 + p.ptsF("pts_comptable"))
	if amt > 0 {
		reg := p.Station([]string{"caisse", "caisse_2"}[s.Desk])
		g.earn(amt, reg.Spot.Add(V{Y: -80}), p.ID)
	}
	p.Served++
	g.Levels["cirque.billets"]++
	q := c.Queues[s.Desk][:0]
	for _, o := range c.Queues[s.Desk] {
		if o != s {
			q = append(q, o)
		}
	}
	c.Queues[s.Desk] = q
	s.Desk = -1
	from := s.Pos
	if c.Phase == 0 && p.rng.Intn(2) == 0 {
		var open []int
		for k := range CirqTreats {
			if st := p.Station("stand_" + itoa(k+1)); st != nil && st.Built && st.Stock > 0 {
				open = append(open, k)
			}
		}
		if len(open) > 0 {
			k := open[p.rng.Intn(len(open))]
			st := p.Station("stand_" + itoa(k+1))
			s.Stand = k
			s.path = []V{{from.X, CirqQueueY - 20}, st.Spot}
			s.State, s.T, s.wait = csStand, 0, 0
			return
		}
	}
	p.cirqToSeat(s, from)
}

// cirqToSeat : il entre sous le chapiteau et va s'asseoir.
func (p *Place) cirqToSeat(s *CirqSpec, from V) {
	s.path = append([]V{{from.X, CirqQueueY - 20}, {CirqDoorX, CirqQueueY - 20}}, p.cirqSeatPath(s.Seat)...)
	s.State, s.next = csSeat, csSeat
}

// cirqTruck : le camion du cirque achète en ville les costumes, le maquillage, les accessoires et les friandises.
func (p *Place) cirqTruck(dt float64) {
	c := p.Cirq
	if c.Truck > 0 {
		c.Truck -= dt
	}
	c.TruckT -= dt
	if c.TruckT > 0 {
		return
	}
	c.TruckT = CirqTruckT / (1 + 3*p.ptsF("pts_livr_vit"))
	if p.robbed() || p.Burning() {
		return
	}
	capa := AnimTruckCap(p.g.Levels[p.key("camion")])
	got := false
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		switch s.Kind {
		case Pallet:
			for n := 0; n < capa && s.Pile < s.PileMax; n++ {
				if !p.airBuy(s.Item) {
					break
				}
				s.Pile++
				got = true
			}
		case Shelf:
			for n := 0; n < capa && s.Stock < s.StockMax; n++ {
				if !p.airBuy(s.Item) {
					break
				}
				s.Stock++
				got = true
			}
		}
	}
	if got {
		c.Truck = 6
	}
}

// ---------------------------------------------------------------- points d'école

func (p *Place) cirqPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x2 := func(n int) string { return pctVal(2 * n) }
	x3 := func(n int) string { return pctVal(3 * n) }
	add("pts_livr_vit", "ouvrier", "Mécaniciens", "Camion : vitesse", "Le camion du cirque fait sa tournée en ville plus vite (+3 % par point).", x3)
	add("pts_caisse", "ouvrier", "Caisses", "Billetterie", "Les caissières vendent les billets plus vite (+2 % par point).", x2)
	add("pts_vente", "ouvrier", "Stands", "Vendeurs", "Les vendeurs servent les friandises plus vite (+2 % par point).", x2)
	add("pts_patience", "marketing", "Spectateurs", "Patience", "Les spectateurs attendent plus longtemps au guichet (+1 % par point).", pctVal)
	add("pts_fidele", "marketing", "Spectateurs fidèles", "Absences", "Tes gains pendant ton absence augmentent (+1 % par point, moyenne de tes lieux).", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les billets et les friandises rapportent plus (+1 % par point).", pctVal)
}

// ---------------------------------------------------------------- captures, tests

// CirqShowcase : un cirque tout équipé (captures, tests) ; n = 2 : tout juste acheté ; n ≥ 3 : en pleine séance. Les lieux qui le fournissent
// sont achetés et équipés de ce qu'il faut.
func (g *Game) CirqShowcase(n int) {
	p := g.Place("cirque")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, id := range []string{"mode", "parfumerie", "bricolage", "palais"} {
		g.Place(id).Owned = true
	}
	for _, src := range cirqSource {
		id, st, _ := strings.Cut(src, ":")
		g.Place(id).UnlockNow(st)
	}
	for _, tt := range CirqTreats {
		id, st, _ := strings.Cut(tt.Need, ":")
		g.Place(id).UnlockNow(st)
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		if u.Max > 0 && u.Max < 50 {
			g.Levels[u.Key] = u.Max
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
		if s.Kind == Shelf {
			s.Stock = s.StockMax
		}
	}
	p.syncStaff()
	secs := 60
	if n >= 3 { // (3, 4… : en pleine séance, un peu plus loin à chaque fois)
		secs = 100 + 30*(n-3)
	}
	for i := 0; i < 30*secs; i++ {
		p.step(1.0/30, false)
	}
}

// cirqBibRates : les points d'école que la bibliothèque écrit en une heure, par sorte (ses tables, leurs genres).
func (g *Game) cirqBibRates() map[string]float64 {
	out := map[string]float64{}
	for n := 1; n <= BibTableN; n++ {
		i := g.BibGenreAt(n)
		if i < 0 || !g.BibWrites(n) || !g.BibHasShelf(i) {
			continue
		}
		out[BibGenres[i].Pts] += 3600 / BibTime(i, g.BibTableAuthors(n)) * float64(BibGenres[i].Gain)
	}
	return out
}

// upgrade : l'amélioration de cette clé (nil : aucune).
func (p *Place) upgrade(key string) *Upgrade {
	for _, u := range p.ups {
		if u.Key == key {
			return u
		}
	}
	return nil
}
