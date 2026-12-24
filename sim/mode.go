package sim

import (
	"math"
	"math/rand"
	"sort"
	"strings"

	"ville/tr"
)

// LA MAISON DE LA MODE (19/12, après la filature ; en anglais The Fashion House). Le bout de la chaîne du textile :
// la filature fait le tissu, la Mode en fait des vêtements. Un lieu immense, quatre maisons côte à côte, chacune
// avec son entrée, sa caisse, sa boutique et ses employés :
//
//   les vêtements     : tissés (tee-shirts, shorts, pyjamas, pantalons, chemises, robes), tricotés (pulls, bonnet,
//                       écharpe, gants, cachemire), en cuir (pantalons, vestes), pour homme, femme, garçon et fille ;
//                       des cabines d'essayage et un grand miroir
//   les chaussures    : sandalettes, bottes, bottines, chaussures de ville, mocassins (homme, femme, enfant) ;
//                       des bancs pour les essayer, un miroir
//   la maroquinerie   : porte-clés, porte-monnaie, ceinture, laisse et collier de chien, trousses, gants, tablier
//                       de forgeron, cravache, harnais et selle de cheval, bracelet, sac à main ; un miroir
//   la haute couture  : foulard, cravate, manteaux, costume, robe de soirée, robe de mariée ; des cabines, le podium
//                       des défilés
//
// En haut, l'atelier du cuir (tanneries, mégisserie, semellerie) et les palettes de tout ce qui arrive : les tissus,
// les pelotes, le fil de soie et la corde de la filature, les peaux de la ferme d'élevage, le sel du port, le latex
// des hévéas de la ferme exotique (en camion, en bateau) ; le cuivre et l'argent de la mine, par le train des
// bijoux, qui pousse jusqu'ici. Le cuivre pour les premiers articles, l'argent pour les plus beaux.
// Au milieu, le tapis roulant (une boucle à travers les quatre ateliers) ; les machines de chaque maison sont de
// part et d'autre (deux rangées), chacune son tapis à acheter. En bas, les boutiques.
// Commandes : particuliers, mariages, hôpital (pyjamas), commissariat, caserne, prison (uniformes), école (le
// spectacle de fin d'année) ; voleurs ; incendie (la tannerie chauffe, le tissu brûle) ; défilés de mode.

const (
	// les matières de l'atelier du cuir
	PeauVache = ModeFirst + iota
	PeauVeau
	PeauMouton
	Latex
	Cuir
	CuirVeau
	PeauLainee
	Semelle
	ModeProdFirst // le premier produit vendu (puis tous les autres, dans l'ordre de modeMaisons)
)

// modeNProds : le nombre de produits (items.go : NItems).
const modeNProds = 71

// ModeProd : un produit (une machine, une vitrine).
type ModeProd struct {
	ID, Name string
	In       []Item
	T        float64
	Yield    int
}

// ModeMaison : une des quatre maisons.
type ModeMaison struct {
	ID, Name, Short string // (Short : le nom de l'espace de ses employés)
	Worker          string // (son employé)
	Prods           []ModeProd
	Try             int // 0 : un miroir ; 1 : des cabines d'essayage ; 2 : des bancs (les chaussures)
}

// ModeMaisons : les quatre maisons, de gauche à droite ; dans chacune, les produits dans l'ordre des achats.
var ModeMaisons = []ModeMaison{
	{ID: "vetements", Name: "Les vêtements", Short: "Vêtements", Worker: "Couturière", Try: 1, Prods: []ModeProd{
		{"tshirt_h", "Tee-shirt homme", []Item{ToileCoton}, 4, 2}, {"tshirt_f", "Tee-shirt femme", []Item{ToileCoton}, 4, 2},
		{"tshirt_g", "Tee-shirt garçon", []Item{ToileCoton}, 4, 2}, {"tshirt_fi", "Tee-shirt fille", []Item{ToileCoton}, 4, 2},
		{"short_h", "Short homme", []Item{ToileLin}, 4, 2}, {"short_f", "Short femme", []Item{ToileLin}, 4, 2},
		{"short_g", "Short garçon", []Item{ToileLin}, 4, 2}, {"short_fi", "Short fille", []Item{ToileLin}, 4, 2},
		{"pyjama_h", "Pyjama homme", []Item{ToileCoton}, 4.5, 1}, {"pyjama_f", "Pyjama femme", []Item{ToileCoton}, 4.5, 1},
		{"pyjama_g", "Pyjama garçon", []Item{ToileCoton}, 4.5, 1}, {"pyjama_fi", "Pyjama fille", []Item{ToileCoton}, 4.5, 1},
		{"pantalon_h", "Pantalon homme", []Item{ToileChanvre, LingotCuivre}, 5, 2}, {"pantalon_f", "Pantalon femme", []Item{ToileChanvre, LingotCuivre}, 5, 2},
		{"pantalon_g", "Pantalon garçon", []Item{ToileChanvre, LingotCuivre}, 5, 2}, {"pantalon_fi", "Pantalon fille", []Item{ToileChanvre, LingotCuivre}, 5, 2},
		{"chemise_h", "Chemise homme", []Item{ToileLin, LingotCuivre}, 5, 2}, {"chemise_f", "Chemise femme", []Item{ToileLin, LingotCuivre}, 5, 2},
		{"robe_f", "Robe femme", []Item{ToileLin, FilSoie}, 5.5, 1}, {"robe_fi", "Robe fille", []Item{ToileLin, FilSoie}, 5.5, 1},
		{"pull_h", "Pull en laine homme", []Item{PeloteLaine}, 5, 1}, {"pull_f", "Pull en laine femme", []Item{PeloteRouge}, 5, 1},
		{"pull_g", "Pull en laine garçon", []Item{PeloteBleue}, 5, 1}, {"pull_fi", "Pull en laine fille", []Item{PeloteJaune}, 5, 1},
		{"bonnet", "Bonnet", []Item{PeloteBleue}, 4, 2}, {"echarpe", "Écharpe", []Item{PeloteRouge, PeloteJaune}, 4.5, 1},
		{"gants_angora", "Gants en angora", []Item{PeloteAngora}, 5, 1},
		{"pull_cachemire_h", "Pull en cachemire homme", []Item{PeloteCachemire}, 6, 1}, {"pull_cachemire_f", "Pull en cachemire femme", []Item{PeloteCachemire}, 6, 1},
		{"pantalon_cuir_h", "Pantalon en cuir homme", []Item{Cuir, LingotCuivre}, 6, 1}, {"pantalon_cuir_f", "Pantalon en cuir femme", []Item{Cuir, LingotCuivre}, 6, 1},
		{"veste_cuir_h", "Veste en cuir homme", []Item{Cuir, PeauLainee, LingotCuivre}, 7, 1}, {"veste_cuir_f", "Veste en cuir femme", []Item{Cuir, PeauLainee, LingotCuivre}, 7, 1},
	}},
	{ID: "chaussures", Name: "Les chaussures", Short: "Chaussures", Worker: "Cordonnier", Try: 2, Prods: []ModeProd{
		{"sandalettes_e", "Sandalettes enfant", []Item{Cuir, Semelle}, 4.5, 1}, {"sandalettes_f", "Sandalettes femme", []Item{Cuir, Semelle}, 4.5, 1},
		{"bottes_e", "Bottes enfant", []Item{Cuir, Semelle, PeauLainee}, 5, 1}, {"bottines_e", "Bottines enfant", []Item{Cuir, Semelle, LingotCuivre}, 5, 1},
		{"ville_e", "Chaussures de ville enfant", []Item{CuirVeau, Semelle}, 5, 1}, {"bottines_f", "Bottines femme", []Item{CuirVeau, Semelle, LingotCuivre}, 5.5, 1},
		{"mocassins_h", "Mocassins homme", []Item{CuirVeau, FilSoie}, 5.5, 1}, {"mocassins_f", "Mocassins femme", []Item{CuirVeau, FilSoie}, 5.5, 1},
		{"bottes_h", "Bottes homme", []Item{Cuir, Semelle, PeauLainee}, 6, 1}, {"bottes_f", "Bottes femme", []Item{Cuir, Semelle, PeauLainee}, 6, 1},
		{"ville_h", "Chaussures de ville homme", []Item{CuirVeau, Semelle, LingotCuivre}, 6.5, 1}, {"ville_f", "Chaussures de ville femme", []Item{CuirVeau, Semelle, LingotArgent}, 6.5, 1},
	}},
	{ID: "maroquinerie", Name: "La maroquinerie", Short: "Maroquinerie", Worker: "Maroquinier", Prods: []ModeProd{
		{"porte_cles", "Porte-clés", []Item{Cuir, LingotCuivre}, 3.5, 2}, {"porte_monnaie", "Porte-monnaie", []Item{Cuir, LingotCuivre}, 4, 2},
		{"porte_cartes", "Porte-cartes", []Item{CuirVeau}, 4, 2}, {"trousse_ecolier", "Trousse d'écolier", []Item{ToileChanvre, Cuir, LingotCuivre}, 4.5, 1},
		{"gants_jardin", "Gants de jardinage", []Item{Cuir, ToileCoton}, 4.5, 1}, {"ceinture", "Ceinture", []Item{Cuir, LingotCuivre}, 4.5, 1},
		{"laisse", "Laisse", []Item{Cuir, Corde}, 4.5, 1}, {"collier_chien", "Collier de chien", []Item{Cuir, LingotCuivre}, 5, 1},
		{"museliere", "Muselière pour chien", []Item{Cuir, LingotCuivre}, 5, 1}, {"portefeuille", "Portefeuille", []Item{CuirVeau, FilSoie}, 5, 1},
		{"trousse_voyage", "Trousse de voyage", []Item{Cuir, ToileLin, LingotCuivre}, 5.5, 1}, {"tablier_forgeron", "Tablier de forgeron", []Item{Cuir, Corde}, 5.5, 1},
		{"gants_forgeron", "Gants de forgeron", []Item{Cuir, PeauLainee}, 5.5, 1}, {"cravache", "Cravache", []Item{Cuir, Corde, LingotCuivre}, 6, 1},
		{"gants_jolis", "Gants de soirée", []Item{CuirVeau, FilSoie}, 6, 1}, {"bracelet_cuir", "Bracelet en cuir et argent", []Item{Cuir, LingotArgent}, 6, 1},
		{"harnais", "Harnais de cheval", []Item{Cuir, Corde, LingotArgent}, 7, 1}, {"sac_main", "Sac à main", []Item{CuirVeau, Soie, LingotArgent}, 7, 1},
		{"selle", "Selle de cheval", []Item{Cuir, PeauLainee, LingotArgent}, 8, 1},
	}},
	{ID: "couture", Name: "La haute couture", Short: "Haute couture", Worker: "Modéliste", Try: 1, Prods: []ModeProd{
		{"foulard", "Foulard de soie", []Item{SoieTeinte}, 5, 1}, {"cravate", "Cravate de soie", []Item{Soie, FilSoie}, 5, 1},
		{"manteau_h", "Manteau homme", []Item{DrapLaine, FilSoie, LingotCuivre}, 7, 1}, {"manteau_f", "Manteau femme", []Item{DrapLaine, FilSoie, LingotArgent}, 7, 1},
		{"costume", "Costume trois-pièces", []Item{DrapLaine, Soie, LingotArgent}, 8, 1}, {"robe_soiree", "Robe de soirée", []Item{SoieTeinte, FilSoie, Perle}, 9, 1},
		{"robe_mariee", "Robe de mariée", []Item{Soie, FilSoie, Perle}, 10, 1},
		// (31/12, le cirque) les costumes de scène, après la robe de mariée (leurs objets : CirqFirst…, ModeProdItem)
		{"cost_clown", "Costume de clown", []Item{ToileCoton, PeloteRouge}, 6, 1}, {"cost_arlequin", "Costume d'arlequin", []Item{ToileCoton, SoieTeinte}, 6.5, 1},
		{"justaucorps", "Justaucorps", []Item{ToileLin, FilSoie}, 6.5, 1}, {"justau_paillettes", "Justaucorps à paillettes", []Item{SoieTeinte, LingotArgent}, 7.5, 1},
		{"habit_magicien", "Habit de magicien", []Item{DrapLaine, Soie}, 8, 1}, {"tenue_feu", "Tenue de cracheur de feu", []Item{Cuir, ToileChanvre}, 8, 1},
	}},
}

// modeCuir : l'atelier du cuir (en haut, avec les palettes).
var modeCuir = []teintTable{
	{"tannerie", "Tannerie", Cuir, []Item{PeauVache, Sel}, 5},
	{"tannerie_veau", "Tannerie : veau", CuirVeau, []Item{PeauVeau, Sel}, 5},
	{"megisserie", "Mégisserie", PeauLainee, []Item{PeauMouton, Sel}, 5},
	{"semellerie", "Semellerie", Semelle, []Item{Latex}, 4},
}

// modeCuirYield : une peau donne de quoi faire plusieurs articles (un bain de latex, plusieurs paires de semelles).
var modeCuirYield = map[string]int{"tannerie": 6, "tannerie_veau": 4, "megisserie": 3, "semellerie": 4}

// ModeSupplies : ce qui arrive d'ailleurs (une palette chacun), et d'où.
var ModeSupplies = []Item{ToileCoton, ToileLin, ToileChanvre, LingotCuivre, FilSoie, PeloteLaine, PeloteRouge, PeloteBleue, PeloteJaune,
	PeloteAngora, PeloteCachemire, PeauVache, Sel, PeauMouton, PeauVeau, Latex, Corde, LingotArgent, Soie, SoieTeinte, DrapLaine, Perle} // (19/12 : les perles du port, robes de soirée et de mariée)

// ModeFromFil : ce que la filature envoie (ses réserves pour la Mode).
var ModeFromFil = []Item{ToileCoton, ToileLin, ToileChanvre, DrapLaine, Soie, SoieTeinte, PeloteLaine, PeloteRouge, PeloteBleue,
	PeloteJaune, PeloteAngora, PeloteCachemire, FilSoie, Corde}

// ModeBase : le prix du premier produit (le tee-shirt homme) ; +5,5 % d'un produit au suivant.
const ModeBase = 9e7

// Géométrie.
const (
	ModeColW  = 520.0  // une colonne de deux machines (une au-dessus du tapis, une dessous)
	ModeHall  = 760.0  // à gauche de chaque maison : sa caisse, sa porte, ses embauches
	ModeX0    = 200.0  // le bord gauche de la première maison
	ModeTop   = -820.0 // le haut du lieu
	ModeTrain = -720.0 // la voie du train des bijoux (derrière l'atelier du cuir)
	ModeSupY  = -440.0 // le haut de la rangée du haut (atelier du cuir, palettes)
	ModeRowA  = 90.0   // le haut des machines au-dessus du tapis
	ModeTryY  = 1350.0 // les cabines et les miroirs, au fond de chaque boutique
	modeTryT  = 3.0    // secondes dans une cabine (sur un banc)
	modeMirT  = 1.6    // secondes devant le miroir
	modeDefT  = 90.0   // un défilé dure…
	modeDefFx = 3.0    // … et fait venir trois fois plus de monde
)

// ModeCols : les colonnes d'une maison.
func ModeCols(m int) int { return (len(ModeMaisons[m].Prods) + 1) / 2 }

// ModeHallX : le bord gauche de la maison m (son entrée, sa caisse).
func ModeHallX(m int) float64 {
	x := ModeX0
	for k := 0; k < m; k++ {
		x += ModeHall + float64(ModeCols(k))*ModeColW
	}
	return x
}

// ModeColsX : le bord gauche des machines de la maison m ; ModeEndX : son bord droit.
func ModeColsX(m int) float64 { return ModeHallX(m) + ModeHall }
func ModeEndX(m int) float64  { return ModeColsX(m) + float64(ModeCols(m))*ModeColW }

// ModeW : la largeur du lieu.
var ModeW = ModeEndX(len(ModeMaisons)-1) + 700

// modeSlotW : (31/12) la rangée du haut garde la largeur d'avant les costumes de scène (l'atelier du cuir et les
// palettes ne s'écartent pas : les tanneurs auraient plus loin à marcher).
var modeSlotW = ModeW - float64((len(ModeMaisons[3].Prods)+1)/2-(modeCoutureN+1)/2)*ModeColW

// ModeDoorX : la porte de la maison m.
func ModeDoorX(m int) float64 { return ModeHallX(m) + 560 }

// modeCoutureN : les produits de la haute couture d'avant le cirque (ensuite, les costumes de scène, dont les objets
// sont au bout de la liste : CirqCostumes).
const modeCoutureN = 7

// ModeProdItem : le produit n° k de la maison m.
func ModeProdItem(m, k int) Item {
	if m == 3 && k >= modeCoutureN {
		return CirqCostumes[k-modeCoutureN]
	}
	it := ModeProdFirst
	for i := 0; i < m; i++ {
		it += Item(len(ModeMaisons[i].Prods))
	}
	return it + Item(k)
}

// ModeMaisonOf : la maison d'un produit (-1 : ce n'en est pas un).
func ModeMaisonOf(it Item) int {
	if it >= CostClown && it <= TenueFeu {
		return 3
	}
	for m := range ModeMaisons {
		n := len(ModeMaisons[m].Prods)
		if m == 3 {
			n = modeCoutureN // (les costumes de scène : plus haut)
		}
		if it >= ModeProdItem(m, 0) && it < ModeProdItem(m, 0)+Item(n) {
			return m
		}
	}
	return -1
}

// modeMachineAt : la place d'une machine (colonne, au-dessus ou au-dessous du tapis).
func modeMachineAt(m, k int) (cx float64, top bool) {
	return ModeColsX(m) + (float64(k/2)+0.5)*ModeColW, k%2 == 0
}

// ModeTryAt : les cabines (bancs, miroirs) d'une maison : une tous les 1 600 environ.
func ModeTryAt(m int) []V {
	x0, x1 := ModeColsX(m)+300, ModeEndX(m)-200
	n := max(1, int((x1-x0)/1600)+1)
	var out []V
	for i := 0; i < n; i++ {
		x := x0
		if n > 1 {
			x = x0 + (x1-x0)*float64(i)/float64(n-1)
		}
		out = append(out, V{x, ModeTryY})
	}
	return out
}

// ModeState : l'état propre à la Mode (les défilés).
type ModeState struct {
	DefileT float64 // secondes de défilé qui restent (0 : pas de défilé ; les défilés vus : Levels["mode.defiles"])
}

var modeZones = func() []*ShopZone {
	costs := func(n int, base, last float64) []float64 {
		c := make([]float64, n)
		for k := range c {
			f := 0.0
			if n > 1 {
				f = float64(k) / float64(n-1)
			}
			c[k] = math.Round(base*math.Pow(last/base, f)/100) * 100
		}
		return c
	}
	zs := []*ShopZone{{ID: "cuir", Name: "Atelier du cuir", X0: ModeX0, X1: ModeW - 300, RestY: -120, Costs: costs(len(modeCuir), 9000, 60000)}}
	for m, md := range ModeMaisons {
		n := len(md.Prods)
		if m == 3 {
			n = modeCoutureN // (31/12 : les modélistes des costumes de scène continuent la suite, sans toucher aux prix d'avant)
		}
		c := costs(n, 8000*math.Pow(2, float64(m)), 900000*math.Pow(2, float64(m)))
		for len(c) < len(md.Prods) {
			c = append(c, math.Round(c[len(c)-1]*c[len(c)-1]/c[len(c)-2]/100)*100)
		}
		zs = append(zs, &ShopZone{ID: md.ID, Name: md.Short, X0: ModeColsX(m), X1: ModeEndX(m), RestY: 975, Costs: c})
	}
	return zs
}()

func init() {
	n := 0
	for _, md := range ModeMaisons {
		n += len(md.Prods)
	}
	if n != modeNProds+len(CirqCostumes) || ModeProdFirst+modeNProds != Perle {
		panic("mode.go : modeNProds ou NItems à mettre à jour (items.go)")
	}
	for i, nm := range []string{"Peau de vache", "Peau de veau", "Peau de mouton", "Latex", "Cuir", "Cuir de veau", "Peau lainée", "Semelles en caoutchouc"} {
		Items[PeauVache+Item(i)] = ItemInfo{nm, 400 + 40*float64(i)}
	}
	k := 0
	for m, md := range ModeMaisons {
		for j, pr := range md.Prods {
			Items[ModeProdItem(m, j)] = ItemInfo{pr.Name, niceRound(ModeBase * math.Pow(1.055, float64(k)))}
			k++
		}
	}
	// la tannerie chauffe, le tissu brûle : la tannerie, la mégisserie, et les machines de la haute couture (les fers)
	hotIDs["mode"] = []string{"tannerie", "tannerie_veau", "megisserie"}
	for _, pr := range ModeMaisons[3].Prods {
		hotIDs["mode"] = append(hotIDs["mode"], pr.ID)
	}
}

// modeUnlocks : les achats, dans l'ordre : chaque maison l'une après l'autre ; l'atelier du cuir juste avant le
// premier produit qui en a besoin.
func modeUnlocks() []string {
	var ids []string
	need := map[Item]string{Cuir: "tannerie", CuirVeau: "tannerie_veau", PeauLainee: "megisserie", Semelle: "semellerie"}
	done := map[string]bool{}
	for _, md := range ModeMaisons {
		for _, pr := range md.Prods {
			for _, in := range pr.In {
				if id := need[in]; id != "" && !done[id] {
					done[id] = true
					ids = append(ids, id)
				}
			}
			ids = append(ids, pr.ID)
		}
	}
	return ids
}

// modeNeeds : ce qu'il faut ailleurs pour un achat (la réserve qui envoie ce qu'il utilise).
var modeSource = map[Item]string{PeauVache: "elevage:peau_vache", PeauVeau: "elevage:peau_veau", PeauMouton: "elevage:peau_mouton",
	Sel: "port:marais", Latex: "exotique:hevea", LingotCuivre: "mine:fonderie_cuivre,bijouterie", LingotArgent: "mine:fonderie_argent,bijouterie", Perle: "port:perles"}

func modeNeeds(in []Item) string {
	s := ""
	for _, it := range in {
		need := modeSource[it]
		for _, f := range ModeFromFil {
			if f == it {
				need = "filature:" + filResGroup(it)
			}
		}
		if need != "" {
			if s != "" {
				s += ","
			}
			s += need
		}
	}
	return s
}

// modeHint : l'explication d'un achat.
func modeHint(id string) string {
	switch id {
	case "tannerie":
		return "Les peaux de vache de la ferme d'élevage, tannées au sel du port, deviennent du cuir."
	case "tannerie_veau":
		return "Les peaux de veau deviennent un cuir fin : chaussures de ville, mocassins, portefeuille, sac à main."
	case "megisserie":
		return "Les peaux de mouton gardent leur laine : la peau lainée fourre les bottes, les vestes, les gants, la selle."
	case "semellerie":
		return "Le latex des hévéas de la ferme exotique devient des semelles en caoutchouc."
	}
	return "Une machine de l'atelier : elle fait ce produit, un employé le pose dans sa vitrine."
}

// newMode : (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») les palettes de la rangée du haut
// rangées au plus près des machines qui s'en servent (reorderModeSupplies) ; l'atelier du cuir (peaux, sel, latex et
// leurs machines) garde son ordre.
func newMode(g *Game) *Place {
	if !modeSupDone {
		modeSupDone = true
		reorderModeSupplies(newMode0(g))
	}
	return newMode0(g)
}

var modeSupDone bool

// reorderModeSupplies : chaque palette (hors cuir) à la place la plus proche du milieu de ses machines.
func reorderModeSupplies(q *Place) {
	cuir := func(it Item) int { // (sa largeur en places : la peau et sa machine)
		switch it {
		case PeauVache, PeauVeau, PeauMouton, Latex:
			return 2
		case Sel:
			return 1
		}
		return 0
	}
	ideal := map[Item]float64{}
	var fixed, mov []Item
	for _, it := range ModeSupplies {
		if cuir(it) > 0 { // (son repère : sa place d'avant)
			ideal[it] = ModePalletX(it)
			fixed = append(fixed, it)
			continue
		}
		sum, n := 0.0, 0.0
		for _, m := range q.Stations {
			if m.Kind != Machine {
				continue
			}
			for _, in := range m.Inputs {
				if in == it {
					sum += m.Body.C().X
					n++
				}
			}
		}
		ideal[it] = ModePalletX(it)
		if n > 0 {
			ideal[it] = sum / n
		}
		mov = append(mov, it)
	}
	sort.SliceStable(mov, func(a, b int) bool { return ideal[mov[a]] < ideal[mov[b]] })
	id, anchor, w := make([]float64, len(mov)), make([]float64, len(fixed)), make([]int, len(fixed))
	for i, it := range mov {
		id[i] = ideal[it]
	}
	for j, it := range fixed {
		anchor[j], w[j] = ideal[it], cuir(it)
	}
	var out []Item
	for _, v := range slotDP(id, anchor, w, ModeSlotX) {
		if v >= 0 {
			out = append(out, mov[v])
		} else {
			out = append(out, fixed[-1-v])
		}
	}
	copy(ModeSupplies, out)
}

func newMode0(g *Game) *Place {
	W := ModeW
	p := &Place{ID: "mode", Name: "La Maison de la Mode", W: W, H: 1800, Top: ModeTop,
		g: g, rng: rand.New(rand.NewSource(1789)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 40, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.Mode = &ModeState{}
	p.SpawnL = V{250, roadY + 40}
	p.SpawnR = V{W - 250, roadY + 40}
	p.Gate = V{ModeDoorX(0), roadY + 40}
	p.Inside = V{ModeDoorX(0), 1390}
	p.RestSpot = V{W - 400, 1440}

	// la rangée du haut : les palettes et l'atelier du cuir, réparties sur toute la largeur
	slots := modeSlots()
	first := map[Item]string{} // le premier achat qui utilise ce produit (il ouvre sa palette)
	for _, id := range modeUnlocks() {
		for _, in := range modeInputs(id) {
			if first[in] == "" {
				first[in] = id
			}
		}
	}
	for i, it := range slots {
		cx := ModeSlotX(i)
		if it < 0 { // une machine de l'atelier du cuir
			src := -1 - it
			for _, c := range modeCuir {
				if c.in[0] == src {
					m := &Station{ID: c.id, Name: c.name, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.t, Yield: modeCuirYield[c.id], PileMax: 40, BufMax: 10, Unlock: c.id, Team: "cuir", Shared: true}
					m.Body = Rect{cx - 130, ModeSupY - 30, 260, 170}
					m.Zone = Rect{cx - 135, ModeSupY + 158, 130, 90}
					m.OutZone = Rect{cx + 5, ModeSupY + 158, 130, 90}
					p.Stations = append(p.Stations, m)
				}
			}
			continue
		}
		team := "cuir"
		if m := ModeMaisonOf(ModeProdItemOfFirst(first[it])); m >= 0 {
			team = ModeMaisons[m].ID
		}
		s := &Station{ID: "pal_" + itoa(int(it)), Name: tr.F("Palette : {p}", "p", lowerFirst(Items[it].Name)), Kind: Pallet, Item: it, PileMax: 40, Unlock: first[it], Team: team}
		s.Body = Rect{cx - 80, ModeSupY + 40, 160, 90}
		s.Zone = Rect{cx - 85, ModeSupY + 158, 170, 90}
		p.Stations = append(p.Stations, s)
	}
	// les machines des quatre maisons
	for m, md := range ModeMaisons {
		for k, pr := range md.Prods {
			cx, top := modeMachineAt(m, k)
			mw := 260 + 40*math.Max(0, float64(len(pr.In)-2))
			s := &Station{ID: pr.ID, Name: pr.Name, Kind: Machine, Item: ModeProdItem(m, k), Inputs: pr.In, Time: pr.T, Yield: pr.Yield,
				PileMax: 12, BufMax: 10, Unlock: pr.ID, Team: md.ID}
			y, h := bldY, bldH
			if top {
				y, h = ModeRowA, 160
			}
			s.Body = Rect{cx - mw/2 - 40, y, mw, h}
			s.Zone = Rect{cx - mw/2 - 50, y + h + 18, mw/2 + 5, 90}
			s.OutZone = Rect{cx - 35, y + h + 18, 130, 90}
			p.Stations = append(p.Stations, s)
		}
	}
	// les vitrines : chaque maison les siennes, réparties sous ses machines ; sa caisse, à gauche
	for m, md := range ModeMaisons {
		n := len(md.Prods)
		x0, x1 := ModeColsX(m)+20, ModeEndX(m)-20
		for k, pr := range md.Prods {
			cx := x0 + (float64(k)+0.5)*(x1-x0)/float64(n)
			it := ModeProdItem(m, k)
			s := &Station{ID: "etal_" + itoa(int(it)), Name: tr.F("Vitrine : {p}", "p", Items[it].Name), Kind: Shelf, Item: it, StockMax: 12, Unlock: pr.ID, Team: md.ID}
			s.Body = Rect{cx - 100, shelfY, 200, shelfH}
			s.Zone = Rect{cx - 108, shelfY - 95, 216, 92}
			s.Spot = V{cx, shelfY + shelfH + 38}
			p.Stations = append(p.Stations, s)
		}
		h := ModeHallX(m)
		key := "caissiere"
		if m > 0 {
			key = "caissiere_" + md.ID
		}
		// (20/12 : les caisses des quatre maisons sont là dès l'achat du lieu ; seules les caissières sont à embaucher)
		reg := &Station{ID: modeRegID(m), Name: tr.F("Caisse : {p}", "p", lowerFirst(md.Short)), Kind: Register, HireKey: key, QueueDown: 5}
		reg.Body = Rect{h + 150, shelfY, 210, shelfH}
		reg.Spot = V{h + 255, shelfY - 40}
		reg.Zone = Rect{h + 170, shelfY - 100, 170, 96}
		reg.QueueHead = V{h + 255, shelfY + shelfH + 40}
		p.Stations = append(p.Stations, reg)
	}
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{W - 160, 925, 84, 76}
	trash.Zone = Rect{W - 180, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	p.Stations = append(p.Stations, &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true})

	// --- déblocages, dans l'ordre : de 8 000 à 3 000 000 (avant le coefficient du lieu)
	ids := modeUnlocks()
	for i, id := range ids {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == id && s.Kind == Machine {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				break
			}
		}
		cost := extCost(8000, 3e6, i, len(ids), len(CirqCostumes)) // (31/12 : les costumes de scène continuent la suite)
		un := &Unlock{ID: id, Name: name, Cost: cost, Zone: at, Hint: modeHint(id)}
		if need := modeNeeds(modeInputs(id)); need != "" {
			un.Requires = func() bool { return g.needsMet(need) }
			un.Locked, un.Need = needsText(need), need
		}
		p.Unlocks = append(p.Unlocks, un)
	}
	for _, s := range p.Stations {
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// --- améliorations : une caissière par maison, les vitrines, les employés
	// (20/12 : son testeur ne trouvait pas la caissière ; sa tuile chevauchait le mur, sous « Vitrines + ».
	// Les deux tuiles sont maintenant dans la boutique, l'une sous l'autre, à gauche de la caisse.)
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("etals"), Name: "Vitrines plus grandes", Max: 6, Base: 3000, Mult: 2.3, Desc: func(l int) string { return tr.F("Chaque vitrine contient {n} produits.", "n", itoa(shelfN(12, l))) }},
	}
	shelvesTo100(p.ups[0])
	for m, md := range ModeMaisons {
		key := "caissiere"
		if m > 0 {
			key = "caissiere_" + md.ID
		}
		p.ups = append(p.ups, &Upgrade{Key: k(key), Name: tr.F("Caissière ({p})", "p", lowerFirst(md.Short)), Max: 1, Costs: []float64{2500 * math.Pow(4, float64(m))},
			Desc: func(int) string { return "Elle encaisse les clients à ta place." }})
		h := ModeHallX(m)
		p.Spots = append(p.Spots, &Spot{ID: key, Label: "Caissière", Zone: Rect{h + 35, 1045, 105, 115}, NeedsBuilt: modeRegID(m),
			Done: func(int) string { return "Caissière embauchée !" }})
	}
	p.ups = append(p.ups, p.teamUpgrades("Employé", "Il ne travaille que dans son espace.")...)
	p.Spots = append(p.Spots, &Spot{ID: "etals", Label: "Vitrines +", Zone: Rect{ModeHallX(0) + 35, 1215, 105, 115}, NeedsBuilt: "etal_" + itoa(int(ModeProdItem(0, 0))), // (20/12 : au début, seule la caissière)
		Done: func(l int) string { return tr.F("Vitrines agrandies : niveau {n} !", "n", itoa(l)) }})
	// les embauches : les tanneurs en haut à gauche, les autres à gauche de leur maison (au niveau de l'atelier)
	for _, z := range modeZones {
		z := z
		label, done := "Tanneur", "Tanneur +1 !"
		zr := Rect{ModeX0 - 150, ModeSupY - 10, 220, 110}
		for m, md := range ModeMaisons {
			if md.ID == z.ID {
				label, done = md.Worker, tr.F("{p} +1 !", "p", md.Worker)
				zr = Rect{ModeColsX(m) - 290, 640, 220, 110}
			}
		}
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: label, Team: z.ID, Zone: zr, NeedsBuilt: modeFirstOf(z.ID),
			Done: func(l int) string { return done }})
	}
	p.setupTapis(ModeX0+200, W-400, func(s *Station) bool { return s.Kind == Machine && s.Team != "cuir" })
	p.setupYard(-620)
	p.spawnT = 0.5
	return p
}

// modeSlots : la rangée du haut, de gauche à droite : les palettes, et chaque machine de l'atelier du cuir juste
// après la palette de sa peau (ou du latex), notée -1-peau.
func modeSlots() []Item {
	var slots []Item
	for _, it := range ModeSupplies {
		slots = append(slots, it)
		switch it {
		case PeauVache, PeauVeau, PeauMouton, Latex:
			slots = append(slots, -1-it)
		}
	}
	return slots
}

// ModeSlotX : le milieu de la place n° i de la rangée du haut.
func ModeSlotX(i int) float64 {
	n := len(modeSlots())
	return ModeX0 + (float64(i)+0.5)*(modeSlotW-300-ModeX0)/float64(n)
}

// ModePalletX : le milieu de la palette de ce produit.
func ModePalletX(it Item) float64 {
	for i, s := range modeSlots() {
		if s == it {
			return ModeSlotX(i)
		}
	}
	return ModeX0
}

// ModeTrainStop : (le train des bijoux) l'avant du train qui décharge à la palette n° z de ModeTrainItems (son
// premier wagon devant la palette).
func ModeTrainStop(z int) float64 {
	if z < 0 {
		return ModeX0
	}
	return ModePalletX(ModeTrainItems[z]) + 425
}

// modeRegID : la caisse de la maison m.
func modeRegID(m int) string {
	if m == 0 {
		return "caisse"
	}
	return "caisse_" + ModeMaisons[m].ID
}

// modeFirstOf : la première machine d'un espace (ses embauches apparaissent avec elle).
func modeFirstOf(team string) string {
	if team == "cuir" {
		return modeCuir[0].id
	}
	for _, md := range ModeMaisons {
		if md.ID == team {
			return md.Prods[0].ID
		}
	}
	return ""
}

// modeInputs : ce qu'utilise la machine de cet achat.
func modeInputs(id string) []Item {
	for _, c := range modeCuir {
		if c.id == id {
			return c.in
		}
	}
	for _, md := range ModeMaisons {
		for _, pr := range md.Prods {
			if pr.ID == id {
				return pr.In
			}
		}
	}
	return nil
}

// ModeProdItemOfFirst : le produit d'un achat (-1 : une machine de l'atelier du cuir).
func ModeProdItemOfFirst(id string) Item {
	for m, md := range ModeMaisons {
		for k, pr := range md.Prods {
			if pr.ID == id {
				return ModeProdItem(m, k)
			}
		}
	}
	return -1
}

// ModeMaisonOpen : la maison m a-t-elle au moins un produit ?
func (p *Place) ModeMaisonOpen(m int) bool {
	s := p.Station(ModeMaisons[m].Prods[0].ID)
	return s != nil && s.Built
}

// modeShelves : (clients) une maison au hasard parmi celles qui ont une vitrine (pendant un défilé, la haute
// couture d'abord), et ses vitrines.
func (p *Place) modeShelves(c *Customer, shelves []*Station) []*Station {
	w := make([]float64, len(ModeMaisons))
	tot := 0.0
	for _, s := range shelves {
		if m := ModeMaisonOf(s.Item); m >= 0 {
			f := 1.0
			if m == 3 && p.Mode.DefileT > 0 {
				f = 6
			}
			w[m] += f
			tot += f
		}
	}
	if tot == 0 {
		return nil
	}
	r := p.rand() * tot
	m := 0
	for m < len(w)-1 && r >= w[m] {
		r -= w[m]
		m++
	}
	c.zone = m + 1
	var out []*Station
	for _, s := range shelves {
		if ModeMaisonOf(s.Item) == m {
			out = append(out, s)
		}
	}
	door := ModeDoorX(m)
	c.Pos = V{math.Max(100, math.Min(p.W-100, door+(p.rand()-0.5)*3000)), roadY + 40}
	return out
}

// custGate, custInside : la porte (l'entrée) par où passe ce client (la Mode : celle de sa maison).
func (p *Place) custGate(c *Customer) V {
	if c.zone > 0 && p.Anim != nil {
		return V{AnimDoorX(c.zone), roadY + 40} // (l'animalerie : la porte de sa zone)
	}
	if c.zone > 0 {
		return V{ModeDoorX(c.zone - 1), roadY + 40}
	}
	return p.Gate
}

func (p *Place) custInside(c *Customer) V {
	if c.zone > 0 && p.Anim != nil {
		return V{AnimDoorX(c.zone), 1390}
	}
	if c.zone > 0 {
		return V{ModeDoorX(c.zone - 1), 1390}
	}
	return p.Inside
}

// custEnd : le bout de la route où il repart (la Mode : pas loin de sa maison).
func (p *Place) custEnd(c *Customer) V {
	if c.zone > 0 {
		door := ModeDoorX(c.zone - 1)
		if p.Anim != nil {
			door = AnimDoorX(c.zone)
		}
		x := door + 1500
		if p.rng.Intn(2) == 0 {
			x -= 3000
		}
		return V{math.Max(100, math.Min(p.W-100, x)), roadY + 40}
	}
	if p.rng.Intn(2) == 0 {
		return p.SpawnR
	}
	return p.SpawnL
}

// modeRegister : la caisse de la maison du client.
func (p *Place) modeRegister(c *Customer) *Station {
	if c.zone > 0 {
		return p.Station(modeRegID(c.zone - 1))
	}
	return p.pickRegister()
}

// modeTry : (en fin d'achats) un client sur deux essaie : la cabine (le banc), puis le miroir ; à la maroquinerie,
// le miroir seulement. Vrai : il y va (son chemin est fait).
func (p *Place) modeTry(c *Customer) bool {
	if c.zone == 0 || c.tried {
		return false
	}
	c.tried = true
	if p.rand() >= 0.5 {
		return false
	}
	m := c.zone - 1
	spots := ModeTryAt(m)
	best := spots[0]
	for _, s := range spots {
		if math.Abs(s.X-c.Pos.X) < math.Abs(best.X-c.Pos.X) {
			best = s
		}
	}
	mir := best.Add(V{120, 0})
	if ModeMaisons[m].Try == 0 {
		c.path, c.pauses = []V{mir}, []float64{modeMirT}
		return true
	}
	c.path, c.pauses = []V{best.Add(V{(p.rand() - 0.5) * 30, 0}), mir}, []float64{modeTryT, modeMirT}
	return true
}

// ModeTrying : (dessin) le client est-il dans une cabine (0), devant le miroir (1), ou ni l'un ni l'autre (-1) ?
func (p *Place) ModeTrying(c *Customer) int {
	if c.zone == 0 || c.pause <= 0 {
		return -1
	}
	if ModeMaisons[c.zone-1].Try > 0 && c.pauseK == 0 {
		return 0
	}
	return 1
}

// stepMode : les défilés.
func (p *Place) stepMode(dt float64) {
	if p.Mode.DefileT > 0 {
		p.Mode.DefileT = math.Max(0, p.Mode.DefileT-dt)
	}
}

// ModeDefile : (événement) un défilé de mode commence (faux : pas de haute couture).
func (g *Game) ModeDefile() bool {
	p := g.Place("mode")
	if p == nil || !p.Owned || !p.ModeMaisonOpen(3) || p.Mode.DefileT > 0 {
		return false
	}
	p.Mode.DefileT = modeDefT
	g.Levels["mode.defiles"]++
	return true
}

// ModeShowcase : une Maison de la Mode toute équipée (captures, tests) ; n = 2 : tout juste achetée. Les palettes
// sont pleines.
func (g *Game) ModeShowcase(n int) {
	p := g.Place("mode")
	p.Owned = true
	if n == 2 {
		return
	}
	if n == 4 { // (4 : le premier vêtement débloqué, rien d'embauché)
		p.complete(p.Unlocks[0])
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range modeZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	for m, md := range ModeMaisons {
		key := "caissiere"
		if m > 0 {
			key = "caissiere_" + md.ID
		}
		g.Levels[p.key(key)] = 1
	}
	for _, s := range p.Stations {
		if p.Tap != nil && s.Kind == Machine && s.Team != "cuir" {
			g.Levels[p.key(tapisKey(s.ID))] = 1
		}
		if s.Kind == Pallet {
			s.Pile = s.PileMax
		}
	}
	p.syncStaff()
	for i := 0; i < 30*60; i++ {
		p.step(1.0/30, false)
	}
}

// filResID : l'id de la réserve de la filature qui garde ce fil ou ce tissu pour la Mode.
func filResID(it Item) string { return "res_mode_" + itoa(int(it-FilFirst)) }

// modeIt : le produit de la Mode qui a cet id (« pyjama_h »).
func modeIt(id string) Item {
	if it := ModeProdItemOfFirst(id); it >= 0 {
		return it
	}
	panic("mode.go : produit inconnu " + id)
}

// modeEventGroups : les événements de la Mode : les particuliers (et les mariages), l'hôpital (des pyjamas),
// le commissariat, la prison, la caserne (des uniformes), le spectacle de l'école, les défilés, les voleurs,
// l'incendie.
func (g *Game) modeEventGroups(id string) []eventGroup {
	q := g.Place(id)
	if q == nil || !q.Owned {
		return nil
	}
	var gs []eventGroup
	add := func(o *Order, gen func() *Order) {
		if o != nil {
			gs = append(gs, eventGroup{poids: poidsGroupe, gen: gen})
		}
	}
	add(g.modeOrder(), g.modeOrder)
	add(g.hopitalOrder(id), func() *Order { return g.hopitalOrder(id) })
	add(g.policeOrder(id), func() *Order { return g.policeOrder(id) })
	add(g.prisonOrder(id), func() *Order { return g.prisonOrder(id) })
	add(g.caserneOrder(id), func() *Order { return g.caserneOrder(id) })
	if sc := g.Place("ecole"); sc != nil && sc.Owned {
		add(g.schoolOrder(id), func() *Order { return g.schoolOrder(id) })
	}
	if q.ModeMaisonOpen(3) && q.Mode.DefileT == 0 {
		gs = append(gs, eventGroup{poids: poidsGroupe, act: func() {
			if g.ModeDefile() {
				txt := tr.T("Défilé de mode à la Maison de la Mode ! La haute couture attire trois fois plus de monde pendant une minute et demie.")
				g.emit(Event{Kind: EvLevel, Place: id, Pos: V{ModeDoorX(3), roadY}, Text: txt})
				g.hist(id, 1, txt)
			}
		}})
	}
	if g.thievesActive() && !g.Patrolled(id) && g.Thieves() > 0 {
		gs = append(gs, eventGroup{poids: float64(g.Thieves()), vol: true})
	}
	if n := g.HotZones(id); n > 0 && g.firesActive() {
		gs = append(gs, eventGroup{poids: float64(10 * n), feu: true})
	}
	return gs
}

// modeOrder : un habitant commande deux ou trois articles (parmi ceux en vitrine) ; une fois sur huit, un
// mariage : la robe de mariée, le costume, des cravates et des robes de soirée (même s'ils ne sont pas encore
// faits : la commande pousse à ouvrir la haute couture).
func (g *Game) modeOrder() *Order {
	p := g.Place("mode")
	var its []Item
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			its = append(its, s.Item)
		}
	}
	if len(its) < 2 {
		return nil
	}
	o := &Order{Who: g.orderPerson("mode"), At: "mode", Left: orderTime, Total: orderTime, Fast: 60}
	if len(its) >= 10 && g.rng.Float64() < 0.125 {
		o.Lines = []OrderLine{{It: modeIt("robe_mariee"), N: 1}, {It: modeIt("costume"), N: 1 + g.rng.Intn(2)},
			{It: modeIt("cravate"), N: 2 + g.rng.Intn(4)}, {It: modeIt("robe_soiree"), N: 2 + g.rng.Intn(4)}}
	} else {
		k := 2
		if len(its) >= 4 && g.rng.Float64() < 0.4 {
			k = 3
		}
		used := map[Item]bool{}
		for len(o.Lines) < k {
			it := its[g.rng.Intn(len(its))]
			if used[it] {
				continue
			}
			used[it] = true
			o.Lines = append(o.Lines, OrderLine{It: it, N: 2 + g.rng.Intn(5)})
		}
	}
	o.Reward = math.Round(orderValue(o)*3/10) * 10
	return o
}

// Owns : ce lieu est-il acheté ?
func (g *Game) Owns(id string) bool {
	q := g.Place(id)
	return q != nil && q.Owned
}

// ModeProdOf : (dessin) le produit de la Mode qui fait cet objet (nil : ce n'en est pas un).
func ModeProdOf(it Item) *ModeProd {
	m := ModeMaisonOf(it)
	if m < 0 {
		return nil
	}
	for k := range ModeMaisons[m].Prods {
		if ModeProdItem(m, k) == it {
			return &ModeMaisons[m].Prods[k]
		}
	}
	return nil
}

// ModeDefileOn : (dessin) un défilé est-il en cours ?
func (p *Place) ModeDefileOn() bool { return p.Mode != nil && p.Mode.DefileT > 0 }

// Pallet : (dessin) la palette de ce produit (nil : il n'y en a pas).
func (p *Place) Pallet(it Item) *Station { return p.pallet(it) }

// ModeMissing (20/12) : ce qui manque à une machine construite de la Mode (sa palette vide), d'où il vient
// (filature, elevage, exotique, port, mine) et si le drone de sa réserve là-bas reste à acheter.
func (g *Game) ModeMissing() (it Item, from string, drone, ok bool) {
	p := g.Place("mode")
	if p == nil {
		return
	}
	for _, s := range p.Stations {
		if s.Kind != Machine || !s.Built {
			continue
		}
		for _, in := range s.Inputs {
			pal := p.pallet(in)
			if pal == nil || pal.Pile > 0 || s.Buf[in] > 0 {
				continue
			}
			from = "filature"
			if src, okS := modeSource[in]; okS {
				from = strings.SplitN(src, ":", 2)[0]
			}
			if from == "mine" { // (le cuivre et l'argent : le train de la bijouterie)
				return in, from, false, true
			}
			return in, from, g.Levels[from+"."+droneKey(in)] == 0, true
		}
	}
	return
}

// modeSoon (20/12) : cet achat de la Mode est fait, ou ce serait l'un des deux prochains montrés s'il n'attendait
// pas son fournisseur : un fournisseur ne propose son produit qu'au moment où la Mode va s'en servir.
func (g *Game) modeSoon(id string) bool {
	p := g.Place("mode")
	if p == nil {
		return false
	}
	n := 0
	for _, u := range p.Unlocks {
		if u.ID == id {
			return u.Done || n < 2
		}
		if !u.Done && (u.Requires == nil || u.Requires()) { // (comme Visible : ce qui attend un autre lieu ne compte pas)
			n++
		}
	}
	return false
}
