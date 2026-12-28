package sim

import "testing"

// TestMode (19/12) : une Maison de la Mode toute équipée tanne ses peaux, coud, et des clients achètent dans les
// quatre maisons ; chaque machine a fait quelque chose ; le tapis roule ; des clients essaient (cabines, miroirs).
func TestMode(t *testing.T) {
	g := NewGame()
	p := g.Place("mode")
	if p == nil || PriceRank("mode") != PriceRank("filature")+1 {
		t.Fatal("la Mode vient juste après la filature")
	}
	g.ModeShowcase(1)
	g.Cur = p
	roule, essai := 0, 0
	served := make([]int, len(ModeMaisons))
	m0 := g.Money
	for i := 0; i < 30*1200; i++ { // (28/12/2026 : 20 min ; la tannerie du veau, à 2 ingrédients, est un peu plus lente avec la règle des temps : les gants et le sac, les derniers servis, attendaient leur cuir)
		if i%300 == 0 { // (les palettes venues d'ailleurs restent pleines : les camions, c'est TestModeCamions)
			for _, s := range p.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		g.Step(1.0 / 30)
		if len(p.Tap.Items) > 0 {
			roule++
		}
		for _, c := range p.Customers {
			if p.ModeTrying(c) >= 0 {
				essai++
			}
		}
	}
	_ = served
	if roule == 0 {
		t.Error("rien n'a roulé sur le tapis")
	}
	if essai == 0 {
		t.Error("personne n'essaie")
	}
	made := 0
	for m, md := range ModeMaisons {
		for k := range md.Prods {
			made += g.Stats.Made[Items[ModeProdItem(m, k)].Name]
		}
	}
	t.Logf("produits faits : %d, clients servis : %d, gagné %.3g/s", made, p.Served, (g.Money-m0)/900)
	if made < 200 || p.Served < 20 {
		t.Fatalf("la Mode ne tourne pas : %d produits, %d clients", made, p.Served)
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && g.Stats.Made[Items[s.Item].Name] == 0 {
			t.Errorf("« %s » n'a rien fait", s.Name)
		}
	}
}

// modeOpen : une Mode achetée, tout débloqué, sans employés (rien ne se consomme : on ne teste que le transport).
func modeOpen(g *Game) *Place {
	g.ModeShowcase(2)
	p := g.Place("mode")
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	return p
}

// TestModeCamions (19/12) : les peaux de la ferme d'élevage (la deuxième sortie des abattoirs), le latex des hévéas
// de la ferme exotique, le sel du port, les tissus, les pelotes et les fils de la filature arrivent sur les palettes
// de la Mode.
func TestModeCamions(t *testing.T) {
	g := NewGame()
	p := modeOpen(g)
	for _, id := range []string{"ferme", "elevage", "exotique", "port"} {
		g.Showcase(id)
	}
	g.FilShowcase(1)
	el := g.Place("elevage")
	for _, u := range el.Unlocks { // (le grenier à foin de ma ferme n'y est pas : on force)
		el.complete(u)
	}
	type src struct {
		pl string
		it Item
	}
	var srcs []src
	for _, it := range []Item{PeauVache, PeauVeau, PeauMouton} {
		srcs = append(srcs, src{"elevage", it})
	}
	srcs = append(srcs, src{"exotique", Latex}, src{"port", Sel}, src{"port", Perle})
	for _, it := range ModeFromFil {
		srcs = append(srcs, src{"filature", it})
	}
	for _, c := range srcs {
		q := g.Place(c.pl)
		found := false
		for _, s := range q.Stations {
			if s.Kind == Shelf && s.Item == c.it && (s.NoSale || c.pl == "port") {
				found = true
				if !s.Built {
					t.Fatalf("%s : « %s » n'est pas construite", c.pl, s.Name)
				}
			}
		}
		if !found {
			t.Fatalf("%s : pas de réserve pour %s", c.pl, Items[c.it].Name)
		}
		g.Levels[q.key(droneKey(c.it))] = 1
	}
	// les abattoirs donnent bien une peau à chaque bête
	peaux := g.Stats.Made[Items[PeauVache].Name]
	el.syncStaff()
	for i := 0; i < 30*120; i++ {
		for _, s := range el.Stations {
			if s.Kind == Pallet {
				s.Pile = s.PileMax
			}
		}
		el.step(1.0/30, false)
	}
	if g.Stats.Made[Items[PeauVache].Name] == peaux {
		t.Error("l'abattoir des bœufs ne donne pas de peau")
	}
	for _, pk := range ElevPeaux {
		st, out := el.Station(pk.id), 0 // (31/12 : les drones, au plus près de leur quai, peuvent l'avoir déjà vidée)
		for _, q := range el.Stations {
			if q.Kind == Dock {
				out += q.Buf[pk.it]
			}
		}
		for _, d := range st.Drones {
			out += d.N
		}
		if st.Stock == 0 && out == 0 {
			t.Errorf("les éleveurs ne rangent pas la %s", Items[pk.it].Name)
		}
	}
	g.Cur = p
	for i := 0; i < 30*1200; i++ { // (28/12/2026 : 20 min ; la tannerie du veau, à 2 ingrédients, est un peu plus lente avec la règle des temps : les gants et le sac, les derniers servis, attendaient leur cuir)
		if i%300 == 0 { // (les réserves d'où partent les drones restent garnies)
			for _, c := range srcs {
				for _, s := range g.Place(c.pl).Stations {
					if s.Kind == Shelf && s.Item == c.it && s.Stock < 10 {
						s.Stock = 10
					}
				}
			}
		}
		g.Step(1.0 / 30)
	}
	for _, c := range srcs {
		pal := p.pallet(c.it)
		if pal == nil {
			t.Fatalf("pas de palette pour %s", Items[c.it].Name)
		}
		if pal.Pile == 0 {
			t.Errorf("%s : rien n'est arrivé (%s)", Items[c.it].Name, c.pl)
		}
	}
}

// TestModeTrain (19/12) : le train des bijoux pousse jusqu'à la Mode et y décharge du cuivre et de l'argent.
func TestModeTrain(t *testing.T) {
	g := NewGame()
	g.BijShowcase(1)
	p := modeOpen(g)
	g.Cur = p
	seen := false
	for i := 0; i < 30*1200; i++ { // (28/12/2026 : 20 min ; la tannerie du veau, à 2 ingrédients, est un peu plus lente avec la règle des temps : les gants et le sac, les derniers servis, attendaient leur cuir)
		g.Step(1.0 / 30)
		if tr, _ := g.ModeTrainAt(); tr != nil {
			seen = true
		}
	}
	if !seen {
		t.Error("le train n'est jamais venu à la Mode")
	}
	for _, it := range ModeTrainItems {
		if pal := p.pallet(it); pal == nil || pal.Pile == 0 {
			t.Errorf("rien n'est arrivé : %s", Items[it].Name)
		}
	}
	if b := g.Place("bijouterie"); b.Bij.Train.State > 11 {
		t.Error("le train est perdu")
	}
}

// TestHeveaPlusTard (20/12) : les hévéas de la ferme exotique ne sont proposés que lorsque la semellerie de la Mode
// approche (avant, le latex restait dans sa réserve : la Mode ne s'en sert pas).
func TestHeveaPlusTard(t *testing.T) {
	g := NewGame()
	for _, id := range []string{"ferme", "elevage", "exotique", "port"} {
		g.Showcase(id)
	}
	g.FilShowcase(1)
	g.ModeShowcase(2)
	e, p := g.Place("exotique"), g.Place("mode")
	var hev *Unlock
	for _, u := range e.Unlocks {
		if u.ID == "hevea" {
			hev = u
		}
	}
	if hev == nil || hev.Done {
		t.Fatal("pas d'hévéas à acheter")
	}
	p.complete(p.Unlocks[0])
	if hev.Requires() {
		t.Error("les hévéas sont proposés alors que la Mode ne fait que des tee-shirts")
	}
	for _, u := range p.Unlocks {
		if u.ID == "semellerie" {
			break
		}
		p.complete(u)
	}
	if !hev.Requires() {
		t.Error("la semellerie est le prochain achat de la Mode, et pas d'hévéas")
	}
}
