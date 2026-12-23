package sim

import (
	"math"
	"testing"
)

// La bibliothèque : ouverte au premier point d'université, le directeur, une table, une étagère ;
// un conte en 4 h seul, en 2 h avec un auteur ; l'échange au guichet.
func TestBiblio(t *testing.T) {
	g := NewGame()
	p := g.Place("biblio")
	g.Step(1.0 / 30)
	if p.Owned {
		t.Fatal("ouverte trop tôt")
	}
	g.Levels["pts.formation"] = 1000
	g.Step(1.0 / 30)
	if !p.Owned {
		t.Fatal("pas ouverte avec un point d'université")
	}
	buy := func(id string) {
		t.Helper()
		g.Money = 1e15
		var u *Upgrade
		for _, x := range p.PlaceUpgrades() {
			if x.Key == p.key(id) {
				u = x
			}
		}
		if u == nil || !g.Buy(u) {
			t.Fatalf("achat impossible : %s", id)
		}
	}
	if p.bibSpotOK("table_1") {
		t.Fatal("table avant le directeur")
	}
	buy("directeur")
	if g.Points("formation") != 1000-BibDirPts {
		t.Fatal("le directeur coûte 20 points d'université")
	}
	buy("table_1")
	if g.SetBibGenre(1, 0) {
		t.Fatal("un genre sans son étagère")
	}
	buy("etagere_contes")
	if !g.SetBibGenre(1, 0) {
		t.Fatal("genre refusé")
	}
	for s := 0.0; s < 4*3600-1; s += 1 {
		p.stepBiblio(1, false)
	}
	if g.BibStock(0) != 0 {
		t.Fatal("conte fini trop tôt")
	}
	p.stepBiblio(2, false)
	if g.BibStock(0) != 1 {
		t.Fatalf("conte pas fini en 4 h : %d", g.BibStock(0))
	}
	buy("auteur_1")
	if g.Points("formation") != 1000-BibDirPts-10 || g.BibTableAuthors(1) != 1 {
		t.Fatal("auteur : 10 points, assis à la table 1")
	}
	if l := g.BibLeft(1); math.Abs(l-2*3600) > 2 {
		t.Fatalf("avec un auteur, 2 h : %v", l)
	}
	if p.bibSpotOK("auteur_6") || !p.bibSpotOK("auteur_2") {
		t.Fatal("ordre des auteurs")
	}
	// (29/12) le directeur n'écrit qu'à une table : la première sans auteur
	buy("table_2")
	buy("table_3")
	if g.BibDirectorTable() != 2 || !g.BibWrites(1) || !g.BibWrites(2) || g.BibWrites(3) {
		t.Fatalf("directeur à la table %d (attendu : 2), la 3 doit attendre", g.BibDirectorTable())
	}
	g.SetBibGenre(3, 0)
	p.stepBiblio(600, false)
	if g.BibProgress(3) != 0 || g.BibLeft(3) != 0 {
		t.Fatal("table sans auteur ni directeur : le livre doit attendre")
	}
	pts := g.Points("ouvrier")
	if g.BibExchange(0, -1) != 1 || g.Points("ouvrier") != pts+1000 || g.BibStock(0) != 0 {
		t.Fatal("échange d'un conte : 1 000 points du primaire")
	}
}
