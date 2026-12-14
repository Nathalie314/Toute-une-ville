package sim

import (
	"math"
	"math/rand"
	"ville/tr"
)

// LE RESTAURANT JAPONAIS (13/12) : ni entrée ni dessert, ni serveur ni commis. Les chefs (un par plat)
// vont chercher eux-mêmes leurs ingrédients à la réserve (le riz cuit : à la sortie du cuiseur, branché
// sur la palette de riz) et posent leur plat sur le tapis roulant, qui fait le tour de la cuisine et
// plonge dans la salle en cinq comptoirs (des « doigts »), bordés de tabourets.
//
// Un client prend autant de plats que la réputation a d'étoiles (1 à 5). En entrant, il range tous les
// plats proposés dans un ordre de préférence tiré au hasard ; il attend les premiers de sa liste et prend
// au passage celui qui arrive (sa jauge de bonheur monte). S'il attend trop, il oublie sa préférence et
// passe à la suivante de la liste (un plat de repli : la jauge baisse). Il boit un saké s'il en passe un
// (en plus de ses plats) et une tasse de thé vert (la théière, 14/12), puis paie à la caisse de la sortie (la caissière, ou le joueur). Sa jauge fait
// monter ou baisser la réputation, qui fixe aussi le nombre de clients : 5 + 5 × étoiles (30 au plus).

// JapDishDef : un plat (ce que le chef va chercher pour le faire).
type JapDishDef struct {
	Name string
	In   []Item
}

// JapDishes : les quinze plats, dans l'ordre où l'on embauche leurs chefs.
var JapDishes = []JapDishDef{
	{"Sashimi de saumon", []Item{Saumon}},
	{"Sashimi de thon", []Item{Thon}},
	{"Brochette de poulet", []Item{CuissePoulet}},
	{"Sushi de saumon", []Item{RizCuit, Saumon}},
	{"Sushi de thon", []Item{RizCuit, Thon}},
	{"Sushi de gambas", []Item{RizCuit, Gambas}},
	{"Brochette de bœuf", []Item{Steak, Fromage}},
	{"Canard laqué", []Item{Magret, Miel}},
	{"Maki saumon-avocat", []Item{RizCuit, Avocat, Saumon, Nori}},
	{"Maki saumon-concombre", []Item{RizCuit, Concombre, Saumon, Nori}},
	{"Maki thon-avocat", []Item{RizCuit, Avocat, Thon, Nori}},
	{"Maki thon-concombre", []Item{RizCuit, Concombre, Thon, Nori}},
	{"Nems au porc", []Item{RizCuit, Oeuf, Carotte, Jambon, Chou}},
	{"Nems aux gambas", []Item{RizCuit, Oeuf, Carotte, Gambas, Chou}},
	{"Nems au poulet", []Item{RizCuit, Oeuf, Carotte, CuissePoulet, Chou}},
}

// JapPallets : les palettes de la réserve (de gauche à droite ; le riz d'abord, à côté du cuiseur).
var JapPallets = []Item{Riz, Saumon, Thon, Gambas, CuissePoulet, Steak, Fromage, Magret, Miel, Avocat, Concombre, Nori, Oeuf, Carotte, Jambon, Chou, The}

// JapDish : le produit du plat n° k.
func JapDish(k int) Item { return JapDish0 + Item(k) }

// JapDishK : le n° du plat (-1 : ce n'est pas un plat du restaurant japonais).
func JapDishK(it Item) int {
	if it >= JapDish0 && it < JapDish0+Item(len(JapDishes)) {
		return int(it - JapDish0)
	}
	return -1
}

func init() {
	Items[RizCuit] = ItemInfo{"Riz cuit", 60}
	Items[Sake] = ItemInfo{"Saké", 5e6}
	Items[TheVert] = ItemInfo{"Thé vert", 6e6}
	for k, d := range JapDishes {
		Items[JapDish(k)] = ItemInfo{d.Name, niceRound(1.2e7 * math.Pow(1.13, float64(k)))}
	}
}

// ---------------------------------------------------------------- géométrie

const (
	JapW      = 3800.0
	JapX0     = 100.0  // le mur de gauche
	JapTop    = -800.0 // le mur du haut (la cuisine)
	JapMid    = 0.0    // le mur entre la cuisine et la salle (les comptoirs le traversent)
	JapBot    = 1450.0 // le mur du bas (la porte)
	JapDoorX  = 1650.0
	JapCorrY  = -580.0 // le couloir des chefs, sous la réserve
	JapCookY  = -472.0 // la place des chefs (derrière leur plan de travail ; 13/12 : écartés du tapis, on y lit leur plat)
	JapBenchY = -460.0
	JapRoadY  = -1010.0 // (13/12) la route des livraisons, au nord, au-dessus de la cuisine
	JapRetY   = -300.0  // le tapis, côté cuisine (les chefs y posent leurs plats)
	JapTopY   = -150.0  // le tapis, d'où partent les comptoirs
	JapBeltL  = 380.0
	JapBeltR  = 3420.0
	JapFingY  = 560.0 // le bas des comptoirs
	JapAisleY = 760.0 // l'allée sous les comptoirs
	JapRegY   = 1150.0
	JapSlot   = 80.0 // un plat tous les 80 pixels sur le tapis
	JapFinger = 5    // comptoirs
	JapStoolN = 30   // tabourets (6 au départ, +1 par niveau : 13/12, un par un)
	JapLaps   = 3.0  // tours de tapis avant qu'un plat ne soit jeté
	JapForget = 30.0 // secondes sans plat avant d'oublier une préférence
	JapEatT   = 5.0  // un plat se mange en 5 secondes
	JapPayT   = 3.0
	JapPayMax = 120.0 // attente à la caisse avant de partir fâché (sans payer)
)

// JapFingerX : le milieu du comptoir n° i.
func JapFingerX(i int) float64 { return 800 + float64(i)*550 }

// JapPallet : la palette n° j de la réserve ; JapTakeAt : où le chef se sert.
func JapPallet(j int) Rect { return Rect{560 + float64(j)*170, -760, 150, 110} }
func JapTakeAt(j int) V    { return V{635 + float64(j)*170, -615} }

// JapCookerBody : le cuiseur à riz (à gauche de la palette de riz) ; JapCookerAt : sa sortie.
func JapCookerBody() Rect { return Rect{340, -760, 190, 110} }
func JapCookerAt() V      { return V{435, -615} }

// JapDistBody : le distilleur à saké (contre le tapis, à gauche) ; il pose ses bouteilles en JapDistOut.
func JapDistBody() Rect { return Rect{140, -320, 200, 150} }
func JapDistOut() V     { return V{JapBeltL, -225} }

// JapTeaBody : la théière (14/12 : contre le tapis, à droite, en face du distilleur) ; ses tasses en JapTeaOut.
func JapTeaBody() Rect { return Rect{JapBeltR + 40, -320, 200, 150} }
func JapTeaOut() V     { return V{JapBeltR, -225} }

// JapBenchX : le plan de travail du chef n° k ; JapBenchBody, JapCookAt.
func JapBenchX(k int) float64 { return 500 + float64(k)*200 }
func JapBenchBody(k int) Rect { return Rect{JapBenchX(k) - 80, JapBenchY, 160, 60} }
func JapCookAt(k int) V       { return V{JapBenchX(k), JapCookY} }

// JapStool : le tabouret n° i (comptoir i/6, à gauche puis à droite, trois de chaque côté) ; JapStoolSide :
// -1 à gauche du comptoir, +1 à droite.
func JapStool(i int) V {
	f, s, j := i/6, (i%6)/3, i%3
	return V{JapFingerX(f) + float64(2*s-1)*115, 150 + float64(j)*140}
}
func JapStoolSide(i int) float64 { return float64(2*((i%6)/3) - 1) }

// JapStoolAisle : l'allée d'où l'on rejoint le tabouret (entre deux comptoirs).
func JapStoolAisle(i int) float64 { return JapFingerX(i/6) + JapStoolSide(i)*275 }

// JapRegBody : la caisse ; JapRegFront : le client qui paie ; JapRegZone : la case du joueur (derrière).
func JapRegBody() Rect { return Rect{1900, JapRegY, 260, 70} }
func JapRegFront() V   { return V{2030, JapRegY + 130} }
func JapRegZone() Rect { return Rect{1960, JapRegY - 120, 140, 110} }
func JapQueueAt(i int) V {
	if i < 14 {
		return V{2030 + float64(i)*65, JapRegY + 130}
	}
	return V{2030 + float64(i-14)*65, JapRegY + 210}
}

// la boucle du tapis (dans le sens de la marche) et ses longueurs cumulées
var japLoop, japCum = func() ([]V, []float64) {
	pts := []V{{JapBeltL, JapTopY}}
	for i := 0; i < JapFinger; i++ {
		cx := JapFingerX(i)
		pts = append(pts, V{cx - 40, JapTopY}, V{cx - 40, JapFingY}, V{cx + 40, JapFingY}, V{cx + 40, JapTopY})
	}
	pts = append(pts, V{JapBeltR, JapTopY}, V{JapBeltR, JapRetY}, V{JapBeltL, JapRetY}, V{JapBeltL, JapTopY})
	cum := []float64{0}
	for i := 1; i < len(pts); i++ {
		cum = append(cum, cum[i-1]+pts[i].Sub(pts[i-1]).Len())
	}
	return pts, cum
}()

// JapLoop : les coins du tapis (le dernier = le premier).
func JapLoop() []V { return japLoop }

// JapBeltLen : la longueur du tapis.
func JapBeltLen() float64 { return japCum[len(japCum)-1] }

// JapBeltAt : le point du tapis à la distance s du départ.
func JapBeltAt(s float64) V {
	L := JapBeltLen()
	s = math.Mod(s, L)
	if s < 0 {
		s += L
	}
	for i := 1; i < len(japLoop); i++ {
		if s <= japCum[i] {
			a, b := japLoop[i-1], japLoop[i]
			t := (s - japCum[i-1]) / (japCum[i] - japCum[i-1])
			return a.Add(b.Sub(a).Mul(t))
		}
	}
	return japLoop[0]
}

// japBeltS : la distance (le long du tapis) du point du tapis le plus proche de q.
func japBeltS(q V) float64 {
	best, bs := math.Inf(1), 0.0
	for i := 1; i < len(japLoop); i++ {
		a, b := japLoop[i-1], japLoop[i]
		ab := b.Sub(a)
		l := ab.Len()
		t := math.Max(0, math.Min(1, (q.X-a.X)*ab.X+(q.Y-a.Y)*ab.Y/(l*l)))
		p := a.Add(ab.Mul(t))
		if d := q.Sub(p).Len(); d < best {
			best, bs = d, japCum[i-1]+t*l
		}
	}
	return bs
}

// la place, sur le tapis, de chaque tabouret, de chaque chef, du distilleur, de la théière
var japTeaS = japBeltS(JapTeaOut())
var japStoolS, japBenchS, japDistS = func() ([JapStoolN]float64, [15]float64, float64) {
	var st [JapStoolN]float64
	for i := range st {
		s := JapStool(i)
		st[i] = japBeltS(V{JapFingerX(i/6) + JapStoolSide(i)*40, s.Y})
	}
	var be [15]float64
	for k := range be {
		be[k] = japBeltS(V{JapBenchX(k), JapRetY})
	}
	return st, be, japBeltS(JapDistOut())
}()

// ---------------------------------------------------------------- l'état

// Japon : ce qui vit au restaurant japonais.
type Japon struct {
	Chefs   [15]*JapChef
	Clients []*JapClient
	Queue   []*JapClient // la file de la caisse
	Belt    []JapPlate   // les places du tapis
	Off     float64      // le chemin parcouru par le tapis
	spawnT  float64
	cookT   float64 // le cuiseur
	distT   float64 // le distilleur
	teaT    float64 // la théière
}

// JapPlate : une place du tapis (Has : un plat, ou un saké, y est posé).
type JapPlate struct {
	It  Item
	Has bool
	Run float64 // le chemin qu'il a fait (jeté au bout de trois tours)
}

// JapChef : le chef d'un plat (il vient avec son plan de travail).
type JapChef struct {
	A     *Agent
	K     int
	State int // 0 attend, 1 va chercher ses ingrédients, 2 revient, 3 cuisine, 4 attend une place libre sur le tapis
	T     float64
	path  []V
	stops []V
	items []Item
}

// Cooking : il cuisine (dessin) ; Prog : avancement.
func (c *JapChef) Cooking() bool { return c.State == 3 }
func (c *JapChef) Prog(p *Place) float64 {
	if c.State != 3 {
		return 0
	}
	return math.Min(1, c.T/p.JapCookT(c.K))
}

// états d'un client
const (
	jcCar   = iota // dans la voiture
	jcWalk         // vers son tabouret
	jcSeat         // au comptoir
	jcToPay        // vers la caisse
	jcQueue        // dans la file de la caisse
	jcLeave        // repart
	jcGone
)

// JapClient : un client.
type JapClient struct {
	Pos, Face V
	WalkT     float64
	Moving    bool
	Look      int
	Woman     bool
	State     int
	N, Ate    int     // plats à manger, plats mangés
	Happy     float64 // la jauge de bonheur (0 à 1)
	Bill      float64
	Sake      bool    // il a bu son saké
	Tea       bool    // il a bu son thé
	Eating    Item    // le plat qu'il mange
	EatT      float64 // ce qu'il reste à manger
	Angry     bool
	Stool     int
	prefs     []Item // sa liste de préférences (ce qu'il n'a pas encore mangé ni oublié)
	orig      map[Item]int
	wait      float64
	payT      float64
	path      []V
	veh       *Vehicle
}

// InQueue : dans la file de la caisse.
func (c *JapClient) InQueue() bool { return c.State == jcQueue }

// Visible : dehors, hors de sa voiture.
func (c *JapClient) Visible() bool { return c.State != jcCar && c.State != jcGone }

// Seated : assis au comptoir.
func (c *JapClient) Seated() bool { return c.State == jcSeat && len(c.path) == 0 }

// Wants : les plats qu'il attend (les premiers de sa liste, autant qu'il lui en reste à manger).
func (c *JapClient) Wants() []Item {
	n := min(c.N-c.Ate, len(c.prefs))
	if n <= 0 {
		return nil
	}
	return c.prefs[:n]
}

// Patience : avant d'oublier sa préférence (1 → 0) ; à la caisse, avant de partir.
func (c *JapClient) Patience(p *Place) float64 {
	if c.State == jcQueue {
		return math.Max(0, 1-c.wait/JapPayMax)
	}
	return math.Max(0, 1-c.wait/p.JapForgetT())
}

// ---------------------------------------------------------------- construction

// coûts (avant le coefficient du lieu : la règle des paliers fixe le total)
const (
	japChefCost = 20000.0
	japCookCost = 150000.0
	japDistCost = 400000.0
	japTeaCost  = 1.6e6 // (14/12 : plus chère que tout le reste ; achetable dès le début, comme le distilleur)
)

// JapChefID : le déblocage du chef du plat n° k.
func JapChefID(k int) string { return "chef_" + itoa(k+1) }

// japOrder : l'ordre des déblocages (le cuiseur avant les sushis). Le distilleur et la théière, en tête,
// s'achètent dès le début (13/12 et 14/12, demandes) : ils n'ouvrent rien et rien ne les attend.
func japOrder() []string {
	ids := []string{"distillerie", "theiere"} // (14/12 : la théière aussi, dès le début, demande)
	for k := range JapDishes {
		if k == 3 {
			ids = append(ids, "cuiseur")
		}
		ids = append(ids, JapChefID(k))
	}
	return ids
}

func newJapon(g *Game) *Place {
	W := JapW
	p := &Place{ID: "japon", Name: "Le restaurant japonais", W: W, H: ParkH, Top: -1650, g: g, rng: rand.New(rand.NewSource(311)),
		Rep: 1, SellMult: 1}
	j := &Japon{}
	p.Jap = j
	p.Gate = V{JapDoorX, roadY + 40}
	p.SpawnL = V{-250, roadY + 40}
	p.SpawnR = V{W + 250, roadY + 40}
	p.Inside = V{JapDoorX, JapAisleY + 100}
	p.RestSpot = V{JapDoorX, JapAisleY}
	off := Rect{-1000, -1000, 0, 0}
	wall := func(id string, r Rect) {
		p.Stations = append(p.Stations, &Station{ID: "mur_" + id, Name: "Mur", Kind: Trash, Built: true, Body: r, Zone: off})
	}
	x1 := W - JapX0
	wall("gauche", Rect{JapX0 - 30, JapTop - 30, 30, JapBot - JapTop + 56})
	wall("droite", Rect{x1, JapTop - 30, 30, JapBot - JapTop + 56})
	wall("haut", Rect{JapX0 - 30, JapTop - 30, x1 - JapX0 + 60, 30})
	wall("bas", Rect{JapX0, JapBot, JapDoorX - 110 - JapX0, 26})
	wall("bas2", Rect{JapDoorX + 110, JapBot, x1 - JapDoorX - 110, 26})
	// le mur entre la cuisine et la salle : ouvert là où passent les comptoirs
	x := JapX0
	for i := 0; i < JapFinger; i++ {
		cx := JapFingerX(i)
		wall("milieu_"+itoa(i), Rect{x, JapMid, cx - 75 - x, 26})
		x = cx + 75
	}
	wall("milieu_fin", Rect{x, JapMid, x1 - x, 26})
	// la réserve
	for i, it := range JapPallets {
		p.Stations = append(p.Stations, &Station{ID: "reserve_" + itoa(int(it)), Name: Items[it].Name, Kind: Pallet, Item: it,
			Built: true, Body: JapPallet(i), Zone: off, PileMax: 40})
	}
	// les déblocages : les chefs (et leur plan de travail), le cuiseur, le distilleur, l'un après l'autre
	order := japOrder()
	req := func(i int) func() bool {
		free := func(id string) bool { return id == "distillerie" || id == "theiere" } // (achetables dès le début)
		if i == 0 || free(order[i]) || free(order[i-1]) {
			return nil
		}
		prev := order[i-1]
		return func() bool { return p.unlockDone(prev) }
	}
	for i, id := range order {
		switch id {
		case "cuiseur":
			p.Stations = append(p.Stations, &Station{ID: "cuiseur", Name: "Cuiseur à riz", Kind: Trash, Unlock: id, Body: JapCookerBody(), Zone: off, StockMax: 12})
			b := JapCookerBody()
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: "Cuiseur à riz", Cost: japCookCost, Zone: Rect{b.X, b.Y + 125, 190, 120}, Requires: req(i),
				Hint: "Branché sur la palette de riz, il cuit le riz tout le temps. Les chefs des sushis, des makis et des nems viennent chercher le riz cuit à sa sortie."})
		case "distillerie":
			p.Stations = append(p.Stations, &Station{ID: "distillerie", Name: "Distilleur à saké", Kind: Trash, Unlock: id, Body: JapDistBody(), Zone: off, StockMax: 4})
			b := JapDistBody()
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: "Distilleur à saké", Cost: japDistCost, Zone: Rect{b.X, b.Y + 170, 200, 120}, Requires: req(i),
				Hint: "Branché sur la palette de riz, il fait du saké tout le temps et le pose sur le tapis roulant. Chaque client en boit un s'il en passe un (en plus de ses plats)."})
		case "theiere":
			p.Stations = append(p.Stations, &Station{ID: "theiere", Name: "Théière", Kind: Trash, Unlock: id, Body: JapTeaBody(), Zone: off, StockMax: 6})
			b := JapTeaBody()
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: "Théière", Cost: japTeaCost, Zone: Rect{b.X, b.Y + 170, 200, 120}, Requires: req(i),
				Hint: "Branchée sur la palette de thé (de la ferme exotique), elle fait du thé vert tout le temps et pose les tasses sur le tapis roulant. Chaque client en boit une s'il en passe une (en plus de ses plats et de son saké)."})
		default:
			k := len(j.chefsBefore(order[:i]))
			it := JapDish(k)
			p.Stations = append(p.Stations, &Station{ID: "plan_" + itoa(k+1), Name: Items[it].Name, Kind: Trash, Unlock: id, Item: it, Body: JapBenchBody(k), Zone: off})
			p.Unlocks = append(p.Unlocks, &Unlock{ID: id, Name: Items[it].Name, Cost: japChefCost * math.Pow(1.35, float64(k)),
				Zone: Rect{JapBenchX(k) - 80, JapCookY - 95, 160, 120}, Requires: req(i), Secret: true,
				Hint: "Un chef et son plan de travail : il va chercher lui-même ses ingrédients à la réserve et pose son plat sur le tapis roulant."})
			j.Chefs[k] = &JapChef{K: k, A: &Agent{Kind: WorkerAgent, Pos: JapCookAt(k), Face: V{0, 1}, Look: 30000 + k*41}}
		}
	}
	// la caisse, la caisse des commandes
	reg := &Station{ID: "caisse", Name: "Caisse", Kind: Register, Built: true, Body: JapRegBody(), Zone: off}
	reg.Spot = V{2030, JapRegY - 40}
	p.Stations = append(p.Stations, reg)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	cmd.Body = Rect{1150, 1230, 180, 60}
	cmd.Zone = Rect{1140, 1302, 200, 96}
	p.Stations = append(p.Stations, cmd)
	// les améliorations
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{30000}, Desc: func(int) string { return "Elle encaisse les clients à ta place." }},
		{Key: k("tabourets"), Name: "Tabouret +1", Max: JapStoolN - 6, Base: 30000, Mult: 1.15, // (13/12 : un par un, plus cher)
			Desc: func(l int) string { return tr.F("{n} tabourets autour des comptoirs.", "n", itoa(JapStools(l))) }},
		{Key: k("entrepot"), Name: "Entrepôt", Max: 12, Base: 20000, Mult: 1.6, Desc: func(l int) string {
			return tr.F("Chaque palette de la réserve contient {n} produits.", "n", itoa(PalletMax(p.ID, l)))
		}},
	}
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{2190, JapRegY - 120, 130, 120}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "tabourets", Label: "Tabouret +1", Zone: Rect{230, 640, 140, 124}, Done: func(l int) string {
			return tr.F("{n} tabourets !", "n", itoa(JapStools(l)))
		}},
		&Spot{ID: "entrepot", Label: "Entrepôt", Done: func(l int) string {
			return tr.F("Entrepôt agrandi : {n} par palette !", "n", itoa(PalletMax(p.ID, l)))
		}})
	// le parking, sous la route
	p.parkHalf = W/2 - 60
	for x := 160.0; x <= W-160; x += 80 {
		if math.Abs(x-JapDoorX) < 90 {
			continue
		}
		p.Parks = append(p.Parks, &PSpot{Pos: V{x, ParkRow1}}, &PSpot{Pos: V{x, ParkRow2}})
	}
	p.setupYardH(W/2-1075+650, -1550)
	return p
}

// chefsBefore : les chefs dans cette liste de déblocages.
func (j *Japon) chefsBefore(ids []string) []string {
	var r []string
	for _, id := range ids {
		if id != "cuiseur" && id != "distillerie" && id != "theiere" {
			r = append(r, id)
		}
	}
	return r
}

// JapStools : les tabourets à ce niveau d'amélioration.
func JapStools(l int) int { return min(JapStoolN, 6+max(0, l)) }

// JapStoolsNow : les tabourets achetés.
func (p *Place) JapStoolsNow() int { return JapStools(p.g.Levels[p.key("tabourets")]) }

// JapHas : le chef du plat n° k est-il embauché ?
func (p *Place) JapHas(k int) bool { return p.unlockDone(JapChefID(k)) }

// JapDishesOn : les plats proposés (dont le chef est embauché).
func (p *Place) JapDishesOn() []Item {
	var r []Item
	for k := range JapDishes {
		if p.JapHas(k) {
			r = append(r, JapDish(k))
		}
	}
	return r
}

// JapStars : les étoiles de la réputation (1 à 5) : les plats de chaque client.
func (p *Place) JapStars() int { return max(1, min(5, int(math.Floor(p.Rep+1e-9)))) }

// JapMaxClients : 5 + 5 par étoile (30 au plus), sans dépasser les tabourets.
func (p *Place) JapMaxClients() int { return min(p.JapStoolsNow(), 5+5*p.JapStars()) }

// japPallet : la palette de ce produit.
func (p *Place) japPallet(it Item) *Station { return p.Station("reserve_" + itoa(int(it))) }

// japUses : un chef embauché (ou le cuiseur, le distilleur) se sert-il de ce produit ? (les camions)
func (p *Place) japUses(it Item) bool {
	if it == Riz {
		return p.unlockDone("cuiseur") || p.unlockDone("distillerie")
	}
	if it == The {
		return p.unlockDone("theiere")
	}
	for k, d := range JapDishes {
		if !p.JapHas(k) {
			continue
		}
		for _, in := range d.In {
			if in == it {
				return true
			}
		}
	}
	return false
}

// JapHot : les zones chaudes (incendies) : le cuiseur, le distilleur, les grillades (brochettes, canard,
// nems).
func (p *Place) JapHot() int {
	n := 0
	for _, id := range []string{"cuiseur", "distillerie", "theiere"} {
		if p.unlockDone(id) {
			n++
		}
	}
	for _, k := range []int{2, 6, 7, 12, 13, 14} {
		if p.JapHas(k) {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------- vitesses (points d'école)

func (p *Place) japWalk() float64      { return 200 * (1 + p.ptsF("pts_ent_vit")) }
func (p *Place) JapBeltSpeed() float64 { return 90 * (1 + p.ptsF("pts_mac_tapis")) }
func (p *Place) JapForgetT() float64   { return JapForget * (1 + p.ptsF("pts_patience")) }
func (p *Place) japPayT() float64      { return JapPayT / (1 + 2*p.ptsF("pts_caisse")) }
func (p *Place) japCookerT() float64   { return 3 / (1 + 3*p.ptsF("pts_mac_cuiseur")) }
func (p *Place) japDistT() float64     { return 10 / (1 + 3*p.ptsF("pts_mac_sake")) }
func (p *Place) japTeaT() float64      { return 4 / (1 + 3*p.ptsF("pts_mac_the")) }
func (p *Place) JapCookT(k int) float64 {
	return (5 + 2*float64(len(JapDishes[k].In))) / (1 + 3*p.ptsF("pts_chef_vit"))
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) stepJapon(dt float64, active bool) {
	g := p.g
	j := p.Jap
	stop := p.robbed() // (des voleurs, un incendie : tout s'arrête)
	n := int(math.Ceil(JapBeltLen() / JapSlot))
	if len(j.Belt) != n {
		j.Belt = make([]JapPlate, n)
	}
	if !stop {
		p.japBelt(dt)
		p.japMachines(dt)
		for _, c := range j.Chefs {
			if p.JapHas(c.K) {
				p.japChefStep(c, dt)
			} else if c.State != 0 { // (brûlé : il repart de rien)
				c.State, c.A.Carry, c.path, c.stops, c.items = 0, nil, nil, nil, nil
				c.A.Pos = JapCookAt(c.K)
			}
		}
		j.spawnT -= dt
		if j.spawnT <= 0 {
			j.spawnT = 2 + 3*p.rand()
			cnt := 0
			for _, c := range j.Clients {
				if c.State != jcGone {
					cnt++
				}
			}
			if cnt < p.JapMaxClients() && len(p.JapDishesOn()) > 0 {
				p.japSpawn()
			}
		}
	} else {
		for _, c := range j.Chefs {
			c.A.Moving = false
		}
	}
	for _, c := range j.Clients {
		p.japClientStep(c, dt)
	}
	alive := j.Clients[:0]
	for _, c := range j.Clients {
		if c.State != jcGone {
			alive = append(alive, c)
		}
	}
	j.Clients = alive
	p.stepVehicles(dt)
	if active && g.Player != nil {
		p.interact(g.Player, dt)
		p.japPlayer(g.Player)
	}
}

// JapPlateAt : la place n° i du tapis (sa position).
func (p *Place) JapPlateAt(i int) V { return JapBeltAt(p.Jap.Off + float64(i)*JapSlot) }

// japSlotNear : la place du tapis qui passe en s (à 20 pixels près ; -1 : aucune).
func (p *Place) japSlotNear(s float64) int {
	j := p.Jap
	L := JapBeltLen()
	n := len(j.Belt)
	d := math.Mod(s-j.Off, L)
	if d < 0 {
		d += L
	}
	i := int(math.Round(d/JapSlot)) % n
	ds := math.Abs(d - float64(i)*JapSlot)
	if i == 0 {
		ds = math.Min(ds, math.Abs(d-L))
	}
	if ds > 20 {
		return -1
	}
	return i
}

// japBelt : le tapis avance ; un plat qui a fait trois tours est jeté.
func (p *Place) japBelt(dt float64) {
	j := p.Jap
	v := p.JapBeltSpeed() * dt
	j.Off = math.Mod(j.Off+v, JapBeltLen())
	for i := range j.Belt {
		pl := &j.Belt[i]
		if !pl.Has {
			continue
		}
		pl.Run += v
		if pl.Run > JapLaps*JapBeltLen() {
			pl.Has = false
		}
	}
}

// japMachines : le cuiseur à riz et le distilleur, branchés sur la palette de riz.
func (p *Place) japMachines(dt float64) {
	j := p.Jap
	riz := p.japPallet(Riz)
	if ck := p.Station("cuiseur"); ck != nil && ck.Built {
		j.cookT += dt
		if j.cookT >= p.japCookerT() {
			j.cookT = 0
			if ck.Stock+2 <= ck.StockMax && riz.Pile > 0 {
				riz.Pile--
				ck.Stock += 2 // (un riz : deux portions de riz cuit)
			}
		}
	}
	if ds := p.Station("distillerie"); ds != nil && ds.Built {
		j.distT += dt
		if j.distT >= p.japDistT() {
			j.distT = 0
			if ds.Stock < ds.StockMax && riz.Pile > 0 {
				riz.Pile--
				ds.Stock++
			}
		}
		if ds.Stock > 0 && p.japOnBelt(Sake) < p.JapMaxClients() { // (13/12 : jamais plus que de clients possibles)
			if i := p.japSlotNear(japDistS); i >= 0 && !j.Belt[i].Has {
				j.Belt[i] = JapPlate{It: Sake, Has: true}
				ds.Stock--
				p.g.made(Sake)
			}
		}
	}
	if te := p.Station("theiere"); te != nil && te.Built { // (14/12) une boîte de thé : trois tasses
		th := p.japPallet(The)
		j.teaT += dt
		if j.teaT >= p.japTeaT() {
			j.teaT = 0
			if te.Stock+3 <= te.StockMax && th.Pile > 0 {
				th.Pile--
				te.Stock += 3
			}
		}
		thirsty := 0 // (jamais plus de tasses sur le tapis que de clients qui n'ont pas bu leur thé : les plats passent d'abord)
		for _, c := range j.Clients {
			if (c.State == jcWalk || c.State == jcSeat) && !c.Tea {
				thirsty++
			}
		}
		if te.Stock > 0 && p.japOnBelt(TheVert) < thirsty {
			if i := p.japSlotNear(japTeaS); i >= 0 && !j.Belt[i].Has {
				j.Belt[i] = JapPlate{It: TheVert, Has: true}
				te.Stock--
				p.g.made(TheVert)
			}
		}
	}
}

// japOnBelt : combien de ce plat sur le tapis.
func (p *Place) japOnBelt(it Item) int {
	n := 0
	for _, pl := range p.Jap.Belt {
		if pl.Has && pl.It == it {
			n++
		}
	}
	return n
}

// japFree : la part des places libres du tapis.
func (p *Place) japFree() float64 {
	n := 0
	for _, pl := range p.Jap.Belt {
		if !pl.Has {
			n++
		}
	}
	return float64(n) / float64(max(1, len(p.Jap.Belt)))
}

// JapWanted : combien de ce plat attendent les clients assis (et la commande en cours).
func (p *Place) JapWanted(it Item) int {
	n := 0
	for _, c := range p.Jap.Clients {
		if c.State == jcSeat {
			for _, w := range c.Wants() {
				if w == it {
					n++
					break
				}
			}
		}
	}
	if o := p.g.Order; o != nil && o.Place() == p.ID {
		n += o.Need(it)
		if pl := p.g.Player; pl != nil {
			n -= pl.count(it)
		}
	}
	return n
}

// japCanMake : la réserve (et le cuiseur) ont-ils de quoi faire le plat n° k ?
func (p *Place) japCanMake(k int) bool {
	need := map[Item]int{}
	for _, in := range JapDishes[k].In {
		need[in]++
	}
	for it, n := range need {
		if it == RizCuit {
			ck := p.Station("cuiseur")
			if ck == nil || !ck.Built || ck.Stock < n {
				return false
			}
			continue
		}
		if pal := p.japPallet(it); pal == nil || pal.Pile < n {
			return false
		}
	}
	return true
}

// japKRoute : un chemin dans la cuisine (par le couloir sous la réserve).
func japKRoute(from, to V) []V {
	if math.Abs(from.Y-JapCorrY) < 2 {
		return []V{{to.X, JapCorrY}, to}
	}
	return []V{{from.X, JapCorrY}, {to.X, JapCorrY}, to}
}

// japMove : un chef avance sur son chemin (vrai : arrivé).
func (p *Place) japMove(a *Agent, path *[]V, dt float64) bool {
	a.Moving = false
	for len(*path) > 0 {
		to := (*path)[0]
		v := to.Sub(a.Pos)
		if v.Len() < 2 {
			a.Pos = to
			*path = (*path)[1:]
			continue
		}
		step := p.japWalk() * dt
		if step >= v.Len() {
			a.Pos = to
			*path = (*path)[1:]
		} else {
			a.Pos = a.Pos.Add(v.Norm().Mul(step))
		}
		a.Face = v.Norm()
		a.Moving = true
		a.WalkT += dt
		return false
	}
	return true
}

func (p *Place) japChefStep(c *JapChef, dt float64) {
	k := c.K
	it := JapDish(k)
	switch c.State {
	case 0: // à sa place : faut-il cuisiner ? (ce qu'attendent les clients assis d'abord ; sinon, deux sur le tapis)
		if !p.japMove(c.A, &c.path, dt) {
			return
		}
		c.A.Face = V{0, 1}
		if p.japOnBelt(it) >= 2+max(0, p.JapWanted(it)) || p.japOnBelt(it) >= p.JapMaxClients() || // (13/12 : jamais plus que de clients possibles)
			p.japFree() < 0.2 || !p.japCanMake(k) {
			return
		}
		free := p.rand() < RentSave(p.g.Levels[p.key("pts_chef_rent")]) // (rentabilité : rien n'est pris)
		c.stops, c.items = nil, nil
		for _, in := range JapDishes[k].In {
			if in == RizCuit {
				if !free {
					p.Station("cuiseur").Stock--
				}
				c.stops = append(c.stops, JapCookerAt())
			} else {
				if !free {
					p.japPallet(in).Pile--
				}
				for i, pi := range JapPallets {
					if pi == in {
						c.stops = append(c.stops, JapTakeAt(i))
					}
				}
			}
			c.items = append(c.items, in)
		}
		c.A.Carry = nil
		c.State, c.path = 1, japKRoute(c.A.Pos, c.stops[0])
	case 1: // de palette en palette
		if !p.japMove(c.A, &c.path, dt) {
			return
		}
		c.A.Carry = append(c.A.Carry, c.items[0])
		c.stops, c.items = c.stops[1:], c.items[1:]
		if len(c.stops) > 0 {
			c.path = japKRoute(c.A.Pos, c.stops[0])
			return
		}
		c.State, c.path = 2, japKRoute(c.A.Pos, JapCookAt(k))
	case 2:
		if p.japMove(c.A, &c.path, dt) {
			c.State, c.T = 3, 0
			c.A.Face = V{0, 1}
		}
	case 3: // il cuisine
		c.T += dt
		if c.T >= p.JapCookT(k) {
			c.A.Carry = []Item{it}
			p.g.made(it)
			c.State = 4
		}
	case 4: // une place libre passe devant lui : il y pose son plat
		if i := p.japSlotNear(japBenchS[k]); i >= 0 && !p.Jap.Belt[i].Has {
			p.Jap.Belt[i] = JapPlate{It: it, Has: true}
			c.A.Carry, c.State = nil, 0
		}
	}
}

// ---------------------------------------------------------------- les clients

// japSpawn : une voiture arrive au parking.
func (p *Place) japSpawn() {
	var free []*PSpot
	for _, s := range p.Parks {
		if !s.used {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return
	}
	s := free[p.rng.Intn(len(free))]
	s.used = true
	look := p.rng.Intn(1 << 20)
	v := &Vehicle{Kind: VCar, Look: look, Rider: true, spot: s, speed: 300}
	entry := p.ParkEntry()
	if s.Pos.X > p.W/2 {
		entry = p.ParkExit()
	}
	if p.rng.Intn(2) == 0 {
		v.Pos, v.path = V{-250, laneE}, []V{{entry, laneE}}
	} else {
		v.Pos, v.path = V{p.W + 250, laneW}, []V{{entry, laneW}}
	}
	v.path = append(v.path, V{entry, ParkAisle}, V{s.Pos.X, ParkAisle}, s.Pos)
	v.Dir = v.path[0].Sub(v.Pos).Norm()
	p.Vehicles = append(p.Vehicles, v)
	c := &JapClient{Pos: s.Pos, Face: V{0, -1}, Look: look, Woman: look%3 != 0, State: jcCar, veh: v, Stool: -1, Happy: 0.5}
	p.Jap.Clients = append(p.Jap.Clients, c)
}

// japPrefs : sa liste de préférences : tous les plats proposés, dans un ordre tiré au hasard (répétée
// s'il y a moins de plats proposés que de plats à manger : il prendra deux fois la même chose).
func (p *Place) japPrefs(c *JapClient) {
	on := p.JapDishesOn()
	if len(on) == 0 {
		return
	}
	for len(c.prefs) < c.N-c.Ate+len(on) {
		perm := p.rng.Perm(len(on))
		for _, i := range perm {
			c.prefs = append(c.prefs, on[i])
		}
	}
}

func (c *JapClient) walk(dt float64) bool {
	c.Moving = false
	for len(c.path) > 0 {
		to := c.path[0]
		v := to.Sub(c.Pos)
		if v.Len() < 2 {
			c.Pos = to
			c.path = c.path[1:]
			continue
		}
		step := 150 * dt
		if step >= v.Len() {
			c.Pos = to
			c.path = c.path[1:]
		} else {
			c.Pos = c.Pos.Add(v.Norm().Mul(step))
		}
		c.Face = v.Norm()
		c.Moving = true
		c.WalkT += dt
		return false
	}
	return true
}

// japFreeStool : un tabouret libre (-1 : aucun).
func (p *Place) japFreeStool() int {
	used := map[int]bool{}
	for _, c := range p.Jap.Clients {
		if c.Stool >= 0 {
			used[c.Stool] = true
		}
	}
	var free []int
	for i := 0; i < p.JapStoolsNow(); i++ {
		if !used[i] {
			free = append(free, i)
		}
	}
	if len(free) == 0 {
		return -1
	}
	return free[p.rng.Intn(len(free))]
}

func (p *Place) japClientStep(c *JapClient, dt float64) {
	j := p.Jap
	switch c.State {
	case jcCar:
		if c.veh != nil && c.veh.State == 1 {
			c.Stool = p.japFreeStool()
			if c.Stool < 0 {
				c.State = jcLeave
				p.depart(c.veh)
				c.State = jcGone
				return
			}
			c.N = p.JapStars()
			c.orig = map[Item]int{}
			p.japPrefs(c)
			for _, it := range c.Wants() {
				c.orig[it]++
			}
			c.State = jcWalk
			s := c.veh.spot
			c.Pos = s.Pos
			st := JapStool(c.Stool)
			ax := JapStoolAisle(c.Stool)
			c.path = []V{{s.Pos.X, ParkAisle - 30}, {JapDoorX, ParkAisle - 30}, {JapDoorX, ParkTop - 20}, {JapDoorX, JapBot + 60}, {JapDoorX, JapBot - 80},
				{ax, JapAisleY}, {ax, st.Y}, st}
		}
	case jcWalk:
		if c.walk(dt) {
			c.State, c.wait = jcSeat, 0
			c.Face = V{-JapStoolSide(c.Stool), 0}
		}
	case jcSeat:
		if p.robbed() {
			return
		}
		if c.EatT > 0 {
			c.EatT -= dt
			if c.EatT <= 0 {
				c.Eating = 0
				if c.Ate >= c.N {
					p.japToPay(c)
					return
				}
			}
		}
		pick := func(it Item) bool { // un plat qui lui plaît passe devant lui ?
			i := p.japSlotNear(japStoolS[c.Stool])
			if i < 0 || !j.Belt[i].Has || j.Belt[i].It != it {
				return false
			}
			j.Belt[i].Has = false
			return true
		}
		if !c.Sake && p.japSlotNear(japStoolS[c.Stool]) >= 0 && pick(Sake) {
			c.Sake = true
			c.Bill += Items[Sake].Price
		}
		if !c.Tea && p.japSlotNear(japStoolS[c.Stool]) >= 0 && pick(TheVert) {
			c.Tea = true
			c.Bill += Items[TheVert].Price
		}
		if c.EatT > 0 {
			return
		}
		c.wait += dt
		for idx, it := range c.Wants() {
			if !pick(it) {
				continue
			}
			c.prefs = append(c.prefs[:idx], c.prefs[idx+1:]...)
			if c.orig[it] > 0 { // (un de ses plats préférés)
				c.orig[it]--
				c.Happy += 0.5 / float64(c.N)
			} else { // (un plat de repli)
				c.Happy -= 0.25 / float64(c.N)
			}
			c.Happy = math.Max(0, math.Min(1, c.Happy))
			c.Ate++
			c.Bill += Items[it].Price
			c.Eating, c.EatT, c.wait = it, JapEatT, 0
			return
		}
		if c.wait > p.JapForgetT() && len(c.prefs) > 0 { // il oublie sa préférence : la suivante de la liste
			c.prefs = c.prefs[1:]
			c.wait = 0
			p.japPrefs(c)
		}
	case jcToPay:
		if c.walk(dt) {
			c.State, c.wait = jcQueue, 0
			j.Queue = append(j.Queue, c)
		}
	case jcQueue:
		qi := 0
		for i, q := range j.Queue {
			if q == c {
				qi = i
			}
		}
		to := JapQueueAt(qi)
		if c.Pos.Sub(to).Len() > 2 {
			c.path = []V{to}
		}
		c.walk(dt)
		if p.robbed() {
			return
		}
		c.wait += dt
		if qi == 0 && len(c.path) == 0 && p.japCashier() {
			c.payT += dt
			if c.payT >= p.japPayT() {
				p.g.earn(c.Bill*p.g.priceMult(p)*p.SellMult, c.Pos.Add(V{Y: -80}), p.ID)
				p.Served++
				p.reputation((c.Happy - 0.5) * 0.3)
				p.japLeave(c)
			}
			return
		}
		if c.wait > JapPayMax { // personne à la caisse : il s'en va, fâché, sans payer
			c.Angry = true
			p.reputation(-0.25)
			p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
			p.japLeave(c)
		}
	case jcLeave:
		if c.walk(dt) {
			c.State = jcGone
			if c.veh != nil {
				p.depart(c.veh)
			}
		}
	}
}

// japCashier : quelqu'un encaisse (la caissière, ou le joueur derrière la caisse).
func (p *Place) japCashier() bool {
	if p.g.Levels[p.key("caissiere")] > 0 {
		return true
	}
	pl := p.g.Player
	return pl != nil && p.g.Cur == p && JapRegZone().Has(pl.Pos)
}

// JapCashierHired : la caissière est-elle embauchée ?
func (p *Place) JapCashierHired() bool { return p.g.Levels[p.key("caissiere")] > 0 }

// japToPay : il a fini : il quitte son tabouret pour la caisse.
func (p *Place) japToPay(c *JapClient) {
	st := JapStool(c.Stool)
	ax := JapStoolAisle(c.Stool)
	c.Stool = -1
	c.State = jcToPay
	c.path = []V{{ax, st.Y}, {ax, JapAisleY}, JapQueueAt(len(p.Jap.Queue))}
}

// japLeave : il repart vers sa voiture.
func (p *Place) japLeave(c *JapClient) {
	j := p.Jap
	q := j.Queue[:0]
	for _, o := range j.Queue {
		if o != c {
			q = append(q, o)
		}
	}
	j.Queue = q
	var path []V
	if c.Stool >= 0 { // (encore au comptoir : il en sort par son allée)
		st := JapStool(c.Stool)
		ax := JapStoolAisle(c.Stool)
		path = append(path, V{ax, st.Y}, V{ax, JapAisleY})
		c.Stool = -1
	}
	if c.State == jcCar || c.State == jcGone {
		return
	}
	c.State = jcLeave
	c.Eating, c.EatT = 0, 0
	path = append(path, V{JapDoorX, JapBot - 80}, V{JapDoorX, JapBot + 60}, V{JapDoorX, ParkTop - 20})
	if c.veh != nil {
		s := c.veh.spot
		path = append(path, V{JapDoorX, ParkAisle - 30}, V{s.Pos.X, ParkAisle - 30}, s.Pos)
	}
	c.path = path
}

// japFlee : des voleurs, un incendie : les clients s'en vont sans payer (sans toucher à la réputation).
func (p *Place) japFlee() {
	for _, c := range p.Jap.Clients {
		if c.State != jcLeave && c.State != jcGone && c.State != jcCar {
			c.Bill = 0
			p.japLeave(c)
		}
	}
	p.Jap.Queue = nil
}

// japBurn : l'incendie éteint : le tapis est vide, les chefs repartent de rien.
func (p *Place) japBurn() {
	j := p.Jap
	for i := range j.Belt {
		j.Belt[i].Has = false
	}
	for _, c := range j.Chefs {
		c.State, c.A.Carry, c.path, c.stops, c.items, c.T = 0, nil, nil, nil, nil, 0
		c.A.Pos = JapCookAt(c.K)
	}
}

// japPlayer : le joueur prend au passage, sur le tapis, les plats que demande la commande en cours.
func (p *Place) japPlayer(a *Agent) {
	o := p.g.Order
	if o == nil || o.Place() != p.ID || len(a.Carry) >= p.carryCap(a) {
		return
	}
	j := p.Jap
	for i := range j.Belt {
		pl := &j.Belt[i]
		if !pl.Has || o.Need(pl.It) <= a.count(pl.It) {
			continue
		}
		if p.JapPlateAt(i).Sub(a.Pos).Len() < 70 {
			a.Carry = append(a.Carry, pl.It)
			pl.Has = false
			p.g.emit(Event{Kind: EvTake, Pos: a.Pos, It: pl.It})
			return
		}
	}
}

// japSpotVisible : une case tant qu'il reste à acheter.
func (p *Place) japSpotVisible(sp *Spot) bool {
	u := p.SpotUpgrade(sp)
	return u != nil && p.g.Levels[u.Key] < u.Max
}

// japPointKinds : au primaire, les chefs, le tapis, les machines, la caisse ; au collège, la rentabilité, la
// patience, les cadeaux ; au lycée, les gains, les commandes (et l'assurance incendie).
func (p *Place) japPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	x3 := func(n int) string { return pctVal(3 * n) }
	add("pts_ent_vit", "ouvrier", "Chefs", "Vitesse de marche", "Les chefs vont plus vite chercher leurs ingrédients (+1 % par point).", pctVal)
	add("pts_chef_vit", "ouvrier", "Chefs", "Cuisine", "Les chefs cuisinent plus vite (+3 % par point ; ils consomment autant).", x3)
	add("pts_mac_tapis", "ouvrier", "Tapis roulant", "Vitesse", "Le tapis roulant tourne plus vite (+1 % par point).", pctVal)
	add("pts_mac_cuiseur", "ouvrier", "Cuiseur à riz", "Vitesse", "Le riz cuit plus vite (+3 % par point).", x3)
	add("pts_mac_sake", "ouvrier", "Distilleur", "Vitesse", "Le saké se fait plus vite (+3 % par point).", x3)
	add("pts_mac_the", "ouvrier", "Théière", "Vitesse", "Le thé vert se fait plus vite (+3 % par point).", x3)
	add("pts_caisse", "ouvrier", "Caisse", "Encaissement", "On encaisse plus vite à la caisse (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	add("pts_chef_rent", "marketing", "Chefs", "Rentabilité", "Chaque plat peut être gratuit : rien n'est pris à la réserve.", rentVal)
	add("pts_patience", "marketing", "Clients", "Patience", "Les clients attendent plus longtemps leurs plats préférés avant de les oublier (+1 % par point).", pctVal)
	add("pts_reclame", "marketing", "Réclame", "Cadeaux", "Les cadeaux des commandes du restaurant durent plus longtemps (+1 % par point) et les cadeaux spéciaux viennent plus souvent.", pctVal)
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les repas rapportent plus (+1 % par point).", pctVal)
	add("pts_logist", "comptable", "Logistique", "Commandes", "Plus de temps pour livrer les commandes (+1 % par point).", pctVal)
}

// japOrder : un particulier commande deux ou trois plats proposés (nil : moins de deux plats).
func (g *Game) japOrder() *Order {
	p := g.Place("japon")
	its := p.JapDishesOn()
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("japon"), At: "japon", Left: orderTime, Total: orderTime, Fast: 60}
	k := 2
	if len(its) >= 4 && g.rng.Float64() < 0.4 {
		k = 3
	}
	used := map[Item]bool{}
	value := 0.0
	for len(o.Lines) < k {
		it := its[g.rng.Intn(len(its))]
		if used[it] {
			continue
		}
		used[it] = true
		n := 2 + g.rng.Intn(4)
		o.Lines = append(o.Lines, OrderLine{It: it, N: n})
		value += Items[it].Price * float64(n)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// JapShowcase : (captures) un restaurant tout équipé et sa réserve pleine (mode 2 : tout juste acheté).
func (g *Game) JapShowcase(mode int) {
	p := g.Place("japon")
	p.Owned = true
	if mode == 2 {
		return
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	p.Rep = 4.5
	g.syncPallets()
	for i := 0; i < 30*120; i++ {
		for _, st := range p.Stations {
			if st.Kind == Pallet {
				st.Pile = st.PileMax
			}
		}
		p.step(1.0/30, false)
	}
}
