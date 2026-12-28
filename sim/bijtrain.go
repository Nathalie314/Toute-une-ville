package sim

import (
	"math"
	"sort"
)

// LE TRAIN DES BIJOUX (12/12, demande de la conceptrice : « Il faut des drones à la fonderie, qui
// remplissent des trains, qui livrent à la bijouterie. Ça peut être une seconde voie, spécialement
// faite pour ça. »). Il remplace le camion de la mine.
//
//   - À la mine, la route ne servait à rien (personne n'y vient) : à sa place, la seconde voie. Le train
//     des bijoux s'y arrête, sous les entrepôts de l'argent, de l'or et des pierres.
//   - Chacune de ces cases de l'entrepôt peut avoir son drone (une case d'achat sous l'entrepôt). Tant
//     que le train est à quai, le drone prend des lingots (ou des pierres) et les porte dans un wagon,
//     seulement ce dont les réserves de la bijouterie ont besoin.
//   - Plein, ou quand les drones n'ont plus rien à lui apporter, le train part. Il arrive derrière la
//     bijouterie, s'arrête devant la trappe de la réserve de chaque zone ouverte et y décharge sa part,
//     puis repart vers la mine.
//   - D'abord un seul wagon, cinq au plus (une case « wagon » à la bijouterie, au bout de la voie) ;
//     les points du primaire de la bijouterie (anciens points des camions) agrandissent les wagons et
//     font rouler le train plus vite.

const (
	MineTrain2Y    = roadY + 75 // la seconde voie de la mine (à la place de la route)
	BijTrainY      = -690.0     // la voie derrière la bijouterie
	bijTrainTravel = 30.0       // secondes d'un lieu à l'autre, au départ
	bijTrainUnload = 0.04       // secondes par objet déchargé
	mineDroneV     = 420.0      // vitesse des drones de la mine
	MineDroneCarry = 10         // ce que porte un drone, au départ (+1 par point du primaire : MineDroneCapAt)
	mineDroneY     = 1150.0     // le haut de la base des drones (sous l'entrepôt)
)

// BijTrain : le train des bijoux.
type BijTrain struct {
	State int // 0 vers la mine ; 1 arrive à la mine ; 2 charge ; 3 repart ; 4 vers la bijouterie ;
	// 5 roule derrière la bijouterie ; 6 décharge ; 7 repart ; (19/12) puis, si la Maison de la Mode attend du
	// cuivre ou de l'argent : 8 vers la Mode ; 9 roule derrière elle ; 10 décharge ; 11 repart (Zone : 0 la
	// palette de cuivre, 1 celle d'argent)
	X     float64 // l'avant de la locomotive (elle roule vers la droite)
	T     float64
	Zone  int
	Cargo map[Item]int
	idle  float64
	speed float64
	moveT float64
	quota map[Item]int
}

// MineDrone : le drone d'une case de l'entrepôt de la mine (argent, or, pierres).
type MineDrone struct {
	Ore     int
	Pos     V
	Phase   int // 0 posé ; 1 vers l'entrepôt ; 2 vers le train (chargé) ; 3 retour
	N       int
	ToBij   bool // (19/12) son voyage va au train des bijoux (le cuivre : vers la Maison de la Mode, quand elle en veut)
	ToBrico bool // (24/12) son voyage va au train du bricolage (le fer, quand la palette du bricolage en attend)
}

// ---------------------------------------------------------------- géométrie

// MineBijStop : l'avant du train des bijoux à quai, à la mine (ses wagons sous les entrepôts des pierres).
func MineBijStop() float64 { return MineGX(8) + 900 } // (13/12 : plus à droite, avec le topaze et l'obsidienne ; 28/12/2026 : et le platine)

// BijHatchX : la trappe de la réserve d'une zone (le train y décharge).
func BijHatchX(z int) float64 { return BijZoneX(z) + 1600 }

// BijTrainStop : l'avant du train qui décharge pour la zone z (son premier wagon devant la trappe).
func BijTrainStop(z int) float64 { return BijHatchX(z) + 425 }

// BijTrainLen : la longueur d'un train (locomotive et wagons).
func BijTrainLen(cars int) float64 { return 300 + 230*float64(cars) }

// BijWagonX : le milieu du wagon n° c d'un train dont l'avant est en x.
func BijWagonX(x float64, c int) float64 { return x - 310 - 230*float64(c) - 115 }

// MineDroneCapAt : ce que porte un drone de l'entrepôt avec n points du primaire (« Drones : charge »).
func MineDroneCapAt(n int) int { return MineDroneCarry + max(0, n) }

// MineDroneCap, MineDroneSpeed : les drones de l'entrepôt de la mine (points du primaire).
func (p *Place) MineDroneCap() int { return MineDroneCapAt(p.g.Levels[p.key("pts_dr_cap")]) }
func (p *Place) MineDroneSpeed() float64 {
	return mineDroneV * TrainSpeedAt(p.g.Levels[p.key("pts_dr_vit")]) * p.g.boostF("garage", "") // (13/12 : cadeau du garagiste)
}

// TrainDwell : (12/12) combien de secondes un train reste au moins à quai, le temps que les drones le remplissent
// (il part plus tôt s'il est plein ; plus tard tant qu'un drone vole vers lui).
const TrainDwell = 20.0

// MineDronePad : la base du drone d'une case de l'entrepôt (sous la case).
func MineDronePad(i int) Rect { return Rect{MineGX(i) - 60, mineDroneY, 120, 104} }

// MineDroneKey : l'achat du drone d'une case de l'entrepôt.
func MineDroneKey(i int) string { return "drone_" + MineOres[i].ID }

// MineHasDrone : cette case de l'entrepôt a-t-elle un drone (toutes : le fer et le cuivre vers le train de la ville,
// le reste vers le train des bijoux) ?
func MineHasDrone(i int) bool { return MineToCity(i) || MineToBij(i) }

// MineToCity : cette case de l'entrepôt fournit-elle le train de la ville (fer, cuivre) ?
func MineToCity(i int) bool {
	for _, it := range MineCitySold {
		if MineOres[i].Out == it {
			return true
		}
	}
	return false
}

// MineToBij : cette case de l'entrepôt fournit-elle la bijouterie (argent, or, pierres) ?
func MineToBij(i int) bool {
	o := &MineOres[i]
	return o.Out == LingotArgent || o.Out == LingotOr || o.Out == LingotPlatine || o.Kind == mineGem
}

// ---------------------------------------------------------------- le train

// BijTrainCars : les wagons du train des bijoux (1 à 5).
func (p *Place) BijTrainCars() int { return BijTrainCarsAt(p.g.Levels["mine.train_bijoux"]) } // (sa case est à la mine)

// BijWagonCap : la contenance d'un wagon (points du primaire).
func (p *Place) BijWagonCap() int { return TrainWagonCapAt(p.g.Levels["mine.pts_train_cap"]) } // (les points des trains, à la mine)

// BijTrainCap : ce qu'emporte le train des bijoux.
func (p *Place) BijTrainCap() int { return p.BijTrainCars() * p.BijWagonCap() }

// BijTrainSpeed : la vitesse du train des bijoux (points du primaire).
func (p *Place) BijTrainSpeed() float64 {
	return TrainSpeedAt(p.g.Levels["mine.pts_train_vit"]) * p.g.boostF("garage", "") // (13/12 : cadeau du garagiste)
}

// BijTrainLoad : ce que porte le train.
func (p *Place) BijTrainLoad() int {
	n := 0
	for _, c := range p.Bij.Train.Cargo {
		n += c
	}
	return n
}

// BijTrainItems : le chargement, dans l'ordre (pour le dessin des wagons).
func (p *Place) BijTrainItems() []Item {
	var its []Item
	for it, n := range p.Bij.Train.Cargo {
		for k := 0; k < n; k++ {
			its = append(its, it)
		}
	}
	sort.Slice(its, func(a, b int) bool { return its[a] < its[b] })
	return its
}

// BijTrainLeft : secondes avant que le train arrive à la mine (State 0) ou à la bijouterie (State 4).
func (p *Place) BijTrainLeft() float64 {
	return math.Max(0, p.Bij.Train.T/p.BijTrainSpeed())
}

// bijNeed : ce qui manque dans les réserves des zones ouvertes pour ce produit, moins ce que le train porte déjà.
func (p *Place) bijNeed(it Item) int {
	n := 0
	for z := range BijZones {
		if !p.BijZoneOpen(z) {
			continue
		}
		if st := p.bijPalletOf(z, it); st != nil {
			n += max(0, st.PileMax-st.Pile)
		}
	}
	n += modeTrainNeed(p.g, it) // (19/12 : la Maison de la Mode, au bout de la ligne)
	return n - p.Bij.Train.Cargo[it]
}

// trainRun : avance vers stop en ralentissant à l'approche (vrai : arrivé).
func trainRun(x, speed *float64, stop, vmax, dt float64) bool {
	left := stop - *x
	*speed = math.Min(vmax, math.Min(*speed+300*dt, 40+math.Sqrt(2*260*math.Max(0, left))))
	*x = math.Min(stop, *x+*speed*dt)
	return *x >= stop-0.5
}

func (p *Place) stepBijTrain(dt float64) {
	t := &p.Bij.Train
	mine := p.g.Place("mine")
	if mine == nil || !mine.Owned {
		t.State, t.T = 0, 0
		return
	}
	if t.Cargo == nil {
		t.Cargo = map[Item]int{}
	}
	f := p.BijTrainSpeed()
	vmax := mineTrainV * f
	cars := p.BijTrainCars()
	switch t.State {
	case 0: // vers la mine
		t.T -= dt * f
		if t.T <= 0 {
			t.State, t.X, t.speed = 1, mine.MinX()-400, vmax
		}
	case 1:
		if trainRun(&t.X, &t.speed, MineBijStop(), vmax, dt) {
			t.State, t.idle, t.T, t.speed = 2, 0, 0, 0
		}
	case 2: // à quai : les drones le chargent (stepMineDrones)
		t.T += dt
		t.idle += dt
		load := p.BijTrainLoad()
		if load >= p.BijTrainCap() || (load > 0 && t.T >= TrainDwell && t.idle >= 3) {
			t.State, t.speed = 3, 60
		}
	case 3:
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if t.X > mine.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 4, bijTrainTravel
		}
	case 4: // vers la bijouterie
		t.T -= dt * f
		if t.T <= 0 {
			t.State, t.X, t.speed, t.Zone = 5, p.MinX()-400, vmax, p.bijNextZone(-1)
			if t.Zone < 0 {
				t.State = 7
			}
		}
	case 5:
		if trainRun(&t.X, &t.speed, BijTrainStop(t.Zone), vmax, dt) {
			t.State, t.speed, t.moveT = 6, 0, 0
			t.quota = p.bijQuota(t.Zone)
		}
	case 6: // il décharge sa part dans la réserve de la zone
		if p.robbed() {
			return // (des voleurs : il attend qu'ils partent)
		}
		t.moveT += dt
		for t.moveT >= bijTrainUnload {
			if !p.bijUnloadOne(t.Zone) {
				t.Zone = p.bijNextZone(t.Zone)
				if t.Zone < 0 {
					t.State = 7
				} else {
					t.State = 5
				}
				break
			}
			t.moveT -= bijTrainUnload
		}
	case 7:
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if t.X > p.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 0, bijTrainTravel
			if p.modeTrainNext(-1) >= 0 {
				t.State, t.T = 8, bijTrainTravel/2 // (la Mode est juste après)
			}
		}
	case 8: // vers la Maison de la Mode
		t.T -= dt * f
		if t.T <= 0 {
			md := p.g.Place("mode")
			t.Zone = p.modeTrainNext(-1)
			t.State, t.speed = 9, vmax
			if md != nil {
				t.X = md.MinX() - 400
			}
			if t.Zone < 0 || md == nil {
				t.State, t.T = 0, bijTrainTravel
			}
		}
	case 9:
		if trainRun(&t.X, &t.speed, ModeTrainStop(t.Zone), vmax, dt) {
			t.State, t.speed, t.moveT = 10, 0, 0
		}
	case 10: // il décharge le cuivre (ou l'argent) sur la palette de la Mode
		md := p.g.Place("mode")
		if md.robbed() {
			return
		}
		t.moveT += dt
		for t.moveT >= bijTrainUnload {
			it := ModeTrainItems[t.Zone]
			st := md.pallet(it)
			if st == nil || !st.Built || st.Pile >= st.PileMax || t.Cargo[it] <= 0 {
				t.Zone = p.modeTrainNext(t.Zone)
				t.State = 9
				if t.Zone < 0 {
					t.State = 11
				}
				break
			}
			t.Cargo[it]--
			st.Pile++
			p.g.Stats.Delivered++
			t.moveT -= bijTrainUnload
		}
	case 11:
		md := p.g.Place("mode")
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if md == nil || t.X > md.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 0, bijTrainTravel/2
		}
	}
}

// ModeTrainItems : (19/12) ce que le train des bijoux apporte à la Maison de la Mode : le cuivre, l'argent.
var ModeTrainItems = []Item{LingotCuivre, LingotArgent}

// modeTrainNeed : ce qui manque sur la palette de la Mode pour ce lingot (0 : pas de Mode, pas de palette).
func modeTrainNeed(g *Game, it Item) int {
	md := g.Place("mode")
	if md == nil || !md.Owned {
		return 0
	}
	if st := md.pallet(it); st != nil && st.Built {
		return max(0, st.PileMax-st.Pile)
	}
	return 0
}

// modeTrainNext : la prochaine palette de la Mode (après after) à qui le train porte quelque chose (-1 : aucune).
func (p *Place) modeTrainNext(after int) int {
	for k := after + 1; k < len(ModeTrainItems); k++ {
		it := ModeTrainItems[k]
		if p.Bij.Train.Cargo[it] > 0 && modeTrainNeed(p.g, it) > 0 {
			return k
		}
	}
	return -1
}

// ModeTrainAt : (dessin) le train des bijoux, s'il roule derrière la Maison de la Mode (nil sinon).
func (g *Game) ModeTrainAt() (*BijTrain, *Place) {
	b := g.Place("bijouterie")
	if b == nil || b.Bij == nil {
		return nil, nil
	}
	if t := &b.Bij.Train; t.State >= 9 && t.State <= 11 {
		return t, b
	}
	return nil, nil
}

// ModeTrainUnloading : (dessin) le train décharge à cette palette de la Mode.
func (g *Game) ModeTrainUnloading(it Item) bool {
	t, _ := g.ModeTrainAt()
	return t != nil && t.State == 10 && ModeTrainItems[t.Zone] == it
}

// BijTrainUnloading : (dessin) le train décharge à la trappe de cette zone.
func (p *Place) BijTrainUnloading(z int) bool {
	t := &p.Bij.Train
	return t.State == 6 && t.Zone == z
}

// bijNextZone : la prochaine zone ouverte (après after) dont la réserve attend quelque chose du train (-1 : aucune).
func (p *Place) bijNextZone(after int) int {
	for z := after + 1; z < len(BijZones); z++ {
		if !p.BijZoneOpen(z) {
			continue
		}
		for it, n := range p.Bij.Train.Cargo {
			if st := p.bijPalletOf(z, it); n > 0 && st != nil && st.Pile < st.PileMax {
				return z
			}
		}
	}
	return -1
}

// bijQuota : la part de la zone z : pour chaque produit, le chargement partagé entre elle et les zones
// suivantes qui en veulent (la première zone ne prend pas tout).
func (p *Place) bijQuota(z int) map[Item]int {
	q := map[Item]int{}
	for it, n := range p.Bij.Train.Cargo {
		k := 0
		for zz := z; zz < len(BijZones); zz++ {
			if st := p.bijPalletOf(zz, it); p.BijZoneOpen(zz) && st != nil && st.Pile < st.PileMax {
				k++
			}
		}
		n = max(0, n-modeTrainNeed(p.g, it)) // (19/12 : la part de la Maison de la Mode reste dans le train)
		if k > 0 {
			q[it] = (n + k - 1) / k
		}
	}
	return q
}

// bijUnloadOne : un objet du train passe dans la réserve de la zone (faux : plus rien à donner).
func (p *Place) bijUnloadOne(z int) bool {
	t := &p.Bij.Train
	for _, st := range p.BijReserve(z) {
		it := st.Item
		if t.Cargo[it] > 0 && t.quota[it] > 0 && st.Pile < st.PileMax {
			t.Cargo[it]--
			t.quota[it]--
			st.Pile++
			p.g.Stats.Delivered++
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- les drones de la mine

// MineDrones : les drones de l'entrepôt (dessin).
func (p *Place) MineDrones() []*MineDrone { return p.Mine.Drones }

// MineDroneOn : le drone de cette case est-il acheté ?
func (p *Place) MineDroneOn(i int) bool { return p.mineLv(MineDroneKey(i)) > 0 }

// mineBij : la bijouterie, si elle est achetée.
func (p *Place) mineBij() *Place {
	if b := p.g.Place("bijouterie"); b != nil && b.Owned && b.Bij != nil {
		return b
	}
	return nil
}

// MineBijTrain : (dessin) le train des bijoux, s'il est à la mine (nil sinon).
func (p *Place) MineBijTrain() (*BijTrain, *Place) {
	b := p.mineBij()
	if b == nil {
		return nil, nil
	}
	if t := &b.Bij.Train; t.State >= 1 && t.State <= 3 {
		return t, b
	}
	return nil, nil
}

func (p *Place) stepMineDrones(dt float64) {
	m := p.Mine
	// un drone par case achetée (achat, sauvegarde)
	have := map[int]bool{}
	for _, d := range m.Drones {
		have[d.Ore] = true
	}
	for i := range MineOres {
		if !have[i] && MineHasDrone(i) && p.MineDroneOn(i) && p.stationBuilt(MineOres[i].Mach) {
			m.Drones = append(m.Drones, &MineDrone{Ore: i, Pos: MineDronePad(i).C(), ToBij: MineToBij(i)})
		}
	}
	// les deux trains : à quai ? combien de place ? (ce que les drones portent déjà est réservé)
	ct := &m.Train
	cityLoading := ct.State == 2
	cityRoom := p.MineTrainCap() - ct.Load
	b := p.mineBij()
	bijLoading := b != nil && b.Bij.Train.State == 2
	var bt *BijTrain
	bijRoom := 0
	need := map[Item]int{}
	if bijLoading {
		bt = &b.Bij.Train
		bijRoom = b.BijTrainCap() - b.BijTrainLoad()
		for _, d := range m.Drones {
			if it := MineOres[d.Ore].Out; MineToBij(d.Ore) || it == LingotCuivre {
				if _, ok := need[it]; !ok {
					need[it] = b.bijNeed(it)
				}
			}
		}
	}
	// (24/12) le train du bricolage : à quai ? combien de place, de fer attendu ?
	br := p.mineBrico()
	bricoLoading := br != nil && br.Brico.Train.State == 2
	var brt *BijTrain
	bricoRoom := 0
	bricoNeed := map[Item]int{} // (25/12 : le fer, et le cuivre et l'or du magasin de meubles)
	if bricoLoading {
		brt = &br.Brico.Train
		bricoRoom = p.g.BricoTrainCars()*p.g.BricoWagonCap() - br.BricoTrainLoad()
		for _, it := range MeubMetals {
			bricoNeed[it] = br.bricoNeedOf(it)
		}
	}
	carry, speed := p.MineDroneCap(), p.MineDroneSpeed()
	for _, d := range m.Drones {
		c := d.N
		if d.Phase == 1 {
			c = carry
		}
		if d.ToBrico {
			bricoRoom -= c
			bricoNeed[MineOres[d.Ore].Out] -= c
			continue
		}
		if d.ToBij {
			bijRoom -= c
			need[MineOres[d.Ore].Out] -= c
		} else {
			cityRoom -= c
		}
	}
	fly := func(d *MineDrone, to V) bool {
		v := to.Sub(d.Pos)
		l := v.Len()
		step := speed * dt
		if l <= step {
			d.Pos = to
			return true
		}
		d.Pos = d.Pos.Add(v.Mul(step / l))
		return false
	}
	for _, d := range m.Drones {
		i := d.Ore
		it := MineOres[i].Out
		sto := p.Station(MineStoreID(i))
		pad := MineDronePad(i).C()
		bij := d.ToBij
		if d.Phase == 0 && d.N == 0 { // (le cuivre : vers le train des bijoux si la Mode en veut)
			// (28/12, son testeur : « la maison de la mode est ravitaillée en lingots d'argent mais pas en lingots de
			// cuivre !! » : le cuivre n'y allait que si le train de la ville n'en prenait pas, et il en prend presque
			// toujours ; maintenant la Mode d'abord, la ville ensuite, quand sa palette est pleine)
			bij = MineToBij(i) || (it == LingotCuivre && bijLoading && need[it] > 0)
			if it == LingotOr && bricoLoading && bricoNeed[it] > 0 && bricoRoom > 0 && !(bijLoading && need[it] > 0) {
				bij = false // (25/12 : l'or des poignées des meubles, quand la bijouterie n'en attend pas)
			}
			d.ToBij = bij
			d.ToBrico = !bij && bricoLoading && bricoNeed[it] > 0 && bricoRoom > 0 // (24/12 : le bricolage d'abord ; 25/12 : et les meubles)
		}
		loading, room, want := cityLoading, &cityRoom, carry
		if bij {
			loading, room, want = bijLoading, &bijRoom, need[it]
		}
		if d.ToBrico {
			loading, room, want = bricoLoading, &bricoRoom, bricoNeed[it]
		}
		switch d.Phase {
		case 0: // posé
			d.Pos = pad
			switch {
			case !loading:
			case d.N > 0: // (il avait gardé son chargement : le train était parti)
				d.Phase = 2
			case sto.Stock > 0 && *room > 0 && want > 0:
				d.Phase = 1
				*room -= carry
				if bij {
					need[it] -= carry
				}
				if d.ToBrico {
					bricoNeed[it] -= carry
				}
			}
		case 1: // vers l'entrepôt
			if fly(d, V{MineGX(i), MineStoreY + MineStoreH - 40}) {
				n := 0
				if loading {
					n = min(carry, sto.Stock, max(0, *room+carry))
					if bij {
						n = min(n, max(0, need[it]+carry))
					}
					if d.ToBrico {
						n = min(n, max(0, bricoNeed[it]+carry))
					}
				}
				sto.Stock -= n
				d.N = n
				d.Phase = 2
				if n == 0 {
					d.Phase = 3
				}
			}
		case 2: // vers le train, chargé
			if !loading {
				d.Phase = 3 // (le train est parti : il garde son chargement pour le prochain)
				break
			}
			if d.ToBrico {
				c := max(0, min(p.g.BricoTrainCars()-1, int(math.Round((brt.X-425-MineGX(i))/230))))
				if fly(d, V{BijWagonX(brt.X, c), MineTrain3Y - 90}) {
					brt.Cargo[it] += d.N
					d.N = 0
					d.Phase = 3
				}
			} else if bij {
				c := max(0, min(b.BijTrainCars()-1, int(math.Round((bt.X-425-MineGX(i))/230))))
				if fly(d, V{BijWagonX(bt.X, c), MineTrain2Y - 90}) {
					bt.Cargo[it] += d.N
					d.N = 0
					d.Phase = 3
				}
			} else {
				c := max(0, min(p.MineTrainCars()-1, int(math.Round((ct.X-425-MineGX(i))/230))))
				if fly(d, V{BijWagonX(ct.X, c), MineTrainY - 90}) {
					for ; d.N > 0; d.N-- {
						p.mineCityLoad(it)
					}
					d.Phase = 3
				}
			}
		case 3: // retour à sa base
			if fly(d, pad) {
				d.Phase = 0
			}
		}
		if loading && (d.Phase == 1 || d.Phase == 2) { // (le train attend les drones en vol)
			if d.ToBrico {
				brt.idle = 0
			} else if bij {
				bt.idle = 0
			} else {
				ct.idle = 0
			}
		}
	}
}

// mineDroneFlush : avant d'écrire la sauvegarde, ce que portent les drones et le train des bijoux retourne
// à l'entrepôt de la mine (rien ne se perd).
func (p *Place) mineDroneFlush(ps *PlaceSave) {
	for _, d := range p.Mine.Drones {
		if d.N > 0 {
			ps.Stock[MineStoreID(d.Ore)] += d.N
		}
	}
	if br := p.mineBrico(); br != nil { // (24/12 : le fer du train du bricolage aussi)
		for it, n := range br.Brico.Train.Cargo { // (25/12 : et le cuivre, l'or des meubles)
			for i, o := range MineOres {
				if o.Out == it && n > 0 {
					ps.Stock[MineStoreID(i)] += n
				}
			}
		}
	}
	if b := p.mineBij(); b != nil {
		for it, n := range b.Bij.Train.Cargo {
			for i, o := range MineOres {
				if o.Out == it && n > 0 {
					ps.Stock[MineStoreID(i)] += n
				}
			}
		}
	}
}
