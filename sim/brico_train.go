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

// BricoTrainLoad : ce que porte le train.
func (p *Place) BricoTrainLoad() int { return p.Brico.Train.Cargo[LingotFer] }

// bricoFerNeed : ce qui manque sur la palette du fer, moins ce que le train porte déjà.
func (p *Place) bricoFerNeed() int {
	st := p.Station("pal_fer")
	if st == nil || !st.Built {
		return 0
	}
	return st.PileMax - st.Pile - p.BricoTrainLoad()
}

// BricoTrainLeft : secondes avant que le train arrive à la mine (State 0) ou au bricolage (State 4).
func (p *Place) BricoTrainLeft() float64 { return math.Max(0, p.Brico.Train.T/p.g.BricoTrainSpeed()) }

func (p *Place) stepBricoTrain(dt float64) {
	t := &p.Brico.Train
	mine := p.g.Place("mine")
	fer := p.Station("pal_fer")
	if mine == nil || !mine.Owned || fer == nil || !fer.Built {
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
			if t.Cargo[LingotFer] <= 0 || fer.Pile >= fer.PileMax {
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
		}
	}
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
