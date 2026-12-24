package sim

import (
	"math"
)

// Le Palais des Douceurs (19e lieu, après le centre aquatique ; 12/2026, demande) : un très
// grand magasin, aussi long que le supermarché, qui fabrique ce qu'il vend. Quatre espaces côte
// à côte (confitures et marmelades, bonbons, chocolats, pâtes de fruits). Comme au supermarché
// (9/12, demande) : de haut en bas, les entrepôts, les machines (interdits aux clients), les
// vitrines, puis une rangée de caisses près de l'entrée ; à droite, la colonne des caddies et
// le parking (qui s'agrandit). Les clients remplissent leur liste comme au supermarché, de proche en proche.
//
// Rien ne part vers les lieux d'avant (« ses produits iront ailleurs, mais dans les lieux
// suivants ») : pas de quai. La difficulté : presque tout demande du sucre, du citron ou du
// chocolat, qui viennent de loin. Les pâtes de fruits demandent de la pectine, que fait un
// chaudron à part avec des pommes, et que les employés portent aux autres chaudrons.

const (
	palaisPrice    = 2e6 // (remplacé par la courbe des prix : PlacePrice)
	PalaisLift     = 450.0
	palaisRow0     = 10.0 // haut de la 1re rangée de machines
	palaisRowG     = 330.0
	palaisPalY     = -280.0 // palettes de l'entrepôt
	PalaisWallY    = 990.0  // la cloison entre les machines et le magasin (passages pour les confiseurs)
	palaisShY      = 1120.0 // les vitrines
	PalaisRegY     = 1420.0 // les caisses
	PalaisFloorY1  = 1680.0 // bas du magasin
	PalaisBX0      = 40.0   // mur gauche
	palaisRegs     = 8
	palaisRegStep  = 380.0
	palaisGap      = 210.0 // allée entre deux machines
	palaisParkCols = 16    // colonnes du parking (4 allées, une rangée de places de chaque côté)
)

// PalaisAisles : les allées du parking (y), de haut en bas.
var PalaisAisles = []float64{180, 540, 900, 1260}

// palaisZone : un espace du palais et ses recettes (dans l'ordre d'achat).
type palaisZone struct {
	id, name string
	perRow   int
	recipes  []recipe
	hires    []float64
}

// sucre, chocolat : des déblocages de la ferme exotique ; les fruits, ceux de ma ferme…
const (
	pzSucre = "exotique:moulin_sucre"
	pzChoco = "exotique:chocolaterie"
	pzCitr  = "exotique:citronnier"
	pzOrang = "exotique:oranger"
	pzVan   = "exotique:vanille"
	pzSeve  = "exotique:stock_seve"
	pzChic  = "palais:four_chicle"
)

var palaisZoneSpecs = []*palaisZone{
	{id: "confitures", name: "Confitures", perRow: 5, recipes: []recipe{
		{"marm_citron", "Marmelade de citron", MarmCitron, []Item{Citron, SucrePoudre}, 6, 10000, "Citrons et sucre.", pzCitr + "," + pzSucre},
		{"marm_orange", "Marmelade d'orange", MarmOrange, []Item{Orange, SucrePoudre}, 6, 15000, "Oranges et sucre.", pzOrang + "," + pzSucre},
		{"conf_fraise", "Confiture de fraises", ConfFraise, []Item{Fraise, SucrePoudre, Citron}, 6, 22000, "Fraises, sucre et citron.", "ferme:fraisier," + pzSucre + "," + pzCitr},
		{"conf_pomme", "Confiture de pommes", ConfPomme, []Item{Pomme, SucrePoudre, Citron}, 6, 28000, "Pommes, sucre et citron.", "ferme:pommier," + pzSucre + "," + pzCitr},
		{"conf_poire", "Confiture de poires", ConfPoire, []Item{Poire, SucrePoudre, Citron}, 6, 34000, "Poires, sucre et citron.", "ferme:poirier," + pzSucre + "," + pzCitr},
		{"conf_banane", "Confiture de bananes", ConfBanane, []Item{Banane, SucrePoudre, Citron}, 6, 40000, "Bananes, sucre et citron.", "exotique:bananier," + pzSucre + "," + pzCitr},
		{"conf_lait", "Confiture de lait", ConfLait, []Item{Lait, SucrePoudre, Vanille}, 7, 48000, "Lait, sucre et vanille.", "ferme:etable," + pzSucre + "," + pzVan},
		{"conf_abricot", "Confiture d'abricots", ConfAbricot, []Item{Abricot, SucrePoudre, Vanille}, 6, 56000, "Abricots, sucre et vanille.", "ferme:abricotier," + pzSucre + "," + pzVan},
		{"conf_figue", "Confiture de figues", ConfFigue, []Item{Figue, SucrePoudre, Vanille}, 6, 64000, "Figues, sucre et vanille.", "ferme:figuier," + pzSucre + "," + pzVan},
		{"conf_mangue", "Confiture de mangues", ConfMangue, []Item{Mangue, SucrePoudre, Vanille}, 6, 72000, "Mangues, sucre et vanille.", "exotique:manguier," + pzSucre + "," + pzVan},
		{"conf_cerise", "Confiture de cerises", ConfCerise, []Item{Cerise, SucrePoudre, Vanille, Citron}, 7, 85000, "Cerises, sucre, vanille et citron.", "ferme:cerisier," + pzSucre + "," + pzVan + "," + pzCitr},
		{"conf_ananas", "Confiture d'ananas", ConfAnanas, []Item{Ananas, SucrePoudre, Vanille, Citron}, 7, 100000, "Ananas, sucre, vanille et citron.", "exotique:ananas," + pzSucre + "," + pzVan + "," + pzCitr},
		{"conf_coco", "Confiture de noix de coco", ConfCoco, []Item{NoixCoco, SucrePoudre, Vanille, Citron, Cannelle}, 8, 125000, "Noix de coco, sucre, vanille, citron et cannelle.", "exotique:cocotier,exotique:cannelle," + pzSucre + "," + pzVan + "," + pzCitr},
		{"conf_mure", "Confiture de mûres", ConfMure, []Item{Mure, SucrePoudre, Citron}, 6, 140000, "Mûres, sucre et citron.", "ferme:murier," + pzSucre + "," + pzCitr}, // (18/12 : le mûrier)
	}},
	{id: "bonbons", name: "Bonbons", perRow: 4, recipes: []recipe{
		{"sucre_orge", "Sucres d'orge", SucreOrge, []Item{SucrePoudre}, 5, 5000, "Du sucre.", pzSucre},
		{"caramel_mou", "Caramels mous", CaramelMou, []Item{SucrePoudre}, 5, 9000, "Du sucre.", pzSucre},
		{"oeuf_sucre", "Œufs en sucre", OeufSucre, []Item{SucrePoudre}, 5, 14000, "Du sucre.", pzSucre},
		{"barbe_papa", "Barbe à papa", BarbePapa, []Item{SucrePoudre}, 4, 20000, "Du sucre.", pzSucre},
		{"bonbon_fraise", "Bonbons à la fraise", BonbonFraise, []Item{SucrePoudre, Fraise}, 5, 30000, "Sucre et fraises.", "ferme:fraisier," + pzSucre},
		{"sucette_cerise", "Sucettes à la cerise", SucetteCerise, []Item{SucrePoudre, Cerise}, 5, 40000, "Sucre et cerises.", "ferme:cerisier," + pzSucre},
		{"bonbon_miel", "Bonbons au miel", BonbonMiel, []Item{Miel, SucrePoudre}, 5, 50000, "Miel et sucre.", "ferme:ruche," + pzSucre},
		{"pralines", "Pralines", Pralines, []Item{SucrePoudre, Noisette}, 6, 65000, "Sucre et noisettes.", "huilerie:noisetier," + pzSucre},
		{"pomme_amour", "Pommes d'amour", PommeAmour, []Item{Pomme, SucrePoudre, Beurre}, 6, 80000, "Pommes, sucre et beurre.", "ferme:pommier,cremerie:beurre," + pzSucre},
		{"caramel_sale", "Caramels au beurre salé", CaramelSale, []Item{SucrePoudre, Beurre, Sel}, 6, 100000, "Sucre, beurre et sel.", "cremerie:beurre,port:marais," + pzSucre},
		{"nougat", "Nougat", Nougat, []Item{Miel, SucrePoudre, Noisette, Oeuf}, 7, 130000, "Miel, sucre, noisettes et œufs.", "ferme:ruche,huilerie:noisetier,ferme:poulailler," + pzSucre},
	}},
	{id: "chocolats", name: "Chocolats", perRow: 6, recipes: []recipe{
		{"pere_noel", "Pères Noël en chocolat", PereNoel, []Item{Chocolat}, 5, 12000, "Du chocolat.", pzChoco},
		{"oeuf_paques", "Œufs de Pâques", OeufPaques, []Item{Chocolat}, 5, 16000, "Du chocolat.", pzChoco},
		{"tab_noir", "Tablettes de chocolat noir", TabNoir, []Item{Chocolat}, 5, 22000, "Du chocolat.", pzChoco},
		{"tab_lait", "Tablettes de chocolat au lait", TabLait, []Item{Chocolat, Lait}, 5, 30000, "Chocolat et lait.", "ferme:etable," + pzChoco},
		{"rocher_coco", "Rochers coco", RocherCoco, []Item{Chocolat, NoixCoco}, 6, 38000, "Chocolat et noix de coco.", "exotique:cocotier," + pzChoco},
		{"tab_orange", "Tablettes à l'orange", TabOrange, []Item{Chocolat, Orange}, 6, 45000, "Chocolat et oranges.", pzOrang + "," + pzChoco},
		{"tab_mangue", "Tablettes à la mangue", TabMangue, []Item{Chocolat, Mangue}, 6, 52000, "Chocolat et mangues.", "exotique:manguier," + pzChoco},
		{"tab_sel", "Tablettes à la fleur de sel", TabSel, []Item{Chocolat, Sel}, 6, 60000, "Chocolat et sel.", "port:marais," + pzChoco},
		{"tab_noisette", "Tablettes aux noisettes", TabNoisette, []Item{Chocolat, Noisette}, 6, 68000, "Chocolat et noisettes.", "huilerie:noisetier," + pzChoco},
		{"orangettes", "Orangettes", Orangettes, []Item{Orange, SucrePoudre, Chocolat}, 6, 78000, "Oranges, sucre et chocolat.", pzOrang + "," + pzSucre + "," + pzChoco},
		{"truffes", "Truffes", Truffes, []Item{Chocolat, Creme, SucrePoudre}, 7, 90000, "Chocolat, crème et sucre.", "cremerie:creme," + pzSucre + "," + pzChoco},
		{"pate_tartiner", "Pâte à tartiner", PateTartiner, []Item{Chocolat, Noisette, HuileTournesol}, 7, 105000, "Chocolat, noisettes et huile de tournesol.", "huilerie:noisetier,huilerie:presse_tournesol," + pzChoco},
		{"mendiants", "Mendiants", Mendiants, []Item{Chocolat, Noisette, Noix, Figue}, 7, 120000, "Chocolat, noisettes, noix et figues.", "huilerie:noisetier,huilerie:noyer,ferme:figuier," + pzChoco},
		{"bouch_poire", "Bouchées à la poire Williams", BouchPoire, []Item{Chocolat, AlcoolPoire}, 7, 140000, "Chocolat et alcool de poire.", "domaine:alcool_poire," + pzChoco},
		{"bouch_vodka", "Bouchées à la vodka", BouchVodka, []Item{Chocolat, Vodka}, 7, 160000, "Chocolat et vodka.", "domaine:vodka," + pzChoco},
		{"bouch_whisky", "Bouchées au whisky", BouchWhisky, []Item{Chocolat, Whisky}, 7, 180000, "Chocolat et whisky.", "domaine:whisky," + pzChoco},
		{"bouch_rhum", "Bouchées au rhum", BouchRhum, []Item{Chocolat, Rhum}, 7, 200000, "Chocolat et rhum.", "domaine:rhum," + pzChoco},
	}},
	{id: "pates", name: "Pâtes de fruits", perRow: 5, recipes: []recipe{
		// (le chaudron à pectine : il tourne sans arrêt et fournit les autres chaudrons ; pas de vitrine)
		{"pectine", "Chaudron à pectine", Pectine, []Item{Pomme}, 3, 8000, "Les pommes donnent la pectine des pâtes de fruits.", "ferme:pommier"},
		{"pf_pomme", "Pâtes de fruits à la pomme", PFPomme, []Item{Pomme, SucrePoudre, Pectine}, 6, 15000, "Pommes, sucre et pectine.", "ferme:pommier,palais:pectine," + pzSucre},
		{"pf_poire", "Pâtes de fruits à la poire", PFPoire, []Item{Poire, SucrePoudre, Pectine}, 6, 20000, "Poires, sucre et pectine.", "ferme:poirier,palais:pectine," + pzSucre},
		{"pf_fraise", "Pâtes de fruits à la fraise", PFFraise, []Item{Fraise, SucrePoudre, Pectine}, 6, 26000, "Fraises, sucre et pectine.", "ferme:fraisier,palais:pectine," + pzSucre},
		{"pf_cerise", "Pâtes de fruits à la cerise", PFCerise, []Item{Cerise, SucrePoudre, Pectine}, 6, 32000, "Cerises, sucre et pectine.", "ferme:cerisier,palais:pectine," + pzSucre},
		{"pf_abricot", "Pâtes de fruits à l'abricot", PFAbricot, []Item{Abricot, SucrePoudre, Pectine}, 6, 38000, "Abricots, sucre et pectine.", "ferme:abricotier,palais:pectine," + pzSucre},
		{"pf_figue", "Pâtes de fruits à la figue", PFFigue, []Item{Figue, SucrePoudre, Pectine}, 6, 45000, "Figues, sucre et pectine.", "ferme:figuier,palais:pectine," + pzSucre},
		{"pf_citron", "Pâtes de fruits au citron", PFCitron, []Item{Citron, SucrePoudre, Pectine}, 6, 52000, "Citrons, sucre et pectine.", pzCitr + ",palais:pectine," + pzSucre},
		{"pf_orange", "Pâtes de fruits à l'orange", PFOrange, []Item{Orange, SucrePoudre, Pectine}, 6, 60000, "Oranges, sucre et pectine.", pzOrang + ",palais:pectine," + pzSucre},
		{"pf_banane", "Pâtes de fruits à la banane", PFBanane, []Item{Banane, SucrePoudre, Pectine}, 6, 68000, "Bananes, sucre et pectine.", "exotique:bananier,palais:pectine," + pzSucre},
		{"pf_mangue", "Pâtes de fruits à la mangue", PFMangue, []Item{Mangue, SucrePoudre, Pectine}, 6, 78000, "Mangues, sucre et pectine.", "exotique:manguier,palais:pectine," + pzSucre},
		{"pf_ananas", "Pâtes de fruits à l'ananas", PFAnanas, []Item{Ananas, SucrePoudre, Pectine}, 6, 90000, "Ananas, sucre et pectine.", "exotique:ananas,palais:pectine," + pzSucre},
		{"pf_coco", "Pâtes de fruits à la noix de coco", PFCoco, []Item{NoixCoco, SucrePoudre, Pectine}, 6, 105000, "Noix de coco, sucre et pectine.", "exotique:cocotier,palais:pectine," + pzSucre},
	}},
	// (17/12, demande) les chewing-gums : le four cuit la sève du sapotillier (ferme exotique) en chiclé,
	// que les confiseurs portent aux machines ; chiclé + sucre + un parfum. Plus chers que tout ce qui
	// existait déjà au palais : on les ouvre après le reste.
	{id: "chewinggum", name: "Chewing-gums", perRow: 5, recipes: []recipe{
		{"four_chicle", "Four à chiclé", Chicle, []Item{SeveSapo}, 3, 220000, "Le four cuit la sève du sapotillier : le chiclé, la base des chewing-gums.", pzSeve},
		{"cg_nature", "Chewing-gums nature", CGNature, []Item{Chicle, SucrePoudre}, 6, 240000, "Chiclé et sucre.", pzChic + "," + pzSucre},
		{"cg_menthe", "Chewing-gums à la menthe", CGMenthe, []Item{Chicle, SucrePoudre, Menthe}, 6, 265000, "Chiclé, sucre et menthe.", "herbo:menthe," + pzChic + "," + pzSucre},
		{"cg_fraise", "Chewing-gums à la fraise", CGFraise, []Item{Chicle, SucrePoudre, Fraise}, 6, 290000, "Chiclé, sucre et fraises.", "ferme:fraisier," + pzChic + "," + pzSucre},
		{"cg_citron", "Chewing-gums au citron", CGCitron, []Item{Chicle, SucrePoudre, Citron}, 6, 315000, "Chiclé, sucre et citrons.", pzCitr + "," + pzChic + "," + pzSucre},
		{"cg_cerise", "Chewing-gums à la cerise", CGCerise, []Item{Chicle, SucrePoudre, Cerise}, 6, 340000, "Chiclé, sucre et cerises.", "ferme:cerisier," + pzChic + "," + pzSucre},
		{"cg_pomme", "Chewing-gums à la pomme verte", CGPomme, []Item{Chicle, SucrePoudre, Pomme}, 6, 365000, "Chiclé, sucre et pommes.", "ferme:pommier," + pzChic + "," + pzSucre},
		{"cg_eucalyptus", "Chewing-gums à l'eucalyptus", CGEucalyptus, []Item{Chicle, SucrePoudre, Eucalyptus}, 6, 390000, "Chiclé, sucre et eucalyptus.", "herbo:eucalyptus," + pzChic + "," + pzSucre},
		{"cg_cannelle", "Chewing-gums à la cannelle", CGCannelle, []Item{Chicle, SucrePoudre, Cannelle}, 6, 415000, "Chiclé, sucre et cannelle.", "exotique:cannelle," + pzChic + "," + pzSucre},
		{"cg_orange", "Chewing-gums à l'orange", CGOrange, []Item{Chicle, SucrePoudre, Orange}, 6, 440000, "Chiclé, sucre et oranges.", pzOrang + "," + pzChic + "," + pzSucre},
		{"cg_miel_citron", "Chewing-gums miel-citron", CGMielCitron, []Item{Chicle, SucrePoudre, Miel, Citron}, 7, 470000, "Chiclé, sucre, miel et citrons.", "ferme:ruche," + pzCitr + "," + pzChic + "," + pzSucre},
		{"cg_mangue", "Chewing-gums à la mangue", CGMangue, []Item{Chicle, SucrePoudre, Mangue}, 6, 500000, "Chiclé, sucre et mangues.", "exotique:manguier," + pzChic + "," + pzSucre},
		{"cg_ananas", "Chewing-gums à l'ananas", CGAnanas, []Item{Chicle, SucrePoudre, Ananas}, 6, 530000, "Chiclé, sucre et ananas.", "exotique:ananas," + pzChic + "," + pzSucre},
		{"cg_cafe", "Chewing-gums au café", CGCafe, []Item{Chicle, SucrePoudre, CafeMoulu}, 6, 560000, "Chiclé, sucre et café moulu.", "exotique:moulin_cafe," + pzChic + "," + pzSucre},
		{"cg_tutti", "Chewing-gums tutti frutti", CGTutti, []Item{Chicle, SucrePoudre, Fraise, Citron, Orange, Ananas}, 8, 620000, "Chiclé, sucre, fraises, citrons, oranges et ananas.", "ferme:fraisier,exotique:ananas," + pzCitr + "," + pzOrang + "," + pzChic + "," + pzSucre},
	}},
}

// palaisBase : ce qu'une machine du palais fait pour les autres machines (pectine, chiclé) : pas de vitrine.
func palaisBase(it Item) bool { return it == Pectine || it == Chicle }

// prix de vente (un très gros lieu : il vient après le centre aquatique)
var palaisItems = map[Item]ItemInfo{
	Pectine:    {"Pectine", 400000},
	MarmCitron: {"Marmelade de citron", 1500000}, MarmOrange: {"Marmelade d'orange", 1550000},
	ConfFraise: {"Confiture de fraises", 1700000}, ConfPomme: {"Confiture de pommes", 1700000}, ConfPoire: {"Confiture de poires", 1750000},
	ConfBanane: {"Confiture de bananes", 1800000}, ConfLait: {"Confiture de lait", 1850000}, ConfAbricot: {"Confiture d'abricots", 1900000},
	ConfFigue: {"Confiture de figues", 1950000}, ConfMangue: {"Confiture de mangues", 2000000}, ConfCerise: {"Confiture de cerises", 2200000},
	ConfAnanas: {"Confiture d'ananas", 2300000}, ConfCoco: {"Confiture de noix de coco", 2600000}, ConfMure: {"Confiture de mûres", 2650000},
	SucreOrge: {"Sucres d'orge", 1100000}, CaramelMou: {"Caramels mous", 1150000}, OeufSucre: {"Œufs en sucre", 1200000}, BarbePapa: {"Barbe à papa", 1200000},
	BonbonFraise: {"Bonbons à la fraise", 1400000}, SucetteCerise: {"Sucettes à la cerise", 1450000}, BonbonMiel: {"Bonbons au miel", 1500000},
	Pralines: {"Pralines", 1650000}, PommeAmour: {"Pommes d'amour", 1800000}, CaramelSale: {"Caramels au beurre salé", 1900000}, Nougat: {"Nougat", 2300000},
	PereNoel: {"Père Noël en chocolat", 1300000}, OeufPaques: {"Œuf de Pâques", 1350000}, TabNoir: {"Tablette de chocolat noir", 1400000},
	TabLait: {"Tablette de chocolat au lait", 1550000}, RocherCoco: {"Rochers coco", 1650000}, TabOrange: {"Tablette à l'orange", 1700000},
	TabMangue: {"Tablette à la mangue", 1750000}, TabSel: {"Tablette à la fleur de sel", 1800000}, TabNoisette: {"Tablette aux noisettes", 1850000},
	Orangettes: {"Orangettes", 2000000}, Truffes: {"Truffes", 2100000}, PateTartiner: {"Pâte à tartiner", 2200000}, Mendiants: {"Mendiants", 2400000},
	BouchPoire: {"Bouchées à la poire Williams", 2600000}, BouchVodka: {"Bouchées à la vodka", 2700000}, BouchWhisky: {"Bouchées au whisky", 2850000}, BouchRhum: {"Bouchées au rhum", 3000000},
	PFPomme: {"Pâtes de fruits à la pomme", 1600000}, PFPoire: {"Pâtes de fruits à la poire", 1650000}, PFFraise: {"Pâtes de fruits à la fraise", 1700000},
	PFCerise: {"Pâtes de fruits à la cerise", 1750000}, PFAbricot: {"Pâtes de fruits à l'abricot", 1800000}, PFFigue: {"Pâtes de fruits à la figue", 1850000},
	PFCitron: {"Pâtes de fruits au citron", 1900000}, PFOrange: {"Pâtes de fruits à l'orange", 1950000}, PFBanane: {"Pâtes de fruits à la banane", 2000000},
	PFMangue: {"Pâtes de fruits à la mangue", 2100000}, PFAnanas: {"Pâtes de fruits à l'ananas", 2200000}, PFCoco: {"Pâtes de fruits à la noix de coco", 2400000},
}

// PalaisSold : ce que vendent ses vitrines (pour les listes : badges, commandes…).
var PalaisSold []Item

// palaisZones : les espaces (pour les équipes ; leur étendue est calculée au lancement).
var palaisZones []*ShopZone

// PalaisBX1 : mur droit du magasin ; PalaisCartX : la colonne des caddies ; PalaisAccessX,
// PalaisExitX : les routes d'entrée et de sortie du parking ; PalaisParkX : ses places.
var PalaisBX1, PalaisCartX, PalaisAccessX, PalaisParkX, PalaisExitX, PalaisW float64

// palaisMX : x de chaque machine ; palaisCell : rangée de chaque machine.
var palaisMX = map[string]float64{}
var palaisRow = map[string]int{}

func init() {
	for it, info := range palaisItems {
		Items[it] = info
	}
	// les quatre espaces de gauche à droite, côte à côte
	x := PalaisBX0 + 80
	for _, z := range palaisZoneSpecs {
		x0 := x
		inner := 0.0
		mx := x0 + 110
		for k, r := range z.recipes {
			if k%z.perRow == 0 {
				mx = x0 + 110
			}
			palaisMX[r.id] = mx
			palaisRow[r.id] = k / z.perRow
			mx += machineW(r) + stockBoxW
			inner = math.Max(inner, mx-x0)
			mx += palaisGap
		}
		n := len(palaisInputs(z))
		inner = math.Max(inner, float64(n)*190+60)
		inner = math.Max(inner, float64(len(z.recipes))*200+120)
		x1 := x0 + inner + 130
		costs := make([]float64, len(z.recipes)) // (un employé par machine)
		for k := range costs {
			costs[k] = math.Round(9000*math.Pow(1.42, float64(k))/100) * 100
		}
		palaisZones = append(palaisZones, &ShopZone{ID: z.id, Name: z.name, X0: x0, X1: x1, RestY: PalaisWallY - 25, Costs: costs})
		x = x1
		for _, r := range z.recipes {
			if !palaisBase(r.out) {
				PalaisSold = append(PalaisSold, r.out)
			}
		}
	}
	PalaisBX1 = x + 60
	PalaisCartX = PalaisBX1 + 40
	PalaisAccessX = PalaisCartX + 410
	PalaisParkX = PalaisCartX + 510
	PalaisExitX = PalaisParkX + palaisParkCols*superSpotW + 140
	PalaisW = PalaisExitX + 500
}

// palaisInputs : les ingrédients d'un espace (une palette chacun), dans l'ordre des recettes.
func palaisInputs(z *palaisZone) []Item {
	var out []Item
	seen := map[Item]bool{}
	for _, r := range z.recipes {
		for _, it := range r.in {
			if !palaisBase(it) && !seen[it] {
				seen[it] = true
				out = append(out, it)
			}
		}
	}
	return out
}

// palaisPtsNames : les cartes des points du primaire, par espace (vitesse, rentabilité).
var palaisPtsNames = map[string][2]string{
	"confitures": {"Confitures : vitesse", "Confitures : rentabilité"},
	"bonbons":    {"Bonbons : vitesse", "Bonbons : rentabilité"},
	"chocolats":  {"Chocolats : vitesse", "Chocolats : rentabilité"},
	"pates":      {"Pâtes de fruits : vitesse", "Pâtes de fruits : rentabilité"},
	"chewinggum": {"Chewing-gums : vitesse", "Chewing-gums : rentabilité"},
}

// PalaisGateX : l'entrée (le sas, sous les caddies).
func PalaisGateX() float64 { return PalaisCartX + 150 }

// PalaisCarts : caddies au niveau l (10 au départ, +5 par achat ; autant que de places de parking au plus).
func PalaisCarts(l int) int { return min(palaisParkMax, palaisCart0+palaisCartUp*l) }

// PalaisParks : places de parking au niveau l.
func (p *Place) PalaisParks(l int) int { return min(len(p.Parks), palaisPark0+palaisParkUp*l) }

const (
	palaisCart0, palaisCartUp = 10, 5
	palaisPark0, palaisParkUp = 10, 6
	palaisParkMax             = palaisParkCols * 8                                              // places du parking (4 allées, deux rangées)
	PalaisCustPerShelf        = 2                                                               // clients à la fois par étal ouvert (× marketing)
	palaisCartMax             = (palaisParkMax - palaisCart0 + palaisCartUp - 1) / palaisCartUp // niveaux de caddies (12/12 : autant que de places ; 16 avant)
)

// palaisCartCosts : le prix des « Caddies +5 » (les 16 premiers comme avant, ×1,55 ; ensuite ×1,2).
func palaisCartCosts() []float64 {
	c := make([]float64, palaisCartMax)
	for l := range c {
		if l < 16 {
			c[l] = math.Round(15000 * math.Pow(1.55, float64(l)))
		} else {
			c[l] = math.Round(c[l-1] * 1.2)
		}
	}
	return c
}

func newPalais(g *Game) *Place {
	W := PalaisW
	var recipes []recipe
	for _, z := range palaisZoneSpecs {
		recipes = append(recipes, z.recipes...)
	}
	sp := workshopSpec{id: "palais", name: "Le Palais des Douceurs", price: palaisPrice, seed: 97, recipes: recipes,
		staff: "Confiseurs", cashCost: 20000, staffCosts: []float64{1}, upBase: 30000, sign: "Vitrine", bio: "Fait maison",
		w: W, perRow: 99, docks: []string{}, tall: true}
	p := newWorkshop(g, sp)
	p.W = W
	gx := PalaisGateX()
	// comme au supermarché : on gare sa voiture, on prend un caddie en bas de leur colonne,
	// on passe le sas et on entre dans le magasin par la droite
	p.Gate = V{gx, 1590}
	p.Inside = V{PalaisBX1 - 60, 1600}
	p.cartSpot = V{gx, 1400}
	p.SpawnL = V{-300, roadY + 60}
	p.SpawnR = V{W + 300, roadY + 60}
	p.RestSpot = V{PalaisBX1 - 300, 1300}
	p.SpawnBase = 4
	p.MaxCust = 60
	p.LeaveOff = V{0, 80}
	p.RepGain = 0.004
	p.OnlyStocked = true // (comme au supermarché : on ne vient que pour ce qui est en vitrine, réservé à l'avance)
	// les clients ne vont jamais dans les entrepôts ni dans les ateliers
	p.NoCust = []Rect{{PalaisBX0, -PalaisLift, PalaisBX1 - PalaisBX0, PalaisWallY + 20 + PalaisLift}}
	p.Parks = nil
	p.parkHalf = 100 // (le passage piéton, face aux caddies : ParkX)
	p.setupPalaisParking()

	// on enlève ce que l'atelier générique a posé : palettes, caisse, poubelle, et la vitrine de la pectine
	keep := p.Stations[:0]
	for _, s := range p.Stations {
		if s.Kind == Pallet || s.Kind == Register || s.Kind == Trash || (s.Kind == Shelf && palaisBase(s.Item)) {
			continue
		}
		keep = append(keep, s)
	}
	p.Stations = keep
	sy := palaisShY
	for zi, z := range palaisZoneSpecs {
		zone := palaisZones[zi]
		// palettes, dans l'entrepôt (en haut)
		ins := palaisInputs(z)
		step := math.Min(220, (zone.X1-zone.X0-120)/float64(len(ins)))
		px := (zone.X0+zone.X1)/2 - step*float64(len(ins))/2 + (step-160)/2
		for i, it := range ins {
			x := px + float64(i)*step
			s := &Station{ID: "palette_" + z.id + "_" + itoa(int(it)), Name: "Palette : " + Items[it].Name, Kind: Pallet, Item: it, PileMax: 40, Built: true, Team: z.id}
			s.Body = Rect{x, palaisPalY, 160, 90}
			s.Zone = Rect{x - 5, palaisPalY + 110, 170, 90}
			p.Stations = append(p.Stations, s)
		}
		// machines (trois rangées) et vitrines (dans l'ordre d'achat, centrées dans l'espace)
		nsh := 0
		for _, r := range z.recipes {
			if !palaisBase(r.out) {
				nsh++
			}
		}
		sx0 := (zone.X0+zone.X1)/2 - float64(nsh)*200/2 + 25
		k := 0
		for _, r := range z.recipes {
			s := p.Station(r.id)
			s.Team = z.id
			x, y := palaisMX[r.id], palaisRow0+float64(palaisRow[r.id])*palaisRowG
			mw := machineW(r)
			s.Body = Rect{x, y, mw, 150}
			s.Zone = Rect{x - 10, y + 150 + 18, mw - 130, 90}
			s.OutZone = Rect{x + mw - 120, y + 150 + 18, 130, 90}
			if palaisBase(r.out) {
				s.PileMax = 30 // (il en fait d'avance pour tous les chaudrons)
			}
			for _, u := range p.Unlocks {
				if u.ID == r.id {
					c := s.Body.C()
					u.Zone = Rect{c.X - 90, c.Y - 65, 180, 130}
				}
			}
			sh := p.Station("etal_" + itoa(int(r.out)))
			if sh == nil {
				continue
			}
			sh.Team = z.id
			sx := sx0 + float64(k)*200
			k++
			sh.Body = Rect{sx, sy, 150, shelfH}
			sh.Zone = Rect{sx - 10, sy - 95, 170, 92}
			sh.Spot = V{sx + 75, sy + shelfH + 38}
		}
		// (31/12, « centre quand tu peux, ou pile au-dessus de la machine ») chaque palette de l'espace au-dessus
		// des machines qui s'en servent (alignPallets), sans sortir de l'espace ni toucher la poubelle
		var pals []*Station
		for _, s := range p.Stations {
			if s.Kind == Pallet && s.Team == z.id {
				pals = append(pals, s)
			}
		}
		p.alignPallets(pals, zone.X0+40, math.Min(zone.X1-40, PalaisBX1-180)-160, 220, nil)
	}
	// les caisses : une rangée en bas, serrées près de l'entrée (comme au supermarché)
	for i := 0; i < palaisRegs; i++ {
		x := PalaisBX1 - 460 - float64(i)*palaisRegStep
		id, key, unl := "caisse", "caissiere", ""
		if i > 0 {
			id, key, unl = "caisse"+itoa(i+1), "caissiere"+itoa(i+1), "caisse"+itoa(i+1)
		}
		r := &Station{ID: id, Name: "Caisse " + itoa(i+1), Kind: Register, HireKey: key, Unlock: unl, QueueDown: 2, QueueLane: true}
		r.Body = Rect{x, PalaisRegY, 220, shelfH}
		r.Spot = V{x + 110, PalaisRegY - 40}
		r.Zone = Rect{x + 25, PalaisRegY - 100, 170, 96}
		r.QueueHead = V{x + 110, PalaisRegY + 106}
		r.Built = unl == ""
		p.Stations = append(p.Stations, r)
		if unl != "" {
			c := r.Body.C()
			p.Unlocks = append(p.Unlocks, &Unlock{ID: unl, Name: "Caisse " + itoa(i+1), Cost: math.Round(20000 * math.Pow(2, float64(i-1))),
				Zone: Rect{c.X - 90, c.Y - 60, 180, 120}})
		}
	}
	// la poubelle, au bout de l'entrepôt
	trash := &Station{ID: "poubelle", Name: "Poubelle", Kind: Trash}
	trash.Body = Rect{PalaisBX1 - 140, palaisPalY + 10, 70, 70}
	trash.Zone = Rect{PalaisBX1 - 160, palaisPalY + 90, 110, 110}
	trash.Built = true
	p.Stations = append(p.Stations, trash)

	// améliorations : pas d'« ouvriers » communs (des confiseurs par espace), pas de drones (pas de quai)
	k := p.key
	ups := p.ups[:0]
	for _, u := range p.ups {
		if u.Key == k("ouvriers") || u.Key == k("caissiere") || len(u.Key) > len(k("drone")) && u.Key[:len(k("drone"))] == k("drone") {
			continue
		}
		ups = append(ups, u)
	}
	p.ups = ups
	for i := 0; i < palaisRegs; i++ {
		key := "caissiere"
		if i > 0 {
			key += itoa(i + 1)
		}
		p.ups = append(p.ups, &Upgrade{Key: k(key), Name: "Caissière (caisse " + itoa(i+1) + ")", Max: 1, Costs: []float64{math.Round(20000 * math.Pow(1.8, float64(i)))},
			Desc: func(int) string { return "Elle encaisse à ta place." }})
	}
	p.ups = append(p.ups,
		&Upgrade{Key: k("caddies"), Name: "Caddies +5", Max: palaisCartMax, Costs: palaisCartCosts(),
			Desc: func(l int) string { return itoa(PalaisCarts(l)) + " caddies." }},
		&Upgrade{Key: k("parking"), Name: "Parking +6", Max: (len(p.Parks) - palaisPark0 + palaisParkUp - 1) / palaisParkUp, Base: 15000, Mult: 1.45,
			Desc: func(l int) string { return itoa(p.PalaisParks(l)) + " places de parking." }},
	)
	p.ups = append(p.ups, p.teamUpgrades("Confiseur", "Il ne travaille que dans son espace : palettes, machines et vitrines.")...)
	// cases au sol : les caissières, à droite de leur caisse ; caddies et parking près d'eux
	spots := p.Spots[:0]
	for _, s := range p.Spots {
		if s.ID == "ouvriers" || s.ID == "caissiere" || s.Shelf != nil {
			continue
		}
		spots = append(spots, s)
	}
	p.Spots = spots
	spot := func(id, label string, z Rect, needs string, done func(int) string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Needs: needs, Done: done})
	}
	for i := 0; i < palaisRegs; i++ {
		r := p.Station("caisse")
		if i > 0 {
			r = p.Station("caisse" + itoa(i+1))
		}
		id := "caissiere"
		if i > 0 {
			id = "caissiere" + itoa(i+1)
		}
		spot(id, "Caissière", Rect{r.Body.X + 232, PalaisRegY - 104, 130, 120}, "", func(int) string { return "Caissière embauchée !" })
		// (10/12, signalé : les caissières des caisses 2 à 8 ne s'affichaient jamais : « Needs » lit
		// un niveau, et une caisse achetée est une station construite)
		p.Spots[len(p.Spots)-1].NeedsBuilt = r.ID
	}
	p.Top = -PalaisLift
	p.Lift = PalaisLift
	yard := p.Stations[:0] // (la zone du joueur, refaite sous la route : sans le vestiaire et le kiosque de l'atelier)
	for _, s := range p.Stations {
		if !s.yard {
			yard = append(yard, s)
		}
	}
	p.Stations = yard
	// la zone du joueur sous la route, face aux caddies (comme au supermarché) : les confiseurs
	// de chaque espace, les vitrines et l'entrepôt ; caddies et parking dans la colonne des caddies
	p.H = roadY + 660
	const confRow = 170.0 // (10/12, demandé : une ligne pour les confiseurs, en haut, près du bâtiment)
	p.setupYardH(gx-760, roadY+210+confRow)
	p.Yard.Y -= confRow
	p.Yard.H += confRow
	p.yardOff = confRow
	p.teamSpots("Confiseur")
	// (10/12, signalé : on les trouvait mal parmi les téléporteurs) une ligne à eux, en haut de la
	// zone du joueur (agrandie pour eux), tout près du bâtiment
	p.H = p.Yard.Y + p.Yard.H + 80
	row := []string{"etals", "entrepot"} // (demandé : les vitrines, l'entrepôt, puis les confiseurs)
	for _, z := range palaisZones {
		row = append(row, teamKey(z.ID))
	}
	for i, id := range row {
		if s := p.spot(id); s != nil {
			s.Zone = Rect{p.Yard.X + 300 + float64(i)*150, p.Yard.Y + 25, 130, 124}
		}
	}
	// la caisse des commandes, dans la colonne des caddies (au-dessus des caddies rangés)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	cmd.Body = Rect{PalaisCartX + 60, 760, 180, 60}
	cmd.Zone = Rect{PalaisCartX + 40, 850, 220, 100}
	cmd.place = p.ID
	p.Stations = append(p.Stations, cmd)
	spot("caddies", "Caddies +5", Rect{PalaisCartX + 80, 430, 140, 124}, "", func(l int) string { return itoa(PalaisCarts(l)) + " caddies !" })
	spot("parking", "Parking +6", Rect{PalaisAccessX - 70 + 140 + 10, -200, 140, 124}, "", func(l int) string { return itoa(p.PalaisParks(l)) + " places de parking !" })
	return p
}

// setupPalaisParking : le parking à droite (comme celui du supermarché) : quatre allées, une
// rangée de places de chaque côté ; les places les plus proches des caddies d'abord (le bas
// de chaque colonne en premier).
func (p *Place) setupPalaisParking() {
	for c := 0; c < palaisParkCols; c++ {
		x := PalaisParkX + 60 + float64(c)*superSpotW
		for i := len(PalaisAisles) - 1; i >= 0; i-- {
			a := PalaisAisles[i]
			p.Parks = append(p.Parks, &PSpot{Pos: V{x, a + 105}, Aisle: a}, &PSpot{Pos: V{x, a - 105}, Aisle: a})
		}
	}
}

// palaisArrive : la voiture arrive par la route du bas, monte la route d'accès (à gauche du
// parking) et roule vers la droite dans son allée.
func (p *Place) palaisArrive(c *Customer) bool {
	var free []*PSpot
	for _, s := range p.Parks[:p.ParksBought()] {
		if !s.used {
			free = append(free, s)
		}
	}
	if len(free) == 0 {
		return false
	}
	s := free[0] // (la plus proche de l'entrée)
	if len(free) > 1 && p.rand() < 0.4 {
		s = free[p.rng.Intn(min(len(free), 8))]
	}
	s.used = true
	v := &Vehicle{Kind: VCar, Look: c.Look, Rider: true, spot: s, cust: c, speed: 300}
	ax := PalaisAccessX
	if p.rng.Intn(2) == 0 {
		v.Pos = V{-250, laneE}
		v.path = []V{{ax, laneE}}
	} else {
		v.Pos = V{p.W + 250, laneW}
		v.path = []V{{ax, laneW}}
	}
	v.path = append(v.path, V{ax, s.Aisle}, V{s.Pos.X, s.Aisle}, s.Pos)
	v.Dir = v.path[0].Sub(v.Pos).Norm()
	p.Vehicles = append(p.Vehicles, v)
	c.veh = v
	c.Pos = s.Pos
	return true
}

// palaisWalkFromCar : de la voiture, le long de l'allée, jusqu'aux caddies (le reste est dans c.path).
func (p *Place) palaisWalkFromCar(s *PSpot) []V {
	return []V{{s.Pos.X, s.Aisle - 40}, {PalaisAccessX - 60, s.Aisle - 40}}
}

// palaisLeavePath : après la caisse, il ressort par le sas, rend son caddie et retourne à sa voiture.
func (p *Place) palaisLeavePath(c *Customer) []V {
	path := []V{c.Pos.Add(V{0, 60}), p.Inside, V{PalaisBX1 + 10, p.Gate.Y}, p.Gate, p.cartSpot}
	if c.veh == nil || c.veh.spot == nil {
		return append(path, V{PalaisAccessX, roadY - 60})
	}
	s := c.veh.spot
	return append(path, V{PalaisAccessX - 60, s.Aisle - 40}, V{s.Pos.X, s.Aisle - 40}, s.Pos)
}

// palaisDepart : la voiture recule dans l'allée, roule vers la droite jusqu'à la route de
// sortie, qui descend jusqu'à la route du bas ; elle repart vers la droite.
func (p *Place) palaisDepart(v *Vehicle) {
	v.State, v.Rider = 2, true
	s := v.spot
	ex := PalaisExitX
	v.path = []V{{s.Pos.X, s.Aisle}, {ex, s.Aisle}, {ex, laneE}, {p.W + 300, laneE}}
	v.backing = true
	v.cust = nil
}

// palaisPallet : la palette la moins remplie de ce produit (chaque espace a les siennes).
func (p *Place) palaisPallet(it Item) *Station {
	var best *Station
	for _, s := range p.byItem(it) {
		if s.Kind != Pallet || !s.Built {
			continue
		}
		if !p.palaisZoneUses(s.Team, it) {
			continue // (cet espace n'a encore aucune machine qui s'en sert)
		}
		if best == nil || float64(s.Pile)/float64(max(1, s.PileMax)) < float64(best.Pile)/float64(max(1, best.PileMax)) {
			best = s
		}
	}
	return best
}

// palaisZoneUses : une machine construite de cet espace se sert de ce produit.
func (p *Place) palaisZoneUses(team string, it Item) bool {
	for _, s := range p.Stations {
		if s.Kind == Machine && s.Built && s.Team == team {
			for _, in := range s.Inputs {
				if in == it {
					return true
				}
			}
		}
	}
	return false
}

// palaisWants : comme au supermarché (13/12, demande), un client veut entre 3 et (étals ouverts × 2) articles,
// 1 à 4 par étal (plus avec le panier moyen). Pour ne pas traverser tout le palais, il fait ses courses dans
// un espace, puis, s'il lui en faut plus, dans les espaces voisins, de proche en proche.
func (p *Place) palaisWants(c *Customer, shelves []*Station) {
	var open []string
	for _, z := range palaisZones {
		for _, s := range shelves {
			if s.Team == z.ID {
				open = append(open, z.ID)
				break
			}
		}
	}
	if len(open) == 0 {
		return
	}
	built := 0
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built && !s.NoSale {
			built++
		}
	}
	total := 3
	if built*2 > 3 {
		total = 3 + p.rng.Intn(built*2-2)
	}
	extra := p.ptsF("pts_panier")
	i := p.rng.Intn(len(open))
	order := []string{open[i]} // l'espace de départ, puis ses voisins, de plus en plus loin
	for d := 1; d < len(open); d++ {
		if j := i - d; j >= 0 {
			order = append(order, open[j])
		}
		if j := i + d; j < len(open) {
			order = append(order, open[j])
		}
	}
	if p.rand() < 0.5 && len(order) > 2 { // (à gauche ou à droite d'abord)
		order[1], order[2] = order[2], order[1]
	}
	for _, z := range order {
		if total <= 0 {
			break
		}
		var mine []*Station
		for _, s := range shelves {
			if s.Team == z {
				mine = append(mine, s)
			}
		}
		p.rng.Shuffle(len(mine), func(a, b int) { mine[a], mine[b] = mine[b], mine[a] })
		for _, s := range mine {
			if total <= 0 {
				break
			}
			n := 1 + p.rng.Intn(4) + int(extra)
			if p.rand() < extra-math.Floor(extra) {
				n++
			}
			n = min(n, total, s.Stock-s.booked)
			if n <= 0 {
				continue
			}
			total -= n
			s.booked += n
			c.Wants = append(c.Wants, Want{It: s.Item, N: n, Booked: n})
		}
	}
	// le reste de sa liste, comme au supermarché : sur les étals ouverts des mêmes espaces (dans le même ordre),
	// sans réserver ; il prendra ce qu'il trouve à son passage, ou attendra un peu qu'on remplisse
	for pass := 0; total > 0 && pass < 50; pass++ {
		for _, z := range order {
			for _, s := range p.Stations {
				if total <= 0 {
					break
				}
				if s.Kind != Shelf || !s.Built || s.NoSale || s.Team != z {
					continue
				}
				n := min(total, 1+p.rng.Intn(3))
				total -= n
				found := false
				for i := range c.Wants {
					if c.Wants[i].It == s.Item {
						c.Wants[i].N += n
						found = true
					}
				}
				if !found {
					c.Wants = append(c.Wants, Want{It: s.Item, N: n})
				}
			}
		}
	}
}

// palaisCanSpawn : un caddie et une place de parking libres ? Sinon, comme au supermarché, le
// client repart aussitôt, mécontent (12/12, demande) ; sauf si tout est déjà acheté (ce n'est
// plus la faute du joueur : personne de plus ne vient).
func (p *Place) palaisCanSpawn() bool {
	park := false
	for _, s := range p.Parks[:p.ParksBought()] {
		if !s.used {
			park = true
			break
		}
	}
	cart := p.CartsFree() > 0
	if park && cart {
		return true
	}
	if (!park && p.ParksBought() >= len(p.Parks)) || (!cart && p.g.Levels[p.key("caddies")] >= palaisCartMax) {
		return false
	}
	p.Refused++
	p.g.Stats.Missed++
	p.reputation(-0.02)
	at := V{PalaisAccessX, 200}
	if park {
		at = V{PalaisCartX + 150, 1080}
		p.RefusedCart++
	} else {
		p.RefusedPark++
	}
	p.g.emit(Event{Kind: EvAngry, Pos: at})
	return false
}

// palaisVisible : chaque espace montre son prochain déblocage ; les caisses, la suivante.
func (p *Place) palaisVisible(u *Unlock) bool {
	if u.Done || (u.Requires != nil && !u.Requires()) {
		return false
	}
	for _, s := range p.Stations {
		if s.Unlock == u.ID && s.Kind == Machine {
			return p.firstInZone(u)
		}
	}
	for _, v := range p.Unlocks {
		if !v.Done && p.Station(v.ID) != nil && p.Station(v.ID).Kind == Register {
			return v == u
		}
	}
	return false
}

// PalaisShowcase : un Palais des Douceurs tout équipé, palettes pleines, plein de clients
// (captures d'écran).
func (g *Game) PalaisShowcase() {
	p := g.Place("palais")
	p.Owned = true
	for _, u := range p.Unlocks {
		if !u.Done {
			p.complete(u)
		}
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	for i := 0; i < 30*60*6; i++ {
		if i%300 == 0 {
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		p.step(1.0/30, false)
	}
}
