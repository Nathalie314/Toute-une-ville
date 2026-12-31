package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LE COMMISSARIAT (événements, étape 3 ; rangée du bas de la carte, après l'école). Il
// s'ouvre, offert, en même temps que le supermarché (quand les voleurs arrivent en ville).
//
//   - Le bureau du commissaire : rien ne marche sans lui. Il ne s'achète pas avec de
//     l'argent : 10 points d'université.
//   - Les voitures de police, sur le parking : la n-ième coûte le prix du lieu n° 4(n−1) de la
//     rangée du haut, et n'existe que si ce lieu existe. La première est offerte avec le
//     commissaire ; la 2e coûte le prix du 4e lieu, la 3e du 8e, la 4e du 12e, la 5e du 16e…
//   - Les lieutenants : un par voiture, formé sur la case sous sa voiture (points du collège :
//     10, 20, 40… ×2 d'une voiture à la suivante). Le lieutenant n° k conduit la voiture n° k ; sans voiture (ou sans
//     patrouille), il erre sur le parking en sifflotant.
//   - Le parking (menu) : chaque voiture conduite par son lieutenant patrouille dans un lieu de
//     la rangée du haut. Ce lieu ne peut plus être attaqué par les voleurs ; on y voit passer,
//     de temps en temps, la voiture de police. Des mécaniciens (points du primaire : 100 fois
//     ce qu'a coûté son lieutenant en points du collège) rendent une voiture plus rapide : elle
//     protège alors un deuxième lieu. Au mieux, un lieu sur deux est protégé.
//
// Rien n'est sauvegardé à part : tout est dans Levels (commissariat.commissaire,
// .voiture_k, .lieutenant_k, .double_k, .patrouille_k_s = rang du lieu dans TopRow).

// Géométrie du commissariat.
const (
	PolBldY    = 480.0                                 // le bâtiment, seul au-dessus de la route
	PolBldH    = 60 + PolOffH + PolCorH + PolOffH + 60 // deux rangées de pièces, un couloir entre les deux
	PolCorH    = 200.0                                 // le couloir (bureaux des capitaines, garde à vue)
	PolOffGap  = 50.0                                  // entre deux bureaux de capitaines
	PolCellGap = 34.0                                  // entre deux cellules
	PolParkY   = roadY + 240                           // sous la route : la zone du joueur à gauche, le parking des voitures à droite
	PolYardX   = 300.0                                 // le bord gauche de la zone du joueur (à l'horizontale, 2150 de large)
	PolParkX0  = PolYardX + 2150 + 200                 // le bord gauche du parking
	PolParkH   = 540.0                                 // (sous chaque place : la case de son lieutenant)
	PolParkM   = 270.0                                 // de la place à gauche et à droite des voitures (la case des patrouilles à gauche, le distributeur à droite)
	PolBayW    = 300.0                                 // une place de parking
	PolBayGap  = 140.0                                 // (de la place entre deux voitures : le jeu reste aéré)
	PolRoomW   = 640.0                                 // le bureau du commissaire, le hall
	PolOffW    = 300.0                                 // un bureau de capitaine (deux rangées)
	PolOffH    = 330.0                                 //
	PolCellW   = 170.0                                 // une cellule de garde à vue (deux rangées de cinq)
	PolCellH   = 330.0                                 //
	PolCellN   = 10                                    // cellules au plus (quel que soit le nombre de bureaux)
	PolCellCap = 1                                     // voleurs par cellule (un seul : demande du 6/12 ; 5 avant)
	PolGap     = 60.0                                  // l'épaisseur des murs entre les pièces
	PolPauseW  = 600.0                                 // la salle de pause (7/12 : au bout du bâtiment, à droite)
)

// survRank : le rang (dans la rangée du haut) du lieu que protège en théorie le bureau n° n :
// 3, puis 6 et 7, 10 et 11, 14 et 15… (les voitures : 1 et 2, 4 et 5, 8 et 9…). Le bureau
// coûte le prix de ce lieu ; la cellule n° n, la moitié.
func survRank(n int) int {
	c := 0
	for r := 3; ; r++ {
		if r == 3 || (r >= 6 && (r%4 == 2 || r%4 == 3)) {
			if c++; c == n {
				return r
			}
		}
	}
}

// PolOffices : le nombre de bureaux de capitaines (un par lieu « à surveiller » qui existe).
func PolOffices() int {
	n := 0
	for survRank(n+1) <= watchedN() {
		n++
	}
	return n
}

func polOffCols() int { return max(1, (PolOffices()+1)/2) }

// polLeft : la largeur de l'aile des bureaux des capitaines (elle grandit avec les lieux surveillés) ;
// polRight : celle de la garde à vue (toujours deux rangées de cinq cellules). 13/12, demande : « l'intérieur n'a
// aucune raison de grandir en même temps que le parking » : la garde à vue ne prend plus la largeur des bureaux,
// la salle de pause la touche.
func polLeft() float64  { return float64(polOffCols())*(PolOffW+PolOffGap) - PolOffGap }
func polRight() float64 { return 5*(PolCellW+PolCellGap) - PolCellGap }

// PolBldW : la largeur du bâtiment : au centre, le commissaire (en haut) et le hall (en bas) ;
// à gauche, les bureaux des capitaines ; à droite, la garde à vue.
var PolBldW = 60 + polLeft() + PolGap + PolRoomW + PolGap + polRight() + PolGap + PolPauseW + 60

// PolW : la largeur du commissariat (le bâtiment, la zone du joueur et le parking).
var PolW = math.Max(PolBldW+600, PolParkX0+2*PolParkM+float64(PolCars())*(PolBayW+PolBayGap)-PolBayGap+300)

// PolBldX : le bord gauche du bâtiment.
var PolBldX = (PolW - PolBldW) / 2

func polCX() float64 { return PolBldX + 60 + polLeft() + PolGap + PolRoomW/2 } // (le centre du bureau du commissaire)

// PolPause : la salle de pause (offerte), au bout du bâtiment, après la garde à vue ; le couloir y mène.
func PolPause() Rect {
	return Rect{polCX() + PolRoomW/2 + PolGap + polRight() + PolGap, PolBldY + 60, PolPauseW, PolBldH - 120}
}

// PolOffice : le bureau du commissaire : au sommet, au centre (le symbole de sa mission).
func PolOffice() Rect { return Rect{polCX() - PolRoomW/2, PolBldY + 60, PolRoomW, PolOffH} }

// PolHall : le hall, sous son bureau (la porte, l'accueil, la case de la vidéosurveillance).
func PolHall() Rect {
	return Rect{polCX() - PolRoomW/2, PolBldY + 60 + PolOffH + 20, PolRoomW, PolCorH + PolOffH - 20} // (jusqu'en bas : ses portes de côté donnent sur les couloirs)
}

// PolWing : l'aile des bureaux des capitaines (à gauche).
func PolWing() Rect {
	w := float64(polOffCols())*(PolOffW+PolOffGap) - PolOffGap
	return Rect{polCX() - PolRoomW/2 - PolGap - w, PolBldY + 60, w, PolBldH - 120}
}

// PolCapOffice : le bureau n° n (1, 2…) : du centre vers la gauche, en haut puis en bas.
func PolCapOffice(n int) Rect {
	w := PolWing()
	c, r := (n-1)/2, (n-1)%2
	return Rect{w.X + w.W - PolOffW - float64(c)*(PolOffW+PolOffGap), w.Y + float64(r)*(PolOffH+PolCorH), PolOffW, PolOffH}
}

// PolCells : la garde à vue (à droite).
func PolCells() Rect {
	return Rect{polCX() + PolRoomW/2 + PolGap, PolBldY + 60, 5*(PolCellW+PolCellGap) - PolCellGap, PolBldH - 120}
}

// PolCell : la cellule n° n (1 à 10), du centre vers la droite, en haut puis en bas.
func PolCell(n int) Rect {
	a := PolCells()
	c, r := (n-1)%5, (n-1)/5
	return Rect{a.X + float64(c)*(PolCellW+PolCellGap), a.Y + float64(r)*(PolCellH+PolCorH), PolCellW, PolCellH}
}

// PolVideoZone : la case du hall qui ouvre le menu de la vidéosurveillance.
func PolVideoZone() Rect { h := PolHall(); return Rect{h.C().X - 110, h.Y + h.H - 190, 220, 150} }

// PolCorridorY : le haut des couloirs (entre les deux rangées de bureaux et de cellules).
func PolCorridorY() float64 { return PolBldY + 60 + PolOffH }

// PolDoor : la porte du bâtiment (en bas, au milieu du hall).
func PolDoor() V { return V{PolHall().C().X, PolBldY + PolBldH} }

// Police : ce qui vit au commissariat (le commissaire, les lieutenants à pied).
type Police struct {
	Cops []*Cop // les lieutenants (dans l'ordre : le n° k conduit la voiture n° k)
	tuto bool
}

// Cop : un lieutenant à pied (sans patrouille, il erre sur le parking en sifflotant).
type Cop struct {
	Pos, Face V
	WalkT     float64
	Moving    bool
	Look      int
	InCar     bool // il patrouille (on ne le voit plus au commissariat)
	to        V
	waitT     float64
}

// PolCars : le nombre de voitures au plus. La voiture n° k coûte le prix du lieu n° 4(k−1) (la
// 1re : celui du « lieu 0 », gratuite ; la 2e : le 4e lieu ; la 3e : le 8e…) : elle n'existe que
// si ce lieu existe. 14 lieux : 4 voitures ; la 5e viendra avec le 16e lieu, la 6e avec le 20e…
func PolCars() int { return watchedN()/4 + 1 }

// watchedN : les lieux de la rangée du haut où des voleurs peuvent venir (le centre aquatique,
// lieu « tranquille », n'en a jamais : ni bureau ni voiture pour lui).
func watchedN() int {
	// (28/12, lenteurs signalées par sa testeuse : recalculé à chaque pas, il prenait 15 % du temps de la
	// simulation ; la liste des lieux ne change pas pendant la partie)
	if watchedN0 > 0 {
		return watchedN0
	}
	n := 0
	for _, id := range TopRow() {
		if !NoThieves(id) {
			n++
		}
	}
	watchedN0 = n
	return n
}

var watchedN0 int

// PolBay : la place de parking de la voiture n° k (1, 2…), centrées sur le lieu.
func PolBay(k int) Rect {
	x0 := PolParkX0 + PolParkM
	return Rect{x0 + float64(k-1)*(PolBayW+PolBayGap), PolParkY + 60, PolBayW, 250}
}

// PolPatrolZone : la case du parking qui ouvre le menu des patrouilles.
// (30/12, une testeuse : à droite, « elle ne sert à rien là-bas » ; à gauche, elle est du côté de la zone du joueur)
func PolPatrolZone() Rect {
	b := PolBay(1)
	return Rect{b.X - 50 - 190, PolParkY + 150, 190, 150}
}

// LieutCost : points du collège pour former le lieutenant n° k (10, 20, 40… : ×2 ; 30/12, demande : avec ×5, le
// second lieu de la voiture n° 5 coûtait 625 000 points du primaire, « plus de 78 h de jeu actif 24/24 »).
func LieutCost(k int) int { return 10 * int(math.Pow(2, float64(k-1))) }

// DoubleCost : points du primaire (mécaniciens) pour qu'une voiture protège deux lieux.
func DoubleCost(k int) int { return 100 * LieutCost(k) }

func newPolice(g *Game) *Place {
	W := PolW
	p := &Place{ID: "commissariat", Name: "Le commissariat", W: W, H: PolParkY + PolParkH + 130, Top: PolBldY - 150, g: g, rng: rand.New(rand.NewSource(113)),
		Rep: 3, Price: 0, SellMult: 1, MaxCust: 0}
	p.Pol = &Police{}
	p.Gate = V{PolDoor().X, roadY + 40}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 350, roadY + 40}
	p.Inside = PolDoor().Add(V{0, -200})
	p.RestSpot = PolBay(1).C().Add(V{0, 200})
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("commissaire"), Name: "Commissaire", Max: 1, Costs: []float64{10}, Pts: "formation",
			Desc: func(l int) string {
				if l > 0 {
					return "Il dirige le commissariat : les voitures et les lieutenants sont débloqués."
				}
				return "Sans lui, le commissariat ne fonctionne pas. Il coûte 10 points d'université (l'école). La première voiture est offerte avec lui."
			}},
	}
	for c := 1; c <= PolCars(); c++ {
		c := c
		p.ups = append(p.ups, &Upgrade{Key: k("lieutenant_" + itoa(c)), Name: "Lieutenant", Max: 1, Pts: "marketing", Costs: []float64{float64(LieutCost(c))},
			Desc: func(int) string {
				return tr.F("Formé avec des points du collège, il conduit la voiture n° {n}.", "n", itoa(c))
			}})
		cost := PlacePrice(4 * (c - 1))
		p.ups = append(p.ups, &Upgrade{Key: k("voiture_" + itoa(c)), Name: "Voiture de police", Max: 1, Costs: []float64{cost},
			Desc: func(int) string {
				return "Avec son lieutenant, elle protège un lieu des voleurs (case « Patrouilles »)."
			}})
	}
	p.Spots = append(p.Spots, &Spot{ID: "commissaire", Label: "Commissaire", Zone: Rect{PolOffice().X + PolOffice().W - 180, PolOffice().Y + PolOffice().H - 150, 140, 130},
		Done: func(int) string { return "Le commissaire est arrivé ! La première voiture de police est offerte." }})
	for c := 1; c <= PolCars(); c++ { // le lieutenant de chaque voiture : sa case sous la voiture
		c, b := c, PolBay(c)
		p.Spots = append(p.Spots, &Spot{ID: "lieutenant_" + itoa(c), Label: "Lieutenant", Needs: "voiture_" + itoa(c), Zone: Rect{b.C().X - 70, b.Y + b.H + 14, 140, 120},
			Done: func(int) string { return tr.F("Lieutenant n° {n} formé !", "n", itoa(c)) }})
	}
	for c := 2; c <= PolCars(); c++ {
		b := PolBay(c)
		prev := "voiture_" + itoa(c-1)
		p.Spots = append(p.Spots, &Spot{ID: "voiture_" + itoa(c), Label: "Voiture de police", Needs: prev, Zone: Rect{b.C().X - 70, b.C().Y - 65, 140, 130},
			Done: func(int) string { return "Nouvelle voiture de police !" }})
	}
	// les bureaux des capitaines (de l'argent : le prix du lieu qu'ils surveillent en théorie),
	// leurs capitaines (des points du lycée), les cellules de garde à vue (moitié prix)
	for n := 1; n <= PolOffices(); n++ {
		n, r := n, PolCapOffice(n)
		prev := "commissaire"
		if n > 1 {
			prev = "bureau_" + itoa(n-1)
		}
		p.ups = append(p.ups, &Upgrade{Key: k("bureau_" + itoa(n)), Name: "Bureau de capitaine", Max: 1, Costs: []float64{PlacePrice(survRank(n))},
			Desc: func(int) string {
				return "Un capitaine y surveillera un lieu par vidéosurveillance : il peut faire arrêter les voleurs."
			}})
		p.ups = append(p.ups, &Upgrade{Key: k("capitaine_" + itoa(n)), Name: "Capitaine", Max: 1, Pts: "comptable", Costs: []float64{float64(CaptCost(n))},
			Desc: func(int) string {
				return "Formé avec des points du lycée, il surveille un lieu par vidéosurveillance (case « Vidéosurveillance » du hall)."
			}})
		p.Spots = append(p.Spots, &Spot{ID: "bureau_" + itoa(n), Label: "Bureau", Needs: prev, Zone: Rect{r.C().X - 70, r.C().Y - 65, 140, 130},
			Done: func(int) string { return tr.F("Bureau n° {n} construit !", "n", itoa(n)) }})
		p.Spots = append(p.Spots, &Spot{ID: "capitaine_" + itoa(n), Label: "Capitaine", Needs: "bureau_" + itoa(n), Zone: Rect{r.C().X - 70, r.Y + r.H - 140, 140, 130},
			Done: func(int) string { return tr.F("Capitaine n° {n} formé !", "n", itoa(n)) }})
	}
	for n := 1; n <= PolCellN; n++ {
		n, r := n, PolCell(n)
		prev := "commissaire"
		if n > 1 {
			prev = "cellule_" + itoa(n-1)
		}
		p.ups = append(p.ups, &Upgrade{Key: k("cellule_" + itoa(n)), Name: "Cellule de garde à vue", Max: 1, Costs: []float64{math.Round(PlacePrice(survRank(n)) / 2)},
			Desc: func(int) string {
				return "Elle garde un voleur arrêté pendant 30 minutes de jeu : pendant ce temps, il n'attaque plus."
			}})
		p.Spots = append(p.Spots, &Spot{ID: "cellule_" + itoa(n), Label: "Cellule", Needs: prev, Zone: Rect{r.C().X - 70, r.C().Y - 65, 140, 130},
			Done: func(int) string { return "Nouvelle cellule de garde à vue !" }})
	}
	p.setupYardH(PolYardX+650, PolParkY) // (de l'autre côté de la route, comme au port)
	{
		// (30/12, demande : « le journal au-dessus du vestiaire et aère un peu, là c'est tout collé ») une colonne, à
		// droite des cases déplacement : le kiosque, sa case, le vestiaire, sa case
		cx := PolYardX + 650 + 1190
		for _, st := range p.Stations {
			switch st.ID {
			case "kiosque":
				st.Body = Rect{cx - 75, PolParkY + 40, 150, 130}
			case "vestiaire":
				st.Body = Rect{cx - 115, PolParkY + 340, 230, 110}
			}
		}
		p.Kiosque = Rect{cx - 80, PolParkY + 200, 160, 70}
		p.Vestiaire = Rect{cx - 90, PolParkY + 480, 180, 90}
	}
	return p
}

// HasChief : le commissaire est-il là ?
func (g *Game) HasChief() bool { return g.Levels["commissariat.commissaire"] > 0 }

// PolCarOwned : la voiture n° k est-elle achetée ?
func (g *Game) PolCarOwned(k int) bool {
	return g.Levels["commissariat.voiture_"+itoa(k)] > 0 || (k == 1 && g.HasChief()) // (la 1re : offerte avec lui)
}

// PolLieutenant : le lieutenant de la voiture n° k est-il formé ?
func (g *Game) PolLieutenant(k int) bool { return g.Levels["commissariat.lieutenant_"+itoa(k)] > 0 }

// PolLieutenants : le nombre de lieutenants formés.
func (g *Game) PolLieutenants() int {
	n := 0
	for k := 1; k <= PolCars(); k++ {
		if g.PolLieutenant(k) {
			n++
		}
	}
	return n
}

// PolDriven : la voiture n° k a-t-elle son lieutenant (et le commissaire) ?
func (g *Game) PolDriven(k int) bool {
	return g.HasChief() && g.PolCarOwned(k) && g.PolLieutenant(k)
}

// PolDouble : la voiture n° k protège-t-elle deux lieux (mécaniciens) ?
func (g *Game) PolDouble(k int) bool { return g.Levels["commissariat.double_"+itoa(k)] > 0 }

// PolSlots : le nombre de lieux que la voiture n° k peut protéger.
func (g *Game) PolSlots(k int) int {
	if g.PolDouble(k) {
		return 2
	}
	return 1
}

// PolPatrol : le lieu où patrouille la voiture n° k dans sa case s (0 ou 1) ("" : aucun).
func (g *Game) PolPatrol(k, s int) string {
	r := g.Levels["commissariat.patrouille_"+itoa(k)+"_"+itoa(s)]
	top := TopRow()
	if r < 1 || r > len(top) || s >= g.PolSlots(k) {
		return ""
	}
	return top[r-1]
}

// SetPatrol : la voiture n° k patrouille dans ce lieu (case s) ; "" : elle rentre au parking.
// Un lieu n'a qu'une patrouille : s'il en avait une autre, elle rentre.
func (g *Game) SetPatrol(k, s int, id string) {
	if id != "" {
		for c := 1; c <= PolCars(); c++ {
			for t := 0; t < 2; t++ {
				if g.PolPatrol(c, t) == id {
					delete(g.Levels, "commissariat.patrouille_"+itoa(c)+"_"+itoa(t))
				}
			}
		}
	}
	if id != "" { // (une voiture arrive : le capitaine qui surveillait ce lieu est libéré)
		for c := 1; c <= PolOffices(); c++ {
			if g.PolCamera(c) == id {
				delete(g.Levels, "commissariat.camera_"+itoa(c))
			}
		}
	}
	key := "commissariat.patrouille_" + itoa(k) + "_" + itoa(s)
	if r := PriceRank(id); id != "" && r > 0 {
		g.Levels[key] = r
	} else {
		delete(g.Levels, key)
	}
}

// PatrolOf : la voiture qui protège ce lieu (0 : aucune). Il faut qu'elle soit conduite.
func (g *Game) PatrolOf(id string) int {
	for c := 1; c <= PolCars(); c++ {
		if !g.PolDriven(c) {
			continue
		}
		for s := 0; s < g.PolSlots(c); s++ {
			if g.PolPatrol(c, s) == id {
				return c
			}
		}
	}
	return 0
}

// Patrolled : ce lieu est-il protégé par une patrouille (les voleurs n'y viennent pas) ?
func (g *Game) Patrolled(id string) bool { return g.PatrolOf(id) > 0 }

// PolOnPatrol : la voiture n° k est-elle partie en patrouille (conduite, et un lieu choisi) ?
func (g *Game) PolOnPatrol(k int) bool {
	if !g.PolDriven(k) {
		return false
	}
	for s := 0; s < g.PolSlots(k); s++ {
		if g.PolPatrol(k, s) != "" {
			return true
		}
	}
	return false
}

// BuyDouble : les mécaniciens de la voiture n° k (points du primaire).
func (g *Game) BuyDouble(k int) bool {
	c := DoubleCost(k)
	if g.PolDouble(k) || !g.PolCarOwned(k) || g.Points("ouvrier") < c {
		return false
	}
	g.Levels["pts.ouvrier"] -= c
	g.Levels["commissariat.double_"+itoa(k)] = 1
	return true
}

// stepPolice : le commissariat s'ouvre avec le supermarché ; ses lieutenants errent sur le
// parking quand ils ne patrouillent pas.
func (p *Place) stepPolice(dt float64, active bool) {
	g := p.g
	if n := g.Levels[p.key("lieutenants")]; n > 0 { // (une partie d'avant : un lieutenant par voiture)
		for k := 1; k <= min(n, PolCars()); k++ {
			g.Levels[p.key("lieutenant_"+itoa(k))] = 1
		}
		delete(g.Levels, p.key("lieutenants"))
	}
	if g.HasChief() && g.Levels[p.key("voiture_1")] == 0 {
		g.Levels[p.key("voiture_1")] = 1 // (la première voiture est offerte avec le commissaire)
	}
	pol := p.Pol
	for len(pol.Cops) < PolCars() {
		pol.Cops = append(pol.Cops, nil)
	}
	for k := 1; k <= PolCars(); k++ { // (le lieutenant n° k : Cops[k-1])
		if pol.Cops[k-1] == nil && g.PolLieutenant(k) {
			c := &Cop{Pos: PolBay(k).C().Add(V{0, 200}), Face: V{0, 1}, Look: 700 + 53*k}
			c.to = c.Pos
			pol.Cops[k-1] = c
			g.emit(Event{Kind: EvHire, Pos: c.Pos, Place: p.ID})
		}
	}
	for i, c := range pol.Cops {
		if c == nil {
			continue
		}
		c.InCar = g.PolOnPatrol(i + 1)
		if c.InCar {
			c.Moving = false
			continue
		}
		if c.waitT > 0 {
			c.waitT -= dt
			c.Moving = false
			continue
		}
		d := c.to.Sub(c.Pos)
		if d.Len() < 6 { // une autre place du parking, puis une pause en sifflotant
			c.to = V{PolBay(1).X - 120 + p.rng.Float64()*(PolBay(PolCars()).X+PolBayW-PolBay(1).X+240), PolParkY + 60 + p.rng.Float64()*(PolParkH-120)}
			c.waitT = 2 + 4*p.rng.Float64()
			continue
		}
		step := 140 * dt
		c.Moving = true
		c.WalkT += dt
		c.Face = d.Norm()
		if d.Len() <= step {
			c.Pos = c.to
		} else {
			c.Pos = c.Pos.Add(c.Face.Mul(step))
		}
	}
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
}

// PolTutoSeen : le petit tutoriel du commissariat a-t-il déjà été proposé ?
func (g *Game) PolTutoSeen() bool { return g.Levels["commissariat.tuto"] > 0 }

// SetPolTutoSeen : il ne sera plus proposé.
func (g *Game) SetPolTutoSeen() { g.Levels["commissariat.tuto"] = 1 }

// openPolice : le commissariat s'ouvre (offert) en même temps que le supermarché.
func (g *Game) openPolice() {
	pol := g.Place("commissariat")
	if pol == nil || pol.Owned || !g.thievesActive() {
		return
	}
	pol.Owned = true
	g.emit(Event{Kind: EvLevel, Text: "Le commissariat ouvre ses portes (offert) ! Il lui faut un commissaire."})
}

// ---------------------------------------------------------------- vidéosurveillance, garde à vue

// CaptCost : points du lycée pour former le capitaine n° n (50, 100, 200, 400… : ×2 ; 3/12, demande :
// avec ×10, même un joueur de 146 heures s'arrêtait au 3e).
func CaptCost(n int) int { return 50 * int(math.Pow(2, float64(n-1))) }

// PolOfficeOwned : le bureau n° n est-il construit ?
func (g *Game) PolOfficeOwned(n int) bool { return g.Levels["commissariat.bureau_"+itoa(n)] > 0 }

// PolCaptain : le capitaine du bureau n° n est-il formé ?
func (g *Game) PolCaptain(n int) bool { return g.Levels["commissariat.capitaine_"+itoa(n)] > 0 }

// PolWatching : le capitaine n° n travaille-t-il (commissaire, bureau, capitaine) ?
func (g *Game) PolWatching(n int) bool { return g.HasChief() && g.PolOfficeOwned(n) && g.PolCaptain(n) }

// PolCamera : le lieu que surveille le capitaine n° n ("" : aucun).
func (g *Game) PolCamera(n int) string {
	r := g.Levels["commissariat.camera_"+itoa(n)]
	top := TopRow()
	if r < 1 || r > len(top) {
		return ""
	}
	return top[r-1]
}

// SetCamera : le capitaine n° n surveille ce lieu ("" : aucun). Un capitaine par lieu.
func (g *Game) SetCamera(n int, id string) {
	if id != "" && g.PatrolAssigned(id) > 0 {
		return // (un lieu confié à une voiture de police n'a pas besoin de capitaine)
	}
	if id != "" && g.UnderAttack(id) && g.PolCamera(n) != id {
		return // (pas de « triche » : seul le capitaine qui surveillait au début de l'attaque peut repérer les voleurs)
	}
	if id != "" {
		for c := 1; c <= PolOffices(); c++ {
			if g.PolCamera(c) == id {
				delete(g.Levels, "commissariat.camera_"+itoa(c))
			}
		}
	}
	if r := PriceRank(id); id != "" && r > 0 {
		g.Levels["commissariat.camera_"+itoa(n)] = r
	} else {
		delete(g.Levels, "commissariat.camera_"+itoa(n))
	}
}

// UnderAttack : des voleurs sont en train de dévaliser ce lieu (pas un incendie).
func (g *Game) UnderAttack(id string) bool {
	return g.Theft != nil && !g.Theft.Fire && !g.Theft.Epid && g.Theft.Place == id // (31/12 : une épidémie n'est pas une attaque)
}

// CameraOf : le capitaine qui surveille ce lieu (0 : aucun).
func (g *Game) CameraOf(id string) int {
	for n := 1; n <= PolOffices(); n++ {
		if g.PolWatching(n) && g.PolCamera(n) == id {
			return n
		}
	}
	return 0
}

// VideoMax : les points du primaire au plus dans un bureau (99 % de plus : 100 %).
const VideoMax = 990

// CatchChance : la chance que le capitaine n° n fasse arrêter les voleurs (1 %, +1 % tous les
// 10 points du primaire placés dans SON bureau, 100 % au plus).
func (g *Game) CatchChance(n int) float64 {
	return math.Min(1, 0.01+float64(g.Levels["commissariat.video_"+itoa(n)])/1000)
}

// BuyVideo : des techniciens pour le bureau n° n (pts points du primaire, par 10).
func (g *Game) BuyVideo(n, pts int) bool {
	key := "commissariat.video_" + itoa(n)
	pts = min(pts, VideoMax-g.Levels[key])
	if pts <= 0 || !g.PolOfficeOwned(n) || g.Points("ouvrier") < pts {
		return false
	}
	g.Levels["pts.ouvrier"] -= pts
	g.Levels[key] += pts
	return true
}

// PolCellsOwned : le nombre de cellules de garde à vue.
func (g *Game) PolCellsOwned() int {
	n := 0
	for c := 1; c <= PolCellN; c++ {
		if g.Levels["commissariat.cellule_"+itoa(c)] > 0 {
			n++
		}
	}
	return n
}

// Custody : un voleur en garde à vue (relâché au bout de 30 minutes de jeu), dans sa cellule.
// Il passe d'abord dans le bureau du commissaire, pour son interrogatoire (un seul à la fois) :
// le fourgon de la prison n'emmène que ceux qui ont été interrogés.
type Custody struct {
	N     int     // (toujours 1 ; les vieilles sauvegardes gardaient des groupes : séparés au chargement)
	Left  float64 // le temps avant qu'il soit relâché
	Cell  int     // sa cellule (0 : aucune de libre ; vieilles sauvegardes à 5 par cellule)
	Asked bool    // interrogé
	Ask   float64 // > 0 : son interrogatoire est en cours (le temps écoulé)
}

// CustodyTime : 30 minutes (demande ; 2 heures avant).
const CustodyTime = 30 * 60.0

// L'interrogatoire : il va au bureau du commissaire, parle, revient dans sa cellule.
const (
	InterroTalk  = 100.0 // secondes de « bla bla » (avec la marche : environ 2 minutes)
	InterroSpeed = 170.0 // sa vitesse de marche
)

// InCustody : le nombre de voleurs en garde à vue.
func (g *Game) InCustody() int {
	n := 0
	for _, c := range g.Custody {
		n += c.N
	}
	return n
}

// CustodyIn : le voleur de la cellule n (nil : elle est vide).
func (g *Game) CustodyIn(cell int) *Custody {
	for _, c := range g.Custody {
		if c.Cell == cell && c.N > 0 {
			return c
		}
	}
	return nil
}

// CustodyLeft : le temps qu'il reste à chaque voleur en garde à vue (les premiers arrêtés d'abord).
func (g *Game) CustodyLeft() []float64 {
	var out []float64
	for _, c := range g.Custody {
		for k := 0; k < c.N; k++ {
			out = append(out, c.Left)
		}
	}
	return out
}

// NextRelease : le temps avant la prochaine libération (0 : personne en garde à vue).
func (g *Game) NextRelease() float64 {
	m := 0.0
	for _, c := range g.Custody {
		if m == 0 || c.Left < m {
			m = c.Left
		}
	}
	return m
}

// CellRoom : les places libres en garde à vue.
func (g *Game) CellRoom() int { return max(0, g.PolCellsOwned()*PolCellCap-g.InCustody()) }

// freeCell : une cellule achetée et vide (0 : aucune).
func (g *Game) freeCell() int {
	for n := 1; n <= PolCellN; n++ {
		if g.Levels["commissariat.cellule_"+itoa(n)] > 0 && g.CustodyIn(n) == nil && !g.escortHolds(n) {
			return n
		}
	}
	return 0
}

// arrest : les voleurs repérés sont arrêtés à leur départ (s'il y a de la place en cellule).
func (g *Game) arrest(id string, n int, left float64) {
	at := V{}
	if p := g.Place(id); p != nil {
		at = p.Gate
	}
	k := min(n, g.CellRoom())
	if k <= 0 {
		g.emit(Event{Kind: EvLevel, Place: id, Pos: at, Text: "La vidéosurveillance a repéré les voleurs, mais il n'y a pas de place en garde à vue : ils restent libres."})
		g.hist(id, -1, tr.T("La vidéosurveillance a repéré les voleurs, mais il n'y a pas de place en garde à vue : ils restent libres."))
		return
	}
	for i := 0; i < k; i++ {
		g.Custody = append(g.Custody, &Custody{N: 1, Left: left, Cell: g.freeCell()})
	}
	g.Levels["commissariat.arrestations"] += k
	txt := tr.F("Grâce à la vidéosurveillance, {n} voleur(s) arrêté(s) en partant : garde à vue pendant 30 minutes.", "n", itoa(k))
	g.emit(Event{Kind: EvLevel, Place: id, Pos: at, Text: txt})
	g.hist(id, 1, txt)
}

// stepCustody : le temps de la garde à vue s'écoule ; au bout, les voleurs sont relâchés.
// Un par un, ceux qui ne l'ont pas été vont se faire interroger par le commissaire.
func (g *Game) stepCustody(dt float64) {
	keep := g.Custody[:0]
	for _, c := range g.Custody {
		if c.Left -= dt; c.Left > 0 || c.Ask > 0 { // (pas relâché au milieu de son interrogatoire)
			c.Left = math.Max(c.Left, 0.01)
			keep = append(keep, c)
		} else {
			txt := tr.F("Fin de la garde à vue : {n} voleur(s) relâché(s).", "n", itoa(c.N))
			g.emit(Event{Kind: EvLevel, Text: txt})
			g.hist("commissariat", 0, txt)
		}
	}
	g.Custody = keep
	for _, c := range g.Custody { // une cellule s'est libérée : celui qui n'en avait pas y entre
		if c.Cell == 0 {
			c.Cell = g.freeCell()
		}
	}
	// l'interrogatoire en cours ; sinon, le suivant (le premier arrêté), si le commissaire est là
	var cur *Custody
	for _, c := range g.Custody {
		if c.Ask > 0 {
			cur = c
			break
		}
	}
	if cur == nil && g.HasChief() {
		for _, c := range g.Custody {
			if !c.Asked && c.Cell > 0 {
				cur = c
				break
			}
		}
	}
	if cur == nil {
		return
	}
	cur.Ask += dt
	if cur.Ask >= InterroTime(cur.Cell) {
		cur.Ask, cur.Asked = 0, true
	}
}

// Interrogation : le voleur en cours d'interrogatoire (nil : aucun).
func (g *Game) Interrogation() *Custody {
	for _, c := range g.Custody {
		if c.Ask > 0 {
			return c
		}
	}
	return nil
}

// Interrogated : le nombre de voleurs interrogés, revenus dans leur cellule (le fourgon peut les prendre).
func (g *Game) Interrogated() int {
	n := 0
	for _, c := range g.Custody {
		if c.Asked && c.Ask == 0 {
			n += c.N
		}
	}
	return n
}

// CustodySpot : la place du voleur dans la cellule n (au fond, loin des barreaux).
func CustodySpot(n int) V {
	r := PolCell(n)
	if n > 5 {
		return V{r.C().X, r.Y + 230}
	}
	return V{r.C().X, r.Y + 150}
}

// InterroSeat : le fauteuil des visiteurs (à droite) devant le bureau du commissaire.
func InterroSeat() V {
	off := PolOffice()
	return V{off.C().X - 40 + 62, off.Y + 120 + 120 + 40}
}

// interroPath : de sa cellule au fauteuil, par le couloir et le hall.
func interroPath(n int) []V {
	sp, seat := CustodySpot(n), InterroSeat()
	cy := PolCorridorY() + PolCorH/2
	return []V{sp, {sp.X, cy}, {seat.X, cy}, seat}
}

func pathLen(ps []V) float64 {
	d := 0.0
	for i := 1; i < len(ps); i++ {
		d += ps[i].Sub(ps[i-1]).Len()
	}
	return d
}

// InterroTime : la durée de tout l'interrogatoire (l'aller, la minute de bla bla, le retour).
func InterroTime(n int) float64 { return 2*pathLen(interroPath(n))/InterroSpeed + InterroTalk }

// InterroPos : où est le voleur, t secondes après le début de son interrogatoire ; talking :
// assis devant le commissaire.
func InterroPos(n int, t float64) (pos, face V, moving, talking bool) {
	ps := interroPath(n)
	walk := pathLen(ps) / InterroSpeed
	d := 0.0
	switch {
	case t < walk:
		d = t * InterroSpeed
	case t < walk+InterroTalk:
		return ps[len(ps)-1], V{0, -1}, false, true
	default: // le retour : le même chemin, à l'envers
		d = pathLen(ps) - (t-walk-InterroTalk)*InterroSpeed
		if d <= 0 {
			return ps[0], V{0, 1}, false, false
		}
		rev := make([]V, len(ps))
		for i := range ps {
			rev[i] = ps[len(ps)-1-i]
		}
		ps, d = rev, pathLen(ps)-d
	}
	for i := 1; i < len(ps); i++ {
		seg := ps[i].Sub(ps[i-1])
		l := seg.Len()
		if d <= l && l > 0 {
			return ps[i-1].Add(seg.Mul(d / l)), seg.Mul(1 / l), true, false
		}
		d -= l
	}
	return ps[len(ps)-1], V{0, -1}, false, false
}

// L'escorte (7/12, demande : « là, c'est un peu abrupt ») : le fourgon de la prison s'arrête devant
// le commissariat ; un surveillant va chercher le voleur dans sa cellule, l'escorte jusqu'au fourgon,
// qui repart. Tout se compte depuis le départ du fourgon de la prison (PrisVanTrip ; le voyage,
// sinon, ne se voit pas). La cellule reste occupée jusqu'à ce que le voleur en sorte.
const (
	EscortDepart = 12.0  // le fourgon quitte la prison (dessiné là-bas)
	EscortDrive  = 7.0   // il arrive devant le commissariat (et repart)
	EscortOpen   = 3.0   // le surveillant ouvre la cellule
	EscortSpeed  = 190.0 // la marche du surveillant
)

// EscortVan : où le fourgon s'arrête, sur la route devant la porte.
func EscortVan() V { return V{PolDoor().X, RoadY + 60} }

// EscortPath : du fourgon à la cellule (par l'allée, la porte, le hall à droite de l'accueil, le couloir).
func EscortPath(n int) []V {
	d, sp := PolDoor(), CustodySpot(n)
	h := PolHall()
	cy := PolCorridorY() + PolCorH/2
	side := h.C().X + 230 // (entre le comptoir d'accueil et la plante)
	return []V{{d.X, RoadY - 10}, {d.X, d.Y}, {d.X, h.Y + h.H - 20}, {side, h.Y + h.H - 20}, {side, cy}, {sp.X, cy}, sp}
}

// EscortTimes : depuis le départ de la prison, l'arrivée du fourgon, le surveillant à la cellule,
// sa sortie avec le voleur, leur montée dans le fourgon, le fourgon reparti.
func EscortTimes(n int) (arrive, atCell, out, inVan, gone float64) {
	walk := pathLen(EscortPath(n)) / EscortSpeed
	arrive = EscortDepart + EscortDrive
	atCell = arrive + 1 + walk
	out = atCell + EscortOpen
	inVan = out + walk
	gone = inVan + 1 + EscortDrive
	return
}

// escortHolds : la cellule n attend-elle encore le surveillant (son voleur n'en est pas sorti) ?
func (g *Game) escortHolds(n int) bool {
	els, cells := g.Escorts()
	for i, c := range cells {
		if _, _, out, _, _ := EscortTimes(c); c == n && els[i] < out {
			return true
		}
	}
	return false
}

// EscortAt : le long du chemin (de la cellule au fourgon : d = 0 à la cellule), la position et la direction.
func EscortAt(n int, d float64) (pos, face V) {
	ps := EscortPath(n)
	for i := len(ps) - 1; i > 0; i-- {
		seg := ps[i-1].Sub(ps[i])
		l := seg.Len()
		if d <= l && l > 0 {
			return ps[i].Add(seg.Mul(d / l)), seg.Mul(1 / l)
		}
		d -= l
	}
	return ps[0], V{0, 1}
}

// GardeSave : la garde à vue, dans la sauvegarde.
type GardeSave struct {
	N         int
	Reste     float64
	Cellule   int     `json:",omitempty"`
	Interroge bool    `json:",omitempty"`
	Interro   float64 `json:",omitempty"`
}

func (g *Game) custodySave() []GardeSave {
	var out []GardeSave
	for _, c := range g.Custody {
		out = append(out, GardeSave{N: c.N, Reste: c.Left, Cellule: c.Cell, Interroge: c.Asked, Interro: c.Ask})
	}
	return out
}

// custodyRestore : la garde à vue reprend où elle en était (un voleur par cellule : les groupes
// des vieilles sauvegardes sont séparés ; ceux qui n'ont pas de cellule attendent qu'une se libère).
func (g *Game) custodyRestore(gs []GardeSave) {
	g.Custody = nil
	used := map[int]bool{}
	for _, c := range gs {
		if c.Reste <= 0 {
			continue
		}
		for k := 0; k < c.N; k++ {
			cu := &Custody{N: 1, Left: c.Reste}
			if k == 0 && c.Cellule > 0 && !used[c.Cellule] {
				cu.Cell, cu.Asked, cu.Ask = c.Cellule, c.Interroge, c.Interro
				used[c.Cellule] = true
			}
			g.Custody = append(g.Custody, cu)
		}
	}
	for _, c := range g.Custody {
		if c.Cell == 0 {
			c.Cell = g.freeCell()
		}
	}
}

// PatrolAssigned : la voiture à qui ce lieu est confié, même sans son lieutenant (0 : aucune).
func (g *Game) PatrolAssigned(id string) int {
	for k := 1; k <= PolCars(); k++ {
		for s := 0; s < g.PolSlots(k); s++ {
			if g.PolPatrol(k, s) == id {
				return k
			}
		}
	}
	return 0
}

// RankPrice : le prix d'achat du lieu n° r de la rangée du haut (son vrai prix s'il existe ;
// sinon celui que donnera la courbe des prix : prévu pour les lieux à venir).
func (g *Game) RankPrice(r int) float64 {
	if top := TopRow(); r >= 1 && r <= len(top) {
		if q := g.Place(top[r-1]); q != nil {
			return q.Price
		}
	}
	return PlacePrice(r)
}

// policePrices : les voitures, les bureaux et les cellules au prix réel des lieux de la carte
// (PlacePrice donne 0 avant le 4e lieu : le 1er bureau, au prix de la crèmerie, était gratuit).
func (g *Game) policePrices() {
	p := g.Place("commissariat")
	if p == nil {
		return
	}
	for _, u := range p.ups {
		var n int
		switch {
		case scanN(u.Key, "commissariat.voiture_", &n):
			u.Costs = []float64{g.RankPrice(4 * (n - 1))}
		case scanN(u.Key, "commissariat.bureau_", &n):
			u.Costs = []float64{g.RankPrice(survRank(n))}
		case scanN(u.Key, "commissariat.cellule_", &n):
			u.Costs = []float64{math.Round(g.RankPrice(survRank(n)) / 2)}
		}
	}
}

// scanN : « préfixe » suivi d'un nombre ?
func scanN(key, prefix string, n *int) bool {
	if len(key) <= len(prefix) || key[:len(prefix)] != prefix {
		return false
	}
	v := 0
	for _, c := range key[len(prefix):] {
		if c < '0' || c > '9' {
			return false
		}
		v = v*10 + int(c-'0')
	}
	*n = v
	return true
}
