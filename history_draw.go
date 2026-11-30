package main

import (
	"math"
	"time"

	"ville/sim"
	"ville/tr"

	"github.com/hajimehoshi/ebiten/v2"
)

// L'historique : les 10 derniers événements de la ville (touche H, ou le kiosque à journaux de
// la zone du joueur). Le plus récent en haut ; vert : bonne nouvelle, rouge : mauvaise.

// agoText : « à l'instant », « il y a 12 min », « il y a 3 h », « il y a 2 j ».
func agoText(unix int64) string {
	d := time.Now().Unix() - unix
	switch {
	case d < 60:
		return tr.T("à l'instant")
	case d < 3600:
		return tr.F("il y a {n} min", "n", itoa(int(d/60)))
	case d < 86400:
		return tr.F("il y a {n} h", "n", itoa(int(d/3600)))
	}
	return tr.F("il y a {n} j", "n", itoa(int(d/86400)))
}

func (g *game) drawHistoryPanel(dst *ebiten.Image) {
	hs := g.sim.History
	w := math.Min(1300, scr.VW-60)
	rowH := 84.0
	h := math.Min(scr.VH-40, 150+float64(max(1, len(hs)))*(rowH+10))
	x, y := g.panelFrame(dst, "Historique", w, h)
	if len(hs) == 0 {
		sayFit(dst, "Rien ne s'est encore passé : les commandes, les vols, les incendies et la prison s'afficheront ici.", x+w/2, y+70, 20, false, 0, w-80, rgb(0x5a4a3a))
		return
	}
	for i, e := range hs {
		ry := y + 24 + float64(i)*(rowH+10)
		if ry+rowH > y+h-40 {
			break
		}
		col := uint32(0x8a8a8a)
		switch {
		case e.Good > 0:
			col = 0x2fa86b
		case e.Good < 0:
			col = 0xd9534f
		}
		roundRect(dst, x+30, ry, w-60, rowH, 14, rgb(0xf1e6d2))
		roundRect(dst, x+30, ry, 12, rowH, 6, rgb(col))
		// à gauche : quand, où
		ago := agoText(e.Unix)
		tr.Seen(ago)
		say(dst, ago, x+60, ry+28, 18, true, -1, rgb(0x2b3a5a))
		if n, ok := busNames[e.Place]; ok {
			roundRect(dst, x+60, ry+46, 170, 28, 8, rgb(busCols[e.Place]))
			sayFit(dst, n, x+145, ry+60, 16, true, 0, 160, rgb(0xffffff))
		}
		// à droite : ce qui s'est passé (deux lignes au plus)
		tr.Seen(e.Text) // (déjà traduit quand il s'est produit)
		lines := wrap(e.Text, 18, w-360, false)
		if len(lines) > 2 {
			lines = lines[:2]
			lines[1] += "…"
		}
		ly := ry + rowH/2 - float64(len(lines)-1)*13
		for _, l := range lines {
			tr.Seen(l)
			say(dst, l, x+260, ly, 18, false, -1, rgb(shade32(col, 0.7)))
			ly += 26
		}
	}
}

// drawKiosque : le kiosque à journaux de la zone du joueur (la case devant ouvre l'historique).
func (g *game) drawKiosque(dst *ebiten.Image, p *sim.Place, s *sim.Station) {
	b := s.Body
	ellipse(dst, b.C().X, b.Y+b.H, b.W*0.55, 12, rgba(0x000000, 0.2))
	// la cabane verte : le fond, le vendeur (on ne voit que le haut), le comptoir et le devant
	rect(dst, b.X+8, b.Y+30, b.W-16, b.H-30, rgb(0x1f5a38))
	lk := lookFrom(4711)
	lk.shirt, lk.hat, lk.hatC = 0x6b4f9a, 2, 0x2e7d4f // (le vendeur, sa casquette)
	drawPerson(dst, V{X: b.C().X, Y: b.Y + b.H - 4}, V{Y: 1}, 0, false, lk, nil)
	rect(dst, b.X+4, b.Y+72, b.W-8, 18, rgb(0x8a5a33))
	rect(dst, b.X+8, b.Y+90, b.W-16, b.H-90, rgb(0x2e7d4f))
	rect(dst, b.X+8, b.Y+b.H-10, b.W-16, 10, rgb(0x1f5a38))
	// les journaux sur le comptoir et sur le devant
	for k := 0; k < 4; k++ {
		px := b.X + 14 + float64(k)*30
		rect(dst, px, b.Y+64, 24, 12, rgb(0xf4f1e8))
		rect(dst, px+3, b.Y+67, 18, 2, rgb(0x6a6a6a))
		rect(dst, px+3, b.Y+71, 12, 2, rgb(0xb0b0b0))
	}
	// l'auvent rayé
	sw := (b.W + 16) / 7
	for k := 0; k < 7; k++ {
		c := rgb(0xd9534f)
		if k%2 == 1 {
			c = rgb(0xf4f1e8)
		}
		polygon(dst, []V{{X: b.X - 8 + float64(k)*sw, Y: b.Y + 10}, {X: b.X - 8 + float64(k+1)*sw, Y: b.Y + 10},
			{X: b.X - 8 + float64(k+1)*sw, Y: b.Y + 30}, {X: b.X - 8 + float64(k)*sw, Y: b.Y + 30}}, c)
	}
	sign(dst, b.C().X, b.Y-14, "Journaux")
	// la case devant : l'historique
	z := p.Kiosque
	roundRect(dst, z.X, z.Y, z.W, z.H, 14, rgba(0x2e7d4f, 0.22))
	dashedRect(dst, z.X+3, z.Y+3, z.W-6, z.H-6, 4, 12, g.t*25, rgb(0x2e7d4f))
	say(dst, "Historique", z.C().X, z.C().Y-8, 18, true, 0, rgb(0x1f5a38))
	say(dst, "touche H", z.C().X, z.C().Y+18, 14, false, 0, rgb(0x1f5a38))
}
