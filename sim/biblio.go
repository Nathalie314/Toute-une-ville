package sim

import (
	"math"
	"math/rand"

	"ville/tr"
)

// LA BIBLIOTHÈQUE (rangée du bas de la carte, juste après l'école ; 27/12, demande). Elle s'ouvre, offerte,
// dès que le joueur gagne son premier point d'université. Rien n'y fonctionne sans son directeur
// (20 points d'université).
//
//   - Une seule grande salle d'écriture : 4 tables (achetées avec de l'argent), un livre en cours par table.
//   - Quatre étagères (argent), une par genre : il faut l'étagère d'un genre pour en écrire ; les livres finis
//     s'y rangent. Contes → points du primaire, romans → collège, sciences → lycée, histoire → université.
//   - Le joueur choisit le genre de chaque table. Le directeur écrit seul au temps de base (contes 4 h,
//     romans 8 h, sciences 16 h, histoire 32 h), à une seule table : la première qui n'a pas d'auteur (29/12,
//     demande : avant, il écrivait à toutes à la fois) ; chaque auteur ou autrice de la table (5 au plus) divise ce
//     temps par deux. Les auteurs coûtent des points d'université (10, 20, 30… ; 20 au plus) et s'assoient
//     à la première table qui a une place (les auteurs 6 à 10 à la deuxième…).
//   - Un livre fini, le suivant du même genre commence tout de suite (on change le genre au menu).
//   - Au guichet, on échange les livres rangés : un conte vaut 1 000 points du primaire, un roman 500 du
//     collège, un livre de sciences 200 du lycée, un livre d'histoire 100 de l'université.
//   - Comme les autres lieux du bas, il ne se passe rien quand le jeu est fermé.

// BibGenre : un genre de livres.
type BibGenre struct {
	ID, Name string
	Hours    float64 // temps d'écriture du directeur seul
	Pts      string  // le type de points d'école qu'il rapporte
	Gain     int     // combien de points par livre
	Col      uint32  // la couleur des reliures
	Shelf    string  // le nom de son étagère
}

// BibGenres : les quatre genres, du moins cher au plus cher.
var BibGenres = []BibGenre{
	{"contes", "Contes", 4, "ouvrier", 1000, 0xd9534f, "Étagère des contes"},
	{"romans", "Romans", 8, "marketing", 500, 0x2f7fc1, "Étagère des romans"},
	{"sciences", "Sciences", 16, "comptable", 200, 0x2e9e6a, "Étagère des sciences"},
	{"histoire", "Histoire", 32, "formation", 100, 0x8a5a2b, "Étagère d'histoire"},
}

const (
	BibTableN   = 4  // les tables d'écriture
	BibSeats    = 5  // auteurs par table (par livre)
	BibAuthorN  = 20 // auteurs en tout
	BibDirPts   = 20 // le directeur : 20 points d'université
	BibBldY     = 480.0
	BibDirW     = 640.0 // la direction (en haut à gauche) et le hall du guichet (dessous)
	BibDirH     = 380.0
	BibHallH    = 480.0
	BibTableW   = 520.0 // la place d'une table et de ses chaises
	BibTableH   = 400.0
	BibShelfW   = 900.0 // une étagère (vue de dessus : un long meuble)
	BibShelfH   = 110.0
	BibGap      = 60.0
	BibYardX    = 300.0
	BibParkY    = roadY + 240
	bibRoomPad  = 60.0
	bibShelfGap = 100.0
)

func bibTop() float64 { return BibBldY + 60 }

// bibReadW, bibReadH : la salle d'écriture (2 × 2 tables).
func bibReadW() float64 { return 2*BibTableW + 3*bibRoomPad }
func bibReadH() float64 { return 2*BibTableH + 3*bibRoomPad }

// bibShelfRoomW : la salle des étagères.
func bibShelfRoomW() float64 { return BibShelfW + 2*bibRoomPad }

// BibBldW, BibBldH : le bâtiment.
var BibBldW = 60 + BibDirW + BibGap + bibReadW() + BibGap + bibShelfRoomW() + 60
var BibBldH = 60 + bibReadH() + 60

// BibW : la largeur du lieu.
var BibW = math.Max(BibBldW+600, BibYardX+2150+400)

// BibBldX : le bord gauche du bâtiment.
var BibBldX = (BibW - BibBldW) / 2

// BibDir : le bureau du directeur (en haut à gauche).
func BibDir() Rect { return Rect{BibBldX + 60, bibTop(), BibDirW, BibDirH} }

// BibHall : le hall du guichet (sous la direction ; la porte d'entrée y donne).
func BibHall() Rect {
	d := BibDir()
	return Rect{d.X, d.Y + d.H + 20, d.W, bibReadH() - d.H - 20}
}

// BibRead : la salle d'écriture (au centre).
func BibRead() Rect {
	d := BibDir()
	return Rect{d.X + d.W + BibGap, bibTop(), bibReadW(), bibReadH()}
}

// BibTable : la place de la table n° n (1 à 4 : en haut à gauche, en haut à droite, en bas…).
func BibTable(n int) Rect {
	r := BibRead()
	c, l := (n-1)%2, (n-1)/2
	return Rect{r.X + bibRoomPad + float64(c)*(BibTableW+bibRoomPad), r.Y + bibRoomPad + float64(l)*(BibTableH+bibRoomPad), BibTableW, BibTableH}
}

// BibDesk : le plateau de la table n° n (au milieu de sa place).
func BibDesk(n int) Rect {
	t := BibTable(n)
	return Rect{t.C().X - 170, t.C().Y - 55, 340, 110}
}

// BibSeat : la chaise k (0 à 4) de la table n : deux en haut, deux en bas, une au bout (à droite) ;
// d : vers la table.
func BibSeat(n, k int) (s, d V) {
	b := BibDesk(n)
	switch k {
	case 0, 1:
		return V{b.X + 85 + float64(k)*170, b.Y - 34}, V{0, 1}
	case 2, 3:
		return V{b.X + 85 + float64(k-2)*170, b.Y + b.H + 34}, V{0, -1}
	}
	return V{b.X + b.W + 40, b.C().Y}, V{-1, 0}
}

// BibShelfRoom : la salle des étagères (à droite).
func BibShelfRoom() Rect {
	r := BibRead()
	return Rect{r.X + r.W + BibGap, bibTop(), bibShelfRoomW(), bibReadH()}
}

// BibShelf : l'étagère du genre g (0 à 3), de haut en bas.
func BibShelf(g int) Rect {
	r := BibShelfRoom()
	step := (r.H - 2*bibRoomPad - BibShelfH) / 3
	return Rect{r.X + bibRoomPad, r.Y + bibRoomPad + float64(g)*step, BibShelfW, BibShelfH}
}

// BibMenuZone : la case du guichet (le menu : les tables, l'échange des livres).
func BibMenuZone() Rect { h := BibHall(); return Rect{h.X + 60, h.Y + h.H - 190, 220, 150} }

// BibDoorX : la porte d'entrée (sous le hall).
func BibDoorX() float64 { return BibHall().C().X }

// ---------------------------------------------------------------- le lieu

// Biblio : ce qui vit à la bibliothèque (le reste est dans g.Levels : biblio.genre_n, biblio.prog_n,
// biblio.livres_<genre>, biblio.ecrits).
type Biblio struct {
	prog [BibTableN]float64 // l'avancement du livre de chaque table (0 à 1)
	init bool
}

func newBiblio(g *Game) *Place {
	W := BibW
	p := &Place{ID: "biblio", Name: "La bibliothèque", W: W, H: BibParkY + 520, Top: BibBldY - 150, g: g,
		rng: rand.New(rand.NewSource(401)), Rep: 3, Price: 0, SellMult: 1, MaxCust: 0}
	p.Bib = &Biblio{}
	p.Gate = V{BibDoorX(), roadY + 40}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 350, roadY + 40}
	p.Inside = BibHall().C()
	p.RestSpot = p.Inside
	k := p.key
	up := func(id, name string, cost float64, pts, desc string) {
		p.ups = append(p.ups, &Upgrade{Key: k(id), Name: name, Max: 1, Costs: []float64{cost}, Pts: pts,
			Desc: func(int) string { return desc }})
	}
	spot := func(id, label string, z Rect, done string) {
		p.Spots = append(p.Spots, &Spot{ID: id, Label: label, Zone: z, Done: func(int) string { return done }})
	}
	box := func(c V) Rect { return Rect{c.X - 70, c.Y - 65, 140, 130} }
	d := BibDir()
	up("directeur", "Directeur de la bibliothèque", BibDirPts, "formation", "Sans lui, la bibliothèque ne fonctionne pas. Il coûte 20 points d'université (l'école) ; seul, il écrit les livres au temps de base.")
	spot("directeur", "Directeur", Rect{d.X + d.W - 180, d.Y + d.H - 150, 140, 130}, "Le directeur est arrivé : la bibliothèque peut ouvrir !")
	for n := 1; n <= BibTableN; n++ {
		up("table_"+itoa(n), "Table d'écriture", niceRound(1e5*math.Pow(100, float64(n-1))), "", "Un livre de plus s'écrit en même temps (choisis son genre au guichet).")
		spot("table_"+itoa(n), "Table", box(BibTable(n).C()), tr.F("Table d'écriture n° {n} !", "n", itoa(n)))
	}
	for i, ge := range BibGenres {
		up("etagere_"+ge.ID, ge.Shelf, niceRound(5e4*math.Pow(10, float64(i))), "", tr.F("On peut écrire des livres de ce genre ; ils s'y rangent. Chacun s'échange au guichet contre {n} points d'école.", "n", itoa(ge.Gain)))
		spot("etagere_"+ge.ID, ge.Name, box(BibShelf(i).C()), tr.F("Étagère « {g} » !", "g", tr.T(ge.Name)))
	}
	for n := 1; n <= BibAuthorN; n++ {
		up("auteur_"+itoa(n), "Auteur ou autrice", float64(10*n), "formation", "Formé à l'université, il s'assoit à une table (5 par table) : chaque auteur divise par deux le temps d'écriture de son livre.")
		t := BibTable((n-1)/BibSeats + 1)
		spot("auteur_"+itoa(n), "Auteur", Rect{t.C().X - 70, t.Y + t.H - 135, 140, 130}, tr.F("Auteur n° {n} !", "n", itoa(n)))
	}
	p.setupYardH(BibYardX+650, BibParkY)
	return p
}

func (g *Game) bibLv(key string) int { return g.Levels["biblio."+key] }

// HasLibrarian : le directeur de la bibliothèque est-il là ?
func (g *Game) HasLibrarian() bool { return g.bibLv("directeur") > 0 }

// bibSpotOK : cette case peut-elle s'afficher ? (le directeur d'abord ; chaque table après la précédente ;
// chaque étagère après la précédente ; chaque auteur après le précédent, s'il a sa table)
func (p *Place) bibSpotOK(id string) bool {
	g := p.g
	if id == "directeur" {
		return true
	}
	if !g.HasLibrarian() {
		return false
	}
	var n int
	switch {
	case scanN(id, "table_", &n):
		return n == 1 || g.bibLv("table_"+itoa(n-1)) > 0
	case scanN(id, "auteur_", &n):
		return (n == 1 || g.bibLv("auteur_"+itoa(n-1)) > 0) && g.bibLv("table_"+itoa((n-1)/BibSeats+1)) > 0
	}
	for i, ge := range BibGenres {
		if id == "etagere_"+ge.ID {
			return i == 0 || g.bibLv("etagere_"+BibGenres[i-1].ID) > 0
		}
	}
	return true
}

// BibAuthors : les auteurs achetés.
func (g *Game) BibAuthors() int {
	n := 0
	for n < BibAuthorN && g.bibLv("auteur_"+itoa(n+1)) > 0 {
		n++
	}
	return n
}

// BibTableAuthors : les auteurs assis à la table n.
func (g *Game) BibTableAuthors(n int) int {
	return max(0, min(BibSeats, g.BibAuthors()-(n-1)*BibSeats))
}

// BibDirectorTable : la table où le directeur écrit seul, la première achetée sans auteur (0 : aucune).
func (g *Game) BibDirectorTable() int {
	if !g.HasLibrarian() {
		return 0
	}
	for n := 1; n <= BibTableN; n++ {
		if g.BibHasTable(n) && g.BibTableAuthors(n) == 0 {
			return n
		}
	}
	return 0
}

// BibWrites : quelqu'un écrit-il à la table n ? (ses auteurs, ou le directeur)
func (g *Game) BibWrites(n int) bool {
	return g.HasLibrarian() && g.BibHasTable(n) && (g.BibTableAuthors(n) > 0 || g.BibDirectorTable() == n)
}

// BibHasTable, BibHasShelf : achetées ?
func (g *Game) BibHasTable(n int) bool { return g.bibLv("table_"+itoa(n)) > 0 }
func (g *Game) BibHasShelf(i int) bool { return g.bibLv("etagere_"+BibGenres[i].ID) > 0 }

// BibGenreAt : le genre choisi pour la table n (-1 : aucun).
func (g *Game) BibGenreAt(n int) int { return g.bibLv("genre_"+itoa(n)) - 1 }

// BibTime : le temps d'écriture d'un livre du genre i avec a auteurs (secondes).
func BibTime(i, a int) float64 { return BibGenres[i].Hours * 3600 / math.Pow(2, float64(a)) }

// BibProgress : l'avancement du livre de la table n (0 à 1).
func (g *Game) BibProgress(n int) float64 {
	if p := g.Place("biblio"); p != nil && p.Bib != nil {
		p.bibLoad()
		return p.Bib.prog[n-1]
	}
	return 0
}

// BibLeft : le temps qu'il reste au livre de la table n (0 : rien en cours).
func (g *Game) BibLeft(n int) float64 {
	i := g.BibGenreAt(n)
	if i < 0 || !g.BibWrites(n) {
		return 0
	}
	return (1 - g.BibProgress(n)) * BibTime(i, g.BibTableAuthors(n))
}

// BibStock : les livres du genre i rangés sur leur étagère.
func (g *Game) BibStock(i int) int { return g.bibLv("livres_" + BibGenres[i].ID) }

// BibWritten : tous les livres écrits.
func (g *Game) BibWritten() int { return g.bibLv("ecrits") }

// SetBibGenre : le genre du livre de la table n (le livre en cours est abandonné si on change).
func (g *Game) SetBibGenre(n, i int) bool {
	p := g.Place("biblio")
	if p == nil || p.Bib == nil || !g.HasLibrarian() || !g.BibHasTable(n) || (i >= 0 && !g.BibHasShelf(i)) {
		return false
	}
	if g.BibGenreAt(n) == i {
		return true
	}
	p.bibLoad()
	g.Levels["biblio.genre_"+itoa(n)] = i + 1
	p.Bib.prog[n-1] = 0
	g.Levels["biblio.prog_"+itoa(n)] = 0
	return true
}

// BibExchange : échange k livres du genre i contre leurs points d'école (k < 0 : tous).
func (g *Game) BibExchange(i, k int) int {
	s := g.BibStock(i)
	if k < 0 || k > s {
		k = s
	}
	if k <= 0 {
		return 0
	}
	ge := BibGenres[i]
	g.Levels["biblio.livres_"+ge.ID] -= k
	g.Levels["pts."+ge.Pts] += k * ge.Gain
	g.Levels["biblio.echanges"] += k
	return k
}

// bibLoad : l'avancement, relu des niveaux (sauvegarde : en millionièmes).
func (p *Place) bibLoad() {
	if p.Bib.init {
		return
	}
	p.Bib.init = true
	for n := 1; n <= BibTableN; n++ {
		p.Bib.prog[n-1] = float64(p.g.Levels["biblio.prog_"+itoa(n)]) / 1e6
	}
}

// openBiblio : la bibliothèque s'ouvre (offerte) avec le premier point d'université.
func (g *Game) openBiblio() {
	p := g.Place("biblio")
	if p == nil || p.Owned || !g.univEarned() {
		return
	}
	p.Owned = true
	g.emit(Event{Kind: EvLevel, Text: "La bibliothèque ouvre ses portes (offerte) ! Il lui faut un directeur."})
}

// univEarned : le joueur a-t-il déjà gagné un point d'université ? (les parties d'avant le compteur :
// des points d'université en poche, ou dépensés sur un achat)
func (g *Game) univEarned() bool {
	if g.Levels["ecole.univ_gagnes"] > 0 || g.Points("formation") > 0 {
		return true
	}
	for _, q := range g.Places {
		for _, u := range q.ups {
			if u.Pts == "formation" && g.Levels[u.Key] > 0 {
				return true
			}
		}
	}
	return false
}

func (p *Place) stepBiblio(dt float64, active bool) {
	g := p.g
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
	if !g.HasLibrarian() {
		return
	}
	p.bibLoad()
	for n := 1; n <= BibTableN; n++ {
		i := g.BibGenreAt(n)
		if i < 0 || !g.BibWrites(n) || !g.BibHasShelf(i) {
			continue // (personne à la table : le livre attend)
		}
		pr := &p.Bib.prog[n-1]
		*pr += dt / BibTime(i, g.BibTableAuthors(n))
		for *pr >= 1 {
			*pr--
			ge := BibGenres[i]
			g.Levels["biblio.livres_"+ge.ID]++
			g.Levels["biblio.ecrits"]++
			txt := tr.F("Un livre de plus sur l'étagère « {g} » !", "g", tr.T(ge.Name))
			g.emit(Event{Kind: EvLevel, Place: p.ID, Pos: BibShelf(i).C(), Text: txt})
		}
		g.Levels["biblio.prog_"+itoa(n)] = int(*pr * 1e6)
	}
}
