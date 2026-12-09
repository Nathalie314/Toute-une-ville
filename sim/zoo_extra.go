package sim

import (
	"math"

	"ville/tr"
)

// Le zoo, étape 3 : les stands des coins, les bâtiments uniques et les commandes du zoo.
//
// Les stands des coins (crêpes, pizzas, glaces, pâtisseries) : un à chaque coin du grand tour,
// plus chers que la zone de restauration, mais tout près des visiteurs qui passent. Ils ont
// toujours à manger (« par miracle » : ni palette ni employé) ; le visiteur y achète et repart en
// mangeant, sans s'asseoir. Une commande du zoo ratée ferme le stand correspondant 5 minutes.
//
// Les bâtiments uniques (au centre, de part et d'autre de l'avenue) : chers, achetés l'un après
// l'autre, ils attirent chacun 10 visiteurs de plus ; les visiteurs y entrent un moment.
//
// Les commandes du zoo (il n'en reçoit pas : il en passe ailleurs) : la nourriture des animaux
// (foin, carcasses, sardines : la jauge de bonheur de ce régime monte) ou celle des visiteurs
// (un autocar de visiteurs arrive ; deux en livraison express).

// ---------------------------------------------------------------- les stands des coins

// ZooCorner : un stand d'un coin du grand tour.
type ZooCorner struct {
	K      int
	ID     string // zcoin_crepes…
	Name   string
	St     *Station
	Buy    V       // où se tient le visiteur qui achète (sur l'allée)
	Top    bool    // au-dessus de l'allée du haut (comptoir en bas) ; sinon sous l'allée du bas
	Closed float64 // fermé encore… (secondes : commande ratée)
	Sold   float64 // depuis la dernière vente (dessin)
	Src    string  // le lieu dont viennent ses produits (commandes)
}

// ZooCornerDefs : les quatre stands des coins (en haut à gauche, en haut à droite, en bas à
// gauche, en bas à droite).
var ZooCornerDefs = []struct {
	ID, Name, Src string
	X             float64
	Top           bool
}{
	{"crepes", "Stand de crêpes", "creperie", zooGapX(0), true},
	{"pizzas", "Stand de pizzas", "pizzeria", zooGapX(4), true},
	{"glaces", "Stand de glaces", "glacier", zooGapX(0), false},
	{"patisseries", "Stand de pâtisseries", "patisserie", zooGapX(4), false},
}

// zooCornerItems : ce que vend un stand des coins (le visiteur en prend un au hasard).
func zooCornerItems(k int) []Item {
	switch k {
	case 0:
		return []Item{CrepeNature}
	case 1:
		return Pizzas
	case 2:
		return IceSold
	}
	return PatisserieSold
}

// ZooCornerClose : fermeture d'un stand après une commande ratée.
const ZooCornerClose = 300.0

func (p *Place) newZooCorners() {
	z := p.Zoo
	cost := 1500000.0
	for k, d := range ZooCornerDefs {
		c := &ZooCorner{K: k, ID: "zcoin_" + d.ID, Name: d.Name, Top: d.Top, Src: d.Src, Sold: 99}
		st := &Station{ID: c.ID, Name: d.Name, Kind: Trash, Unlock: c.ID}
		if d.Top { // (entre deux enclos du haut, au-dessus de l'allée)
			st.Body = Rect{d.X - 160, ZooPathT - 250, 320, 210}
			c.Buy = V{d.X, ZooPathT + 80}
		} else { // (sous l'allée du bas)
			st.Body = Rect{d.X - 160, ZooPathB + ZooPathW + 40, 320, 210}
			c.Buy = V{d.X, ZooPathB + ZooPathW - 80}
		}
		st.Zone = Rect{-9000, -9000, 0, 0}
		c.St = st
		p.Stations = append(p.Stations, st)
		p.Unlocks = append(p.Unlocks, &Unlock{ID: c.ID, Name: d.Name, Cost: math.Round(cost), Zone: Rect{st.Body.X, st.Body.Y, st.Body.W, st.Body.H},
			Hint: "Un stand au coin du grand tour : les visiteurs qui passent y achètent sans traverser le zoo, et repartent en mangeant. Il a toujours à manger."})
		cost *= 1.6
		z.Corners = append(z.Corners, c)
	}
}

// Open : le stand est acheté et pas fermé.
func (c *ZooCorner) Open() bool { return c.St.Built && c.Closed <= 0 }

// ZooCornerPrice : le prix d'un article d'un stand des coins (plus cher : ×1,5).
func (p *Place) ZooCornerPrice(it Item) float64 { return math.Round(p.ZooFoodPrice(it) * 1.5) }

// ---------------------------------------------------------------- les bâtiments uniques

// ZooBuilds : les bâtiments uniques, par prix croissant (on les achète dans l'ordre qu'on veut) :
// les six de la conceptrice, puis les six qu'elle a choisis parmi les propositions.
var ZooBuilds = []struct{ ID, Name string }{
	{"grotte", "Grotte aux chauves-souris"},
	{"insectarium", "Insectarium"},
	{"fossiles", "Musée des fossiles"},
	{"voliere", "Volière"},
	{"tortues", "Parc aux tortues"},
	{"requins", "Tunnel aux requins"},
	{"vivarium", "Vivarium des reptiles"},
	{"papillons", "Serre aux papillons"},
	{"pandas", "Bambouseraie des pandas"},
	{"nocturama", "Nocturama"},
	{"ferme", "Ferme pédagogique"},
	{"otaries", "Bassin des otaries"},
}

// ZooBuildVisitors : visiteurs de plus par bâtiment unique.
const ZooBuildVisitors = 10

// zooBuildInside : temps passé dans un bâtiment unique.
const zooBuildInside = 8.0

// zooGapX : le milieu de l'espace n° i entre deux enclos du haut (0 à 4).
func zooGapX(i int) float64 { return 200 + 2600 + float64(i)*ZooTopStep + (ZooTopStep-2600)/2 }

// Les bâtiments uniques, dispersés le long du trajet des visiteurs (8/12, demande : avant, tous au
// centre) : sous l'allée du bas, de part et d'autre de l'entrée ; dans les bandes le long des
// allées de côté (trois de chaque côté) ; entre les enclos du haut. La place du centre est retirée. Side : où est l'allée
// (la porte) : 'L' à gauche, 'R' à droite, 'U' au-dessus, 'D' en dessous.
type zooSlot struct {
	C    V // le centre du bâtiment
	Side byte
}

const (
	zooBuildW, zooBuildH = 620.0, 380.0
	zooBotSlotY          = ZooPathB + ZooPathW + 120 + zooBuildH/2 // (sous l'allée du bas)
	zooTopSlotY          = ZooPathT - 80 - zooBuildH/2             // (au-dessus de l'allée du haut)
	// les bandes de côté (entre le grand tour et les zones de restauration), un jardin au-dessus
	// du passage, un au-dessous
	zooSideL0, zooSideL1 = ZooRingL + ZooPathW + 280, ZooFoodLX - 60
	zooSideR0, zooSideR1 = ZooFoodRX + ZooFoodW + 60, ZooRingR - 280
	zooSideLX            = (zooSideL0 + zooSideL1) / 2
	zooSideRX            = (zooSideR0 + zooSideR1) / 2
	zooSideHiY0          = ZooPathT + ZooPathW + 140 // (le jardin du haut)
	zooSideHiY1          = ZooPassY - 140
	zooSideLoY0          = ZooPassY + ZooPathW + 60 // (celui du bas)
	zooSideLoY1          = ZooPathB - 60
	zooBotY0             = ZooPathB + ZooPathW + 60 // (les jardins sous l'allée du bas)
	zooBotY1             = roadY - 120
	zooBotW              = 1800.0
)

// zooSlots : les places, dans l'ordre des bâtiments (les premiers, les moins chers, près de
// l'entrée). Le 8/12, chacun reçoit son jardin à thème (ZooBuildZone) : deux par côté au lieu de
// trois, trois entre les enclos du haut, et un tout en bas à droite.
var zooSlots = []zooSlot{
	{V{ZooAvX - 2900, zooBotSlotY}, 'U'},                 // grotte
	{V{ZooAvX + 2900, zooBotSlotY}, 'U'},                 // insectarium
	{V{zooSideLX, (zooSideLoY0 + zooSideLoY1) / 2}, 'L'}, // fossiles
	{V{zooSideRX, (zooSideLoY0 + zooSideLoY1) / 2}, 'R'}, // volière
	{V{zooSideLX, (zooSideHiY0 + zooSideHiY1) / 2}, 'L'}, // tortues
	{V{zooSideRX, (zooSideHiY0 + zooSideHiY1) / 2}, 'R'}, // requins
	{V{zooGapX(1), zooTopSlotY}, 'D'},                    // vivarium
	{V{zooGapX(3), zooTopSlotY}, 'D'},                    // papillons
	{V{zooGapX(2), zooTopSlotY}, 'D'},                    // pandas
	{V{ZooAvX - 5000, zooBotSlotY}, 'U'},                 // nocturama
	{V{ZooAvX + 5000, zooBotSlotY}, 'U'},                 // ferme
	{V{ZooW - 200 - zooBotW/2 - 300, zooBotSlotY}, 'U'},  // otaries
}

// ZooBuildRect : la place du bâtiment unique n° i.
func ZooBuildRect(i int) Rect {
	c := zooSlots[i].C
	return Rect{c.X - zooBuildW/2, c.Y - zooBuildH/2, zooBuildW, zooBuildH}
}

// ZooBuildZone : tout le jardin du bâtiment unique n° i (le bâtiment et son décor à thème).
func ZooBuildZone(i int) Rect {
	c := zooSlots[i].C
	switch zooSlots[i].Side {
	case 'L':
		y0, y1 := zooSideLoY0, zooSideLoY1
		if c.Y < ZooPassY {
			y0, y1 = zooSideHiY0, zooSideHiY1
		}
		return Rect{zooSideL0, y0, zooSideL1 - zooSideL0, y1 - y0}
	case 'R':
		y0, y1 := zooSideLoY0, zooSideLoY1
		if c.Y < ZooPassY {
			y0, y1 = zooSideHiY0, zooSideHiY1
		}
		return Rect{zooSideR0, y0, zooSideR1 - zooSideR0, y1 - y0}
	case 'D':
		w := ZooTopStep - 2600 - 120
		return Rect{c.X - w/2, ZooTop + 200, w, ZooPathT - 60 - (ZooTop + 200)}
	}
	return Rect{c.X - zooBotW/2, zooBotY0, zooBotW, zooBotY1 - zooBotY0}
}

// ZooBuildSide : de quel côté est sa porte (l'allée) : 'L', 'R', 'U' ou 'D'.
func ZooBuildSide(i int) byte { return zooSlots[i].Side }

// ZooBuildDoor : où entre le visiteur (au bord de l'allée, devant la porte).
func ZooBuildDoor(i int) V {
	r := ZooBuildRect(i)
	switch zooSlots[i].Side {
	case 'L':
		if r.X < ZooAvX {
			return V{ZooRingL + ZooPathW - 40, r.Y + r.H/2 + 60}
		}
		return V{ZooAvX + ZooPathW/2 - 40, r.Y + r.H/2 + 60}
	case 'R':
		if r.X > ZooAvX {
			return V{ZooRingR + 40, r.Y + r.H/2 + 60}
		}
		return V{ZooAvX - ZooPathW/2 + 40, r.Y + r.H/2 + 60}
	case 'U':
		return V{r.C().X, ZooPathB + ZooPathW - 40}
	}
	return V{r.C().X, ZooPathT + 40}
}

func (p *Place) newZooBuilds() {
	cost := 1200000.0
	for i, b := range ZooBuilds {
		id := "zb_" + b.ID
		r := ZooBuildRect(i)
		st := &Station{ID: id, Name: b.Name, Kind: Trash, Unlock: id, Body: r, Zone: Rect{-9000, -9000, 0, 0}}
		p.Stations = append(p.Stations, st)
		u := &Unlock{ID: id, Name: b.Name, Cost: math.Round(cost), Zone: r,
			Hint: "Un bâtiment unique : 10 visiteurs de plus au zoo. Ils y entrent un moment pendant leur visite."}
		p.Unlocks = append(p.Unlocks, u)
		cost *= 1.32
	}
}

// ZooBuildBuilt : le bâtiment unique n° i est acheté.
func (p *Place) ZooBuildBuilt(i int) bool {
	s := p.Station("zb_" + ZooBuilds[i].ID)
	return s != nil && s.Built
}

// ZooBuildsN : bâtiments uniques achetés.
func (p *Place) ZooBuildsN() int {
	n := 0
	for i := range ZooBuilds {
		if p.ZooBuildBuilt(i) {
			n++
		}
	}
	return n
}

// zooBuildID : le numéro, dans la liste « à voir » d'un visiteur, du bâtiment n° i (négatif).
func zooBuildID(i int) int { return -1 - i }

// ---------------------------------------------------------------- les commandes du zoo

// WhoZoo : le zoo, quand il passe commande.
const WhoZoo = "le zoo"

// zooCmd : une commande possible du zoo.
type zooCmd struct {
	at    string
	lines []OrderLine
}

// zooCmds : les commandes que le zoo peut passer (selon ce qu'il a : enclos ouverts, stands achetés).
func (g *Game) zooCmds() []zooCmd {
	z := g.Place("zoo")
	if z == nil || !z.Owned || z.Zoo == nil {
		return nil
	}
	owned := func(id string) bool { q := g.Place(id); return q != nil && q.Owned }
	diet := map[int]bool{}
	for _, e := range z.Zoo.Encs {
		if z.ZooEncOpen(e) {
			diet[e.K.Diet] = true
		}
	}
	var cs []zooCmd
	// la nourriture des animaux
	if diet[ZooHerb] {
		cs = append(cs, zooCmd{"ferme", []OrderLine{{It: Foin, N: 200}}})
	}
	if diet[ZooCarn] && owned("elevage") {
		cs = append(cs, zooCmd{"elevage", []OrderLine{{It: Boeuf, N: 10}}})
	}
	if diet[ZooFish] && owned("port") {
		cs = append(cs, zooCmd{"port", []OrderLine{{It: Sardine, N: 100}}})
	}
	// la nourriture des visiteurs : les stands achetés de la zone de restauration, par lieu
	by := map[string][]OrderLine{}
	for _, c := range z.Zoo.Courts {
		for _, s := range c.Stands {
			if s.Built() {
				src := zooItemSrc(s.It)
				by[src] = append(by[src], OrderLine{It: s.It, N: 20})
			}
		}
	}
	for _, src := range []string{"boulangerie", "ferme", "exotique", "domaine"} {
		if ls := by[src]; len(ls) > 0 && owned(src) {
			cs = append(cs, zooCmd{src, ls})
		}
	}
	// les stands des coins (même les produits que le lieu ne fait pas encore)
	for _, c := range z.Zoo.Corners {
		if !c.St.Built || !owned(c.Src) {
			continue
		}
		if c.K == 0 {
			cs = append(cs, zooCmd{c.Src, []OrderLine{{It: CrepeNature, N: 50}}})
			continue
		}
		var ls []OrderLine
		for _, it := range zooCornerItems(c.K) {
			ls = append(ls, OrderLine{It: it, N: 10})
		}
		cs = append(cs, zooCmd{c.Src, ls})
	}
	return cs
}

// zooItemSrc : le lieu d'où vient un produit de la zone de restauration.
func zooItemSrc(it Item) string {
	for _, b := range BakerySold {
		if b == it {
			return "boulangerie"
		}
	}
	switch it {
	case Lait, LaitChevre, LaitBrebis:
		return "ferme"
	case CafeMoulu, The:
		return "exotique"
	}
	return "domaine"
}

// zooOrderAt : une commande du zoo à livrer dans ce lieu (nil : il n'y commande rien).
func (g *Game) zooOrderAt(at string) *Order {
	var ok []zooCmd
	for _, c := range g.zooCmds() {
		if c.at == at {
			ok = append(ok, c)
		}
	}
	if len(ok) == 0 {
		return nil
	}
	c := ok[g.rng.Intn(len(ok))]
	return &Order{Who: WhoZoo, At: c.at, Lines: append([]OrderLine(nil), c.lines...), Left: schoolTime, Total: schoolTime, Fast: 180}
}

// zooOrderDiet : le régime nourri par cette commande (-1 : la nourriture des visiteurs).
func (o *Order) zooOrderDiet() int {
	for _, l := range o.Lines {
		switch l.It {
		case Foin:
			return ZooHerb
		case Boeuf:
			return ZooCarn
		case Sardine:
			return ZooFish
		}
	}
	return -1
}

// zooDietName : « herbivores », « carnivores », « piscivores ».
func zooDietName(d int) string {
	return []string{"herbivores", "carnivores", "piscivores"}[d]
}

// ZooJoyGift : repas de bonheur offerts aux animaux par une commande livrée (doublés en express).
const ZooJoyGift = 25

// zooGiftText : le cadeau d'une commande du zoo (m : 2, 4 en express).
func (o *Order) zooGiftText(m int) string {
	if d := o.zooOrderDiet(); d >= 0 {
		return tr.F("bonheur des {regime} du zoo +{n}", "regime", tr.T(zooDietName(d)), "n", itoa(ZooJoyGift*m/2))
	}
	if m > 2 {
		return tr.T("deux autocars de visiteurs au zoo")
	}
	return tr.T("un autocar de visiteurs au zoo")
}

// zooFailText : ce que coûte une commande du zoo ratée.
func (o *Order) zooFailText() string {
	if d := o.zooOrderDiet(); d >= 0 {
		return tr.F("bonheur des {regime} du zoo −10", "regime", tr.T(zooDietName(d)))
	}
	return tr.F("stands correspondants du zoo fermés pendant {duree}", "duree", durText(ZooCornerClose))
}

// zooGift : la commande est livrée.
func (g *Game) zooGift(o *Order, express bool) string {
	z := g.Place("zoo")
	m := 2
	if express {
		m = 4
	}
	if z == nil || z.Zoo == nil {
		return o.zooGiftText(m)
	}
	if d := o.zooOrderDiet(); d >= 0 {
		for _, e := range z.Zoo.Encs {
			if e.K.Diet != d {
				continue
			}
			for _, a := range e.Animals {
				if a.Adult() {
					a.Joy = min(ZooJoyN, a.Joy+ZooJoyGift*m/2)
					a.Love = 3
				}
			}
		}
		return o.zooGiftText(m) + " !"
	}
	n := 1
	if express {
		n = 2
	}
	for k := 0; k < n; k++ {
		z.ZooBusArrive(30, true)
	}
	return o.zooGiftText(m) + " !"
}

// zooFail : la commande est ratée.
func (g *Game) zooFail(o *Order) {
	z := g.Place("zoo")
	if z == nil || z.Zoo == nil {
		return
	}
	if d := o.zooOrderDiet(); d >= 0 {
		for _, e := range z.Zoo.Encs {
			if e.K.Diet == d {
				for _, a := range e.Animals {
					a.Joy = max(0, a.Joy-10)
				}
			}
		}
		return
	}
	want := map[Item]bool{}
	for _, l := range o.Lines {
		want[l.It] = true
	}
	for _, c := range z.Zoo.Corners {
		for _, it := range zooCornerItems(c.K) {
			if want[it] && c.St.Built {
				c.Closed = ZooCornerClose
			}
		}
	}
	for _, c := range z.Zoo.Courts {
		for _, s := range c.Stands {
			if want[s.It] && s.Built() {
				s.Closed = ZooCornerClose
			}
		}
	}
}

// ---------------------------------------------------------------- les points d'école

// zooPointKinds : les points d'école du zoo.
func (p *Place) zooPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) []string {
	var capped []string
	// primaire
	for _, e := range p.Zoo.Encs {
		key := "pts_faim_" + e.K.ID
		add(key, "ouvrier", "Faim apaisée", e.K.Name, "Bonheur gagné sans manger quand il a faim : +1 % de chance par point.", pctVal)
		capped = append(capped, key)
	}
	// université : le vétérinaire de chaque enclos (il faut moins de repas pour avoir envie d'un petit)
	for _, e := range p.Zoo.Encs {
		key := "pts_veto_" + e.K.ID
		add(key, "formation", "Vétérinaire", e.K.Name, "Moins de repas pour avoir envie d'un petit : -1 % par point (-90 % au plus).",
			func(n int) string { return tr.F("{n} repas", "n", itoa(zooJoyNeedAt(n))) })
		capped = append(capped, key)
	}
	add("pts_soin_rent", "ouvrier", "Soigneurs", "Sélection génétique", "Chaque repas peut être gratuit : l'animal ne vide alors pas l'auge.", rentVal)
	add("pts_zoo_marche", "ouvrier", "Soigneurs", "Vitesse de marche", "Soigneurs et employés des stands : +1 % de vitesse par point.", pctVal)
	add("pts_zoo_bras", "ouvrier", "Soigneurs", "Quantité portée", "Portions portées aux auges : +1 tous les 5 points (4 au départ).",
		func(n int) string { return tr.F("{n} portions", "n", itoa(4+n/5)) })
	add("pts_zoo_voiture", "ouvrier", "Mécaniciens", "Voiturettes : vitesse", "Voiturettes des soigneurs : +1 % de vitesse par point.", pctVal)
	add("pts_zoo_soute", "ouvrier", "Mécaniciens", "Voiturettes : soute", "Portions emportées de l'entrepôt : +1 tous les 2 points (20 au départ).",
		func(n int) string { return tr.F("{n} portions", "n", itoa(20+n/2)) })
	add("pts_caisse", "ouvrier", "Mécaniciens", "Caisses", "Les caisses de l'entrée encaissent les visiteurs plus vite (+2 % par point).", func(n int) string { return pctVal(2 * n) })
	// collège
	add("pts_panier", "marketing", "Panier moyen", "Stands", "Les visiteurs dépensent plus aux stands (+1 % par point).", pctVal)
	add("pts_reclame", "marketing", "Réclame", "Visiteurs", "Les visiteurs arrivent plus vite au zoo (+1 % par point).", pctVal)
	// lycée
	add("pts_comptable", "comptable", "Comptables", "Gains", "Les entrées et les stands rapportent plus (+1 % par point).", pctVal)
	return capped
}
