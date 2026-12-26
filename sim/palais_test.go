package sim

import (
	"strings"
	"testing"
)

// TestPalais : tout acheté, palettes pleines : les confiseurs font tourner les machines (la
// pectine va aux chaudrons des pâtes de fruits), garnissent les vitrines, et les clients viennent
// en voiture, prennent un caddie, remplissent leur liste (comme au supermarché) et le rendent.
// (13/12 : avec ces longues listes, la fabrication limite le palais ; à ce niveau, l'école tourne à plein
// régime : les machines ont 100 points de vitesse.)
func TestPalais(t *testing.T) {
	g := NewGame()
	p := g.Place("palais")
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, u := range p.ups {
		g.Levels[u.Key] = u.Max
	}
	for _, k := range p.pointKinds() {
		if strings.HasSuffix(k.Key, "_vit") {
			g.Levels[p.key(k.Key)] = 100
		}
	}
	g.Cur = g.Place("ferme")
	fill := func() {
		for _, s := range p.Stations {
			if s.Kind == Pallet {
				s.Pile = s.PileMax
			}
		}
	}
	m0 := g.Money
	maxCarts, maxIn := 0, 0
	queued, maxQ := 0, 0
	made := map[Item]int{}
	for i := 0; i < 30*1800; i++ {
		if i%300 == 0 {
			fill()
		}
		g.Step(1.0 / 30)
		maxCarts = max(maxCarts, p.CartsTotal()-p.CartsFree())
		maxIn = max(maxIn, len(p.Customers))
		q := 0
		for _, c := range p.Customers {
			if c.State == cQueue {
				q++
			}
		}
		queued += q
		maxQ = max(maxQ, q)
		if p.CartsFree() < 0 {
			t.Fatal("caddies négatifs")
		}
	}
	for _, s := range p.Stations {
		if s.Kind == Shelf {
			made[s.Item] += s.Stock
		}
	}
	empty := 0
	for _, it := range PalaisSold { // (jamais fabriqué : ni en vitrine, ni vendu)
		if made[it] == 0 && g.Stats.Made[Items[it].Name] == 0 {
			empty++
		}
	}
	t.Logf("30 min : %d servis, %.3g €/s, %d clients au plus, %d caddies pris au plus, %d produits jamais fabriqués, %d confiseurs",
		p.Served, (g.Money-m0)/1800, maxIn, maxCarts, empty, len(p.Workers))
	t.Logf("caisses : %.1f clients vers ou dans les files en moyenne, %d au plus", float64(queued)/(30*1800), maxQ)
	if p.Served < 50 || maxCarts == 0 || maxCarts > p.CartsTotal() {
		t.Fatalf("servis %d, caddies %d / %d", p.Served, maxCarts, p.CartsTotal())
	}
	if pf := p.Station("pf_coco"); pf == nil || !pf.Built {
		t.Fatal("pas de chaudron de pâtes de fruits à la noix de coco")
	}
	pf := 0 // (25/12 : les pâtes de fruits valent toutes le même prix, celui de leur temps de fabrication ; la noix de
	// coco, rare ici, part d'abord aux confitures, plus chères : on regarde toutes les pâtes de fruits)
	for _, it := range []Item{PFPomme, PFPoire, PFFraise, PFCerise, PFAbricot, PFCoco} {
		pf += g.Stats.Made[Items[it].Name] + made[it]
	}
	if pf == 0 {
		t.Fatal("la pectine n'arrive pas aux chaudrons")
	}
	if empty > len(PalaisSold)/3 {
		t.Fatalf("%d produits jamais fabriqués sur %d", empty, len(PalaisSold))
	}
}

// TestPalaisEtape3 : commandes (particuliers, fête de l'école, commissariat, caserne, prison, parc),
// incendies (toutes les machines), points du primaire par espace, badges.
func TestPalaisEtape3(t *testing.T) {
	g := NewGame()
	p := g.Place("palais")
	p.Owned = true
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	if !p.hasOrders() {
		t.Fatal("pas de caisse des commandes")
	}
	if o := g.shopOrder("palais"); o == nil || o.At != "palais" {
		t.Fatal("pas de commande de particulier")
	}
	sc := g.Place("ecole")
	sc.Owned = true
	g.Levels[sc.key("secretaire")] = 1
	if o := g.schoolOrder("palais"); o == nil || o.Who != WhoFete || giftOf(o.Who) != "ecole" || o.Lines[0].It != TabNoir {
		t.Fatalf("fête de l'école : %+v", o)
	}
	if g.HotZones("palais") < 50 {
		t.Fatalf("zones chaudes : %d", g.HotZones("palais"))
	}
	// points du primaire : chaque espace les siens
	keys := map[string]bool{}
	for _, k := range p.PointKinds() {
		keys[k.Key] = true
	}
	for _, z := range palaisZones {
		if !keys["pts_"+z.ID+"_vit"] || !keys["pts_"+z.ID+"_rent"] {
			t.Fatalf("points de %s absents", z.ID)
		}
	}
	conf, choc := p.Station("conf_fraise"), p.Station("tab_noir")
	g.Levels[p.key("pts_confitures_vit")] = 10
	g.Levels[p.key("pts_confitures_rent")] = 100
	if f, r := p.speedOf(conf); f < 1.29 || r <= 0 {
		t.Fatalf("confitures : vitesse %v, rentabilité %v", f, r)
	}
	if f, r := p.speedOf(choc); f != 1 || r != 0 {
		t.Fatalf("chocolats (sans points) : vitesse %v, rentabilité %v", f, r)
	}
	// la pectine : ses propres points (pas ceux des pâtes de fruits)
	pec, pf := p.Station("pectine"), p.Station("pf_pomme")
	g.Levels[p.key("pts_pectine_vit")] = 10
	g.Levels[p.key("pts_pectine_rent")] = 100
	if f, r := p.speedOf(pec); f < 1.29 || r <= 0 || !keys["pts_pectine_vit"] || !keys["pts_pectine_rent"] {
		t.Fatalf("pectine : vitesse %v, rentabilité %v", f, r)
	}
	if f, r := p.speedOf(pf); f != 1 || r != 0 {
		t.Fatalf("pâtes de fruits (sans points) : vitesse %v, rentabilité %v", f, r)
	}
	g.Levels[p.key("pts_pectine_vit")], g.Levels[p.key("pts_pectine_rent")] = 0, 0
	g.Levels[p.key("pts_pates_vit")], g.Levels[p.key("pts_pates_rent")] = 10, 100
	if f, r := p.speedOf(pec); f != 1 || r != 0 { // (les points des pâtes de fruits ne s'y appliquent pas)
		t.Fatalf("pectine avec les points des pâtes de fruits : vitesse %v, rentabilité %v", f, r)
	}
	if f, r := p.speedOf(pf); f < 1.29 || r <= 0 {
		t.Fatalf("pâtes de fruits : vitesse %v, rentabilité %v", f, r)
	}
	// badges
	n := 0
	for _, b := range Badges {
		if b.Place == "palais" {
			n++
		}
	}
	if n < 9 {
		t.Fatalf("%d badges du palais", n)
	}
}
