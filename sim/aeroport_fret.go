package sim

import (
	"math"
	"sort"

	"ville/tr"
)

// LE FRET DE L'AÉROPORT (30/12, idée d'un testeur, règles de la conceptrice) : une zone à droite du terminal, dix
// avions de fret (achetés un par un, avec de l'argent) et un entrepôt. Contre des points du collège (d'autant plus
// que la marchandise rapporte), on négocie avec un client : une ville du monde qui veut une marchandise de
// Clairbourg. On relie un client à un avion : l'avion emporte le surplus de cette marchandise (ce qui ne trouve pas
// preneur : la réserve d'une machine pleine, un rayon plein), et quand il est plein il décolle et la marchandise est
// payée à son lieu, au prix normal (« sans majoration, ça permet juste de se débarrasser du surplus »). Il revient
// au bout de 5 minutes (moins avec les points du primaire).
//
// Le client choisi peut demander une marchandise que la ville ne fait pas (encore) : l'avion attend, c'est le choix
// du joueur. On peut changer à tout moment le client d'un avion : la marchandise déjà chargée est perdue (le jeu le
// demande avant). Un client négocié le reste : on peut le reprendre quand on veut.
//
// Comme l'aéroport, rien n'avance jeu fermé ; mais l'argent du fret est gagné par les lieux d'origine, il compte
// donc dans tes gains pendant ton absence.

const (
	FretPlanes = 10
	FretCap    = 20    // marchandises par avion, au départ (+1 % par point)
	FretAwayT  = 300.0 // le voyage : 5 minutes (de moins en moins avec les points)
	FretLoadT  = 1.0   // un chargement par seconde et par manutentionnaire
	FretInT    = 18.0
	FretOutT   = 18.0
	FretScale  = 0.62 // (dessin) la taille d'un avion de fret

	FretW    = 3900.0       // la largeur de la zone du fret
	AirFullW = AirW + FretW // l'aéroport avec sa zone du fret
	FretX0   = AirW + 200.0 // le bord gauche de la zone
	FretX1   = AirFullW - 150
	FretPark = -1000.0 // le centre d'un avion garé
	FretWhY  = -560.0  // l'entrepôt (haut)
	FretWhH  = 330.0
)

// états d'un avion de fret
const (
	frPark = iota // à sa place : il charge
	frOut         // il roule et décolle
	frAway        // en voyage
	frIn          // il atterrit et roule jusqu'à sa place
)

// FretPlane : un avion de fret (Client : la marchandise + 1, 0 : aucun client).
type FretPlane struct {
	State  int
	T      float64
	Client int
	Load   int
	Cap    int
	loadT  float64
}

// FretStandX : le milieu de la place de l'avion k.
func FretStandX(k int) float64 { return FretX0 + 200 + float64(k)*340 }

// FretStand : la place de l'avion k (sa case d'achat est dessous).
func FretStand(k int) Rect { return Rect{FretStandX(k) - 150, FretPark - 170, 300, 340} }

// FretLoaderAt : où se tient le manutentionnaire de l'avion k (devant l'entrepôt, sous le nez de l'avion).
func FretLoaderAt(k int) V { return V{FretStandX(k) + 70, FretWhY - 60} }

// FretWarehouse : l'entrepôt du fret.
func FretWarehouse() Rect { return Rect{FretX0, FretWhY, FretX1 - FretX0, FretWhH} }

// FretDeskZone : la case du bureau du fret, qui ouvre le menu des clients.
func FretDeskZone() Rect { return Rect{FretX0 + 380, 120, 300, 170} }

// FretOpen : la zone du fret est ouverte (le premier avion acheté).
func (p *Place) FretOpen() bool { return p.FretHas(0) }

// FretHas : l'avion de fret k est acheté (comme les avions plus grands : une amélioration, achetée à la case
// « Avion de fret » ; la règle des paliers ne compte que les déblocages, ils l'auraient fait sortir de sa norme).
func (p *Place) FretHas(k int) bool { return p.airLv("avions_fret") > k }

// FretPlanesOwned : les avions de fret achetés.
func (p *Place) FretPlanesOwned() int { return min(FretPlanes, p.airLv("avions_fret")) }

// FretLoaders : les manutentionnaires embauchés (un par avion).
func (p *Place) FretLoaders() int { return p.airLv("manutention") }

// FretCapOf : les marchandises qu'un avion emporte.
func (p *Place) FretCapOf() int { return int(math.Round(FretCap * (1 + p.ptsF("pts_fret_cap")))) }

// FretSpeed : le facteur de vitesse (chargement, voyage).
func (p *Place) FretSpeed() float64 { return 1 + p.ptsF("pts_fret_vit") }

// FretPlaneAt : l'avion k.
func (p *Place) FretPlaneAt(k int) *FretPlane { return p.Air.Fret[k] }

// FretClientOf : la marchandise de l'avion k (ok : il a un client).
func (p *Place) FretClientOf(k int) (Item, bool) {
	c := p.Air.Fret[k].Client
	return Item(c - 1), c > 0
}

// ---------------------------------------------------------------- les clients

// FretCity : la ville du client qui veut cette marchandise (cohérente avec ce que fait son lieu).
type fretCities struct {
	place  string
	cities []string
}

var fretCityList = []fretCities{
	{"ferme", []string{"Londres", "Oslo", "Dubaï", "Singapour", "Reykjavik", "Hong Kong"}},
	{"exotique", []string{"Montréal", "Stockholm", "Moscou", "Berlin", "Helsinki", "Varsovie"}},
	{"cremerie", []string{"Tokyo", "Séoul", "Pékin", "Riyad", "Le Caire", "Bangkok"}},
	{"boulangerie", []string{"New York", "Tokyo", "Séoul", "Sydney"}},
	{"glacier", []string{"Dubaï", "Singapour", "Rio de Janeiro", "Bangkok"}},
	{"port", []string{"Tokyo", "Madrid", "Lisbonne", "Séoul"}},
	{"elevage", []string{"Doha", "Hong Kong", "Le Caire", "Alger"}},
	{"boucherie", []string{"Londres", "Bruxelles", "Genève", "Dublin"}},
	{"domaine", []string{"Londres", "Shanghai", "New York", "Tokyo", "Moscou", "São Paulo"}},
	{"creperie", []string{"Montréal", "Tokyo", "New York"}},
	{"patisserie", []string{"New York", "Tokyo", "Montréal", "Shanghai", "Bombay"}},
	{"pates", []string{"Buenos Aires", "Chicago", "Toronto", "Melbourne"}},
	{"huilerie", []string{"Tokyo", "Stockholm", "Chicago", "Vancouver"}},
	{"herbo", []string{"Zurich", "Copenhague", "Amsterdam", "Vienne", "San Francisco"}},
	{"sauciere", []string{"Chicago", "Los Angeles", "Mexico", "Manille"}},
	{"pharma", []string{"Genève", "Nairobi", "Lagos", "Johannesburg"}},
	{"pizzeria", []string{"Las Vegas", "Monaco", "Macao"}},
	{"italien", []string{"Las Vegas", "Monaco", "Macao"}},
	{"mer", []string{"Monaco", "Dubaï", "Macao"}},
	{"grand", []string{"Monaco", "Dubaï", "Macao", "Las Vegas"}},
	{"palais", []string{"Moscou", "Shanghai", "Mexico", "Istanbul", "Toronto", "Bombay"}},
	{"mine", []string{"Anvers", "Shenzhen", "Osaka", "Detroit", "Séoul"}},
	{"fleuriste", []string{"Amsterdam", "Tokyo", "Dubaï", "Moscou"}},
	{"teinturerie", []string{"Florence", "Kyoto", "Amsterdam", "Philadelphie", "Barcelone"}},
	{"parfumerie", []string{"Dubaï", "Riyad", "Shanghai", "Moscou", "Tokyo", "New York"}},
	{"filature", []string{"Bombay", "Istanbul", "Marrakech", "Milan", "Édimbourg"}},
	{"mode", []string{"Milan", "New York", "Tokyo", "Londres", "Séoul", "Los Angeles", "Dubaï"}},
	{"sylvi", []string{"Oslo", "Helsinki", "Anchorage", "Reykjavik"}},
	{"papeterie", []string{"Boston", "Oxford", "Kyoto", "Berlin"}},
	{"bricolage", []string{"Houston", "Sydney", "Le Cap", "Vancouver"}},
	{"meubles", []string{"Doha", "Singapour", "Monaco", "Hong Kong"}},
	{"animalerie", []string{"Londres", "Sydney", "San Francisco", "Stockholm"}},
	{"veto", []string{"Londres", "Sydney", "San Francisco", "Stockholm"}},
}

// FretClient : un client possible (une marchandise de la ville, sa ville, son lieu d'origine).
type FretClient struct {
	It    Item
	City  string
	Place string
}

// FretClients : tous les clients possibles, dans l'ordre de la carte puis du prix (calculés une fois).
func (g *Game) FretClients() []FretClient {
	if g.fretList != nil {
		return g.fretList
	}
	seen := map[Item]bool{}
	for _, fc := range fretCityList {
		q := g.Place(fc.place)
		if q == nil {
			continue
		}
		var its []Item
		for _, s := range q.Stations {
			if s.Kind != Field && s.Kind != Machine && s.Kind != Animal {
				continue
			}
			for _, it := range []Item{s.Item, s.Item2} {
				if (it == s.Item2 && !s.Two) || seen[it] || Items[it].Price <= 0 || g.SourceOf(it) != fc.place {
					continue
				}
				seen[it] = true
				its = append(its, it)
			}
		}
		sort.SliceStable(its, func(i, j int) bool { return Items[its[i]].Price < Items[its[j]].Price })
		for i, it := range its {
			g.fretList = append(g.fretList, FretClient{It: it, City: fc.cities[i%len(fc.cities)], Place: fc.place})
		}
	}
	return g.fretList
}

// FretClientFor : le client de cette marchandise (ok : il y en a un).
func (g *Game) FretClientFor(it Item) (FretClient, bool) {
	for _, c := range g.FretClients() {
		if c.It == it {
			return c, true
		}
	}
	return FretClient{}, false
}

// FretClientCost : les points du collège pour négocier avec ce client (d'autant plus que la marchandise rapporte :
// ×2 quand son prix est ×10 ; 10 points pour une marchandise à 1, 20 à 10, 40 à 100… 40 960 à mille milliards).
func FretClientCost(it Item) int {
	pr := math.Max(1, Items[it].Price)
	return int(niceRound(10 * math.Pow(2, math.Log10(pr))))
}

// FretClientOwned : le client de cette marchandise est négocié.
func (p *Place) FretClientOwned(it Item) bool { return p.airLv("client_"+itoa(int(it))) > 0 }

// FretBuyClient : négocier avec le client de cette marchandise (les points du collège).
func (g *Game) FretBuyClient(it Item) bool {
	p := g.Place("aeroport")
	if p == nil || !p.Owned || !p.FretOpen() || p.FretClientOwned(it) {
		return false
	}
	if _, ok := g.FretClientFor(it); !ok {
		return false
	}
	c := FretClientCost(it)
	if g.Levels["pts.marketing"] < c {
		return false
	}
	g.Levels["pts.marketing"] -= c
	g.Levels[p.key("client_"+itoa(int(it)))] = 1
	g.Levels[p.key("clients")]++
	return true
}

// FretClientsOwned : les clients négociés.
func (p *Place) FretClientsOwned() []FretClient {
	var out []FretClient
	for _, c := range p.g.FretClients() {
		if p.FretClientOwned(c.It) {
			out = append(out, c)
		}
	}
	return out
}

// FretSetClient : l'avion k sert ce client (−1 : aucun). La marchandise déjà chargée est perdue.
func (g *Game) FretSetClient(k int, it Item) bool {
	p := g.Place("aeroport")
	if p == nil || k < 0 || k >= FretPlanes || !p.FretHas(k) {
		return false
	}
	pl := p.Air.Fret[k]
	if it < 0 {
		pl.Client, pl.Load = 0, 0
		return true
	}
	if !p.FretClientOwned(it) {
		return false
	}
	if pl.Client == int(it)+1 {
		return true
	}
	pl.Client = int(it) + 1
	if pl.State == frPark {
		pl.Load = 0 // (la marchandise de l'ancien client : perdue)
	}
	return true
}

// FretLost : ce que l'avion k perdrait en changeant de client (ce qu'il a chargé, à sa place).
func (p *Place) FretLost(k int) int {
	pl := p.Air.Fret[k]
	if pl.State != frPark || pl.Client == 0 {
		return 0
	}
	return pl.Load
}

// FretPlaneUsedBy : l'avion qui sert déjà ce client (−1 : aucun).
func (p *Place) FretPlaneUsedBy(it Item) int {
	for k, pl := range p.Air.Fret {
		if pl.Client == int(it)+1 && p.FretHas(k) {
			return k
		}
	}
	return -1
}

// ---------------------------------------------------------------- le surplus

// fretTake : prend une marchandise de surplus à son lieu (un rayon plein, la réserve pleine d'une machine) ; vrai si pris.
func (p *Place) fretTake(it Item) bool {
	q := p.g.Place(p.g.SourceOf(it))
	if q == nil || !q.Owned || q.robbed() {
		return false
	}
	for _, s := range q.Stations {
		if !s.Built {
			continue
		}
		switch {
		case (s.Kind == Shelf || s.Kind == Store) && s.Item == it && s.StockMax > 0 && s.Stock >= s.StockMax:
			s.Stock--
			return true
		case (s.Kind == Machine || s.Kind == Field || s.Kind == Animal || s.Kind == Pallet) && s.Item == it && s.PileMax > 0 && s.Pile >= s.PileMax:
			s.Pile--
			return true
		case (s.Kind == Machine || s.Kind == Field || s.Kind == Animal) && s.Two && s.Item2 == it && s.PileMax > 0 && s.Pile2 >= s.PileMax:
			s.Pile2--
			return true
		}
	}
	return false
}

// FretWaiting : l'avion k attend une marchandise que la ville ne fait pas (son lieu n'est pas acheté).
func (p *Place) FretWaiting(k int) bool {
	it, ok := p.FretClientOf(k)
	if !ok {
		return false
	}
	q := p.g.Place(p.g.SourceOf(it))
	return q == nil || !q.Owned
}

// ---------------------------------------------------------------- mise à jour

func (p *Place) fretStep(dt float64, stop bool) {
	for k, pl := range p.Air.Fret {
		if !p.FretHas(k) {
			*pl = FretPlane{}
			continue
		}
		switch pl.State {
		case frPark:
			pl.Cap = max(pl.Cap, p.FretCapOf())
			if pl.Client == 0 || stop || k >= p.FretLoaders() {
				continue
			}
			pl.loadT += dt * p.FretSpeed()
			for pl.loadT >= FretLoadT && pl.Load < pl.Cap {
				pl.loadT -= FretLoadT
				it, _ := p.FretClientOf(k)
				if !p.fretTake(it) {
					pl.loadT = 0
					break
				}
				pl.Load++
			}
			if pl.Load >= pl.Cap {
				pl.State, pl.T, pl.loadT = frOut, 0, 0
				p.fretSell(k)
			}
		case frOut:
			pl.T += dt
			if pl.T >= FretOutT {
				pl.State, pl.T = frAway, FretAwayT/p.FretSpeed()
			}
		case frAway:
			pl.T -= dt
			if pl.T <= 0 {
				pl.State, pl.T = frIn, 0
			}
		case frIn:
			pl.T += dt
			if pl.T >= FretInT {
				pl.State, pl.T, pl.Load, pl.Cap = frPark, 0, 0, p.FretCapOf()
			}
		}
	}
}

// fretSell : l'avion décolle ; sa marchandise est payée à son lieu, au prix normal.
func (p *Place) fretSell(k int) {
	pl := p.Air.Fret[k]
	it, ok := p.FretClientOf(k)
	if !ok || pl.Load <= 0 {
		return
	}
	q := p.g.Place(p.g.SourceOf(it))
	if q == nil {
		return
	}
	p.g.earn(Items[it].Price*p.g.priceMult(q)*q.SellMult*float64(pl.Load), V{FretStandX(k), FretPark}, q.ID)
	p.g.Levels[p.key("vols_fret")]++
	p.g.Levels[p.key("fret_total")] += pl.Load
}

// FretPlanePos : où est l'avion de fret k (le centre), la direction de son nez, son altitude (0 au sol, 1 en vol) ;
// ok : on le voit.
func FretPlanePos(k int, pl *FretPlane) (pos, dir V, alt float64, ok bool) {
	sx := FretStandX(k)
	park := V{sx, FretPark}
	seg := func(t, t0, t1 float64, a, b V) (V, bool) {
		if t < t0 || t > t1 {
			return V{}, false
		}
		u := (t - t0) / (t1 - t0)
		return V{a.X + (b.X-a.X)*u, a.Y + (b.Y-a.Y)*u}, true
	}
	switch pl.State {
	case frPark:
		return park, V{0, 1}, 0, true
	case frIn:
		t := math.Min(1, pl.T/FretInT)
		if q, ok := seg(t, 0, 0.45, V{-900, AirRwY}, V{sx, AirRwY}); ok {
			return q, V{1, 0}, math.Max(0, 1-t/0.2), true
		}
		if q, ok := seg(t, 0.45, 0.65, V{sx, AirRwY}, V{sx, AirTwY}); ok {
			return q, V{0, 1}, 0, true
		}
		q, _ := seg(t, 0.65, 1, V{sx, AirTwY}, park)
		return q, V{0, 1}, 0, true
	case frOut:
		t := math.Min(1, pl.T/FretOutT)
		if q, ok := seg(t, 0, 0.25, park, V{sx, AirTwY}); ok {
			return q, V{0, 1}, 0, true // (il recule)
		}
		if q, ok := seg(t, 0.25, 0.4, V{sx, AirTwY}, V{sx, AirRwY}); ok {
			return q, V{0, -1}, 0, true
		}
		q, _ := seg(t, 0.4, 1, V{sx, AirRwY}, V{AirFullW + 900, AirRwY})
		return q, V{1, 0}, math.Max(0, (t-0.75)/0.25), true
	}
	return V{}, V{}, 0, false
}

// ---------------------------------------------------------------- les achats

// fretSetup : la zone du fret (les avions, le manutentionnaire), dans newAeroport.
func (p *Place) fretSetup() {
	k := p.key
	p.ups = append(p.ups,
		&Upgrade{Key: k("avions_fret"), Name: "Avion de fret", Max: FretPlanes, Base: 200000, Mult: 1.35,
			Desc: func(l int) string {
				return tr.F("L'avion de fret {n} : il emporte le surplus d'une marchandise chez un client du monde (bureau du fret) ; plein, il décolle et la marchandise est payée.", "n", itoa(l+1))
			}},
		&Upgrade{Key: k("manutention"), Name: "Manutentionnaire", Max: FretPlanes, Base: 30000, Mult: 1.5,
			Desc: func(l int) string {
				return tr.F("Il charge l'avion de fret {n} avec le surplus de sa marchandise.", "n", itoa(l+1))
			}})
	p.Spots = append(p.Spots,
		&Spot{ID: "avions_fret", Label: "Avion de fret +1", Zone: Rect{FretX0 + 1080, 120, 170, 130},
			Done: func(l int) string { return tr.F("Avion de fret {n} acheté !", "n", itoa(l)) }},
		&Spot{ID: "manutention", Label: "Manutentionnaire", Zone: Rect{FretX0 + 780, 120, 170, 130},
			Done: func(l int) string { return tr.F("Avion de fret {n} : manutentionnaire embauché !", "n", itoa(l)) }})
	for n := range p.Air.Fret {
		p.Air.Fret[n] = &FretPlane{}
	}
}

// fretSpotVisible : un manutentionnaire par avion acheté ; les avions dès la première porte d'embarquement.
func (p *Place) fretSpotVisible(id string) bool {
	if id == "avions_fret" {
		return p.AirHasGate(0)
	}
	return p.FretLoaders() < p.FretPlanesOwned()
}

// FretShowcase : (captures) des clients négociés et reliés aux avions, à des moments différents du voyage.
func (g *Game) FretShowcase() {
	p := g.Place("aeroport")
	cl := g.FretClients()
	for k := 0; k < FretPlanes && p.FretHas(k); k++ {
		c := cl[(k*67+13)%len(cl)]
		g.Levels[p.key("client_"+itoa(int(c.It)))] = 1
		pl := p.Air.Fret[k]
		pl.Client, pl.Cap = int(c.It)+1, p.FretCapOf()
		switch k % 4 {
		case 0, 1:
			pl.State, pl.Load = frPark, (k*7)%pl.Cap
		case 2:
			pl.State, pl.T = frAway, 200
		case 3:
			pl.State, pl.T = frIn, FretInT*0.8
		}
	}
	for i := 0; i < 12; i++ { // (d'autres clients négociés, sans avion)
		c := cl[(i*41+5)%len(cl)]
		g.Levels[p.key("client_"+itoa(int(c.It)))] = 1
	}
}
