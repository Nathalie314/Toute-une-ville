package sim

import (
	"math"
	"strings"
	"ville/tr"
)

// Les cadeaux des commandes : chaque commande livrée offre un cadeau qui
// dépend de la personne livrée (annoncé dès l'arrivée de la commande).
// La plupart des particuliers doublent les ventes du lieu pendant 5 min ; les
// personnes spéciales (rares, tirées au hasard comme les autres) offrent autre
// chose. Un seul cadeau à la fois : la commande suivante attend la fin du
// cadeau en cours. Le temps du cadeau ne s'écoule que jeu ouvert.

// BoostTime : durée d'un cadeau (doublée en livraison express).
const BoostTime = 300.0

// Boost : le cadeau en cours.
type Boost struct {
	Kind  string // ventes, ecole, maire, garage, fleurs, veto, marin
	Place string `json:",omitempty"` // lieu concerné (ventes, fleurs)
	Left  float64
	Total float64
	Mult  int `json:",omitempty"` // ×2 (×4 en livraison express ; 0 : ×2)
}

// giftPtsKey : les points du collège qui allongent les cadeaux des commandes de ce lieu. À la
// crêperie, « Réclame » fait venir plus de clients : ses cadeaux ont leurs propres points (2/12).
func giftPtsKey(p *Place) string {
	if p.Crep != nil || p.Salon != nil {
		return "pts_cadeaux"
	}
	return "pts_reclame"
}

// giftOf : le cadeau qu'offre cette personne pour une commande livrée à « at ».
func giftOf(who string) string {
	switch who {
	case "la maîtresse d'école":
		return "universite"
	case "la cantine de l'école", WhoPhoto, WhoFete, WhoMeres, WhoSpectacle, WhoRentree, WhoClasses:
		return "ecole"
	case "le parc d'attractions":
		return "parc"
	case WhoZoo:
		return "zoo"
	case whoPolice:
		return "police"
	case whoPrison:
		return "prison"
	case whoCaserne:
		return "caserne"
	case whoHopital:
		return "hopital"
	case "le maire":
		return "maire"
	case "le garagiste":
		return "garage"
	case "la jardinière", "la fleuriste": // (« la fleuriste » : ancien nom, gardé pour les commandes des sauvegardes)
		return "fleurs"
	case "le vétérinaire":
		return "veto"
	case "le marin":
		return "marin"
	case WhoVille: // (la mine ne vend rien elle-même : la ville paie ses lingots plus cher)
		return "ville"
	}
	return "ventes"
}

// orderPerson : un habitant au hasard (pas le même que la dernière fois ; le
// marin seulement quand il y a un port). La réclame du lieu (points du
// collège) fait venir plus souvent une personne au cadeau spécial.
func (g *Game) orderPerson(at string) string {
	who := g.orderPerson0()
	if p := g.Place(at); p != nil && giftOf(who) == "ventes" && g.rng.Float64() < math.Min(0.5, p.ptsF(giftPtsKey(p))/2) {
		for i := 0; i < 40; i++ { // (on retire jusqu'à tomber sur quelqu'un de spécial)
			if w := g.orderPerson0(); giftOf(w) != "ventes" {
				return w
			}
		}
	}
	return who
}

func (g *Game) orderPerson0() string {
	for {
		who := orderWho[g.rng.Intn(len(orderWho))]
		if strings.HasPrefix(g.lastOrder, who+"|") {
			continue
		}
		if who == "le marin" {
			if p := g.Place("port"); p == nil || !p.Owned {
				continue
			}
		}
		if who == "le garagiste" {
			// (camions, trains et drones ×2 : pas avant le supermarché, sans camion ni drone ça ne sert à rien)
			if p := g.Place("super"); p == nil || !p.Owned {
				continue
			}
		}
		return who
	}
}

// giftDesc : le cadeau en toutes lettres, avec son multiplicateur (×2, ×4 en express).
func giftDesc(kind, place string, m int) string {
	switch kind {
	case "ventes":
		return tr.F("ventes ×{n} {alieu}", "n", itoa(m), "alieu", placeAt(place), "lieu", theName(place))
	case "ecole":
		return tr.F("l'école forme {n} fois plus vite", "n", itoa(m))
	case "parc":
		return tr.F("gains du parc d'attractions ×{n}", "n", itoa(m))
	case "police":
		return tr.F("policiers {n} fois moins chers en points d'école", "n", itoa(m))
	case "prison":
		return tr.F("réinsertion {n} fois plus efficace à la prison", "n", itoa(m))
	case "caserne":
		return tr.F("points de prévention incendie {n} fois plus rapides", "n", itoa(m))
	case "hopital":
		return tr.F("les médecins guérissent {n} fois plus souvent", "n", itoa(m))
	case "maire":
		if m == 2 {
			return tr.T("tous les lieux à moitié prix")
		}
		return tr.T("tous les lieux au quart du prix")
	case "garage":
		return tr.F("camions, trains et drones {n} fois plus rapides", "n", itoa(m))
	case "fleurs":
		if m > 2 {
			return tr.F("grand embellissement {delieu}", "delieu", placeOf(place), "lieu", theName(place))
		}
		return tr.F("embellissement {delieu}", "delieu", placeOf(place), "lieu", theName(place))
	case "veto":
		return tr.F("animaux {n} fois plus productifs dans toute la ville", "n", itoa(m))
	case "marin":
		return tr.F("bateaux {n} fois plus rapides", "n", itoa(m))
	case "ville":
		return tr.F("la ville paie les lingots {n} fois plus cher", "n", itoa(m))
	}
	return ""
}

// GiftText : le cadeau annoncé (« ventes ×2 à la crèmerie pendant 5 min »).
func (o *Order) GiftText() string {
	switch o.Gift {
	case "universite":
		return tr.T("1 point université")
	case "fleurs":
		return giftDesc(o.Gift, o.Place(), 2) + "…"
	case "zoo":
		return o.zooGiftText(2)
	}
	return tr.F("{cadeau} pendant {duree}", "cadeau", giftDesc(o.Gift, o.Place(), 2), "duree", durText(o.dur()))
}

// GiftExpress : le cadeau doublé d'une livraison express (« ventes ×4 »).
func (o *Order) GiftExpress() string {
	if o.Gift == "universite" {
		return tr.T("2 points université")
	}
	if o.Gift == "zoo" {
		return o.zooGiftText(4)
	}
	return giftDesc(o.Gift, o.Place(), 4)
}

// Malus : une pénalité (commande ratée du parc ou de la cantine), pas un cadeau.
func (b *Boost) Malus() bool { return strings.HasSuffix(b.Kind, "_malus") }

// Mul : le multiplicateur du cadeau (×2 ; ×4 en livraison express).
func (b *Boost) Mul() int {
	if b.Mult > 0 {
		return b.Mult
	}
	return 2
}

// BoostText : le cadeau en cours, en quelques mots (bandeau en haut de l'écran).
func (b *Boost) Text() string {
	m := b.Mul()
	switch b.Kind {
	case "ventes":
		return tr.F("Ventes ×{n} {alieu}", "n", itoa(m), "alieu", placeAt(b.Place), "lieu", theName(b.Place))
	case "ecole":
		return tr.F("École ×{n}", "n", itoa(m))
	case "parc":
		return tr.F("Parc d'attractions ×{n}", "n", itoa(m))
	case "parc_malus":
		return tr.T("Gains du parc d'attractions ÷2")
	case "ecole_malus":
		return tr.T("L'école forme 2 fois moins vite")
	case "police":
		return tr.F("Policiers ÷{n} (points)", "n", itoa(m))
	case "police_malus":
		return tr.T("Policiers 2 fois plus chers (points)")
	case "prison":
		return tr.F("Réinsertion ×{n}", "n", itoa(m))
	case "prison_malus":
		return tr.T("Réinsertion ÷2")
	case "caserne":
		return tr.F("PPI ×{n}", "n", itoa(m))
	case "caserne_malus":
		return tr.T("PPI ÷2")
	case "hopital":
		return tr.F("Guérisons ×{n}", "n", itoa(m))
	case "hopital_malus":
		return tr.T("Guérisons ÷2")
	case "maire":
		if m == 2 {
			return tr.T("Lieux à moitié prix")
		}
		return tr.T("Lieux au quart du prix")
	case "garage":
		return tr.F("Camions, trains et drones ×{n}", "n", itoa(m))
	case "fleurs":
		if m > 2 {
			return tr.F("Grand embellissement {delieu}", "delieu", placeOf(b.Place), "lieu", theName(b.Place))
		}
		return tr.F("Embellissement {delieu}", "delieu", placeOf(b.Place), "lieu", theName(b.Place))
	case "veto":
		return tr.F("Animaux ×{n}", "n", itoa(m))
	case "marin":
		return tr.F("Bateaux ×{n}", "n", itoa(m))
	case "ville":
		return tr.F("Lingots ×{n}", "n", itoa(m))
	}
	return ""
}

// GiftSep sépare un message de son cadeau (affiché sur une seconde ligne).
const GiftSep = "\x1f"

// theName : le nom d'un lieu avec son article, traduit (« la crèmerie » → « the dairy »).
// Les phrases à trous l'utilisent sous le nom {lieu} ; le français garde « {alieu} »
// (« à la crèmerie ») ou « {delieu} » (« de la crèmerie »), avec la bonne préposition.
func theName(id string) string { return tr.T(placeThe(id)) }

// moneyText : une somme dans la langue choisie (1 234 € ; $1,234).
func moneyText(v float64) string {
	if v >= 1e6 { // (13/12 : comme partout ailleurs, la notation scientifique dès le million — 1,2 × 10⁶ €)
		e := int(math.Floor(math.Log10(v)))
		m := math.Round(v/math.Pow(10, float64(e))*10) / 10
		if m >= 10 {
			m /= 10
			e++
		}
		t := int(math.Round(m * 10))
		sup := ""
		for k := e; ; k /= 10 {
			sup = string([]rune("⁰¹²³⁴⁵⁶⁷⁸⁹")[k%10]) + sup
			if k < 10 {
				break
			}
		}
		if tr.English() {
			return "$" + itoa(t/10) + "." + itoa(t%10) + " × 10" + sup
		}
		return itoa(t/10) + "," + itoa(t%10) + " × 10" + sup + " €"
	}
	n := itoa(int(math.Round(v)))
	if tr.English() {
		return "$" + englishGroups(n)
	}
	return groupsSep(n, " ") + " €" // (comme l'argent affiché : 12 500 €)
}

func englishGroups(n string) string { return groupsSep(n, ",") }

func groupsSep(n, sep string) string {
	out := ""
	for i, r := range n {
		if i > 0 && (len(n)-i)%3 == 0 {
			out += sep
		}
		out += string(r)
	}
	return out
}

// placeAt : « à la crèmerie », « au supermarché »…
func placeAt(id string) string {
	t := placeTo(id)
	switch {
	case strings.HasPrefix(t, "au "), strings.HasPrefix(t, "chez "):
		return t
	}
	return "à " + t
}

// placeOf : « de la crèmerie », « du supermarché »…
func placeOf(id string) string {
	t := placeTo(id)
	switch {
	case strings.HasPrefix(t, "au "):
		return "du " + t[3:]
	case strings.HasPrefix(t, "chez le "):
		return "du " + t[8:]
	}
	return "de " + t
}

// giveGift : la commande est livrée, son cadeau commence (express : l'effet est
// doublé — ventes ×4, prix ÷4… —, pas la durée).
func (g *Game) giveGift(o *Order, express bool) string {
	if o.Gift == "universite" {
		if express {
			g.Levels["pts.formation"] += 2
			return tr.T("2 points université !")
		}
		g.Levels["pts.formation"]++
		return tr.T("1 point université !")
	}
	if o.Gift == "zoo" { // (tout de suite : un autocar, ou le bonheur des animaux ; pas de durée)
		g.Levels["zoo.commandes"]++
		return g.zooGift(o, express)
	}
	m := 2
	if express {
		m = 4
	}
	g.Boost = &Boost{Kind: o.Gift, Place: o.Place(), Left: o.dur(), Total: o.dur(), Mult: m}
	return tr.F("{cadeau} pendant {duree} !", "cadeau", giftDesc(o.Gift, o.Place(), m), "duree", durText(o.dur()))
}

func (g *Game) stepBoost(dt float64) {
	b := g.Boost
	if b == nil {
		return
	}
	b.Left -= dt
	if b.Left <= 0 {
		g.Boost = nil
		if b.Malus() {
			g.emit(Event{Kind: EvLevel, Pos: g.Player.Pos, Text: tr.F("Fin de la pénalité : {quoi}.", "quoi", lowerFirst(b.Text()))})
		} else {
			g.emit(Event{Kind: EvLevel, Pos: g.Player.Pos, Text: tr.F("Fin du cadeau : {quoi}.", "quoi", lowerFirst(b.Text()))})
		}
	}
}

func lowerFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToLower(string(r[:1])) + string(r[1:])
}

// Boosted : ce cadeau est-il en cours (place "" : n'importe quel lieu) ?
func (g *Game) Boosted(kind, place string) bool {
	b := g.Boost
	return b != nil && b.Kind == kind && (place == "" || b.Place == place)
}

// PriceOf : prix d'achat d'un lieu (moitié prix pendant le cadeau du maire).
func (g *Game) PriceOf(p *Place) float64 {
	if g.Boosted("maire", "") {
		return p.Price / float64(g.Boost.Mul())
	}
	return p.Price
}

// boostF : multiplicateur d'un cadeau (2 s'il est en cours, sinon 1).
func (g *Game) boostF(kind, place string) float64 {
	if g.Boosted(kind, place) {
		return float64(g.Boost.Mul())
	}
	return 1
}

// durText : « 5 min », « 6 min 30 ».
func durText(secs float64) string {
	m, sec := int(secs)/60, int(secs)%60
	if sec == 0 {
		return tr.F("{m} min", "m", itoa(m))
	}
	if sec < 10 {
		return tr.F("{m} min {s}", "m", itoa(m), "s", "0"+itoa(sec))
	}
	return tr.F("{m} min {s}", "m", itoa(m), "s", itoa(sec))
}

// dur : durée du cadeau (fixée à l'annonce : la réclame du lieu l'allonge).
func (o *Order) dur() float64 {
	if o.Dur > 0 {
		return o.Dur
	}
	return BoostTime
}

// FailText : ce que coûte une commande ratée, quand ce n'est pas une étoile de réputation
// (parc, cantine : « l'école forme 2 fois moins vite pendant 5 min ») ; "" sinon.
func (o *Order) FailText() string {
	switch o.Gift {
	case "zoo":
		return o.zooFailText()
	case "parc", "ecole", "police", "prison", "caserne", "hopital":
		b := &Boost{Kind: o.Gift + "_malus"}
		return tr.F("{cadeau} pendant {duree}", "cadeau", lowerFirst(b.Text()), "duree", durText(BoostTime))
	}
	return ""
}
