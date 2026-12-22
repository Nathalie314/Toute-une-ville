package sim

import "math"

// LE TRAIN DU BRICOLAGE (24/12, demande : « une nouvelle ligne de train pour le bricolage […] ce qui force à payer
// de nouveau des wagons et mettre des points primaire pour améliorer les wagons »). Une troisième voie à la mine,
// sous celle des bijoux ; le drone de la case du fer y charge des lingots (le train du bricolage passe avant celui
// de la ville : il ne prend que ce qui manque sur la palette du fer). Ses wagons s'achètent à la mine (une case de
// plus, sous celles des deux autres trains) ; ses points du primaire aussi (vitesse, contenance des wagons).

// MineTrain3Y : la troisième voie de la mine.
const MineTrain3Y = roadY + 400 // (sous le chemin des pompiers)

// MineBricoStop : l'avant du train du bricolage à quai (ses wagons sous la case du fer de l'entrepôt).
func MineBricoStop() float64 { return MineGX(1) + 425 + 230 }

// BricoTrainStop : l'avant du train qui décharge à la palette du fer (son premier wagon devant la trappe).
func BricoTrainStop() float64 { return BricoFerX() + 425 }

// BricoTrainCars : les wagons du train du bricolage (1 à 5 ; sa case est à la mine).
func (g *Game) BricoTrainCars() int { return TrainCars(g.Levels["mine.train_brico"]) }

// BricoWagonCap : la contenance d'un wagon (points du primaire, à la mine).
func (g *Game) BricoWagonCap() int { return TrainWagonCapAt(g.Levels["mine.pts_train3_cap"]) }

// BricoTrainSpeed : sa vitesse (points du primaire, à la mine).
func (g *Game) BricoTrainSpeed() float64 {
	return TrainSpeedAt(g.Levels["mine.pts_train3_vit"]) * g.boostF("garage", "") // (le cadeau du garagiste aussi)
}

// BricoTrainLoad : ce que porte le train (tous métaux).
func (p *Place) BricoTrainLoad() int {
	n := 0
	for _, v := range p.Brico.Train.Cargo {
		n += v
	}
	return n
}

// (25/12) le train du bricolage continue jusqu'au magasin de meubles : il y porte du fer, du cuivre et de l'or.

// MeubTrainStop : l'avant du train qui décharge à la palette de ce métal, au magasin de meubles.
func MeubTrainStop(it Item) float64 { return MeubPalX(it) + 425 }

// meubPal : la palette de ce métal au magasin de meubles (nil : pas de magasin, ou pas encore ouverte).
func (g *Game) meubPal(it Item) *Station {
	m := g.Place("meubles")
	if m == nil || !m.Owned || m.Meub == nil {
		return nil
	}
	if st := m.pallet(it); st != nil && st.Built {
		return st
	}
	return nil
}

// bricoNeedOf : ce qui manque de ce métal (palette du fer du bricolage, palettes des meubles), moins ce que le
// train porte déjà.
func (p *Place) bricoNeedOf(it Item) int {
	n := 0
	if it == LingotFer {
		if st := p.Station("pal_fer"); st != nil && st.Built {
			n += st.PileMax - st.Pile
		}
	}
	if st := p.g.meubPal(it); st != nil {
		n += st.PileMax - st.Pile
	}
	if p.Brico.Train.Cargo != nil {
		n -= p.Brico.Train.Cargo[it]
	}
	return n
}

// bricoFerNeed : ce qui manque en tout (tous les métaux du train).
func (p *Place) bricoFerNeed() int {
	n := 0
	for _, it := range MeubMetals {
		n += max(0, p.bricoNeedOf(it))
	}
	return n
}

// meubTrainNext : la prochaine palette des meubles (après k, dans MeubMetals) où le train a quelque chose à
// décharger (-1 : aucune).
func (p *Place) meubTrainNext(k int) int {
	for j := k + 1; j < len(MeubMetals); j++ {
		it := MeubMetals[j]
		if st := p.g.meubPal(it); st != nil && st.Pile < st.PileMax && p.Brico.Train.Cargo[it] > 0 {
			return j
		}
	}
	return -1
}

// BricoTrainLeft : secondes avant que le train arrive à la mine (State 0) ou au bricolage (State 4).
func (p *Place) BricoTrainLeft() float64 { return math.Max(0, p.Brico.Train.T/p.g.BricoTrainSpeed()) }

func (p *Place) stepBricoTrain(dt float64) {
	t := &p.Brico.Train
	mine := p.g.Place("mine")
	fer := p.Station("pal_fer")
	meub := p.g.Place("meubles")
	meubOn := false
	for _, it := range MeubMetals {
		meubOn = meubOn || p.g.meubPal(it) != nil
	}
	if mine == nil || !mine.Owned || ((fer == nil || !fer.Built) && !meubOn) {
		t.State, t.T = 0, bijTrainTravel
		return
	}
	if t.Cargo == nil {
		t.Cargo = map[Item]int{}
	}
	f := p.g.BricoTrainSpeed()
	vmax := mineTrainV * f
	cars := p.g.BricoTrainCars()
	switch t.State {
	case 0: // vers la mine (seulement si la palette du fer attend quelque chose)
		if p.bricoFerNeed() <= 0 && t.T <= 0 {
			break
		}
		t.T -= dt * f
		if t.T <= 0 {
			t.State, t.X, t.speed = 1, mine.MinX()-400, vmax
		}
	case 1:
		if trainRun(&t.X, &t.speed, MineBricoStop(), vmax, dt) {
			t.State, t.idle, t.T, t.speed = 2, 0, 0, 0
		}
	case 2: // à quai : le drone du fer le charge (stepMineDrones)
		t.T += dt
		t.idle += dt
		load := p.BricoTrainLoad()
		full := load >= cars*p.g.BricoWagonCap() || p.bricoFerNeed() <= 0
		if (load > 0 && full) || (load > 0 && t.T >= TrainDwell && t.idle >= 3) || t.T > 4*TrainDwell {
			t.State, t.speed = 3, 60
		}
	case 3:
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if t.X > mine.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 4, bijTrainTravel
			if p.BricoTrainLoad() == 0 {
				t.State, t.T = 0, bijTrainTravel
			} else if t.Cargo[LingotFer] == 0 || fer == nil || !fer.Built || fer.Pile >= fer.PileMax {
				t.State, t.T = 8, bijTrainTravel // (rien pour le bricolage : directement aux meubles)
			}
		}
	case 4: // vers le bricolage
		t.T -= dt * f
		if t.T <= 0 {
			t.State, t.X, t.speed = 5, p.MinX()-400, vmax
		}
	case 5:
		if trainRun(&t.X, &t.speed, BricoTrainStop(), vmax, dt) {
			t.State, t.speed, t.moveT = 6, 0, 0
		}
	case 6: // il décharge le fer sur sa palette, par la trappe
		if p.robbed() {
			return
		}
		t.moveT += dt
		for t.moveT >= bijTrainUnload {
			if t.Cargo[LingotFer] <= 0 || fer == nil || fer.Pile >= fer.PileMax {
				t.State = 7
				break
			}
			t.Cargo[LingotFer]--
			fer.Pile++
			p.g.Stats.Delivered++
			t.moveT -= bijTrainUnload
		}
	case 7:
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if t.X > p.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 0, bijTrainTravel
			if p.meubTrainNext(-1) >= 0 {
				t.State, t.T = 8, bijTrainTravel/2 // (les meubles sont juste après)
			}
		}
	case 8: // vers le magasin de meubles
		t.T -= dt * f
		if t.T <= 0 {
			t.Zone = p.meubTrainNext(-1)
			t.State, t.speed = 9, vmax
			if t.Zone < 0 || meub == nil {
				t.State, t.T = 0, bijTrainTravel
				break
			}
			t.X = meub.MinX() - 400
		}
	case 9:
		if trainRun(&t.X, &t.speed, MeubTrainStop(MeubMetals[t.Zone]), vmax, dt) {
			t.State, t.speed, t.moveT = 10, 0, 0
		}
	case 10: // il décharge le métal sur sa palette, par la trappe
		if meub.robbed() {
			return
		}
		t.moveT += dt
		for t.moveT >= bijTrainUnload {
			it := MeubMetals[t.Zone]
			st := p.g.meubPal(it)
			if st == nil || st.Pile >= st.PileMax || t.Cargo[it] <= 0 {
				t.Zone = p.meubTrainNext(t.Zone)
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
		t.speed = math.Min(vmax, t.speed+300*dt)
		t.X += t.speed * dt
		if meub == nil || t.X > meub.MaxX()+400+BijTrainLen(cars) {
			t.State, t.T = 0, bijTrainTravel/2
		}
	}
}

// MeubTrain : (dessin) le train du bricolage, s'il est au magasin de meubles (nil sinon).
func (p *Place) MeubTrain() *BijTrain {
	b := p.g.Place("bricolage")
	if b == nil || b.Brico == nil {
		return nil
	}
	if t := &b.Brico.Train; t.State >= 9 && t.State <= 11 {
		return t
	}
	return nil
}

// MeubTrainUnloading : (dessin) le train décharge à cette palette des meubles.
func (p *Place) MeubTrainUnloading(it Item) bool {
	t := p.MeubTrain()
	return t != nil && t.State == 10 && t.Zone >= 0 && MeubMetals[t.Zone] == it
}

// mineBrico : le bricolage, s'il est acheté.
func (p *Place) mineBrico() *Place {
	if b := p.g.Place("bricolage"); b != nil && b.Owned && b.Brico != nil {
		return b
	}
	return nil
}

// MineBricoTrain : (dessin) le train du bricolage, s'il est à la mine (nil sinon).
func (p *Place) MineBricoTrain() (*BijTrain, *Place) {
	b := p.mineBrico()
	if b == nil {
		return nil, nil
	}
	if t := &b.Brico.Train; t.State >= 1 && t.State <= 3 {
		return t, b
	}
	return nil, nil
}

// BricoTrainUnloading : (dessin) le train décharge à la palette du fer.
func (p *Place) BricoTrainUnloading() bool { return p.Brico != nil && p.Brico.Train.State == 6 }
