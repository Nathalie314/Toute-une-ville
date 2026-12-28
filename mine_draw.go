package main

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// La mine (sim/mine.go) : la falaise et ses grottes, les rails (doubles voies, aiguillages,
// ponts), les foreuses, les wagonnets, les fonderies, la laverie, l'entrepôt, le train de la ville.

// mineOreCol : la couleur de chaque minerai (le tas, le chargement du wagonnet, l'enseigne).
var mineOreCol = map[string]uint32{"charbon": 0x2e2e33, "fer": 0x8f5a44, "cuivre": 0xc4743c, "argent": 0xbfc7cf, "or": 0xe0b53a, "platine": 0xdfe4ea,
	"topaze": 0xf2b22e, "obsidienne": 0x2a2530, "jade": 0x2f5fc8, "emeraude": 0x14a05a, "rubis": 0xd3203f, "diamant": 0xcfeeff}

// ---------------------------------------------------------------- les objets

// drawItemMine : minerais, lingots, pierres (faux si ce n'en est pas un).
func drawItemMine(dst *ebiten.Image, it sim.Item, x, y, r float64) bool {
	rock := func(base, speck uint32) {
		polygon(dst, []V{{X: x - r*0.85, Y: y + r*0.35}, {X: x - r*0.55, Y: y - r*0.55}, {X: x + r*0.1, Y: y - r*0.8},
			{X: x + r*0.8, Y: y - r*0.35}, {X: x + r*0.85, Y: y + r*0.45}, {X: x + r*0.2, Y: y + r*0.8}, {X: x - r*0.5, Y: y + r*0.7}}, rgb(base))
		polygon(dst, []V{{X: x - r*0.55, Y: y - r*0.55}, {X: x + r*0.1, Y: y - r*0.8}, {X: x + r*0.8, Y: y - r*0.35}, {X: x + r*0.05, Y: y - r*0.2}}, shade(base, 1.25))
		for k, d := range [][2]float64{{-0.35, 0.1}, {0.3, 0.2}, {0.05, 0.5}, {0.45, -0.2}} {
			circle(dst, x+d[0]*r, y+d[1]*r, r*(0.12+0.03*float64(k%2)), rgb(speck))
		}
	}
	ingot := func(c uint32) {
		polygon(dst, []V{{X: x - r*0.95, Y: y + r*0.45}, {X: x - r*0.6, Y: y - r*0.35}, {X: x + r*0.6, Y: y - r*0.35}, {X: x + r*0.95, Y: y + r*0.45}}, rgb(c))
		polygon(dst, []V{{X: x - r*0.6, Y: y - r*0.35}, {X: x + r*0.6, Y: y - r*0.35}, {X: x + r*0.45, Y: y - r*0.05}, {X: x - r*0.45, Y: y - r*0.05}}, shade(c, 1.3))
		line(dst, x-r*0.5, y+r*0.2, x+r*0.1, y+r*0.2, r*0.08, shade(c, 1.45))
	}
	raw := func(c uint32) { // une pierre brute : un caillou gris avec un cristal qui dépasse
		rock(0x8d877d, 0x6f6a62)
		polygon(dst, []V{{X: x - r*0.2, Y: y + r*0.1}, {X: x, Y: y - r*0.65}, {X: x + r*0.3, Y: y - r*0.45}, {X: x + r*0.35, Y: y + r*0.15}}, rgb(c))
		polygon(dst, []V{{X: x - r*0.05, Y: y - r*0.55}, {X: x + r*0.1, Y: y - r*0.6}, {X: x + r*0.12, Y: y - r*0.1}, {X: x - r*0.05, Y: y}}, rgba(0xffffff, 0.45))
	}
	cut := func(c uint32, round bool) { // une pierre pure, taillée
		if round { // (un cabochon : plus utilisé depuis que le saphir a remplacé le jade)
			ellipse(dst, x, y, r*0.85, r*0.65, rgb(c))
			ellipse(dst, x-r*0.2, y-r*0.2, r*0.35, r*0.22, rgba(0xffffff, 0.45))
			return
		}
		pts := []V{{X: x - r*0.85, Y: y - r*0.25}, {X: x - r*0.45, Y: y - r*0.7}, {X: x + r*0.45, Y: y - r*0.7}, {X: x + r*0.85, Y: y - r*0.25}, {X: x, Y: y + r*0.85}}
		polygon(dst, pts, rgb(c))
		polygon(dst, []V{{X: x - r*0.85, Y: y - r*0.25}, {X: x - r*0.45, Y: y - r*0.7}, {X: x + r*0.45, Y: y - r*0.7}, {X: x + r*0.85, Y: y - r*0.25}}, shade(c, 1.3))
		line(dst, x-r*0.85, y-r*0.25, x+r*0.85, y-r*0.25, r*0.06, shade(c, 0.75))
		line(dst, x-r*0.3, y-r*0.25, x, y+r*0.85, r*0.05, shade(c, 0.8))
		line(dst, x+r*0.3, y-r*0.25, x, y+r*0.85, r*0.05, shade(c, 0.8))
		circle(dst, x-r*0.3, y-r*0.45, r*0.1, rgba(0xffffff, 0.8))
	}
	switch it {
	case sim.Charbon:
		for k, d := range [][3]float64{{-0.35, 0.25, 0.5}, {0.35, 0.3, 0.45}, {0, -0.2, 0.55}} {
			circle(dst, x+d[0]*r, y+d[1]*r, d[2]*r, rgb(0x2a2a2e))
			circle(dst, x+d[0]*r-d[2]*r*0.3, y+d[1]*r-d[2]*r*0.3, d[2]*r*0.3, rgba(0x8a8a99, 0.5+0.1*float64(k)))
		}
	case sim.MineraiFer:
		rock(0x7a5a4c, 0xb0563a)
	case sim.MineraiCuivre:
		rock(0x6f6a62, 0xd9823c)
	case sim.MineraiOr:
		rock(0x6f6a62, 0xf2cf4a)
	case sim.MineraiArgent:
		rock(0x66625c, 0xe4e9ee)
	case sim.LingotArgent:
		ingot(0xc7cfd6)
	case sim.LingotFer:
		ingot(0x9aa4ae)
	case sim.LingotCuivre:
		ingot(0xc9763a)
	case sim.LingotOr:
		ingot(0xe8b930)
	case sim.MineraiPlatine: // (28/12/2026) des reflets blanc bleuté
		rock(0x5e6168, 0xeef2f8)
	case sim.LingotPlatine:
		ingot(0xe2e6ee)
	case sim.TopazeBrut:
		raw(0xf2b22e)
	case sim.Topaze:
		cut(0xf5b52a, false)
	case sim.ObsidienneBrute:
		raw(0x2a2530)
	case sim.Obsidienne:
		cut(0x2a2530, false)
	case sim.SaphirBrut:
		raw(0x2f5fc8)
	case sim.EmeraudeBrute:
		raw(0x14a05a)
	case sim.RubisBrut:
		raw(0xd3203f)
	case sim.DiamantBrut:
		raw(0xcfeeff)
	case sim.Saphir:
		cut(0x2552c0, false)
	case sim.Emeraude:
		cut(0x0f9a52, false)
	case sim.Rubis:
		cut(0xd3203f, false)
	case sim.Diamant:
		cut(0xd8f2ff, false)
	default:
		return false
	}
	return true
}

// ---------------------------------------------------------------- le sol

// mineRails : deux rails sur des traverses, le long d'un trajet.
func mineRails(dst *ebiten.Image, pts []V, col uint32) {
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		d := b.Sub(a)
		l := d.Len()
		if l < 1 {
			continue
		}
		u := d.Mul(1 / l)
		n := V{X: -u.Y, Y: u.X}
		for s := 0.0; s <= l; s += 26 {
			c := a.Add(u.Mul(s))
			line(dst, c.X-n.X*17, c.Y-n.Y*17, c.X+n.X*17, c.Y+n.Y*17, 7, rgb(0x6b4a2e))
		}
	}
	for _, off := range []float64{-10, 10} {
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			d := b.Sub(a)
			l := d.Len()
			if l < 1 {
				continue
			}
			n := V{X: -d.Y / l, Y: d.X / l}
			line(dst, a.X+n.X*off, a.Y+n.Y*off, b.X+n.X*off, b.Y+n.Y*off, 4, rgb(col))
		}
	}
}

// mineBallast : le lit de gravier sous une voie.
func mineBallast(dst *ebiten.Image, pts []V) {
	for i := 1; i < len(pts); i++ {
		line(dst, pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, 72, rgb(0x938a7c))
	}
	for i := 1; i < len(pts); i++ {
		line(dst, pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, 60, rgb(0xa8a094))
	}
	for _, q := range pts {
		circle(dst, q.X, q.Y, 36, rgb(0x938a7c))
		circle(dst, q.X, q.Y, 30, rgb(0xa8a094))
	}
}

// mineProp : un objet posé au sol (0 : caisses, 1 : tonneaux, 2 : bois d'étai, 3 : lampadaire, 4 : rochers).
func mineProp(dst *ebiten.Image, kind int, x, y, t float64) {
	switch kind {
	case 0:
		for k, d := range [][3]float64{{-34, 0, 56}, {30, 6, 48}, {-6, -40, 44}} {
			rect(dst, x+d[0]-d[2]/2+6, y+d[1]-d[2]/2+8, d[2], d[2], rgba(0x000000, 0.18))
			rect(dst, x+d[0]-d[2]/2, y+d[1]-d[2]/2, d[2], d[2], shade(0xb07a44, 1-0.08*float64(k)))
			strokeRect(dst, x+d[0]-d[2]/2, y+d[1]-d[2]/2, d[2], d[2], 3, rgb(0x7a4f28))
			line(dst, x+d[0]-d[2]/2, y+d[1]-d[2]/2, x+d[0]+d[2]/2, y+d[1]+d[2]/2, 3, rgb(0x7a4f28))
		}
	case 1:
		for k, d := range [][2]float64{{-30, 0}, {14, 8}, {-8, -34}} {
			circle(dst, x+d[0]+5, y+d[1]+7, 24, rgba(0x000000, 0.18))
			circle(dst, x+d[0], y+d[1], 24, shade(0x8a5a32, 1-0.07*float64(k)))
			ring(dst, x+d[0], y+d[1], 18, 3, rgb(0x55606a))
			circle(dst, x+d[0], y+d[1], 7, rgb(0x6a4424))
		}
	case 2:
		for k := 0; k < 4; k++ {
			yy := y - float64(k)*16
			rect(dst, x-80+float64(k%2)*8, yy, 160, 14, shade(0xa8763e, 1-0.05*float64(k)))
			circle(dst, x-80+float64(k%2)*8, yy+7, 7, rgb(0xd8b07a))
		}
	case 3:
		ellipse(dst, x, y, 60, 22, rgba(0xffd36b, 0.12+0.04*math.Sin(t*2+x)))
		rect(dst, x-5, y-110, 10, 110, rgb(0x3e4650))
		line(dst, x, y-110, x+26, y-118, 5, rgb(0x3e4650))
		circle(dst, x+30, y-112, 11, rgb(0xffd36b))
		circle(dst, x+30, y-112, 18, rgba(0xffd36b, 0.25))
	case 4:
		for k, d := range [][3]float64{{-30, 4, 30}, {18, 10, 22}, {0, -18, 18}} {
			polygon(dst, []V{{X: x + d[0] - d[2], Y: y + d[1] + d[2]*0.5}, {X: x + d[0] - d[2]*0.6, Y: y + d[1] - d[2]*0.6},
				{X: x + d[0] + d[2]*0.4, Y: y + d[1] - d[2]*0.8}, {X: x + d[0] + d[2], Y: y + d[1] + d[2]*0.4}}, shade(0x8d877d, 1-0.08*float64(k)))
		}
	}
}

// mineSwitch : un aiguillage (le boîtier et son levier).
func mineSwitch(dst *ebiten.Image, x, y float64, right bool) {
	dx := -70.0
	if right {
		dx = 70
	}
	roundRect(dst, x+dx-16, y-14, 32, 28, 6, rgb(0x4a5560))
	line(dst, x+dx, y, x+dx+8, y-26, 5, rgb(0xd33a2a))
	circle(dst, x+dx+8, y-26, 6, rgb(0xf2f2f2))
}

func (g *game) mineGround(dst *ebiten.Image, p *sim.Place, tl, br V) {
	t := g.t
	// le terrain de la mine : de la terre battue et du gravier
	rect(dst, 260, sim.MineCaveY1-40, sim.MineW-360, sim.MineGareY+40-(sim.MineCaveY1-40), rgb(0xc2ad8a))
	for x := math.Floor(math.Max(260, tl.X)/120) * 120; x < math.Min(sim.MineW-100, br.X); x += 120 {
		for y := math.Floor(math.Max(sim.MineCaveY1, tl.Y)/120) * 120; y < math.Min(sim.MineGareY, br.Y); y += 120 {
			i, j := int(x/120), int(y/120)
			circle(dst, x+hash2(i, j, 31)*120, y+hash2(i, j, 32)*120, 4+6*hash2(i, j, 33), rgba(0x8f7a5a, 0.45))
		}
	}
	// la falaise et les grottes
	top := sim.MineTop - 300
	rect(dst, 120, top, sim.MineW-160, sim.MineCaveY1+20-top, rgb(0x7d7268))
	for x := math.Floor(math.Max(120, tl.X)/180) * 180; x < math.Min(sim.MineW-40, br.X); x += 180 {
		for y := math.Floor(math.Max(top, tl.Y)/150) * 150; y < math.Min(sim.MineCaveY1, br.Y); y += 150 {
			i, j := int(x/180), int(y/150)
			c := uint32(0x6a6058)
			if hash2(i, j, 41) > 0.5 {
				c = 0x958a7e
			}
			polygon(dst, []V{{X: x + 20, Y: y + 30}, {X: x + 90 + 40*hash2(i, j, 42), Y: y + 10}, {X: x + 160, Y: y + 70}, {X: x + 70, Y: y + 120}}, rgba(c, 0.6))
		}
	}
	rect(dst, 120, sim.MineCaveY1, sim.MineW-160, 26, rgb(0x5c524a)) // (le pied de la falaise)
	for i := range sim.MineOres {
		o := &sim.MineOres[i]
		c := sim.MineCave(i)
		open := p.MineSrcOpen(i, 0)
		// l'entrée, en arc ; dedans, le sol éclairé par des lampes
		polygon(dst, []V{{X: c.X, Y: c.Y + c.H}, {X: c.X, Y: c.Y + 160}, {X: c.X + 120, Y: c.Y + 30}, {X: c.X + c.W - 120, Y: c.Y + 30}, {X: c.X + c.W, Y: c.Y + 160}, {X: c.X + c.W, Y: c.Y + c.H}}, rgb(0x2e2925))
		polygon(dst, []V{{X: c.X + 30, Y: c.Y + c.H}, {X: c.X + 30, Y: c.Y + 180}, {X: c.X + 140, Y: c.Y + 70}, {X: c.X + c.W - 140, Y: c.Y + 70}, {X: c.X + c.W - 30, Y: c.Y + 180}, {X: c.X + c.W - 30, Y: c.Y + c.H}}, rgb(0x4a4038))
		rect(dst, c.X+30, c.Y+c.H-260, c.W-60, 260, rgb(0x6b5c4c))
		// les étais en bois
		for _, dx := range []float64{40, c.W - 70} {
			rect(dst, c.X+dx, c.Y+150, 30, c.H-150, rgb(0x8a5a32))
		}
		rect(dst, c.X+40, c.Y+130, c.W-80, 30, rgb(0x8a5a32))
		// des filons de la couleur du minerai dans la roche du fond
		col := mineOreCol[o.ID]
		for k := 0; k < 7; k++ {
			x := c.X + 100 + hash2(i, k, 51)*(c.W-200)
			y := c.Y + 110 + hash2(i, k, 52)*160
			polygon(dst, []V{{X: x, Y: y}, {X: x + 18, Y: y - 10}, {X: x + 30, Y: y + 6}, {X: x + 10, Y: y + 16}}, rgb(col))
		}
		// les pointes de roche sous la voûte, des cailloux au sol
		for k := 0; k < 10; k++ {
			x := c.X + 150 + float64(k)*(c.W-300)/9
			l := 18 + 22*hash2(i, k, 53)
			polygon(dst, []V{{X: x - 12, Y: c.Y + 68}, {X: x + 12, Y: c.Y + 68}, {X: x + 2, Y: c.Y + 68 + l}}, rgb(0x2e2925))
		}
		for k := 0; k < 8; k++ {
			circle(dst, c.X+70+hash2(i, k, 54)*(c.W-140), c.Y+c.H-30-hash2(i, k, 55)*200, 5+5*hash2(i, k, 56), rgba(0x4a3e32, 0.8))
		}
		if open {
			line(dst, c.X+70, c.Y+165, c.X+c.W-70, c.Y+165, 2, rgb(0x2a2420)) // (le câble des lampes)
			for k := 0; k < 3; k++ {                                          // les lampes
				lx := c.X + 160 + float64(k)*(c.W-320)/2
				ellipse(dst, lx, c.Y+178, 60, 26, rgba(0xffd36b, 0.18+0.05*math.Sin(t*3+float64(k))))
				circle(dst, lx, c.Y+172, 9, rgb(0xffd36b))
			}
		}
		// l'enseigne au-dessus
		sx, sy := c.C().X, c.Y-40
		roundRect(dst, sx-150, sy-28, 300, 56, 12, rgb(0x5b3a22))
		roundRect(dst, sx-144, sy-22, 288, 44, 10, rgb(col))
		txt := uint32(0xffffff)
		if o.ID == "diamant" || o.ID == "or" || o.ID == "argent" || o.ID == "platine" {
			txt = 0x3a2a10
		}
		say(dst, tr.F("{a}", "a", strings.ToUpper(tr.T(o.Name))), sx, sy, 26, true, 0, rgb(txt))
	}
	// sous chaque foreuse, un petit tapis descend le minerai jusqu'au wagonnet
	for i := range sim.MineOres {
		o := &sim.MineOres[i]
		for k := 0; k < 3; k++ {
			if !p.MineSrcOpen(i, k) {
				continue
			}
			x := sim.MineSrcX(i, k)
			y0, y1 := sim.MineSrcY+115, sim.MineLoadY-34
			rect(dst, x-26, y0, 52, y1-y0, rgb(0x3a3d42))
			rect(dst, x-19, y0, 38, y1-y0, rgb(0x55595f))
			for _, yy := range []float64{y0 + 60, y1 - 50} { // (les pieds)
				rect(dst, x-34, yy, 8, 26, rgb(0x2a2d32))
				rect(dst, x+26, yy, 8, 26, rgb(0x2a2d32))
			}
			src := p.MineSource(i, k)
			run := p.MineDrillOn(i, k) && src.Pile > 0
			ph := 0.0
			if run {
				ph = math.Mod(t*70, 24)
			}
			for yy := y0 + ph; yy < y1; yy += 24 {
				line(dst, x-19, yy, x+19, yy, 2, rgba(0x222428, 0.8))
			}
			if run {
				for yy := y0 + math.Mod(t*70, 60); yy < y1-6; yy += 60 {
					circle(dst, x-4, yy, 7, rgb(mineOreCol[o.ID]))
					circle(dst, x+6, yy+12, 5, rgb(mineOreCol[o.ID]))
				}
			}
			polygon(dst, []V{{X: x - 30, Y: y1}, {X: x + 30, Y: y1}, {X: x + 18, Y: y1 + 18}, {X: x - 18, Y: y1 + 18}}, rgb(0x2a2d32)) // (la goulotte)
		}
	}
	// des objets au sol, entre les voies (jamais sur un rail ni sur une case d'achat)
	for i := 0; i < len(sim.MineOres)-1; i++ {
		mx := sim.MineGX(i) + 550
		mineProp(dst, 3, mx-40, -560, t)
		mineProp(dst, i%3, mx+30, -760, t)
		mineProp(dst, 4, mx, -80, t)
		if i < 3 {
			mineProp(dst, (i+1)%3, mx, 300, t)
		}
		mineProp(dst, 3, mx+60, 640, t)
		mineProp(dst, (i+2)%3, mx-20, 1100, t)
	}
	mineProp(dst, 2, 560, -700, t)
	mineProp(dst, 1, 520, 200, t)
	mineProp(dst, 4, 600, 900, t)
	// les bâtiments du bas : leur dalle
	lav := sim.MineLaverie()
	if p.MineAnyGem() {
		roundRect(dst, lav.X+14, lav.Y+16, lav.W, lav.H, 20, rgba(0x000000, 0.18))
		roundRect(dst, lav.X, lav.Y, lav.W, lav.H, 20, rgb(0x9fb6c2))
		for x := lav.X + 80; x < lav.X+lav.W; x += 80 { // (le carrelage)
			line(dst, x, lav.Y+24, x, lav.Y+lav.H, 1.5, rgba(0x7f98a6, 0.6))
		}
		for y := lav.Y + 104; y < lav.Y+lav.H; y += 80 {
			line(dst, lav.X, y, lav.X+lav.W, y, 1.5, rgba(0x7f98a6, 0.6))
		}
		strokeRect(dst, lav.X, lav.Y, lav.W, lav.H, 6, rgb(0x5f7f90))
		rect(dst, lav.X, lav.Y, lav.W, 24, rgb(0x5f7f90))
		say(dst, "LAVERIE", lav.C().X, lav.Y+12, 20, true, 0, rgb(0xffffff))
	}
	// les tapis roulants (de la machine à l'entrepôt) et les rampes vers le train
	for i := 1; i < len(sim.MineOres); i++ {
		o := &sim.MineOres[i]
		m := p.Station(o.Mach)
		if m == nil || !m.Built {
			continue
		}
		gx := sim.MineGX(i)
		y0, y1 := m.Body.Y+m.Body.H, sim.MineStoreY+20
		rect(dst, gx-40, y0, 80, y1-y0, rgb(0x3a3d42))
		rect(dst, gx-32, y0, 64, y1-y0, rgb(0x55595f))
		ph := math.Mod(t*110, 30)
		for y := y0 + ph; y < y1; y += 30 {
			line(dst, gx-32, y, gx+32, y, 2, rgba(0x222428, 0.8))
		}
		for _, it := range p.MineBelt(o.Mach) {
			drawItem(dst, o.Out, gx, y0+it, 18)
		}
	}
	// les rails : d'abord la ligne du charbon, puis les ponts par-dessus, puis les autres voies
	rails := func(i int) {
		if !p.MineSrcOpen(i, 0) {
			return
		}
		main, _ := sim.MineRouteMain(i)
		mineRails(dst, main, 0xb9c2cc)
		for k := 0; k < 3; k++ {
			if !p.MineSrcOpen(i, k) {
				continue
			}
			a, b := sim.MineSpur(i, k)
			mineRails(dst, a, 0xb9c2cc)
			mineRails(dst, b, 0xb9c2cc)
			sx := sim.MineSrcX(i, k)
			rect(dst, sx-40, sim.MineLoadY-18, 80, 12, rgb(0x6b4a2e)) // (le butoir devant la source)
		}
		gx := sim.MineGX(i)
		mineSwitch(dst, gx-sim.MineLaneDX, sim.MineJoinY-40, false)
		mineSwitch(dst, gx+sim.MineLaneDX, sim.MineJoinY-40, true)
	}
	for i := range sim.MineOres { // d'abord tout le gravier, puis les rails par-dessus
		if !p.MineSrcOpen(i, 0) {
			continue
		}
		main, _ := sim.MineRouteMain(i)
		mineBallast(dst, main)
		for k := 0; k < 3; k++ {
			if p.MineSrcOpen(i, k) {
				a, b := sim.MineSpur(i, k)
				mineBallast(dst, a)
				mineBallast(dst, b)
			}
		}
	}
	rails(0)
	if p.MineSrcOpen(0, 0) {
		for i := 1; i < sim.MinePlat; i++ { // (fer, cuivre, argent, or : la ligne passe sous leurs voies)
			if !p.MineSrcOpen(i, 0) {
				continue
			}
			gx := sim.MineGX(i)
			y0, y1 := sim.MineCoalR-70, sim.MineCoalA+70
			// le pont : un tablier de bois sur deux poutres d'acier
			rect(dst, gx-70, y0+16, 140, y1-y0-32, rgba(0x000000, 0.25))
			rect(dst, gx-62, y0, 124, y1-y0, rgb(0x8a6a44))
			for y := y0; y < y1; y += 22 {
				line(dst, gx-62, y, gx+62, y, 2, rgba(0x5a4028, 0.7))
			}
			rect(dst, gx-70, y0, 10, y1-y0, rgb(0x4a5560))
			rect(dst, gx+60, y0, 10, y1-y0, rgb(0x4a5560))
		}
		// les trémies à charbon et leur goulotte vers chaque fonderie
		for i := 1; i <= sim.MinePlat; i++ {
			m := p.Station(sim.MineOres[i].Mach)
			if m == nil || !m.Built {
				continue
			}
			hx := sim.MineGX(i) - sim.MineCoalDX
			rect(dst, hx-16, sim.MineCoalA+20, 32, m.Body.Y-(sim.MineCoalA+20)+40, rgb(0x5a5d62))
			polygon(dst, []V{{X: hx - 60, Y: sim.MineCoalR - 30}, {X: hx + 60, Y: sim.MineCoalR - 30}, {X: hx + 26, Y: sim.MineCoalA + 30}, {X: hx - 26, Y: sim.MineCoalA + 30}}, rgba(0x3a3a3e, 0.55))
			for k := 0; k < 5; k++ {
				line(dst, hx-50+float64(k)*25, sim.MineCoalR-24, hx-50+float64(k)*25, sim.MineCoalA+20, 2, rgba(0x222222, 0.5))
			}
		}
	}
	for i := 1; i < len(sim.MineOres); i++ {
		rails(i)
	}
	// le train de la ville : la voie, le quai, la gare
	ry := sim.MineTrainY
	rect(dst, tl.X-10, ry-44, br.X-tl.X+20, 88, rgb(0x9a8f80))
	mineRails(dst, []V{{X: tl.X - 40, Y: ry}, {X: br.X + 40, Y: ry}}, 0xc7ced6)
	gx1, gx2 := sim.MineGX(1)-320, sim.MineGX(2)+320
	rect(dst, gx1, sim.MineGareY, gx2-gx1, ry-44-sim.MineGareY, rgb(0xd8d2c4))
	rect(dst, gx1, ry-56, gx2-gx1, 12, rgb(0xf2d34a))
	// l'auvent du quai : des poteaux et un toit de verre
	for x := gx1 + 480; x < gx2-40; x += 220 {
		rect(dst, x-5, sim.MineGareY+6, 10, ry-60-sim.MineGareY, rgb(0x3e4650))
	}
	rect(dst, gx1+440, sim.MineGareY-6, gx2-gx1-470, 22, rgba(0x9fc6dc, 0.75))
	rect(dst, gx1+440, sim.MineGareY+12, gx2-gx1-470, 4, rgb(0x3e4650))
	// le bâtiment de la gare : briques, toit, horloge, deux fenêtres
	roundRect(dst, gx1+52, sim.MineGareY-138, 360, 150, 14, rgba(0x000000, 0.2))
	roundRect(dst, gx1+40, sim.MineGareY-150, 360, 150, 14, rgb(0xb5523a))
	polygon(dst, []V{{X: gx1 + 20, Y: sim.MineGareY - 150}, {X: gx1 + 220, Y: sim.MineGareY - 230}, {X: gx1 + 420, Y: sim.MineGareY - 150}}, rgb(0x6a3a2a))
	circle(dst, gx1+220, sim.MineGareY-178, 22, rgb(0xfdf6e6))
	ring(dst, gx1+220, sim.MineGareY-178, 22, 3, rgb(0x3a2a1a))
	line(dst, gx1+220, sim.MineGareY-178, gx1+220, sim.MineGareY-192, 3, rgb(0x3a2a1a))
	line(dst, gx1+220, sim.MineGareY-178, gx1+230, sim.MineGareY-174, 3, rgb(0x3a2a1a))
	roundRect(dst, gx1+60, sim.MineGareY-136, 320, 46, 10, rgb(0xfdf6e6))
	say(dst, "Gare de la mine", gx1+220, sim.MineGareY-113, 22, true, 0, rgb(0x6a3a2a))
	for _, wx := range []float64{gx1 + 110, gx1 + 330} {
		roundRect(dst, wx-30, sim.MineGareY-74, 60, 56, 8, rgb(0xbfe0ff))
		line(dst, wx, sim.MineGareY-74, wx, sim.MineGareY-18, 3, rgb(0x6a3a2a))
	}
	roundRect(dst, gx1+196, sim.MineGareY-74, 48, 74, 6, rgb(0x6a3a2a))
	// la route, et l'enseigne de la mine
	g.mineBijGround(dst, p, tl, br)   // (12/12 : à la place de la route, la seconde voie : le train des bijoux)
	g.mineBricoGround(dst, p, tl, br) // (24/12 : la troisième voie, sous le chemin des pompiers)
	mineFireRoad(dst)
	roundRect(dst, sim.MineGX(0)-170, sim.MineGareY-150, 340, 60, 12, rgb(0x5b3a22))
	say(dst, "LA MINE", sim.MineGX(0), sim.MineGareY-120, 30, true, 0, rgb(0xffd36b))
}

// ---------------------------------------------------------------- les bâtiments

// drawMineStation : les fonderies, les machines de la laverie, l'entrepôt (vrai si dessiné).
func (g *game) drawMineStation(dst *ebiten.Image, p *sim.Place, s *sim.Station) bool {
	t := g.t
	b := s.Body
	switch {
	case strings.HasPrefix(s.ID, "src_"):
		return true // (les foreuses : mineDrawables)
	case s.ID == "commande":
		// le tableau de la gare : la commande spéciale de la ville, que le train emporte
		o := g.sim.Order
		if o == nil || o.At != p.ID {
			return true
		}
		x, y := b.C().X, b.Y
		rect(dst, x-80, y+60, 10, 80, rgb(0x3e4650))
		rect(dst, x+70, y+60, 10, 80, rgb(0x3e4650))
		roundRect(dst, x-120, y-30, 240, 40+36*float64(len(o.Lines)), 12, rgb(0x2b5fa8))
		sayFit(dst, "Commande de la ville", x, y-10, 18, true, 0, 220, rgb(0xffffff))
		for i, l := range o.Lines {
			ly := y + 24 + 36*float64(i)
			drawItem(dst, l.It, x-70, ly, 16)
			c := rgb(0xffffff)
			if l.Got >= l.N {
				c = rgb(0x8be08b)
			}
			say(dst, itoa(l.Got)+" / "+itoa(l.N), x-44, ly, 20, true, -1, c)
		}
		return true
	case strings.HasPrefix(s.ID, "fonderie_"):
		// briques, une haute cheminée, la bouche du four
		roundRect(dst, b.X+14, b.Y+40, b.W, b.H-20, 12, rgba(0x000000, 0.2))
		roundRect(dst, b.X, b.Y+30, b.W, b.H-30, 10, rgb(0x9b4a34))
		for y := b.Y + 50; y < b.Y+b.H-10; y += 24 {
			off := 0.0
			if int((y-b.Y)/24)%2 == 0 {
				off = 22
			}
			for x := b.X + off; x < b.X+b.W-10; x += 44 {
				strokeRect(dst, x, y, 44, 24, 1.5, rgba(0x6e2f20, 0.5))
			}
		}
		rect(dst, b.X-10, b.Y+20, b.W+20, 26, rgb(0x5a3a30))
		cx := b.X + b.W - 90
		rect(dst, cx, b.Y-170, 56, 200, rgb(0x7a3a2a))
		rect(dst, cx-6, b.Y-178, 68, 16, rgb(0x4a2a20))
		if s.Working {
			for k := 0; k < 4; k++ {
				ph := math.Mod(t*0.6+float64(k)/4, 1)
				circle(dst, cx+28+math.Sin(ph*5+float64(k))*14, b.Y-190-ph*170, 16+ph*30, rgba(0x5a5a5a, 0.55*(1-ph)))
			}
		}
		// deux fenêtres qui rougeoient quand le four tourne
		for _, wx := range []float64{b.X + b.W*0.28, b.X + b.W*0.72} {
			roundRect(dst, wx-26, b.Y+70, 52, 64, 26, rgb(0x3a1a12))
			c := rgba(0xff8a2a, 0.25)
			if s.Working {
				c = rgba(0xffa040, 0.6+0.15*math.Sin(t*5+wx))
			}
			roundRect(dst, wx-20, b.Y+76, 40, 56, 20, c)
			line(dst, wx, b.Y+76, wx, b.Y+132, 3, rgb(0x3a1a12))
		}
		fx, fy := b.C().X-80, b.Y+b.H-150
		roundRect(dst, fx, fy, 160, 120, 60, rgb(0x2a1a14))
		glow := 0.35
		if s.Working {
			glow = 0.75 + 0.2*math.Sin(t*7)
		}
		roundRect(dst, fx+14, fy+14, 132, 100, 50, rgba(0xff8a2a, glow))
		roundRect(dst, fx+40, fy+40, 80, 70, 35, rgba(0xffd36b, glow))
		// la poche de métal fondu, à droite du four : elle verse dans la lingotière
		px, py := fx+200, fy+50
		line(dst, px-30, py-40, px+30, py-40, 6, rgb(0x3e4650))
		line(dst, px, py-40, px, py-20, 4, rgb(0x3e4650))
		polygon(dst, []V{{X: px - 26, Y: py - 20}, {X: px + 26, Y: py - 20}, {X: px + 18, Y: py + 22}, {X: px - 18, Y: py + 22}}, rgb(0x4a4f56))
		ellipse(dst, px, py-20, 26, 8, rgb(0xff9a3a))
		rect(dst, px-34, py+48, 68, 22, rgb(0x3e4650))
		if s.Working {
			line(dst, px-20, py-14, px-24, py+48, 5, rgba(0xffb347, 0.85+0.1*math.Sin(t*11)))
			rect(dst, px-30, py+50, 60, 8, rgba(0xff8a2a, 0.8))
		}
		// le minerai et le charbon qui attendent, sur une plaque lisible
		ore := s.Inputs[0]
		roundRect(dst, b.X+18, b.Y+b.H-118, 104, 92, 12, rgba(0x2b2140, 0.8))
		drawItem(dst, ore, b.X+44, b.Y+b.H-94, 20)
		say(dst, itoa(s.Buf[ore]), b.X+68, b.Y+b.H-94, 20, true, -1, rgb(0xffffff))
		drawItem(dst, sim.Charbon, b.X+44, b.Y+b.H-50, 20)
		say(dst, itoa(s.Buf[sim.Charbon]), b.X+68, b.Y+b.H-50, 20, true, -1, rgb(0xffffff))
		if s.Buf[sim.Charbon] == 0 {
			roundRect(dst, b.C().X-120, b.Y-60, 240, 40, 12, rgba(0x2b2140, 0.85))
			say(dst, "Plus de charbon !", b.C().X, b.Y-40, 18, true, 0, rgb(0xffd36b))
		}
		sign(dst, b.C().X, b.Y+b.H+28, s.Name)
		return true
	case strings.HasPrefix(s.ID, "laverie_"):
		// le trommel : un tambour qui tourne sous l'eau, un tamis dessous
		i := mineOreIdx(s.ID)
		col := mineOreCol[sim.MineOres[i].ID]
		roundRect(dst, b.X+10, b.Y+52, b.W, b.H-40, 16, rgba(0x000000, 0.2))
		roundRect(dst, b.X, b.Y+40, b.W, b.H-40, 16, rgb(0x6f8794))
		// le bac d'eau (ses vaguelettes) et le tamis au-dessus
		roundRect(dst, b.X+20, b.Y+b.H-90, b.W-40, 60, 12, rgba(0x6fb7e6, 0.85))
		for k := 0; k < 5; k++ {
			wx := b.X + 50 + float64(k)*(b.W-100)/4
			line(dst, wx-16, b.Y+b.H-60+3*math.Sin(t*3+float64(k)), wx+16, b.Y+b.H-60-3*math.Sin(t*3+float64(k)), 3, rgba(0xffffff, 0.45))
		}
		for x := b.X + 40.0; x < b.X+b.W-40; x += 18 {
			line(dst, x, b.Y+b.H-112, x, b.Y+b.H-94, 2, rgba(0x3a4450, 0.8))
		}
		line(dst, b.X+40, b.Y+b.H-112, b.X+b.W-40, b.Y+b.H-112, 3, rgb(0x3a4450))
		line(dst, b.X+40, b.Y+b.H-94, b.X+b.W-40, b.Y+b.H-94, 3, rgb(0x3a4450))
		// le tambour (le trommel) et ses nervures qui défilent
		cy := b.Y + 120
		roundRect(dst, b.X+40, cy-50, b.W-80, 100, 40, rgb(0x8a949e))
		roundRect(dst, b.X+40, cy-50, b.W-80, 30, 15, rgba(0xffffff, 0.18))
		ph := 0.0
		if s.Working {
			ph = t * 4
		}
		for k := 0; k < 7; k++ {
			x := b.X + 60 + math.Mod(float64(k)*55+ph*20, b.W-120)
			line(dst, x, cy-46, x+10, cy+46, 4, rgba(0x4a545e, 0.8))
		}
		// le tuyau d'eau et sa douche sur le tambour
		rect(dst, b.X+b.W-70, b.Y-10, 16, 60, rgb(0x5a7a8a))
		rect(dst, b.X+90, b.Y-10, b.W-160, 14, rgb(0x5a7a8a))
		if s.Working {
			for k := 0; k < 8; k++ {
				ph := math.Mod(t*2+float64(k)/8, 1)
				circle(dst, b.X+110+float64(k)*(b.W-220)/7, b.Y+6+ph*60, 3.5, rgba(0xbfe6ff, 0.9*(1-ph)))
			}
		}
		if s.Working {
			for k := 0; k < 6; k++ {
				ph := math.Mod(t*1.3+float64(k)/6, 1)
				circle(dst, b.X+60+float64(k)*(b.W-120)/5, cy+52+ph*60, 6, rgba(0xbfe6ff, 0.8*(1-ph)))
			}
		}
		roundRect(dst, b.X+18, b.Y-2, 100, 44, 12, rgba(0x2b2140, 0.8))
		drawItem(dst, s.Inputs[0], b.X+44, b.Y+20, 20)
		say(dst, itoa(s.Buf[s.Inputs[0]]), b.X+68, b.Y+20, 20, true, -1, rgb(0xffffff))
		drawItem(dst, s.Item, b.X+b.W-50, b.Y+20, 24)
		ring(dst, b.X+b.W-50, b.Y+20, 30, 4, rgb(col))
		ratio := p.MineRatio(i)
		say(dst, tr.F("{n} pour 1", "n", mineDecUI(ratio)), b.X+b.W-90, b.Y+20, 18, true, 1, rgb(0x223040))
		sign(dst, b.C().X, b.Y+b.H+28, s.Name)
		return true
	case strings.HasPrefix(s.ID, "stock_"):
		// l'entrepôt : un hangar ouvert, des étagères, ce qui est rangé
		roundRect(dst, b.X+12, b.Y+20, b.W, b.H, 10, rgba(0x000000, 0.2))
		roundRect(dst, b.X, b.Y, b.W, b.H, 10, rgb(0x8e9aa4))
		polygon(dst, []V{{X: b.X - 14, Y: b.Y + 40}, {X: b.X + b.W/2, Y: b.Y - 40}, {X: b.X + b.W + 14, Y: b.Y + 40}}, rgb(0x5d6d7e))
		for k := 1; k < 12; k++ { // (la tôle ondulée)
			fx := float64(k) / 12
			line(dst, b.X-14+(b.W+28)*fx, b.Y+40, b.X+b.W/2, b.Y-40, 2, rgba(0x4a5866, 0.6))
		}
		rect(dst, b.X+20, b.Y+50, b.W-40, b.H-70, rgb(0x46505a))
		for l := 0; l < 3; l++ { // les palettes
			rect(dst, b.X+30, b.Y+b.H-36-float64(l)*52, b.W-60, 8, rgb(0x9a6a3a))
		}
		n := s.Stock
		shown := min(n, 30)
		for k := 0; k < shown; k++ {
			c, l := k%10, k/10
			drawItem(dst, s.Item, b.X+50+float64(c)*((b.W-100)/9), b.Y+b.H-50-float64(l)*52, 18)
		}
		roundRect(dst, b.C().X-70, b.Y+56, 140, 34, 10, rgba(0x2b2140, 0.85))
		say(dst, itoa(n)+" / "+itoa(s.StockMax), b.C().X, b.Y+73, 20, true, 0, rgb(0xffffff))
		sign(dst, b.C().X, b.Y+b.H+26, s.Name)
		return true
	}
	return false
}

func mineOreIdx(machID string) int {
	for i := range sim.MineOres {
		if sim.MineOres[i].Mach == machID {
			return i
		}
	}
	return 0
}

func mineDecUI(v float64) string {
	t := int(math.Round(v * 10))
	if t%10 == 0 {
		return itoa(t / 10)
	}
	return itoa(t/10) + "," + itoa(t%10)
}

// ---------------------------------------------------------------- ce qui bouge

// drawMineDrill : la foreuse : un socle rayé jaune et noir, une tour en treillis, la poulie
// en haut, le moteur rouge (sa grille, sa fumée) et la tige qui tourne dans la roche.
func drawMineDrill(dst *ebiten.Image, x, y float64, on bool, t float64) {
	a := 0.0
	if on {
		a = t * 9
	}
	// le trou et les éclats autour
	ellipse(dst, x, y+62, 46, 16, rgb(0x2a231d))
	// le socle
	rect(dst, x-80, y+34, 160, 26, rgb(0x3e4650))
	for k := 0; k < 8; k++ {
		x0 := x - 80 + float64(k)*20
		polygon(dst, []V{{X: x0, Y: y + 60}, {X: x0 + 10, Y: y + 34}, {X: x0 + 20, Y: y + 34}, {X: x0 + 10, Y: y + 60}}, rgb(0xf2c230))
	}
	rect(dst, x-80, y+34, 160, 4, rgb(0x2a3038))
	// la tour en treillis
	top := y - 150
	for _, s := range []float64{-1, 1} {
		line(dst, x+s*56, y+36, x+s*12, top, 7, rgb(0xe0a020))
	}
	for k := 0; k < 4; k++ {
		f0, f1 := float64(k)/4, float64(k+1)/4
		wx0, wx1 := 56-44*f0, 56-44*f1
		y0, y1 := y+36-(y+36-top)*f0, y+36-(y+36-top)*f1
		line(dst, x-wx0, y0, x+wx1, y1, 3, rgb(0xc88a18))
		line(dst, x+wx0, y0, x-wx1, y1, 3, rgb(0xc88a18))
		line(dst, x-wx1, y1, x+wx1, y1, 4, rgb(0xe0a020))
	}
	// la poulie en haut
	circle(dst, x, top-4, 15, rgb(0x5a646e))
	circle(dst, x, top-4, 6, rgb(0x9aa4ae))
	line(dst, x, top-4, x+11*math.Cos(a*0.5), top-4+11*math.Sin(a*0.5), 3, rgb(0x2a3038))
	line(dst, x+14, top, x+14, y-40, 2, rgb(0x2a3038)) // (le câble)
	// le moteur
	roundRect(dst, x-34, y-70, 68, 52, 8, rgb(0xd33a2a))
	rect(dst, x-34, y-70, 68, 10, rgb(0xa82a1e))
	for k := 0; k < 4; k++ {
		line(dst, x-22+float64(k)*14, y-54, x-22+float64(k)*14, y-26, 3, rgba(0x6a1a12, 0.7))
	}
	rect(dst, x+22, y-92, 10, 24, rgb(0x3e4650)) // (l'échappement)
	// la tige et sa vis
	rect(dst, x-7, y-18, 14, 70, rgb(0x9aa4ae))
	for k := 0; k < 4; k++ {
		yy := y - 10 + float64(k)*15
		c := math.Cos(a + float64(k)*1.1)
		line(dst, x-11*c, yy, x+11*c, yy+7, 3, rgb(0x5a646e))
	}
	if on {
		for k := 0; k < 3; k++ { // la fumée du moteur
			ph := math.Mod(t*0.9+float64(k)/3, 1)
			circle(dst, x+27+math.Sin(ph*4+float64(k))*8, y-98-ph*70, 6+ph*14, rgba(0x6a6a6a, 0.5*(1-ph)))
		}
		for k := 0; k < 5; k++ { // la poussière et les éclats
			ph := math.Mod(t*1.6+float64(k)/5, 1)
			dx := math.Sin(float64(k)*2.3) * 60 * ph
			circle(dst, x+dx, y+60-ph*28, 5+ph*9, rgba(0xb0a080, 0.55*(1-ph)))
		}
	}
}

// drawMineCart : un wagonnet (vu un peu de haut) : caisse de bois cerclée de fer, rivets,
// roues, et son chargement en morceaux de la couleur du minerai.
func drawMineCart(dst *ebiten.Image, pos, dir V, cargo, capa int, col uint32) {
	x, y := pos.X, pos.Y
	vert := math.Abs(dir.Y) > math.Abs(dir.X)
	w, h := 76.0, 54.0
	if vert {
		w, h = 58, 72
	}
	roundRect(dst, x-w/2+6, y-h/2+10, w, h, 10, rgba(0x000000, 0.25))
	for _, s := range []float64{-1, 1} { // les roues
		for _, q := range []float64{-1, 1} {
			if vert {
				circle(dst, x+s*(w/2+2), y+q*h/4, 9, rgb(0x2a2a2e))
				circle(dst, x+s*(w/2+2), y+q*h/4, 3, rgb(0x8a929a))
			} else {
				circle(dst, x+q*w/4, y+s*(h/2+2), 9, rgb(0x2a2a2e))
				circle(dst, x+q*w/4, y+s*(h/2+2), 3, rgb(0x8a929a))
			}
		}
	}
	roundRect(dst, x-w/2, y-h/2, w, h, 8, rgb(0x7a5a3a))
	// les planches et les cerclages
	if vert {
		for k := 1; k < 3; k++ {
			line(dst, x-w/2, y-h/2+float64(k)*h/3, x+w/2, y-h/2+float64(k)*h/3, 4, rgb(0x55606a))
		}
	} else {
		for k := 1; k < 3; k++ {
			line(dst, x-w/2+float64(k)*w/3, y-h/2, x-w/2+float64(k)*w/3, y+h/2, 4, rgb(0x55606a))
		}
	}
	roundRect(dst, x-w/2+7, y-h/2+7, w-14, h-14, 6, rgb(0x3a2a1e))
	if cargo > 0 {
		f := math.Min(1, float64(cargo)/float64(max(1, capa)))
		n := 2 + int(f*5)
		for k := 0; k < n; k++ {
			lx := x + (math.Mod(float64(k)*0.37, 1)-0.5)*(w-26)
			ly := y + (math.Mod(float64(k)*0.61+0.2, 1)-0.5)*(h-26)
			circle(dst, lx, ly, 8+2*float64(k%2), rgb(col))
			circle(dst, lx-3, ly-3, 3, shade(col, 1.35))
		}
	}
	strokeRect(dst, x-w/2, y-h/2, w, h, 3, rgb(0x4a3020))
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} { // les rivets
		circle(dst, x+c[0]*(w/2-5), y+c[1]*(h/2-5), 2.5, rgb(0xc8ced4))
	}
}

// drawMineTrain : la locomotive à vapeur (devant, à droite) et ses wagons de lingots.
func drawMineTrain(dst *ebiten.Image, p *sim.Place, t float64) {
	tr0 := p.Mine.Train
	if tr0.State == 0 {
		return
	}
	y := sim.MineTrainY
	x := tr0.X
	moving := tr0.State == 1 || tr0.State == 3
	a := 0.0
	if moving {
		a = x / 16
	}
	roundRect(dst, x-296, y-80, 340, 112, 16, rgba(0x000000, 0.22))
	// la chaudière, la cabine, la cheminée
	roundRect(dst, x-300, y-90, 300, 110, 18, rgb(0x2b5fa8))
	rect(dst, x-300, y-14, 300, 12, rgb(0xf2c230))
	roundRect(dst, x-300, y-140, 120, 70, 10, rgb(0x1f4a86))
	rect(dst, x-304, y-148, 128, 14, rgb(0x163864))
	rect(dst, x-286, y-128, 40, 34, rgb(0xbfe0ff))
	rect(dst, x-238, y-128, 40, 34, rgb(0xbfe0ff))
	circle(dst, x-110, y-92, 18, rgb(0xe0b53a)) // (le dôme)
	rect(dst, x-62, y-130, 30, 44, rgb(0x2a2a2e))
	rect(dst, x-68, y-138, 42, 12, rgb(0x2a2a2e))
	// l'avant : le phare et le chasse-pierres
	circle(dst, x-6, y-52, 14, rgb(0xfff3b0))
	ring(dst, x-6, y-52, 14, 3, rgb(0x2a2a2e))
	polygon(dst, []V{{X: x, Y: y - 10}, {X: x + 44, Y: y + 26}, {X: x, Y: y + 26}}, rgb(0xd33a2a))
	for k := 0; k < 3; k++ {
		line(dst, x+4, y-2+float64(k)*9, x+30+float64(k)*4, y+24, 2, rgb(0x8a1e14))
	}
	if moving {
		for k := 0; k < 4; k++ {
			ph := math.Mod(t*1.2+float64(k)/4, 1)
			circle(dst, x-47-ph*120, y-150-ph*50, 14+ph*24, rgba(0xe6e6e6, 0.65*(1-ph)))
		}
	}
	// les roues et la bielle
	for k := 0; k < 4; k++ {
		wx := x - 260 + float64(k)*70
		circle(dst, wx, y+22, 18, rgb(0x2a2a2e))
		circle(dst, wx, y+22, 7, rgb(0xd33a2a))
		line(dst, wx, y+22, wx+12*math.Cos(a), y+22+12*math.Sin(a), 3, rgb(0xc8ced4))
	}
	line(dst, x-260+12*math.Cos(a), y+22+12*math.Sin(a), x-50+12*math.Cos(a), y+22+12*math.Sin(a), 5, rgb(0xc8ced4))
	say(dst, "Clairbourg", x-150, y-48, 22, true, 0, rgb(0xffffff))
	// les wagons (remplis au fur et à mesure du chargement)
	n := p.MineTrainCars()
	capa := float64(p.MineTrainCap())
	full := float64(tr0.Load) / math.Max(1, capa)
	for c := 0; c < n; c++ {
		x0 := x - 300 - 10 - float64(c+1)*230
		line(dst, x0+220, y-20, x0+240, y-20, 6, rgb(0x333333))
		roundRect(dst, x0+6, y-70, 220, 96, 10, rgba(0x000000, 0.2))
		roundRect(dst, x0, y-80, 220, 96, 10, rgb(0x6a737d))
		for k := 1; k < 5; k++ {
			line(dst, x0+float64(k)*44, y-80, x0+float64(k)*44, y+16, 3, rgb(0x5a626b))
		}
		rect(dst, x0+10, y-72, 200, 34, rgb(0x3a4048))
		f := math.Max(0, math.Min(1, full*float64(n)-float64(c)))
		for k := 0; k < int(f*12+0.5); k++ {
			it := sim.LingotFer
			if (k/2)%2 == 1 {
				it = sim.LingotCuivre
			}
			drawItem(dst, it, x0+28+float64(k%6)*32, y-50-float64(k/6)*12, 15)
		}
		for _, wx := range []float64{x0 + 40, x0 + 180} {
			circle(dst, wx, y+20, 15, rgb(0x2a2a2e))
			line(dst, wx, y+20, wx+9*math.Cos(a), y+20+9*math.Sin(a), 3, rgb(0x8a929a))
		}
	}
}

func (g *game) mineDrawables(dst *ebiten.Image, p *sim.Place, ds []drawable, tl, br V) []drawable {
	add := func(x, y float64, fn func()) { ds = append(ds, drawable{x: x, y: y, fn: fn}) }
	t := g.t
	for i := range sim.MineOres {
		o := &sim.MineOres[i]
		col := mineOreCol[o.ID]
		for k := 0; k < 3; k++ {
			if !p.MineSrcOpen(i, k) {
				continue
			}
			x := sim.MineSrcX(i, k)
			src := p.MineSource(i, k)
			on := p.MineDrillOn(i, k)
			working := on && src.Working
			add(x, sim.MineSrcY+70, func() {
				if on {
					drawMineDrill(dst, x, sim.MineSrcY, working, t)
				} else {
					// la source pas encore creusée : un filon qui brille
					ellipse(dst, x, sim.MineSrcY+30, 70, 30, rgba(0x000000, 0.3))
					for k := 0; k < 5; k++ {
						circle(dst, x-40+float64(k)*20, sim.MineSrcY+20+10*math.Sin(float64(k)*1.7), 9, rgb(col))
						circle(dst, x-40+float64(k)*20, sim.MineSrcY+16, 3, rgba(0xffffff, 0.4+0.4*math.Sin(t*3+float64(k))))
					}
				}
			})
			// le tas de minerai, au pied de la foreuse
			n := src.Pile
			add(x, sim.MineLoadY-120, func() {
				if n == 0 {
					return
				}
				h := 14 + 30*math.Min(1, float64(n)/float64(src.PileMax))
				polygon(dst, []V{{X: x - 70, Y: sim.MineSrcY + 120}, {X: x - 20, Y: sim.MineSrcY + 120 - h}, {X: x + 20, Y: sim.MineSrcY + 120 - h}, {X: x + 70, Y: sim.MineSrcY + 120}}, rgb(col))
				drawItem(dst, o.Raw, x+90, sim.MineSrcY+100, 16)
				say(dst, itoa(n), x+112, sim.MineSrcY+100, 18, true, -1, rgb(0xffffff))
			})
		}
	}
	for _, w := range p.Mine.Wagons {
		w := w
		col := mineOreCol[sim.MineOres[w.Ore].ID]
		capa := p.MineWagonCap(w.Ore)
		add(w.Pos.X, w.Pos.Y+30, func() { drawMineCart(dst, w.Pos, w.Dir, w.Cargo, capa, col) })
	}
	add(p.Mine.Train.X, sim.MineTrainY+40, func() { drawMineTrain(dst, p, t) })
	return g.mineBricoDrawables(dst, p, g.mineBijDrawables(dst, p, ds))
}

// mineHint : les premiers pas à la mine (tout y est automatique).
func (g *game) mineHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	for _, id := range []string{sim.MineDrillKey(0, 0), sim.MineWagonKey(0, 0), sim.MineDrillKey(1, 0), sim.MineWagonKey(1, 0)} {
		sp := p.Spot(id)
		if sp == nil || !p.SpotVisible(sp) {
			continue
		}
		if u := p.SpotUpgrade(sp); u != nil && g.sim.Levels[u.Key] == 0 {
			if sp.Zone.Has(pl.Pos) {
				return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
			}
			return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(sp.Label)), sp.Zone.C(), true
		}
	}
	if !p.MineSrcOpen(1, 0) {
		return "Ouvre la grotte de fer, puis sa fonderie : la ville achète les lingots.", V{}, false
	}
	return "", V{}, false
}

// drawMinePoints : les points du primaire de la mine, en tableau (31 cartes ne tiendraient pas) :
// une ligne par grotte (foreuses, wagonnets, charge, et la laverie pour les pierres), puis la fonte
// et le lavage en dessous.
func (g *game) drawMinePoints(dst *ebiten.Image, cur *sim.Place, kinds []sim.PointKind, rx, y, rw, by float64, avail *int, bg uint32) {
	byKey := map[string]sim.PointKind{}
	for _, k := range kinds {
		byKey[k.Key] = k
	}
	lw := 150.0
	cw := (rw - lw) / 4
	heads := []string{"Foreuses : vitesse", "Wagonnets : vitesse", "Wagonnets : charge", "Laverie : rentabilité"}
	for j, h := range heads {
		sayFit(dst, h, rx+lw+float64(j)*cw+cw/2, y+12, 16, true, 0, cw-10, rgb(0x5a3a1a))
	}
	y += 28
	rows := len(sim.MineOres)
	rh := math.Min(46, (by-20-y-136)/float64(rows)) // (dessous : deux rangées, la fonte et le lavage, les trains et les drones)
	cell := func(k sim.PointKind, cx, cy, w, h float64, title bool) {
		key := cur.ID + "." + k.Key
		have := g.sim.Levels[key]
		pend := g.pending[key]
		roundRect(dst, cx+3, cy, w-6, h, 10, rgba(bg, 0.22))
		ty := cy + h/2
		if title {
			sayFit(dst, k.Name, cx+14, cy+16, 16, true, -1, w-28, rgb(0x3b2a10))
			ty = cy + h - 16
		}
		bw := 44.0
		bx := cx + w - 10 - 3*bw - 12
		vt := k.Val(have)
		vc := rgb(0x5a3a1a)
		if pend > 0 {
			vt, vc = tr.T(k.Val(have))+" → "+tr.T(k.Val(have+pend)), rgb(0x2fa86b)
		}
		sayFit(dst, vt, cx+14, ty-6, 15, true, -1, bx-cx-20, vc)
		say(dst, tr.F("{n} pt", "n", itoa(have)), cx+14, ty+10, 12, false, -1, rgb(0x8a6a3a))
		if k.Max > 0 && have+pend >= k.Max {
			roundRect(dst, cx+3, cy, w-6, h, 10, rgba(0x8a8a8a, 0.35))
			roundRect(dst, bx, ty-15, 3*bw+12, 30, 8, rgb(0x9a9a9a))
			say(dst, "MAX", bx+1.5*bw+6, ty, 15, true, 0, rgb(0xffffff))
			return
		}
		for j, n := range []int{1, 10, 100} { // (26/12 : et +100)
			add := min(n, *avail)
			if k.Max > 0 {
				add = min(add, k.Max-have-pend)
			}
			g.btn(dst, "+"+itoa(n), bx+float64(j)*(bw+6), ty-15, bw, 30, 0x2fa86b, add > 0, func() {
				g.pending[key] += add
			})
		}
	}
	for i, o := range sim.MineOres {
		ry := y + float64(i)*rh
		col := mineOreCol[o.ID]
		roundRect(dst, rx+3, ry+2, lw-10, rh-4, 10, rgb(col))
		tc := rgb(0xffffff)
		if o.ID == "diamant" || o.ID == "argent" || o.ID == "topaze" { // (pierre ou métal clair : texte foncé)
			tc = rgb(0x2a4a6a)
		}
		sayFit(dst, strings.ToUpper(tr.T(o.Name)), rx+lw/2-2, ry+rh/2, 16, true, 0, lw-24, tc)
		for j, suf := range []string{"_for", "_wag", "_cap", "_tri"} {
			if k, ok := byKey["pts_"+o.ID+suf]; ok {
				cell(k, rx+lw+float64(j)*cw, ry+2, cw, rh-4, false)
			}
		}
	}
	// (26/12) le train du bricolage : dans la colonne de la laverie, en face des cinq premières grottes (charbon, fer,
	// cuivre, argent, or : pas de laverie) ; en troisième rangée du bas, il passait sous le bouton « Valider »
	free := 0
	for _, o := range sim.MineOres {
		if _, ok := byKey["pts_"+o.ID+"_tri"]; ok {
			break
		}
		free++
	}
	if t3 := []string{"pts_train3_vit", "pts_train3_cap"}; free >= 2 {
		h := (float64(free)*rh - 8) / 2
		for j, key := range t3 {
			if k, ok := byKey[key]; ok {
				cell(k, rx+lw+3*cw, y+2+float64(j)*(h+8), cw, h, true)
			}
		}
	}
	y += float64(rows)*rh + 8
	bh := math.Min(62, (by-20-y-8)/2)
	for r, keys := range [][]string{{"pts_fonte_vit", "pts_fonte_rent", "pts_lave_vit"}, {"pts_train_vit", "pts_train_cap", "pts_dr_vit", "pts_dr_cap"}} {
		n := 0
		for _, key := range keys {
			if k, ok := byKey[key]; ok {
				cell(k, rx+float64(n)*rw/4, y+float64(r)*(bh+8), rw/4, bh, true)
				n++
			}
		}
	}
}

// mineFireRoad : le chemin de terre réservé aux pompiers : d'en bas à gauche, par un passage à niveau sur les deux
// voies, jusqu'à l'aire où leurs camions se garent pendant un incendie.
func mineFireRoad(dst *ebiten.Image) {
	dirt, edge, rut := uint32(0xb08e62), uint32(0x8f7048), rgba(0x7a5c38, 0.5)
	for _, r := range []sim.Rect{sim.MineFireBot, sim.MineFireLane, sim.MineFirePad} {
		rect(dst, r.X-8, r.Y-8, r.W+16, r.H+16, rgb(edge))
	}
	for _, r := range []sim.Rect{sim.MineFireBot, sim.MineFireLane, sim.MineFirePad} {
		rect(dst, r.X, r.Y, r.W, r.H, rgb(dirt))
	}
	// les ornières des roues
	b, l, pd := sim.MineFireBot, sim.MineFireLane, sim.MineFirePad
	for _, d := range []float64{30, 80} { // (le virage : l'ornière du dedans tourne plus court)
		rect(dst, b.X, b.Y+d-4, l.X+d+4-b.X, 8, rut)
		rect(dst, l.X+d-4, pd.Y+pd.H, 8, b.Y+d-(pd.Y+pd.H), rut)
	}
	for k := 0; k < 26; k++ { // des cailloux
		x := pd.X + 40 + hash2(k, 3, 61)*(pd.W-80)
		y := pd.Y + 20 + hash2(k, 4, 62)*(pd.H-40)
		circle(dst, x, y, 4+5*hash2(k, 5, 63), rgba(0x8f7a5a, 0.55))
	}
	// le passage à niveau : des planches entre les rails
	for _, ry := range []float64{sim.MineTrainY, sim.MineTrain2Y} {
		rect(dst, l.X-6, ry-40, l.W+12, 80, rgb(0x8a6a44))
		for y := ry - 36; y < ry+36; y += 18 {
			rect(dst, l.X-6, y, l.W+12, 3, rgba(0x5a4028, 0.6))
		}
		mineRails(dst, []V{{X: l.X - 20, Y: ry}, {X: l.X + l.W + 20, Y: ry}}, 0xc7ced6)
	}
	// le panneau, à l'entrée de l'aire
	x, y := l.X+l.W+70, pd.Y+pd.H+40
	rect(dst, x-4, y, 8, 70, rgb(0x5d6166))
	roundRect(dst, x-120, y-50, 240, 56, 10, rgb(0xd62d20))
	roundRect(dst, x-114, y-44, 228, 44, 8, rgb(0xfdf6e6))
	say(dst, "Réservé aux pompiers", x, y-22, 20, true, 0, rgb(0xb3221a))
}
