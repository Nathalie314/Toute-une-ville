package sim

import "math"

// Les commandes du commissariat et de la prison (comme la cantine de l'école) : selon les gens
// présents, chacun selon son rang.
//
// Le commissariat (dès qu'il a son commissaire) :
//   boulangerie : brioche (commissaire), pain au chocolat (capitaines), croissant (lieutenants),
//                 baguette (voleurs en garde à vue : leur sandwich)
//   pâtisserie  : fraisier (commissaire), tarte au citron meringuée (capitaines), donuts (lieutenants ;
//                 7/12 : des éclairs au café avant)
//   ferme exotique : un café moulu par policier (la machine à café du commissariat)
//   pizzeria    : une pizza par personne : magret-figues-noix (commissaire), jambon-fromage
//                 (capitaines), 3 fromages (lieutenants), crème-saumon (voleurs en garde à vue)
//   livrée : les policiers coûtent 2 fois moins de points d'école (pub auprès de leurs amis) ;
//   ratée : 2 fois plus, pendant le temps du cadeau.
// La prison (dès qu'elle a son directeur) :
//   boulangerie : baguette (détenus), croissant (personnel), pain au chocolat (directeur)
//   crèmerie    : yaourt de vache, fromage de vache, fromage de brebis
//   boucherie   : steak haché, rôti de bœuf, foie gras        } seulement si la cantine
//   ferme       : pommes de terre, salade, fraises            } de la prison est ouverte
//   pizzeria    : une pizza par personne : crème-saumon (détenus), poulet-ananas (personnel),
//                 magret-figues-noix (directeur)
//   livrée : chaque besoin rempli retire 2 fois plus de points de récidive ; ratée : 2 fois moins.
// La caserne, à la pizzeria : magret-figues-noix (commandant), jambon-fromage (chargés de
// prévention), œuf-olives (pompiers).

const (
	whoPolice = "le commissariat"
	whoPrison = "la prison"
)

// policeCrew : le commissaire, les capitaines, les lieutenants.
func (g *Game) policeCrew() (chief, capt, lieut int) {
	if g.HasChief() {
		chief = 1
	}
	for n := 1; n <= PolOffices(); n++ {
		if g.PolOfficeOwned(n) && g.PolCaptain(n) {
			capt++
		}
	}
	return chief, capt, g.PolLieutenants()
}

// prisonCrew : les détenus, le personnel (surveillants, psy, assistant social), le directeur.
func (g *Game) prisonCrew() (inmates, staff, warden int) {
	inmates, _, _ = g.PrisonStats()
	for k := 1; k <= PrisCellN/2; k++ {
		if g.prisLv("surveillant_"+itoa(k)) > 0 {
			staff++
		}
	}
	staff += g.prisLv("psy") + g.prisLv("as")
	if g.HasWarden() {
		warden = 1
	}
	return
}

// crewOrder : une commande à partir de « tant de ce produit ».
func (g *Game) crewOrder(who, at string, lines [][2]int) *Order {
	o := &Order{Who: who, At: at, Left: schoolTime, Total: schoolTime, Fast: 120}
	value := 0.0
	for _, l := range lines {
		it, n := Item(l[0]), l[1]
		if n <= 0 {
			continue
		}
		merged := false
		for i := range o.Lines {
			if o.Lines[i].It == it {
				o.Lines[i].N += n
				merged = true
			}
		}
		if !merged {
			o.Lines = append(o.Lines, OrderLine{It: it, N: n})
		}
		value += Items[it].Price * float64(n)
	}
	if len(o.Lines) == 0 {
		return nil
	}
	o.Reward = math.Round(value*3/10) * 10
	return o
}

// policeOrder : la commande du commissariat dans ce lieu (nil : rien à y commander).
func (g *Game) policeOrder(at string) *Order {
	c, k, l := g.policeCrew()
	if c == 0 {
		return nil
	}
	switch at {
	case "boulangerie":
		return g.crewOrder(whoPolice, at, [][2]int{{int(Brioche), c}, {int(PainChoco), k}, {int(Croissant), l}, {int(Pain), g.InCustody()}})
	case "patisserie":
		return g.crewOrder(whoPolice, at, [][2]int{{int(Fraisier), c}, {int(TarteCitron), k}, {int(Donut), l}})
	case "exotique":
		return g.crewOrder(whoPolice, at, [][2]int{{int(CafeMoulu), c + k + l}})
	case "creperie": // deux crêpes par policier, une par voleur en garde à vue
		return g.crewOrder(whoPolice, at, [][2]int{{int(CrepeNature), 2*(c+k+l) + g.InCustody()}})
	case "palais": // truffes (commissaire), pralines (capitaines), caramels mous (lieutenants), sucres d'orge (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(Truffes), c}, {int(Pralines), k}, {int(CaramelMou), l}, {int(SucreOrge), g.InCustody()}})
	case "pizzeria": // une pizza par personne, selon son rang (les voleurs en garde à vue aussi)
		return g.crewOrder(whoPolice, at, [][2]int{{int(PizzaMagretFigue), c}, {int(PizzaJambon), k}, {int(Pizza3Fromages), l}, {int(PizzaCremeSaumon), g.InCustody()}})
	case "mode": // (19/12) les uniformes : costume (commissaire), chemise (capitaines), pantalon (lieutenants), pyjama (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(modeIt("costume")), c}, {int(modeIt("chemise_h")), k}, {int(modeIt("pantalon_h")), l}, {int(modeIt("pyjama_h")), g.InCustody()}})
	case "meubles": // (25/12) bureau (commissaire), fauteuils (capitaines), chaises (lieutenants), un lit par voleur en garde à vue
		return g.crewOrder(whoPolice, at, [][2]int{{int(Bureau), c}, {int(Fauteuil), k}, {int(Chaise), l}, {int(Lit), g.InCustody()}})
	case "papeterie": // (23/12) livre relié (commissaire), cahiers d'écriture (capitaines), ramettes (lieutenants), magazines (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(LivreRelie), c}, {int(CahierEcriture), k}, {int(RamettePapier), l}, {int(Magazine), g.InCustody()}})
	case "sylvi": // (22/12) pour chauffer le commissariat : bûches de chêne (commissaire), de hêtre (capitaines), granulés (lieutenants)
		return g.crewOrder(whoPolice, at, [][2]int{{int(BuchesChene), c}, {int(BuchesHetre), k}, {int(Granules), l}})
	case "grand": // (29/12) foie gras (commissaire), filet de bœuf (capitaines), steak frites (lieutenants), œufs mimosa (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(GrandDish(9)), c}, {int(GrandDish(10)), k}, {int(GrandDish(1)), l}, {int(GrandDish(0)), g.InCustody()}})
	case "mer": // (21/12) pavé de saumon (commissaire), tartare (capitaines), moules frites (lieutenants), brandade (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(MerDish(7)), c}, {int(MerDish(5)), k}, {int(MerDish(3)), l}, {int(MerDish(1)), g.InCustody()}})
	case "japon": // canard laqué (commissaire), brochette de bœuf (capitaines), sushi de thon (lieutenants), nems au porc (garde à vue)
		return g.crewOrder(whoPolice, at, [][2]int{{int(JapDish(7)), c}, {int(JapDish(6)), k}, {int(JapDish(4)), l}, {int(JapDish(12)), g.InCustody()}})
	}
	return nil
}

// prisonOrder : la commande de la prison dans ce lieu (nil : rien à y commander).
func (g *Game) prisonOrder(at string) *Order {
	in, st, w := g.prisonCrew()
	if w == 0 {
		return nil
	}
	cantine := g.prisLv("cantine") > 0
	switch at {
	case "boulangerie":
		return g.crewOrder(whoPrison, at, [][2]int{{int(Pain), in}, {int(Croissant), st}, {int(PainChoco), w}})
	case "cremerie":
		return g.crewOrder(whoPrison, at, [][2]int{{int(Yaourt), in}, {int(Fromage), st}, {int(FromageBrebis), w}})
	case "creperie": // deux crêpes par employé (le directeur compris), une par détenu
		return g.crewOrder(whoPrison, at, [][2]int{{int(CrepeNature), 2*(st+w) + in}})
	case "palais": // sucres d'orge (détenus), nougat (personnel), truffes (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(SucreOrge), in}, {int(Nougat), st}, {int(Truffes), w}})
	case "pizzeria": // une pizza par personne : détenus, personnel, directeur
		return g.crewOrder(whoPrison, at, [][2]int{{int(PizzaCremeSaumon), in}, {int(PizzaPouletAnanas), st}, {int(PizzaMagretFigue), w}})
	case "mode": // (19/12) pyjama (détenus), chemise (personnel), costume (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(modeIt("pyjama_h")), in}, {int(modeIt("chemise_h")), st}, {int(modeIt("costume")), w}})
	case "meubles": // (25/12) un lit par détenu, une chaise pour le personnel, un bureau pour le directeur
		return g.crewOrder(whoPrison, at, [][2]int{{int(Lit), in}, {int(Chaise), st}, {int(Bureau), w}})
	case "bricolage": // (24/12) l'atelier des détenus : planches et clous (détenus), marteaux (personnel), une scie (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(PlanchePin), in}, {int(Clous), in}, {int(Marteau), st}, {int(ScieOutil), w}})
	case "papeterie": // (23/12) cahiers d'écriture et crayons (détenus), magazines (personnel), livre relié (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(CahierEcriture), in}, {int(CrayonPapier), in}, {int(Magazine), st}, {int(LivreRelie), w}})
	case "sylvi": // (22/12) pour chauffer la prison : briquettes (détenus), bûches de hêtre (personnel), panier de bûches (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(Briquettes), in}, {int(BuchesHetre), st}, {int(PanierBuches), w}})
	case "grand": // (29/12) steak frites (détenus), cabillaud (personnel), filet de bœuf (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(GrandDish(1)), in}, {int(GrandDish(4)), st}, {int(GrandDish(10)), w}})
	case "mer": // (21/12) moules frites (détenus), brandade (personnel), pavé de saumon (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(MerDish(3)), in}, {int(MerDish(1)), st}, {int(MerDish(7)), w}})
	case "japon": // brochette de poulet (détenus), sushi de saumon (personnel), sashimi de thon (directeur)
		return g.crewOrder(whoPrison, at, [][2]int{{int(JapDish(2)), in}, {int(JapDish(3)), st}, {int(JapDish(1)), w}})
	case "boucherie":
		if cantine {
			return g.crewOrder(whoPrison, at, [][2]int{{int(SteakHache), in}, {int(RotiBoeuf), st}, {int(FoieGras), w}})
		}
	case "ferme":
		if cantine {
			return g.crewOrder(whoPrison, at, [][2]int{{int(PommeDeTerre), in}, {int(Chou), st}, {int(Fraise), w}})
		}
	}
	return nil
}

// PtsMult : le cadeau du commissariat sur le prix (en points d'école) des policiers.
func (g *Game) ptsMult(key string) float64 {
	if len(key) < len("commissariat.") || key[:len("commissariat.")] != "commissariat." {
		return 1
	}
	if g.Boosted("police", "") {
		return 1 / float64(g.Boost.Mul())
	}
	if g.Boosted("police_malus", "") {
		return 2
	}
	return 1
}

// reinsertMult : le cadeau de la prison sur ce que retire un besoin rempli.
func (g *Game) reinsertMult(lvl int) int {
	if g.Boosted("prison", "") {
		return lvl * g.Boost.Mul()
	}
	if g.Boosted("prison_malus", "") {
		return lvl / 2
	}
	return lvl
}

// whoCaserne : la caserne de pompiers (ses commandes : dès que son commandant est là).
const whoCaserne = "la caserne de pompiers"

// caserneCrew : le commandant, les chargés de prévention, les pompiers (les conducteurs des camions).
func (g *Game) caserneCrew() (chief, prev, drivers int) {
	if !g.HasCommander() {
		return 0, 0, 0
	}
	for k := 1; k <= CasOffN; k++ {
		if g.Levels["caserne.bureau_"+itoa(k)] > 0 && g.Levels["caserne.charge_"+itoa(k)] > 0 {
			prev++
		}
	}
	for k := 1; k <= CasTruckN; k++ {
		if g.TruckReady(k) {
			drivers++
		}
	}
	return 1, prev, drivers
}

// caserneOrder : la commande de la caserne dans ce lieu (le commandant, les chargés de prévention,
// les conducteurs des camions : chacun selon son rang ; nil : rien à y commander).
func (g *Game) caserneOrder(at string) *Order {
	c, pv, d := g.caserneCrew()
	if c == 0 {
		return nil
	}
	switch at {
	case "boulangerie":
		return g.crewOrder(whoCaserne, at, [][2]int{{int(Brioche), c}, {int(PainChoco), pv}, {int(Croissant), d}})
	case "cremerie":
		return g.crewOrder(whoCaserne, at, [][2]int{{int(FromageBrebis), c}, {int(FromageChevre), pv}, {int(Yaourt), d}})
	case "patisserie":
		return g.crewOrder(whoCaserne, at, [][2]int{{int(Fraisier), c}, {int(TarteCitron), pv}, {int(Gateau), d}})
	case "creperie": // deux crêpes par pompier, quel que soit son grade
		return g.crewOrder(whoCaserne, at, [][2]int{{int(CrepeNature), 2 * (c + pv + d)}})
	case "palais": // mendiants (commandant), orangettes (prévention), rochers coco (pompiers)
		return g.crewOrder(whoCaserne, at, [][2]int{{int(Mendiants), c}, {int(Orangettes), pv}, {int(RocherCoco), d}})
	case "pizzeria": // une pizza par pompier, selon son rang
		return g.crewOrder(whoCaserne, at, [][2]int{{int(PizzaMagretFigue), c}, {int(PizzaJambon), pv}, {int(PizzaOeufOlive), d}})
	case "mode": // (19/12) des bottes pour chaque pompier ; des gants de forgeron (ils résistent à la chaleur) pour ceux des camions
		return g.crewOrder(whoCaserne, at, [][2]int{{int(modeIt("bottes_h")), c + pv + d}, {int(modeIt("gants_forgeron")), d}})
	case "bricolage": // (24/12) une hache par pompier ; des pelles pour ceux des camions (les feux de forêt)
		return g.crewOrder(whoCaserne, at, [][2]int{{int(Hache), c + pv + d}, {int(Pelle), d}})
	case "filature": // (19/12) des cordes : deux par pompier
		return g.crewOrder(whoCaserne, at, [][2]int{{int(Corde), 2 * (c + pv + d)}})
	case "grand": // (29/12) filet de bœuf (commandant), homard (prévention), steak frites (pompiers)
		return g.crewOrder(whoCaserne, at, [][2]int{{int(GrandDish(10)), c}, {int(GrandDish(7)), pv}, {int(GrandDish(1)), d}})
	case "mer": // (21/12) pavé de saumon (commandant), tartare (prévention), moules frites (pompiers)
		return g.crewOrder(whoCaserne, at, [][2]int{{int(MerDish(7)), c}, {int(MerDish(5)), pv}, {int(MerDish(3)), d}})
	case "japon": // canard laqué (commandant), maki thon-avocat (prévention), brochette de bœuf (pompiers)
		return g.crewOrder(whoCaserne, at, [][2]int{{int(JapDish(7)), c}, {int(JapDish(10)), pv}, {int(JapDish(6)), d}})
	}
	return nil
}

// ppiMult : le cadeau de la caserne sur la vitesse des PPI.
func (g *Game) ppiMult() float64 {
	if g.Boosted("caserne", "") {
		return float64(g.Boost.Mul())
	}
	if g.Boosted("caserne_malus", "") {
		return 0.5
	}
	return 1
}
