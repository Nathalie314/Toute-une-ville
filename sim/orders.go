package sim

import (
	"math"
	"ville/tr"
)

// Les commandes spéciales : de temps en temps, un habitant commande plusieurs
// produits de la ferme, à livrer dans la caisse des commandes avant la fin du
// temps imparti. La récompense vaut bien plus que le prix normal.

// OrderLine : une ligne de commande.
type OrderLine struct {
	It    Item
	N     int
	Got   int
	Coupe int `json:",omitempty"` // salon de coiffure : une coupe (1 + zone×10 + n° de la coupe) au lieu d'un produit
}

// Order : une commande en cours.
type Order struct {
	Who    string
	At     string `json:",omitempty"` // lieu où livrer ("" : la ferme)
	Lines  []OrderLine
	Left   float64 // secondes restantes
	Total  float64 // durée totale
	Reward float64
	Fast   float64 `json:",omitempty"` // livrée en moins de Fast secondes : cadeau doublé
	Gift   string  `json:",omitempty"` // cadeau (voir gifts.go ; "" : ancienne commande payée en argent)
	Dur    float64 `json:",omitempty"` // durée du cadeau (réclame comprise)
}

// FastLeft : secondes qui restent pour la livraison express (gain doublé), 0 si c'est trop tard.
func (o *Order) FastLeft() float64 { return math.Max(0, o.Fast-(o.Total-o.Left)) }

// Place : lieu où livrer la commande.
func (o *Order) Place() string {
	if o.At == "" {
		return "ferme"
	}
	return o.At
}

// sig : la commande en quelques mots (qui + quoi), pour éviter les répétitions.
func (o *Order) sig() string {
	s := o.Who
	for _, l := range o.Lines {
		s += "|" + itoa(int(l.It)) + "." + itoa(l.Coupe)
	}
	return s
}

// Need : combien il manque de ce produit.
func (o *Order) Need(it Item) int {
	for _, l := range o.Lines {
		if l.It == it && l.Coupe == 0 {
			return l.N - l.Got
		}
	}
	return 0
}

func (o *Order) add(it Item) {
	for i := range o.Lines {
		if o.Lines[i].It == it && o.Lines[i].Coupe == 0 && o.Lines[i].Got < o.Lines[i].N {
			o.Lines[i].Got++
			return
		}
	}
}

// Done : tout est livré.
func (o *Order) Done() bool {
	for _, l := range o.Lines {
		if l.Got < l.N {
			return false
		}
	}
	return true
}

// (18/12, demande : « le pharmacien » est devenu « le cordonnier », la pharmacie existant désormais)
var orderWho = []string{"Mme Martin", "M. Dupont", "la famille Leroy", "Mamie Jeanne", "le voisin Paul", "Mme Petit", "M. Garnier",
	"les jumeaux Morel", "Mlle Rousseau", "le facteur", "le maire", "Mme Bernard", "M. Lefèvre", "la famille Moreau", "Papi Lucien",
	"le docteur Simon", "Mme Laurent", "M. Michel", "la famille Fontaine", "Tante Odette", "le curé", "Mme Girard", "M. Bonnet",
	"les sœurs Dubois", "le gendarme", "Mme Mercier", "M. Blanc", "la famille Faure", "le cordonnier", "Mme Chevalier", "M. Perrin",
	"la maîtresse d'école", "le coiffeur", "Mme Robin", "M. Gauthier", "la famille Roux", "le boulanger d'en face", "Mlle Colin", "M. Vincent", "la jardinière",
	"le garagiste", "le vétérinaire", "le marin", "Mme Lambert", "M. Fournier", "la famille Garcia", "Mlle Bertrand",
	"M. Henry", "Mme Dumas", "le libraire"} // (50 particuliers)

const orderTime = 300.0

// orderBox : la caisse des commandes du lieu où livrer.
func (g *Game) orderBox(o *Order) (*Place, *Station) {
	p := g.Place(o.Place())
	if p == nil {
		p = g.farm()
	}
	return p, p.Station("commande")
}

// LES ÉVÉNEMENTS (22/11) : un seul à la fois ; le suivant arrive 1 à 10 minutes après la fin du
// précédent (sa conséquence comprise : le cadeau d'une commande). Un lieu de la rangée du haut
// de la carte (ceux qui rapportent ou produisent) est tiré au sort parmi ceux qui sont débloqués,
// tous à égalité ; puis, dans ce lieu, l'un des groupes qui peuvent s'y manifester, selon leur
// poids : les particuliers (50), la cantine de l'école (50), le parc d'attractions (50) ; plus
// tard, les voleurs (50 à l'ouverture du supermarché, + 5 par lieu débloqué ensuite).
const (
	eventGapMin = 60.0
	eventGapMax = 600.0
	poidsGroupe = 50.0
)

// BottomRow : les lieux de la rangée du bas de la carte (ni argent ni marchandises).
var BottomRow = map[string]bool{"musee": true, "ecole": true, "biblio": true, "commissariat": true, "prison": true, "caserne": true, "hopital": true}

// TopRow : les lieux de la rangée du haut de la carte, dans l'ordre (l'école est en bas).
func TopRow() []string {
	var r []string
	for _, id := range MapOrder {
		if !BottomRow[id] {
			r = append(r, id)
		}
	}
	return r
}

// eventGroup : un groupe qui peut se manifester dans un lieu.
type eventGroup struct {
	poids float64
	gen   func() *Order
	vol   bool   // les voleurs (gen est nil : on lance un vol)
	feu   bool   // un incendie (gen est nil : le feu prend… ou non)
	act   func() // un événement sans commande (les cars du centre aquatique)
	epid  bool   // une épidémie (epidemie.go)
}

// eventGroups : les groupes possibles dans ce lieu (vide : rien ne s'y passe encore) ; dès le
// parc d'attractions, les épidémies partout où des gens travaillent (epidemie.go).
func (g *Game) eventGroups(id string) []eventGroup {
	gs := g.eventGroups0(id)
	if w := g.EpidWeight(id); w > 0 {
		gs = append(gs, eventGroup{poids: w, epid: true})
	}
	return gs
}

func (g *Game) eventGroups0(id string) []eventGroup {
	var gs []eventGroup
	if id == "aqua" { // le centre aquatique : jamais d'événement négatif (ni vol ni incendie), seulement des cars de nageurs
		return g.aqBusEvent()
	}
	if id == "mine" { // la mine : pas de vol (il n'y a personne) ; les commandes spéciales de la ville, les incendies
		if g.cityOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.cityOrder})
		}
		if n := g.HotZones(id); n > 0 && g.firesActive() {
			gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
		}
		return gs
	}
	if id == "bijouterie" { // la bijouterie : ni commande ni incendie ; les voleurs, dès son premier bijoutier
		if q := g.Place(id); g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 && q != nil && q.BijHas(0, 0) {
			return []eventGroup{{poids: float64(g.Thieves()), vol: true}}
		}
		return nil
	}
	if id == "pharma" { // (15/12) la pharmacie : les commandes des particuliers et les voleurs (pas d'incendie)
		q := g.Place(id)
		if q == nil || !q.Owned {
			return nil
		}
		if g.shopOrder(id) != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.shopOrder(id) }})
		}
		if g.hopitalOrder(id) != nil { // (16/12 : l'hôpital y commande la trousse de secours de son personnel)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.hopitalOrder(id) }})
		}
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
			gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
		}
		return gs
	}
	if id == "fleuriste" { // (18/12) le fleuriste : les commandes des particuliers et les voleurs (ni lieux spéciaux, ni incendie)
		q := g.Place(id)
		if q == nil || !q.Owned {
			return nil
		}
		if g.fleurOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.fleurOrder})
		}
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
			gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
		}
		return gs
	}
	if id == "teinturerie" { // (19/12) la teinturerie : les commandes des particuliers, les voleurs, l'incendie (ni lieux spéciaux)
		q := g.Place(id)
		if q == nil || !q.Owned {
			return nil
		}
		if g.teintOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.teintOrder})
		}
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
			gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
		}
		if n := g.HotZones(id); n > 0 && g.firesActive() {
			gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
		}
		return gs
	}
	if id == "parfumerie" { // (19/12) la parfumerie : les particuliers, l'hôpital, la fête des mères de l'école, les voleurs, l'incendie
		q := g.Place(id)
		if q == nil || !q.Owned {
			return nil
		}
		if g.parfOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.parfOrder})
		}
		if g.hopitalOrder(id) != nil { // (des savons pour le personnel, de l'eau de rose pour les patients)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.hopitalOrder(id) }})
		}
		if sc := g.Place("ecole"); sc != nil && sc.Owned {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.schoolOrder(id) }})
		}
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
			gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
		}
		if n := g.HotZones(id); n > 0 && g.firesActive() {
			gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
		}
		return gs
	}
	if id == "filature" { // (19/12) la filature : les particuliers, l'hôpital, le marin, la caserne, les voleurs, l'incendie
		q := g.Place(id)
		if q == nil || !q.Owned {
			return nil
		}
		if g.filOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.filOrder})
		}
		if g.marinOrder() != nil { // (des cordes pour les bateaux du port)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.marinOrder})
		}
		if g.hopitalOrder(id) != nil { // (des draps)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.hopitalOrder(id) }})
		}
		if g.caserneOrder(id) != nil { // (des cordes)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.caserneOrder(id) }})
		}
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
			gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
		}
		if n := g.HotZones(id); n > 0 && g.firesActive() {
			gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
		}
		return gs
	}
	if id == "mode" { // (19/12) la Maison de la Mode (mode.go)
		return g.modeEventGroups(id)
	}
	if id == "zoo" { // le zoo ne reçoit pas de commandes (il en passe ailleurs) ; mais les voleurs visent ses caisses (pas d'incendie : un zoo, ça ne brûle pas)
		if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 && len(g.Place(id).Zoo.Visitors) > 0 {
			return []eventGroup{{poids: float64(g.Thieves()), vol: true}}
		}
		return nil
	}
	owned := func(id string) bool { q := g.Place(id); return q != nil && q.Owned }
	switch id { // les particuliers : dans les lieux qui vendent et prennent des commandes
	case "ferme":
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.farmOrder})
	case "boulangerie", "cremerie", "glacier", "exotique", "port", "domaine", "patisserie", "pates", "sauciere", "boucherie", "palais", "herbo":
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.shopOrder(id) }})
	case "animalerie": // (31/12 : des croquettes, un accessoire ; ou un animal pour un anniversaire)
		if g.animOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.animOrder})
		}
	case "sylvi": // (22/12 : du bois pour l'hiver, dès que deux vitrines sont ouvertes)
		if g.sylOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.sylOrder})
		}
	case "bricolage": // (24/12 : des fournitures, ou une terrasse, dès que deux vitrines ou racks sont ouverts)
		if g.bricoOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.bricoOrder})
		}
	case "meubles": // (25/12 : des meubles, ou toute une pièce pour un jeune couple, dès que deux meubles sont exposés)
		if g.meubOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.meubOrder})
		}
	case "papeterie": // (23/12 : des fournitures, dès que deux vitrines sont ouvertes)
		if g.papOrder() != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.papOrder})
		}
	}
	if owned("ecole") { // la cantine de l'école
		switch id {
		case "boulangerie", "cremerie", "glacier", "creperie", "palais", "papeterie", "meubles": // (au palais : la fête de l'école ; à la papeterie : la rentrée ; aux meubles : les nouvelles classes ;
			// 29/12, demande : plus de commandes aux restaurants, sauf la crêperie et la pizzeria)
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.schoolOrder(id) }})
		}
	}
	if owned("parc") && g.parcOrderAt(id) != nil { // le parc d'attractions
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.parcOrderAt(id) }})
	}
	if owned("zoo") && g.zooOrderAt(id) != nil { // le zoo (il commande ailleurs la nourriture de ses animaux et de ses visiteurs)
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.zooOrderAt(id) }})
	}
	if n := g.HotZones(id); n > 0 && g.firesActive() { // les incendies (10 par zone chaude)
		gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
	}
	if o := g.policeOrder(id); o != nil { // le commissariat
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.policeOrder(id) }})
	}
	if o := g.caserneOrder(id); o != nil { // la caserne de pompiers
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.caserneOrder(id) }})
	}
	if o := g.hopitalOrder(id); o != nil { // l'hôpital
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.hopitalOrder(id) }})
	}
	if o := g.prisonOrder(id); o != nil { // la prison
		gs = append(gs, eventGroup{poids: poidsGroupe, gen: func() *Order { return g.prisonOrder(id) }})
	}
	if id == "salon" { // le salon : photo de classe et mariage, chacun son tour
		if q := g.Place("salon"); q != nil && q.Owned && q.SalBacs(0)+q.SalStands(0) > 0 {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: g.salonOrder})
		}
	}
	if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 { // les voleurs : partout, dès que le supermarché est ouvert (sauf sous la protection d'une patrouille)
		gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
	}
	return gs
}

// nextEvent : tire au sort le lieu, puis le groupe, et fabrique la commande (ou lance un vol :
// elle renvoie alors nil et vol à vrai).
func (g *Game) nextEvent() (o *Order, vol bool) {
	var places []string
	for _, id := range TopRow() {
		if q := g.Place(id); q != nil && q.Owned && len(g.eventGroups(id)) > 0 {
			places = append(places, id)
		}
	}
	if len(places) == 0 {
		return g.farmOrder(), false
	}
	id := places[g.rng.Intn(len(places))]
	gs := g.eventGroups(id)
	tot := 0.0
	for _, e := range gs {
		tot += e.poids
	}
	r := g.rng.Float64() * tot
	pick := gs[len(gs)-1]
	for _, e := range gs {
		if r -= e.poids; r < 0 {
			pick = e
			break
		}
	}
	if pick.vol {
		g.startTheft(id)
		return nil, true
	}
	if pick.feu {
		g.tryFire(id)
		return nil, true
	}
	if pick.epid {
		g.startEpid(id)
		return nil, true
	}
	if pick.act != nil {
		pick.act()
		g.orderT = g.eventGap()
		return nil, true
	}
	return pick.gen(), false
}

// eventGap : l'attente avant le prochain événement.
func (g *Game) eventGap() float64 { return eventGapMin + (eventGapMax-eventGapMin)*g.rng.Float64() }

func (g *Game) stepOrders(dt float64) {
	if g.Theft != nil { // (un seul événement à la fois : le vol en cours)
		g.stepTheft(dt)
		return
	}
	if g.Order != nil {
		_, box := g.orderBox(g.Order)
		g.Order.Left -= dt
		if g.Order.Left <= 0 {
			// temps écoulé : ce qui a été livré est payé au prix normal (sans bonus)
			o := g.Order
			paid := 0.0
			for _, l := range o.Lines {
				if l.Coupe == 0 { // (au salon, chaque client a déjà payé sa coupe à la caisse)
					paid += Items[l.It].Price * float64(l.Got)
				}
			}
			at := box.Body.C()
			txt := tr.F("Commande : {qui} — temps écoulé…", "qui", tr.T(o.Who))
			if paid > 0 {
				g.earnBonus(paid, at, o.Place())
				txt += " " + tr.F("Ce qui a été livré est payé : +{prix}", "prix", moneyText(paid))
			}
			// commande ratée : le lieu perd une étoile de réputation ; celles du parc et de la
			// cantine ont leur propre pénalité (5 min, jamais allongées), sans double peine
			switch o.Gift {
			case "zoo": // (le zoo : ses stands ferment 5 min, ou ses animaux perdent un peu de bonheur)
				g.zooFail(o)
				txt += " " + tr.F("(pénalité : {quoi})", "quoi", o.zooFailText())
			case "parc", "ecole", "police", "prison", "caserne", "hopital":
				g.Boost = &Boost{Kind: o.Gift + "_malus", Left: BoostTime, Total: BoostTime}
				txt += " " + tr.F("(pénalité : {quoi} pendant {duree})", "quoi", lowerFirst(g.Boost.Text()), "duree", durText(BoostTime))
			default:
				if p := g.Place(o.Place()); p != nil && p.Salon != nil {
					for z := range SalZones { // (au salon : une étoile de moins dans chaque zone)
						if p.SalZoneOpen(z) {
							p.salStar(z, -1, at)
						}
					}
					txt += " " + tr.T("(−1 étoile dans chaque zone)")
				} else if p != nil {
					p.reputation(-1)
					txt += " " + tr.T("(−1 étoile de réputation)")
				}
			}
			g.emit(Event{Kind: EvLevel, Pos: at, Text: txt})
			g.emit(Event{Kind: EvAngry, Pos: at})
			g.hist(o.Place(), -1, txt)
			g.Order = nil
			g.orderT = g.eventGap()
		}
		return
	}
	if len(g.farmItems()) < 3 {
		return // pas encore de commandes
	}
	if g.Boost != nil {
		return // (un seul cadeau à la fois : la prochaine commande attend)
	}
	if g.orderT == 0 {
		g.orderT = 120 // la première arrive vite
	}
	g.orderT -= dt
	if g.orderT > 0 {
		return
	}
	var o *Order
	for try := 0; try < 6; try++ {
		var vol bool
		if o, vol = g.nextEvent(); vol {
			return // (des voleurs : stepTheft prend la suite)
		}
		if o == nil {
			o = g.farmOrder()
		}
		if o != nil && o.sig() != g.lastOrder {
			break // pas deux fois la même commande de suite
		}
	}
	g.lastOrder = o.sig()
	if q := g.Place(o.Place()); q != nil {
		m := 1 + q.ptsF("pts_logist") // logistique (lycée)
		o.Total *= m
		o.Left = o.Total
	}
	o.Gift, o.Reward = giftOf(o.Who), 0
	if p := g.Place(o.Place()); p != nil {
		o.Dur = BoostTime * (1 + p.ptsF(giftPtsKey(p))) // réclame (points du collège)
	}
	g.Order = o
	p, box := g.orderBox(o)
	txt := tr.F("Nouvelle commande : {qui} !", "qui", tr.T(o.Who))
	if p.ID != "ferme" {
		txt += " " + tr.F("À livrer {alieu}.", "alieu", placeAt(p.ID), "lieu", theName(p.ID))
	}
	txt += GiftSep + tr.F("Cadeau : {cadeau} !", "cadeau", o.GiftText())
	g.emit(Event{Kind: EvOrder, Pos: box.Body.C(), Text: txt}) // (sonnerie de téléphone)
}

// placeTo : « à la boulangerie »…
func placeTo(id string) string {
	switch id {
	case "boulangerie":
		return "la boulangerie"
	case "cremerie":
		return "la crèmerie"
	case "exotique":
		return "la ferme exotique"
	case "glacier":
		return "chez le glacier"
	case "super":
		return "au supermarché"
	case "elevage":
		return "la ferme d'élevage"
	case "boucherie":
		return "la boucherie"
	case "ecole":
		return "l'école"
	case "port":
		return "au port"
	case "domaine":
		return "au domaine"
	case "patisserie":
		return "la pâtisserie"
	case "pates":
		return "la fabrique de pâtes"
	case "sauciere":
		return "la Saucière"
	case "creperie":
		return "la crêperie"
	case "pizzeria":
		return "la pizzeria"
	case "huilerie":
		return "l'huilerie"
	case "herbo":
		return "l'herboristerie"
	case "pharma":
		return "la pharmacie"
	case "fleuriste":
		return "chez le fleuriste"
	case "sylvi":
		return "chez le sylviculteur"
	case "papeterie":
		return "la papeterie"
	case "bricolage":
		return "le magasin de bricolage"
	case "meubles":
		return "le magasin de meubles"
	case "teinturerie":
		return "la teinturerie"
	case "parfumerie":
		return "la parfumerie"
	case "filature":
		return "la filature"
	case "mode":
		return "la Maison de la Mode"
	case "parc":
		return "au parc d'attractions"
	case "salon":
		return "au salon de coiffure"
	case "zoo":
		return "au zoo"
	case "aqua":
		return "au centre aquatique"
	case "palais":
		return "au Palais des Douceurs"
	case "mine":
		return "la mine"
	case "bijouterie":
		return "la bijouterie"
	case "japon":
		return "au restaurant japonais"
	case "mer":
		return "au restaurant de la mer"
	case "grand":
		return "au Grand Restaurant"
	case "italien":
		return "au restaurant italien"
	case "aeroport":
		return "à l'aéroport"
	case "animalerie":
		return "à l'animalerie"
	}
	return "la ferme"
}

// farmItems : produits proposés à la ferme (ceux qui ont un étal).
func (g *Game) farmItems() []Item {
	var its []Item
	for _, s := range g.farm().Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	return its
}

// farmOrder : un habitant commande deux ou trois produits de la ferme.
func (g *Game) farmOrder() *Order {
	its := g.farmItems()
	if len(its) < 3 {
		return nil
	}
	// deux produits au hasard, parmi les plus récents de préférence
	who := g.orderPerson("ferme")
	o := &Order{Who: who, Left: orderTime, Total: orderTime, Fast: 60}
	k := 2
	if len(its) >= 6 && g.rng.Float64() < 0.4 {
		k = 3
	}
	used := map[Item]bool{}
	value := 0.0
	for len(o.Lines) < k {
		// biais vers la fin de la liste (produits plus élaborés)
		i := len(its) - 1 - int(math.Floor(math.Pow(g.rng.Float64(), 1.6)*float64(len(its))))
		it := its[max(0, min(len(its)-1, i))]
		if used[it] {
			continue
		}
		used[it] = true
		n := 5 + g.rng.Intn(8)
		o.Lines = append(o.Lines, OrderLine{It: it, N: n})
		value += Items[it].Price * float64(n)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// shopOrder : un particulier commande deux ou trois produits d'un lieu, à livrer
// dans ce lieu (nil : pas encore assez de produits).
func (g *Game) shopOrder(at string) *Order {
	c := g.Place(at)
	var its []Item
	for _, s := range c.Stations {
		if s.Kind == Shelf && s.Built && !s.NoSale {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	if at == "palais" && g.rng.Float64() < 0.25 {
		// (17/12) des chewing-gums, même ceux que le palais ne fait pas encore : pour amener à les ouvrir
		its = ChewingGums
	}
	if at == "sauciere" && g.rng.Float64() < 0.25 {
		its = SaucesSold // (25/12) toutes les sauces, même celles qu'on ne fait pas encore : pour amener à les ouvrir
	}
	if at == "pates" && g.rng.Float64() < 0.25 {
		its = PatesSold[1:] // (30/12) toutes les pâtes, même celles qu'on ne fait pas encore : pour amener à les ouvrir
	}
	who := g.orderPerson(at)
	o := &Order{Who: who, At: at, Left: orderTime, Total: orderTime, Fast: 60}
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
		n := 4 + g.rng.Intn(6)
		o.Lines = append(o.Lines, OrderLine{It: it, N: n})
		value += Items[it].Price * float64(n)
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// schoolTime : la cantine laisse plus de temps (beaucoup de pains).
const schoolTime = 600.0

// WhoFete : la fête de fin d'année de l'école (ses commandes au Palais des Douceurs : une douceur
// par personne, selon sa classe ; même cadeau que la cantine).
const WhoFete = "la fête de l'école"

// WhoMeres : la fête des mères de l'école (19/12 : ses commandes à la parfumerie, un cadeau par élève selon sa classe).
const WhoMeres = "la fête des mères (école)"

// WhoSpectacle : le spectacle de fin d'année de l'école (19/12 : ses commandes à la Maison de la Mode).
const WhoSpectacle = "le spectacle de l'école"

// schoolOrder : la cantine de l'école commande, dans cet atelier (boulangerie,
// crèmerie ou glacier), un produit pour chaque personne présente à l'école.
func (g *Game) schoolOrder(at string) *Order {
	// un produit par personne : primaire, collège, lycée, université, puis les adultes
	// (même si l'atelier ne sait pas encore le faire : la commande pousse à ouvrir la recette)
	if at == "creperie" {
		return g.schoolCrepes()
	}
	menu := map[string][]Item{
		"boulangerie": {Pain, Brioche, Croissant, PainChoco, PainMele},
		"cremerie":    {Lait, FromageBlanc, Yaourt, Fromage, Beurre},
		"glacier":     {SorbetFraise, SorbetMangue, SorbetAnanas, GlaceVanille, GlaceCafe},
		"palais":      {SucetteCerise, BonbonFraise, PFFraise, Truffes, TabNoir},                                               // (la fête de l'école : des douceurs)
		"mode":        {modeIt("tshirt_g"), modeIt("tshirt_fi"), modeIt("robe_fi"), modeIt("pantalon_g"), modeIt("chemise_f")}, // (le spectacle de fin d'année : un costume par élève ; les adultes, une chemise)
		"parfumerie":  {BougieMimosa, EdtViolette, EdtMimosa, EdtRose, BougieVanille},
		"papeterie":   {CahierDessin, CahierEcriture, TrousseCuir, LivreRelie, RamettePapier},
		"meubles":     {Chaise, Chaise, Chaise, Bureau, Etagere}, // (25/12, de nouvelles classes : une chaise par élève, un bureau par étudiant ; les adultes, une étagère) // (23/12, la rentrée : primaire, collège, lycée, université ; les adultes, une ramette)                                          // (la fête des mères : chaque élève offre un cadeau à sa maman)
	}[at]
	if at == "palais" && g.rng.Intn(3) == 0 { // (17/12 : une fois sur trois, des chewing-gums)
		menu = []Item{CGFraise, CGTutti, CGPomme, CGMenthe, CGCafe}
	}
	sc := g.Place("ecole")
	n := map[Item]int{}
	for _, st := range sc.Students {
		if st.Room == nil {
			continue
		}
		n[menu[st.Room.Level]]++
	}
	adult := menu[4]
	for _, r := range sc.Rooms {
		if r.built && sc.HasProf(r) {
			n[adult]++ // les profs
		}
	}
	n[adult] += len(sc.Workers) // les surveillants
	if g.Levels[sc.key("secretaire")] > 0 {
		n[adult]++ // la secrétaire
	}
	o := &Order{Who: "la cantine de l'école", At: at, Left: schoolTime, Total: schoolTime, Fast: 120}
	if at == "palais" {
		o.Who = WhoFete
	}
	if at == "parfumerie" {
		o.Who = WhoMeres
	}
	if at == "mode" {
		o.Who = WhoSpectacle
	}
	if at == "papeterie" {
		o.Who = WhoRentree
	}
	if at == "meubles" {
		o.Who = WhoClasses
	}
	value := 0.0
	for _, it := range menu {
		if n[it] > 0 {
			o.Lines = append(o.Lines, OrderLine{It: it, N: n[it]})
			value += Items[it].Price * float64(n[it])
		}
	}
	if len(o.Lines) == 0 {
		return nil
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// parcOrder : le parc d'attractions commande de quoi faire tourner ses stands (ceux qu'il a) : du
// maïs à la ferme (le pop-corn), du sucre en poudre à la ferme exotique (la barbe à
// papa), des glaces au glacier (le marchand de glaces), des crêpes nature à la crêperie (le
// stand de crêpes), des pizzas à la pizzeria (le food truck). Livrée : ses gains sont
// multipliés ; ratée : divisés par deux pendant 5 min.
// parcOrderAt : la commande du parc à livrer dans ce lieu (nil si le parc n'y commande rien).
func (g *Game) parcOrderAt(at string) *Order {
	for k := 0; k < 30; k++ {
		if o := g.parcOrder(); o != nil && o.At == at {
			return o
		}
	}
	return nil
}

func (g *Game) parcOrder() *Order {
	type cmd struct {
		at    string
		lines []OrderLine
	}
	// (30/11, demande : seulement pour les stands que le parc a ; avant, il commandait du sucre
	// sans avoir la barbe à papa)
	stand := func(id string) bool {
		pc := g.Place("parc")
		if pc == nil {
			return false
		}
		st := pc.Station("stand_" + id)
		return st != nil && st.Built
	}
	var cmds []cmd
	if stand("popcorn") {
		cmds = append(cmds, cmd{"ferme", []OrderLine{{It: Mais, N: 200}}})
	}
	if p := g.Place("exotique"); p != nil && p.Owned && stand("barbe") {
		cmds = append(cmds, cmd{"exotique", []OrderLine{{It: SucrePoudre, N: 50}}})
	}
	if p := g.Place("glacier"); p != nil && p.Owned && stand("glaces") {
		var ls []OrderLine
		for _, s := range p.Stations {
			if s.Kind == Shelf && !s.NoSale {
				ls = append(ls, OrderLine{It: s.Item, N: 10}) // (dix de chaque parfum)
			}
		}
		cmds = append(cmds, cmd{"glacier", ls})
	}
	if p := g.Place("creperie"); p != nil && p.Owned && stand("canards") {
		cmds = append(cmds, cmd{"creperie", []OrderLine{{It: CrepeNature, N: 100}}}) // (le stand de crêpes)
	}
	if p := g.Place("pizzeria"); p != nil && p.Owned && stand("foodtruck") {
		// (le food truck vend des pizzas : 10 de chaque sorte, même celles que la pizzeria
		// ne fait pas encore, pour amener le joueur à les ouvrir)
		var ls []OrderLine
		for _, it := range Pizzas {
			ls = append(ls, OrderLine{It: it, N: 10})
		}
		cmds = append(cmds, cmd{"pizzeria", ls})
	}
	if p := g.Place("palais"); p != nil && p.Owned && stand("barbe") { // (le stand de barbe à papa : des douceurs du palais)
		cmds = append(cmds, cmd{"palais", []OrderLine{{It: BarbePapa, N: 50}, {It: PommeAmour, N: 30}}})
		cmds = append(cmds, cmd{"palais", []OrderLine{{It: CGTutti, N: 40}, {It: CGFraise, N: 30}, {It: CGMenthe, N: 30}}}) // (17/12 : des chewing-gums)
	}
	if len(cmds) == 0 {
		return nil // (pas encore de stand : le parc ne commande rien)
	}
	c := cmds[g.rng.Intn(len(cmds))]
	return &Order{Who: "le parc d'attractions", At: c.at, Lines: c.lines, Left: schoolTime, Total: schoolTime, Fast: 180}
}

func (g *Game) finishOrder(at V) {
	o := g.Order
	g.Order = nil
	g.orderT = g.eventGap()
	g.Stats.Orders++
	if o.Gift != "" {
		express := o.FastLeft() > 0
		gift := g.giveGift(o, express)
		txt := tr.F("Commande livrée : {qui} !", "qui", tr.T(o.Who)) + GiftSep + tr.F("Cadeau : {cadeau}", "cadeau", gift)
		if express {
			txt = tr.F("Livraison express : {qui} !", "qui", tr.T(o.Who)) + GiftSep + tr.F("Cadeau doublé : {cadeau}", "cadeau", gift)
		}
		g.emit(Event{Kind: EvLevel, Pos: at, Text: txt})
		g.hist(o.Place(), 1, txt)
		return
	}
	gain, txt := o.Reward, "" // (ancienne commande d'une sauvegarde : payée en argent)
	if o.FastLeft() > 0 {
		gain *= 2
		txt = " " + tr.T("Livraison express : gain doublé !")
	}
	g.earnBonus(gain, at, o.Place())
	txt = tr.F("Commande livrée ({qui}) : +{prix} !", "qui", tr.T(o.Who), "prix", moneyText(gain)) + txt
	g.emit(Event{Kind: EvLevel, Pos: at, Text: txt})
	g.hist(o.Place(), 1, txt)
}

// schoolCrepes : la cantine commande des crêpes nature à la crêperie : une par élève
// du primaire, deux pour tous les autres (collège, lycée, université et adultes).
func (g *Game) schoolCrepes() *Order {
	sc := g.Place("ecole")
	n := 0
	for _, st := range sc.Students {
		if st.Room == nil {
			continue
		}
		if st.Room.Level == 0 {
			n++
		} else {
			n += 2
		}
	}
	for _, r := range sc.Rooms {
		if r.built && sc.HasProf(r) {
			n += 2 // les profs
		}
	}
	n += 2 * len(sc.Workers) // les surveillants
	if g.Levels[sc.key("secretaire")] > 0 {
		n += 2 // la secrétaire
	}
	if n == 0 {
		return nil
	}
	o := &Order{Who: "la cantine de l'école", At: "creperie", Left: schoolTime, Total: schoolTime, Fast: 120,
		Lines: []OrderLine{{It: CrepeNature, N: n}}}
	o.Reward = math.Round(Items[CrepeNature].Price*float64(n)*3/10) * 10
	return o
}
