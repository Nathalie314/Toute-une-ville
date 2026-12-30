package sim

import (
	"math"
	"math/rand"
	"slices"

	"ville/tr"
)

// L'HÔPITAL (16/12, plan de la conceptrice). Il s'ouvre (offert) avec le parc d'attractions, en bas
// de la carte, après la caserne de pompiers : une grande ville a des problèmes de santé (les
// épidémies, epidemie.go). Rien n'y marche sans son directeur (100 points d'université).
//
// Les patients arrivent en ambulance : autant par heure que la ville a d'employés (jeu ouvert),
// tant qu'il reste une chaise dans la salle d'attente (20). Les infirmiers (points du lycée) les
// interrogent : un besoin apparaît (dent, main, pied, œil, estomac, poumon, foie, grossesse, cœur,
// cerveau). Le patient attend alors son spécialiste (un bureau, puis le médecin : 100 points
// d'université) ; sans lui, il repart au bout de 5 minutes. Le médecin n'a que 10 % de chances de
// le guérir ; chacune de ses demandes remplie en ajoute (90 % ÷ le nombre de demandes : tout rempli,
// c'est 100 %). Les demandes dépendent de la spécialité : des examens (radio, scanner, IRM, prise
// de sang et son laboratoire, chirurgie, accouchement) et des médicaments de la pharmacie, que les
// infirmiers apportent au médecin. Une demande impossible (pas de salle, pas d'employé, plus de
// médicament) est ratée.
//
// Un patient guéri fait baisser le facteur épidémiologique de 0,1. Le matériel est cher (de plus en
// plus : l'hôpital ne se complète qu'à la fin du jeu) ; chaque salle demande son employé (points du
// lycée ; les médecins, chirurgiens et gynécologues : points d'université). Les femmes et hommes
// de ménage (points du collège) nettoient les salles après chaque patient (sinon, c'est l'employé
// de la salle, 5 fois plus lentement). Les points du primaire accélèrent la radio, le scanner, l'IRM.

const (
	HopSpecN     = 14 // (18/12 : + gynécologie, urologie, proctologie, oncologie)
	HopNurseMax  = 10
	HopCleanMax  = 10 // (18/12, demande : 10 avec les chambres ; leur salle s'agrandit)
	HopChairs    = 20
	HopStockMax  = 10    // boîtes de chaque médicament dans la réserve
	HopPatience  = 300.  // 5 minutes sans infirmier, ou sans son médecin
	HopStayMax   = 1800. // au bout d'une demi-heure, il rentre chez lui
	HopSupplyT   = 8.0   // la pharmacie livre une boîte de chaque médicament qui manque, toutes les 8 s
	HopTalkT     = 8.0   // l'entretien avec l'infirmier
	HopConsultT  = 15.0  // la première consultation
	HopFinalT    = 10.0  // la consultation finale
	HopLaboT     = 40.0  // l'analyse d'une prise de sang
	HopCleanT    = 6.0   // une salle, par la femme ou l'homme de ménage
	HopSelfClean = 30.0  // … par l'employé de la salle
	HopBldX      = 300.0
	HopBldY      = 480.0
	HopRoomW     = 310.0
	HopRoomH     = 340.0
	HopGap       = 30.0
	HopCorY      = 880.0 // le haut du couloir
	HopCorH      = 220.0
	HopMidY      = HopCorY + HopCorH/2
	HopBotY      = HopCorY + HopCorH // le haut de la rangée du bas
	HopBotH      = 400.0
	HopBldH      = 60 + HopRoomH + HopCorH + HopBotH + 60
	HopParkY     = roadY + 240
	hopTopN      = HopSpecN + 12 // les bureaux, puis 3 radios, 3 échographies, 3 scanners, 3 IRM
	HopPauseMedW = 1200.0        // la salle de pause des médecins (entre les bureaux et l'imagerie)
	// (18/12, demande) l'aile des chambres, au-dessus du bâtiment : deux rangées de chambres de part et
	// d'autre d'un couloir ; on y monte par un passage ouvert entre la pause des médecins et la radio
	HopChambreN = 50
	HopChamW    = 280.0
	HopChamH    = 250.0
	HopWingCorH = 170.0
	HopWingY    = HopBldY - (60 + HopChamH + HopWingCorH + HopChamH + 40) // le haut de l'aile
	HopWingCorY = HopWingY + 60 + HopChamH                                // le haut du couloir de l'aile
	HopWingMidY = HopWingCorY + HopWingCorH/2
	HopWingBotY = HopWingCorY + HopWingCorH // le haut de la rangée B (contre le bâtiment)
)

// HopBldW, HopW : la largeur du bâtiment, de l'hôpital.
var (
	HopBldW = 120 + math.Max(hopTopN*(HopRoomW+HopGap)+HopPauseMedW+HopChamW+HopGap, hopBotTotal())
	HopW    = HopBldX + math.Max(HopBldW, HopPass().X+13*(HopChamW+HopGap)+HopChamW+60-HopBldX) + HopBldX // (l'aile peut dépasser)
)

// HopPass : le passage vers l'aile des chambres (de son couloir au grand couloir).
func HopPass() Rect {
	x := hopX0() + HopSpecN*(HopRoomW+HopGap) + HopPauseMedW + HopGap
	return Rect{x, HopWingBotY, HopChamW, HopCorY - HopWingBotY}
}

// hopWingSlot : la case k de la rangée (0 : la rangée du haut, A ; 1 : celle contre le bâtiment, B) de
// l'aile ; k = 0 est au-dessus du passage (le poste de soins en A, le passage en B), de -12 à 13.
func hopWingSlot(row, k int) Rect {
	x := HopPass().X + float64(k)*(HopChamW+HopGap)
	if row == 0 {
		return Rect{x, HopWingY + 60, HopChamW, HopChamH}
	}
	return Rect{x, HopWingBotY, HopChamW, HopChamH}
}

// hopChamSlots : la place de chaque chambre (les plus proches du passage d'abord : on les achète dans
// cet ordre) ; HopChambre(n) : la chambre n° n (1…).
var hopChamSlots = func() [][2]int {
	var out [][2]int
	for d := 1; d <= 13; d++ {
		for _, k := range []int{-d, d} {
			if k < -12 {
				continue
			}
			for _, row := range []int{1, 0} {
				out = append(out, [2]int{row, k})
			}
		}
	}
	return out[:HopChambreN]
}()

func HopChambre(n int) Rect { s := hopChamSlots[n-1]; return hopWingSlot(s[0], s[1]) }

// HopChamRow : la rangée de la chambre n° n (0 : en haut, porte en bas ; 1 : contre le bâtiment, porte en haut).
func HopChamRow(n int) int { return hopChamSlots[n-1][0] }

// HopNurseStation : le poste de soins (en face du passage).
func HopNurseStation() Rect { return hopWingSlot(0, 0) }

// HopWingSlots : toutes les cases de l'aile (dessin : les murs).
func HopWingSlots() []Rect {
	var out []Rect
	for row := 0; row < 2; row++ {
		for k := -12; k <= 13; k++ {
			out = append(out, hopWingSlot(row, k))
		}
	}
	return out
}

// hopChamCost : le prix de la chambre n° n (18/12, demande : les 10 premières à la portée d'un joueur
// arrivé au parc d'attractions ; les autres demandent des gains bien plus élevés).
func hopChamCost(n int) float64 {
	c := PlacePrice(12) / 10 * math.Pow(1.3, float64(min(n, 10)-1))
	if n > 10 {
		c *= math.Pow(1.25, float64(n-10))
	}
	return niceRound(c)
}

// hopBotTotal : la largeur de la rangée du bas.
func hopBotTotal() float64 {
	w := -HopGap
	for _, x := range hopBotW {
		w += x + HopGap
	}
	return w
}

var ()

// HopSpec : une spécialité (le besoin du patient, son médecin, ses demandes).
type HopSpec struct {
	ID, Need, Doctor string
	Exams            []string // radio, scanner, irm, sang, bloc, accouch
	Meds             []int    // les médicaments (PharMed)
}

// HopSpecs : les spécialités, dans l'ordre des bureaux (les plus simples d'abord). (18/12, propositions
// validées : l'échographie pour l'estomac, le foie, la grossesse (à la place de la radio), le cœur ; quatre
// spécialités de plus, au bout : leurs bureaux 11 à 14 ; l'oncologie, la plus chère, avec la radiothérapie
// et la chimiothérapie, posée dans la chambre (le 10e médicament de la pharmacie) ; l'œil n'a plus que ses gouttes)
var HopSpecs = []HopSpec{
	{"dent", "Dent", "Dentiste", []string{"radio"}, []int{5, 2}},
	{"main", "Main", "Chirurgien de la main", []string{"radio", "bloc"}, []int{2}},
	{"pied", "Pied", "Podologue", []string{"radio", "bloc"}, []int{5}},
	{"oeil", "Œil", "Ophtalmologue", []string{"scanner", "bloc"}, []int{8}},
	{"estomac", "Estomac", "Gastro-entérologue", []string{"echo", "scanner", "sang"}, []int{7, 6}},
	{"poumon", "Poumon", "Pneumologue", []string{"radio", "scanner", "sang"}, []int{1, 4}},
	{"foie", "Foie", "Hépatologue", []string{"echo", "scanner", "irm", "sang", "bloc"}, []int{7}},
	{"grossesse", "Grossesse", "Sage-femme", []string{"sang", "echo", "accouch"}, []int{6}},
	{"coeur", "Cœur", "Cardiologue", []string{"echo", "scanner", "irm", "sang", "bloc"}, []int{3, 0}},
	{"cerveau", "Cerveau", "Neurologue", []string{"scanner", "irm", "sang", "bloc"}, []int{5, 0}},
	{"gyneco", "Ventre", "Gynécologue", []string{"echo", "sang"}, []int{6, 4}},
	{"uro", "Reins", "Urologue", []string{"echo", "scanner", "sang"}, []int{4, 1}},
	{"procto", "Intestin", "Proctologue", []string{"scanner", "bloc"}, []int{7, 2}},
	{"onco", "Tumeur", "Oncologue", []string{"scanner", "irm", "sang", "radiot", "chimio"}, []int{3}},
}

// HopChimioMed : le médicament de la chimiothérapie (18/12, demande : « le 10e médicament qu'on a inventé »).
const HopChimioMed = 9

// HopChimioT : la perfusion, dans le lit (ou sur la chaise).
const HopChimioT = 60.0

// (18/12, demande : « l'absence de cantine à l'hôpital ») un patient qui va attendre longtemps dans sa
// chambre reçoit un plateau repas, qu'un infirmier libre va chercher au chariot du poste de soins. Ça ne
// coûte ni ne rapporte rien : c'est pour le décor (et l'infirmier y passe un peu de temps).
const (
	HopMealWait = 25.0 // l'attente prévue au-delà de laquelle on lui apporte un plateau
	HopMealT    = 30.0 // le temps du repas (le plateau vide reste sur la table de chevet jusqu'au ménage)
)

// HopMealCart : le chariot des plateaux repas, au poste de soins ; HopMealTake : où l'infirmier se sert.
func HopMealCart() Rect { ns := HopNurseStation(); return Rect{ns.C().X - 50, ns.Y + 160, 100, 56} }
func HopMealTake() V    { c := HopMealCart(); return V{c.C().X, c.Y + c.H + 22} }

// HopExamN : les salles de chaque sorte (les postes de prise de sang).
var HopExamN = map[string]int{"radio": 3, "echo": 3, "scanner": 3, "irm": 3, "sang": 4, "bloc": 2, "accouch": 2, "radiot": 2}

// HopExamKinds : les sortes d'examens qui ont leurs salles, dans l'ordre des menus (la chimiothérapie
// n'en a pas : elle se fait dans la chambre).
var HopExamKinds = []string{"radio", "echo", "scanner", "irm", "sang", "bloc", "accouch", "radiot"}

// HopTopKinds : l'imagerie, en haut après les bureaux (trois salles de chaque).
var HopTopKinds = []string{"radio", "echo", "scanner", "irm"}

// HopExamName : le nom d'une sorte d'examen (et de sa salle).
var HopExamName = map[string]string{"radio": "Radio", "echo": "Échographie", "scanner": "Scanner", "irm": "IRM", "sang": "Prise de sang",
	"bloc": "Chirurgie", "accouch": "Accouchement", "radiot": "Radiothérapie", "chimio": "Chimiothérapie"}

// HopStaffName : l'employé de chaque sorte de salle.
var HopStaffName = map[string]string{"radio": "Manipulateur radio", "echo": "Échographiste", "scanner": "Manipulateur scanner", "irm": "Manipulateur IRM",
	"sang": "Préleveur", "bloc": "Chirurgien", "accouch": "Gynécologue", "radiot": "Manipulateur en radiothérapie"}

// hopExamT : la durée d'un examen (avant les points du primaire).
var hopExamT = map[string]float64{"radio": 30, "echo": 25, "scanner": 60, "irm": 90, "sang": 20, "bloc": 180, "accouch": 180, "radiot": 120}

// hopRanks : le prix de chaque salle (le rang du lieu dont elle coûte le prix : PlacePrice). L'échographie : la
// moins chère ; la radiothérapie : parmi les plus chères (l'oncologie arrive en dernier).
var hopRanks = map[string][]int{"radio": {15, 18, 21}, "echo": {14, 17, 20}, "scanner": {17, 20, 23}, "irm": {19, 22, 25},
	"sang": {15, 17, 19, 21}, "bloc": {18, 22}, "accouch": {17, 21}, "radiot": {25, 27}}

// hopStaffPts : le prix de l'employé de la salle n° n (points ; sorte de points).
func hopStaffPts(kind string, n int) (float64, string) {
	switch kind {
	case "bloc", "accouch":
		return 100, "formation"
	case "radio", "sang", "echo":
		return float64(20 * n), "comptable"
	case "scanner":
		return float64(30 * n), "comptable"
	case "radiot":
		return float64(60 * n), "comptable"
	}
	return float64(40 * n), "comptable"
}

// ---------------------------------------------------------------- géométrie

// hopTopIndex : la place de cette imagerie dans HopTopKinds.
func hopTopIndex(kind string) int {
	for i, k := range HopTopKinds {
		if k == kind {
			return i
		}
	}
	return -1
}

// HopTopN : les salles de la rangée du haut (bureaux, imagerie).
func HopTopN() int { return hopTopN }

func hopX0() float64 { return HopBldX + 60 }

// HopTop : la salle n° i de la rangée du haut (0 à 9 : les bureaux ; puis, après la salle de pause
// des médecins, radio, scanner, IRM).
func HopTop(i int) Rect {
	x := hopX0() + float64(i)*(HopRoomW+HopGap)
	if i >= HopSpecN {
		x += HopPauseMedW + HopGap + HopChamW + HopGap // (la pause des médecins, puis le passage vers les chambres)
	}
	return Rect{x, HopBldY + 60, HopRoomW, HopRoomH}
}

// HopPauseMed : la salle de pause des médecins (17/12, demande : « du côté des médecins »).
func HopPauseMed() Rect {
	return Rect{hopX0() + HopSpecN*(HopRoomW+HopGap), HopBldY + 60, HopPauseMedW, HopRoomH}
}

// hopBotW : les salles du bas, de gauche à droite.
// (16/12, demande : une salle de pause, comme à la caserne, entre le ménage et les blocs ; 17/12 : elle
// est celle des infirmiers et du personnel des salles ; le ménage a ses tables dans sa salle)
var hopBotIDs = []string{"direction", "hall", "reserve", "sang", "menage", "pause", "bloc_1", "bloc_2", "accouch_1", "accouch_2", "radiot_1", "radiot_2"}
var hopBotW = []float64{400, 1450, 700, 1000, 1100, 1500, 440, 440, 440, 440, 560, 560} // (18/12 : le ménage, 10 personnes ; la radiothérapie) // (30/12 : le hall 1300 → 1450 : l'infirmier d'accueil passait dans la réserve pour parler au patient de la dernière chaise)

// HopBot : une salle de la rangée du bas (direction, hall, reserve, sang, menage, bloc_1…).
func HopBot(id string) Rect {
	x := hopX0()
	for i, s := range hopBotIDs {
		if s == id {
			return Rect{x, HopBotY, hopBotW[i], HopBotH}
		}
		x += hopBotW[i] + HopGap
	}
	return Rect{}
}

// HopBotIDs : les salles du bas (dessin).
func HopBotIDs() []string { return hopBotIDs }

// HopDoorX : la porte de l'hôpital (au milieu du hall, entre les deux groupes de chaises).
func HopDoorX() float64 { return HopBot("hall").X + 850 }

// HopDoorY : le bas du bâtiment.
func HopDoorY() float64 { return HopBldY + HopBldH }

// HopChair : la chaise n° i de la salle d'attente (deux rangées de dix, en deux groupes de cinq).
func HopChair(i int) V {
	h := HopBot("hall")
	r, j := i/10, i%10
	x := h.X + 420 + float64(j%5)*90
	if j >= 5 {
		x = h.X + 920 + float64(j-5)*90
	}
	return V{x, HopBotY + 190 + float64(r)*120}
}

// HopDesk : l'accueil (le bureau des infirmiers).
func HopDesk() Rect { h := HopBot("hall"); return Rect{h.X + 40, HopBotY + 50, 230, 70} }

// HopNurseHome : la place de l'infirmier n° i quand il n'a rien à faire (près de l'accueil).
func HopNurseHome(i int) V {
	h := HopBot("hall")
	return V{h.X + 80 + float64(i%2)*110, HopBotY + 175 + float64(i/2)*45}
}

// HopShelf : l'étagère du médicament n° k dans la réserve (deux rangées de cinq).
func HopShelf(k int) Rect {
	r := HopBot("reserve")
	return Rect{r.X + 50 + float64(k%5)*125, HopBotY + 60 + float64(k/5)*170, 100, 80}
}

// HopShelfTake : où l'infirmier se sert.
func HopShelfTake(k int) V { s := HopShelf(k); return V{s.C().X, s.Y + s.H + 35} }

// HopLabo : le laboratoire de la salle de prise de sang (à droite).
func HopLabo() Rect { s := HopBot("sang"); return Rect{s.X + s.W - 240, HopBotY + 40, 200, 300} }

// HopCleanHome : la chaise de la femme ou de l'homme de ménage n° i, dans sa salle (17/12, demande :
// le ménage retourne dans sa salle, où il a ses tables et sa machine à café) ; et où il regarde.
func HopCleanHome(i int) (V, V) { return HopPauseSeat("menage", i) }

// les salles de pause : "pause" (en bas : les infirmiers et le personnel des salles), "med" (en haut,
// à côté des bureaux : les médecins), "menage" (le ménage, dans sa salle).
var hopPauseTables = map[string]int{"pause": 5, "med": 4, "menage": 4}

// HopPauseRoom : la pièce de cette salle de pause.
func HopPauseRoom(k string) Rect {
	switch k {
	case "med":
		return HopPauseMed()
	case "menage":
		return HopBot("menage")
	}
	return HopBot("pause")
}

// HopPauseTables : les tables rondes de cette salle de pause (en ligne, le frigo à droite).
func HopPauseTables(k string) []V {
	r := HopPauseRoom(k)
	n := hopPauseTables[k]
	var ts []V
	for j := 0; j < n; j++ {
		x := r.X + 170
		if n > 1 {
			x += float64(j) * (r.W - 430) / float64(n-1)
		}
		ts = append(ts, V{x, r.Y + r.H*0.62})
	}
	return ts
}

// HopPauseN : les chaises de cette salle de pause (trois par table).
func HopPauseN(k string) int { return 3 * hopPauseTables[k] }

// HopPauseSeat : la chaise n° i de cette salle de pause (comme breakSeats, life_draw.go) ; et où l'on
// y regarde.
func HopPauseSeat(k string, i int) (seat, face V) {
	tc := HopPauseTables(k)[i/3]
	switch i % 3 {
	case 0:
		return V{tc.X - 78, tc.Y + 14}, V{1, 0}
	case 1:
		return V{tc.X + 78, tc.Y + 14}, V{-1, 0}
	}
	return V{tc.X, tc.Y - 40}, V{0, 1}
}

// HopPauseAfter : au bout de ce temps sans rien à faire, un infirmier, un médecin ou l'employé d'une
// salle va s'asseoir en salle de pause (s'il y a une chaise libre) ; il en repart dès qu'il y a du travail.
const HopPauseAfter = 20.0

// HopDirDesk : le bureau du directeur.
func HopDirDesk() V { d := HopBot("direction"); return V{d.C().X, HopBotY + 150} }

// ---------------------------------------------------------------- l'état

// Hopital : ce qui vit à l'hôpital.
type Hopital struct {
	Rooms    []*HopRoom
	Patients []*HopPatient
	Nurses   []*HopNurse
	Cleaners []*HopCleaner
	Ambs     []*HopAmb
	Stock    [PharN]int
	Lab      []*HopPatient // les prises de sang à analyser
	LabT     float64
	meds     []*hopMed
	chairs   [HopChairs]*HopPatient
	spawnT   float64
	supplyT  float64
	loaded   bool
	pause    map[string][]*Agent // qui est assis à chaque chaise des salles de pause
	force    int                 // (captures : des patients par heure, quoi qu'en dise la ville)
}

// HopRoom : une salle (un bureau, une salle d'examen, un poste de prise de sang, un bloc…).
type HopRoom struct {
	Kind    string // bureau, radio, scanner, irm, sang, bloc, accouch, chambre
	N       int    // son numéro (1…) ; un bureau : sa spécialité + 1
	Area    Rect
	Pos     V // le patient
	Busy    *HopPatient
	Dirty   bool
	CleanT  float64
	T, Dur  float64 // l'examen en cours (dessin)
	cleaner *HopCleaner
	Staff   *HopStaff // son employé (son médecin), une fois embauché
	Anes    *HopStaff // (un bloc) son anesthésiste (18/12, demande : sans lui, pas d'opération)
	Tray    int       // (une chambre) son plateau repas : 0 aucun, 1 servi, 2 vide (18/12)
	Eat     float64   // le repas en cours
}

// AnesKey : l'anesthésiste d'un bloc.
func (r *HopRoom) AnesKey() string { return "bloc_anes_" + itoa(r.N) }

// HopStaff : le médecin d'un bureau, l'employé d'une salle (17/12 : sans patient, il va en pause).
type HopStaff struct {
	A    *Agent
	Room *HopRoom
	Post V // sa place de travail
	Face V
	path []V
	rest hopRest
}

// AtPost : il est à sa place, au travail.
func (s *HopStaff) AtPost() bool {
	return s.rest.seat == 0 && len(s.path) == 0 && s.A.Pos.Dist(s.Post) < 1
}

// Resting : il est en pause, assis (dessin).
func (s *HopStaff) Resting() bool { return s.rest.Sitting() && len(s.path) == 0 }

// hopStaffPost : la place de l'employé de cette salle, et où il regarde.
func hopStaffPost(r *HopRoom) (V, V) {
	switch r.Kind {
	case "bureau":
		return V{r.Pos.X, r.Area.Y + 105}, V{0, 1}
	case "sang":
		return r.Pos.Add(V{-55, -30}), V{1, 0}
	}
	return r.Pos.Add(V{95, 20}), V{-1, 0}
}

// hopStaffPause : la salle de pause de l'employé de cette salle.
func hopStaffPause(r *HopRoom) string {
	if r.Kind == "bureau" {
		return "med"
	}
	return "pause"
}

// Key : son achat (« radio_2 », « bureau_4 »).
func (r *HopRoom) Key() string { return r.Kind + "_" + itoa(r.N) }

// StaffKey : son employé.
func (r *HopRoom) StaffKey() string {
	if r.Kind == "bureau" {
		return "medecin_" + itoa(r.N)
	}
	return r.Kind + "_pers_" + itoa(r.N)
}

// états d'un patient
const (
	HpAmb   = iota // dans l'ambulance
	HpWalk         // il marche
	HpChair        // sur sa chaise, ou dans le lit de sa chambre (Bed)
	HpRoom         // dans une salle (examen, consultation)
	HpLeave        // il s'en va
	HpGone
)

// HopPatient : un patient.
type HopPatient struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	Look      int
	Woman     bool
	State     int
	Spec      int // la spécialité (-1 : pas encore interrogé)
	Phase     int // 0 : attend son médecin ; 1 : examens ; 2 : consultation finale
	Todo      []string
	N         int      // ses demandes
	Done      int      // remplies
	Failed    int      // ratées
	Talk      bool     // il parle (avec l'infirmier, le médecin)
	Cured     int      // 1 : guéri ; -1 : pas guéri ; 0 : pas encore
	Angry     bool     // reparti sans soin
	Chair     int      // sa chaise (-1 : dans sa chambre)
	Room      *HopRoom // la salle où il va, où il est
	Bed       *HopRoom // sa chambre (18/12)
	path      []V
	wait      float64
	stay      float64
	pendMeds  int
	chimio    bool    // sa chimiothérapie est en route (l'infirmier l'apporte, ou elle coule)
	Perf      float64 // la perfusion de chimiothérapie : le temps qu'il reste (dessin)
	pendLab   int
	nurse     *HopNurse
	meal      bool    // son plateau repas est demandé (une fois par séjour)
	mealT     float64 // (le prochain calcul de son attente)
}

// Visible : hors de l'ambulance.
func (c *HopPatient) Visible() bool { return c.State != HpAmb && c.State != HpGone }

// Patience : pendant qu'il attend un infirmier ou son médecin absent (1 → 0).
func (c *HopPatient) Patience() float64 { return math.Max(0, 1-c.wait/HopPatience) }

// hopMed : un médicament à apporter.
type hopMed struct {
	pat   *HopPatient
	k     int
	taken bool
	toPat bool // (la chimiothérapie : au patient, pas au médecin)
	meal  bool // (un plateau repas : du chariot du poste de soins à sa chambre)
}

// HopNurse : un infirmier.
type HopNurse struct {
	A     *Agent
	I     int
	State int // 0 libre, 1 va voir un patient, 2 l'interroge, 3 va à la réserve, 4 va au bureau du médecin
	T     float64
	path  []V
	pat   *HopPatient
	med   *hopMed
	rest  hopRest
	Tray  bool // il porte un plateau repas (dessin)
}

// hopRest : la pause d'un infirmier, d'un médecin, d'un employé (le temps sans rien faire, sa chaise).
type hopRest struct {
	idle float64
	room string // sa salle de pause
	seat int    // la chaise n° seat-1 (0 : pas en pause)
}

// Sitting : assis en salle de pause (dessin).
func (r hopRest) Sitting() bool { return r.seat > 0 }

// Resting : il est en pause, assis (dessin).
func (n *HopNurse) Resting() bool { return n.rest.Sitting() && !n.A.Moving }

// Resting : il est assis à sa table, dans la salle du ménage (dessin).
func (c *HopCleaner) Resting() bool {
	home, _ := HopCleanHome(c.I)
	return c.State == 0 && len(c.path) == 0 && c.A.Pos.Dist(home) < 1
}

// hopIdle : rien à faire ; au bout d'un moment, il va s'asseoir dans sa salle de pause (k).
func (p *Place) hopIdle(a *Agent, r *hopRest, path *[]V, dt float64, k string) {
	if r.seat > 0 || len(*path) > 0 {
		return
	}
	r.idle += dt
	if r.idle < HopPauseAfter {
		return
	}
	h := p.Hop
	if h.pause == nil {
		h.pause = map[string][]*Agent{}
	}
	if len(h.pause[k]) < HopPauseN(k) {
		h.pause[k] = make([]*Agent, HopPauseN(k))
	}
	for i, x := range h.pause[k] {
		if x == nil {
			h.pause[k][i] = a
			r.seat, r.room = i+1, k
			s, _ := HopPauseSeat(k, i)
			*path = hopPath(a.Pos, s)
			return
		}
	}
}

// hopWork : du travail : il quitte sa chaise.
func (p *Place) hopWork(r *hopRest) {
	if r.seat > 0 {
		p.Hop.pause[r.room][r.seat-1] = nil
	}
	r.seat, r.idle = 0, 0
}

// hopPath : d'un point à un autre ; dans le hall, par l'allée au-dessus des chaises.
func hopPath(from, to V) []V {
	lane := HopBotY + 40
	if from.Y > HopBotY && hopInHall(from) && to.Y > HopBotY && hopInHall(to) {
		return []V{{from.X, lane}, {to.X, lane}, to}
	}
	if from.Y > HopBotY && hopInHall(from) {
		return append([]V{{from.X, lane}}, hopRoute(V{from.X, lane}, to)...)
	}
	if to.Y > HopBotY && hopInHall(to) {
		return append(hopRoute(from, V{to.X, lane}), to)
	}
	return hopRoute(from, to)
}

// Talking : il interroge un patient (dessin).
func (n *HopNurse) Talking() bool { return n.State == 2 }

// HopCleaner : une femme ou un homme de ménage.
type HopCleaner struct {
	A     *Agent
	I     int
	State int // 0 libre, 1 va à la salle, 2 nettoie
	T     float64
	path  []V
	room  *HopRoom
}

// Cleaning : il nettoie (dessin).
func (c *HopCleaner) Cleaning() bool { return c.State == 2 }

// HopAmb : une ambulance.
type HopAmb struct {
	Pos   V
	State int // 0 arrive, 1 arrêtée devant la porte, 2 repart
	T     float64
	pat   *HopPatient
}

// ---------------------------------------------------------------- construction

func newHopital(g *Game) *Place {
	W := HopW
	p := &Place{ID: "hopital", Name: "L'hôpital", W: W, H: HopParkY + 520, Top: HopWingY - 150, g: g,
		rng: rand.New(rand.NewSource(311)), Rep: 3, Price: 0, SellMult: 1, MaxCust: 0}
	h := &Hopital{}
	p.Hop = h
	p.Gate = V{HopDoorX(), roadY + 40}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 350, roadY + 40}
	p.Inside = HopBot("hall").C()
	p.RestSpot = p.Inside
	k := p.key
	up := func(id, name string, costs []float64, pts, desc string) {
		p.ups = append(p.ups, &Upgrade{Key: k(id), Name: name, Max: len(costs), Costs: costs, Pts: pts,
			Desc: func(int) string { return desc }})
	}
	spot := func(id, label, needs string, z Rect, done func() string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Needs: needs, Zone: z, Done: func(int) string { return done() }})
	}
	txt := func(s string) func() string { return func() string { return tr.T(s) } }
	at := func(c V, dy float64) Rect { return Rect{c.X - 70, c.Y - 65 + dy, 140, 130} }
	// le directeur, les infirmiers, le ménage
	d := HopBot("direction")
	up("directeur", "Directeur de l'hôpital", []float64{100}, "formation", "Sans lui, l'hôpital ne fonctionne pas. Il coûte 100 points d'université (l'école).")
	spot("directeur", "Directeur de l'hôpital", "", at(d.C(), 70), txt("Le directeur est arrivé : l'hôpital ouvre ses portes !"))
	var nc, cc []float64
	for n := 1; n <= HopNurseMax; n++ {
		nc = append(nc, float64(20*n))
	}
	for n := 1; n <= HopCleanMax; n++ {
		cc = append(cc, float64(50*n))
	}
	hall := HopBot("hall")
	up("infirmiers", "Infirmier", nc, "comptable", "Formé avec des points du lycée, il accueille les patients, les interroge et apporte leurs médicaments aux médecins.")
	spot("infirmiers", "Infirmier", "directeur", Rect{hall.X + 250, HopBotY + 160, 140, 120}, txt("Un infirmier de plus !"))
	m := HopBot("menage")
	up("menage", "Ménage", cc, "marketing", "Formé avec des points du collège, il nettoie les salles après chaque patient (5 fois plus vite que leur employé).")
	spot("menage", "Ménage", "directeur", at(m.C(), -60), txt("Une personne de ménage de plus !"))
	// les bureaux des spécialistes
	for i, s := range HopSpecs {
		n := i + 1
		r := HopTop(i)
		prev := "directeur"
		if n > 1 {
			prev = "bureau_" + itoa(n-1)
		}
		doc := s.Doctor
		up("bureau_"+itoa(n), "Bureau du médecin", []float64{PlacePrice(13 + n)}, "", "Le bureau d'un médecin spécialiste. Il lui faut ensuite son médecin (100 points d'université).")
		spot("bureau_"+itoa(n), "Bureau", prev, at(V{r.C().X, r.Y + 120}, 0), func() string { return tr.F("Nouveau bureau : {qui} !", "qui", tr.T(doc)) })
		up("medecin_"+itoa(n), doc, []float64{100}, "formation", "Un médecin spécialiste : 100 points d'université.")
		spot("medecin_"+itoa(n), doc, "bureau_"+itoa(n), at(V{r.C().X, r.Y + r.H - 75}, 0), func() string { return tr.F("{qui} est arrivé !", "qui", tr.T(doc)) })
		h.Rooms = append(h.Rooms, &HopRoom{Kind: "bureau", N: n, Area: r, Pos: V{r.C().X, r.Y + 235}})
	}
	// les salles d'examen, la prise de sang, les blocs, les salles d'accouchement
	for _, kind := range HopExamKinds {
		for n := 1; n <= HopExamN[kind]; n++ {
			rm := &HopRoom{Kind: kind, N: n}
			switch kind {
			case "radio", "echo", "scanner", "irm":
				i := HopSpecN + 3*hopTopIndex(kind) + n - 1
				rm.Area = HopTop(i)
				rm.Pos = V{rm.Area.C().X, rm.Area.Y + 165}
			case "sang":
				s := HopBot("sang")
				rm.Area = Rect{s.X + 30 + float64(n-1)*180, s.Y + 60, 160, 300}
				rm.Pos = V{rm.Area.C().X, s.Y + 200}
			default:
				rm.Area = HopBot(kind + "_" + itoa(n))
				rm.Pos = V{rm.Area.C().X, rm.Area.Y + 190}
			}
			h.Rooms = append(h.Rooms, rm)
			prev := "directeur"
			if n > 1 {
				prev = kind + "_" + itoa(n-1)
			}
			name := HopExamName[kind]
			if kind == "sang" {
				name = "Poste de prise de sang"
			}
			up(rm.Key(), name, []float64{PlacePrice(hopRanks[kind][n-1])}, "", "Du matériel d'hôpital (cher !) : il lui faut ensuite son employé.")
			c := rm.Area.C()
			who := HopStaffName[kind]
			newRoom := func() string { return tr.F("Nouvelle salle : {nom} !", "nom", tr.T(name)) }
			arrived := func() string { return tr.F("{qui} est arrivé !", "qui", tr.T(who)) }
			if rm.Area.Y < HopCorY { // (en haut : le matériel au milieu, l'employé près de la porte)
				spot(rm.Key(), name, prev, at(V{c.X, rm.Area.Y + 140}, 0), newRoom)
				spot(rm.StaffKey(), who, rm.Key(), at(V{c.X, rm.Area.Y + rm.Area.H - 75}, 0), arrived)
			} else {
				spot(rm.Key(), name, prev, at(V{c.X, rm.Area.Y + 150}, 0), newRoom)
				spot(rm.StaffKey(), who, rm.Key(), at(V{c.X, rm.Area.Y + 290}, 0), arrived)
			}
			c2, pts := hopStaffPts(kind, n)
			desc := "Formé avec des points du lycée."
			if pts == "formation" {
				desc = "Un médecin : 100 points d'université."
			}
			up(rm.StaffKey(), HopStaffName[kind], []float64{c2}, pts, desc)
			if kind == "bloc" { // (18/12) l'anesthésiste, après le chirurgien
				up(rm.AnesKey(), "Anesthésiste", []float64{100}, "formation", "Il endort le patient : sans lui, pas d'opération. Un médecin : 100 points d'université.")
				spot(rm.AnesKey(), "Anesthésiste", rm.StaffKey(), at(V{c.X, rm.Area.Y + 290}, -150), func() string { return tr.F("{qui} est arrivé !", "qui", tr.T("Anesthésiste")) })
			}
		}
	}
	// (18/12, demande) les chambres : entre ses examens, le patient s'y repose (sa chaise se libère)
	for n := 1; n <= HopChambreN; n++ {
		r := HopChambre(n)
		rm := &HopRoom{Kind: "chambre", N: n, Area: r}
		if HopChamRow(n) == 0 {
			rm.Pos = V{r.C().X - 20, r.Y + 95}
		} else {
			rm.Pos = V{r.C().X - 20, r.Y + 140}
		}
		h.Rooms = append(h.Rooms, rm)
		prev := "menage" // (sans ménage, personne ne nettoierait les chambres)
		if n > 1 {
			prev = "chambre_" + itoa(n-1)
		}
		up(rm.Key(), "Chambre", []float64{hopChamCost(n)}, "", "Entre ses examens, le patient s'y repose au lieu d'occuper une chaise de la salle d'attente. Le ménage la nettoie après lui.")
		nn := n
		spot(rm.Key(), "Chambre", prev, at(r.C(), 0), func() string { return tr.F("Nouvelle chambre : la {n} !", "n", itoa(nn)) })
	}
	lb := HopLabo()
	up("laborantin", "Laborantin", []float64{40}, "comptable", "Formé avec des points du lycée, il analyse les prises de sang (40 s chacune). Sans lui, pas de prise de sang.")
	spot("laborantin", "Laborantin", "sang_1", at(V{lb.C().X, lb.Y + 220}, 0), txt("Le laborantin est arrivé !"))
	p.setupYardH(HopBldX+650, HopParkY)
	return p
}

// ---------------------------------------------------------------- niveaux

func (g *Game) hopLv(key string) int { return g.Levels["hopital."+key] }

// HasDirector : le directeur de l'hôpital est-il là ?
func (g *Game) HasDirector() bool { return g.hopLv("directeur") > 0 }

// HopNurses, HopCleaners : les infirmiers, le ménage.
func (g *Game) HopNurses() int   { return min(HopNurseMax, g.hopLv("infirmiers")) }
func (g *Game) HopCleaners() int { return min(HopCleanMax, g.hopLv("menage")) }

// HopBuilt : la salle est achetée.
func (g *Game) HopBuilt(r *HopRoom) bool { return g.hopLv(r.Key()) > 0 }

// HopStaffed : la salle a son employé (son médecin).
func (g *Game) HopStaffed(r *HopRoom) bool { return g.hopLv(r.StaffKey()) > 0 }

// HopReady : la salle peut recevoir des patients (achetée, avec son employé, et le directeur ; la
// prise de sang : avec le laborantin).
func (g *Game) HopReady(r *HopRoom) bool {
	if r.Kind == "chambre" { // (pas d'employé : le ménage la nettoie)
		return g.HasDirector() && g.HopBuilt(r)
	}
	if !g.HasDirector() || !g.HopBuilt(r) || !g.HopStaffed(r) {
		return false
	}
	if r.Kind == "bloc" && g.hopLv(r.AnesKey()) == 0 {
		return false
	}
	return r.Kind != "sang" || g.hopLv("laborantin") > 0
}

// HopRoomOf : la salle n° n de cette sorte.
func (p *Place) HopRoomOf(kind string, n int) *HopRoom {
	for _, r := range p.Hop.Rooms {
		if r.Kind == kind && r.N == n {
			return r
		}
	}
	return nil
}

// hopKindReady : au moins une salle de cette sorte peut recevoir des patients.
func (p *Place) hopKindReady(kind string) bool {
	if kind == "chimio" { // (pas de salle : un infirmier la pose, dans la chambre)
		return p.g.HopNurses() > 0
	}
	for _, r := range p.Hop.Rooms {
		if r.Kind == kind && p.g.HopReady(r) {
			return true
		}
	}
	return false
}

// HopCity : les employés de la ville (les patients par heure).
func (g *Game) HopCity() int {
	n := 0
	for _, id := range TopRow() {
		if q := g.Place(id); q != nil && q.Owned {
			n += PlaceStaff(q)
		}
	}
	return n
}

// HopChance : les chances de guérison d'un patient qui a eu « done » demandes sur « n ».
func (g *Game) HopChance(done, n int) float64 {
	c := 0.1
	if n > 0 {
		c += 0.9 * float64(done) / float64(n)
	}
	return math.Min(1, c*g.hopMult())
}

// hopMult : le cadeau des commandes de l'hôpital (chances de guérison ×2 ; ratée : ÷2).
func (g *Game) hopMult() float64 {
	if g.Boosted("hopital", "") {
		return float64(g.Boost.Mul())
	}
	if g.Boosted("hopital_malus", "") {
		return 0.5
	}
	return 1
}

// HopDemands : les demandes du médecin de cette spécialité (examens, puis médicaments).
func HopDemands(spec int) int { s := HopSpecs[spec]; return len(s.Exams) + len(s.Meds) }

// HopCured : les patients guéris (badges, panneau).
func (g *Game) HopCured() int { return g.Levels["epid.gueris"] }

// openHopital : l'hôpital s'ouvre (offert) avec le parc d'attractions.
func (g *Game) openHopital() {
	p := g.Place("hopital")
	if p == nil || p.Owned || !g.EpidActive() {
		return
	}
	p.Owned = true
	g.emit(Event{Kind: EvLevel, Text: "L'hôpital ouvre (offert) ! La ville est devenue grande : attention aux épidémies. Il lui faut un directeur."})
}

// ---------------------------------------------------------------- les chemins

// hopDoor : la porte de la salle où se trouve ce point (sur le couloir) ; faux : dans le couloir
// (ou dans le hall, ouvert sur le couloir).
func hopDoor(v V) (V, bool) {
	if v.Y < HopCorY {
		for i := 0; i < hopTopN; i++ {
			if r := HopTop(i); v.X >= r.X-HopGap/2 && v.X <= r.X+r.W+HopGap/2 {
				return V{r.C().X, HopCorY - 20}, true
			}
		}
		if r := HopPauseMed(); v.X >= r.X-HopGap/2 && v.X <= r.X+r.W+HopGap/2 {
			return V{r.C().X, HopCorY - 20}, true
		}
		return V{}, false
	}
	if v.Y > HopBotY {
		for _, id := range hopBotIDs {
			if r := HopBot(id); v.X >= r.X-HopGap/2 && v.X <= r.X+r.W+HopGap/2 {
				if id == "hall" {
					return V{}, false
				}
				return V{r.C().X, HopBotY + 20}, true
			}
		}
	}
	return V{}, false
}

// hopInWing : ce point est dans l'aile des chambres (pas dans le passage).
func hopInWing(v V) bool { return v.Y < HopWingBotY+HopChamH+20 && !hopInPass(v) }

func hopInPass(v V) bool {
	r := HopPass()
	return v.Y > HopWingBotY && v.Y < HopCorY && v.X >= r.X-HopGap/2 && v.X <= r.X+r.W+HopGap/2
}

// hopSlotAt : la case de l'aile où se trouve ce point.
func hopSlotAt(v V) (Rect, bool) {
	for _, r := range HopWingSlots() {
		if v.X >= r.X-HopGap/2 && v.X <= r.X+r.W+HopGap/2 && v.Y >= r.Y-10 && v.Y <= r.Y+r.H+10 {
			return r, true
		}
	}
	return Rect{}, false
}

// hopWingIn : de ce point de l'aile jusqu'au milieu de son couloir (par la porte de sa chambre).
func hopWingIn(v V) []V {
	r, ok := hopSlotAt(v)
	switch {
	case ok && r.Y < HopWingCorY:
		return []V{{r.C().X, r.Y + r.H - 30}, {r.C().X, HopWingMidY}}
	case ok:
		return []V{{r.C().X, r.Y + 30}, {r.C().X, HopWingMidY}}
	}
	return []V{{v.X, HopWingMidY}}
}

func hopReverse(pts []V) []V {
	out := make([]V, 0, len(pts))
	for i := len(pts) - 1; i >= 0; i-- {
		out = append(out, pts[i])
	}
	return out
}

// hopRoute : d'un point à un autre (par les portes et le couloir ; l'aile des chambres, par son
// couloir et le passage). Dans les couloirs, chacun tient sa droite (30/12, demande : ils marchaient tous au milieu
// et se croisaient l'un dans l'autre).
func hopRoute(from, to V) []V { return hopLanes(hopRoute0(from, to)) }

// hopLanes : les tronçons d'un chemin le long du milieu d'un couloir passent sur sa droite (vers la droite de l'écran :
// le côté bas ; vers la gauche : le côté haut). La destination ne bouge pas.
func hopLanes(pts []V) []V {
	out := append([]V(nil), pts...)
	for i := 0; i < len(pts)-1; i++ {
		var off float64
		switch pts[i].Y {
		case HopMidY:
			off = HopCorH * 0.22
		case HopWingMidY:
			off = HopWingCorH * 0.2
		default:
			continue
		}
		dx := 0.0
		if pts[i+1].Y == pts[i].Y {
			dx = pts[i+1].X - pts[i].X
		}
		if dx == 0 && i > 0 && pts[i-1].Y == pts[i].Y {
			dx = pts[i].X - pts[i-1].X
		}
		switch {
		case dx > 0:
			out[i].Y += off
		case dx < 0:
			out[i].Y -= off
		}
	}
	return out
}

// hopRoute0 : le chemin par le milieu des couloirs (hopRoute y ajoute les voies).
func hopRoute0(from, to V) []V {
	fw, tw := hopInWing(from), hopInWing(to)
	pass := V{HopPass().C().X, HopMidY}
	passTop := V{pass.X, HopWingMidY}
	switch {
	case fw && tw:
		return append(append(hopWingIn(from), hopReverse(hopWingIn(to))...), to)
	case fw:
		return append(append(hopWingIn(from), passTop, pass), hopRoute0(pass, to)...)
	case tw:
		return append(append(hopRoute0(from, pass), passTop), append(hopReverse(hopWingIn(to)), to)...)
	}
	if hopInPass(from) {
		from = V{from.X, HopMidY}
	}
	var pts []V
	if d, ok := hopDoor(from); ok {
		pts = append(pts, d, V{d.X, HopMidY})
	} else if from.Y > HopBotY && to.Y > HopBotY && hopInHall(from) && hopInHall(to) {
		return []V{V{from.X, math.Max(from.Y, to.Y) - 60}, V{to.X, math.Max(from.Y, to.Y) - 60}, to}
	} else {
		pts = append(pts, V{from.X, HopMidY})
	}
	if d, ok := hopDoor(to); ok {
		pts = append(pts, V{d.X, HopMidY}, d)
	} else {
		pts = append(pts, V{to.X, HopMidY})
	}
	return append(pts, to)
}

func hopInHall(v V) bool { h := HopBot("hall"); return v.X >= h.X && v.X <= h.X+h.W }

// hopChairPath : de l'allée centrale à la chaise (par l'allée entre les rangées).
func hopToChair(from V, i int) []V {
	c := HopChair(i)
	return []V{{from.X, HopBotY + 40}, {c.X, HopBotY + 40}, c}
}

// hopFromChair : de la chaise vers une salle.
func hopFromChair(i int, to V) []V {
	c := HopChair(i)
	return append([]V{{c.X, HopBotY + 40}}, hopRoute(V{c.X, HopBotY + 40}, to)...)
}

// walkPath : avance le long d'un chemin (vrai : arrivé).
func walkPath(pos, face *V, moving *bool, walkT *float64, path *[]V, speed, dt float64) bool {
	*moving = false
	for len(*path) > 0 {
		to := (*path)[0]
		v := to.Sub(*pos)
		if v.Len() < 2 {
			*pos = to
			*path = (*path)[1:]
			continue
		}
		st := speed * dt
		if st >= v.Len() {
			*pos = to
			*path = (*path)[1:]
		} else {
			*pos = pos.Add(v.Norm().Mul(st))
		}
		*face = v.Norm()
		*moving = true
		*walkT += dt
		return false
	}
	return true
}

// ---------------------------------------------------------------- la simulation

func (p *Place) stepHopital(dt float64, active bool) {
	g := p.g
	h := p.Hop
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
	if !h.loaded {
		h.loaded = true
		for k := range h.Stock {
			h.Stock[k] = min(HopStockMax, g.hopLv("stock_"+itoa(k)))
		}
	}
	defer func() {
		for k, n := range h.Stock {
			g.Levels["hopital.stock_"+itoa(k)] = n
		}
	}()
	// les infirmiers, le ménage
	for len(h.Nurses) < g.HopNurses() {
		i := len(h.Nurses)
		h.Nurses = append(h.Nurses, &HopNurse{I: i, A: &Agent{Kind: WorkerAgent, Pos: HopNurseHome(i), Face: V{0, 1}, Look: 53000 + i*13}})
		g.emit(Event{Kind: EvHire, Pos: HopNurseHome(i)})
	}
	for len(h.Cleaners) < g.HopCleaners() {
		i := len(h.Cleaners)
		home, face := HopCleanHome(i)
		h.Cleaners = append(h.Cleaners, &HopCleaner{I: i, A: &Agent{Kind: WorkerAgent, Pos: home, Face: face, Look: 54000 + i*11}})
		g.emit(Event{Kind: EvHire, Pos: home})
	}
	for _, r := range h.Rooms { // les médecins, le personnel des salles
		if r.Staff == nil && g.HopStaffed(r) {
			post, face := hopStaffPost(r)
			r.Staff = &HopStaff{Room: r, Post: post, Face: face, A: &Agent{Kind: WorkerAgent, Pos: post, Face: face}}
		}
		if r.Kind == "bloc" && r.Anes == nil && g.hopLv(r.AnesKey()) > 0 { // (à la tête du patient)
			post, face := r.Pos.Add(V{-90, -95}), V{1, 0}
			r.Anes = &HopStaff{Room: r, Post: post, Face: face, A: &Agent{Kind: WorkerAgent, Pos: post, Face: face}}
		}
	}
	if !g.HasDirector() {
		return
	}
	p.hopSupply(dt)
	p.hopArrivals(dt)
	p.hopAmbulances(dt)
	p.hopDispatch()
	for _, c := range h.Patients {
		p.hopPatientStep(c, dt)
	}
	for _, n := range h.Nurses {
		p.hopNurseStep(n, dt)
	}
	for _, c := range h.Cleaners {
		p.hopCleanerStep(c, dt)
	}
	for _, r := range h.Rooms {
		if r.Staff != nil {
			p.hopStaffStep(r.Staff, dt)
		}
		if r.Anes != nil {
			p.hopStaffStep(r.Anes, dt)
		}
	}
	p.hopRooms(dt)
	p.hopLabStep(dt)
	meds := h.meds[:0] // (ce qui reste à apporter à un patient parti ne sert plus)
	for _, m := range h.meds {
		if m.taken || (m.pat.State != HpLeave && m.pat.State != HpGone) {
			meds = append(meds, m)
		}
	}
	h.meds = meds
	alive := h.Patients[:0]
	for _, c := range h.Patients {
		if c.State != HpGone {
			alive = append(alive, c)
		}
	}
	h.Patients = alive
}

// hopSupply : la pharmacie livre les médicaments qui manquent (et l'hôpital les lui paie).
func (p *Place) hopSupply(dt float64) {
	g, h := p.g, p.Hop
	h.supplyT += dt
	if h.supplyT < HopSupplyT {
		return
	}
	h.supplyT = 0
	ph := g.Place("pharma")
	if ph == nil || !ph.Owned || ph.Pha == nil {
		return
	}
	for k := range h.Stock {
		if h.Stock[k] >= HopStockMax {
			continue
		}
		ar := ph.PharArmoire(k)
		if ar == nil || !ar.Built || ar.Stock <= 0 || ph.robbed() {
			continue
		}
		ar.Stock--
		h.Stock[k]++
		g.earn(Items[PharMed(k)].Price*g.priceMult(ph)*ph.SellMult, ar.Spot, "pharma")
	}
}

// HopPerHour : les patients par heure (les employés de la ville).
func (g *Game) HopPerHour() int {
	if p := g.Place("hopital"); p != nil && p.Hop.force > 0 {
		return p.Hop.force
	}
	return g.HopCity()
}

// hopArrivals : une ambulance de temps en temps (autant de patients par heure que d'employés
// dans la ville), tant qu'il reste une chaise.
func (p *Place) hopArrivals(dt float64) {
	g, h := p.g, p.Hop
	n := g.HopPerHour()
	if n <= 0 {
		return
	}
	h.spawnT += dt
	every := 3600 / float64(n)
	if h.spawnT < every {
		return
	}
	h.spawnT = math.Mod(h.spawnT, every)
	chair := -1
	for i, c := range h.chairs {
		if c == nil {
			chair = i
			break
		}
	}
	if chair < 0 {
		return // (la salle d'attente est pleine : personne ne vient)
	}
	look := p.rng.Intn(1 << 20)
	c := &HopPatient{Look: look, Woman: look%2 == 0, State: HpAmb, Spec: -1, Chair: chair}
	h.chairs[chair] = c
	h.Patients = append(h.Patients, c)
	h.Ambs = append(h.Ambs, &HopAmb{Pos: V{-300, laneE}, pat: c})
}

// hopAmbulances : elles arrivent par la gauche, s'arrêtent devant la porte, repartent à droite.
func (p *Place) hopAmbulances(dt float64) {
	h := p.Hop
	stop := HopDoorX()
	out := h.Ambs[:0]
	for _, a := range h.Ambs {
		switch a.State {
		case 0:
			a.Pos.X += 420 * dt
			if a.Pos.X >= stop {
				a.Pos.X, a.State = stop, 1
			}
		case 1:
			a.T += dt
			if a.T >= 2 && a.pat != nil {
				c := a.pat
				a.pat = nil
				c.Pos = V{stop, roadY - 10}
				c.State = HpWalk
				c.path = append([]V{{stop, HopDoorY() - 20}}, hopToChair(V{stop, HopDoorY() - 20}, c.Chair)...)
			}
			if a.T >= 3 {
				a.State = 2
			}
		case 2:
			a.Pos.X += 420 * dt
		}
		if a.Pos.X < p.W+400 {
			out = append(out, a)
		}
	}
	h.Ambs = out
}

// hopSend : le patient va dans cette salle.
func (p *Place) hopSend(c *HopPatient, r *HopRoom) {
	r.Busy = c
	c.Room = r
	c.State = HpWalk
	c.wait = 0
	if c.Bed != nil { // (de sa chambre)
		c.path = hopRoute(c.Pos, r.Pos)
		return
	}
	c.path = hopFromChair(c.Chair, r.Pos)
}

// hopFreeBed : une chambre libre et propre ; nil : aucune.
func (p *Place) hopFreeBed() *HopRoom {
	for _, r := range p.Hop.Rooms {
		if r.Kind == "chambre" && r.Busy == nil && !r.Dirty && r.cleaner == nil && p.g.HopReady(r) {
			return r
		}
	}
	return nil
}

// hopToBed : (18/12, demande) le médecin a demandé des examens et au moins un est possible : le patient
// quitte sa chaise pour une chambre (s'il y en a une de libre ; sinon il reste sur sa chaise).
func (p *Place) hopToBed(c *HopPatient) {
	if c.Bed != nil || c.Chair < 0 || c.Phase != 1 {
		return
	}
	ok := false
	for _, k := range c.Todo {
		if p.hopKindReady(k) {
			ok = true
		}
	}
	if !ok {
		return
	}
	b := p.hopFreeBed()
	if b == nil {
		return
	}
	p.Hop.chairs[c.Chair] = nil
	c.path = hopFromChair(c.Chair, b.Pos)
	c.Chair = -1
	c.Bed, b.Busy = b, c
	c.State = HpWalk
}

// hopDispatch : qui va où (la consultation finale d'abord, puis la première, puis les examens).
func (p *Place) hopDispatch() {
	g, h := p.g, p.Hop
	for _, ph := range []int{2, 0, 1} {
		for _, c := range h.Patients {
			if c.State != HpChair || c.Spec < 0 || c.Phase != ph || c.Talk || c.chimio {
				continue
			}
			switch ph {
			case 0, 2:
				r := p.HopRoomOf("bureau", c.Spec+1)
				if !g.HopReady(r) || r.Busy != nil {
					continue
				}
				if ph == 2 && (c.pendMeds > 0 || c.pendLab > 0) {
					continue
				}
				p.hopSend(c, r)
			case 1:
				todo := c.Todo[:0]
				for _, kind := range c.Todo {
					if p.hopKindReady(kind) {
						todo = append(todo, kind)
					} else { // (pas de salle, ou pas d'employé : demande ratée)
						c.Failed++
					}
				}
				c.Todo = todo
				p.hopToBed(c)
				if c.State != HpChair {
					break
				}
				// (18/12) le premier de ses examens qui se libère ; la chimiothérapie : un infirmier la lui apporte
				for i, kind := range c.Todo {
					if kind == "chimio" {
						c.Todo = append(c.Todo[:i:i], c.Todo[i+1:]...)
						c.chimio = true
						c.pendMeds++
						h.meds = append(h.meds, &hopMed{pat: c, k: HopChimioMed, toPat: true})
						break
					}
					var best *HopRoom
					for _, r := range h.Rooms {
						if r.Kind == kind && g.HopReady(r) && r.Busy == nil && !r.Dirty {
							best = r
							break
						}
					}
					if best != nil {
						c.Todo = append(c.Todo[:i:i], c.Todo[i+1:]...)
						p.hopSend(c, best)
						break
					}
				}
				if c.State == HpChair && len(c.Todo) == 0 {
					c.Phase = 2
				}
			}
		}
	}
}

// hopPatientStep : un patient.
func (p *Place) hopPatientStep(c *HopPatient, dt float64) {
	g := p.g
	if c.State == HpAmb || c.State == HpGone {
		return
	}
	c.stay += dt
	switch c.State {
	case HpWalk:
		if walkPath(&c.Pos, &c.Face, &c.Moving, &c.WalkT, &c.path, 140, dt) {
			if c.Room != nil {
				c.State = HpRoom
				c.Room.T, c.Room.Dur = 0, p.hopDur(c)
				c.Face = V{0, -1}
				c.Talk = c.Room.Kind == "bureau"
			} else {
				c.State = HpChair
				c.Face = V{0, -1}
				if c.Bed != nil {
					c.Face = V{0, 1}
				}
			}
		}
	case HpChair:
		if b := c.Bed; b != nil && !c.Moving && c.Pos.Dist(b.Pos) < 1 {
			if b.Tray == 1 { // (il mange)
				b.Eat += dt
				if b.Eat >= HopMealT {
					b.Tray = 2
				}
			}
			c.mealT -= dt
			if !c.meal && b.Tray == 0 && c.mealT <= 0 {
				c.mealT = 1
				if p.hopWaitEst(c) > HopMealWait {
					c.meal = true
					p.Hop.meds = append(p.Hop.meds, &hopMed{pat: c, meal: true})
				}
			}
		}
		if c.Perf > 0 { // (la chimiothérapie coule)
			c.Perf -= dt
			if c.Perf <= 0 {
				c.Perf, c.chimio = 0, false
				c.pendMeds--
				c.Done++
				g.Levels["hopital.chimios"]++
			}
			return
		}
		if c.Talk || c.nurse != nil {
			return
		}
		waiting := c.Spec < 0 // (personne ne l'a encore interrogé)
		if c.Spec >= 0 && (c.Phase == 0 || c.Phase == 2) && !g.HopReady(p.HopRoomOf("bureau", c.Spec+1)) {
			waiting = true // (son médecin n'est pas là)
		}
		if waiting {
			c.wait += dt
			if c.wait >= HopPatience {
				p.hopLeave(c, true)
				return
			}
		}
		if c.stay >= HopStayMax {
			p.hopLeave(c, true)
		}
	case HpRoom:
		r := c.Room
		if r.Staff == nil || !r.Staff.AtPost() { // (il attend que son médecin, l'employé, revienne de sa pause)
			return
		}
		if r.Kind == "bloc" && (r.Anes == nil || !r.Anes.AtPost()) { // (… et l'anesthésiste)
			return
		}
		r.T += dt
		if r.T < r.Dur {
			return
		}
		c.Talk = false
		r.Busy, c.Room = nil, nil
		r.T, r.Dur = 0, 0
		switch {
		case r.Kind == "bureau" && c.Phase == 0: // la première consultation : ses demandes
			s := HopSpecs[c.Spec]
			c.Phase = 1
			c.N = HopDemands(c.Spec)
			c.Todo = append([]string(nil), s.Exams...)
			for _, k := range s.Meds {
				p.Hop.meds = append(p.Hop.meds, &hopMed{pat: c, k: k})
				c.pendMeds++
			}
			p.hopBack(c)
		case r.Kind == "bureau": // la consultation finale
			ch := g.HopChance(c.Done, c.N)
			if p.rng.Float64() < ch {
				c.Cured = 1
				g.epidCured()
				g.Levels["hopital.gueris_"+HopSpecs[c.Spec].ID]++
				g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: c.Pos.Add(V{Y: -90}), Text: tr.F("Guéri ! Facteur épidémiologique : {f}", "f", g.EpidRiskText())})
				g.Stats.Happy++
			} else {
				c.Cured = -1
				g.Levels["hopital.rates"]++
				g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: c.Pos.Add(V{Y: -90}), Text: tr.F("Pas guéri ({p} % de chances).", "p", itoa(int(math.Round(100*ch))))})
			}
			p.hopLeave(c, false)
		case r.Kind == "sang": // la prise de sang : au laboratoire
			r.Dirty = true
			c.pendLab++
			p.Hop.Lab = append(p.Hop.Lab, c)
			p.hopBack(c)
		default: // un examen
			r.Dirty = true
			c.Done++
			p.hopBack(c)
		}
	case HpLeave:
		if walkPath(&c.Pos, &c.Face, &c.Moving, &c.WalkT, &c.path, 140, dt) {
			c.State = HpGone
		}
	}
}

// hopDur : la durée de ce qu'il vient faire dans sa salle.
func (p *Place) hopDur(c *HopPatient) float64 {
	r := c.Room
	switch r.Kind {
	case "bureau":
		if c.Phase == 0 {
			return HopConsultT
		}
		return HopFinalT
	case "radio", "echo", "scanner", "irm":
		return hopExamT[r.Kind] / (1 + p.ptsF("pts_"+r.Kind))
	}
	return hopExamT[r.Kind]
}

// hopKindT : la durée d'un examen de ce type.
func (p *Place) hopKindT(kind string) float64 {
	switch kind {
	case "radio", "echo", "scanner", "irm":
		return hopExamT[kind] / (1 + p.ptsF("pts_"+kind))
	}
	return hopExamT[kind]
}

// hopWaitEst : (18/12) combien de temps ce patient va-t-il encore attendre dans sa chambre, à peu près ?
// Pour chacun de ses examens : la salle qui se libère le plus tôt (l'examen en cours, le ménage), plus
// ceux arrivés avant lui qui attendent le même examen, répartis entre les salles ; on garde le plus court.
func (p *Place) hopWaitEst(c *HopPatient) float64 {
	if c.Perf > 0 {
		return c.Perf // (sa chimiothérapie coule)
	}
	if c.Phase != 1 || len(c.Todo) == 0 {
		return 0
	}
	best := math.Inf(1)
	for _, kind := range c.Todo {
		if !p.hopKindReady(kind) {
			continue
		}
		et := p.hopKindT(kind)
		n, soon := 0, math.Inf(1)
		for _, r := range p.Hop.Rooms {
			if r.Kind != kind || !p.g.HopReady(r) {
				continue
			}
			n++
			rem := 0.0
			switch {
			case r.Busy != nil && r.Dur > 0:
				rem = r.Dur - r.T
			case r.Busy != nil:
				rem = et + 10 // (le patient y marche)
			}
			if r.Dirty || r.Busy != nil {
				rem += HopCleanT
			}
			soon = math.Min(soon, rem)
		}
		if n == 0 {
			continue
		}
		ahead := 0
		for _, o := range p.Hop.Patients {
			if o == c {
				break
			}
			if o.State == HpChair && o.Phase == 1 && slices.Contains(o.Todo, kind) {
				ahead++
			}
		}
		best = math.Min(best, soon+float64(ahead)/float64(n)*(et+HopCleanT))
	}
	if math.IsInf(best, 1) {
		return 0
	}
	return best
}

// hopBack : il retourne à sa chaise (à sa chambre).
func (p *Place) hopBack(c *HopPatient) {
	c.State = HpWalk
	if c.Bed != nil {
		c.path = hopRoute(c.Pos, c.Bed.Pos)
		return
	}
	ch := HopChair(c.Chair)
	c.path = append(hopRoute(c.Pos, V{ch.X, HopBotY + 40}), ch)
}

// hopLeave : il s'en va (fâché : personne ne s'est occupé de lui).
func (p *Place) hopLeave(c *HopPatient, angry bool) {
	h := p.Hop
	if c.Chair >= 0 && h.chairs[c.Chair] == c {
		h.chairs[c.Chair] = nil
	}
	if b := c.Bed; b != nil { // (sa chambre : à nettoyer)
		b.Busy, c.Bed = nil, nil
		b.Dirty = true
	}
	if c.Room != nil && c.Room.Busy == c {
		c.Room.Busy = nil
		c.Room.T, c.Room.Dur = 0, 0
	}
	c.Room = nil
	c.Talk = false
	if c.nurse != nil {
		c.nurse.pat = nil
		c.nurse = nil
	}
	c.Angry = angry
	if angry {
		p.g.Levels["hopital.partis"]++
		p.g.emit(Event{Kind: EvAngry, Pos: c.Pos, Place: p.ID})
	}
	c.State = HpLeave
	side := -200.0
	if p.rng.Intn(2) == 0 {
		side = p.W + 200
	}
	c.path = append(hopRoute(c.Pos, V{HopDoorX(), HopBotY + 40}), V{HopDoorX(), HopDoorY() + 40}, V{HopDoorX(), roadY - 40}, V{side, roadY - 40})
	if c.Pos.Y > HopBotY && hopInHall(c.Pos) { // (de sa chaise : tout droit vers la porte)
		c.path = []V{{c.Pos.X, HopBotY + 40}, {HopDoorX(), HopBotY + 40}, {HopDoorX(), HopDoorY() + 40}, {HopDoorX(), roadY - 40}, {side, roadY - 40}}
	}
}

// hopNurseStep : un infirmier (interroger les nouveaux patients, puis apporter les médicaments).
func (p *Place) hopNurseStep(n *HopNurse, dt float64) {
	h := p.Hop
	a := n.A
	speed := 210.0
	move := func() bool { return walkPath(&a.Pos, &a.Face, &a.Moving, &a.WalkT, &n.path, speed, dt) }
	home := func() {
		n.State, n.pat, n.med = 0, nil, nil
		a.Carry, n.Tray = nil, false
		n.path = hopPath(a.Pos, HopNurseHome(n.I))
	}
	switch n.State {
	case 0:
		if move() {
			a.Face = V{0, 1}
			if n.rest.seat > 0 {
				_, a.Face = HopPauseSeat(n.rest.room, n.rest.seat-1)
			}
		}
		for _, c := range h.Patients { // un nouveau patient à interroger
			if c.State == HpChair && c.Spec < 0 && c.nurse == nil {
				p.hopWork(&n.rest)
				n.pat, c.nurse = c, n
				ch := HopChair(c.Chair)
				n.path = hopPath(a.Pos, V{ch.X + 45, ch.Y - 10})
				n.State = 1
				return
			}
		}
		for _, meal := range []bool{false, true} { // un médicament à apporter ; sinon, un plateau repas
			for _, m := range h.meds {
				if m.meal == meal && !m.taken && m.pat.State != HpGone && m.pat.State != HpLeave {
					p.hopWork(&n.rest)
					m.taken = true
					n.med = m
					n.path = hopPath(a.Pos, HopShelfTake(m.k))
					if meal {
						n.path = hopPath(a.Pos, HopMealTake())
					}
					n.State = 3
					return
				}
			}
		}
		p.hopIdle(a, &n.rest, &n.path, dt, "pause")
	case 1:
		if n.pat == nil || n.pat.State != HpChair {
			if n.pat != nil {
				n.pat.nurse = nil
			}
			home()
			return
		}
		if move() {
			a.Face = V{-1, 0}
			n.State, n.T = 2, 0
			n.pat.Talk = true
		}
	case 2:
		c := n.pat
		if c == nil || c.State != HpChair {
			home()
			return
		}
		n.T += dt
		if n.T < HopTalkT {
			return
		}
		c.Talk = false
		c.nurse = nil
		c.Spec = p.rng.Intn(HopSpecN) // (son besoin : sans regarder ce que l'hôpital a)
		c.wait = 0
		home()
	case 3:
		if !move() {
			return
		}
		a.Face = V{0, -1}
		m := n.med
		p.hopDropMed(m)
		if m.meal { // (le plateau : à sa chambre)
			if b := m.pat.Bed; b != nil && m.pat.State != HpLeave && m.pat.State != HpGone {
				n.Tray = true
				n.path = hopPath(a.Pos, b.Pos.Add(V{70, 20}))
				n.State = 4
				return
			}
			home()
			return
		}
		if h.Stock[m.k] <= 0 { // (plus de boîte : demande ratée)
			m.pat.pendMeds--
			m.pat.Failed++
			m.pat.chimio = false
			home()
			return
		}
		h.Stock[m.k]--
		a.Carry = []Item{PharMed(m.k)}
		p.g.emit(Event{Kind: EvTake, Pos: HopShelfTake(m.k), It: PharMed(m.k)})
		if m.toPat { // (la chimiothérapie : au lit du patient, ou à sa chaise)
			n.path = hopPath(a.Pos, m.pat.Pos.Add(V{70, 20}))
		} else {
			o := p.HopRoomOf("bureau", m.pat.Spec+1)
			n.path = hopRoute(a.Pos, V{o.Area.C().X + 80, o.Area.Y + o.Area.H - 50})
		}
		n.State = 4
	case 4:
		if !move() {
			return
		}
		m := n.med
		if m.meal { // (le plateau, posé sur le lit ; si le patient est à un examen, il l'y retrouvera)
			if b := m.pat.Bed; b != nil && b.Tray == 0 {
				b.Tray, b.Eat = 1, 0
				a.Face = V{-1, 0}
			}
			home()
			return
		}
		if m.toPat {
			c := m.pat
			if c.State == HpLeave || c.State == HpGone {
				home()
				return
			}
			if c.State == HpChair && a.Pos.Dist(c.Pos.Add(V{70, 20})) > 5 { // (il a bougé : on le suit)
				n.path = hopPath(a.Pos, c.Pos.Add(V{70, 20}))
				return
			}
			c.Perf = HopChimioT // (la perfusion commence)
			a.Face = V{-1, 0}
			p.g.emit(Event{Kind: EvDrop, Pos: a.Pos, It: PharMed(m.k)})
			home()
			return
		}
		m.pat.pendMeds--
		m.pat.Done++
		p.g.emit(Event{Kind: EvDrop, Pos: a.Pos, It: PharMed(m.k)})
		home()
	}
}

// hopDropMed : la tâche est prise en main (elle sort de la liste).
func (p *Place) hopDropMed(m *hopMed) {
	h := p.Hop
	for i, x := range h.meds {
		if x == m {
			h.meds = append(h.meds[:i], h.meds[i+1:]...)
			return
		}
	}
}

// hopCleanerStep : le ménage (la salle sale la plus proche).
func (p *Place) hopCleanerStep(c *HopCleaner, dt float64) {
	h := p.Hop
	a := c.A
	move := func() bool { return walkPath(&a.Pos, &a.Face, &a.Moving, &a.WalkT, &c.path, 200, dt) }
	switch c.State {
	case 0:
		if move() {
			_, a.Face = HopCleanHome(c.I)
		}
		var best *HopRoom
		for _, r := range h.Rooms {
			if r.Dirty && r.cleaner == nil && (best == nil || r.Pos.Dist(a.Pos) < best.Pos.Dist(a.Pos)) {
				best = r
			}
		}
		if best != nil {
			best.cleaner = c
			c.room = best
			c.path = hopPath(a.Pos, best.Pos.Add(V{60, 30}))
			c.State = 1
			return
		}
	case 1:
		if !c.room.Dirty {
			c.room.cleaner, c.room = nil, nil
			c.State = 0
			home, _ := HopCleanHome(c.I)
			c.path = hopPath(a.Pos, home)
			return
		}
		if move() {
			c.State, c.T = 2, 0
		}
	case 2:
		c.T += dt
		a.WalkT += dt // (il passe la serpillière)
		if c.T < HopCleanT {
			return
		}
		c.room.Dirty, c.room.CleanT, c.room.cleaner = false, 0, nil
		c.room.Tray, c.room.Eat = 0, 0 // (le plateau repas part avec le ménage)
		c.room = nil
		c.State = 0
		home, _ := HopCleanHome(c.I)
		c.path = hopPath(a.Pos, home)
	}
}

// hopStaffStep : le médecin d'un bureau, l'employé d'une salle : à sa place quand il a un patient (ou
// une salle sale à nettoyer lui-même) ; sinon, au bout d'un moment, en salle de pause.
func (p *Place) hopStaffStep(s *HopStaff, dt float64) {
	a, r := s.A, s.Room
	arrived := walkPath(&a.Pos, &a.Face, &a.Moving, &a.WalkT, &s.path, 200, dt)
	if r.Busy != nil || (r.Dirty && r.cleaner == nil) {
		if s.rest.seat > 0 || (len(s.path) == 0 && a.Pos.Dist(s.Post) >= 1) {
			p.hopWork(&s.rest)
			s.path = hopPath(a.Pos, s.Post)
		}
		s.rest.idle = 0
		if arrived && s.AtPost() {
			a.Face = s.Face
		}
		return
	}
	if arrived {
		a.Face = s.Face
		if s.rest.seat > 0 {
			_, a.Face = HopPauseSeat(s.rest.room, s.rest.seat-1)
		}
	}
	p.hopIdle(a, &s.rest, &s.path, dt, hopStaffPause(r))
}

// hopRooms : sans ménage, l'employé de la salle nettoie lui-même (5 fois plus lentement).
func (p *Place) hopRooms(dt float64) {
	for _, r := range p.Hop.Rooms {
		if r.Dirty && r.cleaner == nil && r.Staff != nil && r.Staff.AtPost() {
			r.CleanT += dt
			if r.CleanT >= HopSelfClean {
				r.Dirty, r.CleanT = false, 0
			}
		}
	}
}

// hopLabStep : le laborantin analyse les prises de sang, une à la fois.
func (p *Place) hopLabStep(dt float64) {
	h := p.Hop
	if len(h.Lab) == 0 {
		h.LabT = 0
		return
	}
	c := h.Lab[0]
	if c.State == HpGone || c.State == HpLeave {
		h.Lab = h.Lab[1:]
		h.LabT = 0
		return
	}
	h.LabT += dt
	if h.LabT < HopLaboT {
		return
	}
	h.LabT = 0
	h.Lab = h.Lab[1:]
	c.pendLab--
	c.Done++
}

// HopWaiting : les patients dans la salle d'attente (ou en chemin).
func (p *Place) HopWaiting() int {
	n := 0
	for _, c := range p.Hop.chairs {
		if c != nil {
			n++
		}
	}
	return n
}

// ---------------------------------------------------------------- points d'école

func (p *Place) hopPointKinds(add func(key, t, grp, name, desc string, val func(int) string)) {
	add("pts_radio", "ouvrier", "Imagerie", "Radio", "Les radios vont plus vite (+1 % par point).", pctVal)
	add("pts_scanner", "ouvrier", "Imagerie", "Scanner", "Les scanners vont plus vite (+1 % par point).", pctVal)
	add("pts_irm", "ouvrier", "Imagerie", "IRM", "Les IRM vont plus vite (+1 % par point).", pctVal)
	add("pts_echo", "ouvrier", "Imagerie", "Échographie", "Les échographies vont plus vite (+1 % par point).", pctVal)
}

// ---------------------------------------------------------------- commandes

// whoHopital : l'hôpital (ses commandes : dès que son directeur est là).
const whoHopital = "l'hôpital"

// hopitalCrew : le directeur, les médecins (spécialistes, chirurgiens, gynécologues), le reste du
// personnel ; et les patients de la salle d'attente.
func (g *Game) hopitalCrew() (dir, docs, staff, pats int) {
	p := g.Place("hopital")
	if p == nil || !p.Owned || !g.HasDirector() {
		return 0, 0, 0, 0
	}
	for _, r := range p.Hop.Rooms {
		if g.HopBuilt(r) && g.HopStaffed(r) {
			if r.Kind == "bureau" || r.Kind == "bloc" || r.Kind == "accouch" {
				docs++
				if r.Kind == "bloc" && g.hopLv(r.AnesKey()) > 0 {
					docs++
				}
			} else {
				staff++
			}
		}
	}
	staff += g.HopNurses() + g.HopCleaners() + g.hopLv("laborantin")
	return 1, docs, staff, p.HopWaiting()
}

// hopitalOrder : la commande de l'hôpital dans ce lieu (nil : rien à y commander).
func (g *Game) hopitalOrder(at string) *Order {
	d, m, s, pt := g.hopitalCrew()
	if d == 0 {
		return nil
	}
	switch at {
	case "boulangerie": // brioche (directeur), pain au chocolat (médecins), croissant (personnel), baguette (patients)
		return g.crewOrder(whoHopital, at, [][2]int{{int(Brioche), d}, {int(PainChoco), m}, {int(Croissant), s}, {int(Pain), pt}})
	case "creperie": // deux crêpes par employé, une par patient
		return g.crewOrder(whoHopital, at, [][2]int{{int(CrepeNature), 2*(d+m+s) + pt}})
	case "pharma": // la trousse de secours de chacun : calmants (directeur), fortifiant (médecins), vitamines (personnel)
		return g.crewOrder(whoHopital, at, [][2]int{{int(PharMed(0)), d}, {int(PharMed(3)), m}, {int(PharMed(6)), s}})
	case "patisserie":
		return g.crewOrder(whoHopital, at, [][2]int{{int(Fraisier), d}, {int(TarteCitron), m}, {int(Gateau), s}})
	case "cremerie": // des yaourts pour les patients, du fromage pour le personnel
		return g.crewOrder(whoHopital, at, [][2]int{{int(FromageBrebis), d}, {int(Fromage), m + s}, {int(Yaourt), pt}})
	case "pizzeria":
		return g.crewOrder(whoHopital, at, [][2]int{{int(PizzaMagretFigue), d}, {int(PizzaJambon), m}, {int(Pizza3Fromages), s}})
	case "parfumerie": // (19/12) des savons à la rose (directeur, médecins), à la lavande (personnel), de l'eau de rose (patients)
		return g.crewOrder(whoHopital, at, [][2]int{{int(SavonRose), d + m}, {int(SavonLavande), s}, {int(EauRose), pt}})
	case "filature": // (19/12) des draps : de lin (directeur, médecins), de coton (personnel, patients)
		return g.crewOrder(whoHopital, at, [][2]int{{int(ToileLin), d + m}, {int(ToileCoton), s + pt}})
	case "mode": // (19/12) des pyjamas pour les patients ; une chemise pour le personnel, un costume pour le directeur
		return g.crewOrder(whoHopital, at, [][2]int{{int(modeIt("costume")), d}, {int(modeIt("chemise_h")), m}, {int(modeIt("chemise_f")), s}, {int(modeIt("pyjama_h")), (pt + 1) / 2}, {int(modeIt("pyjama_f")), pt / 2}})
	case "meubles": // (25/12) bureau (directeur), fauteuils (médecins), chaises (personnel), un lit par patient
		return g.crewOrder(whoHopital, at, [][2]int{{int(Bureau), d}, {int(Fauteuil), m}, {int(Chaise), s}, {int(Lit), pt}})
	case "papeterie": // (23/12) ramettes (directeur, médecins : les dossiers), magazines (salle d'attente), jeux à gratter (patients)
		return g.crewOrder(whoHopital, at, [][2]int{{int(RamettePapier), d + m}, {int(Magazine), s}, {int(JeuGratter), pt}})
	case "sylvi": // (22/12) pour la chaudière : des granulés (un sac par membre du personnel), du chêne pour le directeur
		return g.crewOrder(whoHopital, at, [][2]int{{int(BuchesChene), d}, {int(Granules), m + s}})
	}
	return nil
}

// ---------------------------------------------------------------- captures

// HopShowcase : (captures) un hôpital équipé (mode 1 : tout ; 2 : le début, les premiers bureaux).
func (g *Game) HopShowcase(mode int) {
	p := g.Place("hopital")
	p.Owned = true
	g.Place("parc").Owned = true
	g.syncEpid()
	for _, u := range p.ups {
		if mode == 2 {
			switch u.Key {
			case "hopital.directeur", "hopital.bureau_1", "hopital.medecin_1", "hopital.bureau_2", "hopital.radio_1", "hopital.radio_pers_1":
				g.Levels[u.Key] = 1
			case "hopital.infirmiers":
				g.Levels[u.Key] = 3
			}
			continue
		}
		g.Levels[u.Key] = u.Max
	}
	for k := range p.Hop.Stock {
		g.Levels["hopital.stock_"+itoa(k)] = HopStockMax
	}
	p.Hop.loaded = false
	p.Hop.force = 240
	for i := 0; i < 30*900; i++ {
		p.step(1.0/30, false)
	}
}
