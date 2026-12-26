package sim

import (
	"math"
	"strings"
)

// LA RÈGLE DES GAINS (25/12, demande : « Il faut rendre les gains cohérents… Il faut réaliser une modification
// générale. ») Jusque-là, les prix d'achat suivaient la courbe (× 2 par lieu) mais les prix de vente, fixés à la
// main, ne bougeaient jamais : à force d'insérer des lieux, certains se remboursaient en 2 minutes, d'autres en
// 1 500 heures. Maintenant :
//
//  1. Chaque lieu (sauf le supermarché et la ferme d'élevage, à part) doit regagner son prix d'achat en
//     gainHours(lieu) : 1 h ma ferme (prix fictif : FarmVirtualPrice), 2 h la crèmerie, 3 h la ferme exotique…
//     +1 h par lieu, 15 h au plus. On le mesure
//     avec ses seules marchandises « du départ » (celles qu'on peut faire avant le lieu suivant : startUnlock),
//     leurs employés et leurs drones, sans points d'école, badges, cadeaux, commandes ni pourboires.
//  2. Les lieux qui vendent leurs propres marchandises : une marchandise du départ vaut son temps de fabrication
//     (secondes par objet) × le coefficient du lieu (gainK) — plus aucun prix écrit à la main —, et un produit vaut toujours au moins ses ingrédients + 50 % (+ 10 % par ingrédient
//     au-delà de deux) ; les marchandises qui arrivent plus tard (qui demandent un lieu suivant) valent leurs
//     ingrédients + ce supplément, et au moins 10 % de plus que le dernier produit vendu débloqué avant elles dans le lieu. Un produit n'a qu'un prix :
//     au supermarché, c'est le même.
//  3. Les lieux de service (billets, coupes, chambres, plats sans produit propre… : gainServ) : tout ce qu'ils
//     encaissent est multiplié par leur coefficient (Place.SellMult), mesuré le lieu complet.
//
// Les coefficients se mesurent (go test ./sim -run TestMesureGains, avec MESURE=1 : voir gains_mesure_test.go) ;
// un nouveau lieu doit avoir le sien (TestRegleGains le vérifie).

// gainHours : en combien d'heures un lieu doit regagner son prix d'achat.
func gainHours(id string) float64 {
	n := 0
	for _, m := range TopRow() {
		if gainApart[m] {
			continue
		}
		n++
		if m == id {
			break
		}
	}
	return math.Min(15, float64(n))
}

// gainApart : hors de la règle (ma ferme et le supermarché : début rapide ; la ferme d'élevage ne vend rien, sa
// viande fait gagner la boucherie).
var gainApart = map[string]bool{"super": true, "elevage": true}

// gainFloorOnly : (25/12) la ferme d'élevage ne vend rien : ses animaux, carcasses et peaux valent seulement leurs
// ingrédients + le supplément (au moins 1 €) ; ce sont des ingrédients de la boucherie et de la Maison de la Mode.
var gainFloorOnly = map[string]bool{"elevage": true}

// farmStart : (25/12, demande : « la ferme devrait être "remboursée" de ses 6 250 € fictifs par le maïs et le blé
// (et les installations qui vont avec) ») les marchandises du départ de ma ferme ; les autres (œufs, laits,
// potager, verger, miel…) sont des marchandises qui arrivent plus tard.
var farmStart = map[string]bool{"": true, "ble": true, "moulin_mais": true, "moulin": true}

// FarmVirtualPrice : ma ferme est offerte ; pour les règles (paliers, gains), on fait comme si elle coûtait la
// moitié du supermarché, lui-même la moitié de la crèmerie (25/12, proposition de la conceptrice : 6 250 €).
func FarmVirtualPrice() float64 { return PlacePrice(scaleFrom) / 8 }

// gainPrice : le prix d'achat qu'un lieu doit regagner (ma ferme : son prix fictif).
func gainPrice(p *Place) float64 {
	if p.ID == "ferme" {
		return FarmVirtualPrice()
	}
	return p.Price
}

// priceRef : (25/12) l'échelle des prix d'un lieu, pour que les ouvriers et les clients se comportent de la même
// façon quelle que soit l'échelle de l'argent (60 € comptaient comme « cher » quand ma ferme valait 6 250 € : 20 ×
// priceRef ; un mode facile ou difficile ne change rien à leurs choix).
func (p *Place) priceRef() float64 {
	if r := gainPrice(p); r > 0 {
		return r / 2000
	}
	return FarmVirtualPrice() / 2000
}

// gainServ : les lieux dont on multiplie tout ce qu'ils encaissent (leurs gains ne viennent pas de leurs propres
// marchandises : billets, soins, coupes, chambres, bijoux et plats faits sur place…).
var gainServ = map[string]bool{"parc": true, "pizzeria": true, "salon": true, "zoo": true, "aqua": true, "mine": true,
	"bijouterie": true, "japon": true, "hotel": true, "aeroport": true, "animalerie": true, "veto": true, "cirque": true}

// gainK : le coefficient de chaque lieu (mesuré : TestMesureGains).
var gainK = map[string]float64{
	"ferme":       6.238,
	"cremerie":    3.239e-07,
	"exotique":    8.236,
	"boulangerie": 1.789e-06,
	"glacier":     1.77e-05,
	"port":        26.42,
	"boucherie":   309,
	"domaine":     267.6,
	"creperie":    2965,
	"patisserie":  1682,
	"pates":       4610,
	"huilerie":    735.1,
	"herbo":       4825,
	"sauciere":    1.523e+04,
	"parc":        203,
	"pharma":      3.364e+04,
	"pizzeria":    124.2,
	"salon":       11.9,
	"zoo":         8.047,
	"aqua":        2.49,
	"italien":     3.023e+06,
	"palais":      1.018e+06,
	"mine":        30.48,
	"bijouterie":  2.388,
	"japon":       15.12,
	"fleuriste":   1.901e+07,
	"teinturerie": 9.373e+06,
	"parfumerie":  1.076e+08,
	"filature":    3.485e+08,
	"mode":        2.457e+06,
	"mer":         3.77e+09,
	"sylvi":       1.7e+09,
	"papeterie":   3.914e+09,
	"bricolage":   9.73e+09,
	"meubles":     3.999e+10,
	"hotel":       15.37,
	"grand":       1.135e+11,
	"aeroport":    5.868,
	"animalerie":  6.058,
	"veto":        6.66,
	"cirque":      9.65,
}

// handPrices : les prix de vente écrits à la main (items.go…), avant la règle ; chaque nouvelle partie repart
// d'eux (les prix sont partagés entre les parties : Items).
var handPrices []float64

func resetHandPrices() {
	if handPrices == nil {
		handPrices = make([]float64, NItems)
		for i := range handPrices {
			handPrices[i] = Items[i].Price
		}
		return
	}
	for i := range handPrices {
		Items[i].Price = handPrices[i]
	}
}

// HandPrice : le prix d'un produit avant la règle des gains.
func HandPrice(it Item) float64 { return handPrices[it] }

// startUnlock : ce déblocage est-il possible avant le lieu suivant (rang r) ? Rien de ce qu'il demande (Need,
// Avec, ingrédients de sa machine) ne vient d'un lieu plus loin sur la carte.
func (g *Game) startUnlock(p *Place, u *Unlock, r int) bool {
	if p.ID == "ferme" {
		return farmStart[u.ID]
	}
	far := func(id string) bool { return PriceRank(id) > r }
	if u.Need != "" {
		for _, n := range strings.Split(u.Need, ",") {
			if id, _, _ := strings.Cut(n, ":"); far(id) {
				return false
			}
		}
	}
	if len(u.Avec) > 0 {
		ok := false
		for _, id := range u.Avec {
			if !far(id) {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	for _, s := range p.Stations {
		if s.Unlock == u.ID && s.Kind == Machine {
			for _, in := range s.Inputs {
				if src := g.SourceOf(in); src != "" && src != p.ID && far(src) {
					return false
				}
			}
		}
	}
	return true
}

// gainProd : un produit d'un lieu soumis à la règle.
type gainProd struct {
	place *Place
	idx   int  // rang de son déblocage dans le lieu (-1 : aucun)
	start bool // marchandise du départ
	in    []Item
	yield float64
	t     float64 // temps de fabrication d'une unité (secondes au niveau 1) : la valeur d'une marchandise du départ
}

// portFishT : (25/12) les poissons n'ont pas de station : un bateau revient la soute pleine dans le même temps
// pour tous ; leur temps de fabrication est celui d'un champ moyen.
const portFishT = 10

// applyGainRule : les coefficients des lieux de service, puis les prix de vente des marchandises.
func (g *Game) applyGainRule() {
	for _, p := range g.Places {
		if gainServ[p.ID] && gainK[p.ID] > 0 {
			p.SellMult = gainK[p.ID]
		}
	}
	prods := map[Item]*gainProd{}
	var order []Item
	for _, p := range g.Places {
		if gainServ[p.ID] || (gainApart[p.ID] || gainK[p.ID] <= 0) && !gainFloorOnly[p.ID] {
			continue
		}
		r := PriceRank(p.ID)
		idx := map[string]int{}
		for i, u := range p.Unlocks {
			idx[u.ID] = i
		}
		for _, s := range p.Stations {
			if s.Kind != Machine && s.Kind != Field && s.Kind != Animal || passThrough(s) {
				continue
			}
			outs := []Item{s.Item}
			if s.Two {
				outs = append(outs, s.Item2)
			}
			for _, it := range outs {
				if prods[it] != nil || g.SourceOf(it) != p.ID {
					continue
				}
				gp := &gainProd{place: p, idx: -1, start: true, yield: 1, t: s.Time}
				if s.Kind == Machine {
					gp.in = s.Inputs
					gp.yield = float64(max(1, s.Yield))
					gp.t = s.Time / gp.yield
				}
				if u := p.unlock(s.Unlock); s.Unlock != "" && u != nil {
					gp.idx = idx[u.ID]
					gp.start = g.startUnlock(p, u, r)
				}
				prods[it] = gp
				order = append(order, it)
			}
		}
		if p.ID == "port" { // (les poissons : pêchés par les bateaux, sans station)
			for _, it := range PortFish {
				if prods[it] == nil {
					prods[it] = &gainProd{place: p, idx: -1, start: true, yield: 1, t: portFishT}
					order = append(order, it)
				}
			}
		}
	}
	// sold : les produits vendus (une vitrine dans leur lieu, ou un rayon du supermarché) ; les autres (le bois
	// que le sylviculteur envoie à la papeterie…) ne comptent pas pour « plus cher que le dernier produit »
	sold := map[Item]bool{}
	for _, p := range g.Places {
		for _, s := range p.Stations {
			if (s.Kind == Shelf || s.Kind == Store) && !s.NoSale && (p.ID == "super" || g.SourceOf(s.Item) == p.ID) {
				sold[s.Item] = true
			}
		}
	}
	for _, z := range SuperZones {
		for _, it := range z.Items {
			sold[it] = true
		}
	}
	eff := func(it Item) float64 { // le prix encaissé (un produit d'un lieu de service : × son coefficient)
		if q := g.Place(g.SourceOf(it)); q != nil && gainServ[q.ID] {
			return Items[it].Price * q.SellMult
		}
		return Items[it].Price
	}
	for _, it := range order {
		Items[it].Price = 0
	}
	for pass := 0; pass < 50; pass++ {
		changed := false
		for _, it := range order {
			gp := prods[it]
			v := gp.t * gainK[gp.place.ID] // (25/12, demande : plus aucun prix écrit à la main ; une marchandise vaut
			// son temps de fabrication × le coefficient de son lieu)
			if !gp.start && (len(gp.in) > 0 || sold[it]) {
				v = 0 // (une marchandise qui arrive plus tard : seulement ses ingrédients et celles d'avant ; une
				// matière première qui ne se vend pas, comme le latex ou le bois, garde son temps × le coefficient)
			}
			if len(gp.in) > 0 {
				sum := 0.0
				for _, x := range gp.in {
					sum += eff(x)
				}
				v = math.Max(v, ingredientMult(len(gp.in))*sum/gp.yield)
			}
			if !gp.start && sold[it] {
				m := 0.0
				for _, it2 := range order {
					if q := prods[it2]; it2 != it && sold[it2] && q.place == gp.place && (q.start || q.idx < gp.idx) {
						m = math.Max(m, Items[it2].Price)
					}
				}
				v = math.Max(v, 1.1*m)
			}
			if v > 0 {
				v = math.Max(v, 1) // (au moins 1 € : l'argent se compte en euros entiers)
			}
			v = roundPrice(v)
			if v > Items[it].Price {
				Items[it].Price = v
				changed = true
			}
		}
		if !changed {
			break
		}
	}
}

// ingredientMult : un produit vaut au moins ses ingrédients × ce supplément de difficulté (+ 50 %, + 10 % par
// ingrédient au-delà de deux).
func ingredientMult(n int) float64 { return 1.5 * (1 + 0.1*float64(max(0, n-2))) }

// roundPrice : un prix de vente arrondi à 3 chiffres (0,0234 → 0,0234 ; 51 234 → 51 200).
func roundPrice(v float64) float64 {
	if v <= 0 {
		return 0
	}
	e := math.Pow(10, math.Floor(math.Log10(v))-2)
	return math.Round(v/e) * e
}

// NeedsRebalanceNotice : (25/12) la fenêtre « Le jeu a beaucoup changé », une seule fois, pour toute partie déjà
// commencée avant la règle des gains (26/12, demande : « il faut l'envoyer à tous les joueurs, non ? » ; avant :
// seulement les parties avancées). Une nouvelle partie est notée vue dès sa création. Elle est notée vue aussitôt.
func (g *Game) NeedsRebalanceNotice() bool {
	if g.Levels["migr.equilibrage"] > 0 {
		return false
	}
	g.Levels["migr.equilibrage"] = 1
	return true
}

// applyMachineRule : (25/12, demande : « J'aimerais que le prix de la machine soit lié à ce qu'elle rapporte. »)
// Dans un lieu qui vend ses marchandises, le budget de ses machines (inchangé : la règle des paliers, 2,4 fois le
// prix du lieu, plus ses extensions) est réparti selon ce que chacune rapporte : les clients se partagent entre
// les produits, chacun se vend à peu près autant ; une machine rapporte donc selon le prix de son produit (moins
// celui des produits du lieu qu'elle consomme : ils sont comptés à leur machine). Compter sa vitesse ne marchait
// pas : une machine rapide (la vinaigrerie, 4 par cycle) fabrique bien plus que ce que les clients achètent.
// Ce qu'on paie pour faire tourner une machine (elle-même, son employé, qui coûte la moitié d'elle, le premier
// drone de son étal et sa part de la caissière) est proportionnel à ce qu'elle rapporte : toutes se remboursent
// dans le même temps. Les autres déblocages (champs, réserves, quais…) gardent leur prix.
func (g *Game) applyMachineRule() {
	for _, p := range g.Places {
		if gainApart[p.ID] || gainServ[p.ID] || gainK[p.ID] <= 0 {
			continue
		}
		type mach struct {
			u     *Unlock
			gain  float64
			drone float64
		}
		var ms []mach
		budget := 0.0
		for _, u := range p.Unlocks {
			if u.Cost <= 0 {
				continue
			}
			m := mach{u: u}
			for _, s := range p.Stations {
				if s.Unlock != u.ID || s.Kind != Machine {
					continue
				}
				v := Items[s.Item].Price
				for _, in := range s.Inputs {
					if g.SourceOf(in) == p.ID {
						v -= Items[in].Price / float64(max(1, s.Yield))
					}
				}
				m.gain += math.Max(0, v)
				if d := p.upgrade(p.key(droneKey(s.Item))); d != nil && d.Max > 0 {
					m.drone = d.Cost(0)
				}
			}
			if m.gain > 0 {
				ms = append(ms, m)
				budget += u.Cost
			}
		}
		if len(ms) < 2 {
			continue
		}
		cash := 0.0
		if c := p.upgrade(p.key("caissiere")); c != nil && c.Max > 0 {
			cash = c.Cost(0) / float64(len(ms))
		}
		floor := budget / float64(len(ms)) / 20
		cost := func(d float64, m mach) float64 { return math.Max(floor, (d*m.gain-m.drone-cash)/1.5) }
		lo, hi := 0.0, 1.0
		total := func(d float64) float64 {
			s := 0.0
			for _, m := range ms {
				s += cost(d, m)
			}
			return s
		}
		for total(hi) < budget {
			hi *= 2
		}
		for i := 0; i < 100; i++ {
			mid := (lo + hi) / 2
			if total(mid) < budget {
				lo = mid
			} else {
				hi = mid
			}
		}
		for _, m := range ms { // (arrondi vers le bas : le total ne dépasse pas le budget)
			c := cost(lo, m)
			e := math.Pow(10, math.Floor(math.Log10(c))-2)
			m.u.Cost = math.Floor(c/e) * e
		}
		if p.ID == "ferme" {
			p.farmStaffRule() // (ses ouvriers vont par équipe : la moitié de ce que chacun fait tourner)
		} else {
			p.capStaff()
		}
	}
}

// passThrough : une station qui rend ce qu'on lui apporte (une réserve pour un autre lieu…) : elle ne fabrique rien.
func passThrough(s *Station) bool {
	for _, in := range s.Inputs {
		if in == s.Item {
			return true
		}
	}
	return false
}
