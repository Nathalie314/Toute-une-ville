package sim

import (
	"encoding/json"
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
