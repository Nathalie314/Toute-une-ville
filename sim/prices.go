package sim

import (
	"math"
	"sort"
	"strings"
)

// La courbe des prix : un lieu coûte d'autant plus cher qu'il est loin sur la
// carte (MapOrder), à l'achat comme pour tout ce qu'on y achète (déblocages,
// employés, étals, drones, stocks, pousses…). Le but : inciter à ouvrir les
// lieux dans l'ordre de la carte, et qu'un nouveau lieu demande d'attendre.
//
// Les quatre premiers lieux (ferme, école, supermarché, crèmerie) gardent leurs
// prix : le début reste rapide. Ensuite, chaque lieu coûte 2 fois plus que le
// précédent : son prix d'achat (PlacePrice) et le prix total de son contenu
// (ContentTarget). Pour y arriver, tous les prix du lieu sont multipliés par un
// même coefficient (Place.Scale), calculé au lancement : l'équilibre interne
// du lieu (ce qui est cher, ce qui ne l'est pas) ne change pas.
//
// Pour que ça tienne avec les futurs lieux, ceux-ci devront rapporter plus
// (produits plus chers) : chaque lieu doit à peu près doubler les revenus.

const (
	scaleFrom   = 4       // premier rang dont les prix suivent la courbe (la ferme exotique)
	priceFrom   = 1000000 // prix d'achat du lieu de rang scaleFrom (25/12, la règle des gains : la crèmerie à 500 000 € et ma ferme, fictivement, à 125 000 € ; l'argent n'a pas d'unité : assez grand pour que les produits les moins chers vaillent une dizaine d'euros, sans centimes)
	scaleFactor = 2.0     // d'un lieu au suivant
	// refContent : le prix total du contenu de la crèmerie (lieu de rang scaleFrom-1) quand la
	// courbe a été équilibrée. Il est figé : ajouter quelque chose à la crèmerie (ses vitrines à
	// 100 produits avaient multiplié ce total par 85, et tous les prix à partir de la ferme
	// exotique avec lui) ne doit plus changer les prix des autres lieux.
	refContent = 15881319.0
	// oldCurve : le prix de la ferme exotique quand les prix écrits à la main de la caserne, de la prison et
	// de la bibliothèque l'ont été ; ils suivent la courbe d'aujourd'hui (× priceFrom / oldCurve).
	oldCurve = 500000.0
	// startRef : le prix de la crèmerie quand ceux de l'école et du supermarché l'ont été.
	startRef = 22000.0
)

// handScale : (25/12) coefficient des prix écrits à la main des lieux hors de la règle des paliers (0 : aucun).
func handScale(id string) float64 {
	switch id {
	case "ecole", "super", "perso", "mairie": // (26/12, signalé : les vêtements du personnage et le veilleur de nuit
		// étaient restés aux anciens prix, « bradés » : ils suivent l'échelle de l'école)
		return PlacePrice(scaleFrom) / scaleFactor / startRef
	case "caserne", "prison", "biblio":
		return priceFrom / oldCurve
	}
	return 0
}

// PlacePrice : prix d'achat d'un lieu de ce rang (0 : on garde son prix).
func PlacePrice(rank int) float64 {
	if rank < scaleFrom {
		return 0
	}
	return priceFrom * math.Pow(scaleFactor, float64(rank-scaleFrom))
}

// ContentTarget : prix total du contenu d'un lieu de ce rang, d'après celui du
// lieu de rang scaleFrom-1 (la crèmerie).
func ContentTarget(rank int, ref float64) float64 {
	return ref * math.Pow(scaleFactor, float64(rank-scaleFrom+1))
}

// LA RÈGLE DES PALIERS (21/11) : un joueur qui arrive dans un lieu doit pouvoir tout y
// débloquer avant de passer au lieu suivant, et pas beaucoup plus tôt. Pour chaque lieu à
// partir de la crèmerie, le total de ses déblocages (champs, machines, bateaux, bassins…)
// vaut palier × le prix du lieu suivant sur la carte ; le coefficient du lieu (Place.Scale) en
// découle, et il s'applique à tout ce qu'on y achète (employés, cases, drones, étals…).
//
// Avant, le coefficient venait du contenu total du lieu (tous les niveaux de tout), ce qui
// donnait des lieux 10 à 40 fois trop chers (la ferme exotique, le port) ou trop bon marché.
//
// Ajouter des marchandises à un lieu existant : les nouvelles doivent coûter plus cher, sans
// faire baisser les anciennes. On monte alors le budget du lieu (extension[id]) pour que son
// coefficient ne bouge pas ; TestPaliers (prices_test.go) vérifie les coefficients et que chaque
// lieu reste dans la norme (ce qui arriverait sinon : la règle ferait baisser les anciens prix).
const palier = 1.2

// palierFrom : premier rang soumis à la règle (la crèmerie ; la ferme et l'école, lieux de départ
// avec le tutoriel, gardent leurs prix ; le supermarché suit les lieux qui le fournissent :
// voir superPrices).
const palierFrom = 3

// extension : budget en plus d'un lieu agrandi après coup (1 : aucun).
var extension = map[string]float64{
	// le premier four de la boulangerie (800) et la rôtisserie (10 000) ne sont plus offerts (incendies) :
	// le budget du lieu grandit d'autant, ses autres prix ne bougent pas
	"boulangerie": 108800.0 / 108000,
	"boucherie":   900000.0 / 890000,
	// la glace à la menthe (14/12, la menthe de l'herboristerie) : 120 000 de plus ; les autres prix ne bougent pas
	"glacier": 742000.0 / 322000, // (17/12 : + la glace à la sapotille, 140 000 ; 18/12 : + la glace à la mûre, 160 000)
	// le séchoir à algues (4/12, la nori à la place des crabes) : 620 000 de plus au port
	"port": 8097000.0 / 7477000 * 1.284 / 1.072, // (19/12 : le parc à huîtres perlières)
	// les huit scooters (5/12, étape 3 de la pizzeria) : 569 000 de plus, les autres prix ne bougent pas
	"pizzeria": 2200000.0 / 1631000,
	// (19/12, la teinturerie) l'huilerie : la réserve de brou (190 000) ; le fleuriste : les réserves de dahlias et
	// d'iris (450 000 et 480 000) ; les autres prix ne bougent pas
	"huilerie": 1506000.0 / 1316000,
	// (19/12, la parfumerie) le fleuriste : les réserves de lys, de roses et de jasmin (500 000, 520 000, 540 000)
	"fleuriste": 5190130.0 / 2700130,
	// (19/12, la filature) la teinturerie : les réserves de rouge, de bleu et de jaune (520 000, 540 000, 560 000)
	"teinturerie": 5425100.0 / 3805100,
	// (19/12, la Maison de la Mode) la ferme d'élevage : les réserves de peaux (90 000, 100 000, 110 000) et leurs
	// drones (un quai de plus : un drone de plus possible par frigo)
	"elevage": 49.36 / 27.87,
	// (19/12, la Maison de la Mode) la filature : les réserves pour la Mode (tissus, pelotes, fils : 620 000, 640 000, 660 000)
	// (26/12, l'hôtel) : ses métiers à draps et à serviettes (680 000, 700 000)
	"filature": 7351471.7 / 4051216.9,
	// le rhum (7/12) : la réserve de canne à l'exotique (175 000), la palette de canne, le pressoir à
	// canne et l'alambic à rhum au domaine (460 000) ; les autres prix ne bougent pas
	// le sapotillier et la réserve de sève (12/2026) : 400 000 de plus, les autres prix ne bougent pas
	// les douze milk-shakes de la crèmerie (12/2026) : plus chers que le fromage de brebis ; pour rester dans la
	// norme (tout débloquer : 2,9 fois le lieu suivant), les machines d'avant coûtent 0,4 fois leur prix d'avant
	// (demande). Le coefficient ne bouge pas : 510 500 au lieu de 209 800 avant coefficient.
	// le milk-shake à la mûre (18/12) : la crèmerie était à la limite de la norme ; pour qu'il coûte plus que les
	// autres sans la dépasser, les milk-shakes montent de 1 400 en 1 400 (25 000 à 41 800) au lieu de 2 000
	"cremerie": 518200.0 / 209800,
	// les chewing-gums du palais (12/2026) : le four à chiclé et 14 machines, 5 960 000 de plus
	"palais":   11932000.0 / 5834000,                  // (18/12 : + la confiture de mûres, 140 000)
	"exotique": 1790000.0 / 1215000 * 0.9877 / 0.8073, // (19/12 : les hévéas de la Maison de la Mode, 400 000, et leur ouvrier)
	"domaine":  1311000.0 / 851000,
	// le donut et le cannelé (7/12) : 145 000 de plus, et l'éclair (40 000 → 62 000) et le fraisier
	// (60 000 → 70 000) montent en passant après le donut ; les autres prix ne bougent pas
	// la tarte à la sapotille (17/12, 100 000) ; la tarte aux mûres (18/12) : la pâtisserie était à la limite de la
	// norme ; pour qu'elle coûte plus que les autres sans la dépasser, toutes ses machines coûtent 0,85 fois leur
	// prix d'avant (comme la crèmerie et ses milk-shakes) ; le coefficient ne bouge pas
	"patisserie": 506600.0 / 204000,
	// l'argent (12/12) : sa grotte (trois sources) et sa fonderie, 183 000 de plus ; les autres prix ne bougent pas
	// le topaze et l'obsidienne (13/12) : deux grottes (trois sources chacune) et deux laveries ; les autres prix ne bougent pas
	// le platine (28/12/2026) : sa grotte et sa fonderie, après l'or ; les autres prix ne bougent pas
	"mine": 12563400.0 / 12380400 * 17725428 / 12575449 * 18152405.222048 / 17753090.403826,
	// la zone de l'argent (12/12, ses dix bijoutiers) et la zone de l'or, qui s'achète désormais : 558 de plus
	// (sans coefficient) ; les autres prix ne bougent pas
	// les zones du topaze et de l'obsidienne (13/12, leurs bijoutiers) : les autres prix ne bougent pas
	// la théière du restaurant japonais (14/12, le thé de la ferme exotique) : 1 600 000 de plus ; les autres prix ne bougent pas
	"japon": 7244769.647305448 / 5644769.647305448,
	// (23/12, la papeterie) le sylviculteur : la forêt à papier, le tour à bols, les jouets, les crayons (510 000 à 570 000)
	// (24/12, le bricolage) le bois d'œuvre : les pins et les réserves du bricolage (280 000)
	// (25/12, le magasin de meubles) les bois rares (teck, acajou, ébène : 590 000 à 630 000) ; pour rester dans la norme,
	// tous les achats du sylviculteur coûtent 0,7 fois leur prix d'avant (demande : « diminue les prix des autres arbres »)
	"sylvi":      4153785.2 / 1664530,
	"bijouterie": 53941.728515625 / 53383.740234375 * 76040.594 / 53951.938 * 1.179e7 / 7.121e6 * 126922.347171 / 125815.677590, // (19/12 : la zone des perles ; 28/12/2026 : celle du platine)
}

// extCost : le prix (avant coefficient) de l'achat n° i sur n d'un lieu dont les achats montent de lo à hi ; les
// added derniers, ajoutés après coup, coûtent chacun 10 % de plus que celui d'avant (les prix d'avant ne bougent
// pas ; le lieu reste dans la norme de TestPaliers).
func extCost(lo, hi float64, i, n, added int) float64 { return extCostStep(lo, hi, i, n, added, 1.1) }

// extCostStep : de même, chaque achat ajouté coûtant step fois celui d'avant (le bricolage : 2 %, pour rester
// dans la norme).
func extCostStep(lo, hi float64, i, n, added int, step float64) float64 {
	if j := i - (n - added - 1); j > 0 {
		return niceRound(hi * math.Pow(step, float64(j)))
	}
	return niceRound(lo * math.Pow(hi/lo, float64(i)/float64(n-added-1)))
}

// extRatio : le budget de ces achats avec les added derniers, sur celui d'avant (extension).
func extRatio(lo, hi float64, n, added int, step float64) float64 {
	all, old := 0.0, 0.0
	for i := 0; i < n; i++ {
		c := extCostStep(lo, hi, i, n, added, step)
		all += c
		if i < n-added {
			old += c
		}
	}
	return all / old
}

func init() {
	// (31/12, le cirque) la Mode : les six costumes de scène de la haute couture, plus chers que la robe de mariée ;
	// la parfumerie : ses quatre fards ; le bricolage : ses cinq accessoires (extCost ; le bricolage était déjà au
	// bout de sa norme : +2 % de l'un au suivant, et seulement cinq)
	extension["mode"] = extRatio(8000, 3e6, len(modeUnlocks()), len(CirqCostumes), 1.1)
	extension["parfumerie"] = extRatio(5000, 500000, len(parfUnlocks), len(CirqFards), 1.1)
	extension["bricolage"] = extRatio(5000, 500000, len(bricoUnlocks), len(CirqAccs), 1.02)
}

// nextPrice : le prix du lieu qui suit sur la carte (pour le dernier : deux fois le sien).
func nextPrice(r int) float64 { return PlacePrice(r + 1) }

// niceRound : un prix arrondi à 3 chiffres (51 234 → 51 200).
func niceRound(v float64) float64 {
	if v < 1000 {
		return math.Round(v)
	}
	e := math.Pow(10, math.Floor(math.Log10(v))-2)
	return math.Round(v/e) * e
}

// scaleOf : coefficient des prix d'un lieu (1 si rien).
func (g *Game) scaleOf(id string) float64 {
	if p := g.Place(id); p != nil && p.Scale > 0 {
		return p.Scale
	}
	return 1
}

// keyScale : coefficient des prix d'une amélioration, d'après le lieu de sa clé
// (« exotique.ouvriers_cafe » → la ferme exotique).
func (g *Game) keyScale(key string) float64 {
	id, _, ok := strings.Cut(key, ".")
	if !ok {
		return 1
	}
	if id == "perso" || id == "mairie" { // (le personnage et la mairie : toute la ville, pas un lieu)
		return handScale(id)
	}
	return g.scaleOf(id)
}

// rawCost : prix d'un niveau sans aucun coefficient.
func (u *Upgrade) rawCost(lvl int) float64 {
	if lvl < len(u.Costs) {
		return u.Costs[lvl]
	}
	return math.Round(u.Base * math.Pow(u.Mult, float64(lvl)))
}

// rawPlantCost : prix de la pousse n° k+1 d'un champ, sans coefficient.
// (25/12 : d'après le prix écrit à la main du produit : le prix d'achat suit la règle des paliers, pas la règle des
// gains, qui change les prix de vente)
func (s *Station) rawPlantCost(k int) float64 {
	v := Items[s.Item].Price
	if handPrices != nil {
		v = handPrices[s.Item]
	}
	if s.Column {
		return math.Round(v * 12 * math.Pow(1.4, float64(k-1)))
	}
	return math.Round(v * math.Pow(1.18, float64(k-1)))
}

// contentCost : prix de tout ce qu'on peut acheter dans un lieu (sans coefficient) :
// déblocages, améliorations posées au sol (tous les niveaux), niveaux et stocks
// des bâtiments, pousses des champs.
func (p *Place) contentCost() float64 {
	sum := 0.0
	for _, u := range p.Unlocks {
		sum += u.Cost
	}
	seen := map[string]bool{}
	var ups []*Upgrade
	for _, sp := range p.Spots {
		if u := p.SpotUpgrade(sp); u != nil && !seen[u.Key] {
			seen[u.Key] = true
			ups = append(ups, u)
		}
	}
	for _, s := range p.Stations {
		if s.Upgradable() {
			ups = append(ups, p.StationUpgrade(s))
		}
		if s.Stockable() {
			ups = append(ups, p.StockUpgrade(s))
		}
		if s.Kind == Field {
			for k := 1; k < len(s.Slots); k++ {
				sum += s.rawPlantCost(k)
			}
		}
	}
	for _, u := range ups {
		for l := 0; l < u.Max && l < 60; l++ {
			sum += u.rawCost(l)
		}
	}
	return sum
}

// applyMapPrices : fixe le coefficient, le prix d'achat et les déblocages de
// chaque lieu selon son rang sur la carte (après fixRayonCosts : les rayons du
// supermarché, 3e lieu, gardent leurs prix).
func (g *Game) applyMapPrices() {
	ref := refContent
	for _, p := range g.Places {
		r := PriceRank(p.ID)
		if p.ID == "ferme" { // (25/12 : ma ferme suit aussi la règle des paliers, avec son prix fictif ; le lieu suivant,
			// le supermarché, vaut fictivement le double : tout y débloquer coûte 1,2 fois ce prix)
			raw := 0.0
			for _, u := range p.Unlocks {
				raw += u.Cost
			}
			if raw > 0 {
				p.Scale = palier * 2 * FarmVirtualPrice() / raw
				for _, u := range p.Unlocks {
					u.Cost = niceRound(u.Cost * p.Scale)
				}
				for _, s := range p.Stations {
					s.scale = p.Scale
				}
				p.farmStaffRule()
			}
			continue
		}
		if k := handScale(p.ID); k > 0 { // (25/12 : les prix écrits à la main suivent la courbe)
			p.Scale = k
			for _, u := range p.Unlocks {
				u.Cost = niceRound(u.Cost * k)
			}
			for _, s := range p.Stations {
				s.scale = k
			}
			if p.ID == "super" { // (comme ma ferme : la moitié de la crèmerie… qui en vaut, elle, la moitié de la
				// ferme exotique)
				p.Price = PlacePrice(scaleFrom) / 4
			} else {
				p.Price = niceRound(p.Price * k)
			}
			continue
		}
		if r < palierFrom || ref <= 0 {
			continue
		}
		raw := 0.0 // les déblocages, sans coefficient
		for _, u := range p.Unlocks {
			raw += u.Cost
		}
		if raw > 0 {
			k := palier
			if e, ok := extension[p.ID]; ok {
				k *= e
			}
			p.Scale = k * nextPrice(r) / raw
		} else if c := p.contentCost(); c > 0 {
			p.Scale = ContentTarget(r, ref) / c
		} else {
			continue
		}
		if r >= scaleFrom {
			p.Price = PlacePrice(r)
		} else {
			p.Price = PlacePrice(scaleFrom) / scaleFactor // (25/12 : la crèmerie suit la courbe, 25 000 ; elle gardait ses 22 000 d'avant la règle)
		}
		for _, u := range p.Unlocks {
			u.Cost = niceRound(u.Cost * p.Scale)
		}
		for _, s := range p.Stations {
			s.scale = p.Scale
		}
		p.capStaff()
	}
}

// isStaffKey : une amélioration qui embauche des employés de production (pas la caissière).
func isStaffKey(id string) bool {
	return id == "ouvriers" || strings.HasPrefix(id, "ouvriers_") || id == "serveurs"
}

// capStaff : LA RÈGLE DES EMPLOYÉS (29/11, demande : les serveurs du glacier coûtaient
// jusqu'à 35 fois sa plus chère machine). Les employés d'un lieu, du moins cher au plus
// cher, coûtent chacun au plus la moitié de la machine (déblocage) de même rang, du moins
// cher au plus cher (au-delà de la dernière machine : la moitié de la dernière). Leurs prix
// ne montent jamais : seuls les trop chers baissent. Suit le coefficient du lieu.
func (p *Place) capStaff() {
	var machines []float64
	for _, u := range p.Unlocks {
		if u.Cost > 0 {
			machines = append(machines, u.Cost)
		}
	}
	if len(machines) == 0 || p.Scale <= 0 {
		return
	}
	sort.Float64s(machines)
	type lv struct {
		u *Upgrade
		l int
	}
	var all []lv
	for _, u := range p.PlaceUpgrades() {
		id := strings.TrimPrefix(u.Key, p.ID+".")
		if u.Pts != "" || !isStaffKey(id) {
			continue
		}
		c := make([]float64, u.Max) // (une copie : les listes de prix sont partagées entre les parties)
		for l := range c {
			c[l] = u.rawCost(l)
		}
		u.Costs = c
		for l := range c {
			all = append(all, lv{u, l})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].u.Costs[all[i].l] < all[j].u.Costs[all[j].l] })
	for j, e := range all {
		m := machines[min(j, len(machines)-1)] / 2 / p.Scale
		if e.u.Costs[e.l] > m {
			e.u.Costs[e.l] = m
		}
	}
}

// scale1 : coefficient des prix du lieu (1 si rien).
func (p *Place) scale1() float64 {
	if p.Scale > 0 {
		return p.Scale
	}
	return 1
}

// farmStaffRule : (26/12, signalé : « Les prix des ouvriers du maïs sont surprenants. Très peu cher. Puis très peu
// cher. Puis super méga cher. » ; réponse : « ok » pour la règle des autres lieux) à ma ferme, chaque ouvrier coûte la
// moitié de ce qu'il fait tourner : dans son équipe, le n-ième ouvrier, la moitié de la n-ième installation, de la
// moins chère à la plus chère (au-delà : la dernière). Un champ offert compte pour le prix de toutes ses pousses.
func (p *Place) farmStaffRule() {
	for _, t := range FarmTeams {
		in := map[Item]bool{}
		for _, it := range t.Items {
			in[it] = true
		}
		var costs []float64
		for _, s := range p.Stations {
			if s.Kind != Field && s.Kind != Machine && s.Kind != Animal || !in[s.Item] {
				continue
			}
			c := 0.0
			if u := p.unlock(s.Unlock); s.Unlock != "" && u != nil {
				c = u.Cost
			}
			if c <= 0 && s.Kind == Field { // (le champ offert : ses pousses)
				for k := 1; k < len(s.Slots); k++ {
					c += s.rawPlantCost(k) * p.scale1()
				}
			}
			if c > 0 {
				costs = append(costs, c)
			}
		}
		if len(costs) == 0 {
			continue
		}
		sort.Float64s(costs)
		for _, u := range p.PlaceUpgrades() {
			if u.Key != p.key(teamKey(t.ID)) {
				continue
			}
			c := make([]float64, u.Max)
			for l := range c {
				c[l] = niceRound(costs[min(l, len(costs)-1)]/2) / p.scale1()
			}
			u.Costs = c
		}
	}
}
