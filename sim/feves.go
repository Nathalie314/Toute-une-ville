package sim

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// LES ÉVÉNEMENTS DU MOIS (26/12, sa demande : « un moyen de plus de donner envie aux gens de revenir : des
// évènements ponctuels », utilisables dès le début : « mon but est de finaliser les premiers, pas ceux qui ont déjà
// choisi de rester »). Le premier : en janvier, la galette des rois et sa collection de fèves.
//
//   - Un lieu sous la mairie et le personnage (la carte) : l'album. Chaque jour, une roue y tire la fève du jour parmi
//     celles qui manquent (vrai hasard, fèves en or comprises) ; on peut relancer contre de l'argent (3 tirages au
//     plus). Un jour manqué est perdu (« Tant pis »).
//   - La fève se cache dans un lieu ou une page déjà ouverts (un lieu, son aide, le tableau des gains, la carte…) :
//     on clique dessus. Deux indices payants : le nom du lieu ou de la page, puis l'endroit (en haut à gauche…).
//     Prix des relances et des indices : quelques minutes des gains du joueur (jamais un prix écrit à la main).
//   - 4 familles de 7 fèves ; les jours en plus du mois : des fèves en or (3 en janvier).
//   - Pendant le mois seulement : +1 % des gains de la ville par fève, +5 % par fève en or.
//   - Une famille complète : sa décoration au musée, pour toujours (+2 % des gains de la ville) ; refaite une autre
//     année : ×2, ×3, ×4, ×5 (le bonus aussi).
//   - La date : celle du site du jeu sur Internet si possible (l'interface la donne avec SetToday), sinon l'horloge.

// Feve : une fève.
type Feve struct {
	ID, Name string
	Gold     bool
}

// FeveFam : une famille de fèves (complète : une décoration au musée).
type FeveFam struct {
	ID, Name string
	Deco     string // la décoration du musée (à thème : sa demande du 26/12, « tous les objets sont à thème »)
	Place    string // où elle se met au musée : « mur » (accrochée au mur du fond), « vitrine » (au bout d'une
	// vitrine, sur une colonne), « entree » (dans le hall, près de l'entrée)
	Feves []Feve
}

// FeveEvent : l'événement d'un mois.
type FeveEvent struct {
	ID, Name string
	Month    time.Month
	From     int // (28/12) la première année de la fête (0 : toujours) ; décembre : 2027, rien en décembre 2026
	Fams     []*FeveFam
	Golds    []Feve // les fèves en or (autant que de jours au-delà de 28)
	// les phrases propres à la fête (aucune pour l'instant : un seul mot, « trésor », pour tous les mois)
	Txt map[string]string
}

// feveTxtRois : les phrases de tous les mois (un mois peut encore en changer une : Txt).
var feveTxtRois = map[string]string{ // (26/12, sa demande : « le même mot pour tous les mois mais l'objet en question
	// change par thème » ; « Je préfère trésor »)
	"attend":  "Le trésor du jour t'attend !",
	"cherche": "Cherche le trésor du jour !",
	"ici":     "Cherche-le dans tes lieux et tes pages, et clique dessus.",
	"demain":  "Trouvé ! Reviens demain pour un nouveau trésor.",
	"toutes":  "Tu as tous les trésors du mois. Bravo !",
	"or":      "Trésor en or : +5 % aux gains de la ville",
	"ors":     "Trésors en or",
	"regle":   "Un trésor : +1 % aux gains de la ville pendant le mois (en or : +5 %). Une famille complète : sa décoration au musée, +2 % pour toujours (refaite une autre année : ×2, ×3…).",
}

// T : une phrase de la fête (en français : l'interface la traduit).
func (e *FeveEvent) T(key string) string {
	if t, ok := e.Txt[key]; ok {
		return t
	}
	return feveTxtRois[key]
}

const (
	FevePct     = 0.01 // une fève : +1 % des gains de la ville, pendant le mois
	FeveGoldPct = 0.05 // une fève en or : +5 %
	FeveDecoPct = 0.02 // une décoration du musée : +2 %, pour toujours (×n si refaite)
	FeveDecoMax = 5    // ×5 au plus
	FeveSpins   = 3    // tirages par jour
)

func feves(prefix string, names ...string) []Feve {
	out := make([]Feve, len(names))
	for i, n := range names {
		out[i] = Feve{ID: prefix + "_" + strconv.Itoa(i+1), Name: n}
	}
	return out
}

// FeveEvents : les événements, par mois.
var FeveEvents = []*FeveEvent{
	{ID: "rois", Name: "La galette des rois", Month: time.January,
		Fams: []*FeveFam{
			{ID: "rois_cour", Name: "La cour du roi", Deco: "La couronne sur son coussin", Place: "vitrine",
				Feves: feves("rois_cour", "Le roi", "La reine", "Le prince", "La princesse", "La couronne", "Le trône", "Le château")},
			{ID: "rois_ferme", Name: "Les animaux de la ferme", Deco: "Le tableau de la ferme", Place: "mur",
				Feves: feves("rois_ferme", "La vache", "Le cochon", "La poule", "Le mouton", "La chèvre", "Le lapin", "Le canard")},
			{ID: "rois_douceurs", Name: "Les douceurs", Deco: "La galette sur son présentoir", Place: "vitrine",
				Feves: feves("rois_douceurs", "Le croissant", "Le macaron", "L'éclair", "Le chou à la crème", "Le cupcake", "La sucette", "La part de galette")},
			{ID: "rois_hiver", Name: "Le ciel d'hiver", Deco: "Le bonhomme de neige", Place: "entree",
				Feves: feves("rois_hiver", "L'étoile", "La lune", "Le soleil", "Le flocon", "Le bonhomme de neige", "Le sapin", "La comète")},
		},
		Golds: []Feve{{ID: "rois_or_1", Name: "La fève d'or", Gold: true}, {ID: "rois_or_2", Name: "La galette d'or", Gold: true},
			{ID: "rois_or_3", Name: "La clé d'or", Gold: true}}},
	// (26/12, sa demande : « mettre les 3 fêtes, afin de plaire à un maximum de joueurs » : la Chandeleur, le carnaval
	// et la Saint-Valentin)
	{ID: "fevrier", Name: "Crêpes, masques et cœurs", Month: time.February,
		Fams: []*FeveFam{
			{ID: "fev_crepes", Name: "La Chandeleur", Deco: "La poêle à crêpes", Place: "mur",
				Feves: feves("fev_crepes", "La crêpe au sucre", "La crêpe au chocolat", "La crêpe à la fraise", "La galette au fromage", "La poêle", "La louche", "La chandelle")},
			{ID: "fev_carnaval", Name: "Le carnaval", Deco: "Le pirate", Place: "entree",
				Feves: feves("fev_carnaval", "Le masque vénitien", "Le masque d'arlequin", "Le clown", "Le pirate", "La princesse", "La trompette", "Les confettis")},
			{ID: "fev_amoureux", Name: "Les amoureux", Deco: "Les deux cygnes amoureux", Place: "vitrine",
				Feves: feves("fev_amoureux", "Le cygne", "La colombe", "Le pingouin", "Le chaton", "L'ourson", "Le panda", "La coccinelle")},
			{ID: "fev_motsdoux", Name: "Les mots doux", Deco: "Le vase de roses", Place: "vitrine",
				Feves: feves("fev_motsdoux", "La rose", "La lettre d'amour", "La boîte de chocolats", "La bague", "Le ballon en cœur", "La flèche de Cupidon", "Le cadenas des amoureux")},
		},
		Golds: []Feve{{ID: "fev_or_1", Name: "Le cœur d'or", Gold: true}}},
}

// marsEvent : (26/12, sa demande : « Le printemps et les deux thèmes, ok. La saint Patrick, très bien. […] La météo de
// mars, oui ») le jardin, les bébés du printemps, la Saint-Patrick, le jour de pi.
var marsEvent = &FeveEvent{ID: "mars", Name: "Le réveil du printemps", Month: time.March,
	Fams: []*FeveFam{
		{ID: "mar_jardin", Name: "Le jardin", Deco: "La brouette fleurie", Place: "entree",
			Feves: feves("mar_jardin", "La tulipe", "La jonquille", "L'arrosoir", "La brouette", "Le nichoir", "Le pot de fleurs", "L'escargot")},
		{ID: "mar_bebes", Name: "Les bébés du printemps", Deco: "Le nid et ses oisillons", Place: "vitrine",
			Feves: feves("mar_bebes", "Le poussin", "L'agneau", "Le caneton", "Le faon", "Le lapereau", "Le papillon", "La chenille")},
		{ID: "mar_patrick", Name: "La Saint-Patrick", Deco: "Le chaudron d'or sous l'arc-en-ciel", Place: "mur",
			Feves: feves("mar_patrick", "Le trèfle à quatre feuilles", "Le lutin", "Le chapeau vert", "Le chaudron d'or", "Le fer à cheval", "La harpe", "La pièce d'or")},
		// (26/12, son oubli : « le 14 mars (en anglais 3/14), le jour de pi […] quitte à mettre des numéros 3 1 4 1 5 9 2
		// et les gens qui ne comprennent pas, tant pis » ; « pi remplace la météo, aisément déplaçable à un autre mois »)
		{ID: "mar_pi", Name: "Le jour de pi", Deco: "La tarte pi", Place: "vitrine",
			Feves: feves("mar_pi", "Le chiffre 3", "Le chiffre 1", "Le chiffre 4", "Le chiffre 1", "Le chiffre 5", "Le chiffre 9", "Le chiffre 2")},
	},
	Golds: []Feve{{ID: "mar_or_1", Name: "Le trèfle d'or", Gold: true}, {ID: "mar_or_2", Name: "L'arrosoir d'or", Gold: true},
		{ID: "mar_or_3", Name: "Le pi d'or", Gold: true}}, // (sa demande : « et le thème en or, le symbole Pi »)
}

func init() { FeveEvents = append(FeveEvents, marsEvent) }

// avrilEvent : (26/12, sa demande : « seulement deux pour avril. Chocolat de Paques, Oeufs colorés, Poisson colorés.
// 10 de chaque. Trois famille. De 10 ») Pâques et le poisson d'avril : 30 trésors pour 30 jours, pas d'or.
var avrilEvent = &FeveEvent{ID: "avril", Name: "Œufs, chocolats et poissons", Month: time.April,
	Fams: []*FeveFam{
		{ID: "avr_chocolats", Name: "Les chocolats de Pâques", Deco: "La grande poule en chocolat", Place: "vitrine",
			Feves: feves("avr_chocolats", "Le lapin en chocolat", "La poule en chocolat", "La cloche en chocolat", "Le coq en chocolat", "L'œuf en chocolat",
				"Le nid de Pâques", "L'agneau en chocolat", "Le canard en chocolat", "L'escargot en chocolat", "Le panier de chocolats")},
		{ID: "avr_oeufs", Name: "Les œufs colorés", Deco: "Le grand œuf décoré", Place: "entree",
			Feves: feves("avr_oeufs", "L'œuf rouge", "L'œuf bleu", "L'œuf jaune", "L'œuf vert", "L'œuf rose", "L'œuf violet",
				"L'œuf à rayures", "L'œuf à pois", "L'œuf à fleurs", "L'œuf arc-en-ciel")},
		{ID: "avr_poissons", Name: "Les poissons colorés", Deco: "Le poisson d'avril collé au mur", Place: "mur",
			Feves: feves("avr_poissons", "Le poisson rouge", "Le poisson-clown", "Le poisson bleu", "Le poisson-ange", "Le poisson-globe",
				"Le poisson rayé", "Le poisson à pois", "Le poisson arc-en-ciel", "Le poisson-chat", "Le poisson en papier")},
	}}

func init() { FeveEvents = append(FeveEvents, avrilEvent) }

// maiEvent : (27/12, sa réponse « Le 1 le 2 le 3 et le 5 » : le muguet, la fête des mères, les abeilles, le
// pique-nique ; « Oui vas y » pour les listes) 4 familles de 7 et 3 trésors d'or : 31 pour les 31 jours de mai.
var maiEvent = &FeveEvent{ID: "mai", Name: "Muguet, mamans et pique-nique", Month: time.May,
	Fams: []*FeveFam{
		{ID: "mai_muguet", Name: "Le muguet du 1er mai", Deco: "Le grand pot de muguet", Place: "vitrine",
			Feves: feves("mai_muguet", "Le brin de muguet", "La clochette", "Le petit pot", "Le ruban", "Le panier de muguet", "La carte porte-bonheur", "La coccinelle")},
		{ID: "mai_mamans", Name: "La fête des mères", Deco: "Le cadre « Bonne fête maman »", Place: "mur",
			Feves: feves("mai_mamans", "Le collier de pâtes", "Le dessin d'enfant", "Le bouquet", "La carte en cœur", "Le flacon de parfum", "Le petit déjeuner au lit", "Le bisou")},
		{ID: "mai_abeilles", Name: "Les abeilles", Deco: "La ruche sur son support", Place: "entree",
			Feves: feves("mai_abeilles", "L'abeille", "La ruche", "Le pot de miel", "L'alvéole", "La fleur butinée", "La cuillère à miel", "La reine des abeilles")},
		{ID: "mai_piquenique", Name: "Le pique-nique", Deco: "La nappe à carreaux et son panier", Place: "vitrine",
			Feves: feves("mai_piquenique", "La nappe à carreaux", "Le panier en osier", "Le sandwich", "La limonade", "Le cerf-volant", "La fourmi", "La pastèque")},
	},
	Golds: []Feve{{ID: "mai_or_1", Name: "Le muguet d'or", Gold: true}, {ID: "mai_or_2", Name: "Le cœur de maman d'or", Gold: true},
		{ID: "mai_or_3", Name: "L'abeille d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, maiEvent) }

// juinEvent : (27/12, sa réponse « Le 1, le 2, le 5 et le 6 » : la fête des pères, la fête de la musique, les feux de
// la Saint-Jean, les mariages ; « Oui vas y » pour les listes) 4 familles de 7 et 2 trésors d'or : 30 jours.
var juinEvent = &FeveEvent{ID: "juin", Name: "Papas, musique et mariages", Month: time.June,
	Fams: []*FeveFam{
		{ID: "juin_papas", Name: "La fête des pères", Deco: "Le grand mug « Super papa »", Place: "vitrine",
			Feves: feves("juin_papas", "La cravate", "Le mug « Super papa »", "Le barbecue", "La canne à pêche", "La boîte à outils", "Les pantoufles", "La montre")},
		{ID: "juin_musique", Name: "La fête de la musique", Deco: "La guitare sur son support", Place: "entree",
			Feves: feves("juin_musique", "La guitare", "Le tambour", "La trompette", "Le micro", "La note de musique", "L'accordéon", "Les maracas")},
		{ID: "juin_stjean", Name: "Les feux de la Saint-Jean", Deco: "La guirlande de lampions", Place: "mur",
			Feves: feves("juin_stjean", "Le feu de joie", "La lanterne", "La luciole", "La couronne de fleurs", "Le lampion", "L'étoile filante", "La guimauve grillée")},
		{ID: "juin_mariages", Name: "Les mariages", Deco: "La pièce montée", Place: "vitrine",
			Feves: feves("juin_mariages", "Les alliances", "La pièce montée", "Le bouquet de la mariée", "Le voile", "Le nœud papillon", "Les dragées", "La voiture des mariés")},
	},
	Golds: []Feve{{ID: "juin_or_1", Name: "La cravate d'or", Gold: true}, {ID: "juin_or_2", Name: "La note d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, juinEvent) }

// juilletEvent : (27/12, sa réponse : les feux d'artifice « mais deux familles séparées, avec le drapeau du pays à
// chaque fois. En France, on fait un défilé militaire en plus d'un feu d'artifice » ; « Le tour de France,
// excellent » ; « La plage en 4ème thème » ; « Oui vas y » pour les listes) 4 familles de 7 et 3 d'or : 31 jours.
var juilletEvent = &FeveEvent{ID: "juillet", Name: "Drapeaux, vélos et plage", Month: time.July,
	Fams: []*FeveFam{
		{ID: "juil_france", Name: "Le 14 juillet", Deco: "Le drapeau français sur son mât", Place: "entree",
			Feves: feves("juil_france", "Le drapeau français", "La Patrouille de France", "Le soldat du défilé", "Le cheval de la Garde républicaine", "Le bouquet final", "Le bal des pompiers", "La cocarde")},
		{ID: "juil_usa", Name: "Le 4 juillet", Deco: "La petite statue de la Liberté", Place: "vitrine",
			Feves: feves("juil_usa", "Le drapeau américain", "La majorette", "Le char de la parade", "La fusée d'artifice", "Le hot-dog", "La tarte aux pommes", "Le chapeau de l'oncle Sam")},
		{ID: "juil_tour", Name: "Le Tour de France", Deco: "Le vélo accroché au mur", Place: "mur",
			Feves: feves("juil_tour", "Le vélo", "Le maillot jaune", "Le maillot à pois", "Le maillot vert", "Le casque", "La gourde", "Le bouquet du vainqueur")},
		{ID: "juil_plage", Name: "La plage", Deco: "Le parasol et sa serviette", Place: "vitrine",
			Feves: feves("juil_plage", "Le seau et la pelle", "Le château de sable", "Le parasol", "Le coquillage", "L'étoile de mer", "La bouée", "Les lunettes de soleil")},
	},
	Golds: []Feve{{ID: "juil_or_1", Name: "Le coq d'or", Gold: true}, {ID: "juil_or_2", Name: "L'étoile d'or", Gold: true},
		{ID: "juil_or_3", Name: "Le vélo d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, juilletEvent) }

// aoutEvent : (27/12, son idée en juillet : « le camping. On pourra le mettre en aout » ; puis « Le 1, le 2, le 3, le
// 5 » : le camping, la nuit des étoiles, le voyage, le bord de mer ; « Oui vas y » pour les listes) 4 de 7 et 3 d'or.
var aoutEvent = &FeveEvent{ID: "aout", Name: "Tentes, étoiles et voyages", Month: time.August,
	Fams: []*FeveFam{
		{ID: "aout_camping", Name: "Le camping", Deco: "La petite tente", Place: "entree",
			Feves: feves("aout_camping", "La tente", "Le sac de couchage", "La lampe de poche", "La boussole", "Le sac à dos", "Le réchaud", "La caravane")},
		{ID: "aout_etoiles", Name: "La nuit des étoiles", Deco: "Le télescope sur son trépied", Place: "vitrine",
			Feves: feves("aout_etoiles", "Le télescope", "La lune", "La constellation", "La planète", "La comète", "La chouette", "La fusée")},
		{ID: "aout_voyage", Name: "Le voyage", Deco: "La pile de valises", Place: "vitrine",
			Feves: feves("aout_voyage", "La valise", "Le passeport", "La carte postale", "L'appareil photo", "L'avion", "Le globe", "Le billet de train")},
		{ID: "aout_mer", Name: "Le bord de mer et les bateaux", Deco: "Le tableau du phare", Place: "mur",
			Feves: feves("aout_mer", "Le voilier", "Le phare", "La mouette", "L'ancre", "Le crabe", "Le bateau de pêche", "La longue-vue")},
	},
	Golds: []Feve{{ID: "aout_or_1", Name: "La boussole d'or", Gold: true}, {ID: "aout_or_2", Name: "La lune d'or", Gold: true},
		{ID: "aout_or_3", Name: "L'ancre d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, aoutEvent) }

// septEvent : (28/12, « Le 1, Le2, Le 3 et Le 5 » : la rentrée, les vendanges, les champignons, la brocante ; « Oui
// vas y » pour les listes) 4 familles de 7 et 2 d'or : 30 jours.
var septEvent = &FeveEvent{ID: "sept", Name: "Cartables, vendanges et brocante", Month: time.September,
	Fams: []*FeveFam{
		{ID: "sept_rentree", Name: "La rentrée des classes", Deco: "Le pupitre d'écolier", Place: "vitrine",
			Feves: feves("sept_rentree", "Le cartable", "La trousse", "Les crayons de couleur", "Le cahier", "La règle", "Le taille-crayon", "L'ardoise")},
		{ID: "sept_vendanges", Name: "Les vendanges", Deco: "Le tonneau", Place: "entree",
			Feves: feves("sept_vendanges", "La grappe de raisin", "La hotte du vendangeur", "Le sécateur", "Le tonneau", "Le pressoir", "La bouteille de vin", "Le tire-bouchon")},
		{ID: "sept_foret", Name: "Les champignons et la forêt", Deco: "Le panier de champignons", Place: "vitrine",
			Feves: feves("sept_foret", "Le cèpe", "La girolle", "L'amanite", "Le hérisson", "L'écureuil", "Le gland", "La feuille de chêne")},
		{ID: "sept_brocante", Name: "La brocante", Deco: "La vieille horloge", Place: "mur",
			Feves: feves("sept_brocante", "Le phonographe", "La poupée ancienne", "Le vieux réveil", "La lampe à pétrole", "La malle", "Le disque vinyle", "La théière")},
	},
	Golds: []Feve{{ID: "sept_or_1", Name: "Le crayon d'or", Gold: true}, {ID: "sept_or_2", Name: "La grappe d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, septEvent) }

// octEvent : (28/12, « La 1 Le 2 La 3 La 6 » : les citrouilles et les bonbons, les monstres, la fête de la science,
// la fête de la bière ; « Oui vas y »)
var octEvent = &FeveEvent{ID: "oct", Name: "Citrouilles, fantômes et éprouvettes", Month: time.October,
	Fams: []*FeveFam{
		{ID: "oct_citrouille", Name: "Les citrouilles et les bonbons", Deco: "La citrouille éclairée", Place: "vitrine",
			Feves: feves("oct_citrouille", "La citrouille sculptée", "Le seau à bonbons", "La sucette", "La bougie", "Le chaudron", "Le chat noir", "La pomme d'amour")},
		{ID: "oct_monstres", Name: "Les monstres", Deco: "Le grand fantôme", Place: "entree",
			Feves: feves("oct_monstres", "Le fantôme", "La sorcière", "Le balai", "La chauve-souris", "La momie", "Le squelette", "L'araignée")},
		{ID: "oct_science", Name: "La fête de la science", Deco: "Le microscope", Place: "vitrine",
			Feves: feves("oct_science", "Le microscope", "L'éprouvette", "La fusée", "L'aimant", "La loupe", "L'atome", "Le globe terrestre")},
		{ID: "oct_biere", Name: "La fête de la bière", Deco: "Les fanions bleus et blancs", Place: "mur",
			Feves: feves("oct_biere", "Le bretzel", "La chope", "Le chapeau tyrolien", "L'accordéon", "La saucisse", "Le cœur en pain d'épice", "La culotte de peau")},
	},
	Golds: []Feve{{ID: "oct_or_1", Name: "La citrouille d'or", Gold: true}, {ID: "oct_or_2", Name: "La fusée d'or", Gold: true},
		{ID: "oct_or_3", Name: "Le bretzel d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, octEvent) }

// novEvent : (28/12, « Le 1 Le 5 », plus « la fête des morts en France (couronne de fleurs, pierre tombale, cimetière,
// chrysanthème...) » et « le thème "anniversaire" (car mon anniversaire est en novembre) » ; « Oui vas y »)
var novEvent = &FeveEvent{ID: "nov", Name: "Souvenirs, lumières et gâteaux", Month: time.November,
	Fams: []*FeveFam{
		{ID: "nov_thanks", Name: "Thanksgiving", Deco: "La corne d'abondance", Place: "vitrine",
			Feves: feves("nov_thanks", "La dinde", "La tarte à la citrouille", "L'épi de maïs coloré", "La corne d'abondance", "Le chapeau de pèlerin", "Les canneberges", "La feuille d'érable")},
		{ID: "nov_diwali", Name: "Diwali, la fête des lumières", Deco: "Le grand rangoli", Place: "entree",
			Feves: feves("nov_diwali", "La petite lampe à huile", "Le rangoli", "La guirlande de fleurs orange", "Le feu de Bengale", "Les douceurs", "La fleur de lotus", "L'éléphant décoré")},
		{ID: "nov_toussaint", Name: "La Toussaint", Deco: "Le pot de chrysanthèmes", Place: "vitrine",
			Feves: feves("nov_toussaint", "Le chrysanthème", "La gerbe de fleurs", "La pierre tombale", "La lanterne du souvenir", "L'arrosoir", "La grille du cimetière", "L'ange de pierre")},
		{ID: "nov_anniv", Name: "L'anniversaire", Deco: "La grappe de ballons", Place: "mur",
			Feves: feves("nov_anniv", "Le gâteau et ses bougies", "Le cadeau", "Le ballon", "Le chapeau pointu", "La langue de belle-mère", "Les confettis", "La carte d'anniversaire")},
	},
	// (30 jours : deux fèves d'or seulement ; le gâteau, pour son anniversaire, et la dinde)
	Golds: []Feve{{ID: "nov_or_1", Name: "Le gâteau d'or", Gold: true}, {ID: "nov_or_2", Name: "La dinde d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, novEvent) }

// decEvent : (28/12, « On prépare la fête de décembre ? (par contre, vu qu'on est en décembre, il faudra faire en sorte
// que n'apparaisse maintenant. Les évènements commenceront le 1er janvier. Décembre, ça sera pour 2027) » ; « Le 1 Le 2
// Le 6 Le 5 » : Noël, la Saint-Nicolas, Hanoukka, le réveillon ; « Oui vas y »)
var decEvent = &FeveEvent{ID: "dec", Name: "Sapins, chandelles et douze coups de minuit", Month: time.December, From: 2027,
	Fams: []*FeveFam{
		{ID: "dec_noel", Name: "Noël", Deco: "Le petit sapin décoré", Place: "vitrine",
			Feves: feves("dec_noel", "Le sapin", "Le Père Noël", "Le renne", "La bûche de Noël", "La chaussette accrochée", "La boule de Noël", "Le sucre d'orge")},
		{ID: "dec_nicolas", Name: "La Saint-Nicolas", Deco: "L'âne de saint Nicolas", Place: "entree",
			Feves: feves("dec_nicolas", "Saint Nicolas", "L'âne", "La mandarine", "Le bonhomme en pain d'épice", "Le Père Fouettard", "La mitre", "Le sac de friandises")},
		{ID: "dec_hanoukka", Name: "Hanoukka", Deco: "Le grand chandelier", Place: "vitrine",
			Feves: feves("dec_hanoukka", "Le chandelier à neuf branches", "La toupie", "Les beignets", "L'étoile de David", "La bougie bleue", "Les pièces en chocolat", "La petite fiole d'huile")},
		{ID: "dec_reveillon", Name: "Le réveillon du Nouvel An", Deco: "L'horloge de minuit", Place: "mur",
			Feves: feves("dec_reveillon", "La coupe de champagne", "Les cotillons", "L'horloge de minuit", "Le chapeau haut-de-forme", "Le brin de gui", "Les serpentins", "La carte de vœux")},
	},
	Golds: []Feve{{ID: "dec_or_1", Name: "L'étoile d'or", Gold: true}, {ID: "dec_or_2", Name: "La clochette d'or", Gold: true},
		{ID: "dec_or_3", Name: "Le flocon d'or", Gold: true}}}

func init() { FeveEvents = append(FeveEvents, decEvent) }

// FeveGiboulees : (26/12) les giboulées, sorties de mars pour le jour de pi, en attente d'un autre mois (leurs dessins
// sont prêts : feveIcon, musDecoArt).
var FeveGiboulees = &FeveFam{ID: "mar_giboulees", Name: "Les giboulées de mars", Deco: "Les bottes et le parapluie", Place: "vitrine",
	Feves: feves("mar_giboulees", "Le parapluie", "Les bottes de pluie", "Le nuage", "L'arc-en-ciel", "La flaque", "Le cerf-volant", "La girouette")}

// FeveNext : la prochaine fête (après le mois en cours).
func (g *Game) FeveNext() *FeveEvent {
	t := dayTime(g.Today())
	m := t.Month()
	var best *FeveEvent
	bd := 13
	for _, e := range FeveEvents {
		d := (int(e.Month) - int(m) + 12) % 12
		if d == 0 {
			d = 12
		}
		y := t.Year()
		if e.Month <= m {
			y++
		}
		if y < e.From { // (pas encore commencée cette année-là)
			continue
		}
		if d < bd {
			best, bd = e, d
		}
	}
	return best
}

// FeveSave : l'état de l'événement (sauvegardé).
type FeveSave struct {
	Mois    string          // « 2027-01 » : le mois des fèves trouvées
	Trouve  []string        `json:",omitempty"` // les fèves trouvées ce mois-ci
	Jour    string          `json:",omitempty"` // « 2027-01-05 » : le jour du tirage
	Tiree   string          `json:",omitempty"` // la fève du jour (vide : pas encore tirée)
	Tirages int             `json:",omitempty"` // tirages faits aujourd'hui
	Ou      string          `json:",omitempty"` // la cachette : « lieu:ferme », « aide:ferme », « gains », « carte »…
	X, Y    float64         `json:",omitempty"` // dans un lieu : la position ; dans une page : la fraction (0 à 1)
	Indices int             `json:",omitempty"` // indices achetés aujourd'hui (0, 1, 2)
	Annonce string          `json:",omitempty"` // (28/12) « 2027-01 » : le mois dont la fête a déjà été annoncée (la fenêtre du début du mois)
	Onglet  int             `json:",omitempty"` // (page à onglets : « Comment jouer », l'aide de l'école) l'onglet, modulo leur nombre
	Fini    bool            `json:",omitempty"` // la fève du jour est trouvée
	Decos   map[string]int  `json:",omitempty"` // les décorations du musée (famille → ×n), pour toujours
	Faites  map[string]bool `json:",omitempty"` // les familles déjà complétées ce mois-ci
}

// PlaceName : « la boulangerie » (le premier indice des fèves).
func PlaceName(id string) string { return placeName(id) }

// SetToday : (interface) la date du jour, « 2027-01-05 » ; vide : l'horloge de l'ordinateur.
func (g *Game) SetToday(day string) { g.today = day }

// Today : la date du jour.
func (g *Game) Today() string {
	if g.today != "" {
		return g.today
	}
	return time.Now().Format("2006-01-02")
}

func dayTime(day string) time.Time {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return time.Now()
	}
	return t
}

// FeveNow : l'événement en cours (nil : aucun ce mois-ci).
func (g *Game) FeveNow() *FeveEvent {
	t := dayTime(g.Today())
	for _, e := range FeveEvents {
		if e.Month == t.Month() && t.Year() >= e.From {
			return e
		}
	}
	return nil
}

// FeveGolds : les fèves en or du mois (une par jour au-delà de 28).
func (g *Game) FeveGolds(e *FeveEvent) []Feve {
	t := dayTime(g.Today())
	days := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	n := 0 // (les familles d'avril ont 10 trésors : l'or ne vient qu'après tous les jours pris par les familles)
	for _, f := range e.Fams {
		n += len(f.Feves)
	}
	return e.Golds[:min(len(e.Golds), max(0, days-n))]
}

// FeveAll : toutes les fèves du mois en cours.
func (g *Game) FeveAll(e *FeveEvent) []Feve {
	var out []Feve
	for _, f := range e.Fams {
		out = append(out, f.Feves...)
	}
	return append(out, g.FeveGolds(e)...)
}

// FeveByID : une fève (de n'importe quel événement).
func FeveByID(id string) (Feve, *FeveFam) {
	for _, e := range FeveEvents {
		for _, f := range e.Fams {
			for _, v := range f.Feves {
				if v.ID == id {
					return v, f
				}
			}
		}
		for _, v := range e.Golds {
			if v.ID == id {
				return v, nil
			}
		}
	}
	return Feve{}, nil
}

// FeveFamByID : une famille.
func FeveFamByID(id string) *FeveFam {
	for _, e := range FeveEvents {
		for _, f := range e.Fams {
			if f.ID == id {
				return f
			}
		}
	}
	return nil
}

// feveState : l'état, remis à jour pour aujourd'hui (nouveau mois : fèves remises à zéro ; nouveau jour : tirage
// à refaire).
func (g *Game) feveState() *FeveSave {
	if g.Feves == nil {
		g.Feves = &FeveSave{}
	}
	s := g.Feves
	day := g.Today()
	if len(day) >= 7 && s.Mois != day[:7] {
		s.Mois, s.Trouve, s.Faites = day[:7], nil, nil
	}
	if s.Jour != day {
		s.Jour, s.Tiree, s.Tirages, s.Ou, s.Indices, s.Fini = day, "", 0, "", 0, false
	}
	return s
}

// FeveAnnounce : (28/12, sa demande : « Le 1er jour du mois, quand le joueur se connecte, il faudrait qu'une fenêtre
// fasse la pub pour l'évènement ») la fête du mois, si elle n'a pas encore été annoncée ; nil sinon. Une seule fois par
// mois : à la première connexion du mois (le 1er, ou plus tard si on n'a pas joué ce jour-là).
func (g *Game) FeveAnnounce() *FeveEvent {
	e := g.FeveNow()
	if e == nil {
		return nil
	}
	if s := g.feveState(); s.Annonce != s.Mois {
		return e
	}
	return nil
}

// FeveAnnounced : la fête de ce mois a été annoncée.
func (g *Game) FeveAnnounced() { s := g.feveState(); s.Annonce = s.Mois }

// FeveState : (affichage) l'état du jour.
func (g *Game) FeveState() *FeveSave { return g.feveState() }

// FeveHas : la fève est trouvée ce mois-ci.
func (g *Game) FeveHas(id string) bool {
	for _, t := range g.feveState().Trouve {
		if t == id {
			return true
		}
	}
	return false
}

// FeveMissing : les fèves du mois pas encore trouvées.
func (g *Game) FeveMissing() []Feve {
	e := g.FeveNow()
	if e == nil {
		return nil
	}
	var out []Feve
	for _, f := range g.FeveAll(e) {
		if !g.FeveHas(f.ID) {
			out = append(out, f)
		}
	}
	return out
}

// FeveSpinCost : le prix du tirage n° n+1 (le premier est gratuit).
func (g *Game) FeveSpinCost(n int) float64 {
	if n == 0 {
		return 0
	}
	return g.feveMinutes(5 * float64(n))
}

// FeveHintCost : le prix de l'indice n° n+1 (10 minutes de gains, puis 20).
func (g *Game) FeveHintCost(n int) float64 { return g.feveMinutes(10 * float64(n+1)) }

// feveMinutes : m minutes des gains du joueur (au moins un peu : le tout début de partie).
func (g *Game) feveMinutes(m float64) float64 {
	r := math.Max(g.RateLong(), g.Rate())
	return niceRound(math.Max(r*60*m, 20*m))
}

// FeveSpots : les cachettes possibles (les lieux à soi et leur aide, les pages toujours ouvertes).
func (g *Game) FeveSpots() []string {
	out := []string{"carte", "aide", "gains", "badges", "mairie", "perso", "journal"}
	for _, id := range MapOrder {
		p := g.Place(id)
		if p == nil || !p.Owned {
			continue
		}
		out = append(out, "lieu:"+id, "aide:"+id)
	}
	return out
}

// FeveSpin : lance la roue (false : plus de tirage, pas assez d'argent, ou plus rien à trouver).
func (g *Game) FeveSpin() bool {
	s := g.feveState()
	miss := g.FeveMissing()
	if s.Fini || s.Tirages >= FeveSpins || len(miss) == 0 {
		return false
	}
	c := g.FeveSpinCost(s.Tirages)
	if g.Money < c {
		return false
	}
	g.Money -= c
	s.Tirages++
	pick := miss[g.rng.Intn(len(miss))]
	if len(miss) > 1 { // (une relance donne une autre fève)
		for pick.ID == s.Tiree {
			pick = miss[g.rng.Intn(len(miss))]
		}
	}
	s.Tiree = pick.ID
	if s.Ou == "" { // la cachette : choisie au premier tirage (relancer change la fève, pas l'endroit)
		spots := g.FeveSpots()
		s.Ou = spots[g.rng.Intn(len(spots))]
		s.X, s.Y = 0.1+0.8*g.rng.Float64(), 0.12+0.76*g.rng.Float64()
		s.Onglet = g.rng.Intn(60) // (60 : se partage entre 2 onglets comme entre 5)
		if len(s.Ou) > 5 && s.Ou[:5] == "lieu:" {
			if p := g.Place(s.Ou[5:]); p != nil {
				x0, x1 := p.MinX()+150, p.MaxX()-150
				y0, y1 := p.Top+150, p.H-150
				if p.DecoTop < p.Top {
					y0 = p.DecoTop + 250
				}
				s.X, s.Y = x0+(x1-x0)*s.X, y0+(y1-y0)*s.Y
			}
		}
	}
	return true
}

// FeveHint : achète l'indice suivant.
func (g *Game) FeveHint() bool {
	s := g.feveState()
	if s.Tiree == "" || s.Fini || s.Indices >= 2 {
		return false
	}
	c := g.FeveHintCost(s.Indices)
	if g.Money < c {
		return false
	}
	g.Money -= c
	s.Indices++
	return true
}

// FeveWhere : (indice 2) la partie de la cachette : 0 à 8 (en haut à gauche … en bas à droite).
// FeveNear : (26/12, sa demande : « Près du moulin à farine de maïs ? » ; « ça peut être aussi une zone, comme au
// salon de coiffure ou à la bijouterie » ; « L'objet acheté le plus proche (ou la zone) ») dans un lieu, ce qui est
// acheté le plus près du trésor (machine, champ, rayon, poste, employé…) et sa zone s'il y en a une (« Zone Femmes »).
func (g *Game) FeveNear() (obj, zone string) {
	s := g.feveState()
	if len(s.Ou) < 6 || s.Ou[:5] != "lieu:" {
		return "", ""
	}
	p := g.Place(s.Ou[5:])
	if p == nil {
		return "", ""
	}
	at := V{s.X, s.Y}
	best, bestID := math.MaxFloat64, ""
	try := func(id, name string, c V) {
		if name == "" || name == "Mur" || name == "Clôture" || strings.HasPrefix(name, "Zone ") {
			return
		}
		if d := c.Sub(at).Len(); d < best {
			best, bestID, obj = d, id, name
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			continue
		}
		c := u.Zone.C()
		if st := p.Station(u.ID); st != nil && st.Body.W > 0 {
			c = st.Body.C()
		}
		try(u.ID, u.Name, c)
	}
	for _, sp := range p.Spots {
		if g.Levels[p.key(sp.ID)] > 0 {
			try(sp.ID, sp.Label, sp.Zone.C())
		}
	}
	for _, st := range p.Stations {
		if st.Built && st.Unlock == "" && st.Body.W > 0 {
			try(st.ID, st.Name, st.Body.C())
		}
	}
	for _, u := range p.Unlocks { // la zone : « poste_femmes_2 » est dans la zone « zone_femmes »
		if k, ok := strings.CutPrefix(u.ID, "zone_"); ok && u.Done && (strings.Contains(bestID, "_"+k+"_") || strings.HasSuffix(bestID, "_"+k)) {
			zone = u.Name
		}
	}
	return obj, zone
}

func (g *Game) FeveWhere() int {
	s := g.feveState()
	fx, fy := s.X, s.Y
	if len(s.Ou) > 5 && s.Ou[:5] == "lieu:" {
		if p := g.Place(s.Ou[5:]); p != nil {
			top := p.Top
			if p.DecoTop < top {
				top = p.DecoTop
			}
			fx, fy = (s.X-p.MinX())/(p.MaxX()-p.MinX()), (s.Y-top)/(p.H-top)
		}
	}
	c := func(v float64) int { return min(2, max(0, int(v*3))) }
	return c(fy)*3 + c(fx)
}

// FeveFound : la fève du jour est trouvée (clic dessus) ; rend la famille complétée (sinon nil).
func (g *Game) FeveFound() *FeveFam {
	s := g.feveState()
	if s.Tiree == "" || s.Fini {
		return nil
	}
	s.Fini = true
	s.Trouve = append(s.Trouve, s.Tiree)
	g.musCache = nil
	_, fam := FeveByID(s.Tiree)
	if fam == nil || (s.Faites != nil && s.Faites[fam.ID]) {
		return nil
	}
	for _, f := range fam.Feves {
		if !g.FeveHas(f.ID) {
			return nil
		}
	}
	if s.Faites == nil {
		s.Faites = map[string]bool{}
	}
	if s.Decos == nil {
		s.Decos = map[string]int{}
	}
	s.Faites[fam.ID] = true
	s.Decos[fam.ID] = min(FeveDecoMax, s.Decos[fam.ID]+1)
	return fam
}

// FeveMonthBonus : le bonus des fèves du mois (0,12 : +12 %).
func (g *Game) FeveMonthBonus() float64 {
	if g.FeveNow() == nil {
		return 0
	}
	f := 0.0
	for _, id := range g.feveState().Trouve {
		if v, _ := FeveByID(id); v.Gold {
			f += FeveGoldPct
		} else {
			f += FevePct
		}
	}
	return f
}

// FeveDecoBonus : le bonus des décorations du musée.
func (g *Game) FeveDecoBonus() float64 {
	if g.Feves == nil {
		return 0
	}
	n := 0
	for _, k := range g.Feves.Decos {
		n += k
	}
	return float64(n) * FeveDecoPct
}

// feveMult : le multiplicateur de toute la ville (fèves du mois et décorations du musée).
func (g *Game) feveMult() float64 {
	if g.Feves == nil {
		return 1
	}
	return 1 + g.FeveMonthBonus() + g.FeveDecoBonus()
}
