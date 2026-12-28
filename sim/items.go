package sim

// Item est une marchandise que l'on peut porter, transformer ou vendre.
// (L'ordre ne doit pas changer : les sauvegardes s'en servent. On ajoute à la fin.)
type Item int

const (
	Ble Item = iota
	Mais
	Farine
	Pain
	Oeuf
	Legume
	Lait
	Fleur
	Miel
	Gateau
	Canne
	Fromage
	Saucisse
	FarineMais
	Fruit
	Creme
	Sucre
	Cacao
	Chocolat
	BaguetteMais
	PainMele
	Brioche
	PainEpices
	Tarte
	GateauFruits
	GlaceVanille
	GlaceFruits
	GlaceChoco
	Crayons // fournitures de l'école (ne se vendent pas)
	Cahiers
	Geometrie
	Atlas
	Calculatrice
	Microscope
	Ordinateur
	Blouse
	GlaceFruitLait // (ajoutée à la fin : les sauvegardes rangent les produits par numéro)
	// version 4.0
	LaitChevre
	LaitBrebis
	CuisseCanard
	CafeVert
	CafeGrains
	CafeMoulu
	Beurre
	FromageBlanc
	FromageChevre
	FromageBrebis
	Yaourt
	YaourtChevre
	YaourtBrebis
	Croissant
	PainChoco
	// version 4.1 : la serre, le verger, le sucre en deux étapes, les glaces aux fruits
	Carotte
	Tomate
	Courgette
	Poireau
	Chou
	PommeDeTerre
	Fraise
	Pomme
	Poire
	Cerise
	Abricot
	Figue
	GrainesCarotte // sachets de graines (gratuits, ne se vendent pas)
	GrainesTomate
	GrainesCourgette
	GrainesPoireau
	GrainesChou
	PlantsPdt
	SucreRoux
	SucreMorceaux
	SucrePoudre
	SorbetFraise
	SorbetCerise
	GlaceFraise
	GlaceCerise
	GlacePoireChoco
	// étape 6 : la ferme d'élevage et la boucherie-charcuterie
	Foin
	Poulet // vivants (ferme d'élevage)
	Canard
	Vache
	Veau
	Mouton
	Agneau
	Cochon
	PouletAbattu // carcasses (frigos de la ferme d'élevage)
	CanardAbattu
	Boeuf
	VeauCarcasse
	MoutonCarcasse
	AgneauCarcasse
	Porc
	PouletCru // boucherie-charcuterie
	PouletRoti
	CuissePoulet
	Aiguillettes
	Magret
	FoieGras
	Steak
	SteakHache
	RotiBoeuf
	MorceauxVeau
	Gigot
	CoteAgneau
	Jambon
	Cotelette
	Pate
	// la ferme exotique
	Ananas
	Banane
	NoixCoco
	Mangue
	Riz
	Vanille
	FeuillesThe
	The
	Cannelle
	// le port
	Sardine
	Cabillaud
	Thon
	Saumon
	Huitre
	Moule
	SaintJacques
	Gambas
	// le glacier (nouvelles recettes)
	SorbetMangue
	SorbetAnanas
	GlaceCoco
	GlaceCafe // (ajoutée à la fin : les sauvegardes rangent les produits par numéro)
	// le domaine (vigne, houblon, distillerie)
	Houblon
	Raisin
	JusRaisin
	VinBlanc
	VinRouge
	Biere
	JusPomme
	Cidre
	AlcoolPoire
	Vodka
	Whisky
	PainMie // (boulangerie, ajouté à la fin : les sauvegardes rangent les produits par numéro)
	// la pâtisserie (le gâteau au chocolat existait déjà : Gateau)
	TartePommes
	RizLait
	Clafoutis
	Eclair
	Fraisier
	// la ferme exotique : deux arbres de plus (après le manguier)
	Citron
	Orange
	Limonade  // (pressoir à citrons, ferme exotique)
	JusOrange // (pressoir à oranges, ferme exotique)
	// produits d'un futur lieu (le supermarché leur garde déjà un rayon)
	Noisette
	Noix
	Olive
	// la crêperie : la crêpe nature (faite sans arrêt), puis les crêpes garnies (sur commande)
	CrepeNature
	CrepeSucre
	CrepeBananeChoco
	CrepePommeCannelle
	CrepePoireVanille
	CrepeSaucisseOeuf
	CrepeThonPoireau
	CrepeCanard
	CrepeSteakBrebis
	PilonPoulet // (boucherie, après les cuisses)
	Avocat      // (ferme exotique, après les mangues)
	TarteCitron // (pâtisserie, entre les éclairs et les fraisiers)
	Concombre   // (serre de ma ferme, 7e colonne)
	// l'huilerie : trois graines (non vendables) et six huiles
	Tournesol
	Colza
	Lin
	HuileTournesol
	HuileColza
	HuileOlive
	HuileLin
	HuileNoisette
	HuileNoix
	Poivre      // (ferme exotique, espace épices)
	Sel         // (port : le marais salant)
	BaiesPoivre // (ferme exotique : récoltées, elles partent au séchoir à poivre)
	// le port, second ponton : coquillages et crustacés
	Bigorneau
	Palourde
	Nori // (4/12 : à la place des crabes, même rang : les algues séchées du séchoir)
	Tourteau
	Araignee
	Langoustine
	Homard
	Langouste
	AlgueFraiche // (port : le bassin à algues ; elles partent au séchoir, deviennent de la nori)
	// la pizzeria : la pâte (le pizzaïolo, sans arrêt), puis les pizzas des chefs
	PatePizza
	PizzaCremeSaumon
	PizzaPouletAnanas
	Pizza3Fromages
	PizzaOeufOlive
	PizzaJambon
	PizzaMagretFigue
	// les pizzas crues : garnies par les chefs, elles passent au four (étape 2 de la pizzeria)
	CrueCremeSaumon
	CruePouletAnanas
	Crue3Fromages
	CrueOeufOlive
	CrueJambon
	CrueMagretFigue
	// le salon de coiffure : les objets des étagères (shampoing, puis les outils des coupes)
	Shampoing
	ApresShampoing
	SerumBrillance
	Tondeuse
	Ciseaux
	Rasoir
	MousseRaser
	Cire
	Peigne
	Coloration
	BrosseRonde
	FerLisser
	FerBoucler
	Laque
	Epingles
	PapierAlu
	Bigoudis
	Gel
	Craie
	Elastiques
	Barrettes
	Perles
	Paillettes
	ViandeZoo // morceau de viande (zoo : une carcasse de bœuf en donne 50)
	// le domaine (7/12) : le rhum, fait avec la canne à sucre de la ferme exotique
	SiropCanne
	Rhum
	// la pâtisserie (7/12) : le donut (4 ingrédients) et le cannelé (7, avec le rhum du domaine)
	Donut
	Canele
	// le Palais des Douceurs (9/12) : confitures, bonbons, chocolats, pâtes de fruits (palais.go)
	Pectine // (faite avec des pommes, pour les pâtes de fruits ; ne se vend pas)
	MarmCitron
	MarmOrange
	ConfFraise
	ConfPoire
	ConfPomme
	ConfBanane
	ConfMangue
	ConfAbricot
	ConfFigue
	ConfCerise
	ConfAnanas
	ConfCoco
	ConfLait
	SucreOrge
	CaramelMou
	CaramelSale
	OeufSucre
	BonbonFraise
	SucetteCerise
	BonbonMiel
	PommeAmour
	BarbePapa
	Nougat
	Pralines
	PereNoel
	OeufPaques
	RocherCoco
	BouchPoire
	BouchWhisky
	BouchRhum
	BouchVodka
	TabNoir
	TabLait
	TabMangue
	TabOrange
	TabSel
	TabNoisette
	PateTartiner
	Orangettes
	Truffes
	Mendiants
	PFFraise
	PFPomme
	PFPoire
	PFCerise
	PFAbricot
	PFFigue
	PFAnanas
	PFBanane
	PFCoco
	PFMangue
	PFCitron
	PFOrange
	// la mine (11/12) : minerais, lingots, pierres (mine.go)
	Charbon
	MineraiFer
	MineraiCuivre
	MineraiOr
	LingotFer
	LingotCuivre
	LingotOr
	SaphirBrut // (12/12 : à la place du jade)
	Saphir
	EmeraudeBrute
	Emeraude
	RubisBrut
	Rubis
	DiamantBrut
	Diamant
	// la bijouterie (11/12) : 50 bijoux, 10 par zone (bijou.go, BijItem)
	BijFirst
	// l'argent (12/12) : après les 50 bijoux, pour que les numéros des anciens produits ne bougent pas
	// (sauvegardes) : son minerai, son lingot, puis les 10 bijoux de la zone de l'argent
	MineraiArgent = BijFirst + 50
	LingotArgent  = BijFirst + 51
	BijArgFirst   = BijFirst + 52
	// le restaurant japonais (13/12, japon.go) : le riz cuit, le saké, puis les quinze plats
	RizCuit  = BijFirst + 62
	Sake     = BijFirst + 63
	JapDish0 = BijFirst + 64
	// le topaze et l'obsidienne (13/12) : leurs pierres brutes et pures, puis les 10 bijoux de chaque zone
	TopazeBrut      = BijFirst + 79
	Topaze          = BijFirst + 80
	ObsidienneBrute = BijFirst + 81
	Obsidienne      = BijFirst + 82
	BijTopFirst     = BijFirst + 83
	BijObsFirst     = BijFirst + 93
	// l'herboristerie (14/12, herbo.go) : ses herbes et ses produits, puis la glace à la menthe du glacier
	HerbFirst = BijFirst + 103
	// le thé vert du restaurant japonais (14/12, la théière : le thé de la ferme exotique)
	TheVert = BijFirst + 134
	// la pharmacie (15/12, pharma.go) : les neuf plantes rares, puis les dix médicaments
	PharFirst = BijFirst + 135
	// le sapotillier (17/12, sapotille.go) : ses sapotilles, sa sève et le chiclé, les chewing-gums du palais,
	// les milk-shakes de la crèmerie, la tarte de la pâtisserie et la glace du glacier
	SapoFirst = BijFirst + 154
	// le mûrier (18/12, mure.go) : ses mûres, puis le milk-shake, la glace, la tarte et la confiture à la mûre
	MureFirst = BijFirst + 185
	// le fleuriste (18/12, fleuriste.go) : ses douze fleurs, ses bouquets et ses compositions
	FleurFirst = BijFirst + 190
	TeintFirst = BijFirst + 220
	ParfFirst  = BijFirst + 256
	FilFirst   = BijFirst + 293 // (19/12, filature.go)
	ModeFirst  = BijFirst + 324 // (19/12, mode.go)
	// les perles (19/12) : la perle des huîtres perlières du port, puis les 10 bijoux de la zone des perles
	Perle         = BijFirst + 403
	BijPerleFirst = BijFirst + 404
	// le restaurant de la mer (21/12, mer.go) : ses quatre entrées et ses quatre plats (par paires)
	MerFirst = BijFirst + 414
	// le sylviculteur (22/12, sylvi.go) : ses cinq bois, puis son bois de chauffage
	SylFirst = BijFirst + 422
	// (23/12) le sylviculteur, pour la papeterie : quatre bois de plus, la pâte à papier, les bols, les jouets et les
	// crayons ; puis la papeterie (papeterie.go)
	Syl2First = BijFirst + 436
	PapFirst  = BijFirst + 444
	// (24/12) le bricolage (brico.go) : le bois de pin du sylviculteur, puis ses quinze produits
	BricoFirst = BijFirst + 456
	// (25/12) le magasin de meubles (meubles.go) : les bois rares du sylviculteur (teck, acajou, ébène), puis ses
	// seize meubles
	MeubFirst = BijFirst + 472
	// (26/12) l'hôtel (hotel.go) : les draps et la serviette de bain, tissés à la filature
	HotFirst = BijFirst + 491
	// (29/12) le Grand Restaurant (grand.go) : ses douze plats (une entrée, un plat, un dessert : par trois)
	GrandFirst = BijFirst + 493
	// (30/12) la fabrique de pâtes (pates.go) : la semoule, puis ses douze pâtes
	PatesFirst = BijFirst + 505
	// (30/12) le restaurant italien (italien.go) : ses douze assiettes de pâtes
	ItalFirst = BijFirst + 518
	// (31/12) l'animalerie (animalerie.go) : ses douze produits, puis ses neuf animaux
	AnimFirst = BijFirst + 530
	// (31/12) la clinique vétérinaire (veto.go) : les six remèdes de son laboratoire
	VetFirst = BijFirst + 551
	// (31/12) le cirque (cirque.go) : les costumes (la Mode), le maquillage (la parfumerie), les accessoires (le bricolage)
	CirqFirst = BijFirst + 557
	// (25/12/2026) la Saucière (sauciere.go) : les graines de moutarde, le vinaigre, puis ses treize sauces
	SauceFirst = BijFirst + 572
	// (28/12/2026) le platine (son testeur : « après l'or à la mine, rajouter le platine, et donc une zone de plus à
	// la bijouterie ») : son minerai, son lingot, puis les dix bijoux de sa zone
	MineraiPlatine = BijFirst + 587
	LingotPlatine  = BijFirst + 588
	BijPlatFirst   = BijFirst + 589
	NItems         = BijFirst + 599
)

type ItemInfo struct {
	Name  string
	Price float64
}

// (Des produits ne servent plus — pain d'épices, tarte et gâteau aux fruits, sorbet et glace aux fruits,
// glaces et sorbets cerise et fraise, cuisses de canard, sucre roux, sachets de graines — mais restent dans
// la liste : leur numéro est dans les sauvegardes. Ils ne sont pas traduits dans langues/en.txt.)
var Items = [NItems]ItemInfo{
	Ble:               {"Blé", 3},
	Mais:              {"Maïs", 5},
	Farine:            {"Farine de blé", 10},
	Pain:              {"Baguette", 30},
	Oeuf:              {"Œufs", 12},
	Legume:            {"Légumes", 15},
	Lait:              {"Lait", 30},
	Fleur:             {"Fleurs", 24},
	Miel:              {"Miel", 70},                 // (21/12, demande : plus que les mûres, 60 ; avant 40)
	Gateau:            {"Gâteau au chocolat", 1600}, // (pâtisserie)
	Canne:             {"Canne à sucre", 20},
	Fromage:           {"Fromage de vache", 55},
	Saucisse:          {"Saucisses", 90},
	FarineMais:        {"Farine de maïs", 12},
	Fruit:             {"Fruits", 22},
	Creme:             {"Crème", 40},
	Sucre:             {"Sucre", 32},
	Cacao:             {"Cacao", 35},
	Chocolat:          {"Chocolat (tablette)", 60},
	BaguetteMais:      {"Baguette de maïs", 34},
	PainMele:          {"Pain blé-maïs", 45},
	Brioche:           {"Brioche", 70},
	PainEpices:        {"Pain d'épices", 80},
	Tarte:             {"Tarte aux fruits", 90},
	GateauFruits:      {"Gâteau aux fruits", 85},
	GlaceVanille:      {"Glace à la vanille", 160},
	GlaceFruits:       {"Sorbet aux fruits", 55},
	GlaceFruitLait:    {"Glace aux fruits", 90},
	GlaceChoco:        {"Glace au chocolat", 180},
	Crayons:           {"Crayons de couleur", 0},
	Cahiers:           {"Cahiers", 0},
	Geometrie:         {"Trousse de géométrie", 0},
	Atlas:             {"Atlas", 0},
	Calculatrice:      {"Calculatrice", 0},
	Microscope:        {"Microscope", 0},
	Ordinateur:        {"Ordinateur portable", 0},
	Blouse:            {"Blouse de labo", 0},
	LaitChevre:        {"Lait de chèvre", 30},
	LaitBrebis:        {"Lait de brebis", 30},
	CuisseCanard:      {"Cuisses de canard", 22},
	CafeVert:          {"Café vert", 45},
	CafeGrains:        {"Café en grains", 130},
	CafeMoulu:         {"Café moulu", 190},
	Beurre:            {"Beurre", 75},
	FromageBlanc:      {"Fromage blanc", 35},
	FromageChevre:     {"Fromage de chèvre", 75},
	FromageBrebis:     {"Fromage de brebis", 85},
	Yaourt:            {"Yaourt de vache", 30},
	YaourtChevre:      {"Yaourt de chèvre", 50},
	YaourtBrebis:      {"Yaourt de brebis", 58},
	Croissant:         {"Croissant", 75},
	PainChoco:         {"Pain au chocolat / chocolatine", 95},
	Carotte:           {"Carottes", 16},
	Tomate:            {"Tomates", 20},
	Courgette:         {"Courgettes", 24},
	Poireau:           {"Poireaux", 28},
	Chou:              {"Salades", 32}, // (Chou : la salade, qui a remplacé le chou)
	PommeDeTerre:      {"Pommes de terre", 36},
	Fraise:            {"Fraises", 26},
	Pomme:             {"Pommes", 30},
	Poire:             {"Poires", 34},
	Cerise:            {"Cerises", 40},
	Abricot:           {"Abricots", 46},
	Figue:             {"Figues", 54},
	GrainesCarotte:    {"Graines de carotte", 0},
	GrainesTomate:     {"Graines de tomate", 0},
	GrainesCourgette:  {"Graines de courgette", 0},
	GrainesPoireau:    {"Graines de poireau", 0},
	GrainesChou:       {"Graines de salade", 0},
	PlantsPdt:         {"Plants de pomme de terre", 0},
	SucreRoux:         {"Sucre roux", 30},
	SucreMorceaux:     {"Sucre en morceaux", 45},
	SucrePoudre:       {"Sucre en poudre", 50},
	SorbetFraise:      {"Sorbet à la fraise", 60},
	SorbetCerise:      {"Sorbet à la cerise", 80},
	GlaceFraise:       {"Glace à la fraise", 140},
	GlaceCerise:       {"Glace à la cerise", 160},
	GlacePoireChoco:   {"Glace poire-chocolat", 210},
	Foin:              {"Foin", 0},
	Poulet:            {"Poulet", 0},
	Canard:            {"Canard", 0},
	Vache:             {"Vache", 0},
	Veau:              {"Veau", 0},
	Mouton:            {"Mouton", 0},
	Agneau:            {"Agneau", 0},
	Cochon:            {"Cochon", 0},
	PouletAbattu:      {"Poulet abattu", 0},
	CanardAbattu:      {"Canard abattu", 0},
	Boeuf:             {"Carcasse de bœuf", 0},
	VeauCarcasse:      {"Carcasse de veau", 0},
	MoutonCarcasse:    {"Carcasse de mouton", 0},
	AgneauCarcasse:    {"Carcasse d'agneau", 0},
	Porc:              {"Carcasse de porc", 0},
	PouletCru:         {"Poulet cru entier", 70},
	PouletRoti:        {"Poulet rôti", 110},
	CuissePoulet:      {"Cuisses de poulet", 85},
	PilonPoulet:       {"Pilons de poulet", 80},
	Avocat:            {"Avocats", 64},
	TarteCitron:       {"Tarte au citron meringuée", 1900},
	Concombre:         {"Concombres", 40},
	Tournesol:         {"Graines de tournesol", 12},
	Colza:             {"Graines de colza", 12},
	Lin:               {"Graines de lin", 14},
	HuileTournesol:    {"Huile de tournesol", 400},
	HuileColza:        {"Huile de colza", 450},
	HuileOlive:        {"Huile d'olive", 700},
	HuileLin:          {"Huile de lin", 550},
	HuileNoisette:     {"Huile de noisette", 850},
	HuileNoix:         {"Huile de noix", 900},
	Poivre:            {"Poivre", 110},
	Sel:               {"Sel", 180},
	BaiesPoivre:       {"Baies de poivre", 30},
	Bigorneau:         {"Bigorneaux", 190},
	Palourde:          {"Palourdes", 210},
	Nori:              {"Nori", 250},
	Tourteau:          {"Tourteaux", 260},
	Araignee:          {"Araignées de mer", 290},
	Langoustine:       {"Langoustines", 330},
	Homard:            {"Homards", 380},
	Langouste:         {"Langoustes", 430},
	AlgueFraiche:      {"Algues fraîches", 60},
	PatePizza:         {"Pâte à pizza", 300},
	PizzaCremeSaumon:  {"Pizza crème-saumon", 60000},
	PizzaPouletAnanas: {"Pizza poulet-ananas", 65000},
	Pizza3Fromages:    {"Pizza 3 fromages", 70000},
	PizzaOeufOlive:    {"Pizza œuf-olives", 75000},
	PizzaJambon:       {"Pizza jambon-fromage", 85000},
	PizzaMagretFigue:  {"Pizza magret-figues-noix", 100000},
	CrueCremeSaumon:   {"Pizza crème-saumon crue", 60000},
	CruePouletAnanas:  {"Pizza poulet-ananas crue", 65000},
	Crue3Fromages:     {"Pizza 3 fromages crue", 70000},
	CrueOeufOlive:     {"Pizza œuf-olives crue", 75000},
	CrueJambon:        {"Pizza jambon-fromage crue", 85000},
	CrueMagretFigue:   {"Pizza magret-figues-noix crue", 100000},
	Shampoing:         {"Shampoing", 50},
	ApresShampoing:    {"Après-shampoing", 60},
	SerumBrillance:    {"Sérum de brillance", 80},
	Tondeuse:          {"Tondeuse", 100},
	Ciseaux:           {"Ciseaux", 100},
	Rasoir:            {"Rasoir", 100},
	MousseRaser:       {"Mousse à raser", 60},
	Cire:              {"Cire coiffante", 60},
	Peigne:            {"Peigne", 40},
	Coloration:        {"Coloration", 120},
	BrosseRonde:       {"Brosse ronde", 60},
	FerLisser:         {"Fer à lisser", 150},
	FerBoucler:        {"Fer à boucler", 150},
	Laque:             {"Laque", 60},
	Epingles:          {"Épingles", 30},
	PapierAlu:         {"Papier alu", 30},
	Bigoudis:          {"Bigoudis", 50},
	Gel:               {"Gel", 50},
	Craie:             {"Craie de couleur", 50},
	Elastiques:        {"Élastiques", 30},
	Barrettes:         {"Barrettes", 40},
	Perles:            {"Perles", 60},
	Paillettes:        {"Paillettes", 60},
	ViandeZoo:         {"Morceau de viande", 0},
	Aiguillettes:      {"Aiguillettes de canard", 120},
	Magret:            {"Magret de canard", 150},
	FoieGras:          {"Foie gras", 280},
	Steak:             {"Steak", 130},
	SteakHache:        {"Steak haché", 150},
	RotiBoeuf:         {"Rôti de bœuf", 170},
	MorceauxVeau:      {"Morceaux de veau", 160},
	Gigot:             {"Gigot de mouton", 180},
	CoteAgneau:        {"Côtes d'agneau", 200},
	Jambon:            {"Jambon", 120},
	Cotelette:         {"Côtelettes de porc", 110},
	Pate:              {"Pâté", 140},
	Ananas:            {"Ananas", 45},
	Banane:            {"Bananes", 32},
	NoixCoco:          {"Noix de coco", 50},
	Mangue:            {"Mangues", 58},
	Citron:            {"Citrons", 70},
	Orange:            {"Oranges", 76},
	Limonade:          {"Limonade", 120},
	JusOrange:         {"Jus d'orange", 130},
	Noisette:          {"Noisettes", 80},
	Noix:              {"Noix", 85},
	Olive:             {"Olives", 75},
	// (la crêperie : une table paie ses crêpes et son cidre en partant ; des plats de restaurant, chers,
	// pour que la courbe des prix tienne : chaque lieu double à peu près les revenus)
	CrepeNature:        {"Crêpe nature", 150},
	CrepeSucre:         {"Crêpe au sucre", 5000},
	CrepeBananeChoco:   {"Crêpe banane-chocolat", 7500},
	CrepePommeCannelle: {"Crêpe pomme-cannelle", 6500},
	CrepePoireVanille:  {"Crêpe poire-glace vanille", 9500},
	CrepeSaucisseOeuf:  {"Crêpe saucisse-œufs", 7000},
	CrepeThonPoireau:   {"Crêpe thon-poireaux", 8000},
	CrepeCanard:        {"Crêpe au canard flambé au whisky", 13000},
	CrepeSteakBrebis:   {"Crêpe steak haché-brebis", 10000},
	Riz:                {"Riz (sachet)", 28},
	Vanille:            {"Gousses de vanille", 120},
	FeuillesThe:        {"Feuilles de thé", 20},
	The:                {"Thé (boîte)", 95},
	Cannelle:           {"Bâtons de cannelle", 75},
	Sardine:            {"Sardines", 30},
	Cabillaud:          {"Cabillaud", 50},
	Thon:               {"Thon", 70},
	Saumon:             {"Saumon", 90},
	Huitre:             {"Huîtres", 110},
	Moule:              {"Moules", 125},
	SaintJacques:       {"Saint-Jacques", 150},
	Gambas:             {"Gambas", 170},
	SorbetMangue:       {"Sorbet à la mangue", 75},
	SorbetAnanas:       {"Sorbet à l'ananas", 85},
	GlaceCoco:          {"Glace à la noix de coco", 170},
	GlaceCafe:          {"Glace au café", 165},
	// (le domaine : des produits chers, pour que les revenus suivent la courbe des prix)
	Houblon:     {"Houblon", 8},
	Raisin:      {"Raisin", 60},
	JusRaisin:   {"Jus de raisin", 120},
	VinBlanc:    {"Vin blanc", 350},
	VinRouge:    {"Vin rouge", 450},
	Biere:       {"Bière", 500},
	JusPomme:    {"Jus de pomme", 130},
	Cidre:       {"Cidre", 550},
	AlcoolPoire: {"Alcool de poire", 650},
	Vodka:       {"Vodka", 750},
	Whisky:      {"Whisky", 1000},
	SiropCanne:  {"Sirop de sucre de canne", 140},
	Rhum:        {"Rhum", 1050},
	PainMie:     {"Pain de mie", 32},
	// (la pâtisserie, 12e lieu : plus cher que le domaine, pour que la courbe des prix tienne)
	TartePommes: {"Tarte aux pommes", 1100},
	RizLait:     {"Riz au lait", 1250},
	Clafoutis:   {"Clafoutis aux cerises", 1400},
	Eclair:      {"Éclair au café", 1800},
	Fraisier:    {"Fraisier", 2000},
	Donut:       {"Donut", 1850},
	Canele:      {"Cannelé", 2600}, // (le rhum coûte cher)
}

// DomaineSold : ce que vend le domaine sur place (le raisin et les jus ne partent
// qu'en camion : supermarché, zoo) ; DrinksSold : l'espace « Boissons » du supermarché.
var DomaineSold = []Item{VinBlanc, VinRouge, Biere, Cidre, AlcoolPoire, Vodka, Whisky, Rhum}
var DrinksSold = []Item{JusRaisin, JusPomme, VinBlanc, VinRouge, Biere, Cidre, AlcoolPoire, Vodka, Whisky, SiropCanne, Rhum}

// Legumes, Fruits : la serre et le verger (une colonne chacun), et leurs graines.
var Legumes = []Item{Carotte, Tomate, Courgette, Poireau, Chou, PommeDeTerre, Concombre}
var Fruits = []Item{Fraise, Pomme, Poire, Cerise, Abricot, Figue, Mure} // (18/12 : le mûrier)
var SeedOf = map[Item]Item{Carotte: GrainesCarotte, Tomate: GrainesTomate, Courgette: GrainesCourgette, Poireau: GrainesPoireau, Chou: GrainesChou, PommeDeTerre: PlantsPdt}

// IsSeed : un sachet de graines (ou des plants de pommes de terre).
func IsSeed(it Item) bool { return it >= GrainesCarotte && it <= PlantsPdt }

// FarmSold : ce que vendent les étals de la ferme, dans l'ordre où on les débloque
// (le blé, les fleurs, la canne, le cacao et le café vert ne se vendent pas tels quels).
// (4.1 : plus de viande ; la canne, le cacao et le café partiront à la ferme exotique)
var FarmSold = append(append(append([]Item{Mais, FarineMais, Oeuf, Farine, Lait, LaitChevre, LaitBrebis}, Legumes...), Fruits...), Miel)

// BakerySold, CremerieSold et IceSold : ce que fabriquent la boulangerie
// (pains et viennoiseries), la crèmerie et le glacier. Les gâteaux, tartes et
// pains d'épices iront à la future pâtisserie.
// PatisserieSold : ce que fabrique la pâtisserie (chaque recette : au moins 3 ingrédients).
// (dans l'ordre des machines : du moins d'ingrédients au plus)
var PatisserieSold = []Item{TartePommes, RizLait, Clafoutis, Gateau, TarteCitron, Donut, Eclair, Fraisier, Canele, TarteSapotille, TarteMures}

var BakerySold = []Item{Pain, PainMie, BaguetteMais, PainMele, Brioche, Croissant, PainChoco}
var CremerieSold = []Item{Creme, Beurre, FromageBlanc, Yaourt, Fromage, YaourtChevre, FromageChevre, YaourtBrebis, FromageBrebis}
var IceSold = []Item{SorbetFraise, GlaceMure, SorbetMangue, SorbetAnanas, GlaceVanille, GlaceCafe, GlaceCoco, GlaceChoco, GlacePoireChoco, GlaceSapotille, GlaceMenthe} // (19/12 : l'ordre des fabriques du glacier)

// ExoFruits : les arbres de la ferme exotique (une colonne chacun, comme le verger).
var ExoFruits = []Item{Ananas, Banane, NoixCoco, Mangue, Avocat, Citron, Orange, Sapotille} // (17/12 : le sapotillier)

// ExoticSold : ce que vendent les étals de la ferme exotique (la canne, le cacao,
// le café vert et les feuilles de thé ne se vendent pas tels quels).
var ExoticSold = []Item{Ananas, Banane, NoixCoco, Mangue, Avocat, Citron, Orange, SucreMorceaux, SucrePoudre, Chocolat, CafeGrains, CafeMoulu, Riz, Vanille, The, Cannelle, Poivre, Limonade, JusOrange}

// EpicerieSold : le rayon « Épicerie » du supermarché (sucre, chocolat, café, riz, épices de
// la ferme exotique ; noisettes et noix de l'huilerie).
var EpicerieSold = []Item{SucreMorceaux, SucrePoudre, Chocolat, CafeGrains, CafeMoulu, Riz, Vanille, The, Cannelle, Poivre, Sel, Noisette, Noix} // (le poivre de la ferme exotique, le sel du port, puis les noisettes et les noix de l'huilerie)

// FutureSold : produits d'un lieu qui n'existe pas encore (leur rayon attend).
var FutureSold = []Item{}

// HuilesSold : l'espace « Huiles » du supermarché (dans l'ordre d'achat à l'huilerie) ;
// HuilerieRaw : ce que l'huilerie envoie tel quel (olives aux fruits, noisettes et noix à l'épicerie).
var HuilesSold = []Item{HuileTournesol, HuileColza, HuileOlive, HuileLin, HuileNoisette, HuileNoix}
var HuilerieRaw = []Item{Olive, Noisette, Noix}

// BoucherieSold : ce que vend la boucherie-charcuterie (par espace).
var BoucherieSold = []Item{PouletRoti, CuissePoulet, PilonPoulet, Aiguillettes, Magret, FoieGras,
	Steak, SteakHache, RotiBoeuf, MorceauxVeau, Gigot, CoteAgneau, Saucisse, Jambon, Cotelette, Pate}

// CrepesSucrees, CrepesSalees : les crêpes garnies de la crêperie (chacun en commande une de chaque).
var CrepesSucrees = []Item{CrepeSucre, CrepeBananeChoco, CrepePommeCannelle, CrepePoireVanille}

// Pizzas : les pizzas de la pizzeria (chaque client en commande une, puis un dessert).
var Pizzas = []Item{PizzaCremeSaumon, PizzaPouletAnanas, Pizza3Fromages, PizzaOeufOlive, PizzaJambon, PizzaMagretFigue}

// PizzasCrues : les mêmes, crues (dans l'ordre de Pizzas).
var PizzasCrues = []Item{CrueCremeSaumon, CruePouletAnanas, Crue3Fromages, CrueOeufOlive, CrueJambon, CrueMagretFigue}

// RawPizza : la pizza crue d'une pizza (ok faux si ce n'est pas une pizza).
func RawPizza(it Item) (Item, bool) {
	for i, c := range Pizzas {
		if c == it {
			return PizzasCrues[i], true
		}
	}
	return 0, false
}

// CookedPizza : la pizza cuite d'une pizza crue (ok faux si ce n'est pas une pizza crue).
func CookedPizza(it Item) (Item, bool) {
	for i, r := range PizzasCrues {
		if r == it {
			return Pizzas[i], true
		}
	}
	return 0, false
}

// PizzaDesserts : les desserts de la pizzeria (de la pâtisserie : un gâteau = PizzaParts parts, au frigo).
var PizzaDesserts = PatisserieSold // (tous les desserts de la pâtisserie, donut et cannelé compris)

// PizzaParts : un gâteau de la pâtisserie, livré à la pizzeria, donne 8 parts.
const PizzaParts = 8

var CrepesSalees = []Item{CrepeSaucisseOeuf, CrepeThonPoireau, CrepeCanard, CrepeSteakBrebis}
