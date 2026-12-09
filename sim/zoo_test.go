package sim

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestZooEnclos : un enclos acheté arrive avec un couple et une auge pleine ; les soigneurs vont
// chercher le foin à l'entrepôt et remplissent les auges ; les animaux mangent, grandissent,
// font des bébés ; sans nourriture, ils perdent de la vie.
func TestZooEnclos(t *testing.T) {
	g := NewGame()
	p := g.Place("zoo")
	p.Owned = true
	e := p.Zoo.Encs[0]
	if e.K.ID != "savane" {
		t.Fatalf("premier enclos : %s", e.K.ID)
	}
	p.complete(p.unlock("enclos_savane"))
	g.Step(1.0 / 30)
	if len(e.Animals) != 2 || e.Animals[0].Male == e.Animals[1].Male {
		t.Fatalf("le couple offert : %d animaux", len(e.Animals))
	}
	if e.Troughs[0].Food != ZooTroughCap {
		t.Fatal("la première auge n'est pas pleine")
	}
	// le camion de la ferme accepte le foin, pas les sardines (pas encore de bassin)
	if !p.zooNeeds(Foin) || p.zooNeeds(Sardine) || p.zooNeeds(Boeuf) {
		t.Fatal("ce que le zoo prend en camion")
	}
	// une carcasse livrée : 50 morceaux sur la palette de viande (pas de palette de carcasses)
	if pal := p.pallet(Boeuf); pal == nil || pal.ID != "pal_viande" || DockMultFor(p, Boeuf) != ZooMeatPerC || p.Station("pal_boeuf") != nil {
		t.Fatal("au zoo, la carcasse devient 50 morceaux de viande")
	}
	// un animal acheté : le sexe qui manque ; son prix monte
	before := p.zooSpecRaw(0)
	g.Levels[p.key("animal_zebre")] = 1
	g.Step(1.0 / 30)
	if p.ZooCount(0) != 3 || p.zooSpecRaw(0) <= before {
		t.Fatalf("zèbres : %d, prix %v → %v", p.ZooCount(0), before, p.zooSpecRaw(0))
	}
	// la règle des sexes : une petite femelle seule, dernier achat mâle → le suivant est un mâle
	e.Animals = nil
	p.zooSpawn(e, 1, true, ZooGrowN).Life = 0 // (un mâle, mort aussitôt : le dernier acheté)
	e.Animals = e.Animals[:0]
	p.zooSpawn(e, 1, false, 0)
	if !p.zooNextMale(1) {
		t.Fatal("une femelle seule : il faut un mâle")
	}
	e.Animals = nil
	// un couple de zèbres affamés, 3 auges, 2 soigneurs, du foin à l'entrepôt
	a := p.zooSpawn(e, 0, true, ZooGrowN)
	b := p.zooSpawn(e, 0, false, ZooGrowN)
	a.Joy, b.Joy = ZooJoyN-2, ZooJoyN-2
	g.Levels[p.key("auges_savane")] = 2
	g.Levels[p.key("soigneurs_savane")] = 2
	for _, tr := range e.Troughs {
		tr.Food = 0
	}
	p.Station("pal_foin").Pile = 150
	for i := 0; i < 30*60*6; i++ {
		g.Step(1.0 / 30)
	}
	if len(e.Keepers) != 2 {
		t.Fatalf("%d soigneurs", len(e.Keepers))
	}
	full := 0
	for _, tr := range e.Troughs[:3] {
		full += tr.Food
	}
	if full == 0 || p.Station("pal_foin").Pile >= 150 {
		t.Fatalf("les soigneurs n'ont rien apporté (auges : %d, palette : %d)", full, p.Station("pal_foin").Pile)
	}
	if e.Born == 0 || p.ZooCount(0) < 3 {
		t.Fatalf("pas de bébé (jauges %d et %d)", a.Joy, b.Joy)
	}
	// le bébé grandit en mangeant
	var baby *ZooAnimal
	for _, x := range e.Animals {
		if !x.Adult() {
			baby = x
		}
	}
	if baby == nil {
		t.Fatal("le bébé a déjà grandi ?")
	}
	for i := 0; i < 30*60*12; i++ {
		g.Step(1.0 / 30)
	}
	if !baby.Adult() {
		t.Fatalf("le bébé n'a mangé que %d fois en 12 minutes", baby.Grow)
	}
	// plus rien : les animaux perdent 5 minutes de vie à chaque repas manqué
	p.Station("pal_foin").Pile = 0
	for _, tr := range e.Troughs {
		tr.Food = 0
	}
	for _, kp := range e.Keepers {
		kp.Load, kp.Hand = 0, 0
	}
	life := a.Life
	for i := 0; i < 30*60*3; i++ {
		g.Step(1.0 / 30)
	}
	if lost := life - a.Life; lost < 180+2*ZooStarve {
		t.Fatalf("sans nourriture, il n'a perdu que %.0f s de vie en 3 minutes", lost)
	}
	// sauvegarde : les animaux et les auges reviennent
	e.Troughs[1].Food = 7
	b2, _ := json.Marshal(g.Snapshot(0))
	var s Save
	if err := json.Unmarshal(b2, &s); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame()
	g2.Restore(&s, 0)
	p2 := g2.Place("zoo")
	n := len(e.Animals)
	g2.Step(1.0 / 30)
	if got := len(p2.Zoo.Encs[0].Animals); got != n {
		t.Fatalf("après la sauvegarde : %d animaux au lieu de %d", got, n)
	}
	if p2.Zoo.Encs[0].Troughs[1].Food != 7 {
		t.Fatal("les auges ne sont pas revenues")
	}
}

// TestZooRoute : le chemin par les allées relie chaque enclos à l'entrepôt.
func TestZooRoute(t *testing.T) {
	for _, ek := range ZooEncs {
		from := ZooParkAt(ek, 3)
		r := zooRoute(from, V{ZooStoreX + 500, ZooLoadY - 60})
		if len(r) < 2 {
			t.Fatalf("%s : pas de chemin", ek.ID)
		}
		// le chemin ne traverse aucun enclos
		prev := from
		for _, q := range r {
			for k := 0; k <= 20; k++ {
				m := prev.Add(q.Sub(prev).Mul(float64(k) / 20))
				for _, o := range ZooEncs {
					if o.R.Grow(-5).Has(m) {
						t.Fatalf("%s : le chemin traverse l'enclos %s en %v", ek.ID, o.ID, m)
					}
				}
			}
			prev = q
		}
	}
}

// TestZooVisiteurs : des visiteurs arrivent en voiture, paient l'entrée, vont voir les animaux,
// mangent à un stand (assis s'il y a une table), puis repartent quand ils ont tout vu.
func TestZooVisiteurs(t *testing.T) {
	g := NewGame()
	p := g.Place("zoo")
	p.Owned = true
	g.Money = 0
	p.complete(p.unlock("enclos_savane"))
	g.Levels[p.key("animal_zebre")] = 6
	g.Levels[p.key("animal_antilope")] = 8
	g.Levels[p.key("caissiere1")] = 1
	g.Levels[p.key("parking")] = 5
	pain := p.unlock("zstand_" + itoa(int(Pain)))
	p.complete(pain)
	g.Levels[p.key("employe_"+itoa(int(Pain)))] = 1
	g.Levels[p.key("tables_0")] = 1
	p.Station("zpal_" + itoa(int(Pain))).Pile = 100
	if !p.zooNeeds(Pain) || p.zooNeeds(PainMie) {
		t.Fatal("le camion de la boulangerie : le pain du stand ouvert seulement")
	}
	z := p.Zoo
	maxIn, ate, sat := 0, 0, 0
	for i := 0; i < 30*60*10; i++ {
		g.Step(1.0 / 30)
		in := 0
		for _, v := range z.Visitors {
			if v.State >= vzWalk {
				in++
			}
			if v.State == vzEat {
				if v.Zoo.Standing {
					ate++
				} else {
					sat++
				}
			}
		}
		maxIn = max(maxIn, in)
	}
	if maxIn == 0 || g.Money <= 0 {
		t.Fatalf("personne n'est entré (argent %.0f)", g.Money)
	}
	if z.Sales == 0 || sat == 0 {
		t.Fatalf("personne n'a mangé assis (ventes %d, debout %d, assis %d)", z.Sales, ate, sat)
	}
	if p.Served == 0 {
		t.Fatal("personne n'est reparti")
	}
	if len(z.Visitors) > p.ZooTarget()+4 {
		t.Fatalf("%d visiteurs pour %d animaux", len(z.Visitors), p.ZooTarget())
	}
	// sauvegarde : les visiteurs en visite reviennent
	b, _ := json.Marshal(g.Snapshot(0))
	var s Save
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame()
	g2.Restore(&s, 0)
	n := 0
	for _, v := range z.Visitors {
		if v.State >= vzWalk {
			n++
		}
	}
	if got := len(g2.Place("zoo").Zoo.Visitors); got != n {
		t.Fatalf("après la sauvegarde : %d visiteurs au lieu de %d", got, n)
	}
}

// Étape 3 : stand d'un coin (on mange en marchant), bâtiment unique (+10 visiteurs, on y entre),
// commandes du zoo (livrée : un autocar ; ratée : le stand fermé 5 min).
func TestZooEtape3(t *testing.T) {
	g := NewGame()
	p := g.Place("zoo")
	p.Owned = true
	g.Money = 0
	p.complete(p.unlock("enclos_savane"))
	g.Levels[p.key("animal_zebre")] = 6
	g.Levels[p.key("animal_antilope")] = 8
	g.Levels[p.key("caissiere1")] = 1
	g.Levels[p.key("parking")] = 5
	if !p.Visible(p.unlock("zb_otaries")) || !p.Visible(p.unlock("zcoin_glaces")) {
		t.Fatal("au zoo, tout s'achète dans l'ordre qu'on veut")
	}
	before := p.ZooTarget()
	p.complete(p.unlock("zb_grotte"))
	if p.ZooTarget() != before+ZooBuildVisitors {
		t.Fatalf("bâtiment unique : %d visiteurs voulus au lieu de %d", p.ZooTarget(), before+ZooBuildVisitors)
	}
	p.complete(p.unlock("zcoin_crepes"))
	p.complete(p.unlock("zcoin_glaces"))
	z := p.Zoo
	snack, inside := 0, 0
	for i := 0; i < 30*60*8; i++ {
		g.Step(1.0 / 30)
		for _, v := range z.Visitors {
			if v.Zoo.Snack > 0 {
				snack++
			}
			if v.Zoo.Inside {
				inside++
			}
		}
	}
	if snack == 0 || g.Levels[p.key("ventes_coins")] == 0 {
		t.Fatal("personne n'a mangé au stand d'un coin")
	}
	if inside == 0 || g.Levels[p.key("visites_uniques")] == 0 {
		t.Fatal("personne n'est entré dans le bâtiment unique")
	}
	// une commande du zoo : à la crêperie (le stand de crêpes), livrée en express : deux autocars
	g.Place("creperie").Owned = true
	o := g.zooOrderAt("creperie")
	if o == nil || o.Lines[0].It != CrepeNature || o.Lines[0].N != 50 {
		t.Fatalf("commande du zoo à la crêperie : %+v", o)
	}
	o.Gift = giftOf(o.Who)
	buses := z.Buses
	g.giveGift(o, true)
	if z.Buses != buses+2 {
		t.Fatalf("livraison express : %d autocars au lieu de 2", z.Buses-buses)
	}
	// ratée : le stand de crêpes ferme 5 minutes
	g.zooFail(o)
	if z.Corners[0].Open() || !z.Corners[2].Open() {
		t.Fatal("commande ratée : seul le stand de crêpes ferme")
	}
	for i := 0; i < 30*int(ZooCornerClose+2); i++ {
		g.Step(1.0 / 30)
	}
	if !z.Corners[0].Open() {
		t.Fatal("le stand de crêpes rouvre après 5 minutes")
	}
	// la nourriture des animaux : le foin à la ferme
	found := false
	for k := 0; k < 50 && !found; k++ {
		if o := g.zooOrderAt("ferme"); o != nil && o.Lines[0].It == Foin {
			found = true
		}
	}
	if !found {
		t.Fatal("le zoo commande du foin à la ferme")
	}
	// les points d'école
	n := 0
	for _, k := range p.PointKinds() {
		if strings.HasPrefix(k.Key, "pts_faim_") {
			n++
			if k.Max != 90 {
				t.Fatal("faim apaisée : 90 points au plus")
			}
		}
	}
	if n != len(ZooEncs) {
		t.Fatalf("%d « faim apaisée » pour %d enclos", n, len(ZooEncs))
	}
}

// TestZooAchats : 6 animaux achetés au plus par espèce (les suivants naissent) ; des durées de vie
// différentes ; les nouvelles de l'enclos, les petits et l'origine survivent à la sauvegarde.
func TestZooAchats(t *testing.T) {
	g := NewGame()
	p := g.Place("zoo")
	p.Owned = true
	e := p.Zoo.Encs[0]
	p.complete(p.unlock("enclos_savane"))
	g.Step(1.0 / 30) // (le couple offert : 2 zèbres)
	var sp *Spot
	for _, s := range p.Spots {
		if s.ID == "animal_zebre" {
			sp = s
		}
	}
	for i := 0; i < 10; i++ {
		u := p.SpotUpgrade(sp)
		if g.Levels[u.Key] >= u.Max {
			break
		}
		g.Levels[u.Key]++
		g.Step(1.0 / 30)
	}
	if p.ZooCount(0) != ZooBuyMax {
		t.Fatalf("zèbres achetés : %d (au plus %d)", p.ZooCount(0), ZooBuyMax)
	}
	spans := map[float64]bool{}
	for _, a := range e.Animals {
		spans[a.Span] = true
		if a.Span < ZooLife-ZooLifeVar || a.Span > ZooLife+ZooLifeVar || a.Life > a.Span {
			t.Fatalf("durée de vie %v", a.Span)
		}
	}
	if len(spans) < 3 {
		t.Fatal("les durées de vie devraient varier")
	}
	if len(e.News) != ZooBuyMax || e.News[0].K != ZooNewsBought || e.News[len(e.News)-1].K != ZooNewsGift {
		t.Fatalf("nouvelles : %+v", e.News)
	}
	// un couple aux jauges pleines, côte à côte : un bébé, né au zoo ; ses parents ont un petit
	a, b := e.Animals[0], e.Animals[1]
	a.Joy, b.Joy = ZooJoyN, ZooJoyN
	a.State, b.State = zaToMate, zaToMate
	b.Pos = a.Pos
	p.zooMate(e)
	if p.ZooCount(0) != ZooBuyMax+1 || !e.Animals[len(e.Animals)-1].Native || a.Kids != 1 || b.Kids != 1 || e.News[0].K != ZooNewsBorn {
		t.Fatal("la naissance")
	}
	// le vétérinaire (points d'université de l'enclos) : 90 points, 5 repas suffisent
	if zooJoyNeedAt(0) != ZooJoyN || zooJoyNeedAt(90) != 5 || zooJoyNeedAt(500) != 5 {
		t.Fatalf("vétérinaire : %d, %d, %d repas", zooJoyNeedAt(0), zooJoyNeedAt(90), zooJoyNeedAt(500))
	}
	g.Levels[p.key("pts_veto_"+e.K.ID)] = 90
	a.Joy, b.Joy = 4, 5
	a.State, b.State = zaToMate, zaToMate
	p.zooMate(e)
	if p.ZooCount(0) != ZooBuyMax+1 {
		t.Fatal("4 repas : pas encore de petit")
	}
	a.Joy = 5
	p.zooMate(e)
	if p.ZooCount(0) != ZooBuyMax+2 {
		t.Fatal("vétérinaire : 5 repas devraient suffire")
	}
	g.Levels[p.key("pts_veto_"+e.K.ID)] = 0
	// une mort de faim
	c := e.Animals[2]
	c.Life = 1
	for _, tr := range e.Troughs {
		tr.Food = 0
	}
	p.zooHungry(e, c)
	g.Step(1.0 / 30)
	if e.News[0].K != ZooNewsHunger {
		t.Fatalf("mort de faim : %+v", e.News[0])
	}
	// la sauvegarde
	js, _ := json.Marshal(g.Snapshot(0))
	var s Save
	if err := json.Unmarshal(js, &s); err != nil {
		t.Fatal(err)
	}
	g2 := NewGame()
	g2.Restore(&s, 0)
	e2 := g2.Place("zoo").Zoo.Encs[0]
	if len(e2.News) != len(e.News) || e2.News[0].K != ZooNewsHunger {
		t.Fatal("les nouvelles ne sont pas sauvegardées")
	}
	kids, native := 0, 0
	for _, x := range e2.Animals {
		kids += x.Kids
		if x.Native {
			native++
		}
		if x.Span < x.Life || x.Span < ZooLife-ZooLifeVar {
			t.Fatalf("durée de vie restaurée %v", x.Span)
		}
	}
	if kids != 4 || native != 2 { // (deux naissances : la première, puis celle du vétérinaire)
		t.Fatalf("petits %d, nés au zoo %d", kids, native)
	}
}

// TestZooSexes : les bébés naissent du sexe qui manque (une femelle et cinq mâles : une femelle).
func TestZooSexes(t *testing.T) {
	g := NewGame()
	p := g.Place("zoo")
	p.Owned = true
	e := p.Zoo.Encs[0]
	p.complete(p.unlock("enclos_savane"))
	g.Step(1.0 / 30)
	e.Animals = nil
	for i := 0; i < 5; i++ {
		p.zooSpawn(e, 0, true, ZooGrowN)
	}
	f := p.zooSpawn(e, 0, false, ZooGrowN)
	a := e.Animals[0]
	a.Joy, f.Joy = ZooJoyN, ZooJoyN
	a.State = zaToMate
	f.Pos = a.Pos
	p.zooMate(e)
	if m, fe, _ := p.zooSexes(0); m != 5 || fe != 2 {
		t.Fatalf("le bébé : %d mâles, %d femelles", m, fe)
	}
}
