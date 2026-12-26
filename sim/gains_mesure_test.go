package sim

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestMesureGains : mesure, lieu par lieu, en combien d'heures il regagne son prix d'achat (la règle des gains,
// gains.go), et le coefficient qu'il lui faudrait. Long (environ 1 h en tout) : lancé seulement avec MESURE=1.
//
//	MESURE=1 [MESURE_PART=0..3 MESURE_PARTS=4] [MESURE_LIEUX=a,b] [MESURE_OUT=fichier.tsv] go test ./sim -run TestMesureGains -v -timeout 4h
//
// Chaque lieu est mesuré seul (avec le supermarché, pour ce qu'il y vend) : ses marchandises du départ
// (startUnlock), leurs employés, drones et étals au maximum, toutes les pousses des champs, les palettes toujours pleines, sans points
// d'école, commandes ni événements ; 20 minutes de jeu, les 10 dernières comptées. Les lieux de service
// (gainServ) : le lieu complet. L'hôtel : sa réserve et ses buffets toujours pleins, avec l'aéroport.
// Le coefficient proposé (k) se recopie dans gainK ; refaire la mesure ensuite (les planchers des ingrédients
// font que ce n'est pas exactement proportionnel).
func TestMesureGains(t *testing.T) {
	if os.Getenv("MESURE") == "" {
		t.Skip("mesure longue : MESURE=1")
	}
	var out *os.File
	if f := os.Getenv("MESURE_OUT"); f != "" {
		out, _ = os.Create(f)
		defer out.Close()
	}
	part, _ := strconv.Atoi(os.Getenv("MESURE_PART"))
	parts, _ := strconv.Atoi(os.Getenv("MESURE_PARTS"))
	if parts == 0 {
		parts = 1
	}
	only := map[string]bool{}
	for _, id := range strings.Split(os.Getenv("MESURE_LIEUX"), ",") {
		if id != "" {
			only[id] = true
		}
	}
	k := -1
	for _, id := range TopRow() {
		if gainApart[id] {
			continue
		}
		k++
		if len(only) > 0 && !only[id] || len(only) == 0 && k%parts != part {
			continue
		}
		rate, nb, nt := mesureLieu(id)
		p := NewGame().Place(id)
		price := gainPrice(p)
		want := price / (gainHours(id) * 3600)
		f := want / rate
		line := fmt.Sprintf("%s\t%d\t%.4g\t%g\t%.4g\t%.4g\t%.4g\t%d/%d", id, PriceRank(id), price, gainHours(id), rate, price/rate/3600, gainK[id]*f, nb, nt)
		if out != nil {
			fmt.Fprintln(out, line)
		}
		fmt.Printf("%-12s cible %2.0f h  rembourse en %8.3g h  k actuel %8.4g  k proposé %8.4g  (%d/%d déblocages)\n", id, gainHours(id), price/rate/3600, gainK[id], gainK[id]*f, nb, nt)
	}
}

// mesureLieu : ce que rapporte le lieu par seconde (lui et ses ventes au supermarché).
func mesureLieu(id string) (rate float64, nb, nt int) {
	g := NewGame()
	g.Money = 1e30
	p := g.Place(id)
	r := PriceRank(id)
	owned := []*Place{p, g.Place("super")}
	if id == "hotel" {
		owned = append(owned, g.Place("aeroport"))
	}
	for _, s := range g.farm().Stations {
		if id != "ferme" && (s.Kind == Dock || s.Kind == Shelf) {
			s.Built = false
		}
	}
	for _, q := range owned {
		q.Owned = true
		hors := 0
		for _, u := range q.Unlocks {
			if q == p {
				nt++
			}
			if q != p || gainServ[id] || id == "hotel" || g.startUnlock(q, u, r) {
				q.complete(u)
				if q == p {
					nb++
				}
			} else {
				hors++
			}
		}
		for _, s := range q.Stations { // (les champs : toutes leurs pousses achetées)
			if s.Built && s.Kind == Field {
				for k := len(s.Plants); k < len(s.Slots); k++ {
					s.Plants = append(s.Plants, Plant{P: s.Slots[k], G: float64(k%4) / 3})
				}
			}
		}
		res := 0
		for _, s := range q.Stations {
			if s.Built && (s.Kind == Machine || s.Kind == Field || s.Kind == Animal) {
				res++
			}
		}
		for _, u := range q.PlaceUpgrades() {
			if u.Max <= 0 || u.Max >= 60 {
				continue
			}
			l := u.Max
			if isStaffKey(strings.TrimPrefix(u.Key, q.ID+".")) && hors > 0 {
				l = min(u.Max, res)
			}
			g.Levels[u.Key] = l
		}
		for _, s := range q.Stations {
			if (s.Kind == Shelf || s.Kind == Store) && s.Built {
				g.Levels[q.key(droneKey(s.Item))] = 1
			}
		}
		q.syncStaff()
	}
	made := map[Item]bool{}        // (au supermarché, seulement ce que ce lieu fabrique dans cette mesure : ses rayons
	for _, s := range p.Stations { // ont du stock au départ, il ne faut pas compter la vente de produits qu'il ne fait pas)
		if s.Built && (s.Kind == Machine || s.Kind == Field || s.Kind == Animal) {
			made[s.Item] = true
			if s.Two {
				made[s.Item2] = true
			}
		}
	}
	if id == "port" {
		for _, it := range PortFish {
			made[it] = true
		}
	}
	for _, s := range g.Place("super").Stations {
		if s.Kind == Shelf && !made[s.Item] {
			s.Built = false
		}
	}
	g.Cur = p
	start := 0.0
	got, viaSuper := 0.0, 0.0
	for i := 0; i < 30*60*20; i++ {
		g.orderT = 1e9
		for _, q := range owned {
			for _, s := range q.Stations {
				if s.Kind == Pallet {
					s.Pile = s.PileMax
				}
			}
		}
		if p.Hot != nil { // (l'hôtel : sa réserve et ses buffets toujours pleins, comme les palettes des autres)
			for _, it := range append(append([]Item{}, HotReserve...), HotBreakfast...) {
				for k := 0; k < 50 && p.HotStock(it) < p.HotStockMax(); k++ {
					p.addStock(it, 1)
				}
			}
		}
		n := len(g.income)
		g.Step(1.0 / 30)
		if g.T > 600 {
			if start == 0 {
				start = g.T
			}
			for _, x := range g.income[n:] {
				if os.Getenv("MESURE_DBG") != "" && x.a > 0 {
					dbgBy[x.place] += x.a
				}
				if x.place == id { // (25/12 : seulement ce que gagne le lieu lui-même ; le supermarché a ses propres
					got += x.a // achats, ses rayons et ses magasiniers)
				} else if x.place == "super" {
					viaSuper += x.a
				}
			}
		}
	}
	if os.Getenv("MESURE_DBG") != "" {
		fmt.Println(id, dbgBy)
	}
	if got == 0 { // (un lieu qui ne vend rien lui-même, comme l'huilerie : ce que ses produits rapportent au supermarché)
		got = viaSuper
	}
	return got / (g.T - start), nb, nt
}

var dbgBy = map[string]float64{}
