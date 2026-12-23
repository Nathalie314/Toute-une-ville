package sim

import "math/rand"

// LE MUSÉE (28/12, sa demande) : le premier lieu de la rangée du bas de la carte, avant l'école. Offert dès le
// départ, comme la ferme et l'école ; rien à y acheter. Les badges y sont exposés, une vitrine par lieu (et une
// pour Clairbourg) : chaque badge gagné y devient une médaille sur son socle ; le bouton « Badges » du haut a
// disparu (la page des badges s'ouvre depuis le musée, ou avec B).
//
//   - Chaque badge fait monter les gains de son lieu de 2 % ; une vitrine complète double ce bonus (sa demande :
//     « une vitrine complète obtient un bonus », d'abord ×1000 en euros fixes ; les montants fixes s'effaçaient
//     dès le début de partie, on a choisi le pourcentage ensemble).
//   - Les badges des lieux qui ne gagnent rien (l'école, la police, la prison, les pompiers, l'hôpital, la
//     bibliothèque, la ferme d'élevage, l'huilerie, le musée) et ceux de Clairbourg font monter les gains de
//     toute la ville : +0,5 % chacun (doublé aussi pour une vitrine complète).
//   - Le bonus passe par earn : il compte aussi dans les gains hors ligne.
//   - Des visiteurs (pour faire joli) flânent de vitrine en vitrine.

const (
	MusBadgePct = 0.02  // un badge : +2 % aux gains de son lieu
	MusTownPct  = 0.005 // un badge d'un lieu qui ne gagne rien : +0,5 % à toute la ville
	MusCols     = 6     // les vitrines : 6 par rangée
	MusCellW    = 1300.0
	MusCellH    = 760.0
	MusSlot     = 130.0 // une médaille dans sa vitrine
	MusPerRow   = 8     // médailles par rangée de vitrine
	MusX0       = 400.0 // le mur gauche des salles
	MusHallH    = 700.0 // le hall d'entrée (en bas)
	musPad      = 80.0
)

// MusVitrines : les vitrines, dans l'ordre de la carte, puis Clairbourg (après l'init de badges.go, qui
// ajoute les badges des lieux récents).
var MusVitrines []string

func init() { MusVitrines = musVitrines() }

func musVitrines() []string {
	has := map[string]bool{}
	for _, b := range Badges {
		has[b.Place] = true
	}
	var out []string
	for _, id := range MapOrder {
		if has[id] {
			out = append(out, id)
		}
	}
	return append(out, "mairie", "ville") // (la mairie : le veilleur et les objets du personnage)
}

// MusRows : les rangées de vitrines.
func MusRows() int { return (len(MusVitrines) + MusCols - 1) / MusCols }

// MusW : la largeur du lieu.
const MusW = MusX0*2 + MusCols*MusCellW

// MusBldY : le haut des salles ; MusBldY1 : le bas du hall (la porte).
func MusBldY() float64  { return MusBldY1() - MusHallH - float64(MusRows())*MusCellH - musPad }
func MusBldY1() float64 { return roadY - 260 }

// MusHall : le hall d'entrée, en bas (le guichet des badges).
func MusHall() Rect {
	return Rect{MusX0, MusBldY1() - MusHallH, MusCols * MusCellW, MusHallH}
}

// MusCell : la case de la vitrine k.
func MusCell(k int) Rect {
	c, r := k%MusCols, k/MusCols
	return Rect{MusX0 + float64(c)*MusCellW, MusBldY() + musPad + float64(r)*MusCellH, MusCellW, MusCellH}
}

// MusCount : les badges de la vitrine id (gagnés, en tout).
func (g *Game) MusCount(id string) (got, total int) {
	for _, b := range Badges {
		if b.Place == id {
			total++
			if g.Badges[b.ID] {
				got++
			}
		}
	}
	return
}

// musLen : le nombre de badges de la vitrine id.
func musLen(id string) int {
	n := 0
	for _, b := range Badges {
		if b.Place == id {
			n++
		}
	}
	return n
}

// MusCase : la vitrine k (le meuble vitré : 10 médailles par rangée).
func MusCase(k int) Rect {
	c := MusCell(k)
	rows := (musLen(MusVitrines[k]) + MusPerRow - 1) / MusPerRow
	h := float64(rows)*MusSlot + 40
	return Rect{c.C().X - (MusPerRow*MusSlot+40)/2, c.Y + 130, MusPerRow*MusSlot + 40, h}
}

// MusSlotAt : la place de la médaille i dans la vitrine k.
func MusSlotAt(k, i int) V {
	r := MusCase(k)
	return V{r.X + 20 + (float64(i%MusPerRow)+0.5)*MusSlot, r.Y + 20 + (float64(i/MusPerRow)+0.5)*MusSlot}
}

// MusLook : là où l'on regarde la vitrine k (devant elle, au milieu).
func MusLook(k int) V { r := MusCase(k); return V{r.C().X, r.Y + r.H + 70} }

// MusZone : la case devant la vitrine k (le joueur qui s'y arrête ouvre la page de ses badges).
func MusZone(k int) Rect { l := MusLook(k); return Rect{l.X - 110, l.Y - 45, 220, 110} }

// MusDesk : la case du guichet, dans le hall (la page de tous les badges).
func MusDesk() Rect { h := MusHall(); return Rect{h.C().X - 130, h.Y + 160, 260, 160} }

// MusDoorX : la porte d'entrée.
func MusDoorX() float64 { return MusHall().C().X }

// MusTown : ces badges-là comptent pour toute la ville (lieux qui ne gagnent rien, Clairbourg).
func (g *Game) MusTown(id string) bool {
	if id == "ville" || id == "musee" || id == "mairie" {
		return true
	}
	p := g.Place(id)
	return p == nil || !p.EarnsMoney()
}

// MusFull : la vitrine est complète.
func (g *Game) MusFull(id string) bool {
	a, b := g.MusCount(id)
	return b > 0 && a == b
}

// MusBonus : le bonus de la vitrine id (0,18 : +18 %), pour son lieu ou, si MusTown, pour toute la ville.
func (g *Game) MusBonus(id string) float64 {
	a, _ := g.MusCount(id)
	pct := MusBadgePct
	if g.MusTown(id) {
		pct = MusTownPct
	}
	f := float64(a) * pct
	if g.MusFull(id) {
		f *= 2
	}
	return f
}

// MusTownBonus : le bonus de toute la ville.
func (g *Game) MusTownBonus() float64 {
	f := 0.0
	for _, id := range MusVitrines {
		if g.MusTown(id) {
			f += g.MusBonus(id)
		}
	}
	return f
}

// MusFullCount : les vitrines complètes.
func (g *Game) MusFullCount() int {
	n := 0
	for _, id := range MusVitrines {
		if g.MusFull(id) {
			n++
		}
	}
	return n
}

// MusOff : (équilibrage, cmd/balance -sansmusee) le musée ne rapporte rien.
var MusOff bool

// museeMult : le multiplicateur des gains du lieu (mis en cache : recalculé quand un badge arrive).
func (g *Game) museeMult(place string) float64 {
	if MusOff {
		return 1
	}
	n := len(g.Badges)
	if g.musCache == nil || g.musN != n {
		g.musN = n
		g.musCache = map[string]float64{}
		town := 1 + g.MusTownBonus()
		g.musCache[""] = town
		for _, id := range MusVitrines {
			if !g.MusTown(id) {
				g.musCache[id] = (1 + g.MusBonus(id)) * town
			}
		}
	}
	if f, ok := g.musCache[place]; ok {
		return f
	}
	return g.musCache[""]
}

// MuseeMult : (affichage) le multiplicateur des gains du lieu.
func (g *Game) MuseeMult(place string) float64 { return g.museeMult(place) }

// ---------------------------------------------------------------- le lieu

// MusVisitor : un visiteur (pour faire joli).
type MusVisitor struct {
	Pos, Face V
	Moving    bool
	WalkT     float64
	Look      int // son apparence
	At        int // la vitrine qu'il regarde (-1 : il entre ou il sort)
	T         float64
	path      []V
	leaving   bool
}

// Musee : ce qui vit au musée.
type Musee struct {
	Vis    []*MusVisitor
	spawnT float64
	seed   int
}

func newMusee(g *Game) *Place {
	W := MusW
	p := &Place{ID: "musee", Name: "Le musée", W: W, H: roadY + 300, Top: MusBldY() - 200, g: g,
		rng: rand.New(rand.NewSource(511)), Rep: 3, Price: 0, SellMult: 1, MaxCust: 0, Owned: true}
	p.Mus = &Musee{}
	p.Gate = V{MusDoorX(), roadY + 40}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 350, roadY + 40}
	p.Inside = V{MusDoorX(), MusBldY1() - 120}
	p.RestSpot = p.Inside
	p.setupYardH(MusX0+650, MusBldY1()+60)
	return p
}

// MusVisitors : combien de visiteurs flânent (6, plus un tous les 10 badges ; 40 au plus).
func (g *Game) MusVisitors() int { return min(40, 6+len(g.Badges)/10) }

// musAisle : l'allée sous la rangée r (entre deux rangées de vitrines).
func musAisle(r int) float64 {
	return MusBldY() + musPad + float64(r+1)*MusCellH - 60
}

// musRoute : le chemin de a (sous la vitrine ka, ou -1 : la porte) à la vitrine kb (-1 : la porte), par les
// allées (sous chaque rangée) et les passages entre les colonnes.
func musRoute(a V, ka, kb int) []V {
	var out []V
	down := func(k int) float64 { // l'allée sous la vitrine k (ou le hall)
		if k < 0 {
			return MusHall().Y + 120
		}
		return musAisle(k / MusCols)
	}
	gapX := func(k int) float64 { // un passage entre deux colonnes, à gauche de la vitrine k
		if k < 0 {
			return MusDoorX()
		}
		return MusCell(k).X + 60
	}
	y0 := down(ka)
	out = append(out, V{a.X, y0})
	end := MusLook(max(kb, 0))
	if kb < 0 {
		end = V{MusDoorX(), roadY + 40}
	}
	if ka >= 0 && kb >= 0 && ka/MusCols == kb/MusCols {
		out = append(out, V{end.X, y0}, end)
		return out
	}
	x := gapX(kb)
	if ka >= 0 {
		x = gapX(ka)
	}
	out = append(out, V{x, y0})
	y1 := down(kb)
	out = append(out, V{x, y1}, V{end.X, y1}, end)
	return out
}

func (p *Place) stepMusee(dt float64, active bool) {
	g := p.g
	m := p.Mus
	if active && g.Player != nil {
		p.interact(g.Player, dt)
	}
	// les visiteurs : ils entrent un à un, regardent 3 à 6 vitrines, puis s'en vont
	m.spawnT -= dt
	if m.spawnT <= 0 && len(m.Vis) < g.MusVisitors() {
		m.spawnT = 2 + p.rng.Float64()*3
		m.seed++
		v := &MusVisitor{Pos: V{MusDoorX() + (p.rng.Float64()-0.5)*120, roadY + 40}, Face: V{0, -1}, Look: 3000 + m.seed*29, At: -1}
		v.T = float64(3 + p.rng.Intn(4)) // (combien de vitrines)
		k := p.rng.Intn(len(MusVitrines))
		v.path = musRoute(v.Pos, -1, k)
		v.At = k
		v.Moving = true
		m.Vis = append(m.Vis, v)
	}
	keep := m.Vis[:0]
	for _, v := range m.Vis {
		if v.Moving {
			if musWalk(v, dt) {
				v.Moving = false
				if v.leaving {
					continue // (il est sorti)
				}
				v.Face = V{0, -1}
				v.WalkT = 4 + p.rng.Float64()*6 // (le temps de regarder)
			}
			keep = append(keep, v)
			continue
		}
		v.WalkT -= dt
		if v.WalkT <= 0 {
			v.T--
			next := -1
			if v.T > 0 {
				// la vitrine d'à côté, le plus souvent ; parfois une autre au hasard
				next = v.At + 1 - 2*p.rng.Intn(2)
				if p.rng.Intn(4) == 0 || next < 0 || next >= len(MusVitrines) {
					next = p.rng.Intn(len(MusVitrines))
				}
			}
			v.path = musRoute(v.Pos, v.At, next)
			v.leaving = next < 0
			v.At = next
			v.Moving = true
		}
		keep = append(keep, v)
	}
	m.Vis = keep
}

// musWalk : un pas sur le chemin (vrai : arrivé).
func musWalk(v *MusVisitor, dt float64) bool {
	step := 170 * dt
	v.WalkT += dt
	for step > 0 && len(v.path) > 0 {
		d := v.path[0].Sub(v.Pos)
		l := d.Len()
		if l <= step {
			v.Pos = v.path[0]
			v.path = v.path[1:]
			step -= l
			continue
		}
		v.Face = d.Mul(1 / l)
		v.Pos = v.Pos.Add(v.Face.Mul(step))
		step = 0
	}
	return len(v.path) == 0
}

// musShowcase : (captures) des badges au hasard, pour remplir les vitrines.
func (g *Game) MusShowcase(frac float64) {
	r := rand.New(rand.NewSource(5))
	for _, b := range Badges {
		if r.Float64() < frac || b.Place == "ferme" || b.Place == "boulangerie" {
			g.Badges[b.ID] = true
		}
	}
}
